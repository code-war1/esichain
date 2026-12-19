package app

import (
	"encoding/json"
	"fmt"

	errorsmod "cosmossdk.io/errors"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)

// DenomInvariantDecorator enforces L36 on-chain: x/mint MintDenom and x/staking
// BondDenom are permanently locked to ESIBondDenom ("uesi"). Any MsgUpdateParams
// attempting to change either denom — top-level or nested inside a governance
// proposal or wrapper message (via unwrapAllMsgs / L17) — is rejected.
type DenomInvariantDecorator struct {
	cdc codec.Codec
}

// NewDenomInvariantDecorator creates a new DenomInvariantDecorator.
func NewDenomInvariantDecorator(cdc codec.Codec) DenomInvariantDecorator {
	return DenomInvariantDecorator{cdc: cdc}
}

// AnteHandle inspects every top-level and nested message in tx and rejects any
// x/mint or x/staking MsgUpdateParams whose denom is not ESIBondDenom ("uesi").
func (d DenomInvariantDecorator) AnteHandle(
	ctx sdk.Context,
	tx sdk.Tx,
	simulate bool,
	next sdk.AnteHandler,
) (sdk.Context, error) {
	if d.cdc == nil {
		return ctx, errorsmod.Wrap(sdkerrors.ErrLogic, "denom invariant decorator misconfigured: codec is nil")
	}

	allMsgs, err := unwrapAllMsgs(d.cdc, tx.GetMsgs())
	if err != nil {
		return ctx, err
	}

	for _, msg := range allMsgs {
		switch m := msg.(type) {
		case *minttypes.MsgUpdateParams:
			if m.Params.MintDenom != ESIBondDenom {
				return ctx, errorsmod.Wrapf(
					sdkerrors.ErrUnauthorized,
					"x/mint MintDenom is permanently locked to %q and cannot be changed to %q (L36)",
					ESIBondDenom,
					m.Params.MintDenom,
				)
			}
		case *stakingtypes.MsgUpdateParams:
			if m.Params.BondDenom != ESIBondDenom {
				return ctx, errorsmod.Wrapf(
					sdkerrors.ErrUnauthorized,
					"x/staking BondDenom is permanently locked to %q and cannot be changed to %q (L36)",
					ESIBondDenom,
					m.Params.BondDenom,
				)
			}
		}
	}

	return next(ctx, tx, simulate)
}

// ValidateESIDenomGenesis checks at genesis (InitChainer) that x/mint MintDenom
// and x/staking BondDenom are both strictly set to ESIBondDenom ("uesi") (L36).
func ValidateESIDenomGenesis(cdc codec.JSONCodec, appState map[string]json.RawMessage) error {
	rawMint, ok := appState[minttypes.ModuleName]
	if !ok || len(rawMint) == 0 {
		return fmt.Errorf("missing %s genesis state (L36)", minttypes.ModuleName)
	}
	var mintGen minttypes.GenesisState
	if err := cdc.UnmarshalJSON(rawMint, &mintGen); err != nil {
		return fmt.Errorf("failed to unmarshal %s genesis state (L36): %w", minttypes.ModuleName, err)
	}
	if mintGen.Params.MintDenom != ESIBondDenom {
		return fmt.Errorf("genesis x/mint MintDenom must be %q, got %q (L36)", ESIBondDenom, mintGen.Params.MintDenom)
	}

	rawStaking, ok := appState[stakingtypes.ModuleName]
	if !ok || len(rawStaking) == 0 {
		return fmt.Errorf("missing %s genesis state (L36)", stakingtypes.ModuleName)
	}
	var stakingGen stakingtypes.GenesisState
	if err := cdc.UnmarshalJSON(rawStaking, &stakingGen); err != nil {
		return fmt.Errorf("failed to unmarshal %s genesis state (L36): %w", stakingtypes.ModuleName, err)
	}
	if stakingGen.Params.BondDenom != ESIBondDenom {
		return fmt.Errorf("genesis x/staking BondDenom must be %q, got %q (L36)", ESIBondDenom, stakingGen.Params.BondDenom)
	}
	return nil
}
