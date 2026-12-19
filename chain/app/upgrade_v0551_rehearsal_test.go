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
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
	"github.com/stretchr/testify/require"
)

func TestL20_UpgradeV0551RehearsalHandler(t *testing.T) {
	testApp := New(
		log.NewNopLogger(),
		dbm.NewMemDB(),
		nil,
		true,
		simtestutil.NewAppOptionsWithFlagHome(t.TempDir()),
	)

	// Both L18 (v0.55) and L20 (v0.55.1-rehearsal) upgrade handlers must be registered.
	require.True(t, testApp.UpgradeKeeper.HasHandler(UpgradeV055Name))
	require.True(t, testApp.UpgradeKeeper.HasHandler(UpgradeV0551RehearsalName))

	ctx := testApp.NewUncachedContext(false, cmtproto.Header{
		Height: 50,
		Time:   time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC),
	})

	// Seed supply and valid esistate (total_ever_minted, cliff, restricted addrs, validator pool).
	supply := math.NewInt(1_200_000_000_000_000)
	require.NoError(t, testApp.BankKeeper.MintCoins(ctx, "mint", sdk.NewCoins(sdk.NewCoin(ESIBondDenom, supply))))
	require.NoError(t, testApp.ESIStateKeeper.TotalEverMinted.Set(ctx, supply))
	cliffEnd := int64(1_800_000_000)
	require.NoError(t, testApp.ESIStateKeeper.VestingCliffEndTime.Set(ctx, cliffEnd))
	valDelAddr, _ := makeTestAddr(0x42)
	require.NoError(t, testApp.ESIStateKeeper.ValidatorDelegationAddr.Set(ctx, valDelAddr))

	fromVM := testApp.ModuleManager.GetVersionMap()
	newVM, err := testApp.v0551RehearsalUpgradeHandler(ctx, upgradetypes.Plan{
		Name:   UpgradeV0551RehearsalName,
		Height: 50,
	}, fromVM)
	require.NoError(t, err)
	require.Equal(t, fromVM, newVM)

	// Verify esistate survived unchanged.
	gotMinted, err := testApp.ESIStateKeeper.TotalEverMinted.Get(ctx)
	require.NoError(t, err)
	require.Equal(t, supply, gotMinted)
	gotCliff, err := testApp.ESIStateKeeper.VestingCliffEndTime.Get(ctx)
	require.NoError(t, err)
	require.Equal(t, cliffEnd, gotCliff)
	gotValDel, err := testApp.ESIStateKeeper.ValidatorDelegationAddr.Get(ctx)
	require.NoError(t, err)
	require.Equal(t, valDelAddr, gotValDel)

	// Invariant check: total_ever_minted exceeding hard cap must fail the rehearsal upgrade.
	require.NoError(t, testApp.ESIStateKeeper.TotalEverMinted.Set(ctx, MaxSupplyUesi.Add(math.OneInt())))
	_, err = testApp.v0551RehearsalUpgradeHandler(ctx, upgradetypes.Plan{
		Name:   UpgradeV0551RehearsalName,
		Height: 51,
	}, fromVM)
	require.Error(t, err)
	require.Contains(t, err.Error(), "hard cap")

	// Invariant check: total_ever_minted below current supply must fail the rehearsal upgrade.
	require.NoError(t, testApp.ESIStateKeeper.TotalEverMinted.Set(ctx, supply.Sub(math.OneInt())))
	_, err = testApp.v0551RehearsalUpgradeHandler(ctx, upgradetypes.Plan{
		Name:   UpgradeV0551RehearsalName,
		Height: 52,
	}, fromVM)
	require.Error(t, err)
	require.Contains(t, err.Error(), "current supply")
}

// TestL25_RehearsalUpgradeFailsClosedWhenTotalEverMintedMissing verifies L25:
// verifyESIStateForRehearsal and v0551RehearsalUpgradeHandler must return a fatal
// error (never nil) when total_ever_minted is missing from the esistate store.
func TestL25_RehearsalUpgradeFailsClosedWhenTotalEverMintedMissing(t *testing.T) {
	testApp := New(
		log.NewNopLogger(),
		dbm.NewMemDB(),
		nil,
		true,
		simtestutil.NewAppOptionsWithFlagHome(t.TempDir()),
	)
	ctx := testApp.NewUncachedContext(false, cmtproto.Header{
		Height: 55,
		Time:   time.Date(2026, 12, 19, 16, 0, 0, 0, time.UTC),
	})

	// Do NOT set TotalEverMinted in ESIStateKeeper
	err := testApp.verifyESIStateForRehearsal(ctx, UpgradeV0551RehearsalName)
	require.Error(t, err, "missing total_ever_minted must be a fatal error during rehearsal upgrade")
	require.ErrorIs(t, err, ErrTotalEverMintedNotInitialized)

	fromVM := testApp.ModuleManager.GetVersionMap()
	_, err = testApp.v0551RehearsalUpgradeHandler(ctx, upgradetypes.Plan{
		Name:   UpgradeV0551RehearsalName,
		Height: 55,
	}, fromVM)
	require.Error(t, err)
	require.ErrorIs(t, err, ErrTotalEverMintedNotInitialized)
}
