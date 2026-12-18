package app

import (
	"context"
	"errors"
	"testing"
	"time"

	sdkmath "cosmossdk.io/math"
	storetypes "cosmossdk.io/store/types"
	"github.com/cosmos/cosmos-sdk/runtime"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/cosmos/cosmos-sdk/x/mint"
	mintkeeper "github.com/cosmos/cosmos-sdk/x/mint/keeper"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	"github.com/stretchr/testify/require"
)

const testUesi = "uesi"

var testOneESI = sdkmath.NewInt(1_000_000)

func testESI(n int64) sdkmath.Int { return sdkmath.NewInt(n).Mul(testOneESI) }

type mockBankKeeper struct {
	supply        map[string]sdkmath.Int
	everMinted    map[string]sdkmath.Int
	feeCollector  sdk.Coins
	mintErr       error
	sendModuleErr error
}

func newMockBankKeeper() *mockBankKeeper {
	return &mockBankKeeper{
		supply:     map[string]sdkmath.Int{},
		everMinted: map[string]sdkmath.Int{},
	}
}

func (b *mockBankKeeper) get(m map[string]sdkmath.Int, denom string) sdkmath.Int {
	if v, ok := m[denom]; ok {
		return v
	}
	return sdkmath.ZeroInt()
}

func (b *mockBankKeeper) MintCoins(_ context.Context, _ string, amt sdk.Coins) error {
	if b.mintErr != nil {
		return b.mintErr
	}
	for _, c := range amt {
		b.supply[c.Denom] = b.get(b.supply, c.Denom).Add(c.Amount)
		b.everMinted[c.Denom] = b.get(b.everMinted, c.Denom).Add(c.Amount)
	}
	return nil
}

func (b *mockBankKeeper) SendCoinsFromModuleToModule(_ context.Context, _, _ string, amt sdk.Coins) error {
	if b.sendModuleErr != nil {
		return b.sendModuleErr
	}
	b.feeCollector = b.feeCollector.Add(amt...)
	return nil
}

func (b *mockBankKeeper) SendCoinsFromModuleToAccount(context.Context, string, sdk.AccAddress, sdk.Coins) error {
	return nil
}

type mockStakingKeeper struct {
	bank      *mockBankKeeper
	bondDenom string
	supplyErr error
}

func (s *mockStakingKeeper) StakingTokenSupply(context.Context) (sdkmath.Int, error) {
	if s.supplyErr != nil {
		return sdkmath.ZeroInt(), s.supplyErr
	}
	return s.bank.get(s.bank.supply, s.bondDenom), nil
}

func (s *mockStakingKeeper) BondedRatio(context.Context) (sdkmath.LegacyDec, error) {
	return sdkmath.LegacyZeroDec(), nil
}

type mockAccountKeeper struct{}

func (mockAccountKeeper) GetModuleAddress(name string) sdk.AccAddress {
	return authtypes.NewModuleAddress(name)
}

func (mockAccountKeeper) SetModuleAccount(context.Context, sdk.ModuleAccountI) {}

func (mockAccountKeeper) GetModuleAccount(_ context.Context, name string) sdk.ModuleAccountI {
	return authtypes.NewEmptyModuleAccount(name, authtypes.Minter)
}

type mintTestEnv struct {
	ctx      sdk.Context
	storeKey storetypes.StoreKey
	keeper   mintkeeper.Keeper
	bank     *mockBankKeeper
	staking  *mockStakingKeeper
	mintFn   mintkeeper.MintFn
}

func newMintTestEnv(t *testing.T, initialSupply sdkmath.Int, blocksPerYear uint64, initState bool) *mintTestEnv {
	t.Helper()
	key := storetypes.NewKVStoreKey(minttypes.StoreKey)
	tctx := testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("transient_mint_test"))
	enc := moduletestutil.MakeTestEncodingConfig(mint.AppModuleBasic{})

	bank := newMockBankKeeper()
	bank.supply[testUesi] = initialSupply
	staking := &mockStakingKeeper{bank: bank, bondDenom: testUesi}

	k := mintkeeper.NewKeeper(
		enc.Codec,
		runtime.NewKVStoreService(key),
		staking,
		mockAccountKeeper{},
		bank,
		authtypes.FeeCollectorName,
		authtypes.NewModuleAddress("gov").String(),
	)

	if initState {
		p := minttypes.DefaultParams()
		p.MintDenom = testUesi
		p.BlocksPerYear = blocksPerYear
		require.NoError(t, k.Params.Set(tctx.Ctx, p))
		require.NoError(t, k.Minter.Set(tctx.Ctx, minttypes.DefaultInitialMinter()))
	}

	return &mintTestEnv{
		ctx:      tctx.Ctx.WithBlockTime(time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)),
		storeKey: key,
		keeper:   k,
		bank:     bank,
		staking:  staking,
		mintFn:   ESICappedMintFn(func() storetypes.StoreKey { return key }),
	}
}

