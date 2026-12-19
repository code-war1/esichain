package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"bytes"
	"sort"
	"strings"

	"github.com/cosmos/cosmos-sdk/types/bech32"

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
	// TotalEverMintedPrefix is the collections prefix for total_ever_minted (L15).
	TotalEverMintedPrefix = collections.NewPrefix(0)
	// VestingCliffEndTimePrefix is the collections prefix for vesting cliff end unix timestamp (L1).
	VestingCliffEndTimePrefix = collections.NewPrefix(1)
	// VestingRestrictedAddrsPrefix is the collections prefix for vested pool addresses restricted until cliff end (L1).
	VestingRestrictedAddrsPrefix = collections.NewPrefix(2)
	// ValidatorDelegationAddrPrefix is the collections prefix for the validator-delegation pool address (L2).
	ValidatorDelegationAddrPrefix = collections.NewPrefix(3)
	// TreasuryAddrPrefix is the collections prefix for the treasury multisig pool address bytes (L37).
	TreasuryAddrPrefix = collections.NewPrefix(4)
)

// ESIStateBankKeeper is the minimal x/bank interface needed by ESIStateKeeper.
type ESIStateBankKeeper interface {
	GetSupply(ctx context.Context, denom string) sdk.Coin
}

// ESIStateGenesis defines the genesis state for the esistate module.
type ESIStateGenesis struct {
	TotalEverMinted            string   `json:"total_ever_minted"`
	VestingCliffEndTime        int64    `json:"vesting_cliff_end_time,omitempty"`
	VestingRestrictedAddresses []string `json:"vesting_restricted_addresses,omitempty"`
	ValidatorDelegationAddress string   `json:"validator_delegation_address,omitempty"`
	// TreasuryAddress is the canonical lowercase bech32 address of the Treasury Option B multisig pool (L37).
	TreasuryAddress string `json:"treasury_address,omitempty"`
	// OnChainFivePctCapEnabled stays false until at least 20 validators are active (L2).
	OnChainFivePctCapEnabled bool `json:"on_chain_five_pct_cap_enabled"`
}

// DefaultESIStateGenesis returns the default genesis state for esistate.
func DefaultESIStateGenesis() ESIStateGenesis {
	return ESIStateGenesis{
		TotalEverMinted: "0",
	}
}

// Validate performs stateless validation of ESIStateGenesis.
func (g ESIStateGenesis) Validate() error {
	if g.TotalEverMinted != "" && g.TotalEverMinted != "0" {
		v, ok := math.NewIntFromString(g.TotalEverMinted)
		if !ok || v.IsNegative() {
			return fmt.Errorf("invalid total_ever_minted: %q", g.TotalEverMinted)
		}
		if v.GT(MaxSupplyUesi) {
			return fmt.Errorf("total_ever_minted (%s) exceeds hard cap (%s)", v, MaxSupplyUesi)
		}
	}
	if g.VestingCliffEndTime < 0 {
		return fmt.Errorf("vesting_cliff_end_time cannot be negative: %d", g.VestingCliffEndTime)
	}
	seen := make(map[string]struct{}, len(g.VestingRestrictedAddresses))
	for _, addr := range g.VestingRestrictedAddresses {
		if addr == "" {
			return fmt.Errorf("vesting_restricted_addresses cannot contain empty address")
		}
		if _, dup := seen[addr]; dup {
			return fmt.Errorf("duplicate address in vesting_restricted_addresses: %s", addr)
		}
		seen[addr] = struct{}{}
	}
	if g.TreasuryAddress == "" {
		return fmt.Errorf("treasury_address must not be empty (L37)")
	}
	if _, err := decodeCanonicalESIAddr(g.TreasuryAddress); err != nil {
		return fmt.Errorf("invalid treasury_address %q (L37): %w", g.TreasuryAddress, err)
	}
	return nil
}

// decodeCanonicalESIAddr decodes a strict canonical lowercase "esi1..." Bech32
// address into its raw bytes (rejecting uppercase, mixed-case, wrong prefix, or
// invalid checksum). Used for genesis validation (L37).
func decodeCanonicalESIAddr(addr string) ([]byte, error) {
	if addr == "" {
		return nil, fmt.Errorf("address is empty")
	}
	if addr != strings.ToLower(addr) {
		return nil, fmt.Errorf("address must be canonical lowercase bech32")
	}
	hrp, bz, err := bech32.DecodeAndConvert(addr)
	if err != nil {
		return nil, err
	}
	if hrp != AccountAddressPrefix {
		return nil, fmt.Errorf("unexpected bech32 prefix %q, expected %q", hrp, AccountAddressPrefix)
	}
	if len(bz) == 0 {
		return nil, fmt.Errorf("decoded address bytes are empty")
	}
	return bz, nil
}

