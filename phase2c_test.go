package nascodec

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

const wireFixtureDescriptorPath = "testdata/schema/wire.descriptor.pb"

var wireNoConditionalContext = map[string]bool{"wire_conditional_type_only": false}

func loadWireFixture(t *testing.T) *Schema {
	t.Helper()
	data, err := os.ReadFile(wireFixtureDescriptorPath)
	if err != nil {
		t.Fatalf("cannot read wire fixture descriptor set: %v", err)
	}
	schema, err := Load(data)
	if err != nil {
		t.Fatalf("cannot load wire fixture descriptor set: %v", err)
	}
	return schema
}

func wireField(msg protoreflect.Message, name string) protoreflect.FieldDescriptor {
	return msg.Descriptor().Fields().ByName(protoreflect.Name(name))
}

func TestWireFixtureTypeOnlyIE(t *testing.T) {
	schema := loadWireFixture(t)
	wire := mustHex(t, "7d06028171")
	decoded, err := schema.Decode(wire, DecodeOptions{Context: wireNoConditionalContext})
	if err != nil {
		t.Fatalf("decode type-only IE: %v", err)
	}
	if got := decoded.MessageType.Meta.MessageTypeCode; got != 0x81 {
		t.Errorf("message type = 0x%02X, want 0x81", got)
	}
	m := decoded.Message.ProtoReflect()
	typeOnly := wireField(m, "type_only")
	if typeOnly == nil {
		t.Fatal("type_only field is not in the descriptor")
	}
	if !m.Has(typeOnly) {
		t.Error("type_only field is absent after decoding its IEI")
	}
	if got := m.Get(typeOnly).Message().Descriptor().Fields().Len(); got != 0 {
		t.Errorf("type-only value structure has %d fields, want 0", got)
	}

	encoded, err := schema.Encode(decoded.Message, EncodeOptions{Context: wireNoConditionalContext})
	if err != nil {
		t.Fatalf("encode type-only IE: %v", err)
	}
	if !bytes.Equal(encoded, wire) {
		t.Errorf("type-only round trip = %x, want %x", encoded, wire)
	}
}

func TestWireFixtureConditionalTypeOnlyIE(t *testing.T) {
	schema := loadWireFixture(t)
	wire := mustHex(t, "7d0602817174")
	decoded, err := schema.Decode(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("decode conditional type-only IE: %v", err)
	}
	m := decoded.Message.ProtoReflect()
	if !m.Has(wireField(m, "type_only")) || !m.Has(wireField(m, "conditional_type_only")) {
		t.Fatal("type-only field presence was not preserved")
	}
	encoded, err := schema.Encode(decoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("encode conditional type-only IE: %v", err)
	}
	if !bytes.Equal(encoded, wire) {
		t.Errorf("conditional type-only round trip = %x, want %x", encoded, wire)
	}

	withoutContext, err := schema.Decode(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("decode without business context: %v", err)
	}
	encodedWithoutContext, err := schema.Encode(withoutContext.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("encode without business context: %v", err)
	}
	if !bytes.Equal(encodedWithoutContext, wire) {
		t.Errorf("context-free conditional type-only round trip = %x, want %x", encodedWithoutContext, wire)
	}
}

func TestWireFixtureRepeatedIE(t *testing.T) {
	schema := loadWireFixture(t)
	wire := mustHex(t, "7d060281720101720102730103")
	decoded, err := schema.Decode(wire, DecodeOptions{Context: wireNoConditionalContext})
	if err != nil {
		t.Fatalf("decode repeated IE: %v", err)
	}
	m := decoded.Message.ProtoReflect()
	list := m.Get(wireField(m, "repeated_ie")).List()
	if list.Len() != 2 {
		t.Fatalf("repeated IE list length = %d, want 2", list.Len())
	}
	for i, want := range []uint64{1, 2} {
		valueField := list.Get(i).Message().Descriptor().Fields().ByName("value")
		if got := list.Get(i).Message().Get(valueField).Uint(); got != want {
			t.Errorf("repeated IE[%d].value = %d, want %d", i, got, want)
		}
	}
	single := m.Get(wireField(m, "single_ie")).Message()
	if got := single.Get(single.Descriptor().Fields().ByName("value")).Uint(); got != 3 {
		t.Errorf("single_ie.value = %d, want 3", got)
	}
	encoded, err := schema.Encode(decoded.Message, EncodeOptions{Context: wireNoConditionalContext})
	if err != nil {
		t.Fatalf("encode repeated IE: %v", err)
	}
	if !bytes.Equal(encoded, wire) {
		t.Errorf("repeated IE round trip = %x, want %x", encoded, wire)
	}

	duplicate := mustHex(t, "7d060281730103730104")
	duplicateDecoded, err := schema.Decode(duplicate, DecodeOptions{})
	if err != nil {
		t.Fatalf("decode repeated non-repeatable IE: %v", err)
	}
	duplicateM := duplicateDecoded.Message.ProtoReflect()
	duplicateSingle := duplicateM.Get(wireField(duplicateM, "single_ie")).Message()
	if got := duplicateSingle.Get(duplicateSingle.Descriptor().Fields().ByName("value")).Uint(); got != 3 {
		t.Fatalf("single_ie.value = %d, want first occurrence value 3", got)
	}
	canonical, err := schema.Encode(duplicateDecoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("encode after ignoring repeated non-repeatable IE: %v", err)
	}
	if want := mustHex(t, "7d060281730103"); !bytes.Equal(canonical, want) {
		t.Fatalf("canonical encoding after duplicate = %x, want %x", canonical, want)
	}
}

