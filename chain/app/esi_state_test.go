package app

import (
	"encoding/json"
	"testing"

	sdkmath "cosmossdk.io/math"
	"github.com/stretchr/testify/require"
)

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
	a4, _ := makeTestAddr(0x44)
	vd, _ := makeTestAddr(0x55)
	return ESIStateGenesis{
		TotalEverMinted:            totalEverMinted,
		VestingCliffEndTime:        1797638400, // 2026-12-19T00:00:00Z
		VestingRestrictedAddresses: []string{a1, a2, a3, a4},
		ValidatorDelegationAddress: vd,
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