func TestESICappedMintFn_NormalMintingAndMath(t *testing.T) {
	genesis := testESI(1_200_000_000) // 1.2B ESI
	const bpy uint64 = 15_768_000     // 2s blocks
	env := newMintTestEnv(t, genesis, bpy, true)

	require.NoError(t, env.mintFn(env.ctx, &env.keeper))

	// Expected first-block annual provisions: 12.5% of 300M ESI = 37.5M ESI (37_500_000_000_000 uesi)
	expectedAnnual := sdkmath.LegacyNewDecFromInt(testESI(300_000_000)).Mul(EmissionRatePerYear)
	expectedBlockAmt := expectedAnnual.QuoInt(sdkmath.NewIntFromUint64(bpy)).TruncateInt()
	expectedInflation := expectedAnnual.QuoInt(genesis)

	minter, err := env.keeper.Minter.Get(env.ctx)
	require.NoError(t, err)
	require.True(t, expectedAnnual.Equal(minter.AnnualProvisions), "annual provisions mismatch")
	require.True(t, expectedInflation.Equal(minter.Inflation), "inflation mismatch")

	minted := env.bank.get(env.bank.everMinted, testUesi)
	require.Equal(t, expectedBlockAmt, minted)
	require.Equal(t, genesis.Add(expectedBlockAmt), env.bank.get(env.bank.supply, testUesi))
	require.Equal(t, sdk.NewCoins(sdk.NewCoin(testUesi, expectedBlockAmt)), env.bank.feeCollector)
}

func TestESICappedMintFn_SupplyMonotonicityAndDecay(t *testing.T) {
	genesis := testESI(1_200_000_000)
	const bpy uint64 = 100
	env := newMintTestEnv(t, genesis, bpy, true)

	prevSupply := genesis
	prevBlockMint := sdkmath.NewInt(0)
	for i := 0; i < 50; i++ {
		before := env.bank.get(env.bank.supply, testUesi)
		require.NoError(t, env.mintFn(env.ctx, &env.keeper))
		after := env.bank.get(env.bank.supply, testUesi)
		blockMint := after.Sub(before)

		require.True(t, after.GTE(prevSupply), "supply must be monotonic non-decreasing")
		require.True(t, after.LTE(MaxSupplyUesi), "supply must never exceed MaxSupplyUesi")
		if i > 0 {
			require.True(t, blockMint.LTE(prevBlockMint), "per-block emission must decay monotonically")
		}
		prevSupply = after
		prevBlockMint = blockMint
	}
}

func TestESICappedMintFn_ApproachingCapAndZeroTruncation(t *testing.T) {
	// Remaining is 5 uesi with bpy=1000 -> annual = 0.625 uesi, per-block truncates to 0.
	nearCap := MaxSupplyUesi.Sub(sdkmath.NewInt(5))
	env := newMintTestEnv(t, nearCap, 1000, true)

	for i := 0; i < 20; i++ {
		require.NoError(t, env.mintFn(env.ctx, &env.keeper))
	}
	require.Equal(t, nearCap, env.bank.get(env.bank.supply, testUesi))
	require.True(t, env.bank.get(env.bank.everMinted, testUesi).IsZero())
}

