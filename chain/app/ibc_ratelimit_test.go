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
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	ratelimitkeeper "github.com/cosmos/ibc-go/v11/modules/apps/rate-limiting/keeper"
	ratelimittypes "github.com/cosmos/ibc-go/v11/modules/apps/rate-limiting/types"
	ratelimitv2 "github.com/cosmos/ibc-go/v11/modules/apps/rate-limiting/v2"
	ibctransfertypes "github.com/cosmos/ibc-go/v11/modules/apps/transfer/types"
	clienttypes "github.com/cosmos/ibc-go/v11/modules/core/02-client/types"
	channeltypes "github.com/cosmos/ibc-go/v11/modules/core/04-channel/types"
	channeltypesv2 "github.com/cosmos/ibc-go/v11/modules/core/04-channel/v2/types"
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

	testApp.TransferKeeper.SetParams(ctx, ibctransfertypes.DefaultParams())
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

// TestL8_IBCV2TransferRouteRateLimited verifies L8 (reopened):
// the IBC v2 transfer route registered on RouterV2 is wrapped with rate-limiting/v2 middleware,
// and an IBC v2 transfer exceeding the governance-configured rate limit is refused with ErrQuotaExceeded.
func TestL8_IBCV2TransferRouteRateLimited(t *testing.T) {
	testApp := New(
		log.NewNopLogger(),
		dbm.NewMemDB(),
		nil,
		true,
		simtestutil.NewAppOptionsWithFlagHome(t.TempDir()),
	)
	ctx := testApp.NewUncachedContext(false, cmtproto.Header{
		Height: 1,
		Time:   time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC),
	})

	// 1. Verify RouterV2 transfer route exists and is wrapped by ratelimitv2.IBCMiddleware
	require.True(t, testApp.IBCKeeper.ChannelKeeperV2.Router.HasRoute(ibctransfertypes.PortID))
	v2Route := testApp.IBCKeeper.ChannelKeeperV2.Router.Route(ibctransfertypes.PortID)
	require.IsType(t, ratelimitv2.IBCMiddleware{}, v2Route, "RouterV2 transfer route must be wrapped by rate-limiting/v2 middleware")

	govAddr := authtypes.NewModuleAddress(govtypes.ModuleName).String()
	const clientID = "07-tendermint-0"

	// Seed total supply of 1,000,000,000 uesi so 1% cap = 10,000,000 uesi
	require.NoError(t, testApp.BankKeeper.MintCoins(ctx, "mint", sdk.NewCoins(sdk.NewCoin(ESIBondDenom, math.NewInt(1_000_000_000)))))
	testApp.TransferKeeper.SetParams(ctx, ibctransfertypes.DefaultParams())
	testApp.RateLimitKeeper.InitGenesis(ctx, *ratelimittypes.DefaultGenesis())

	// Seed a governance-configured 1% / 24h rate limit on the IBC v2 clientID
	testApp.RateLimitKeeper.SetRateLimit(ctx, ratelimittypes.RateLimit{
		Path: &ratelimittypes.Path{
			Denom:             ESIBondDenom,
			ChannelOrClientId: clientID,
		},
		Quota: &ratelimittypes.Quota{
			MaxPercentSend: math.NewInt(1),
			MaxPercentRecv: math.NewInt(1),
			DurationHours:  24,
		},
		Flow: &ratelimittypes.Flow{
			Inflow:       math.ZeroInt(),
			Outflow:      math.ZeroInt(),
			ChannelValue: math.NewInt(1_000_000_000),
		},
	})
	_ = govAddr

	senderStr, _ := makeTestAddr(0x88)
	senderAcc, err := testApp.AuthKeeper.AddressCodec().StringToBytes(senderStr)
	require.NoError(t, err)
	receiverStr, _ := makeTestAddr(0x99)

	// 2. Outbound IBC v2 transfer of 15,000,000 uesi (> 1% cap of 10,000,000 uesi) MUST be refused
	packetData := ibctransfertypes.NewFungibleTokenPacketData(
		ESIBondDenom,
		"15000000",
		senderStr,
		receiverStr,
		"",
	)
	payload := channeltypesv2.NewPayload(
		ibctransfertypes.PortID,
		ibctransfertypes.PortID,
		ibctransfertypes.V1,
		ibctransfertypes.EncodingJSON,
		packetData.GetBytes(),
	)

	err = v2Route.OnSendPacket(ctx, clientID, "07-tendermint-1", 1, payload, sdk.AccAddress(senderAcc))
	require.Error(t, err, "IBC v2 outbound transfer exceeding configured rate limit must be refused")
	require.ErrorIs(t, err, ratelimittypes.ErrQuotaExceeded)

	// 3. Inbound IBC v2 transfer returning 15,000,000 native uesi (> 1% cap of 10,000,000 uesi) MUST return PacketStatus_Failure
	recvPacketData := ibctransfertypes.NewFungibleTokenPacketData(
		ibctransfertypes.PortID+"/07-tendermint-1/"+ESIBondDenom,
		"15000000",
		receiverStr,
		senderStr,
		"",
	)
	recvPayload := channeltypesv2.NewPayload(
		ibctransfertypes.PortID,
		ibctransfertypes.PortID,
		ibctransfertypes.V1,
		ibctransfertypes.EncodingJSON,
		recvPacketData.GetBytes(),
	)
	recvRes := v2Route.OnRecvPacket(ctx, "07-tendermint-1", clientID, 1, recvPayload, sdk.AccAddress(senderAcc))
	require.Equal(t, channeltypesv2.PacketStatus_Failure, recvRes.Status, "IBC v2 inbound transfer exceeding configured rate limit must fail")
}

