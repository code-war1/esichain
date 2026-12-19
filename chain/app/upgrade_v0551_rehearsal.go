package app

import (
	"context"
	"errors"
	"fmt"

	"cosmossdk.io/collections"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
)

// UpgradeV0551RehearsalName is the small, real on-chain x/upgrade plan name
// used for the Stage 2 Days 15-30 governance upgrade rehearsal on SDK v0.55 (L20).
const UpgradeV0551RehearsalName = "v0.55.1-rehearsal"

// registerV0551RehearsalUpgradeHandler wires the v0.55.1-rehearsal x/upgrade handler.
//
// It performs a harmless, verifiable migration on an already-v0.55 chain:
//   - Runs ModuleManager.RunMigrations to exercise the full x/upgrade migration pipeline.
//   - Verifies esistate invariants (total_ever_minted bounds against current bank supply
//     and the 1.5B ESI hard cap) and logs the verified post-migration state.
func (app *App) registerV0551RehearsalUpgradeHandler() {
	app.UpgradeKeeper.SetUpgradeHandler(
		UpgradeV0551RehearsalName,
		app.v0551RehearsalUpgradeHandler,
	)
}

func (app *App) v0551RehearsalUpgradeHandler(
	ctx context.Context,
	plan upgradetypes.Plan,
	fromVM module.VersionMap,
) (module.VersionMap, error) {
	newVM, err := app.ModuleManager.RunMigrations(ctx, app.Configurator(), fromVM)
	if err != nil {
		return nil, err
	}

	if err := app.verifyESIStateForRehearsal(ctx, plan.Name); err != nil {
		return nil, err
	}

	return newVM, nil
}

func (app *App) verifyESIStateForRehearsal(ctx context.Context, planName string) error {
	if app.ESIStateKeeper == nil {
		return fmt.Errorf("%s: ESIStateKeeper is nil", planName)
	}

	minted, err := app.ESIStateKeeper.TotalEverMinted.Get(ctx)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return fmt.Errorf("%s: %w", planName, ErrTotalEverMintedNotInitialized)
		}
		return fmt.Errorf("%s: failed to read total_ever_minted: %w", planName, err)
	}

	supply := app.BankKeeper.GetSupply(ctx, ESIBondDenom).Amount
	if minted.LT(supply) {
		return fmt.Errorf("%s: total_ever_minted (%s) < current supply (%s)", planName, minted, supply)
	}
	if minted.GT(MaxSupplyUesi) {
		return fmt.Errorf("%s: total_ever_minted (%s) > hard cap (%s)", planName, minted, MaxSupplyUesi)
	}

	sdk.UnwrapSDKContext(ctx).Logger().Info(
		"L20 v0.55.1-rehearsal upgrade migration verified",
		"plan", planName,
		"total_ever_minted", minted.String(),
		"current_supply", supply.String(),
	)
	return nil
}
