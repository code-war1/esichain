package app

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	govv1beta1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1beta1"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	"github.com/stretchr/testify/require"
)

func TestValidatorPoolNoVoteDecorator(t *testing.T) {
	valDelAcc, _ := makeTestAddr(0x55)
	otherAcc, otherVal := makeTestAddr(0x66)

	env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
	require.NoError(t, env.stateKeeper.InitGenesis(env.ctx, ESIStateGenesis{
		TotalEverMinted:            testESI(1_200_000_000).String(),
		ValidatorDelegationAddress: valDelAcc,
		OnChainFivePctCapEnabled:   false,
	}))

	// Verify export/import round-trip preserves L2 config
	exported, err := env.stateKeeper.ExportGenesis(env.ctx)
	require.NoError(t, err)
	require.Equal(t, valDelAcc, exported.ValidatorDelegationAddress)
	require.False(t, exported.OnChainFivePctCapEnabled)

	dec := NewValidatorPoolNoVoteDecorator(env.stateKeeper)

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

	t.Run("edge_cases_nil_keeper_unset_addr_empty_voter", func(t *testing.T) {
		nilDec := NewValidatorPoolNoVoteDecorator(nil)
		_, err := nilDec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{&govv1.MsgVote{Voter: valDelAcc}}}, false, noopAnteNext)
		require.NoError(t, err)

		freshEnv := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
		unsetDec := NewValidatorPoolNoVoteDecorator(freshEnv.stateKeeper)
		_, err = unsetDec.AnteHandle(freshEnv.ctx, mockTx{msgs: []sdk.Msg{&govv1.MsgVote{Voter: valDelAcc}}}, false, noopAnteNext)
		require.NoError(t, err)

		_, err = dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{&govv1.MsgVote{Voter: ""}}}, false, noopAnteNext)
		require.NoError(t, err)
	})
}
