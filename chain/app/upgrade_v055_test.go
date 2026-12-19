package app

import (
	"testing"

	"cosmossdk.io/log/v2"
	cmttypes "github.com/cometbft/cometbft/types"
	dbm "github.com/cosmos/cosmos-db"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	"github.com/stretchr/testify/require"
)

func TestL18_UpgradeV055HandlerAndMLDSADisabled(t *testing.T) {
	testApp := New(
		log.NewNopLogger(),
		dbm.NewMemDB(),
		nil,
		true,
		simtestutil.NewAppOptionsWithFlagHome(t.TempDir()),
	)

	// 1. Real x/upgrade handler for "v0.55" must be registered.
	require.True(t, testApp.UpgradeKeeper.HasHandler(UpgradeV055Name), "expected x/upgrade handler %q to be registered", UpgradeV055Name)

	// 2. x/params module must be removed in v0.55.
	_, hasParams := testApp.ModuleManager.Modules["params"]
	require.False(t, hasParams, "x/params must be removed from ModuleManager in v0.55")

	// 3. ML-DSA-65 post-quantum keys must remain OFF while the chain uses IBC.
	defaultCP := cmttypes.DefaultConsensusParams()
	require.Equal(t, []string{cmttypes.ABCIPubKeyTypeEd25519}, defaultCP.Validator.PubKeyTypes)
	for _, kt := range defaultCP.Validator.PubKeyTypes {
		require.NotContains(t, kt, "ml_dsa", "ML-DSA keys must stay OFF while IBC is active")
	}
}
