package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"cosmossdk.io/math"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/bech32"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	vestingtypes "github.com/cosmos/cosmos-sdk/x/auth/vesting/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	govv1beta1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1beta1"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	"github.com/stretchr/testify/require"
)

type mockESIStateAccountKeeper struct {
	accounts map[string]sdk.AccountI
}

func (m mockESIStateAccountKeeper) GetAccount(_ context.Context, addr sdk.AccAddress) sdk.AccountI {
	return m.accounts[string(addr)]
}

func makeWrongPrefixAddr(seed byte) string {
	bz := make([]byte, 20)
	for i := range bz {
		bz[i] = seed
	}
	s, err := bech32.ConvertAndEncode("cosmos", bz)
	if err != nil {
		panic(err)
	}
	return s
}

func makeMixedCaseAddr(addr string) string {
	if len(addr) < 6 {
		return addr
	}
	return strings.ToUpper(addr[:4]) + strings.ToLower(addr[4:])
}

func TestL29_Bech32ByteComparison_L1_AllRestrictedMsgs(t *testing.T) {
	founderAcc, founderVal := makeTestAddr(0x01)
	investorAcc, _ := makeTestAddr(0x02)
	ecoAcc, _ := makeTestAddr(0x03)
	treasuryAcc, _ := makeTestAddr(0x04)
	valDelAcc, _ := makeTestAddr(0x05)
	_, normalVal := makeTestAddr(0x06)

	env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
	cliffEnd := env.ctx.BlockTime().Add(365 * 24 * time.Hour)
	require.NoError(t, env.stateKeeper.InitGenesis(env.ctx, ESIStateGenesis{
		TotalEverMinted:            testESI(1_200_000_000).String(),
		VestingCliffEndTime:        cliffEnd.Unix(),
		VestingRestrictedAddresses: []string{founderAcc, investorAcc, ecoAcc, treasuryAcc},
		ValidatorDelegationAddress: valDelAcc,
		TreasuryAddress:            treasuryAcc,
	}))

	cdc := newTestAnteCodec(t)
	dec := NewVestingPoolRestrictionDecorator(env.stateKeeper, cdc)

	variants := []struct {
		name      string
		addr      string
		valAddr   string
		expectErr error
	}{
		{"uppercase_ESI1", strings.ToUpper(founderAcc), strings.ToUpper(founderVal), sdkerrors.ErrUnauthorized},
		{"mixed_case_Esi1", makeMixedCaseAddr(founderAcc), makeMixedCaseAddr(founderVal), sdkerrors.ErrInvalidAddress},
		{"wrong_prefix_cosmos1", makeWrongPrefixAddr(0x01), makeWrongPrefixAddr(0x01), sdkerrors.ErrInvalidAddress},
	}

	for _, v := range variants {
		msgs := []struct {
			name string
			msg  sdk.Msg
		}{
			{"MsgDelegate", &stakingtypes.MsgDelegate{DelegatorAddress: v.addr, ValidatorAddress: normalVal, Amount: sdk.NewCoin("uesi", math.NewInt(1))}},
			{"MsgBeginRedelegate", &stakingtypes.MsgBeginRedelegate{DelegatorAddress: v.addr, ValidatorSrcAddress: normalVal, ValidatorDstAddress: normalVal, Amount: sdk.NewCoin("uesi", math.NewInt(1))}},
			{"MsgCreateValidator_delegator", &stakingtypes.MsgCreateValidator{DelegatorAddress: v.addr, ValidatorAddress: normalVal}},
			{"MsgCreateValidator_validator", &stakingtypes.MsgCreateValidator{DelegatorAddress: "", ValidatorAddress: v.valAddr}},
			{"govv1.MsgVote", &govv1.MsgVote{ProposalId: 1, Voter: v.addr, Option: govv1.OptionYes}},
			{"govv1beta1.MsgVote", &govv1beta1.MsgVote{ProposalId: 1, Voter: v.addr, Option: govv1beta1.OptionYes}},
			{"govv1.MsgVoteWeighted", &govv1.MsgVoteWeighted{ProposalId: 1, Voter: v.addr}},
			{"govv1beta1.MsgVoteWeighted", &govv1beta1.MsgVoteWeighted{ProposalId: 1, Voter: v.addr}},
			{"govv1.MsgDeposit", &govv1.MsgDeposit{ProposalId: 1, Depositor: v.addr}},
			{"govv1beta1.MsgDeposit", &govv1beta1.MsgDeposit{ProposalId: 1, Depositor: v.addr}},
		}

		for _, tc := range msgs {
			t.Run("top_level/"+v.name+"/"+tc.name, func(t *testing.T) {
				_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{tc.msg}}, false, noopAnteNext)
				require.Error(t, err)
				require.ErrorIs(t, err, v.expectErr)
			})

			t.Run("nested_MsgSubmitProposal/"+v.name+"/"+tc.name, func(t *testing.T) {
				anyMsg, err := codectypes.NewAnyWithValue(tc.msg)
				require.NoError(t, err)
				prop := &govv1.MsgSubmitProposal{
					Messages: []*codectypes.Any{anyMsg},
					Proposer: valDelAcc,
				}
				_, err = dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{prop}}, false, noopAnteNext)
				require.Error(t, err)
				require.ErrorIs(t, err, v.expectErr)
			})
		}
	}
}