// decodeAnyESIAddrBytes decodes any Bech32 address string (lowercase or uppercase
// ESI1..., or mixed-case normalized to lowercase) into raw address bytes for
// case-insensitive byte comparison in AnteDecorators (L29 / L37).
func decodeAnyESIAddrBytes(addr string) ([]byte, bool) {
	if addr == "" {
		return nil, false
	}
	if hrp, bz, err := bech32.DecodeAndConvert(addr); err == nil && hrp == AccountAddressPrefix && len(bz) > 0 {
		return bz, true
	}
	if lower := strings.ToLower(addr); lower != addr {
		if hrp, bz, err := bech32.DecodeAndConvert(lower); err == nil && hrp == AccountAddressPrefix && len(bz) > 0 {
			return bz, true
		}
	}
	return nil, false
}

// ESIStateKeeper manages ESI Chain's typed chain-level state in its own KVStore.
type ESIStateKeeper struct {
	Schema                 collections.Schema
	TotalEverMinted        collections.Item[math.Int]
	VestingCliffEndTime    collections.Item[int64]
	VestingRestrictedAddrs  collections.KeySet[string]
	ValidatorDelegationAddr collections.Item[string]
	TreasuryAddr            collections.Item[[]byte]
	bankKeeper              ESIStateBankKeeper
}

// NewESIStateKeeper constructs an ESIStateKeeper backed by a dedicated KVStore.
func NewESIStateKeeper(storeService corestore.KVStoreService, bankKeeper ESIStateBankKeeper) *ESIStateKeeper {
	sb := collections.NewSchemaBuilder(storeService)
	k := &ESIStateKeeper{
		TotalEverMinted:        collections.NewItem(sb, TotalEverMintedPrefix, "total_ever_minted", sdk.IntValue),
		VestingCliffEndTime:    collections.NewItem(sb, VestingCliffEndTimePrefix, "vesting_cliff_end_time", collections.Int64Value),
		VestingRestrictedAddrs:  collections.NewKeySet(sb, VestingRestrictedAddrsPrefix, "vesting_restricted_addrs", collections.StringKey),
		ValidatorDelegationAddr: collections.NewItem(sb, ValidatorDelegationAddrPrefix, "validator_delegation_addr", collections.StringValue),
		TreasuryAddr:            collections.NewItem(sb, TreasuryAddrPrefix, "treasury_addr", collections.BytesValue),
		bankKeeper:              bankKeeper,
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

// GetVestingCliffEndTime returns the unix timestamp when the 1-year vesting cliff ends.
func (k *ESIStateKeeper) GetVestingCliffEndTime(ctx context.Context) (int64, bool, error) {
	v, err := k.VestingCliffEndTime.Get(ctx)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return 0, false, nil
		}
		return 0, false, err
	}
	return v, true, nil
}

// GetValidatorDelegationAddress returns the configured validator-delegation pool address (L2).
func (k *ESIStateKeeper) GetValidatorDelegationAddress(ctx context.Context) (string, bool, error) {
	v, err := k.ValidatorDelegationAddr.Get(ctx)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return "", false, nil
		}
		return "", false, err
	}
	return v, true, nil
}

// IsValidatorDelegationAddress reports whether addr is the validator-delegation pool address (L2).
func (k *ESIStateKeeper) IsValidatorDelegationAddress(ctx context.Context, addr string) (bool, error) {
	if addr == "" {
		return false, nil
	}
	poolAddr, found, err := k.GetValidatorDelegationAddress(ctx)
	if err != nil || !found || poolAddr == "" {
		return false, err
	}
	return addr == poolAddr, nil
}

// GetTreasuryAddressBytes returns the canonical raw address bytes of the Treasury pool (L37).
func (k *ESIStateKeeper) GetTreasuryAddressBytes(ctx context.Context) ([]byte, bool, error) {
	bz, err := k.TreasuryAddr.Get(ctx)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}
	if len(bz) == 0 {
		return nil, false, nil
	}
	return bz, true, nil
}

// SetTreasuryAddressBytes stores the canonical raw address bytes of the Treasury pool (L37).
func (k *ESIStateKeeper) SetTreasuryAddressBytes(ctx context.Context, bz []byte) error {
	if len(bz) == 0 {
		return fmt.Errorf("treasury address bytes must not be empty")
	}
	return k.TreasuryAddr.Set(ctx, bz)
}

