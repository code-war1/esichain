package app

import (
	"bytes"
	"fmt"

	errorsmod "cosmossdk.io/errors"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	govv1beta1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1beta1"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	ibctransfertypes "github.com/cosmos/ibc-go/v11/modules/apps/transfer/types"
)

// TreasuryOptionBDecorator enforces Founder Decision L37 (Treasury Option B)
// on-chain permanently (both before and after the vesting cliff):
//
// Any transaction signed by (or containing any top-level or nested message from)
// the Treasury multisig address may contain ONLY top-level
// /cosmos.distribution.v1beta1.MsgFundCommunityPool messages whose Depositor
// equals the Treasury address.
//
// Security properties:
//   - Compares decoded raw Bech32 address bytes via bytes.Equal (NEVER strings),
//     preventing uppercase ESI1... or mixed-case bypasses (L29).
//   - Inspects nested messages via unwrapAllMsgs (L17).
//   - Fails closed if ESIStateKeeper, codec, or esistate.treasury_address is missing.
//   - Permanent rule: applies both before and after the vesting cliff.
type TreasuryOptionBDecorator struct {
	stateKeeper *ESIStateKeeper
	cdc         codec.Codec
}

// NewTreasuryOptionBDecorator creates a new TreasuryOptionBDecorator.
func NewTreasuryOptionBDecorator(stateKeeper *ESIStateKeeper, cdc codec.Codec) TreasuryOptionBDecorator {
	return TreasuryOptionBDecorator{stateKeeper: stateKeeper, cdc: cdc}
}

// AnteHandle enforces Treasury Option B on every transaction.
func (d TreasuryOptionBDecorator) AnteHandle(
	ctx sdk.Context,
	tx sdk.Tx,
	simulate bool,
	next sdk.AnteHandler,
) (sdk.Context, error) {
	if d.stateKeeper == nil {
		return ctx, errorsmod.Wrap(sdkerrors.ErrLogic, "treasury Option B guard misconfigured: ESIStateKeeper is nil (L37)")
	}
	if d.cdc == nil {
		return ctx, errorsmod.Wrap(sdkerrors.ErrLogic, "treasury Option B guard misconfigured: codec is nil (L37)")
	}

	treasuryBytes, found, err := d.stateKeeper.GetTreasuryAddressBytes(ctx)
	if err != nil {
		return ctx, err
	}
	if !found || len(treasuryBytes) == 0 {
		return ctx, errorsmod.Wrap(sdkerrors.ErrLogic, "treasury Option B guard misconfigured: treasury_address is missing from esistate (L37)")
	}

	topMsgs := tx.GetMsgs()
	allMsgs, err := unwrapAllMsgs(d.cdc, topMsgs)
	if err != nil {
		return ctx, err
	}

	txTouchesTreasury := false

	// 1. Check verified transaction-level signers if available (returns raw [][]byte).
	if sigTx, ok := tx.(authsigning.SigVerifiableTx); ok {
		signers, err := sigTx.GetSigners()
		if err != nil {
			return ctx, errorsmod.Wrapf(sdkerrors.ErrUnauthorized, "failed to extract transaction signers (L37): %v", err)
		}
		for _, s := range signers {
			if bytes.Equal(s, treasuryBytes) {
				txTouchesTreasury = true
				break
			}
		}
	}

	// 2. Check all unwrapped messages (top-level and nested) for any treasury address
	// using both codec GetMsgV1Signers and explicit field decoding (handles uppercase ESI1... and unsigned mockTx).
	if !txTouchesTreasury {
		for _, msg := range allMsgs {
			if msgTouchesTreasury(d.cdc, msg, treasuryBytes) {
				txTouchesTreasury = true
				break
			}
		}
	}

	if !txTouchesTreasury {
		return next(ctx, tx, simulate)
	}

	// Transaction involves the Treasury multisig: enforce strict Option B.
	// Nested/wrapped messages are prohibited (len(allMsgs) must equal len(topMsgs)).
	if len(topMsgs) == 0 {
		return ctx, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "treasury Option B (L37): empty transaction signed by treasury is prohibited")
	}
	if len(allMsgs) != len(topMsgs) {
		return ctx, errorsmod.Wrap(
			sdkerrors.ErrUnauthorized,
			"treasury Option B (L37): nested/wrapped messages involving treasury are prohibited; only top-level MsgFundCommunityPool is allowed",
		)
	}

	for _, msg := range topMsgs {
		fundMsg, ok := msg.(*distrtypes.MsgFundCommunityPool)
		if !ok {
			return ctx, errorsmod.Wrapf(
				sdkerrors.ErrUnauthorized,
				"treasury Option B (L37): treasury may only execute MsgFundCommunityPool (got %T)",
				msg,
			)
		}
		depBytes, ok := decodeAnyESIAddrBytes(fundMsg.Depositor)
		if !ok || !bytes.Equal(depBytes, treasuryBytes) {
			return ctx, errorsmod.Wrapf(
				sdkerrors.ErrUnauthorized,
				"treasury Option B (L37): MsgFundCommunityPool depositor %q must match treasury address",
				fundMsg.Depositor,
			)
		}
	}

	return next(ctx, tx, simulate)
}

