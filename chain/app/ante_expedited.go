package app

import (
	errorsmod "cosmossdk.io/errors"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
)

const (
	msgSoftwareUpgradeTypeURL = "/cosmos.upgrade.v1beta1.MsgSoftwareUpgrade"
	msgCancelUpgradeTypeURL   = "/cosmos.upgrade.v1beta1.MsgCancelUpgrade"
)

// ExpeditedGovRestrictionDecorator restricts expedited governance proposals
// (gov/v1 MsgSubmitProposal with Expedited == true) so they are allowed ONLY
// when every contained message is MsgSoftwareUpgrade or MsgCancelUpgrade (L6).
//
// Per L17, it recursively unwraps nested messages and fails closed if
// ESIStateKeeper, codec, or esistate initialization is missing.
type ExpeditedGovRestrictionDecorator struct {
	stateKeeper *ESIStateKeeper
	cdc         codec.Codec
}

// NewExpeditedGovRestrictionDecorator creates a new ExpeditedGovRestrictionDecorator.
func NewExpeditedGovRestrictionDecorator(stateKeeper *ESIStateKeeper, cdc codec.Codec) ExpeditedGovRestrictionDecorator {
	return ExpeditedGovRestrictionDecorator{stateKeeper: stateKeeper, cdc: cdc}
}

// AnteHandle inspects every top-level and nested message in tx and rejects any
// expedited governance proposal that is empty or contains any non-upgrade
// message. Fails closed if configuration is missing.
func (d ExpeditedGovRestrictionDecorator) AnteHandle(
	ctx sdk.Context,
	tx sdk.Tx,
	simulate bool,
	next sdk.AnteHandler,
) (sdk.Context, error) {
	if err := d.verifyConfigured(ctx); err != nil {
		return ctx, err
	}

	allMsgs, err := unwrapAllMsgs(d.cdc, tx.GetMsgs())
	if err != nil {
		return ctx, err
	}

	for _, msg := range allMsgs {
		prop, ok := msg.(*govv1.MsgSubmitProposal)
		if !ok || !prop.Expedited {
			continue
		}
		if err := d.checkExpeditedProposal(prop); err != nil {
			return ctx, err
		}
	}
	return next(ctx, tx, simulate)
}

func (d ExpeditedGovRestrictionDecorator) verifyConfigured(ctx sdk.Context) error {
	if d.stateKeeper == nil {
		return errorsmod.Wrap(sdkerrors.ErrLogic, "expedited gov restriction misconfigured: ESIStateKeeper is nil")
	}
	if d.cdc == nil {
		return errorsmod.Wrap(sdkerrors.ErrLogic, "expedited gov restriction misconfigured: codec is nil")
	}
	_, found, err := d.stateKeeper.GetTotalEverMinted(ctx)
	if err != nil {
		return err
	}
	if !found {
		return errorsmod.Wrap(sdkerrors.ErrLogic, "expedited gov restriction misconfigured: esistate is not initialized")
	}
	return nil
}

func (d ExpeditedGovRestrictionDecorator) checkExpeditedProposal(prop *govv1.MsgSubmitProposal) error {
	if len(prop.Messages) == 0 {
		return errorsmod.Wrap(
			sdkerrors.ErrInvalidRequest,
			"expedited governance proposals must contain at least one upgrade message",
		)
	}
	for _, anyMsg := range prop.Messages {
		if !isAllowedExpeditedTypeURL(anyMsg.TypeUrl) {
			return errorsmod.Wrapf(
				sdkerrors.ErrUnauthorized,
				"expedited governance proposals may only contain MsgSoftwareUpgrade or MsgCancelUpgrade (got %s)",
				anyMsg.TypeUrl,
			)
		}
		inner, err := unpackAnyAsMsg(d.cdc, anyMsg)
		if err != nil {
			return err
		}
		if !isAllowedExpeditedConcreteMsg(inner) {
			return errorsmod.Wrapf(
				sdkerrors.ErrUnauthorized,
				"expedited governance proposals may only contain MsgSoftwareUpgrade or MsgCancelUpgrade (got %T)",
				inner,
			)
		}
	}
	return nil
}

func isAllowedExpeditedTypeURL(typeURL string) bool {
	return typeURL == msgSoftwareUpgradeTypeURL || typeURL == msgCancelUpgradeTypeURL
}

func isAllowedExpeditedConcreteMsg(msg sdk.Msg) bool {
	switch msg.(type) {
	case *upgradetypes.MsgSoftwareUpgrade, *upgradetypes.MsgCancelUpgrade:
		return true
	default:
		return false
	}
}