// TestL8_AllowedClientsTendermintOnly verifies F-14:
// 07-tendermint light client is registered, and 06-solomachine is NOT registered.
func TestL8_AllowedClientsTendermintOnly(t *testing.T) {
	testApp := New(
		log.NewNopLogger(),
		dbm.NewMemDB(),
		nil,
		true,
		simtestutil.NewAppOptionsWithFlagHome(t.TempDir()),
	)
	ctx := testApp.NewUncachedContext(false, cmtproto.Header{Height: 1})
	testApp.IBCKeeper.ClientKeeper.SetParams(ctx, clienttypes.NewParams("07-tendermint"))
	_, errTM := testApp.IBCKeeper.ClientKeeper.Route(ctx, "07-tendermint-0")
	require.NoError(t, errTM, "07-tendermint light client must be registered")
	_, errSolo := testApp.IBCKeeper.ClientKeeper.Route(ctx, "06-solomachine-0")
	require.Error(t, errSolo, "06-solomachine light client must NOT be registered (F-14)")
}

// TestL8_EndToEnd_MsgTransfer_V1_RateLimited exercises the real ICS-20 TransferKeeper.Transfer
// MsgServer path -> rateLimitMiddleware.SendPacket and confirms an over-limit MsgTransfer
// is rejected with ratelimittypes.ErrQuotaExceeded (F-02).
func TestL8_EndToEnd_MsgTransfer_V1_RateLimited(t *testing.T) {
	testApp := New(
		log.NewNopLogger(),
		dbm.NewMemDB(),
		nil,
		true,
		simtestutil.NewAppOptionsWithFlagHome(t.TempDir()),
	)
	ctx := testApp.NewUncachedContext(false, cmtproto.Header{
		Height: 10,
		Time:   time.Date(2026, 12, 19, 17, 0, 0, 0, time.UTC),
	})

	const channelID = "channel-0"
	require.NoError(t, testApp.BankKeeper.SetParams(ctx, banktypes.DefaultParams()))
	testApp.TransferKeeper.SetParams(ctx, ibctransfertypes.DefaultParams())
	testApp.IBCKeeper.ClientKeeper.SetParams(ctx, clienttypes.NewParams("07-tendermint"))
	testApp.IBCKeeper.ChannelKeeper.SetNextSequenceSend(ctx, ibctransfertypes.PortID, channelID, 1)
	testApp.IBCKeeper.ChannelKeeper.SetChannel(ctx, ibctransfertypes.PortID, channelID, channeltypes.Channel{
		State:          channeltypes.OPEN,
		Ordering:       channeltypes.UNORDERED,
		Counterparty:   channeltypes.NewCounterparty(ibctransfertypes.PortID, "channel-1"),
		ConnectionHops: []string{"connection-0"},
		Version:        ibctransfertypes.V1,
	})
	testApp.RateLimitKeeper.InitGenesis(ctx, *ratelimittypes.DefaultGenesis())

	// Fund sender with 100,000,000 uesi and total supply 1,000,000,000 uesi (1% cap = 10,000,000 uesi)
	senderStr, _ := makeTestAddr(0x55)
	senderBz, err := testApp.AuthKeeper.AddressCodec().StringToBytes(senderStr)
	require.NoError(t, err)
	receiverStr, _ := makeTestAddr(0x66)

	require.NoError(t, testApp.BankKeeper.MintCoins(ctx, "mint", sdk.NewCoins(sdk.NewCoin(ESIBondDenom, math.NewInt(1_000_000_000)))))
	require.NoError(t, testApp.BankKeeper.SendCoinsFromModuleToAccount(ctx, "mint", sdk.AccAddress(senderBz), sdk.NewCoins(sdk.NewCoin(ESIBondDenom, math.NewInt(100_000_000)))))

	govAddr := authtypes.NewModuleAddress(govtypes.ModuleName).String()
	rlMsgServer := ratelimitkeeper.NewMsgServerImpl(testApp.RateLimitKeeper)
	_, err = rlMsgServer.AddRateLimit(ctx, &ratelimittypes.MsgAddRateLimit{
		Signer:            govAddr,
		Denom:             ESIBondDenom,
		ChannelOrClientId: channelID,
		MaxPercentSend:    math.NewInt(1),
		MaxPercentRecv:    math.NewInt(1),
		DurationHours:     24,
	})
	require.NoError(t, err)

	// Send MsgTransfer for 15,000,000 uesi (> 1% cap of 10,000,000 uesi) through TransferKeeper.Transfer
	_, err = testApp.TransferKeeper.Transfer(ctx, ibctransfertypes.NewMsgTransfer(
		ibctransfertypes.PortID,
		channelID,
		sdk.NewCoin(ESIBondDenom, math.NewInt(15_000_000)),
		senderStr,
		receiverStr,
		clienttypes.ZeroHeight(),
		uint64(ctx.BlockTime().Add(time.Hour).UnixNano()),
		"",
	))
	require.Error(t, err, "over-limit IBC v1 MsgTransfer must be refused by rate-limiting middleware")
	require.ErrorIs(t, err, ratelimittypes.ErrQuotaExceeded)
}
