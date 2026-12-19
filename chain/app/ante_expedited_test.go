package app

import (
	"testing"

	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	"github.com/stretchr/testify/require"
)

func TestExpeditedGovRestrictionDecorator(t *testing.T) {
	env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
	dec := NewExpeditedGovRestrictionDecorator()

	upgradeAny := &codectypes.Any{TypeUrl: msgSoftwareUpgradeTypeURL}
	cancelAny := &codectypes.Any{TypeUrl: msgCancelUpgradeTypeURL}
	bankSendAny := &codectypes.Any{TypeUrl: "/cosmos.bank.v1beta1.MsgSend"}
	govParamsAny := &codectypes.Any{TypeUrl: "/cosmos.gov.v1.MsgUpdateParams"}

	t.Run("single_upgrade_expedited_allowed", func(t *testing.T) {
		msg := &govv1.MsgSubmitProposal{Expedited: true, Messages: []*codectypes.Any{upgradeAny}}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{msg}}, false, noopAnteNext)
		require.NoError(t, err)
	})

	t.Run("single_cancel_upgrade_expedited_allowed", func(t *testing.T) {
		msg := &govv1.MsgSubmitProposal{Expedited: true, Messages: []*codectypes.Any{cancelAny}}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{msg}}, false, noopAnteNext)
		require.NoError(t, err)
	})

	t.Run("multi_msg_upgrade_and_cancel_expedited_allowed", func(t *testing.T) {
		msg := &govv1.MsgSubmitProposal{Expedited: true, Messages: []*codectypes.Any{upgradeAny, cancelAny}}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{msg}}, false, noopAnteNext)
		require.NoError(t, err)
	})

	t.Run("multi_msg_upgrade_plus_bank_expedited_rejected", func(t *testing.T) {
		msg := &govv1.MsgSubmitProposal{Expedited: true, Messages: []*codectypes.Any{upgradeAny, bankSendAny}}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{msg}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "/cosmos.bank.v1beta1.MsgSend")
	})

	t.Run("multi_msg_upgrade_plus_gov_params_expedited_rejected", func(t *testing.T) {
		msg := &govv1.MsgSubmitProposal{Expedited: true, Messages: []*codectypes.Any{cancelAny, govParamsAny}}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{msg}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "/cosmos.gov.v1.MsgUpdateParams")
	})

	t.Run("empty_messages_expedited_rejected", func(t *testing.T) {
		msg := &govv1.MsgSubmitProposal{Expedited: true, Messages: nil}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{msg}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "at least one upgrade message")
	})

	t.Run("nil_any_in_expedited_rejected", func(t *testing.T) {
		msg := &govv1.MsgSubmitProposal{Expedited: true, Messages: []*codectypes.Any{upgradeAny, nil}}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{msg}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "<nil>")
	})

	t.Run("non_expedited_mixed_proposal_allowed", func(t *testing.T) {
		msg := &govv1.MsgSubmitProposal{Expedited: false, Messages: []*codectypes.Any{upgradeAny, bankSendAny, govParamsAny}}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{msg}}, false, noopAnteNext)
		require.NoError(t, err)
	})

	t.Run("multi_msg_tx_with_one_invalid_expedited_rejected", func(t *testing.T) {
		validProp := &govv1.MsgSubmitProposal{Expedited: true, Messages: []*codectypes.Any{upgradeAny}}
		invalidProp := &govv1.MsgSubmitProposal{Expedited: true, Messages: []*codectypes.Any{bankSendAny}}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{
			&banktypes.MsgSend{},
			validProp,
			invalidProp,
		}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "/cosmos.bank.v1beta1.MsgSend")
	})
}
