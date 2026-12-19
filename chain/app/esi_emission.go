package app

// ESI "Bitcoin-style" capped emission (L3 + L15: tracks total EVER minted in
// the dedicated typed esistate KVStore, included in genesis export/import).
//
// Hard cap: 1,500,000,000 ESI (1.5e15 uesi) EVER minted.
// Genesis mints 80% (1.2B ESI). The remaining 20% (300M ESI) is emitted block by
// block as staking rewards at EmissionRatePerYear (12.5%) of the unminted remainder.
//
// Because total_ever_minted is persisted in the typed esistate collections.Item
// and exported/imported with genesis, burned ESI is permanently removed from
// supply and can never be re-minted — even across an export-and-restart.

import (
	"fmt"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	mintkeeper "github.com/cosmos/cosmos-sdk/x/mint/keeper"
)

var (
	MaxSupplyUesi       = math.NewInt(1_500_000_000_000_000)
	EmissionRatePerYear = math.LegacyNewDecWithPrec(125, 3) // 12.5% of the unminted remainder per year
)

// loadOrInitTotalEverMinted returns the persisted total_ever_minted from
// ESIStateKeeper, initializing it to currentSupply if unset.
func loadOrInitTotalEverMinted(ctx sdk.Context, stateKeeper *ESIStateKeeper, currentSupply math.Int) (math.Int, error) {
	everMinted, found, err := stateKeeper.GetTotalEverMinted(ctx)
	if err != nil {
		return math.ZeroInt(), err
	}
	if !found {
		if err := stateKeeper.SetTotalEverMinted(ctx, currentSupply); err != nil {
			return math.ZeroInt(), err
		}
		everMinted = currentSupply
	}
	return everMinted, nil
}

// ESICappedMintFn returns the x/mint BeginBlocker MintFn enforcing the 1.5B ESI
// total-ever-minted hard cap using the typed esistate store.
func ESICappedMintFn(stateKeeperGetter func() *ESIStateKeeper) mintkeeper.MintFn {
	return func(ctx sdk.Context, k *mintkeeper.Keeper) error {
		minter, err := k.Minter.Get(ctx)
		if err != nil {
			return err
		}
		params, err := k.Params.Get(ctx)
		if err != nil {
			return err
		}
		if params.MintDenom != ESIBondDenom {
			return fmt.Errorf("mint denom must be %q, got %q (L36)", ESIBondDenom, params.MintDenom)
		}
		supply, err := k.StakingTokenSupply(ctx)
		if err != nil {
			return err
		}
		stateKeeper := stateKeeperGetter()
		if stateKeeper == nil {
			return fmt.Errorf("esistate keeper is nil")
		}
		everMinted, err := loadOrInitTotalEverMinted(ctx, stateKeeper, supply)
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
		if err := stateKeeper.SetTotalEverMinted(ctx, everMinted.Add(amt)); err != nil {
			return err
		}
		return k.AddCollectedFees(ctx, coins)
	}
}
