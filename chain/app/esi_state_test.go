package app

import (
	"encoding/json"
	"testing"

	sdkmath "cosmossdk.io/math"
	"cosmossdk.io/log/v2"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/runtime"
	"github.com/stretchr/testify/require"
)

func testTreasuryAddr() string { a, _ := makeTestAddr(0x44); return a }

func TestESIState_ExportImportPreservesTotalEverMintedAfterBurn(t *testing.T) {
	genesis := testESI(1_200_000_000)
	const bpy uint64 = 100
	env1 := newMintTestEnv(t, genesis, bpy, true)

	// Initialize genesis on chain 1
	mod1 := NewESIStateAppModule(env1.stateKeeper)
	initBz, err := json.Marshal(validTestESIStateGenesis("0"))
	require.NoError(t, err)
	mod1.InitGenesis(env1.ctx, nil, initBz)

	// Mint 5 blocks
	for i := 0; i < 5; i++ {
		require.NoError(t, env1.mintFn(env1.ctx, &env1.keeper))
	}
	emitted := env1.bank.get(env1.bank.everMinted, testUesi)
	require.True(t, emitted.IsPositive())
	expectedEverMinted := genesis.Add(emitted)

	// Burn 200M ESI from circulating supply
	burnAmt := testESI(200_000_000)
	env1.bank.supply[testUesi] = env1.bank.supply[testUesi].Sub(burnAmt)
	postBurnSupply := env1.bank.supply[testUesi]
	require.True(t, postBurnSupply.LT(expectedEverMinted))

	// Export genesis JSON from chain 1
	exportedRaw := mod1.ExportGenesis(env1.ctx, nil)
	require.NoError(t, mod1.ValidateGenesis(nil, nil, exportedRaw))

	var exportedGen ESIStateGenesis
	require.NoError(t, json.Unmarshal(exportedRaw, &exportedGen))
	require.Equal(t, expectedEverMinted.String(), exportedGen.TotalEverMinted)

	// Re-import into a completely fresh state/store with postBurnSupply
	env2 := newMintTestEnv(t, postBurnSupply, bpy, true)
	mod2 := NewESIStateAppModule(env2.stateKeeper)
	mod2.InitGenesis(env2.ctx, nil, exportedRaw)

	// Confirm total_ever_minted is unchanged after re-import
	importedEver, found, err := env2.stateKeeper.GetTotalEverMinted(env2.ctx)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, expectedEverMinted, importedEver)

	// Confirm next block mints based on importedEver (NOT postBurnSupply), so burned ESI is never re-minted
	require.NoError(t, env2.mintFn(env2.ctx, &env2.keeper))
	expectedRem := MaxSupplyUesi.Sub(expectedEverMinted)
	expectedNextMint := sdkmath.LegacyNewDecFromInt(expectedRem).Mul(EmissionRatePerYear).
		QuoInt(sdkmath.NewIntFromUint64(bpy)).TruncateInt()
	require.Equal(t, expectedNextMint, env2.bank.get(env2.bank.everMinted, testUesi))

	afterEver, found, err := env2.stateKeeper.GetTotalEverMinted(env2.ctx)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, expectedEverMinted.Add(expectedNextMint), afterEver)
}

func TestESIState_ExportImportAtCapAfterBurnStillMintsZero(t *testing.T) {
	origRate := EmissionRatePerYear
	EmissionRatePerYear = sdkmath.LegacyNewDec(2)
	defer func() { EmissionRatePerYear = origRate }()

	env1 := newMintTestEnv(t, MaxSupplyUesi.Sub(sdkmath.NewInt(100)), 1, true)
	mod1 := NewESIStateAppModule(env1.stateKeeper)
	initBz, err := json.Marshal(validTestESIStateGenesis("0"))
	require.NoError(t, err)
	mod1.InitGenesis(env1.ctx, nil, initBz)

	require.NoError(t, env1.mintFn(env1.ctx, &env1.keeper))
	// Burn 500M ESI after hitting 1.5B cap
	env1.bank.supply[testUesi] = env1.bank.supply[testUesi].Sub(testESI(500_000_000))
	exportedRaw := mod1.ExportGenesis(env1.ctx, nil)

	// Import into fresh chain with reduced post-burn supply
	env2 := newMintTestEnv(t, env1.bank.supply[testUesi], 1, true)
	mod2 := NewESIStateAppModule(env2.stateKeeper)
	mod2.InitGenesis(env2.ctx, nil, exportedRaw)

	// Must still mint 0 forever
	for i := 0; i < 5; i++ {
		require.NoError(t, env2.mintFn(env2.ctx, &env2.keeper))
	}
	require.True(t, env2.bank.get(env2.bank.everMinted, testUesi).IsZero())
}


