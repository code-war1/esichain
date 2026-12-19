package app

import (
	"reflect"
	"sort"
	"strings"
	"testing"

	"cosmossdk.io/log/v2"
	dbm "github.com/cosmos/cosmos-db"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	gogoproto "github.com/cosmos/gogoproto/proto"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/anypb"
)

var (
	pbAnyType = reflect.TypeOf(anypb.Any{})
)

// allowedMsgWrappingTypes are the ONLY registered sdk.Msg types permitted to
// wrap other sdk.Msg values (covered by L6 ExpeditedGovRestrictionDecorator
// and L17 recursive unwrapping). Adding authz.MsgExec, group.MsgExec,
// ica.MsgSendTx, or any other message-wrapping type MUST fail CI (L17).
var allowedMsgWrappingTypes = map[string]string{
	"/cosmos.gov.v1.MsgSubmitProposal": "gov/v1 proposal messages (covered by L6 + L17 recursive unwrapping)",
}

// allowedNonMsgAnyFields enumerates every registered sdk.Msg field of type
// google.protobuf.Any that is verified to hold a non-sdk.Msg interface
// (e.g., validator pubkey, legacy gov Content, evidence, or IBC client/header).
var allowedNonMsgAnyFields = map[string]map[string]string{
	"/cosmos.gov.v1beta1.MsgSubmitProposal": {
		"Content": "legacy govv1beta1.Content interface (not sdk.Msg)",
	},
	"/cosmos.gov.v1.MsgExecLegacyContent": {
		"Content": "legacy govv1beta1.Content interface (not sdk.Msg)",
	},
	"/cosmos.upgrade.v1beta1.MsgSoftwareUpgrade": {
		"Plan.UpgradedClientState": "deprecated ibcexported.ClientState interface on upgrade.Plan",
	},
	"/ibc.core.client.v1.MsgIBCSoftwareUpgrade": {
		"Plan.UpgradedClientState": "deprecated ibcexported.ClientState interface on upgrade.Plan",
		"UpgradedClientState":      "ibcexported.ClientState interface",
	},
	"/cosmos.staking.v1beta1.MsgCreateValidator": {
		"Pubkey": "cryptotypes.PubKey interface",
	},
	"/cosmos.staking.v1beta1.MsgRotateConsPubKey": {
		"NewPubkey": "cryptotypes.PubKey interface (v0.55 validator consensus key rotation)",
	},
	"/cosmos.evidence.v1beta1.MsgSubmitEvidence": {
		"Evidence": "exported.Evidence interface",
	},
	"/ibc.core.client.v1.MsgCreateClient": {
		"ClientState":    "ibcexported.ClientState interface",
		"ConsensusState": "ibcexported.ConsensusState interface",
	},
	"/ibc.core.client.v1.MsgUpdateClient": {
		"ClientMessage": "ibcexported.ClientMessage interface",
	},
	"/ibc.core.client.v1.MsgUpgradeClient": {
		"ClientState":    "ibcexported.ClientState interface",
		"ConsensusState": "ibcexported.ConsensusState interface",
	},
	"/ibc.core.client.v1.MsgSubmitMisbehaviour": {
		"Misbehaviour": "ibcexported.ClientMessage interface",
	},
	"/ibc.core.connection.v1.MsgConnectionOpenInit": {
		"Counterparty": "non-Msg struct",
	},
	"/ibc.core.connection.v1.MsgConnectionOpenTry": {
		"ClientState": "ibcexported.ClientState interface",
	},
	"/ibc.core.connection.v1.MsgConnectionOpenAck": {
		"ClientState": "ibcexported.ClientState interface",
	},
}

// findAnyFieldPaths recursively inspects a Go type (and protoreflect descriptor
// when available) and returns dotted field paths of every google.protobuf.Any
// field reachable from t.
func findAnyFieldPaths(t reflect.Type) []string {
	var paths []string
	seen := make(map[reflect.Type]bool)
	walkTypeForAny(t, "", seen, &paths)
	sort.Strings(paths)
	return paths
}

func walkTypeForAny(t reflect.Type, prefix string, seen map[reflect.Type]bool, paths *[]string) {
	for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice || t.Kind() == reflect.Array {
		t = t.Elem()
	}
	if t == codecAnyType || t == pbAnyType {
		if prefix != "" {
			*paths = append(*paths, prefix)
		}
		return
	}
	if t.Kind() != reflect.Struct {
		return
	}
	if seen[t] {
		return
	}
	seen[t] = true
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		nextPrefix := f.Name
		if prefix != "" {
			nextPrefix = prefix + "." + f.Name
		}
		walkTypeForAny(f.Type, nextPrefix, seen, paths)
	}
}

// findProtoReflectAnyPaths inspects a protov2 message descriptor for any
// google.protobuf.Any fields (including nested message fields).
func findProtoReflectAnyPaths(msg any) []string {
	pm, ok := msg.(proto.Message)
	if !ok {
		return nil
	}
	var paths []string
	seen := make(map[protoreflect.FullName]bool)
	walkProtoDescForAny(pm.ProtoReflect().Descriptor(), "", seen, &paths)
	sort.Strings(paths)
	return paths
}

