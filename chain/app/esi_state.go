package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/appmodule"
	corestore "cosmossdk.io/core/store"
	"cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	gwruntime "github.com/grpc-ecosystem/grpc-gateway/runtime"
)

const (
	// ESIStateModuleName is the module name for ESI Chain's persistent chain-level state.
	ESIStateModuleName = "esistate"
	// ESIStateStoreKey is the dedicated KVStore key for esistate.
	ESIStateStoreKey = ESIStateModuleName
	// ESIBondDenom is the native staking and mint denomination.
	ESIBondDenom = "uesi"
)

var (
	// TotalEverMintedPrefix is the collections prefix for total_ever_minted.
	TotalEverMintedPrefix = collections.NewPrefix(0)
)

// ESIStateBankKeeper is the minimal x/bank interface needed by ESIStateKeeper.
type ESIStateBankKeeper interface {
	GetSupply(ctx context.Context, denom string) sdk.Coin
}

// ESIStateGenesis defines the genesis state for the esistate module.
type ESIStateGenesis struct {
	TotalEverMinted string `json:"total_ever_minted"`
}

// DefaultESIStateGenesis returns the default genesis state for esistate.
func DefaultESIStateGenesis() ESIStateGenesis {
	return ESIStateGenesis{
		TotalEverMinted: "0",
	}
}

// Validate performs stateless validation of ESIStateGenesis.
func (g ESIStateGenesis) Validate() error {
	if g.TotalEverMinted == "" || g.TotalEverMinted == "0" {
		return nil
	}
	v, ok := math.NewIntFromString(g.TotalEverMinted)
	if !ok || v.IsNegative() {
		return fmt.Errorf("invalid total_ever_minted: %q", g.TotalEverMinted)
	}
	if v.GT(MaxSupplyUesi) {
		return fmt.Errorf("total_ever_minted (%s) exceeds hard cap (%s)", v, MaxSupplyUesi)
	}
	return nil
}

// ESIStateKeeper manages ESI Chain's typed chain-level state in its own KVStore.
type ESIStateKeeper struct {
	Schema          collections.Schema
	TotalEverMinted collections.Item[math.Int]
	bankKeeper      ESIStateBankKeeper
}

// NewESIStateKeeper constructs an ESIStateKeeper backed by a dedicated KVStore.
func NewESIStateKeeper(storeService corestore.KVStoreService, bankKeeper ESIStateBankKeeper) *ESIStateKeeper {
	sb := collections.NewSchemaBuilder(storeService)
	k := &ESIStateKeeper{
		TotalEverMinted: collections.NewItem(sb, TotalEverMintedPrefix, "total_ever_minted", sdk.IntValue),
		bankKeeper:      bankKeeper,
	}
	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}
	k.Schema = schema
	return k
}

// GetTotalEverMinted returns the persisted cumulative uesi ever minted.
func (k *ESIStateKeeper) GetTotalEverMinted(ctx context.Context) (math.Int, bool, error) {
	v, err := k.TotalEverMinted.Get(ctx)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return math.ZeroInt(), false, nil
		}
		return math.ZeroInt(), false, err
	}
	return v, true, nil
}

// SetTotalEverMinted persists the cumulative uesi ever minted.
func (k *ESIStateKeeper) SetTotalEverMinted(ctx context.Context, total math.Int) error {
	if total.IsNegative() {
		return fmt.Errorf("total_ever_minted cannot be negative: %s", total)
	}
	if total.GT(MaxSupplyUesi) {
		return fmt.Errorf("total_ever_minted (%s) exceeds hard cap (%s)", total, MaxSupplyUesi)
	}
	return k.TotalEverMinted.Set(ctx, total)
}

