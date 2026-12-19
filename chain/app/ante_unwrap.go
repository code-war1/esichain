package app

import (
	"fmt"
	"reflect"

	errorsmod "cosmossdk.io/errors"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
)

const maxUnwrapDepth = 8

type msgGetterWithErr interface {
	GetMsgs() ([]sdk.Msg, error)
}

var codecAnyType = reflect.TypeOf(codectypes.Any{})

// unwrapAllMsgs recursively flattens top-level and any nested sdk.Msg values
// contained inside wrapper messages (gov proposals, HasMsgs / GetMsgs wrappers,
// or struct fields holding *codectypes.Any with an sdk.Msg TypeUrl).
// It fails closed if cdc is nil, any message is nil, an inner Any fails to
// unpack, or nesting exceeds maxUnwrapDepth (L17).
func unwrapAllMsgs(cdc codec.Codec, msgs []sdk.Msg) ([]sdk.Msg, error) {
	if cdc == nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "codec is nil; cannot safely unwrap messages")
	}
	return unwrapMsgsDepth(cdc, msgs, 0)
}

func unwrapMsgsDepth(cdc codec.Codec, msgs []sdk.Msg, depth int) ([]sdk.Msg, error) {
	if depth > maxUnwrapDepth {
		return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "nested message depth exceeds maximum (%d)", maxUnwrapDepth)
	}
	out := make([]sdk.Msg, 0, len(msgs))
	for _, msg := range msgs {
		if msg == nil {
			return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "transaction contains nil message")
		}
		out = append(out, msg)

		nested, err := extractNestedMsgs(cdc, msg)
		if err != nil {
			return nil, err
		}
		if len(nested) > 0 {
			flat, err := unwrapMsgsDepth(cdc, nested, depth+1)
			if err != nil {
				return nil, err
			}
			out = append(out, flat...)
		}
	}
	return out, nil
}

func extractNestedMsgs(cdc codec.Codec, msg sdk.Msg) ([]sdk.Msg, error) {
	if prop, ok := msg.(*govv1.MsgSubmitProposal); ok {
		return unpackAnySliceAsMsgs(cdc, prop.Messages)
	}
	if getter, ok := msg.(msgGetterWithErr); ok {
		return getter.GetMsgs()
	}
	if getter, ok := msg.(sdk.HasMsgs); ok {
		return getter.GetMsgs(), nil
	}
	return scanReflectAnyMsgs(cdc, reflect.ValueOf(msg))
}

func unpackAnySliceAsMsgs(cdc codec.Codec, anys []*codectypes.Any) ([]sdk.Msg, error) {
	res := make([]sdk.Msg, 0, len(anys))
	for _, a := range anys {
		inner, err := unpackAnyAsMsg(cdc, a)
		if err != nil {
			return nil, err
		}
		res = append(res, inner)
	}
	return res, nil
}

func unpackAnyAsMsg(cdc codec.Codec, a *codectypes.Any) (sdk.Msg, error) {
	if a == nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "wrapped message Any is nil")
	}
	var inner sdk.Msg
	if err := cdc.UnpackAny(a, &inner); err != nil {
		return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "failed to unpack wrapped message (%s): %v", a.TypeUrl, err)
	}
	if inner == nil {
		return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "unpacked wrapped message (%s) is nil", a.TypeUrl)
	}
	return inner, nil
}

// scanReflectAnyMsgs inspects struct/slice/pointer fields of msg for any
// codectypes.Any carrying an sdk.Msg. Non-Msg Any values (such as validator
// pubkeys or IBC headers) are ignored.
func scanReflectAnyMsgs(cdc codec.Codec, v reflect.Value) ([]sdk.Msg, error) {
	visited := make(map[uintptr]bool)
	var out []sdk.Msg
	if err := walkValueForAnyMsgs(cdc, v, visited, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func walkValueForAnyMsgs(cdc codec.Codec, v reflect.Value, visited map[uintptr]bool, out *[]sdk.Msg) error {
	if !v.IsValid() {
		return nil
	}
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil
		}
		ptr := v.Pointer()
		if visited[ptr] {
			return nil
		}
		visited[ptr] = true
		if v.Elem().Type() == codecAnyType {
			return maybeUnpackAnyMsg(cdc, v.Interface().(*codectypes.Any), out)
		}
		return walkValueForAnyMsgs(cdc, v.Elem(), visited, out)
	}
	if v.Type() == codecAnyType {
		a := v.Interface().(codectypes.Any)
		return maybeUnpackAnyMsg(cdc, &a, out)
	}
	switch v.Kind() {
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if !v.Type().Field(i).IsExported() {
				continue
			}
			if err := walkValueForAnyMsgs(cdc, v.Field(i), visited, out); err != nil {
				return err
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			if err := walkValueForAnyMsgs(cdc, v.Index(i), visited, out); err != nil {
				return err
			}
		}
	}
	return nil
}

func isRegisteredSDKMsgTypeURL(cdc codec.Codec, typeURL string) bool {
	for _, impl := range cdc.InterfaceRegistry().ListImplementations(sdk.MsgInterfaceProtoName) {
		if impl == typeURL {
			return true
		}
	}
	return false
}

func maybeUnpackAnyMsg(cdc codec.Codec, a *codectypes.Any, out *[]sdk.Msg) error {
	if a == nil || a.TypeUrl == "" {
		return nil
	}
	if _, err := cdc.InterfaceRegistry().Resolve(a.TypeUrl); err != nil {
		return fmt.Errorf("unknown Any type URL %q in message: %w", a.TypeUrl, err)
	}
	if !isRegisteredSDKMsgTypeURL(cdc, a.TypeUrl) {
		return nil
	}
	inner, err := unpackAnyAsMsg(cdc, a)
	if err != nil {
		return err
	}
	*out = append(*out, inner)
	return nil
}