func validTestESIStateGenesis(totalEverMinted string) ESIStateGenesis {
	a1, _ := makeTestAddr(0x11)
	a2, _ := makeTestAddr(0x22)
	a3, _ := makeTestAddr(0x33)
	a4, _ := makeTestAddr(0x66)
	vd, _ := makeTestAddr(0x55)
	return ESIStateGenesis{
		TotalEverMinted:            totalEverMinted,
		VestingCliffEndTime:        1797638400, // 2026-12-19T00:00:00Z
		VestingRestrictedAddresses: []string{a1, a2, a3, a4},
		ValidatorDelegationAddress: vd,
		TreasuryAddress:            testTreasuryAddr(),
		OnChainFivePctCapEnabled:   false,
	}
}

func TestESIState_GenesisImportValidation(t *testing.T) {
	supply := testESI(1_200_000_000)

	t.Run("rejects_less_than_current_supply", func(t *testing.T) {
		env := newMintTestEnv(t, supply, 100, true)
		err := env.stateKeeper.InitGenesis(env.ctx, validTestESIStateGenesis(supply.Sub(sdkmath.NewInt(1)).String()))
		require.ErrorContains(t, err, "is less than current supply")
	})

	t.Run("rejects_greater_than_max_supply", func(t *testing.T) {
		env := newMintTestEnv(t, supply, 100, true)
		err := env.stateKeeper.InitGenesis(env.ctx, validTestESIStateGenesis(MaxSupplyUesi.Add(sdkmath.NewInt(1)).String()))
		require.ErrorContains(t, err, "exceeds hard cap")
	})

	t.Run("rejects_negative_and_invalid_strings", func(t *testing.T) {
		env := newMintTestEnv(t, supply, 100, true)
		require.ErrorContains(t, env.stateKeeper.InitGenesis(env.ctx, validTestESIStateGenesis("-1")), "invalid total_ever_minted")
		require.ErrorContains(t, env.stateKeeper.InitGenesis(env.ctx, validTestESIStateGenesis("abc")), "invalid total_ever_minted")
	})

	t.Run("rejects_current_supply_above_cap", func(t *testing.T) {
		env := newMintTestEnv(t, MaxSupplyUesi.Add(sdkmath.NewInt(1)), 100, true)
		err := env.stateKeeper.InitGenesis(env.ctx, validTestESIStateGenesis("0"))
		require.ErrorContains(t, err, "current genesis supply")
	})

	t.Run("fresh_genesis_zero_or_empty_initializes_to_current_supply", func(t *testing.T) {
		for _, raw := range []string{"", "0"} {
			env := newMintTestEnv(t, supply, 100, true)
			require.NoError(t, env.stateKeeper.InitGenesis(env.ctx, validTestESIStateGenesis(raw)))
			got, found, err := env.stateKeeper.GetTotalEverMinted(env.ctx)
			require.NoError(t, err)
			require.True(t, found)
			require.Equal(t, supply, got)
		}
	})

	t.Run("L32_rejects_missing_esistate_config_at_genesis", func(t *testing.T) {
		env := newMintTestEnv(t, supply, 100, true)
		// Missing vesting_cliff_end_time
		g1 := validTestESIStateGenesis(supply.String())
		g1.VestingCliffEndTime = 0
		require.ErrorContains(t, env.stateKeeper.InitGenesis(env.ctx, g1), "vesting_cliff_end_time")

		// Missing vesting_restricted_addresses
		g2 := validTestESIStateGenesis(supply.String())
		g2.VestingRestrictedAddresses = nil
		require.ErrorContains(t, env.stateKeeper.InitGenesis(env.ctx, g2), "vesting_restricted_addresses")

		// Missing validator_delegation_address
		g3 := validTestESIStateGenesis(supply.String())
		g3.ValidatorDelegationAddress = ""
		require.ErrorContains(t, env.stateKeeper.InitGenesis(env.ctx, g3), "validator_delegation_address")

		// DefaultESIStateGenesis must fail Validate() so an unconfigured chain refuses to start
		require.Error(t, DefaultESIStateGenesis().Validate())
	})

	t.Run("module_init_genesis_panics_on_invalid_json_or_bounds", func(t *testing.T) {
		env := newMintTestEnv(t, supply, 100, true)
		mod := NewESIStateAppModule(env.stateKeeper)
		require.Panics(t, func() {
			mod.InitGenesis(env.ctx, nil, json.RawMessage("{not-json"))
		})
		require.Panics(t, func() {
			mod.InitGenesis(env.ctx, nil, json.RawMessage(`{"total_ever_minted":"100"}`))
		})
		require.Panics(t, func() {
			mod.InitGenesis(env.ctx, nil, json.RawMessage(`{"total_ever_minted":"9999999999999999999"}`))
		})
	})

	t.Run("validate_genesis_checks", func(t *testing.T) {
		mod := NewESIStateAppModule(nil)
		// L32: empty genesis and unconfigured DefaultGenesis must fail ValidateGenesis
		require.Error(t, mod.ValidateGenesis(nil, nil, nil))
		require.Error(t, mod.ValidateGenesis(nil, nil, mod.DefaultGenesis(nil)))
		require.Error(t, mod.ValidateGenesis(nil, nil, json.RawMessage("{bad")))
		require.Error(t, mod.ValidateGenesis(nil, nil, json.RawMessage(`{"total_ever_minted":"1500000000000001"}`)))

		// Valid fully configured esistate genesis passes
		validBz, err := json.Marshal(validTestESIStateGenesis(supply.String()))
		require.NoError(t, err)
		require.NoError(t, mod.ValidateGenesis(nil, nil, validBz))
	})

	t.Run("set_total_ever_minted_guards", func(t *testing.T) {
		env := newMintTestEnv(t, supply, 100, true)
		require.Error(t, env.stateKeeper.SetTotalEverMinted(env.ctx, sdkmath.NewInt(-1)))
		require.Error(t, env.stateKeeper.SetTotalEverMinted(env.ctx, MaxSupplyUesi.Add(sdkmath.NewInt(1))))
	})
}

