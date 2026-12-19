package app

import (
	"context"
	"fmt"

	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
	ratelimittypes "github.com/cosmos/ibc-go/v11/modules/apps/rate-limiting/types"
)

// UpgradeV055Name is the on-chain x/upgrade plan name for migrating ESI Chain
// from Cosmos SDK v0.53 / CometBFT v0.38 / ibc-go v10 to Cosmos SDK v0.55 /
// CometBFT v0.40 / ibc-go v11 (L18).
const UpgradeV055Name = "v0.55"

// registerUpgradeHandlers wires the v0.55 x/upgrade handler and store loader.
//
// Key migration actions performed when upgrading from v0.53 to v0.55:
//   - Deletes the removed x/params KVStore ("params").
//   - Runs cumulative SDK module migrations via ModuleManager.RunMigrations
//     (x/auth 5->6->7, x/staking 5->6 including key_rotation_fee param).
//   - Preserves all existing account balances, PeriodicVestingAccount locks,
//     esistate (total_ever_minted, L1/L2/L6 settings), and consensus params
//     (ML-DSA-65 keys remain OFF while IBC is active).
func (app *App) registerUpgradeHandlers() {
	app.UpgradeKeeper.SetUpgradeHandler(
		UpgradeV055Name,
		func(ctx context.Context, _ upgradetypes.Plan, fromVM module.VersionMap) (module.VersionMap, error) {
			newVM, err := app.ModuleManager.RunMigrations(ctx, app.Configurator(), fromVM)
			if err != nil {
				return nil, err
			}
			if err := app.backfillTreasuryAddressOnUpgrade(ctx); err != nil {
				return nil, err
			}
			return newVM, nil
		},
	)

	app.registerV0551RehearsalUpgradeHandler()

	upgradeInfo, err := app.UpgradeKeeper.ReadUpgradeInfoFromDisk()
	if err != nil {
		panic(fmt.Errorf("failed to read upgrade info from disk: %w", err))
	}

	if upgradeInfo.Name == UpgradeV055Name && !app.UpgradeKeeper.IsSkipHeight(upgradeInfo.Height) {
		storeUpgrades := storetypes.StoreUpgrades{
			Added:   []string{ratelimittypes.StoreKey},
			Deleted: []string{"params"},
		}
		app.SetStoreLoader(upgradetypes.UpgradeStoreLoader(upgradeInfo.Height, &storeUpgrades))
	}
}
