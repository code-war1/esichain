package app

import (
	errorsmod "cosmossdk.io/errors"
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
type ExpeditedGovRestrictionDecorator struct{}

// NewExpeditedGovRestrictionDecorator creates a new ExpeditedGovRestrictionDecorator.
func NewExpeditedGovRestrictionDecorator() ExpeditedGovRestrictionDecorator {
	return ExpeditedGovRestrictionDecorator{}
}

// AnteHandle inspects every message in tx and rejects any expedited governance
// proposal that is empty or contains any non-upgrade message.
func (d ExpeditedGovRestrictionDecorator) AnteHandle(
	ctx sdk.Context,
	tx sdk.Tx,
	simulate bool,
	next sdk.AnteHandler,
) (sdk.Context, error) {
	for _, msg := range tx.GetMsgs() {
		prop, ok := msg.(*govv1.MsgSubmitProposal)
		if !ok || !prop.Expedited {
			continue
		}
		if len(prop.Messages) == 0 {
			return ctx, errorsmod.Wrap(
				sdkerrors.ErrInvalidRequest,
				"expedited governance proposals must contain at least one upgrade message",
			)
		}
		for _, anyMsg := range prop.Messages {
			if anyMsg == nil || !isAllowedExpeditedTypeURL(anyMsg.TypeUrl) {
				typeURL := "<nil>"
				if anyMsg != nil {
					typeURL = anyMsg.TypeUrl
				}
				return ctx, errorsmod.Wrapf(
					sdkerrors.ErrUnauthorized,
					"expedited governance proposals may only contain MsgSoftwareUpgrade or MsgCancelUpgrade (got %s)",
					typeURL,
				)
			}
		}
	}
	return next(ctx, tx, simulate)
}

func isAllowedExpeditedTypeURL(typeURL string) bool {
	return typeURL == msgSoftwareUpgradeTypeURL || typeURL == msgCancelUpgradeTypeURL
}
