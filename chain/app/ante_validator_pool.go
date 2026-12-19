package app

import (
	errorsmod "cosmossdk.io/errors"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	govv1beta1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1beta1"
)

// ValidatorPoolNoVoteDecorator permanently blocks governance voting messages
// (MsgVote and MsgVoteWeighted, both gov/v1 and gov/v1beta1) from the
// validator-delegation pool address (L2).
//
// Per L17, it recursively unwraps nested messages and fails closed if
// ESIStateKeeper, codec, or validator_delegation_address is missing.
//
// NOTE (L2): On-chain 5% per-validator delegation cap enforcement is
// intentionally OFF until at least 20 validators are active; until then, the
// 5% cap and quarterly rebalancing are enforced operationally by
// node/testnet/validator-delegate.sh.
type ValidatorPoolNoVoteDecorator struct {
	stateKeeper *ESIStateKeeper
	cdc         codec.Codec
}

// NewValidatorPoolNoVoteDecorator creates a new ValidatorPoolNoVoteDecorator.
func NewValidatorPoolNoVoteDecorator(stateKeeper *ESIStateKeeper, cdc codec.Codec) ValidatorPoolNoVoteDecorator {
	return ValidatorPoolNoVoteDecorator{stateKeeper: stateKeeper, cdc: cdc}
}

// AnteHandle inspects every top-level and nested message in tx and permanently
// rejects MsgVote or MsgVoteWeighted submitted by the validator-delegation pool
// address. Fails closed if configuration is missing.
func (d ValidatorPoolNoVoteDecorator) AnteHandle(
	ctx sdk.Context,
	tx sdk.Tx,
	simulate bool,
	next sdk.AnteHandler,
) (sdk.Context, error) {
	poolAddr, err := d.loadValidatorDelegationAddr(ctx)
	if err != nil {
		return ctx, err
	}

	allMsgs, err := unwrapAllMsgs(d.cdc, tx.GetMsgs())
	if err != nil {
		return ctx, err
	}

	for _, msg := range allMsgs {
		voter, isVote := govVoteSigner(msg)
		if !isVote {
			continue
		}
		if voter == poolAddr {
			return ctx, errorsmod.Wrapf(
				sdkerrors.ErrUnauthorized,
				"validator-delegation pool address %s is permanently prohibited from submitting %s",
				voter,
				sdk.MsgTypeURL(msg),
			)
		}
	}
	return next(ctx, tx, simulate)
}

func (d ValidatorPoolNoVoteDecorator) loadValidatorDelegationAddr(ctx sdk.Context) (string, error) {
	if d.stateKeeper == nil {
		return "", errorsmod.Wrap(sdkerrors.ErrLogic, "validator pool restriction misconfigured: ESIStateKeeper is nil")
	}
	if d.cdc == nil {
		return "", errorsmod.Wrap(sdkerrors.ErrLogic, "validator pool restriction misconfigured: codec is nil")
	}
	poolAddr, found, err := d.stateKeeper.GetValidatorDelegationAddress(ctx)
	if err != nil {
		return "", err
	}
	if !found || poolAddr == "" {
		return "", errorsmod.Wrap(sdkerrors.ErrLogic, "validator pool restriction misconfigured: validator_delegation_address is missing")
	}
	return poolAddr, nil
}

func govVoteSigner(msg sdk.Msg) (string, bool) {
	switch m := msg.(type) {
	case *govv1.MsgVote:
		return m.Voter, true
	case *govv1beta1.MsgVote:
		return m.Voter, true
	case *govv1.MsgVoteWeighted:
		return m.Voter, true
	case *govv1beta1.MsgVoteWeighted:
		return m.Voter, true
	default:
		return "", false
	}
}