// TestWireFixtureOrderAndSemanticRoundTrip distinguishes byte-identical round
// trips from semantic round trips. The decoder accepts any IE order the schema
// permits; the encoder emits the canonical encoding_order. Reordering therefore
// changes the bytes while preserving the ProtoBuf value.
func TestWireFixtureOrderAndSemanticRoundTrip(t *testing.T) {
	schema := loadWireFixture(t)
	nonCanonical := mustHex(t, "7d06028173010371")
	first, err := schema.Decode(nonCanonical, DecodeOptions{Context: wireNoConditionalContext})
	if err != nil {
		t.Fatalf("decode non-canonical IE order: %v", err)
	}
	canonical, err := schema.Encode(first.Message, EncodeOptions{Context: wireNoConditionalContext})
	if err != nil {
		t.Fatalf("encode canonical IE order: %v", err)
	}
	if want := mustHex(t, "7d06028171730103"); !bytes.Equal(canonical, want) {
		t.Errorf("canonical encoding = %x, want %x", canonical, want)
	}
	if bytes.Equal(canonical, nonCanonical) {
		t.Error("reordered input unexpectedly round-tripped byte-identically")
	}
	second, err := schema.Decode(canonical, DecodeOptions{Context: wireNoConditionalContext})
	if err != nil {
		t.Fatalf("decode canonical encoding: %v", err)
	}
	if !proto.Equal(first.Message, second.Message) {
		t.Error("reordering changed the decoded ProtoBuf value")
	}
}

func TestWireFixtureMalformedIE(t *testing.T) {
	schema := loadWireFixture(t)
	for _, tc := range []struct {
		name string
		wire string
		code ErrorCode
	}{
		{"truncated TLV value", "7d0602817201", ErrTruncated},
		{"truncated TLV length", "7d06028172", ErrTruncated},
		{"truncated unknown TLV-E length", "7d06028175", ErrTruncated},
		{"unknown comprehension-required IEI", "7d0602810f", ErrUnknownIEI},
		{"unknown message type", "7d060282", ErrUnknownMessageType},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := schema.Decode(mustHex(t, tc.wire), DecodeOptions{}); !IsCode(err, tc.code) {
				t.Errorf("decode error = %v, want %s", err, tc.code)
			}
		})
	}
}

func TestUnknownIEIFramingUses5GSRangeBoundaries(t *testing.T) {
	schema := loadWireFixture(t)
	cases := []struct {
		name string
		wire string
	}{
		{"type 4 IEI 0x6F uses one-octet length", "7d0602816f01aa720101"},
		{"type 6 IEI 0x70 uses two-octet length", "7d060281700001aa720101"},
		{"type 1/T IEI 0xFF is one octet", "7d060281ff720101"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decoded, err := schema.Decode(mustHex(t, tc.wire), DecodeOptions{})
			if err != nil {
				t.Fatalf("decode unknown IEI followed by known IE: %v", err)
			}
			list := decoded.Message.ProtoReflect().Get(wireField(decoded.Message.ProtoReflect(), "repeated_ie")).List()
			if list.Len() != 1 {
				t.Fatalf("known repeated_ie count = %d, want 1", list.Len())
			}
			value := list.Get(0).Message()
			if got := value.Get(value.Descriptor().Fields().ByName("value")).Uint(); got != 1 {
				t.Fatalf("known repeated_ie value = %d, want 1", got)
			}
		})
	}
}

func TestWireFixtureLoaderRejectsInconsistentTypeAndRepetition(t *testing.T) {
	base := loadWireFixture(t)
	raw, err := os.ReadFile(wireFixtureDescriptorPath)
	if err != nil {
		t.Fatalf("read wire fixture descriptor: %v", err)
	}

	typeOnlyWithValueFields := mutateDescriptorFieldOption(t, base, raw,
		"nascodec.test.wire.v1.WireMessage", "single_ie", func(meta protoreflect.Message) {
			setDynamicEnum(t, meta, "format", "NAS_IE_FORMAT_T")
			setDynamicEnum(t, meta, "length_indicator", "NAS_LENGTH_INDICATOR_NONE")
		})
	if _, err := Load(typeOnlyWithValueFields); !IsCode(err, ErrInvalidDescriptor) {
		t.Fatalf("type-only IE with modelled value fields = %v, want INVALID_DESCRIPTOR", err)
	} else if !strings.Contains(err.Error(), "empty message value structure") {
		t.Errorf("error does not identify the type-only value shape: %v", err)
	}

	repeatedScalarCardinality := mutateDescriptorFieldOption(t, base, raw,
		"nascodec.test.wire.v1.WireMessage", "single_ie", func(meta protoreflect.Message) {
			setDynamicEnum(t, meta, "repetition", "NAS_IE_REPETITION_REPEATED_OPTIONAL")
		})
	if _, err := Load(repeatedScalarCardinality); !IsCode(err, ErrInvalidDescriptor) {
		t.Fatalf("non-list field marked repeated = %v, want INVALID_DESCRIPTOR", err)
	}

	nonRepeatedList := mutateDescriptorFieldOption(t, base, raw,
		"nascodec.test.wire.v1.WireMessage", "repeated_ie", func(meta protoreflect.Message) {
			setDynamicEnum(t, meta, "repetition", "NAS_IE_REPETITION_NOT_REPEATED")
		})
	if _, err := Load(nonRepeatedList); !IsCode(err, ErrInvalidDescriptor) {
		t.Fatalf("list field marked non-repeated = %v, want INVALID_DESCRIPTOR", err)
	}
}
