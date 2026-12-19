package app

import (
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"cosmossdk.io/log/v2"
	sdkmath "cosmossdk.io/math"
	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/store/v2"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	simulationtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	vestingtypes "github.com/cosmos/cosmos-sdk/x/auth/vesting/types"
	authzkeeper "github.com/cosmos/cosmos-sdk/x/authz/keeper"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/cosmos/cosmos-sdk/x/feegrant"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	"github.com/cosmos/cosmos-sdk/x/simulation"
	simcli "github.com/cosmos/cosmos-sdk/x/simulation/client/cli"
	slashingtypes "github.com/cosmos/cosmos-sdk/x/slashing/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

const (
	SimAppChainID = "esichain-simapp"
)

var FlagEnableStreamingValue bool

// Get flags every time the simulator is run
func init() {
	simcli.GetSimulatorFlags()
	flag.BoolVar(&FlagEnableStreamingValue, "EnableStreaming", false, "Enable streaming service")
}

// fauxMerkleModeOpt returns a BaseApp option to use a dbStoreAdapter instead of
// an IAVLStore for faster simulation speed.
func fauxMerkleModeOpt(bapp *baseapp.BaseApp) {
	bapp.SetFauxMerkleMode()
}

// interBlockCacheOpt returns a BaseApp option function that sets the persistent
// inter-block write-through cache.
func interBlockCacheOpt() func(*baseapp.BaseApp) {
	return baseapp.SetInterBlockCache(store.NewCommitKVStoreCacheManager())
}

// simTargetMaxSupplyUesi caps random simulation genesis supply at 1.2B ESI (1.2e15 uesi),
// leaving 300M ESI headroom below the 1.5B hard cap (MaxSupplyUesi) for block minting (L35).
var simTargetMaxSupplyUesi = sdkmath.NewInt(1_200_000_000_000_000)

// esiAppStateFn wraps simtestutil.AppStateFn to produce an ESI-aware simulation genesis (L35):
//  1. Scales down non-module account uesi balances if the random bank genesis supply exceeds
//     simTargetMaxSupplyUesi (preventing seed-11-style panics above the 1.5B hard cap).
//  2. Populates a valid esistate genesis (total_ever_minted == genesis uesi supply, positive
//     vesting_cliff_end_time, non-empty canonical vesting_restricted_addresses & validator_delegation_address)
//     so seeds 1-6 do not fail on block 1 or fail L32 genesis validation.
func esiAppStateFn(bApp *App) simulationtypes.AppStateFn {
	baseFn := simtestutil.AppStateFn(bApp.AppCodec(), bApp.SimulationManager(), bApp.DefaultGenesis())
	// Protect every module account (including bonded_tokens_pool and not_bonded_tokens_pool) from balance scaling.
	protected := make(map[string]bool)
	for addr := range BlockedAddresses() {
		protected[addr] = true
	}
	for _, perm := range moduleAccPerms {
		protected[authtypes.NewModuleAddress(perm.Account).String()] = true
	}

	return func(r *rand.Rand, accs []simulationtypes.Account, config simulationtypes.Config) (json.RawMessage, []simulationtypes.Account, string, time.Time) {
		appStateBz, simAccs, chainID, genesisTimestamp := baseFn(r, accs, config)

		var appState map[string]json.RawMessage
		if err := json.Unmarshal(appStateBz, &appState); err != nil {
			panic(fmt.Errorf("esiAppStateFn: unmarshal appState: %w", err))
		}

		// Inspect and cap bank uesi supply within simTargetMaxSupplyUesi.
		var bankGen banktypes.GenesisState
		bApp.AppCodec().MustUnmarshalJSON(appState[banktypes.ModuleName], &bankGen)

		moduleUesi := sdkmath.ZeroInt()
		regularUesi := sdkmath.ZeroInt()
		for _, bal := range bankGen.Balances {
			amt := bal.Coins.AmountOf(ESIBondDenom)
			if amt.IsZero() {
				continue
			}
			if protected[bal.Address] {
				moduleUesi = moduleUesi.Add(amt)
			} else {
				regularUesi = regularUesi.Add(amt)
			}
		}

		totalUesi := moduleUesi.Add(regularUesi)
		if totalUesi.GT(simTargetMaxSupplyUesi) && regularUesi.IsPositive() {
			allowedRegular := simTargetMaxSupplyUesi.Sub(moduleUesi)
			if allowedRegular.IsNegative() {
				allowedRegular = sdkmath.ZeroInt()
			}
			for i := range bankGen.Balances {
				if protected[bankGen.Balances[i].Address] {
					continue
				}
				amt := bankGen.Balances[i].Coins.AmountOf(ESIBondDenom)
				if amt.IsZero() {
					continue
				}
				scaled := amt.Mul(allowedRegular).Quo(regularUesi)
				otherCoins := sdk.NewCoins()
				for _, c := range bankGen.Balances[i].Coins {
					if c.Denom != ESIBondDenom {
						otherCoins = otherCoins.Add(c)
					}
				}
				if scaled.IsPositive() {
					otherCoins = otherCoins.Add(sdk.NewCoin(ESIBondDenom, scaled))
				}
				bankGen.Balances[i].Coins = otherCoins.Sort()
			}
		}

		// Recompute total bank supply from balances so x/bank InitGenesis supply invariant holds.
		recomputedSupply := sdk.NewCoins()
		for _, bal := range bankGen.Balances {
			recomputedSupply = recomputedSupply.Add(bal.Coins...)
		}
		bankGen.Supply = recomputedSupply.Sort()
		totalUesi = bankGen.Supply.AmountOf(ESIBondDenom)
		appState[banktypes.ModuleName] = bApp.AppCodec().MustMarshalJSON(&bankGen)

		// Raise gov ExpeditedMinDeposit above any single sim account's balance so x/gov's
		// SimulateMsgSubmitProposal (which randomly sets expedited=true on arbitrary non-upgrade
		// messages) cleanly skips rather than violating ESI Chain's L6 expedited-gov ante guard.
		if rawGov, ok := appState[govtypes.ModuleName]; ok {
			var govGen govv1.GenesisState
			bApp.AppCodec().MustUnmarshalJSON(rawGov, &govGen)
			if govGen.Params != nil {
				// Also raise MinDeposit above any single sim account's balance so x/gov's
				// SimulateMsgSubmitProposal (which randomly mutates x/mint MintDenom and
				// x/staking BondDenom to random strings) cleanly skips rather than tripping L36.
				govGen.Params.MinDeposit = sdk.NewCoins(sdk.NewCoin(ESIBondDenom, MaxSupplyUesi))
				govGen.Params.ExpeditedMinDeposit = sdk.NewCoins(sdk.NewCoin(ESIBondDenom, MaxSupplyUesi))
			}
			appState[govtypes.ModuleName] = bApp.AppCodec().MustMarshalJSON(&govGen)
		}

		// Populate valid esistate genesis (L32 & L35) using dedicated deterministic non-sim addresses
		// so random simulation accounts are not unexpectedly blocked as vesting/delegation pools.
		simPoolAddr := func(tag byte) string {
			bz := make([]byte, 20)
			bz[0] = 0xEE
			bz[1] = 0x51
			bz[19] = tag
			return sdk.AccAddress(bz).String()
		}
		// Ensure x/mint MintDenom and x/staking BondDenom are locked to uesi (L36).
		if rawMint, ok := appState[minttypes.ModuleName]; ok {
			var mintGen minttypes.GenesisState
			bApp.AppCodec().MustUnmarshalJSON(rawMint, &mintGen)
			mintGen.Params.MintDenom = ESIBondDenom
			appState[minttypes.ModuleName] = bApp.AppCodec().MustMarshalJSON(&mintGen)
		}
		if rawStaking, ok := appState[stakingtypes.ModuleName]; ok {
			var stakingGen stakingtypes.GenesisState
			bApp.AppCodec().MustUnmarshalJSON(rawStaking, &stakingGen)
			stakingGen.Params.BondDenom = ESIBondDenom
			appState[stakingtypes.ModuleName] = bApp.AppCodec().MustMarshalJSON(&stakingGen)
		}

		// Register the 4 dedicated sim vesting pool addresses as PeriodicVestingAccounts in x/auth
		// so L29's InitGenesis verification passes during simulation.
		cliffEndUnix := genesisTimestamp.Unix() + 365*24*3600
		vestingAddrs := []string{
			simPoolAddr(0x01),
			simPoolAddr(0x02),
			simPoolAddr(0x03),
			simPoolAddr(0x04),
		}
		if rawAuth, ok := appState[authtypes.ModuleName]; ok {
			var authGen authtypes.GenesisState
			bApp.AppCodec().MustUnmarshalJSON(rawAuth, &authGen)
			existingAccts, err := authtypes.UnpackAccounts(authGen.Accounts)
			if err != nil {
				panic(fmt.Errorf("esiAppStateFn: unpack auth accounts: %w", err))
			}
			for _, addrStr := range vestingAddrs {
				accBz, err := bApp.InterfaceRegistry().SigningContext().AddressCodec().StringToBytes(addrStr)
				if err != nil {
					panic(err)
				}
				base := authtypes.NewBaseAccount(sdk.AccAddress(accBz), nil, 0, 0)
				bva, err := vestingtypes.NewBaseVestingAccount(base, sdk.NewCoins(sdk.NewCoin(ESIBondDenom, sdkmath.NewInt(1))), cliffEndUnix+3600)
				if err != nil {
					panic(err)
				}
				pva := vestingtypes.NewPeriodicVestingAccountRaw(bva, cliffEndUnix, vestingtypes.Periods{
					{Length: 3600, Amount: sdk.NewCoins(sdk.NewCoin(ESIBondDenom, sdkmath.NewInt(1)))},
				})
				existingAccts = append(existingAccts, pva)
			}
			packed, err := authtypes.PackAccounts(existingAccts)
			if err != nil {
				panic(fmt.Errorf("esiAppStateFn: pack auth accounts: %w", err))
			}
			authGen.Accounts = packed
			appState[authtypes.ModuleName] = bApp.AppCodec().MustMarshalJSON(&authGen)
		}

		esiGen := ESIStateGenesis{
			TotalEverMinted:            totalUesi.String(),
			VestingCliffEndTime:        cliffEndUnix,
			VestingRestrictedAddresses: vestingAddrs,
			ValidatorDelegationAddress: simPoolAddr(0x05),
			TreasuryAddress:            simPoolAddr(0x04),
			OnChainFivePctCapEnabled:   false,
		}
		esiGenBz, err := json.Marshal(esiGen)
		if err != nil {
			panic(fmt.Errorf("esiAppStateFn: marshal esistate: %w", err))
		}
		appState[ESIStateModuleName] = esiGenBz

		updatedBz, err := json.Marshal(appState)
		if err != nil {
			panic(fmt.Errorf("esiAppStateFn: marshal appState: %w", err))
		}
		return updatedBz, simAccs, chainID, genesisTimestamp
	}
}

// BenchmarkSimulation run the chain simulation
// Running using ignite command:
// `ignite chain simulate -v --numBlocks 200 --blockSize 50`
// Running as go benchmark test:
// `go test -benchmem -run=^$ -bench ^BenchmarkSimulation ./app -NumBlocks=200 -BlockSize 50 -Commit=true -Verbose=true -Enabled=true`
func BenchmarkSimulation(b *testing.B) {
	simcli.FlagSeedValue = time.Now().Unix()
	simcli.FlagVerboseValue = true
	simcli.FlagCommitValue = true
	simcli.FlagEnabledValue = true

	config := simcli.NewConfigFromFlags()
	config.ChainID = SimAppChainID

	db, dir, logger, skip, err := simtestutil.SetupSimulation(config, "leveldb-app-sim", "Simulation", simcli.FlagVerboseValue, simcli.FlagEnabledValue)
	if skip {
		b.Skip("skipping application simulation")
	}
	require.NoError(b, err, "simulation setup failed")

	defer func() {
		require.NoError(b, db.Close())
		require.NoError(b, os.RemoveAll(dir))
	}()

	appOptions := make(simtestutil.AppOptionsMap, 0)
	appOptions[flags.FlagHome] = DefaultNodeHome

	bApp := New(logger, db, nil, true, appOptions, fauxMerkleModeOpt, baseapp.SetChainID(SimAppChainID))
	require.Equal(b, Name, bApp.Name())

	// run randomized simulation
	_, simParams, simErr := simulation.SimulateFromSeed(
		b,
		os.Stdout,
		bApp.BaseApp,
		esiAppStateFn(bApp),
		simulationtypes.RandomAccounts,
		simtestutil.BuildSimulationOperations(bApp, bApp.AppCodec(), config, bApp.TxConfig()),
		BlockedAddresses(),
		config,
		bApp.AppCodec(),
	)

	// export state and simParams before the simulation error is checked
	err = simtestutil.CheckExportSimulation(bApp, config, simParams)
	require.NoError(b, err)
	require.NoError(b, simErr)

	if config.Commit {
		simtestutil.PrintStats(db)
	}
}

func TestFullAppSimulation(t *testing.T) {
	config := simcli.NewConfigFromFlags()
	config.ChainID = SimAppChainID

	db, dir, logger, skip, err := simtestutil.SetupSimulation(config, "leveldb-app-sim", "Simulation", simcli.FlagVerboseValue, simcli.FlagEnabledValue)
	if skip {
		t.Skip("skipping application simulation")
	}
	require.NoError(t, err, "simulation setup failed")

	defer func() {
		require.NoError(t, db.Close())
		require.NoError(t, os.RemoveAll(dir))
	}()

	appOptions := make(simtestutil.AppOptionsMap, 0)
	appOptions[flags.FlagHome] = DefaultNodeHome

	app := New(logger, db, nil, true, appOptions, fauxMerkleModeOpt, baseapp.SetChainID(SimAppChainID))
	if !simcli.FlagSigverifyTxValue {
		app.SetNotSigverifyTx()
	}
	require.Equal(t, "esichain", app.Name())

	// run randomized simulation
	_, simParams, simErr := simulation.SimulateFromSeed(
		t,
		os.Stdout,
		app.BaseApp,
		esiAppStateFn(app),
		simulationtypes.RandomAccounts,
		simtestutil.BuildSimulationOperations(app, app.AppCodec(), config, app.TxConfig()),
		BlockedAddresses(),
		config,
		app.AppCodec(),
	)

	// export state and simParams before the simulation error is checked
	err = simtestutil.CheckExportSimulation(app, config, simParams)
	require.NoError(t, err)
	require.NoError(t, simErr)

	if config.Commit {
		simtestutil.PrintStats(db)
	}
}

func TestAppImportExport(t *testing.T) {
	config := simcli.NewConfigFromFlags()
	config.ChainID = SimAppChainID

	db, dir, logger, skip, err := simtestutil.SetupSimulation(config, "leveldb-app-sim", "Simulation", simcli.FlagVerboseValue, simcli.FlagEnabledValue)
	if skip {
		t.Skip("skipping application import/export simulation")
	}
	require.NoError(t, err, "simulation setup failed")

	defer func() {
		require.NoError(t, db.Close())
		require.NoError(t, os.RemoveAll(dir))
	}()

	appOptions := make(simtestutil.AppOptionsMap, 0)
	appOptions[flags.FlagHome] = DefaultNodeHome

	bApp := New(logger, db, nil, true, appOptions, fauxMerkleModeOpt, baseapp.SetChainID(SimAppChainID))
	require.Equal(t, Name, bApp.Name())

	// Run randomized simulation
	_, simParams, simErr := simulation.SimulateFromSeed(
		t,
		os.Stdout,
		bApp.BaseApp,
		esiAppStateFn(bApp),
		simulationtypes.RandomAccounts,
		simtestutil.BuildSimulationOperations(bApp, bApp.AppCodec(), config, bApp.TxConfig()),
		BlockedAddresses(),
		config,
		bApp.AppCodec(),
	)

	// export state and simParams before the simulation error is checked
	err = simtestutil.CheckExportSimulation(bApp, config, simParams)
	require.NoError(t, err)
	require.NoError(t, simErr)

	if config.Commit {
		simtestutil.PrintStats(db)
	}

	fmt.Printf("exporting genesis...\n")

	exported, err := bApp.ExportAppStateAndValidators(false, []string{}, []string{})
	require.NoError(t, err)

	fmt.Printf("importing genesis...\n")

	newDB, newDir, _, _, err := simtestutil.SetupSimulation(config, "leveldb-app-sim-2", "Simulation-2", simcli.FlagVerboseValue, simcli.FlagEnabledValue)
	require.NoError(t, err, "simulation setup failed")

	defer func() {
		require.NoError(t, newDB.Close())
		require.NoError(t, os.RemoveAll(newDir))
	}()

	newApp := New(log.NewNopLogger(), newDB, nil, true, appOptions, fauxMerkleModeOpt, baseapp.SetChainID(SimAppChainID))
	require.Equal(t, Name, newApp.Name())

	var genesisState GenesisState
	err = json.Unmarshal(exported.AppState, &genesisState)
	require.NoError(t, err)

	ctxA := bApp.NewContextLegacy(true, cmtproto.Header{Height: bApp.LastBlockHeight()})
	ctxB := newApp.NewContextLegacy(true, cmtproto.Header{Height: bApp.LastBlockHeight()})
	_, err = newApp.ModuleManager.InitGenesis(ctxB, bApp.AppCodec(), genesisState)

	if err != nil {
		if strings.Contains(err.Error(), "validator set is empty after InitGenesis") {
			logger.Info("Skipping simulation as all validators have been unbonded")
			logger.Info("err", err, "stacktrace", string(debug.Stack()))
			return
		}
	}
	require.NoError(t, err)
	err = newApp.StoreConsensusParams(ctxB, exported.ConsensusParams)
	require.NoError(t, err)
	fmt.Printf("comparing stores...\n")

	// skip certain prefixes
	skipPrefixes := map[string][][]byte{
		upgradetypes.StoreKey: {
			[]byte{upgradetypes.VersionMapByte},
		},
		stakingtypes.StoreKey: {
			stakingtypes.UnbondingQueueKey, stakingtypes.RedelegationQueueKey, stakingtypes.ValidatorQueueKey,
			stakingtypes.HistoricalInfoKey, stakingtypes.UnbondingIDKey, stakingtypes.UnbondingIndexKey,
			stakingtypes.UnbondingTypeKey, stakingtypes.ValidatorUpdatesKey,
		},
		authzkeeper.StoreKey:   {authzkeeper.GrantQueuePrefix},
		feegrant.StoreKey:      {feegrant.FeeAllowanceQueueKeyPrefix},
		slashingtypes.StoreKey: {slashingtypes.ValidatorMissedBlockBitmapKeyPrefix},
	}

	storeKeys := bApp.GetStoreKeys()
	require.NotEmpty(t, storeKeys)

	for _, appKeyA := range storeKeys {
		// only compare kvstores
		if _, ok := appKeyA.(*storetypes.KVStoreKey); !ok {
			continue
		}

		keyName := appKeyA.Name()
		appKeyB := newApp.GetKey(keyName)

		storeA := ctxA.KVStore(appKeyA)
		storeB := ctxB.KVStore(appKeyB)

		failedKVAs, failedKVBs := simtestutil.DiffKVStores(storeA, storeB, skipPrefixes[keyName])
		require.Equal(t, len(failedKVAs), len(failedKVBs), "unequal sets of key-values to compare %s, key stores %s and %s", keyName, appKeyA, appKeyB)

		t.Logf("compared %d different key/value pairs between %s and %s\n", len(failedKVAs), appKeyA, appKeyB)

		require.Equal(t, 0, len(failedKVAs), simtestutil.GetSimulationLog(keyName, bApp.SimulationManager().StoreDecoders, failedKVAs, failedKVBs))
	}
}

func TestAppSimulationAfterImport(t *testing.T) {
	config := simcli.NewConfigFromFlags()
	config.ChainID = SimAppChainID

	db, dir, logger, skip, err := simtestutil.SetupSimulation(config, "leveldb-app-sim", "Simulation", simcli.FlagVerboseValue, simcli.FlagEnabledValue)
	if skip {
		t.Skip("skipping application simulation after import")
	}
	require.NoError(t, err, "simulation setup failed")

	defer func() {
		require.NoError(t, db.Close())
		require.NoError(t, os.RemoveAll(dir))
	}()

	appOptions := make(simtestutil.AppOptionsMap, 0)
	appOptions[flags.FlagHome] = DefaultNodeHome

	bApp := New(logger, db, nil, true, appOptions, fauxMerkleModeOpt, baseapp.SetChainID(SimAppChainID))
	require.Equal(t, Name, bApp.Name())

	// Run randomized simulation
	stopEarly, simParams, simErr := simulation.SimulateFromSeed(
		t,
		os.Stdout,
		bApp.BaseApp,
		esiAppStateFn(bApp),
		simulationtypes.RandomAccounts,
		simtestutil.BuildSimulationOperations(bApp, bApp.AppCodec(), config, bApp.TxConfig()),
		BlockedAddresses(),
		config,
		bApp.AppCodec(),
	)

	// export state and simParams before the simulation error is checked
	err = simtestutil.CheckExportSimulation(bApp, config, simParams)
	require.NoError(t, err)
	require.NoError(t, simErr)

	if config.Commit {
		simtestutil.PrintStats(db)
	}

	if stopEarly {
		fmt.Println("can't export or import a zero-validator genesis, exiting test...")
		return
	}

	fmt.Printf("exporting genesis...\n")

	exported, err := bApp.ExportAppStateAndValidators(true, []string{}, []string{})
	require.NoError(t, err)

	fmt.Printf("importing genesis...\n")

	newDB, newDir, _, _, err := simtestutil.SetupSimulation(config, "leveldb-app-sim-2", "Simulation-2", simcli.FlagVerboseValue, simcli.FlagEnabledValue)
	require.NoError(t, err, "simulation setup failed")

	defer func() {
		require.NoError(t, newDB.Close())
		require.NoError(t, os.RemoveAll(newDir))
	}()

	newApp := New(log.NewNopLogger(), newDB, nil, true, appOptions, fauxMerkleModeOpt, baseapp.SetChainID(SimAppChainID))
	require.Equal(t, Name, newApp.Name())

	_, err = newApp.InitChain(&abci.RequestInitChain{
		AppStateBytes: exported.AppState,
		ChainId:       SimAppChainID,
	})
	require.NoError(t, err)

	_, _, err = simulation.SimulateFromSeed(
		t,
		os.Stdout,
		newApp.BaseApp,
		esiAppStateFn(bApp),
		simulationtypes.RandomAccounts,
		simtestutil.BuildSimulationOperations(newApp, newApp.AppCodec(), config, newApp.TxConfig()),
		BlockedAddresses(),
		config,
		bApp.AppCodec(),
	)
	require.NoError(t, err)
}

func TestAppStateDeterminism(t *testing.T) {
	if !simcli.FlagEnabledValue {
		t.Skip("skipping application simulation")
	}

	config := simcli.NewConfigFromFlags()
	config.InitialBlockHeight = 1
	config.ExportParamsPath = ""
	config.OnOperation = true
	config.AllInvariants = true
	config.ChainID = SimAppChainID

	numSeeds := 3
	numTimesToRunPerSeed := 3 // This used to be set to 5, but we've temporarily reduced it to 3 for the sake of faster CI.
	appHashList := make([]json.RawMessage, numTimesToRunPerSeed)

	// We will be overriding the random seed and just run a single simulation on the provided seed value
	if config.Seed != simcli.DefaultSeedValue {
		numSeeds = 1
	}

	appOptions := viper.New()
	if FlagEnableStreamingValue {
		m := make(map[string]interface{})
		m["streaming.abci.keys"] = []string{"*"}
		m["streaming.abci.plugin"] = "abci_v1"
		m["streaming.abci.stop-node-on-err"] = true
		for key, value := range m {
			appOptions.SetDefault(key, value)
		}
	}
	appOptions.SetDefault(flags.FlagHome, DefaultNodeHome)
	if simcli.FlagVerboseValue {
		appOptions.SetDefault(flags.FlagLogLevel, "debug")
	}

	for i := 0; i < numSeeds; i++ {
		if config.Seed == simcli.DefaultSeedValue {
			config.Seed = rand.Int63()
		}
		fmt.Println("config.Seed: ", config.Seed)

		for j := 0; j < numTimesToRunPerSeed; j++ {
			var logger log.Logger
			if simcli.FlagVerboseValue {
				logger = log.NewTestLogger(t)
			} else {
				logger = log.NewNopLogger()
			}

			db := dbm.NewMemDB()
			bApp := New(
				logger,
				db,
				nil,
				true,
				appOptions,
				interBlockCacheOpt(),
				baseapp.SetChainID(SimAppChainID),
			)

			fmt.Printf(
				"running non-determinism simulation; seed %d: %d/%d, attempt: %d/%d\n",
				config.Seed, i+1, numSeeds, j+1, numTimesToRunPerSeed,
			)

			_, _, err := simulation.SimulateFromSeed(
				t,
				os.Stdout,
				bApp.BaseApp,
				esiAppStateFn(bApp),
				simulationtypes.RandomAccounts,
				simtestutil.BuildSimulationOperations(bApp, bApp.AppCodec(), config, bApp.TxConfig()),
				BlockedAddresses(),
				config,
				bApp.AppCodec(),
			)
			require.NoError(t, err)

			if config.Commit {
				simtestutil.PrintStats(db)
			}

			appHash := bApp.LastCommitID().Hash
			appHashList[j] = appHash

			if j != 0 {
				require.Equal(
					t, string(appHashList[0]), string(appHashList[j]),
					"non-determinism in seed %d: %d/%d, attempt: %d/%d\n", config.Seed, i+1, numSeeds, j+1, numTimesToRunPerSeed,
				)
			}
		}
	}
}