func TestL29_Bech32ByteComparison_L2_AllVoteMsgs(t *testing.T) {
	valDelAcc, _ := makeTestAddr(0x05)
	normalAcc, _ := makeTestAddr(0x06)

	env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
	g := validTestESIStateGenesis(testESI(1_200_000_000).String())
	g.ValidatorDelegationAddress = valDelAcc
	require.NoError(t, env.stateKeeper.InitGenesis(env.ctx, g))

	cdc := newTestAnteCodec(t)
	dec := NewValidatorPoolNoVoteDecorator(env.stateKeeper, cdc)

	variants := []struct {
		name      string
		addr      string
		expectErr error
	}{
		{"uppercase_ESI1", strings.ToUpper(valDelAcc), sdkerrors.ErrUnauthorized},
		{"mixed_case_Esi1", makeMixedCaseAddr(valDelAcc), sdkerrors.ErrInvalidAddress},
		{"wrong_prefix_cosmos1", makeWrongPrefixAddr(0x05), sdkerrors.ErrInvalidAddress},
	}

	for _, v := range variants {
		msgs := []struct {
			name string
			msg  sdk.Msg
		}{
			{"govv1.MsgVote", &govv1.MsgVote{ProposalId: 1, Voter: v.addr, Option: govv1.OptionYes}},
			{"govv1beta1.MsgVote", &govv1beta1.MsgVote{ProposalId: 1, Voter: v.addr, Option: govv1beta1.OptionYes}},
			{"govv1.MsgVoteWeighted", &govv1.MsgVoteWeighted{ProposalId: 1, Voter: v.addr}},
			{"govv1beta1.MsgVoteWeighted", &govv1beta1.MsgVoteWeighted{ProposalId: 1, Voter: v.addr}},
		}
		for _, tc := range msgs {
			t.Run("top_level/"+v.name+"/"+tc.name, func(t *testing.T) {
				_, err := dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{tc.msg}}, false, noopAnteNext)
				require.Error(t, err)
				require.ErrorIs(t, err, v.expectErr)
			})
			t.Run("nested_MsgSubmitProposal/"+v.name+"/"+tc.name, func(t *testing.T) {
				anyMsg, err := codectypes.NewAnyWithValue(tc.msg)
				require.NoError(t, err)
				prop := &govv1.MsgSubmitProposal{
					Messages: []*codectypes.Any{anyMsg},
					Proposer: normalAcc,
				}
				_, err = dec.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{prop}}, false, noopAnteNext)
				require.Error(t, err)
				require.ErrorIs(t, err, v.expectErr)
			})
		}
	}
}