// TestL25_ExportGenesisFailsClosedWhenTotalEverMintedMissing verifies F-13 / L25:
// ExportGenesis (including partial --modules-to-export) must return a fatal error
// wrapping ErrTotalEverMintedNotInitialized rather than silently exporting "0"
// when total_ever_minted is absent from the esistate KVStore.
func TestL25_ExportGenesisFailsClosedWhenTotalEverMintedMissing(t *testing.T) {
	env := newMintTestEnv(t, testESI(1_200_000_000), 100, false)
	_, err := env.stateKeeper.ExportGenesis(env.ctx)
	require.Error(t, err, "ExportGenesis must fail closed when total_ever_minted is missing")
	require.ErrorIs(t, err, ErrTotalEverMintedNotInitialized)

	// AppModule.ExportGenesis must panic (fail closed) on missing total_ever_minted
	mod := NewESIStateAppModule(env.stateKeeper)
	require.Panics(t, func() {
		mod.ExportGenesis(env.ctx, nil)
	})
}

// TestL25_SetTotalEverMintedMonotonic verifies Item 12 / L25 extended:
// SetTotalEverMinted must refuse any value lower than the already-stored total_ever_minted,
// while still allowing equal or strictly increasing values up to MaxSupplyUesi.
func TestL25_SetTotalEverMintedMonotonic(t *testing.T) {
	initial := testESI(1_200_000_000)
	env := newMintTestEnv(t, initial, 100, true)

	// Equal value is allowed (idempotent).
	require.NoError(t, env.stateKeeper.SetTotalEverMinted(env.ctx, initial))

	// Higher value (within cap) is allowed.
	higher := initial.Add(testESI(100))
	require.NoError(t, env.stateKeeper.SetTotalEverMinted(env.ctx, higher))

	// Decreasing back to initial (or any lower value) must fail.
	err := env.stateKeeper.SetTotalEverMinted(env.ctx, initial)
	require.Error(t, err, "SetTotalEverMinted must reject values lower than the stored total")
	require.Contains(t, err.Error(), "monotonic")

	err = env.stateKeeper.SetTotalEverMinted(env.ctx, higher.Sub(sdkmath.NewInt(1)))
	require.Error(t, err, "SetTotalEverMinted must reject even a 1 uesi decrease")

	// Stored value must remain unchanged at higher.
	got, found, err := env.stateKeeper.GetTotalEverMinted(env.ctx)
	require.NoError(t, err)
	require.True(t, found)
	require.True(t, got.Equal(higher), "expected stored total_ever_minted %s, got %s", higher, got)
}