// IsTreasuryAddressBytes reports whether raw address bytes equal the configured Treasury pool (L37).
func (k *ESIStateKeeper) IsTreasuryAddressBytes(ctx context.Context, addrBytes []byte) (bool, error) {
	if len(addrBytes) == 0 {
		return false, nil
	}
	treasuryBytes, found, err := k.GetTreasuryAddressBytes(ctx)
	if err != nil || !found {
		return false, err
	}
	return bytes.Equal(treasuryBytes, addrBytes), nil
}

// IsVestingRestrictedAddress reports whether addr is one of the vested pools restricted until cliff end.
func (k *ESIStateKeeper) IsVestingRestrictedAddress(ctx context.Context, addr string) (bool, error) {
	if addr == "" {
		return false, nil
	}
	return k.VestingRestrictedAddrs.Has(ctx, addr)
}

// HasVestingRestrictedAddresses reports whether at least one vesting-restricted
// pool address is configured in esistate (used for fail-closed L17 checks).
func (k *ESIStateKeeper) HasVestingRestrictedAddresses(ctx context.Context) (bool, error) {
	found := false
	err := k.VestingRestrictedAddrs.Walk(ctx, nil, func(_ string) (bool, error) {
		found = true
		return true, nil
	})
	if err != nil {
		return false, err
	}
	return found, nil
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
	if err := k.SetTotalEverMinted(ctx, everMinted); err != nil {
		return err
	}
	if gen.VestingCliffEndTime > 0 {
		if err := k.VestingCliffEndTime.Set(ctx, gen.VestingCliffEndTime); err != nil {
			return err
		}
	}
	for _, addr := range gen.VestingRestrictedAddresses {
		if err := k.VestingRestrictedAddrs.Set(ctx, addr); err != nil {
			return err
		}
	}
	if gen.ValidatorDelegationAddress != "" {
		if err := k.ValidatorDelegationAddr.Set(ctx, gen.ValidatorDelegationAddress); err != nil {
			return err
		}
	}
	treasuryBytes, err := decodeCanonicalESIAddr(gen.TreasuryAddress)
	if err != nil {
		return fmt.Errorf("invalid treasury_address %q (L37): %w", gen.TreasuryAddress, err)
	}
	if err := k.TreasuryAddr.Set(ctx, treasuryBytes); err != nil {
		return err
	}
	return nil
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
	cliffEnd, _, err := k.GetVestingCliffEndTime(ctx)
	if err != nil {
		return ESIStateGenesis{}, err
	}
	var addrs []string
	err = k.VestingRestrictedAddrs.Walk(ctx, nil, func(addr string) (bool, error) {
		addrs = append(addrs, addr)
		return false, nil
	})
	if err != nil {
		return ESIStateGenesis{}, err
	}
	sort.Strings(addrs)
	valDelAddr, _, err := k.GetValidatorDelegationAddress(ctx)
	if err != nil {
		return ESIStateGenesis{}, err
	}
	treasuryBytes, foundTreasury, err := k.GetTreasuryAddressBytes(ctx)
	if err != nil {
		return ESIStateGenesis{}, err
	}
	var treasuryAddr string
	if foundTreasury {
		treasuryAddr = sdk.AccAddress(treasuryBytes).String()
	}
	return ESIStateGenesis{
		TotalEverMinted:            v.String(),
		VestingCliffEndTime:        cliffEnd,
		VestingRestrictedAddresses: addrs,
		ValidatorDelegationAddress: valDelAddr,
		TreasuryAddress:            treasuryAddr,
		OnChainFivePctCapEnabled:   false,
	}, nil
}

// ESIStateAppModule implements Cosmos SDK module interfaces for esistate.
type ESIStateAppModule struct {
	keeper *ESIStateKeeper
}

var (
	_ appmodule.AppModule        = ESIStateAppModule{}
	_ module.AppModuleBasic      = ESIStateAppModule{}
	_ module.HasGenesis          = ESIStateAppModule{}
	_ module.HasConsensusVersion = ESIStateAppModule{}
)

// NewESIStateAppModule creates a new ESIStateAppModule.
func NewESIStateAppModule(keeper *ESIStateKeeper) ESIStateAppModule {
	return ESIStateAppModule{keeper: keeper}
}

func (ESIStateAppModule) IsOnePerModuleType()         {}
func (ESIStateAppModule) IsAppModule()                {}
func (ESIStateAppModule) Name() string                { return ESIStateModuleName }
func (ESIStateAppModule) ConsensusVersion() uint64    { return 1 }

func (ESIStateAppModule) RegisterLegacyAminoCodec(*codec.LegacyAmino)                  {}
func (ESIStateAppModule) RegisterInterfaces(codectypes.InterfaceRegistry)              {}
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
