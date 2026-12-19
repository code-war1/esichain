package app

import (
	"encoding/json"
	"testing"

	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	"github.com/stretchr/testify/require"
)

func newDenomTestCodec() codec.Codec {
	ir := codectypes.NewInterfaceRegistry()
	govv1.RegisterInterfaces(ir)
	minttypes.RegisterInterfaces(ir)
	stakingtypes.RegisterInterfaces(ir)
	return codec.NewProtoCodec(ir)
}

func TestL36_ESICappedMintFnRejectsNonUesiDenom(t *testing.T) {
	for _, badDenom := range []string{"uatom", "stake", ""} {
		t.Run("denom_"+badDenom, func(t *testing.T) {
			env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
			params, err := env.keeper.Params.Get(env.ctx)
			require.NoError(t, err)
			params.MintDenom = badDenom
			require.NoError(t, env.keeper.Params.Set(env.ctx, params))

			err = env.mintFn(env.ctx, &env.keeper)
			require.Error(t, err)
			require.ErrorContains(t, err, "mint denom must be")
			require.True(t, env.bank.get(env.bank.everMinted, testUesi).IsZero())
			require.True(t, env.bank.get(env.bank.everMinted, badDenom).IsZero())
		})
	}
}

func TestL36_DenomInvariantDecorator(t *testing.T) {
	cdc := newDenomTestCodec()
	dec := NewDenomInvariantDecorator(cdc)
	env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)

	t.Run("mint_update_params_non_uesi_rejected_top_level", func(t *testing.T) {
		for _, bad := range []string{"uatom", "stake", "", "UESI"} {
			params := minttypes.DefaultParams()
			params.MintDenom = bad
			msg := &minttypes.MsgUpdateParams{Params: params}
			_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{msg}}, false, noopAnteNext)
			require.Error(t, err, "expected MintDenom=%q to be rejected", bad)
			require.ErrorContains(t, err, "MintDenom is permanently locked")
		}
	})

	t.Run("mint_update_params_uesi_allowed_top_level", func(t *testing.T) {
		params := minttypes.DefaultParams()
		params.MintDenom = ESIBondDenom
		msg := &minttypes.MsgUpdateParams{Params: params}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{msg}}, false, noopAnteNext)
		require.NoError(t, err)
	})

	t.Run("mint_update_params_non_uesi_rejected_in_gov_proposal", func(t *testing.T) {
		params := minttypes.DefaultParams()
		params.MintDenom = "uatom"
		inner := mustPackAny(t, &minttypes.MsgUpdateParams{Params: params})
		prop := &govv1.MsgSubmitProposal{Messages: []*codectypes.Any{inner}}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{prop}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "MintDenom is permanently locked")
	})

	t.Run("mint_update_params_uesi_allowed_in_gov_proposal", func(t *testing.T) {
		params := minttypes.DefaultParams()
		params.MintDenom = ESIBondDenom
		inner := mustPackAny(t, &minttypes.MsgUpdateParams{Params: params})
		prop := &govv1.MsgSubmitProposal{Messages: []*codectypes.Any{inner}}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{prop}}, false, noopAnteNext)
		require.NoError(t, err)
	})

	t.Run("staking_update_params_non_uesi_rejected_top_level", func(t *testing.T) {
		for _, bad := range []string{"stake", "uatom", "", "UESI"} {
			params := stakingtypes.DefaultParams()
			params.BondDenom = bad
			msg := &stakingtypes.MsgUpdateParams{Params: params}
			_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{msg}}, false, noopAnteNext)
			require.Error(t, err, "expected BondDenom=%q to be rejected", bad)
			require.ErrorContains(t, err, "BondDenom is permanently locked")
		}
	})

	t.Run("staking_update_params_uesi_allowed_top_level", func(t *testing.T) {
		params := stakingtypes.DefaultParams()
		params.BondDenom = ESIBondDenom
		msg := &stakingtypes.MsgUpdateParams{Params: params}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{msg}}, false, noopAnteNext)
		require.NoError(t, err)
	})

	t.Run("staking_update_params_non_uesi_rejected_in_gov_proposal", func(t *testing.T) {
		params := stakingtypes.DefaultParams()
		params.BondDenom = "stake"
		inner := mustPackAny(t, &stakingtypes.MsgUpdateParams{Params: params})
		prop := &govv1.MsgSubmitProposal{Messages: []*codectypes.Any{inner}}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{prop}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "BondDenom is permanently locked")
	})

	t.Run("staking_update_params_uesi_allowed_in_gov_proposal", func(t *testing.T) {
		params := stakingtypes.DefaultParams()
		params.BondDenom = ESIBondDenom
		inner := mustPackAny(t, &stakingtypes.MsgUpdateParams{Params: params})
		prop := &govv1.MsgSubmitProposal{Messages: []*codectypes.Any{inner}}
		_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{prop}}, false, noopAnteNext)
		require.NoError(t, err)
	})

	t.Run("nil_codec_fails_closed", func(t *testing.T) {
		badDec := NewDenomInvariantDecorator(nil)
		_, err := badDec.AnteHandle(env.ctx, mockTx{}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "codec is nil")
	})
}

func TestL36_ValidateESIDenomGenesis(t *testing.T) {
	cdc := newDenomTestCodec()

	makeState := func(mintDenom, bondDenom string) map[string]json.RawMessage {
		mg := minttypes.DefaultGenesisState()
		mg.Params.MintDenom = mintDenom
		sg := stakingtypes.DefaultGenesisState()
		sg.Params.BondDenom = bondDenom
		return map[string]json.RawMessage{
			minttypes.ModuleName:    cdc.MustMarshalJSON(mg),
			stakingtypes.ModuleName: cdc.MustMarshalJSON(sg),
		}
	}

	t.Run("valid_uesi_genesis_passes", func(t *testing.T) {
		require.NoError(t, ValidateESIDenomGenesis(cdc, makeState(ESIBondDenom, ESIBondDenom)))
	})

	t.Run("invalid_mint_denom_rejected", func(t *testing.T) {
		err := ValidateESIDenomGenesis(cdc, makeState("stake", ESIBondDenom))
		require.Error(t, err)
		require.ErrorContains(t, err, "genesis x/mint MintDenom must be")
	})

	t.Run("invalid_bond_denom_rejected", func(t *testing.T) {
		err := ValidateESIDenomGenesis(cdc, makeState(ESIBondDenom, "stake"))
		require.Error(t, err)
		require.ErrorContains(t, err, "genesis x/staking BondDenom must be")
	})

	t.Run("missing_modules_rejected", func(t *testing.T) {
		st := makeState(ESIBondDenom, ESIBondDenom)
		delete(st, minttypes.ModuleName)
		require.ErrorContains(t, ValidateESIDenomGenesis(cdc, st), "missing mint genesis state")

		st2 := makeState(ESIBondDenom, ESIBondDenom)
		delete(st2, stakingtypes.ModuleName)
		require.ErrorContains(t, ValidateESIDenomGenesis(cdc, st2), "missing staking genesis state")
	})
}
