package app

import (
	"testing"
	"time"

	"cosmossdk.io/log/v2"
	"cosmossdk.io/math"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	ratelimitkeeper "github.com/cosmos/ibc-go/v11/modules/apps/rate-limiting/keeper"
	ratelimittypes "github.com/cosmos/ibc-go/v11/modules/apps/rate-limiting/types"
	ibctransfertypes "github.com/cosmos/ibc-go/v11/modules/apps/transfer/types"
	clienttypes "github.com/cosmos/ibc-go/v11/modules/core/02-client/types"
	channeltypes "github.com/cosmos/ibc-go/v11/modules/core/04-channel/types"
	"github.com/stretchr/testify/require"
)

func TestL8_IBCRateLimitingGovernanceAndEnforcement(t *testing.T) {
	testApp := New(
		log.NewNopLogger(),
		dbm.NewMemDB(),
		nil,
		true,
		simtestutil.NewAppOptionsWithFlagHome(t.TempDir()),
	)
	ctx := testApp.NewUncachedContext(false, cmtproto.Header{
		Height: 1,
		Time:   time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC),
	})

	// 1. Verify sole authority is x/gov module address (no admin keys)
	expectedGovAddr := authtypes.NewModuleAddress(govtypes.ModuleName).String()
	require.Equal(t, expectedGovAddr, testApp.RateLimitKeeper.GetAuthority())

	// Initialize default IBC client params and a test ICS-20 transfer channel-0
	testApp.IBCKeeper.ClientKeeper.SetParams(ctx, clienttypes.DefaultParams())
	testApp.IBCKeeper.ChannelKeeper.SetChannel(ctx, ibctransfertypes.PortID, "channel-0", channeltypes.Channel{State: channeltypes.OPEN})

	testApp.RateLimitKeeper.InitGenesis(ctx, *ratelimittypes.DefaultGenesis())

	// Seed total supply of 1,000,000,000 uesi (1,000 ESI) via bank module mint
	channelValue := math.NewInt(1_000_000_000)
	require.NoError(t, testApp.BankKeeper.MintCoins(ctx, "mint", sdk.NewCoins(sdk.NewCoin(ESIBondDenom, channelValue))))

	msgServer := ratelimitkeeper.NewMsgServerImpl(testApp.RateLimitKeeper)
	nonGovAddr, _ := makeTestAddr(0x77)

	// 2. Non-governance sender MUST be rejected for AddRateLimit
	_, err := msgServer.AddRateLimit(ctx, &ratelimittypes.MsgAddRateLimit{
		Signer:            nonGovAddr,
		Denom:             ESIBondDenom,
		ChannelOrClientId: "channel-0",
		MaxPercentSend:    math.NewInt(2),
		MaxPercentRecv:    math.NewInt(2),
		DurationHours:     24,
	})
	require.Error(t, err, "non-gov authority must be rejected")

	// 3. Governance authority adds a 2% / 24h Guarded Mainnet rate limit
	_, err = msgServer.AddRateLimit(ctx, &ratelimittypes.MsgAddRateLimit{
		Signer:            expectedGovAddr,
		Denom:             ESIBondDenom,
		ChannelOrClientId: "channel-0",
		MaxPercentSend:    math.NewInt(2),
		MaxPercentRecv:    math.NewInt(2),
		DurationHours:     24,
	})
	require.NoError(t, err)

	rl, found := testApp.RateLimitKeeper.GetRateLimit(ctx, ESIBondDenom, "channel-0")
	require.True(t, found)
	require.Equal(t, math.NewInt(2), rl.Quota.MaxPercentSend)
	require.Equal(t, math.NewInt(2), rl.Quota.MaxPercentRecv)
	require.Equal(t, uint64(24), rl.Quota.DurationHours)

	// 4. Outflow under 2% cap (15,000,000 <= 20,000,000) is ALLOWED
	_, err = testApp.RateLimitKeeper.CheckRateLimitAndUpdateFlow(
		ctx,
		ratelimittypes.PACKET_SEND,
		ratelimitkeeper.RateLimitedPacketInfo{
			ChannelID: "channel-0",
			Denom:     ESIBondDenom,
			Amount:    math.NewInt(15_000_000),
		},
	)
	require.NoError(t, err)

	// 5. Additional outflow pushing over 2% cap (15M + 10M = 25M > 20M) is REJECTED
	_, err = testApp.RateLimitKeeper.CheckRateLimitAndUpdateFlow(
		ctx,
		ratelimittypes.PACKET_SEND,
		ratelimitkeeper.RateLimitedPacketInfo{
			ChannelID: "channel-0",
			Denom:     ESIBondDenom,
			Amount:    math.NewInt(10_000_000),
		},
	)
	require.Error(t, err, "outflow exceeding 2%% 24h cap must be rejected")

	// 6. Inflow exceeding 2% cap (net inflow > 20M after offsetting 15M outflow -> 36M) is REJECTED
	_, err = testApp.RateLimitKeeper.CheckRateLimitAndUpdateFlow(
		ctx,
		ratelimittypes.PACKET_RECV,
		ratelimitkeeper.RateLimitedPacketInfo{
			ChannelID: "channel-0",
			Denom:     ESIBondDenom,
			Amount:    math.NewInt(36_000_000),
		},
	)
	require.Error(t, err, "inflow exceeding 2%% 24h cap must be rejected")

	// 7. Genesis export preserves configured rate limits
	exported := testApp.RateLimitKeeper.ExportGenesis(ctx)
	require.Len(t, exported.RateLimits, 1)
	require.Equal(t, "channel-0", exported.RateLimits[0].Path.ChannelOrClientId)

	// 8. Governance can update, reset, and remove rate limits; non-gov rejected
	_, err = msgServer.UpdateRateLimit(ctx, &ratelimittypes.MsgUpdateRateLimit{
		Signer:            nonGovAddr,
		Denom:             ESIBondDenom,
		ChannelOrClientId: "channel-0",
		MaxPercentSend:    math.NewInt(5),
		MaxPercentRecv:    math.NewInt(5),
		DurationHours:     24,
	})
	require.Error(t, err)

	_, err = msgServer.UpdateRateLimit(ctx, &ratelimittypes.MsgUpdateRateLimit{
		Signer:            expectedGovAddr,
		Denom:             ESIBondDenom,
		ChannelOrClientId: "channel-0",
		MaxPercentSend:    math.NewInt(5),
		MaxPercentRecv:    math.NewInt(5),
		DurationHours:     24,
	})
	require.NoError(t, err)

	_, err = msgServer.ResetRateLimit(ctx, &ratelimittypes.MsgResetRateLimit{
		Signer:            expectedGovAddr,
		Denom:             ESIBondDenom,
		ChannelOrClientId: "channel-0",
	})
	require.NoError(t, err)

	_, err = msgServer.RemoveRateLimit(ctx, &ratelimittypes.MsgRemoveRateLimit{
		Signer:            expectedGovAddr,
		Denom:             ESIBondDenom,
		ChannelOrClientId: "channel-0",
	})
	require.NoError(t, err)

	_, found = testApp.RateLimitKeeper.GetRateLimit(ctx, ESIBondDenom, "channel-0")
	require.False(t, found)
}