// InitGenesis validates and imports esistate genesis into the typed KVStore.
func (k *ESIStateKeeper) InitGenesis(ctx sdk.Context, gen ESIStateGenesis) error {
	if err := gen.Validate(); err != nil {
		return err
	}
	currentSupply := math.ZeroInt()
	if k.bankKeeper != nil {
		currentSupply = k.bankKeeper.GetSupply(ctx, ESIBondDenom).Amount
	}
	if currentSupply.GT(MaxSupplyUesi) {
		return fmt.Errorf("current genesis supply (%s) exceeds hard cap (%s)", currentSupply, MaxSupplyUesi)
	}

	var everMinted math.Int
	if gen.TotalEverMinted == "" || gen.TotalEverMinted == "0" {
		everMinted = currentSupply
	} else {
		var ok bool
		everMinted, ok = math.NewIntFromString(gen.TotalEverMinted)
		if !ok {
			return fmt.Errorf("invalid total_ever_minted: %q", gen.TotalEverMinted)
		}
		if everMinted.LT(currentSupply) {
			return fmt.Errorf("total_ever_minted (%s) is less than current supply (%s)", everMinted, currentSupply)
		}
	}
	return k.SetTotalEverMinted(ctx, everMinted)
}

// ExportGenesis exports the current esistate store into ESIStateGenesis.
func (k *ESIStateKeeper) ExportGenesis(ctx sdk.Context) (ESIStateGenesis, error) {
	v, found, err := k.GetTotalEverMinted(ctx)
	if err != nil {
		return ESIStateGenesis{}, err
	}
	if !found {
		v = math.ZeroInt()
	}
	return ESIStateGenesis{
		TotalEverMinted: v.String(),
	}, nil
}

// ESIStateAppModule implements Cosmos SDK module interfaces for esistate.
type ESIStateAppModule struct {
	keeper *ESIStateKeeper
}

var (
	_ appmodule.AppModule       = ESIStateAppModule{}
	_ module.AppModuleBasic     = ESIStateAppModule{}
	_ module.HasGenesis         = ESIStateAppModule{}
	_ module.HasConsensusVersion = ESIStateAppModule{}
)

// NewESIStateAppModule creates a new ESIStateAppModule.
func NewESIStateAppModule(keeper *ESIStateKeeper) ESIStateAppModule {
	return ESIStateAppModule{keeper: keeper}
}

func (ESIStateAppModule) IsOnePerModuleType() {}
func (ESIStateAppModule) IsAppModule()        {}
func (ESIStateAppModule) Name() string        { return ESIStateModuleName }
func (ESIStateAppModule) ConsensusVersion() uint64 { return 1 }

func (ESIStateAppModule) RegisterLegacyAminoCodec(*codec.LegacyAmino)           {}
func (ESIStateAppModule) RegisterInterfaces(codectypes.InterfaceRegistry)       {}
func (ESIStateAppModule) RegisterGRPCGatewayRoutes(client.Context, *gwruntime.ServeMux) {}

func (ESIStateAppModule) DefaultGenesis(_ codec.JSONCodec) json.RawMessage {
	bz, err := json.Marshal(DefaultESIStateGenesis())
	if err != nil {
		panic(err)
	}
	return bz
}

func (ESIStateAppModule) ValidateGenesis(_ codec.JSONCodec, _ client.TxEncodingConfig, bz json.RawMessage) error {
	if len(bz) == 0 {
		return nil
	}
	var gen ESIStateGenesis
	if err := json.Unmarshal(bz, &gen); err != nil {
		return fmt.Errorf("failed to unmarshal %s genesis: %w", ESIStateModuleName, err)
	}
	return gen.Validate()
}

func (m ESIStateAppModule) InitGenesis(ctx sdk.Context, _ codec.JSONCodec, bz json.RawMessage) {
	var gen ESIStateGenesis
	if len(bz) > 0 {
		if err := json.Unmarshal(bz, &gen); err != nil {
			panic(fmt.Errorf("failed to unmarshal %s genesis: %w", ESIStateModuleName, err))
		}
	}
	if err := m.keeper.InitGenesis(ctx, gen); err != nil {
		panic(err)
	}
}

func (m ESIStateAppModule) ExportGenesis(ctx sdk.Context, _ codec.JSONCodec) json.RawMessage {
	gen, err := m.keeper.ExportGenesis(ctx)
	if err != nil {
		panic(err)
	}
	bz, err := json.Marshal(gen)
	if err != nil {
		panic(err)
	}
	return bz
}

// RegisterESIState returns the client-side module map for esistate (mirrors RegisterIBC).
func RegisterESIState() map[string]appmodule.AppModule {
	return map[string]appmodule.AppModule{
		ESIStateModuleName: NewESIStateAppModule(nil),
	}
}
