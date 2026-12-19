package app

import (
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	govv1beta1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1beta1"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	"github.com/stretchr/testify/require"
)

type mockTx struct {
	msgs []sdk.Msg
}

func (m mockTx) GetMsgs() []sdk.Msg                  { return m.msgs }
func (m mockTx) GetMsgsV2() ([]proto.Message, error) { return nil, nil }

func noopAnteNext(ctx sdk.Context, _ sdk.Tx, _ bool) (sdk.Context, error) {
	return ctx, nil
}

func makeTestAddr(seed byte) (string, string) {
	bz := make([]byte, 20)
	for i := range bz {
		bz[i] = seed
	}
	return sdk.AccAddress(bz).String(), sdk.ValAddress(bz).String()
}

func TestVestingPoolRestrictionDecorator_AllBlockedMessagesBeforeCliff(t *testing.T) {
	cdc := newTestAnteCodec(t)
	founderAcc, founderVal := makeTestAddr(0x11)
	investorAcc, _ := makeTestAddr(0x22)
	ecoAcc, _ := makeTestAddr(0x33)
	treasuryAcc, _ := makeTestAddr(0x44)
	normalAcc, normalVal := makeTestAddr(0x99)

	cliffEnd := time.Date(2027, 12, 19, 0, 0, 0, 0, time.UTC)
	beforeCliff := cliffEnd.Add(-1 * time.Second)
	atCliff := cliffEnd
	afterCliff := cliffEnd.Add(1 * time.Hour)

	env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
	require.NoError(t, env.stateKeeper.InitGenesis(env.ctx, ESIStateGenesis{
		TotalEverMinted:            testESI(1_200_000_000).String(),
		TreasuryAddress:            testTreasuryAddr(),
		VestingCliffEndTime:        cliffEnd.Unix(),
		VestingRestrictedAddresses: []string{founderAcc, investorAcc, ecoAcc, treasuryAcc},
		ValidatorDelegationAddress: normalAcc,
	}))

	// Verify export/import round-trip preserves L1 config
	exported, err := env.stateKeeper.ExportGenesis(env.ctx)
	require.NoError(t, err)
	require.Equal(t, cliffEnd.Unix(), exported.VestingCliffEndTime)
	require.ElementsMatch(t, []string{founderAcc, investorAcc, ecoAcc, treasuryAcc}, exported.VestingRestrictedAddresses)

	dec := NewVestingPoolRestrictionDecorator(env.stateKeeper, cdc)

	blockedCases := []struct {
		name string
		msg  sdk.Msg
	}{
		{"MsgDelegate", &stakingtypes.MsgDelegate{DelegatorAddress: founderAcc, ValidatorAddress: normalVal}},
		{"MsgBeginRedelegate", &stakingtypes.MsgBeginRedelegate{DelegatorAddress: investorAcc, ValidatorSrcAddress: normalVal, ValidatorDstAddress: normalVal}},
		{"MsgCreateValidator_via_ValAddr", &stakingtypes.MsgCreateValidator{ValidatorAddress: founderVal}},
		{"MsgCreateValidator_via_DelegatorAddr", &stakingtypes.MsgCreateValidator{DelegatorAddress: founderAcc}},
		{"MsgVote_v1", &govv1.MsgVote{ProposalId: 1, Voter: ecoAcc}},
		{"MsgVote_v1beta1", &govv1beta1.MsgVote{ProposalId: 1, Voter: ecoAcc}},
		{"MsgVoteWeighted_v1", &govv1.MsgVoteWeighted{ProposalId: 1, Voter: treasuryAcc}},
		{"MsgVoteWeighted_v1beta1", &govv1beta1.MsgVoteWeighted{ProposalId: 1, Voter: treasuryAcc}},
		{"MsgDeposit_v1", &govv1.MsgDeposit{ProposalId: 1, Depositor: founderAcc}},
		{"MsgDeposit_v1beta1", &govv1beta1.MsgDeposit{ProposalId: 1, Depositor: investorAcc}},
	}

	for _, tc := range blockedCases {
		t.Run("before_cliff_blocked_"+tc.name, func(t *testing.T) {
			ctx := env.ctx.WithBlockTime(beforeCliff)
			_, err := dec.AnteHandle(ctx, mockTx{msgs: []sdk.Msg{tc.msg}}, false, noopAnteNext)
			require.Error(t, err)
			require.ErrorContains(t, err, "before cliff end")
		})
		t.Run("at_cliff_allowed_"+tc.name, func(t *testing.T) {
			ctx := env.ctx.WithBlockTime(atCliff)
			_, err := dec.AnteHandle(ctx, mockTx{msgs: []sdk.Msg{tc.msg}}, false, noopAnteNext)
			require.NoError(t, err)
		})
		t.Run("after_cliff_allowed_"+tc.name, func(t *testing.T) {
			ctx := env.ctx.WithBlockTime(afterCliff)
			_, err := dec.AnteHandle(ctx, mockTx{msgs: []sdk.Msg{tc.msg}}, false, noopAnteNext)
			require.NoError(t, err)
		})
	}

	t.Run("nested_blocked_msg_inside_gov_proposal_rejected_L17", func(t *testing.T) {
		ctx := env.ctx.WithBlockTime(beforeCliff)
		nested := &govv1.MsgSubmitProposal{
			Proposer: normalAcc,
			Messages: []*codectypes.Any{
				mustPackAny(t, &stakingtypes.MsgDelegate{DelegatorAddress: founderAcc, ValidatorAddress: normalVal}),
			},
		}
		_, err := dec.AnteHandle(ctx, mockTx{msgs: []sdk.Msg{nested}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "before cliff end")
	})

	t.Run("nested_blocked_msg_inside_has_msgs_wrapper_rejected_L17", func(t *testing.T) {
		ctx := env.ctx.WithBlockTime(beforeCliff)
		wrapper := &syntheticHasMsgs{inner: []sdk.Msg{&govv1.MsgVote{ProposalId: 1, Voter: treasuryAcc}}}
		_, err := dec.AnteHandle(ctx, mockTx{msgs: []sdk.Msg{wrapper}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "before cliff end")
	})

	t.Run("corrupt_wrapped_msg_fails_closed_L17", func(t *testing.T) {
		ctx := env.ctx.WithBlockTime(beforeCliff)
		badProp := &govv1.MsgSubmitProposal{Messages: []*codectypes.Any{nil}}
		_, err := dec.AnteHandle(ctx, mockTx{msgs: []sdk.Msg{badProp}}, false, noopAnteNext)
		require.Error(t, err)
	})

	t.Run("non_restricted_signer_allowed_before_cliff", func(t *testing.T) {
		ctx := env.ctx.WithBlockTime(beforeCliff)
		msgs := []sdk.Msg{
			&stakingtypes.MsgDelegate{DelegatorAddress: normalAcc, ValidatorAddress: normalVal},
			&stakingtypes.MsgCreateValidator{ValidatorAddress: normalVal},
			&govv1.MsgVote{ProposalId: 1, Voter: normalAcc},
			&govv1.MsgDeposit{ProposalId: 1, Depositor: normalAcc},
		}
		_, err := dec.AnteHandle(ctx, mockTx{msgs: msgs}, false, noopAnteNext)
		require.NoError(t, err)
	})

	t.Run("multi_msg_tx_with_allowed_and_blocked_rejected", func(t *testing.T) {
		ctx := env.ctx.WithBlockTime(beforeCliff)
		msgs := []sdk.Msg{
			&banktypes.MsgSend{FromAddress: founderAcc, ToAddress: normalAcc},
			&govv1.MsgVote{ProposalId: 1, Voter: normalAcc},
			&stakingtypes.MsgDelegate{DelegatorAddress: treasuryAcc, ValidatorAddress: normalVal},
		}
		_, err := dec.AnteHandle(ctx, mockTx{msgs: msgs}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, treasuryAcc)
	})

	t.Run("multi_msg_tx_all_allowed_passed", func(t *testing.T) {
		ctx := env.ctx.WithBlockTime(beforeCliff)
		msgs := []sdk.Msg{
			&banktypes.MsgSend{FromAddress: founderAcc, ToAddress: normalAcc},
			&stakingtypes.MsgDelegate{DelegatorAddress: normalAcc, ValidatorAddress: normalVal},
		}
		_, err := dec.AnteHandle(ctx, mockTx{msgs: msgs}, false, noopAnteNext)
		require.NoError(t, err)
	})
}

func TestVestingPoolRestrictionDecorator_FailClosedAndEdgeCases(t *testing.T) {
	cdc := newTestAnteCodec(t)
	founderAcc, _ := makeTestAddr(0x11)
	cliffEnd := time.Date(2027, 12, 19, 0, 0, 0, 0, time.UTC)

	t.Run("nil_keeper_fails_closed_L17", func(t *testing.T) {
		env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
		dec := NewVestingPoolRestrictionDecorator(nil, cdc)
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{&banktypes.MsgSend{}}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "ESIStateKeeper is nil")
	})

	t.Run("nil_codec_fails_closed_L17", func(t *testing.T) {
		env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
		dec := NewVestingPoolRestrictionDecorator(env.stateKeeper, nil)
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{&banktypes.MsgSend{}}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "codec is nil")
	})

	t.Run("unset_cliff_fails_closed_L17", func(t *testing.T) {
		env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
		dec := NewVestingPoolRestrictionDecorator(env.stateKeeper, cdc)
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{&banktypes.MsgSend{}}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "vesting_cliff_end_time is missing")
	})

	t.Run("empty_restricted_addresses_fails_closed_L17", func(t *testing.T) {
		env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
		// L32: InitGenesis now rejects empty VestingRestrictedAddresses; write cliff directly to test AnteHandler defense-in-depth.
		require.NoError(t, env.stateKeeper.VestingCliffEndTime.Set(env.ctx, cliffEnd.Unix()))
		dec := NewVestingPoolRestrictionDecorator(env.stateKeeper, cdc)
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{&banktypes.MsgSend{}}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "vesting_restricted_addresses is empty")
	})

	t.Run("empty_signer_and_invalid_valoper_fails_closed", func(t *testing.T) {
		a2, _ := makeTestAddr(0x02)
		a3, _ := makeTestAddr(0x03)
		a4, _ := makeTestAddr(0x04)
		env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
		require.NoError(t, env.stateKeeper.InitGenesis(env.ctx, ESIStateGenesis{
			TotalEverMinted:            testESI(1_200_000_000).String(),
			TreasuryAddress:            testTreasuryAddr(),
			VestingCliffEndTime:        cliffEnd.Unix(),
			VestingRestrictedAddresses: []string{founderAcc, a2, a3, a4},
			ValidatorDelegationAddress: founderAcc,
		}))
		dec := NewVestingPoolRestrictionDecorator(env.stateKeeper, cdc)
		ctx := env.ctx.WithBlockTime(cliffEnd.Add(-time.Minute))
		_, err := dec.AnteHandle(ctx, mockTx{msgs: []sdk.Msg{
			&stakingtypes.MsgCreateValidator{ValidatorAddress: "not-bech32"},
		}}, false, noopAnteNext)
		require.ErrorIs(t, err, sdkerrors.ErrInvalidAddress)
		_, err = dec.AnteHandle(ctx, mockTx{msgs: []sdk.Msg{
			&govv1.MsgVote{Voter: ""},
		}}, false, noopAnteNext)
		require.ErrorIs(t, err, sdkerrors.ErrInvalidAddress)
	})

	t.Run("genesis_validation_rejects_negative_cliff_empty_and_dup_addrs", func(t *testing.T) {
		require.Error(t, ESIStateGenesis{VestingCliffEndTime: -1}.Validate())
		require.Error(t, ESIStateGenesis{VestingRestrictedAddresses: []string{""}}.Validate())
		require.Error(t, ESIStateGenesis{VestingRestrictedAddresses: []string{founderAcc, founderAcc}}.Validate())
	})
}