// TestL19_IBCRateLimitRefusesTransferAboveConfiguredLimit verifies L19:
// once governance configures low daily inflow and outflow limits for uesi on an IBC channel,
// transfers within the configured limit succeed and transfers above the configured limit
// are refused with ErrQuotaExceeded (both outflow and inflow).
func TestL19_IBCRateLimitRefusesTransferAboveConfiguredLimit(t *testing.T) {
	testApp := New(
		log.NewNopLogger(),
		dbm.NewMemDB(),
		nil,
		true,
		simtestutil.NewAppOptionsWithFlagHome(t.TempDir()),
	)
	ctx := testApp.NewUncachedContext(false, cmtproto.Header{
		Height: 1,
		Time:   time.Date(2026, 12, 19, 14, 0, 0, 0, time.UTC),
	})

	govAddr := authtypes.NewModuleAddress(govtypes.ModuleName).String()
	const channelID = "channel-1"

	testApp.IBCKeeper.ClientKeeper.SetParams(ctx, clienttypes.DefaultParams())
	testApp.IBCKeeper.ChannelKeeper.SetChannel(ctx, ibctransfertypes.PortID, channelID, channeltypes.Channel{State: channeltypes.OPEN})
	testApp.RateLimitKeeper.InitGenesis(ctx, *ratelimittypes.DefaultGenesis())

	// Seed 1,000,000,000 uesi (1,000 ESI) total supply so 1% daily cap = 10,000,000 uesi (10 ESI).
	totalSupply := math.NewInt(1_000_000_000)
	require.NoError(t, testApp.BankKeeper.MintCoins(ctx, "mint", sdk.NewCoins(sdk.NewCoin(ESIBondDenom, totalSupply))))

	msgServer := ratelimitkeeper.NewMsgServerImpl(testApp.RateLimitKeeper)

	// Governance sets low 1% daily (24h) inflow and outflow limits for uesi before any transfer is permitted.
	_, err := msgServer.AddRateLimit(ctx, &ratelimittypes.MsgAddRateLimit{
		Signer:            govAddr,
		Denom:             ESIBondDenom,
		ChannelOrClientId: channelID,
		MaxPercentSend:    math.NewInt(1),
		MaxPercentRecv:    math.NewInt(1),
		DurationHours:     24,
	})
	require.NoError(t, err)

	// 1. Outflow within the 1% daily cap (5,000,000 <= 10,000,000 uesi) succeeds.
	_, err = testApp.RateLimitKeeper.CheckRateLimitAndUpdateFlow(
		ctx,
		ratelimittypes.PACKET_SEND,
		ratelimitkeeper.RateLimitedPacketInfo{
			ChannelID: channelID,
			Denom:     ESIBondDenom,
			Amount:    math.NewInt(5_000_000),
		},
	)
	require.NoError(t, err, "outflow within configured 1%% daily limit must succeed")

	// 2. Single outflow above the remaining cap (6,000,000 -> total 11,000,000 > 10,000,000 uesi) is REFUSED.
	_, err = testApp.RateLimitKeeper.CheckRateLimitAndUpdateFlow(
		ctx,
		ratelimittypes.PACKET_SEND,
		ratelimitkeeper.RateLimitedPacketInfo{
			ChannelID: channelID,
			Denom:     ESIBondDenom,
			Amount:    math.NewInt(6_000_000),
		},
	)
	require.Error(t, err, "outflow above configured limit must be refused")
	require.ErrorIs(t, err, ratelimittypes.ErrQuotaExceeded)

	// Reset flow window to test inflow independently from zero.
	_, err = msgServer.ResetRateLimit(ctx, &ratelimittypes.MsgResetRateLimit{
		Signer:            govAddr,
		Denom:             ESIBondDenom,
		ChannelOrClientId: channelID,
	})
	require.NoError(t, err)

	// 3. Inflow within the 1% daily cap (10,000,000 <= 10,000,000 uesi) succeeds.
	_, err = testApp.RateLimitKeeper.CheckRateLimitAndUpdateFlow(
		ctx,
		ratelimittypes.PACKET_RECV,
		ratelimitkeeper.RateLimitedPacketInfo{
			ChannelID: channelID,
			Denom:     ESIBondDenom,
			Amount:    math.NewInt(10_000_000),
		},
	)
	require.NoError(t, err, "inflow at configured 1%% daily limit must succeed")

	// 4. Any further inflow above the 1% daily cap (1 uesi over -> 10,000,001 > 10,000,000) is REFUSED.
	_, err = testApp.RateLimitKeeper.CheckRateLimitAndUpdateFlow(
		ctx,
		ratelimittypes.PACKET_RECV,
		ratelimitkeeper.RateLimitedPacketInfo{
			ChannelID: channelID,
			Denom:     ESIBondDenom,
			Amount:    math.NewInt(1),
		},
	)
	require.Error(t, err, "inflow above configured limit must be refused")
	require.ErrorIs(t, err, ratelimittypes.ErrQuotaExceeded)
}
