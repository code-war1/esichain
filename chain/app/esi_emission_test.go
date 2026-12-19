package app

import (
	"context"
	"errors"
	"testing"
	"time"

	sdkmath "cosmossdk.io/math"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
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

func (b *mockBankKeeper) GetSupply(_ context.Context, denom string) sdk.Coin {
	return sdk.NewCoin(denom, b.get(b.supply, denom))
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
	ctx         sdk.Context
	mintKey     storetypes.StoreKey
	stateKey    storetypes.StoreKey
	keeper      mintkeeper.Keeper
	stateKeeper *ESIStateKeeper
	bank        *mockBankKeeper
	staking     *mockStakingKeeper
	mintFn      mintkeeper.MintFn
}

func newMintTestEnv(t *testing.T, initialSupply sdkmath.Int, blocksPerYear uint64, initState bool) *mintTestEnv {
	t.Helper()
	mintKey := storetypes.NewKVStoreKey(minttypes.StoreKey)
	stateKey := storetypes.NewKVStoreKey(ESIStateStoreKey)
	tctx := testutil.DefaultContextWithKeys(
		map[string]*storetypes.KVStoreKey{
			minttypes.StoreKey: mintKey,
			ESIStateStoreKey:   stateKey,
		},
		map[string]*storetypes.TransientStoreKey{
			"transient_mint_test": storetypes.NewTransientStoreKey("transient_mint_test"),
		},
		nil,
	)
	enc := moduletestutil.MakeTestEncodingConfig(mint.AppModuleBasic{})

	bank := newMockBankKeeper()
	bank.supply[testUesi] = initialSupply
	staking := &mockStakingKeeper{bank: bank, bondDenom: testUesi}
	k := mintkeeper.NewKeeper(
		enc.Codec,
		runtime.NewKVStoreService(mintKey),
		staking,
		mockAccountKeeper{},
		bank,
		authtypes.FeeCollectorName,
		authtypes.NewModuleAddress("gov").String(),
	)
	stateKeeper := NewESIStateKeeper(runtime.NewKVStoreService(stateKey), bank)

	if initState {
		p := minttypes.DefaultParams()
		p.MintDenom = testUesi
		p.BlocksPerYear = blocksPerYear
		require.NoError(t, k.Params.Set(tctx, p))
		require.NoError(t, k.Minter.Set(tctx, minttypes.DefaultInitialMinter()))
		if initialSupply.LTE(MaxSupplyUesi) {
			require.NoError(t, stateKeeper.SetTotalEverMinted(tctx, initialSupply))
		}
	}

	return &mintTestEnv{
		ctx:         tctx.WithBlockTime(time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)),
		mintKey:     mintKey,
		stateKey:    stateKey,
		keeper:      k,
		stateKeeper: stateKeeper,
		bank:        bank,
		staking:     staking,
		mintFn:      ESICappedMintFn(func() *ESIStateKeeper { return stateKeeper }),
	}
}

func TestESICappedMintFn_NormalMintingAndMath(t *testing.T) {
	genesis := testESI(1_200_000_000) // 1.2B ESI
	const bpy uint64 = 15_768_000     // 2s blocks
	env := newMintTestEnv(t, genesis, bpy, true)

	require.NoError(t, env.mintFn(env.ctx, &env.keeper))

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
	nearCap := MaxSupplyUesi.Sub(sdkmath.NewInt(5))
	env := newMintTestEnv(t, nearCap, 1000, true)

	for i := 0; i < 20; i++ {
		require.NoError(t, env.mintFn(env.ctx, &env.keeper))
	}
	require.Equal(t, nearCap, env.bank.get(env.bank.supply, testUesi))
	require.True(t, env.bank.get(env.bank.everMinted, testUesi).IsZero())
}

func TestESICappedMintFn_AtCapMintsZero(t *testing.T) {
	env := newMintTestEnv(t, MaxSupplyUesi, 1000, true)
	require.NoError(t, env.mintFn(env.ctx, &env.keeper))

	minter, err := env.keeper.Minter.Get(env.ctx)
	require.NoError(t, err)
	require.True(t, minter.Inflation.IsZero())
	require.True(t, minter.AnnualProvisions.IsZero())
	require.True(t, env.bank.get(env.bank.everMinted, testUesi).IsZero())
	require.Equal(t, MaxSupplyUesi, env.bank.get(env.bank.supply, testUesi))
}