// TestL29_VestingBlocksMsgSubmitProposal verifies Item 15:
// Both gov/v1 and gov/v1beta1 MsgSubmitProposal from a vested pool (lowercase,
// uppercase ESI1..., mixed-case, wrong-prefix) are refused before the cliff
// using decoded address byte comparison, and allowed after the cliff.
func TestL29_VestingBlocksMsgSubmitProposal(t *testing.T) {
	cdc := newTestAnteCodec(t)
	founderAcc, _ := makeTestAddr(0x11)
	investorAcc, _ := makeTestAddr(0x22)
	ecoAcc, _ := makeTestAddr(0x33)
	treasuryAcc, _ := makeTestAddr(0x44)
	valDelAcc, _ := makeTestAddr(0x55)
	normalAcc, _ := makeTestAddr(0x99)

	cliffEnd := time.Date(2027, 12, 19, 0, 0, 0, 0, time.UTC)
	beforeCliff := cliffEnd.Add(-1 * time.Hour)
	afterCliff := cliffEnd.Add(1 * time.Hour)

	env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
	require.NoError(t, env.stateKeeper.InitGenesis(env.ctx, ESIStateGenesis{
		TotalEverMinted:            testESI(1_200_000_000).String(),
		VestingCliffEndTime:        cliffEnd.Unix(),
		VestingRestrictedAddresses: []string{founderAcc, investorAcc, ecoAcc, treasuryAcc},
		ValidatorDelegationAddress: valDelAcc,
		TreasuryAddress:            treasuryAcc,
	}))
	dec := NewVestingPoolRestrictionDecorator(env.stateKeeper, cdc)

	founderUpper := strings.ToUpper(founderAcc)
	founderMixed := "Esi" + founderAcc[3:]
	wrongPrefix := "cosmos1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqnrql8a"

	ctxBefore := env.ctx.WithBlockTime(beforeCliff)
	for _, tc := range []struct {
		name string
		msg  sdk.Msg
	}{
		{"v1_lower", &govv1.MsgSubmitProposal{Proposer: founderAcc}},
		{"v1_upper", &govv1.MsgSubmitProposal{Proposer: founderUpper}},
		{"v1_mixed", &govv1.MsgSubmitProposal{Proposer: founderMixed}},
		{"v1_wrong_prefix", &govv1.MsgSubmitProposal{Proposer: wrongPrefix}},
		{"v1beta1_lower", &govv1beta1.MsgSubmitProposal{Proposer: founderAcc}},
		{"v1beta1_upper", &govv1beta1.MsgSubmitProposal{Proposer: founderUpper}},
		{"v1beta1_mixed", &govv1beta1.MsgSubmitProposal{Proposer: founderMixed}},
		{"v1beta1_wrong_prefix", &govv1beta1.MsgSubmitProposal{Proposer: wrongPrefix}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := dec.AnteHandle(ctxBefore, mockTx{msgs: []sdk.Msg{tc.msg}}, false, noopAnteNext)
			require.Error(t, err, "expected %s to be refused before cliff", tc.name)
		})
	}

	// Non-restricted account allowed before cliff
	_, err := dec.AnteHandle(ctxBefore, mockTx{msgs: []sdk.Msg{&govv1.MsgSubmitProposal{Proposer: normalAcc}}}, false, noopAnteNext)
	require.NoError(t, err)

	// Vested pool allowed after cliff
	ctxAfter := env.ctx.WithBlockTime(afterCliff)
	_, err = dec.AnteHandle(ctxAfter, mockTx{msgs: []sdk.Msg{&govv1.MsgSubmitProposal{Proposer: founderAcc}}}, false, noopAnteNext)
	require.NoError(t, err)
}
