package app

import (
	"testing"

	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	"github.com/stretchr/testify/require"
)

func TestExpeditedGovRestrictionDecorator(t *testing.T) {
	cdc := newTestAnteCodec(t)
	env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
	require.NoError(t, env.stateKeeper.InitGenesis(env.ctx, ESIStateGenesis{
		TotalEverMinted: testESI(1_200_000_000).String(),
		TreasuryAddress: testTreasuryAddr(),
	}))
	dec := NewExpeditedGovRestrictionDecorator(env.stateKeeper, cdc)

	upgradeAny := mustPackAny(t, &upgradetypes.MsgSoftwareUpgrade{Plan: upgradetypes.Plan{Name: "v0.55", Height: 100}})
	cancelAny := mustPackAny(t, &upgradetypes.MsgCancelUpgrade{})
	bankSendAny := mustPackAny(t, &banktypes.MsgSend{})
	govParamsAny := mustPackAny(t, &govv1.MsgUpdateParams{})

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
	})

	t.Run("nested_invalid_expedited_proposal_inside_wrapper_rejected_L17", func(t *testing.T) {
		invalidProp := &govv1.MsgSubmitProposal{Expedited: true, Messages: []*codectypes.Any{bankSendAny}}
		outer := &syntheticHasMsgs{inner: []sdk.Msg{invalidProp}}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{outer}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "/cosmos.bank.v1beta1.MsgSend")

		// Also nested inside a non-expedited outer gov proposal
		outerProp := &govv1.MsgSubmitProposal{
			Expedited: false,
			Messages:  []*codectypes.Any{mustPackAny(t, invalidProp)},
		}
		_, err = dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{outerProp}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "/cosmos.bank.v1beta1.MsgSend")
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

	t.Run("fail_closed_nil_keeper_nil_codec_uninit_state_L17", func(t *testing.T) {
		nilDec := NewExpeditedGovRestrictionDecorator(nil, cdc)
		_, err := nilDec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{&banktypes.MsgSend{}}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "ESIStateKeeper is nil")

		nilCdc := NewExpeditedGovRestrictionDecorator(env.stateKeeper, nil)
		_, err = nilCdc.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{&banktypes.MsgSend{}}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "codec is nil")

		freshEnv := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
		uninitDec := NewExpeditedGovRestrictionDecorator(freshEnv.stateKeeper, cdc)
		_, err = uninitDec.AnteHandle(freshEnv.ctx, mockTx{msgs: []sdk.Msg{&banktypes.MsgSend{}}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "esistate is not initialized")

		require.False(t, isAllowedExpeditedConcreteMsg(&banktypes.MsgSend{}))
	})
}
