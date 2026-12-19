package app

import (
	"time"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	govv1beta1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1beta1"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)

// VestingPoolRestrictionDecorator blocks staking and governance messages from
// the 4 vested pool addresses (founder, investor-reserve, ecosystem-development,
// treasury) until the 1-year vesting cliff ends (L1).
type VestingPoolRestrictionDecorator struct {
	stateKeeper *ESIStateKeeper
}

// NewVestingPoolRestrictionDecorator creates a new VestingPoolRestrictionDecorator.
func NewVestingPoolRestrictionDecorator(stateKeeper *ESIStateKeeper) VestingPoolRestrictionDecorator {
	return VestingPoolRestrictionDecorator{stateKeeper: stateKeeper}
}

// AnteHandle inspects every message in tx and rejects restricted staking/gov
// messages from vested pool addresses while ctx.BlockTime() < cliffEnd.
func (d VestingPoolRestrictionDecorator) AnteHandle(
	ctx sdk.Context,
	tx sdk.Tx,
	simulate bool,
	next sdk.AnteHandler,
) (sdk.Context, error) {
	if d.stateKeeper == nil {
		return next(ctx, tx, simulate)
	}
	cliffUnix, found, err := d.stateKeeper.GetVestingCliffEndTime(ctx)
	if err != nil {
		return ctx, err
	}
	if !found || cliffUnix <= 0 {
		return next(ctx, tx, simulate)
	}
	cliffEnd := time.Unix(cliffUnix, 0).UTC()
	if !ctx.BlockTime().Before(cliffEnd) {
		return next(ctx, tx, simulate)
	}

	for _, msg := range tx.GetMsgs() {
		signers, restricted := vestingRestrictedSigners(msg)
		if !restricted {
			continue
		}
		for _, addr := range signers {
			blocked, err := d.stateKeeper.IsVestingRestrictedAddress(ctx, addr)
			if err != nil {
				return ctx, err
			}
			if blocked {
				return ctx, errorsmod.Wrapf(
					sdkerrors.ErrUnauthorized,
					"vested pool address %s cannot submit %s before cliff end (%s)",
					addr,
					sdk.MsgTypeURL(msg),
					cliffEnd.Format(time.RFC3339),
				)
			}
		}
	}

	return next(ctx, tx, simulate)
}

// vestingRestrictedSigners extracts the acting account address(es) for the 6
// message types blocked from vested pools during the cliff (L1).
func vestingRestrictedSigners(msg sdk.Msg) ([]string, bool) {
	switch m := msg.(type) {
	case *stakingtypes.MsgDelegate:
		return []string{m.DelegatorAddress}, true
	case *stakingtypes.MsgBeginRedelegate:
		return []string{m.DelegatorAddress}, true
	case *stakingtypes.MsgCreateValidator:
		var addrs []string
		if m.DelegatorAddress != "" {
			addrs = append(addrs, m.DelegatorAddress)
		}
		if m.ValidatorAddress != "" {
			if valBz, err := sdk.ValAddressFromBech32(m.ValidatorAddress); err == nil {
				addrs = append(addrs, sdk.AccAddress(valBz).String())
			}
		}
		return addrs, true
	case *govv1.MsgVote:
		return []string{m.Voter}, true
	case *govv1beta1.MsgVote:
		return []string{m.Voter}, true
	case *govv1.MsgVoteWeighted:
		return []string{m.Voter}, true
	case *govv1beta1.MsgVoteWeighted:
		return []string{m.Voter}, true
	case *govv1.MsgDeposit:
		return []string{m.Depositor}, true
	case *govv1beta1.MsgDeposit:
		return []string{m.Depositor}, true
	default:
		return nil, false
	}
}

