package app

import (
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	govv1beta1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1beta1"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	"github.com/stretchr/testify/require"
)

type mockTx struct {
	msgs []sdk.Msg
}

func (m mockTx) GetMsgs() []sdk.Msg               { return m.msgs }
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
		VestingCliffEndTime:        cliffEnd.Unix(),
		VestingRestrictedAddresses: []string{founderAcc, investorAcc, ecoAcc, treasuryAcc},
	}))

	// Verify export/import round-trip preserves L1 config
	exported, err := env.stateKeeper.ExportGenesis(env.ctx)
	require.NoError(t, err)
	require.Equal(t, cliffEnd.Unix(), exported.VestingCliffEndTime)
	require.ElementsMatch(t, []string{founderAcc, investorAcc, ecoAcc, treasuryAcc}, exported.VestingRestrictedAddresses)

	dec := NewVestingPoolRestrictionDecorator(env.stateKeeper)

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

func TestVestingPoolRestrictionDecorator_EdgeCases(t *testing.T) {
	founderAcc, _ := makeTestAddr(0x11)

	t.Run("nil_keeper_passes", func(t *testing.T) {
		env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
		dec := NewVestingPoolRestrictionDecorator(nil)
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{&govv1.MsgVote{Voter: founderAcc}}}, false, noopAnteNext)
		require.NoError(t, err)
	})

	t.Run("unset_cliff_passes", func(t *testing.T) {
		env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
		dec := NewVestingPoolRestrictionDecorator(env.stateKeeper)
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{&govv1.MsgVote{Voter: founderAcc}}}, false, noopAnteNext)
		require.NoError(t, err)
	})

	t.Run("empty_signer_and_invalid_valoper_does_not_panic", func(t *testing.T) {
		cliffEnd := time.Date(2027, 12, 19, 0, 0, 0, 0, time.UTC)
		env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
		require.NoError(t, env.stateKeeper.InitGenesis(env.ctx, ESIStateGenesis{
			TotalEverMinted:            testESI(1_200_000_000).String(),
			VestingCliffEndTime:        cliffEnd.Unix(),
			VestingRestrictedAddresses: []string{founderAcc},
		}))
		dec := NewVestingPoolRestrictionDecorator(env.stateKeeper)
		ctx := env.ctx.WithBlockTime(cliffEnd.Add(-time.Minute))
		_, err := dec.AnteHandle(ctx, mockTx{msgs: []sdk.Msg{
			&stakingtypes.MsgCreateValidator{ValidatorAddress: "not-bech32"},
			&govv1.MsgVote{Voter: ""},
		}}, false, noopAnteNext)
		require.NoError(t, err)
	})

	t.Run("genesis_validation_rejects_negative_cliff_empty_and_dup_addrs", func(t *testing.T) {
		require.Error(t, ESIStateGenesis{VestingCliffEndTime: -1}.Validate())
		require.Error(t, ESIStateGenesis{VestingRestrictedAddresses: []string{""}}.Validate())
		require.Error(t, ESIStateGenesis{VestingRestrictedAddresses: []string{founderAcc, founderAcc}}.Validate())
	})
}
