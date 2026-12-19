package app

import (
	"errors"
	"testing"

	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	cryptocodec "github.com/cosmos/cosmos-sdk/crypto/codec"
	"github.com/cosmos/cosmos-sdk/crypto/keys/ed25519"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	govv1beta1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1beta1"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	"github.com/stretchr/testify/require"
)

func newTestAnteCodec(t *testing.T) codec.Codec {
	t.Helper()
	reg := codectypes.NewInterfaceRegistry()
	sdk.RegisterInterfaces(reg)
	cryptocodec.RegisterInterfaces(reg)
	banktypes.RegisterInterfaces(reg)
	stakingtypes.RegisterInterfaces(reg)
	govv1.RegisterInterfaces(reg)
	govv1beta1.RegisterInterfaces(reg)
	upgradetypes.RegisterInterfaces(reg)
	return codec.NewProtoCodec(reg)
}

func mustPackAny(t *testing.T, msg sdk.Msg) *codectypes.Any {
	t.Helper()
	a, err := codectypes.NewAnyWithValue(msg)
	require.NoError(t, err)
	return a
}

type reflectAnyWrapper struct {
	Single    *codectypes.Any
	ValAny    codectypes.Any
	List      []*codectypes.Any
	Self      *reflectAnyWrapper
	unexp     *codectypes.Any
}

func (m *reflectAnyWrapper) Reset()         {}
func (m *reflectAnyWrapper) String() string { return "reflectAnyWrapper" }
func (m *reflectAnyWrapper) ProtoMessage()  {}

func TestUnwrapAllMsgs_AllBranches(t *testing.T) {
	cdc := newTestAnteCodec(t)
	voter, _ := makeTestAddr(0x11)
	voteMsg := &govv1.MsgVote{ProposalId: 1, Voter: voter}
	sendMsg := &banktypes.MsgSend{FromAddress: voter, ToAddress: voter}

	t.Run("nil_codec_fails_closed", func(t *testing.T) {
		_, err := unwrapAllMsgs(nil, []sdk.Msg{sendMsg})
		require.Error(t, err)
		require.ErrorContains(t, err, "codec is nil")
	})

	t.Run("nil_msg_fails_closed", func(t *testing.T) {
		_, err := unwrapAllMsgs(cdc, []sdk.Msg{nil})
		require.Error(t, err)
		require.ErrorContains(t, err, "nil message")
	})

	t.Run("gov_proposal_unwraps_recursively", func(t *testing.T) {
		innerProp := &govv1.MsgSubmitProposal{
			Messages: []*codectypes.Any{mustPackAny(t, voteMsg)},
		}
		outerProp := &govv1.MsgSubmitProposal{
			Messages: []*codectypes.Any{mustPackAny(t, innerProp)},
		}
		all, err := unwrapAllMsgs(cdc, []sdk.Msg{outerProp})
		require.NoError(t, err)
		require.Len(t, all, 3)
		_, ok := all[2].(*govv1.MsgVote)
		require.True(t, ok)
	})

	t.Run("gov_proposal_nil_any_and_bad_bytes_fail_closed", func(t *testing.T) {
		_, err := unwrapAllMsgs(cdc, []sdk.Msg{
			&govv1.MsgSubmitProposal{Messages: []*codectypes.Any{nil}},
		})
		require.Error(t, err)
		require.ErrorContains(t, err, "Any is nil")

		_, err = unwrapAllMsgs(cdc, []sdk.Msg{
			&govv1.MsgSubmitProposal{Messages: []*codectypes.Any{{TypeUrl: "/unknown.Msg"}}},
		})
		require.Error(t, err)
		require.ErrorContains(t, err, "failed to unpack")
	})

	t.Run("has_msgs_and_has_msgs_err_wrappers", func(t *testing.T) {
		all, err := unwrapAllMsgs(cdc, []sdk.Msg{&syntheticHasMsgs{inner: []sdk.Msg{voteMsg}}})
		require.NoError(t, err)
		require.Len(t, all, 2)

		all, err = unwrapAllMsgs(cdc, []sdk.Msg{&syntheticHasMsgsErr{inner: []sdk.Msg{voteMsg}}})
		require.NoError(t, err)
		require.Len(t, all, 2)

		_, err = unwrapAllMsgs(cdc, []sdk.Msg{&syntheticHasMsgsErr{err: errors.New("boom")}})
		require.Error(t, err)
	})

	t.Run("depth_limit_exceeded_fails_closed", func(t *testing.T) {
		var cur sdk.Msg = voteMsg
		for i := 0; i <= maxUnwrapDepth+1; i++ {
			cur = &syntheticHasMsgs{inner: []sdk.Msg{cur}}
		}
		_, err := unwrapAllMsgs(cdc, []sdk.Msg{cur})
		require.Error(t, err)
		require.ErrorContains(t, err, "depth exceeds maximum")
	})

	t.Run("reflect_any_wrapper_unwraps_msg_and_ignores_non_msg_pubkey", func(t *testing.T) {
		pk := ed25519.GenPrivKey().PubKey()
		pkAny, err := codectypes.NewAnyWithValue(pk)
		require.NoError(t, err)
		voteAny := mustPackAny(t, voteMsg)

		w := &reflectAnyWrapper{
			Single: pkAny,
			ValAny: *voteAny,
			List:   []*codectypes.Any{nil, {}, voteAny},
			unexp:  voteAny,
		}
		w.Self = w // cycle check
		all, err := unwrapAllMsgs(cdc, []sdk.Msg{w})
		require.NoError(t, err)
		// outer + ValAny + List[2]
		require.Len(t, all, 3)

		// Unknown type URL in reflect Any fails closed
		badW := &reflectAnyWrapper{Single: &codectypes.Any{TypeUrl: "/does.not.Exist"}}
		_, err = unwrapAllMsgs(cdc, []sdk.Msg{badW})
		require.Error(t, err)
		require.ErrorContains(t, err, "unknown Any type URL")

		// Corrupt bytes for known sdk.Msg type URL in reflect Any fails closed
		corruptW := &reflectAnyWrapper{Single: &codectypes.Any{TypeUrl: sdk.MsgTypeURL(voteMsg), Value: []byte{0xff, 0xff, 0xff}}}
		_, err = unwrapAllMsgs(cdc, []sdk.Msg{corruptW})
		require.Error(t, err)
	})
}