func TestESICappedMintFn_AtAndAboveCapMintsZero(t *testing.T) {
	for _, tc := range []struct {
		name   string
		supply sdkmath.Int
	}{
		{name: "exact_cap", supply: MaxSupplyUesi},
		{name: "above_cap", supply: MaxSupplyUesi.Add(testOneESI)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := newMintTestEnv(t, tc.supply, 1000, true)
			require.NoError(t, env.mintFn(env.ctx, &env.keeper))

			minter, err := env.keeper.Minter.Get(env.ctx)
			require.NoError(t, err)
			require.True(t, minter.Inflation.IsZero())
			require.True(t, minter.AnnualProvisions.IsZero())
			require.True(t, env.bank.get(env.bank.everMinted, testUesi).IsZero())
			require.Equal(t, tc.supply, env.bank.get(env.bank.supply, testUesi))
		})
	}
}

func TestESICappedMintFn_ClampToRemaining(t *testing.T) {
	// Exercise the defensive amt.GT(remaining) clamp when EmissionRatePerYear > 1 with bpy=1.
	origRate := EmissionRatePerYear
	EmissionRatePerYear = sdkmath.LegacyNewDec(2)
	defer func() { EmissionRatePerYear = origRate }()

	rem := sdkmath.NewInt(100)
	env := newMintTestEnv(t, MaxSupplyUesi.Sub(rem), 1, true)
	require.NoError(t, env.mintFn(env.ctx, &env.keeper))
	require.Equal(t, MaxSupplyUesi, env.bank.get(env.bank.supply, testUesi))
	require.Equal(t, rem, env.bank.get(env.bank.everMinted, testUesi))
}

func TestESICappedMintFn_ZeroInitialSupplyDoesNotDivideByZero(t *testing.T) {
	env := newMintTestEnv(t, sdkmath.ZeroInt(), 1000, true)
	require.NoError(t, env.mintFn(env.ctx, &env.keeper))

	minter, err := env.keeper.Minter.Get(env.ctx)
	require.NoError(t, err)
	require.True(t, minter.AnnualProvisions.IsPositive())
	require.True(t, env.bank.get(env.bank.everMinted, testUesi).IsPositive())
}

func TestESICappedMintFn_ErrorPaths(t *testing.T) {
	t.Run("missing_minter", func(t *testing.T) {
		env := newMintTestEnv(t, testESI(1_200_000_000), 1000, false)
		require.Error(t, env.mintFn(env.ctx, &env.keeper))
	})

	t.Run("missing_params", func(t *testing.T) {
		env := newMintTestEnv(t, testESI(1_200_000_000), 1000, false)
		require.NoError(t, env.keeper.Minter.Set(env.ctx, minttypes.DefaultInitialMinter()))
		require.Error(t, env.mintFn(env.ctx, &env.keeper))
	})

	t.Run("staking_supply_error", func(t *testing.T) {
		env := newMintTestEnv(t, testESI(1_200_000_000), 1000, true)
		env.staking.supplyErr = errors.New("staking store failure")
		require.ErrorContains(t, env.mintFn(env.ctx, &env.keeper), "staking store failure")
	})

	t.Run("mint_coins_error", func(t *testing.T) {
		env := newMintTestEnv(t, testESI(1_200_000_000), 1000, true)
		env.bank.mintErr = errors.New("bank mint failure")
		require.ErrorContains(t, env.mintFn(env.ctx, &env.keeper), "bank mint failure")
	})

	t.Run("add_collected_fees_error", func(t *testing.T) {
		env := newMintTestEnv(t, testESI(1_200_000_000), 1000, true)
		env.bank.sendModuleErr = errors.New("fee collector failure")
		require.ErrorContains(t, env.mintFn(env.ctx, &env.keeper), "fee collector failure")
	})
}

func TestPhase1ModuleAccountPermissions(t *testing.T) {
	perms := GetMaccPerms()
	var minters []string
	for name, ps := range perms {
		for _, p := range ps {
			if p == authtypes.Minter {
				minters = append(minters, name)
			}
		}
	}
	require.ElementsMatch(t, []string{"mint", "transfer"}, minters)
	// Confirm removed Phase 2 / unneeded modules are absent from module account permissions
	require.NotContains(t, perms, "nft")
	require.NotContains(t, perms, "interchainaccounts")
}

