package app

import (
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	govv1beta1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1beta1"
)

// ValidatorPoolNoVoteDecorator permanently blocks governance voting messages
// (MsgVote and MsgVoteWeighted, both gov/v1 and gov/v1beta1) from the
// validator-delegation pool address (L2).
//
// NOTE (L2): On-chain 5% per-validator delegation cap enforcement is
// intentionally OFF until at least 20 validators are active; until then, the
// 5% cap and quarterly rebalancing are enforced operationally by
// node/testnet/validator-delegate.sh.
type ValidatorPoolNoVoteDecorator struct {
	stateKeeper *ESIStateKeeper
}

// NewValidatorPoolNoVoteDecorator creates a new ValidatorPoolNoVoteDecorator.
func NewValidatorPoolNoVoteDecorator(stateKeeper *ESIStateKeeper) ValidatorPoolNoVoteDecorator {
	return ValidatorPoolNoVoteDecorator{stateKeeper: stateKeeper}
}

// AnteHandle inspects every message in tx and permanently rejects MsgVote or
// MsgVoteWeighted submitted by the validator-delegation pool address.
func (d ValidatorPoolNoVoteDecorator) AnteHandle(
	ctx sdk.Context,
	tx sdk.Tx,
	simulate bool,
	next sdk.AnteHandler,
) (sdk.Context, error) {
	if d.stateKeeper == nil {
		return next(ctx, tx, simulate)
	}
	for _, msg := range tx.GetMsgs() {
		voter, isVote := govVoteSigner(msg)
		if !isVote {
			continue
		}
		blocked, err := d.stateKeeper.IsValidatorDelegationAddress(ctx, voter)
		if err != nil {
			return ctx, err
		}
		if blocked {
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