func walkProtoDescForAny(md protoreflect.MessageDescriptor, prefix string, seen map[protoreflect.FullName]bool, paths *[]string) {
	if md == nil || seen[md.FullName()] {
		return
	}
	seen[md.FullName()] = true
	fields := md.Fields()
	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
		if fd.Kind() != protoreflect.MessageKind {
			continue
		}
		fmd := fd.Message()
		name := string(fd.Name())
		if prefix != "" {
			name = prefix + "." + name
		}
		if fmd.FullName() == "google.protobuf.Any" {
			*paths = append(*paths, name)
			continue
		}
		walkProtoDescForAny(fmd, name, seen, paths)
	}
}

func checkRegisteredMsgForWrapper(typeURL string, resolved gogoproto.Message) []string {
	var violations []string
	if _, allowed := allowedMsgWrappingTypes[typeURL]; allowed {
		return nil
	}
	if _, hasMsgs := resolved.(sdk.HasMsgs); hasMsgs {
		violations = append(violations, "implements sdk.HasMsgs")
	}
	if _, hasMsgsErr := resolved.(msgGetterWithErr); hasMsgsErr {
		violations = append(violations, "implements GetMsgs() ([]sdk.Msg, error)")
	}
	allowedFields := allowedNonMsgAnyFields[typeURL]
	for _, path := range findAnyFieldPaths(reflect.TypeOf(resolved)) {
		if _, ok := allowedFields[path]; !ok {
			violations = append(violations, "unexpected Any field: "+path)
		}
	}
	for _, path := range findProtoReflectAnyPaths(resolved) {
		// Normalize snake_case to check against allowedFields keys case-insensitively
		norm := strings.ReplaceAll(strings.ToLower(path), "_", "")
		ok := false
		for k := range allowedFields {
			if strings.ReplaceAll(strings.ToLower(k), "_", "") == norm {
				ok = true
				break
			}
		}
		if !ok {
			violations = append(violations, "unexpected protoreflect Any field: "+path)
		}
	}
	return violations
}

// TestL17_NoUnexpectedMessageWrapperTypesRegistered enumerates EVERY sdk.Msg
// registered in ESI Chain's InterfaceRegistry and fails if any message type
// wraps other messages (except gov proposals covered by L6) or introduces an
// unreviewed google.protobuf.Any field.
func TestL17_NoUnexpectedMessageWrapperTypesRegistered(t *testing.T) {
	testApp := New(
		log.NewNopLogger(),
		dbm.NewMemDB(),
		nil,
		true,
		simtestutil.NewAppOptionsWithFlagHome(t.TempDir()),
	)
	reg := testApp.InterfaceRegistry()
	typeURLs := reg.ListImplementations(sdk.MsgInterfaceProtoName)
	require.NotEmpty(t, typeURLs, "expected registered sdk.Msg implementations")
	sort.Strings(typeURLs)

	t.Logf("Audited %d registered sdk.Msg types", len(typeURLs))

	var failures []string
	for _, typeURL := range typeURLs {
		resolved, err := reg.Resolve(typeURL)
		require.NoError(t, err, "failed to resolve registered msg %s", typeURL)
		for _, v := range checkRegisteredMsgForWrapper(typeURL, resolved) {
			failures = append(failures, typeURL+": "+v)
		}
	}
	require.Empty(t, failures, "L17 CI guard detected forbidden/unreviewed wrapper message types:\n%s", strings.Join(failures, "\n"))
}

// syntheticWrapperMsg simulates an authz.MsgExec / group.MsgExec style wrapper
// to prove the L17 CI guard catches newly added wrapper messages.
type syntheticWrapperMsg struct {
	Msgs []*codectypes.Any
}

func (m *syntheticWrapperMsg) Reset()         {}
func (m *syntheticWrapperMsg) String() string { return "syntheticWrapperMsg" }
func (m *syntheticWrapperMsg) ProtoMessage()  {}

type syntheticHasMsgs struct {
	inner []sdk.Msg
}

func (m *syntheticHasMsgs) Reset()           {}
func (m *syntheticHasMsgs) String() string   { return "syntheticHasMsgs" }
func (m *syntheticHasMsgs) ProtoMessage()    {}
func (m *syntheticHasMsgs) GetMsgs() []sdk.Msg { return m.inner }

type syntheticHasMsgsErr struct {
	inner []sdk.Msg
	err   error
}

func (m *syntheticHasMsgsErr) Reset()                     {}
func (m *syntheticHasMsgsErr) String() string             { return "syntheticHasMsgsErr" }
func (m *syntheticHasMsgsErr) ProtoMessage()              {}
func (m *syntheticHasMsgsErr) GetMsgs() ([]sdk.Msg, error) { return m.inner, m.err }

func TestL17_GuardDetectsSyntheticWrappers(t *testing.T) {
	v1 := checkRegisteredMsgForWrapper("/cosmos.authz.v1beta1.MsgExec", &syntheticWrapperMsg{})
	require.NotEmpty(t, v1, "expected guard to catch Any-wrapping message")

	v2 := checkRegisteredMsgForWrapper("/cosmos.group.v1.MsgExec", &syntheticHasMsgs{})
	require.NotEmpty(t, v2, "expected guard to catch sdk.HasMsgs wrapper")

	v3 := checkRegisteredMsgForWrapper("/custom.v1.MsgBatch", &syntheticHasMsgsErr{})
	require.NotEmpty(t, v3, "expected guard to catch GetMsgs() ([]sdk.Msg, error) wrapper")
}
