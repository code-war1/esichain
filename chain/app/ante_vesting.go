package app

import (
	"time"

	errorsmod "cosmossdk.io/errors"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	govv1beta1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1beta1"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)

// VestingPoolRestrictionDecorator blocks staking and governance messages from
// the 4 vested pool addresses (founder, investor-reserve, ecosystem-development,
// treasury) until the 1-year vesting cliff ends (L1).
//
// Per L17, it recursively unwraps nested messages and fails closed if
// ESIStateKeeper, codec, cliff end time, or restricted addresses are missing.
type VestingPoolRestrictionDecorator struct {
	stateKeeper *ESIStateKeeper
	cdc         codec.Codec
}

// NewVestingPoolRestrictionDecorator creates a new VestingPoolRestrictionDecorator.
func NewVestingPoolRestrictionDecorator(stateKeeper *ESIStateKeeper, cdc codec.Codec) VestingPoolRestrictionDecorator {
	return VestingPoolRestrictionDecorator{stateKeeper: stateKeeper, cdc: cdc}
}

// AnteHandle inspects every top-level and nested message in tx and rejects
// restricted staking/gov messages from vested pool addresses while
// ctx.BlockTime() < cliffEnd. Fails closed if configuration is missing.
func (d VestingPoolRestrictionDecorator) AnteHandle(
	ctx sdk.Context,
	tx sdk.Tx,
	simulate bool,
	next sdk.AnteHandler,
) (sdk.Context, error) {
	cliffEnd, err := d.loadCliffEnd(ctx)
	if err != nil {
		return ctx, err
	}
	if !ctx.BlockTime().Before(cliffEnd) {
		return next(ctx, tx, simulate)
	}

	allMsgs, err := unwrapAllMsgs(d.cdc, tx.GetMsgs())
	if err != nil {
		return ctx, err
	}

	for _, msg := range allMsgs {
		if err := d.checkVestingMsg(ctx, msg, cliffEnd); err != nil {
			return ctx, err
		}
	}

	return next(ctx, tx, simulate)
}

func (d VestingPoolRestrictionDecorator) loadCliffEnd(ctx sdk.Context) (time.Time, error) {
	if d.stateKeeper == nil {
		return time.Time{}, errorsmod.Wrap(sdkerrors.ErrLogic, "vesting pool restriction misconfigured: ESIStateKeeper is nil")
	}
	if d.cdc == nil {
		return time.Time{}, errorsmod.Wrap(sdkerrors.ErrLogic, "vesting pool restriction misconfigured: codec is nil")
	}
	cliffUnix, found, err := d.stateKeeper.GetVestingCliffEndTime(ctx)
	if err != nil {
		return time.Time{}, err
	}
	if !found || cliffUnix <= 0 {
		return time.Time{}, errorsmod.Wrap(sdkerrors.ErrLogic, "vesting pool restriction misconfigured: vesting_cliff_end_time is missing")
	}
	hasAddrs, err := d.stateKeeper.HasVestingRestrictedAddresses(ctx)
	if err != nil {
		return time.Time{}, err
	}
	if !hasAddrs {
		return time.Time{}, errorsmod.Wrap(sdkerrors.ErrLogic, "vesting pool restriction misconfigured: vesting_restricted_addresses is empty")
	}
	return time.Unix(cliffUnix, 0).UTC(), nil
}

func (d VestingPoolRestrictionDecorator) checkVestingMsg(ctx sdk.Context, msg sdk.Msg, cliffEnd time.Time) error {
	signers, restricted := vestingRestrictedSigners(msg)
	if !restricted {
		return nil
	}
	for _, addr := range signers {
		blocked, err := d.stateKeeper.IsVestingRestrictedAddress(ctx, addr)
		if err != nil {
			return err
		}
		if blocked {
			return errorsmod.Wrapf(
				sdkerrors.ErrUnauthorized,
				"vested pool address %s cannot submit %s before cliff end (%s)",
				addr,
				sdk.MsgTypeURL(msg),
				cliffEnd.Format(time.RFC3339),
			)
		}
	}
	return nil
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