// TestL25_SetCustomAnteHandlerPanicsOnNilBaseAnte verifies Item 12 / L25 extended:
// setCustomAnteHandler must refuse to start (panic) if the base SDK AnteHandler is nil
// rather than silently skipping SDK signature/fee/nonce verification.
func TestL25_SetCustomAnteHandlerPanicsOnNilBaseAnte(t *testing.T) {
	bApp := baseapp.NewBaseApp("esichain-test", log.NewNopLogger(), dbm.NewMemDB(), nil)
	testApp := &App{
		App: &runtime.App{BaseApp: bApp},
	}
	require.Nil(t, testApp.AnteHandler(), "fresh BaseApp should have nil AnteHandler")
	require.PanicsWithValue(
		t,
		"esichain: base AnteHandler is nil; refusing to start without SDK ante verification (L25)",
		func() {
			testApp.setCustomAnteHandler()
		},
	)
}

// TestL25_CounterResetAfterBurnHaltsAndNeverRebuildsToReducedSupply verifies Item 15 / L25:
// Initial 1.2B ESI supply -> burn 100M ESI -> supply is now 1.1B ESI -> delete/omit
// total_ever_minted counter -> next mint / block / ExportGenesis MUST halt with a fatal
// error wrapping ErrTotalEverMintedNotInitialized and NEVER rebuild total_ever_minted to 1.1B.
func TestL25_CounterResetAfterBurnHaltsAndNeverRebuildsToReducedSupply(t *testing.T) {
	initial := testESI(1_200_000_000)
	burnAmt := testESI(100_000_000)
	reducedSupply := initial.Sub(burnAmt) // 1.1B ESI

	env := newMintTestEnv(t, initial, 100, true)

	// Confirm total_ever_minted starts at 1.2B ESI.
	got, found, err := env.stateKeeper.GetTotalEverMinted(env.ctx)
	require.NoError(t, err)
	require.True(t, found)
	require.True(t, got.Equal(initial))

	// Burn 100M ESI so current bank supply drops to 1.1B ESI.
	env.bank.supply[testUesi] = reducedSupply
	require.True(t, env.bank.GetSupply(env.ctx, testUesi).Amount.Equal(reducedSupply))

	// Simulate counter deletion / corruption by removing total_ever_minted from esistate KVStore.
	require.NoError(t, env.stateKeeper.TotalEverMinted.Remove(env.ctx))
	_, found, err = env.stateKeeper.GetTotalEverMinted(env.ctx)
	require.NoError(t, err)
	require.False(t, found)

	// Next block mint MUST halt with a fatal error and mint 0 tokens.
	err = env.mintFn(env.ctx, &env.keeper)
	require.Error(t, err, "ESICappedMintFn must fail closed when total_ever_minted is deleted after a burn")
	require.ErrorIs(t, err, ErrTotalEverMintedNotInitialized)
	require.True(t, env.bank.get(env.bank.everMinted, testUesi).IsZero(), "no tokens may be minted when counter is missing")

	// Counter MUST remain absent — NEVER silently rebuilt to the reduced 1.1B supply.
	_, foundAfter, err := env.stateKeeper.GetTotalEverMinted(env.ctx)
	require.NoError(t, err)
	require.False(t, foundAfter, "total_ever_minted must NEVER be rebuilt from reduced post-burn supply (1.1B)")

	// ExportGenesis MUST also fail closed.
	_, err = env.stateKeeper.ExportGenesis(env.ctx)
	require.ErrorIs(t, err, ErrTotalEverMintedNotInitialized)
}
