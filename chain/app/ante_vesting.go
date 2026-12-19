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
// treasury) until the 1-year vesting cliff ends (L1 + L29 / F-01).
//
// Per L17 & L29, it recursively unwraps nested messages, decodes every address
// into canonical raw bytes via AddressCodec (blocking uppercase ESI1... bypasses),
// and fails closed if configuration or address decoding fails.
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
	addrBytesList, displayAddrs, restricted, err := vestingRestrictedSignerBytes(d.stateKeeper, msg)
	if err != nil {
		return err
	}
	if !restricted {
		return nil
	}
	for i, bz := range addrBytesList {
		blocked, err := d.stateKeeper.IsVestingRestrictedBytes(ctx, bz)
		if err != nil {
			return err
		}
		if blocked {
			return errorsmod.Wrapf(
				sdkerrors.ErrUnauthorized,
				"vested pool address %s cannot submit %s before cliff end (%s)",
				displayAddrs[i],
				sdk.MsgTypeURL(msg),
				cliffEnd.Format(time.RFC3339),
			)
		}
	}
	return nil
}

// vestingRestrictedSignerBytes decodes the acting account address(es) for the 6
// message types blocked from vested pools during the cliff into canonical raw bytes (L1 + L29).
// Fails closed with ErrInvalidAddress on malformed, mixed-case, or wrong-prefix addresses.
func vestingRestrictedSignerBytes(sk *ESIStateKeeper, msg sdk.Msg) ([][]byte, []string, bool, error) {
	decodeAcc := func(addr string) ([][]byte, []string, bool, error) {
		bz, err := sk.DecodeAddressBytes(addr)
		if err != nil {
			return nil, nil, true, err
		}
		return [][]byte{bz}, []string{addr}, true, nil
	}

	switch m := msg.(type) {
	case *stakingtypes.MsgDelegate:
		return decodeAcc(m.DelegatorAddress)
	case *stakingtypes.MsgBeginRedelegate:
		return decodeAcc(m.DelegatorAddress)
	case *stakingtypes.MsgCreateValidator:
		var outBz [][]byte
		var outStr []string
		if m.DelegatorAddress != "" {
			bz, err := sk.DecodeAddressBytes(m.DelegatorAddress)
			if err != nil {
				return nil, nil, true, err
			}
			outBz = append(outBz, bz)
			outStr = append(outStr, m.DelegatorAddress)
		}
		if m.ValidatorAddress != "" {
			valBz, err := sdk.ValAddressFromBech32(m.ValidatorAddress)
			if err != nil {
				return nil, nil, true, errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid validator address %q: %v", m.ValidatorAddress, err)
			}
			outBz = append(outBz, []byte(valBz))
			outStr = append(outStr, m.ValidatorAddress)
		}
		if len(outBz) == 0 {
			return nil, nil, true, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, "MsgCreateValidator missing delegator and validator address")
		}
		return outBz, outStr, true, nil
	case *govv1.MsgVote:
		return decodeAcc(m.Voter)
	case *govv1beta1.MsgVote:
		return decodeAcc(m.Voter)
	case *govv1.MsgVoteWeighted:
		return decodeAcc(m.Voter)
	case *govv1beta1.MsgVoteWeighted:
		return decodeAcc(m.Voter)
	case *govv1.MsgDeposit:
		return decodeAcc(m.Depositor)
	case *govv1beta1.MsgDeposit:
		return decodeAcc(m.Depositor)
	case *govv1.MsgSubmitProposal:
		return decodeAcc(m.Proposer)
	case *govv1beta1.MsgSubmitProposal:
		return decodeAcc(m.Proposer)
	default:
		return nil, nil, false, nil
	}
}
