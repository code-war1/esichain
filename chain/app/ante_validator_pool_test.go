package app

import (
	"testing"

	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	govv1beta1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1beta1"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	"github.com/stretchr/testify/require"
)

func TestValidatorPoolNoVoteDecorator(t *testing.T) {
	cdc := newTestAnteCodec(t)
	valDelAcc, _ := makeTestAddr(0x55)
	otherAcc, otherVal := makeTestAddr(0x66)

	env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
	require.NoError(t, env.stateKeeper.InitGenesis(env.ctx, ESIStateGenesis{
		TotalEverMinted:            testESI(1_200_000_000).String(),
		VestingCliffEndTime:        1797638400,
		VestingRestrictedAddresses: []string{otherAcc},
		ValidatorDelegationAddress: valDelAcc,
		TreasuryAddress:            testTreasuryAddr(),
		OnChainFivePctCapEnabled:   false,
	}))

	// Verify export/import round-trip preserves L2 config
	exported, err := env.stateKeeper.ExportGenesis(env.ctx)
	require.NoError(t, err)
	require.Equal(t, valDelAcc, exported.ValidatorDelegationAddress)
	require.False(t, exported.OnChainFivePctCapEnabled)

	dec := NewValidatorPoolNoVoteDecorator(env.stateKeeper, cdc)

	blockedCases := []struct {
		name string
		msg  sdk.Msg
	}{
		{"MsgVote_v1", &govv1.MsgVote{ProposalId: 1, Voter: valDelAcc}},
		{"MsgVote_v1beta1", &govv1beta1.MsgVote{ProposalId: 1, Voter: valDelAcc}},
		{"MsgVoteWeighted_v1", &govv1.MsgVoteWeighted{ProposalId: 1, Voter: valDelAcc}},
		{"MsgVoteWeighted_v1beta1", &govv1beta1.MsgVoteWeighted{ProposalId: 1, Voter: valDelAcc}},
	}

	for _, tc := range blockedCases {
		t.Run("blocked_"+tc.name, func(t *testing.T) {
			_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{tc.msg}}, false, noopAnteNext)
			require.Error(t, err)
			require.ErrorContains(t, err, "permanently prohibited")
		})
	}

	t.Run("nested_vote_inside_wrapper_rejected_L17", func(t *testing.T) {
		wrapped := &govv1.MsgSubmitProposal{
			Messages: []*codectypes.Any{
				mustPackAny(t, &govv1.MsgVote{ProposalId: 1, Voter: valDelAcc}),
			},
		}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{wrapped}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "permanently prohibited")

		hasMsgsWrap := &syntheticHasMsgs{inner: []sdk.Msg{&govv1.MsgVoteWeighted{ProposalId: 2, Voter: valDelAcc}}}
		_, err = dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{hasMsgsWrap}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "permanently prohibited")
	})

	t.Run("corrupt_wrapped_msg_fails_closed_L17", func(t *testing.T) {
		badProp := &govv1.MsgSubmitProposal{Messages: []*codectypes.Any{nil}}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{badProp}}, false, noopAnteNext)
		require.Error(t, err)
	})

	t.Run("delegation_and_redelegation_from_pool_allowed", func(t *testing.T) {
		msgs := []sdk.Msg{
			&stakingtypes.MsgDelegate{DelegatorAddress: valDelAcc, ValidatorAddress: otherVal},
			&stakingtypes.MsgBeginRedelegate{DelegatorAddress: valDelAcc, ValidatorSrcAddress: otherVal, ValidatorDstAddress: otherVal},
			&banktypes.MsgSend{FromAddress: valDelAcc, ToAddress: otherAcc},
		}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: msgs}, false, noopAnteNext)
		require.NoError(t, err)
	})

	t.Run("vote_from_other_address_allowed", func(t *testing.T) {
		msgs := []sdk.Msg{
			&govv1.MsgVote{ProposalId: 1, Voter: otherAcc},
			&govv1.MsgVoteWeighted{ProposalId: 1, Voter: otherAcc},
		}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: msgs}, false, noopAnteNext)
		require.NoError(t, err)
	})

	t.Run("multi_msg_tx_with_allowed_and_blocked_vote_rejected", func(t *testing.T) {
		msgs := []sdk.Msg{
			&stakingtypes.MsgDelegate{DelegatorAddress: valDelAcc, ValidatorAddress: otherVal},
			&govv1.MsgVote{ProposalId: 1, Voter: otherAcc},
			&govv1.MsgVoteWeighted{ProposalId: 2, Voter: valDelAcc},
		}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: msgs}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, valDelAcc)
	})

	t.Run("fail_closed_nil_keeper_nil_codec_unset_addr_L17", func(t *testing.T) {
		nilDec := NewValidatorPoolNoVoteDecorator(nil, cdc)
		_, err := nilDec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{&banktypes.MsgSend{}}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "ESIStateKeeper is nil")

		nilCdcDec := NewValidatorPoolNoVoteDecorator(env.stateKeeper, nil)
		_, err = nilCdcDec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{&banktypes.MsgSend{}}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "codec is nil")

		freshEnv := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
		unsetDec := NewValidatorPoolNoVoteDecorator(freshEnv.stateKeeper, cdc)
		_, err = unsetDec.AnteHandle(freshEnv.ctx, mockTx{msgs: []sdk.Msg{&banktypes.MsgSend{}}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "validator_delegation_address is missing")

		_, err = dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{&govv1.MsgVote{Voter: ""}}}, false, noopAnteNext)
		require.ErrorIs(t, err, sdkerrors.ErrInvalidAddress)
	})
}