func msgTouchesTreasury(cdc codec.Codec, msg sdk.Msg, treasuryBytes []byte) bool {
	// Check protobuf cosmos.msg.v1.signer bytes when available.
	if signers, _, err := cdc.GetMsgV1Signers(msg); err == nil {
		for _, s := range signers {
			if bytes.Equal(s, treasuryBytes) {
				return true
			}
		}
	}

	// Explicitly check common address fields with case-insensitive Bech32 byte decoding
	// so uppercase ESI1... / mixed-case strings cannot evade detection.
	for _, candidate := range extractCandidateAddrs(msg) {
		if bz, ok := decodeAnyESIAddrBytes(candidate); ok && bytes.Equal(bz, treasuryBytes) {
			return true
		}
	}
	return false
}

func extractCandidateAddrs(msg sdk.Msg) []string {
	switch m := msg.(type) {
	case *banktypes.MsgSend:
		return []string{m.FromAddress}
	case *banktypes.MsgMultiSend:
		out := make([]string, 0, len(m.Inputs))
		for _, in := range m.Inputs {
			out = append(out, in.Address)
		}
		return out
	case *stakingtypes.MsgDelegate:
		return []string{m.DelegatorAddress}
	case *stakingtypes.MsgBeginRedelegate:
		return []string{m.DelegatorAddress}
	case *stakingtypes.MsgUndelegate:
		return []string{m.DelegatorAddress}
	case *stakingtypes.MsgCreateValidator:
		if valAddr, err := sdk.ValAddressFromBech32(m.ValidatorAddress); err == nil {
			return []string{sdk.AccAddress(valAddr).String()}
		}
		return []string{m.ValidatorAddress}
	case *govv1.MsgVote:
		return []string{m.Voter}
	case *govv1.MsgVoteWeighted:
		return []string{m.Voter}
	case *govv1.MsgSubmitProposal:
		return []string{m.Proposer}
	case *govv1.MsgDeposit:
		return []string{m.Depositor}
	case *govv1beta1.MsgVote:
		return []string{m.Voter}
	case *govv1beta1.MsgVoteWeighted:
		return []string{m.Voter}
	case *govv1beta1.MsgSubmitProposal:
		return []string{m.Proposer}
	case *govv1beta1.MsgDeposit:
		return []string{m.Depositor}
	case *distrtypes.MsgFundCommunityPool:
		return []string{m.Depositor}
	case *distrtypes.MsgWithdrawDelegatorReward:
		return []string{m.DelegatorAddress}
	case *ibctransfertypes.MsgTransfer:
		return []string{m.Sender}
	default:
		return nil
	}
}

// treasuryGenesisOriginalVestingUesi is the approved 240,000,000 ESI (16% of 1.5B)
// Treasury pool allocation in node/testnet/allocation.json, used solely when
// migrating pre-L37 chains (e.g. v0.53 -> v0.55 or v0.55.1-rehearsal) whose
// genesis predates esistate.treasury_address.
var treasuryGenesisOriginalVestingUesi = fmt.Sprintf("%d", int64(240_000_000)*int64(1_000_000))