func TestESICappedMintFn_AboveCapInitialSupplyRejected(t *testing.T) {
	env := newMintTestEnv(t, MaxSupplyUesi.Add(testOneESI), 1000, true)
	require.ErrorContains(t, env.stateKeeper.SetTotalEverMinted(env.ctx, MaxSupplyUesi.Add(testOneESI)), "exceeds hard cap")
	require.ErrorIs(t, env.mintFn(env.ctx, &env.keeper), ErrTotalEverMintedNotInitialized)
}

func TestESICappedMintFn_ClampToRemaining(t *testing.T) {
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

	t.Run("nil_state_keeper", func(t *testing.T) {
		env := newMintTestEnv(t, testESI(1_200_000_000), 1000, true)
		nilFn := ESICappedMintFn(func() *ESIStateKeeper { return nil })
		require.ErrorContains(t, nilFn(env.ctx, &env.keeper), "esistate keeper is nil")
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
	require.NotContains(t, perms, "nft")
	require.NotContains(t, perms, "interchainaccounts")
}

func TestESICappedMintFn_BurnDoesNotAllowRemintingMidEmission(t *testing.T) {
	genesis := testESI(1_200_000_000)
	const bpy uint64 = 100
	env := newMintTestEnv(t, genesis, bpy, true)

	require.NoError(t, env.mintFn(env.ctx, &env.keeper))
	block1Amt := env.bank.get(env.bank.everMinted, testUesi)
	require.True(t, block1Amt.IsPositive())

	ever1, found, err := env.stateKeeper.GetTotalEverMinted(env.ctx)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, genesis.Add(block1Amt), ever1)

	burnAmt := testESI(100_000_000)
	env.bank.supply[testUesi] = env.bank.supply[testUesi].Sub(burnAmt)

	require.NoError(t, env.mintFn(env.ctx, &env.keeper))
	expectedRem := MaxSupplyUesi.Sub(ever1)
	expectedAnnual := sdkmath.LegacyNewDecFromInt(expectedRem).Mul(EmissionRatePerYear)
	expectedBlock2Amt := expectedAnnual.QuoInt(sdkmath.NewIntFromUint64(bpy)).TruncateInt()

	totalEmitted := env.bank.get(env.bank.everMinted, testUesi)
	require.Equal(t, block1Amt.Add(expectedBlock2Amt), totalEmitted)

	ever2, found, err := env.stateKeeper.GetTotalEverMinted(env.ctx)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, ever1.Add(expectedBlock2Amt), ever2)
}

func TestESICappedMintFn_BurnAtCapNeverRemints(t *testing.T) {
	origRate := EmissionRatePerYear
	EmissionRatePerYear = sdkmath.LegacyNewDec(2)
	defer func() { EmissionRatePerYear = origRate }()

	rem := sdkmath.NewInt(500)
	env := newMintTestEnv(t, MaxSupplyUesi.Sub(rem), 1, true)
	require.NoError(t, env.mintFn(env.ctx, &env.keeper))

	ever, found, err := env.stateKeeper.GetTotalEverMinted(env.ctx)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, MaxSupplyUesi, ever)
	require.Equal(t, rem, env.bank.get(env.bank.everMinted, testUesi))

	env.bank.supply[testUesi] = env.bank.supply[testUesi].Sub(testESI(500_000_000))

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
	ever, found, err := env.stateKeeper.GetTotalEverMinted(env.ctx)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, genesis.Add(env.bank.get(env.bank.everMinted, testUesi)), ever)
	require.True(t, ever.LTE(MaxSupplyUesi))
}

// TestL25_MissingTotalEverMintedFailsClosed verifies L25:
// total_ever_minted may only be set during InitGenesis. If it is missing during
// normal block minting (e.g., store corruption or skipped genesis init), ESICappedMintFn
// must fail closed rather than initializing from current supply (which after burns
// would allow minting beyond the 1.5B ESI hard cap).
func TestL25_MissingTotalEverMintedFailsClosed(t *testing.T) {
	env := newMintTestEnv(t, testESI(1_000_000_000), 1000, true)
	// Remove total_ever_minted to simulate missing state after InitGenesis
	require.NoError(t, env.stateKeeper.TotalEverMinted.Remove(env.ctx))

	err := env.mintFn(env.ctx, &env.keeper)
	require.Error(t, err, "missing total_ever_minted must fail closed")
	require.ErrorIs(t, err, ErrTotalEverMintedNotInitialized)

	// Confirm no coins were minted and total_ever_minted was NOT auto-initialized from supply
	require.True(t, env.bank.get(env.bank.everMinted, testUesi).IsZero())
	_, found, getErr := env.stateKeeper.GetTotalEverMinted(env.ctx)
	require.NoError(t, getErr)
	require.False(t, found, "total_ever_minted must remain unset on fail-closed error")
}
