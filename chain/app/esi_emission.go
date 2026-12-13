package app

// ESI "Bitcoin-style" capped emission.
//
// Hard cap: 1,500,000,000 ESI (1.5e15 uesi). Genesis mints 80% (1.2B ESI).
// The remaining 20% (the "staking" bucket, 300M ESI) is NOT minted at genesis:
// the chain emits it block by block as validator/delegator rewards.
// Each year the chain emits EmissionRatePerYear of what is still unminted, so
// rewards shrink over time (like Bitcoin halvings: about every 5.2 years at 12.5%).
// Supply can never exceed MaxSupplyUesi.

import (
	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	mintkeeper "github.com/cosmos/cosmos-sdk/x/mint/keeper"
)

var (
	MaxSupplyUesi       = math.NewInt(1_500_000_000_000_000)
	EmissionRatePerYear = math.LegacyNewDecWithPrec(125, 3) // 12.5% of the unminted remainder per year
)

func ESICappedMintFn() mintkeeper.MintFn {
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
		remaining := MaxSupplyUesi.Sub(supply)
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
		return k.AddCollectedFees(ctx, coins)
	}
}