func TestDecorators_FailClosedOnCorruptStore(t *testing.T) {
	cdc := newTestAnteCodec(t)
	env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
	kv := env.ctx.KVStore(env.stateKey)

	// Corrupt TotalEverMinted (prefix 0) -> L6 verifyConfigured must fail closed
	kv.Set(TotalEverMintedPrefix.Bytes(), []byte{0xff, 0xff, 0xff})
	l6 := NewExpeditedGovRestrictionDecorator(env.stateKeeper, cdc)
	_, err := l6.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{&banktypes.MsgSend{}}}, false, noopAnteNext)
	require.Error(t, err)

	// Corrupt VestingCliffEndTime (prefix 1) -> L1 loadCliffEnd must fail closed
	kv.Set(VestingCliffEndTimePrefix.Bytes(), []byte{0x01}) // too short for uint64
	l1 := NewVestingPoolRestrictionDecorator(env.stateKeeper, cdc)
	_, err = l1.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{&banktypes.MsgSend{}}}, false, noopAnteNext)
	require.Error(t, err)

	// Corrupt ValidatorDelegationAddr (prefix 3) -> L2 loadValidatorDelegationAddr must fail closed
	kv.Set(ValidatorDelegationAddrPrefix.Bytes(), []byte{0xff, 0xfe, 0xfd})
	// StringValue accepts arbitrary bytes, so test empty string fails closed
	kv.Set(ValidatorDelegationAddrPrefix.Bytes(), []byte{})
	l2 := NewValidatorPoolNoVoteDecorator(env.stateKeeper, cdc)
	_, err = l2.AnteHandle(env.ctx, mockTx{msgs: []sdk.Msg{&banktypes.MsgSend{}}}, false, noopAnteNext)
	require.Error(t, err)

	// Direct checkExpeditedProposal with corrupt payload on allowed TypeUrl fails closed
	corruptUpgrade := &govv1.MsgSubmitProposal{
		Expedited: true,
		Messages:  []*codectypes.Any{{TypeUrl: msgSoftwareUpgradeTypeURL, Value: []byte{0xff, 0xff, 0xff}}},
	}
	require.Error(t, l6.checkExpeditedProposal(corruptUpgrade))

	// Slice error path in walkValueForAnyMsgs
	badSlice := &reflectAnyWrapper{List: []*codectypes.Any{{TypeUrl: "/bad.Unknown"}}}
	_, err = unwrapAllMsgs(cdc, []sdk.Msg{badSlice})
	require.Error(t, err)
}