func TestESICappedMintFn_BurnDoesNotAllowRemintingMidEmission(t *testing.T) {
	genesis := testESI(1_200_000_000)
	const bpy uint64 = 100
	env := newMintTestEnv(t, genesis, bpy, true)

	// Block 1: initializes total_ever_minted = genesis, then mints block1Amt.
	require.NoError(t, env.mintFn(env.ctx, &env.keeper))
	block1Amt := env.bank.get(env.bank.everMinted, testUesi)
	require.True(t, block1Amt.IsPositive())

	ever1, found, err := GetTotalEverMinted(env.ctx, env.storeKey)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, genesis.Add(block1Amt), ever1)

	// Simulate burning 100,000,000 ESI from current supply.
	burnAmt := testESI(100_000_000)
	env.bank.supply[testUesi] = env.bank.supply[testUesi].Sub(burnAmt)

	// Block 2: remaining MUST be computed from MaxSupplyUesi - ever1, NOT MaxSupplyUesi - currentSupply.
	require.NoError(t, env.mintFn(env.ctx, &env.keeper))
	expectedRem := MaxSupplyUesi.Sub(ever1)
	expectedAnnual := sdkmath.LegacyNewDecFromInt(expectedRem).Mul(EmissionRatePerYear)
	expectedBlock2Amt := expectedAnnual.QuoInt(sdkmath.NewIntFromUint64(bpy)).TruncateInt()

	totalEmitted := env.bank.get(env.bank.everMinted, testUesi)
	require.Equal(t, block1Amt.Add(expectedBlock2Amt), totalEmitted)

	ever2, found, err := GetTotalEverMinted(env.ctx, env.storeKey)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, ever1.Add(expectedBlock2Amt), ever2)
}

func TestESICappedMintFn_BurnAtCapNeverRemints(t *testing.T) {
	// Start 500 uesi below cap with bpy=1 and rate=2 so block 1 hits the exact 1.5B cap.
	origRate := EmissionRatePerYear
	EmissionRatePerYear = sdkmath.LegacyNewDec(2)
	defer func() { EmissionRatePerYear = origRate }()

	rem := sdkmath.NewInt(500)
	env := newMintTestEnv(t, MaxSupplyUesi.Sub(rem), 1, true)
	require.NoError(t, env.mintFn(env.ctx, &env.keeper))

	ever, found, err := GetTotalEverMinted(env.ctx, env.storeKey)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, MaxSupplyUesi, ever)
	require.Equal(t, rem, env.bank.get(env.bank.everMinted, testUesi))

	// Burn 500,000,000 ESI after reaching the 1.5B cap.
	env.bank.supply[testUesi] = env.bank.supply[testUesi].Sub(testESI(500_000_000))

	// Subsequent blocks must mint 0 forever.
	for i := 0; i < 10; i++ {
		require.NoError(t, env.mintFn(env.ctx, &env.keeper))
	}
	require.Equal(t, rem, env.bank.get(env.bank.everMinted, testUesi))
	minter, err := env.keeper.Minter.Get(env.ctx)
	require.NoError(t, err)
	require.True(t, minter.Inflation.IsZero())
	require.True(t, minter.AnnualProvisions.IsZero())
}

func TestESICappedMintFn_MultiBlockStatePersistence(t *testing.T) {
	genesis := testESI(1_200_000_000)
	const bpy uint64 = 100
	env := newMintTestEnv(t, genesis, bpy, true)

	for i := 0; i < 25; i++ {
		require.NoError(t, env.mintFn(env.ctx, &env.keeper))
	}
	ever, found, err := GetTotalEverMinted(env.ctx, env.storeKey)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, genesis.Add(env.bank.get(env.bank.everMinted, testUesi)), ever)
	require.True(t, ever.LTE(MaxSupplyUesi))
}

func TestESICappedMintFn_StoreKeyAndCorruptStateErrors(t *testing.T) {
	t.Run("nil_store_key", func(t *testing.T) {
		env := newMintTestEnv(t, testESI(1_200_000_000), 1000, true)
		nilFn := ESICappedMintFn(func() storetypes.StoreKey { return nil })
		require.ErrorContains(t, nilFn(env.ctx, &env.keeper), "mint store key is nil")
	})

	t.Run("corrupt_persisted_total", func(t *testing.T) {
		env := newMintTestEnv(t, testESI(1_200_000_000), 1000, true)
		env.ctx.KVStore(env.storeKey).Set(TotalEverMintedKey, []byte("not-a-number"))
		require.ErrorContains(t, env.mintFn(env.ctx, &env.keeper), "invalid persisted total_ever_minted")
	})
}