func TestL29_ESIStateGenesis_StrictValidationAndPeriodicVestingCheck(t *testing.T) {
	a1, _ := makeTestAddr(0x11)
	a2, _ := makeTestAddr(0x12)
	a3, _ := makeTestAddr(0x13)
	a4, _ := makeTestAddr(0x14)
	valDel, _ := makeTestAddr(0x15)

	// 1. Wrong count rejected
	require.ErrorContains(t, (ESIStateGenesis{
		VestingCliffEndTime:        1_800_000_000,
		VestingRestrictedAddresses: []string{a1, a2, a3},
		ValidatorDelegationAddress: valDel,
		TreasuryAddress:            a4,
	}).Validate(), "must contain exactly 4")

	// 2. Uppercase address in genesis rejected
	require.ErrorContains(t, (ESIStateGenesis{
		VestingCliffEndTime:        1_800_000_000,
		VestingRestrictedAddresses: []string{strings.ToUpper(a1), a2, a3, a4},
		ValidatorDelegationAddress: valDel,
		TreasuryAddress:            a4,
	}).Validate(), "canonical lowercase")

	// 3. Wrong prefix rejected
	require.ErrorContains(t, (ESIStateGenesis{
		VestingCliffEndTime:        1_800_000_000,
		VestingRestrictedAddresses: []string{makeWrongPrefixAddr(0x11), a2, a3, a4},
		ValidatorDelegationAddress: valDel,
		TreasuryAddress:            a4,
	}).Validate(), "invalid bech32")

	// 4. Bad checksum rejected
	badChecksum := a1[:len(a1)-1] + "z"
	if badChecksum == a1 {
		badChecksum = a1[:len(a1)-1] + "q"
	}
	require.Error(t, (ESIStateGenesis{
		VestingRestrictedAddresses: []string{badChecksum, a2, a3, a4},
	}).Validate())

	// 5. Invalid validator_delegation_address rejected
	require.Error(t, (ESIStateGenesis{
		ValidatorDelegationAddress: strings.ToUpper(valDel),
	}).Validate())
	require.Error(t, (ESIStateGenesis{
		ValidatorDelegationAddress: makeWrongPrefixAddr(0x15),
	}).Validate())

	// 6. InitGenesis verifies every vesting_restricted_address is a PeriodicVestingAccount when AccountKeeper wired
	env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
	accts := map[string]sdk.AccountI{}
	for _, a := range []string{a1, a2, a3, a4} {
		bz, err := defaultAccAddrCodec.StringToBytes(a)
		require.NoError(t, err)
		base := authtypes.NewBaseAccount(sdk.AccAddress(bz), nil, 0, 0)
		bva, err := vestingtypes.NewBaseVestingAccount(base, sdk.NewCoins(sdk.NewCoin("uesi", math.NewInt(1000))), 2000)
		require.NoError(t, err)
		pva := vestingtypes.NewPeriodicVestingAccountRaw(bva, 1000, vestingtypes.Periods{{Length: 1000, Amount: sdk.NewCoins(sdk.NewCoin("uesi", math.NewInt(1000)))}})
		accts[string(bz)] = pva
	}
	env.stateKeeper.WithAccountKeeper(mockESIStateAccountKeeper{accounts: accts})

	gen := ESIStateGenesis{
		TotalEverMinted:            testESI(1_200_000_000).String(),
		VestingCliffEndTime:        1_800_000_000,
		VestingRestrictedAddresses: []string{a1, a2, a3, a4},
		ValidatorDelegationAddress: valDel,
		TreasuryAddress:            a4,
	}
	require.NoError(t, env.stateKeeper.InitGenesis(env.ctx, gen))

	// Replace a4 with a plain BaseAccount -> InitGenesis MUST reject!
	bz4, _ := defaultAccAddrCodec.StringToBytes(a4)
	accts[string(bz4)] = authtypes.NewBaseAccount(sdk.AccAddress(bz4), nil, 0, 0)
	env2 := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
	env2.stateKeeper.WithAccountKeeper(mockESIStateAccountKeeper{accounts: accts})
	require.ErrorContains(t, env2.stateKeeper.InitGenesis(env2.ctx, gen), "must be a PeriodicVestingAccount")
}
