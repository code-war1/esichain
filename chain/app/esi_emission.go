package app

// ESI "Bitcoin-style" capped emission (L3: tracks total EVER minted in chain state).
//
// Hard cap: 1,500,000,000 ESI (1.5e15 uesi) EVER minted.
// Genesis mints 80% (1.2B ESI). The remaining 20% (300M ESI) is emitted block by
// block as staking rewards at EmissionRatePerYear (12.5%) of the unminted remainder.
//
// Because total_ever_minted is persisted in the x/mint KVStore and only ever
// increases by newly minted coins, burned ESI is permanently removed from supply
// and can never be re-minted.

import (
	"fmt"

	"cosmossdk.io/math"
	storetypes "cosmossdk.io/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	mintkeeper "github.com/cosmos/cosmos-sdk/x/mint/keeper"
)

var (
	MaxSupplyUesi       = math.NewInt(1_500_000_000_000_000)
	EmissionRatePerYear = math.LegacyNewDecWithPrec(125, 3) // 12.5% of the unminted remainder per year

	// TotalEverMintedKey stores the cumulative uesi ever minted in the x/mint KVStore.
	// Prefix byte 0xE5 is disjoint from Cosmos SDK x/mint collections prefixes (0x00 MinterKey, 0x01 ParamsKey).
	TotalEverMintedKey = []byte{0xE5, 't', 'o', 't', 'a', 'l', '_', 'e', 'v', 'e', 'r', '_', 'm', 'i', 'n', 't', 'e', 'd'}
)

// GetTotalEverMinted reads the persisted cumulative minted uesi from the mint KVStore.
func GetTotalEverMinted(ctx sdk.Context, storeKey storetypes.StoreKey) (math.Int, bool, error) {
	bz := ctx.KVStore(storeKey).Get(TotalEverMintedKey)
	if len(bz) == 0 {
		return math.ZeroInt(), false, nil
	}
	v, ok := math.NewIntFromString(string(bz))
	if !ok || v.IsNegative() {
		return math.ZeroInt(), false, fmt.Errorf("invalid persisted total_ever_minted: %q", string(bz))
	}
	return v, true, nil
}

// SetTotalEverMinted persists the cumulative minted uesi to the mint KVStore.
func SetTotalEverMinted(ctx sdk.Context, storeKey storetypes.StoreKey, total math.Int) {
	ctx.KVStore(storeKey).Set(TotalEverMintedKey, []byte(total.String()))
}

// loadOrInitTotalEverMinted returns the persisted total_ever_minted, initializing it
// on block 1 BeginBlocker (before any block-1 user transaction can burn tokens) to
// the exact genesis staking-denom supply.
func loadOrInitTotalEverMinted(ctx sdk.Context, storeKey storetypes.StoreKey, currentSupply math.Int) (math.Int, error) {
	everMinted, found, err := GetTotalEverMinted(ctx, storeKey)
	if err != nil {
		return math.ZeroInt(), err
	}
	if !found {
		everMinted = currentSupply
		SetTotalEverMinted(ctx, storeKey, everMinted)
	}
	return everMinted, nil
}

// ESICappedMintFn returns the x/mint BeginBlocker MintFn enforcing the 1.5B ESI
// total-ever-minted hard cap.
func ESICappedMintFn(storeKeyGetter func() storetypes.StoreKey) mintkeeper.MintFn {
	return func(ctx sdk.Context, k *mintkeeper.Keeper) error {
		minter, err := k.Minter.Get(ctx)
		if err != nil {
			return err
		}
		params, err := k.Params.Get(ctx)
		if err != nil {
			return err
		}
		supply, err := k.StakingTokenSupply(ctx)
		if err != nil {
			return err
		}
		storeKey := storeKeyGetter()
		if storeKey == nil {
			return fmt.Errorf("mint store key is nil")
		}
		everMinted, err := loadOrInitTotalEverMinted(ctx, storeKey, supply)
		if err != nil {
			return err
		}

		remaining := MaxSupplyUesi.Sub(everMinted)
		if !remaining.IsPositive() {
			minter.Inflation = math.LegacyZeroDec()
			minter.AnnualProvisions = math.LegacyZeroDec()
			return k.Minter.Set(ctx, minter)
		}

		annual := math.LegacyNewDecFromInt(remaining).Mul(EmissionRatePerYear)
		minter.AnnualProvisions = annual
		if supply.IsPositive() {
			minter.Inflation = annual.QuoInt(supply)
		}
		if err := k.Minter.Set(ctx, minter); err != nil {
			return err
		}

		amt := annual.QuoInt(math.NewIntFromUint64(params.BlocksPerYear)).TruncateInt()
		if amt.GT(remaining) {
			amt = remaining
		}
		if !amt.IsPositive() {
			return nil
		}

		coins := sdk.NewCoins(sdk.NewCoin(params.MintDenom, amt))
		if err := k.MintCoins(ctx, coins); err != nil {
			return err
		}
		if err := k.AddCollectedFees(ctx, coins); err != nil {
			return err
		}
		SetTotalEverMinted(ctx, storeKey, everMinted.Add(amt))
		return nil
	}
}
