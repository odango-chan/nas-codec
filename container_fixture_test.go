package nascodec

import (
	"bytes"
	"os"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

const containerFixtureDescriptorSetPath = "testdata/schema/container.descriptor.pb"

// These vectors are hand-assembled from testdata/schema/container.proto. They
// are original synthetic test data, not captures or conformance vectors.
const (
	containerTwoEntryWire       = "7d00a155001600010006010001020000000200080100010200006869"
	containerZeroPayloadWire    = "7d00a155000a00010006010001020000"
	containerEmptyContainerWire = "7d00a1550000"
	containerHeaderOnlyWire     = "7d00a1"
)

func containerFixtureBytes(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(containerFixtureDescriptorSetPath)
	if err != nil {
		t.Fatalf("read container fixture descriptor: %v", err)
	}
	return data
}

func loadContainerFixture(t *testing.T) *Schema {
	t.Helper()
	schema, err := Load(containerFixtureBytes(t), LoadOptions{})
	if err != nil {
		t.Fatalf("load container fixture descriptor: %v", err)
	}
	return schema
}

// TestContainerFixtureDecodeEncodeRoundTrip preserves the generic engine
// coverage that the unsupported Registry-v6 NewNAS example can no longer
// execute: a COUNT-less repeated list terminated by the container end, nested
// Entry layouts with a two-octet length and oneof discriminator, and a present
// zero-length opaque payload. The fixture is an independent synthetic v8
// schema, not a copy of the eight NewNAS rules.
func TestContainerFixtureDecodeEncodeRoundTrip(t *testing.T) {
	schema := loadContainerFixture(t)
	wire := mustHex(t, containerTwoEntryWire)

	decoded, err := schema.Decode(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("decode container fixture: %v", err)
	}
	if got, want := decoded.MessageType.Meta.Name, "SYNTHETIC CONTAINER SAMPLE"; got != want {
		t.Fatalf("message name = %q, want %q", got, want)
	}
	if got, want := decoded.RulesRegistryVersion, uint32(8); got != want {
		t.Fatalf("decoded registry version = %d, want %d", got, want)
	}

	message := decoded.Message.ProtoReflect()
	containerField := message.Descriptor().Fields().ByName("sample_container")
	if containerField == nil || !message.Has(containerField) {
		t.Fatal("optional container IE is absent")
	}
	container := message.Get(containerField).Message()
	entries := repeatedField(container, "entries")
	if entries.Len() != 2 {
		t.Fatalf("entry count = %d, want 2", entries.Len())
	}

	entry0 := entries.Get(0).Message()
	if got, want := messageField(entry0, "entry_type").Enum(), protoreflect.EnumNumber(1); got != want {
		t.Errorf("entry 0 type = %d, want %d", got, want)
	}
	if got, want := messageField(entry0, "entry_length").Uint(), uint64(6); got != want {
		t.Errorf("entry 0 length = %d, want %d", got, want)
	}
	if selected := oneofMember(entry0, "body"); selected == nil || selected.Name() != "intent" {
		t.Fatalf("entry 0 selected body = %v, want intent", selected)
	}
	body0 := entry0.Get(oneofMember(entry0, "body")).Message()
	payload0Field := body0.Descriptor().Fields().ByName("payload")
	if payload0Field == nil || !body0.Has(payload0Field) {
		t.Fatal("entry 0 zero-length payload does not have explicit presence")
	}
	if got := body0.Get(payload0Field).Bytes(); len(got) != 0 {
		t.Errorf("entry 0 payload length = %d, want 0", len(got))
	}

	entry1 := entries.Get(1).Message()
	if got, want := messageField(entry1, "entry_type").Enum(), protoreflect.EnumNumber(2); got != want {
		t.Errorf("entry 1 type = %d, want %d", got, want)
	}
	if got, want := messageField(entry1, "entry_length").Uint(), uint64(8); got != want {
		t.Errorf("entry 1 length = %d, want %d", got, want)
	}
	if selected := oneofMember(entry1, "body"); selected == nil || selected.Name() != "other" {
		t.Fatalf("entry 1 selected body = %v, want other", selected)
	}
	body1 := entry1.Get(oneofMember(entry1, "body")).Message()
	payload1Field := body1.Descriptor().Fields().ByName("payload")
	if payload1Field == nil || !body1.Has(payload1Field) {
		t.Fatal("entry 1 payload is absent")
	}
	if got, want := body1.Get(payload1Field).Bytes(), []byte("hi"); !bytes.Equal(got, want) {
		t.Errorf("entry 1 payload = %x, want %x", got, want)
	}

	encoded, err := schema.Encode(decoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("encode container fixture: %v", err)
	}
	if !bytes.Equal(encoded, wire) {
		t.Fatalf("container round trip mismatch:\n got %x\nwant %x", encoded, wire)
	}
}

// TestContainerFixtureZeroLengthPayloadPresence keeps the explicit zero-length
// opaque-payload assertion while the NewNAS example is not loadable.
func TestContainerFixtureZeroLengthPayloadPresence(t *testing.T) {
	schema := loadContainerFixture(t)
	wire := mustHex(t, containerZeroPayloadWire)

	decoded, err := schema.Decode(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("decode zero-length payload entry: %v", err)
	}
	container := subMessageField(decoded.Message.ProtoReflect(), "sample_container")
	entries := repeatedField(container, "entries")
	if entries.Len() != 1 {
		t.Fatalf("entry count = %d, want 1", entries.Len())
	}
	entry := entries.Get(0).Message()
	if got, want := messageField(entry, "entry_length").Uint(), uint64(6); got != want {
		t.Fatalf("entry length = %d, want %d", got, want)
	}
	body := entry.Get(oneofMember(entry, "body")).Message()
	payloadField := body.Descriptor().Fields().ByName("payload")
	if payloadField == nil || !body.Has(payloadField) {
		t.Fatal("zero-length payload lost explicit presence after Decode")
	}
	if got := body.Get(payloadField).Bytes(); len(got) != 0 {
		t.Fatalf("payload length = %d, want 0", len(got))
	}

	encoded, err := schema.Encode(decoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("re-encode zero-length payload entry: %v", err)
	}
	if !bytes.Equal(encoded, wire) {
		t.Fatalf("zero-length payload round trip mismatch:\n got %x\nwant %x", encoded, wire)
	}
}

// TestContainerFixtureEmptyContainerRejected preserves the minimum-length guard
// coverage: a present message-typed IE must contain at least one complete
// Entry, while an absent IE remains valid.
func TestContainerFixtureEmptyContainerRejected(t *testing.T) {
	schema := loadContainerFixture(t)

	wire := mustHex(t, containerEmptyContainerWire)
	if _, err := schema.Decode(wire, DecodeOptions{}); !IsCode(err, ErrInvalidLength) {
		t.Fatalf("decode empty container error = %v, want INVALID_LENGTH", err)
	}

	message := newEmptyContainerMessage(t, schema)
	if _, err := schema.Encode(message, EncodeOptions{}); !IsCode(err, ErrMissingMandatory) {
		t.Fatalf("encode empty container error = %v, want MISSING_MANDATORY (REPEATED_REQUIRED)", err)
	}
}

// TestContainerFixtureOptionalIEWhenAbsent verifies that the min-length guard
// applies only when the optional IE is present.
func TestContainerFixtureOptionalIEWhenAbsent(t *testing.T) {
	schema := loadContainerFixture(t)
	wire := mustHex(t, containerHeaderOnlyWire)

	decoded, err := schema.Decode(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("decode header-only message: %v", err)
	}
	message := decoded.Message.ProtoReflect()
	containerField := message.Descriptor().Fields().ByName("sample_container")
	if containerField == nil || message.Has(containerField) {
		t.Fatal("optional container IE unexpectedly has presence")
	}
	encoded, err := schema.Encode(decoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("encode header-only message: %v", err)
	}
	if !bytes.Equal(encoded, wire) {
		t.Fatalf("header-only round trip mismatch: got %x, want %x", encoded, wire)
	}
}

// TestContainerFixtureRejectsEntryLengthBeyondContainer preserves the boundary
// check from the retired NewNAS positive test: an Entry Length that runs past
// the enclosing container value must fail closed.
func TestContainerFixtureRejectsEntryLengthBeyondContainer(t *testing.T) {
	schema := loadContainerFixture(t)
	wire := mustHex(t, containerZeroPayloadWire)
	// Entry Length is the two-octet field at offsets 8..9 of this vector.
	wire[9] = 0x0c
	// The mutated Entry declares a 12-octet body, but only 6 octets remain
	// inside the container. That boundary violation is INVALID_LENGTH.
	if _, err := schema.Decode(wire, DecodeOptions{}); !IsCode(err, ErrInvalidLength) {
		t.Fatalf("decode entry length beyond container error = %v (code %q), want INVALID_LENGTH", err, CodeOf(err))
	}
}

// TestContainerFixtureRejectsTruncatedWire restores the regression coverage
// from the retired NewNAS truncated-vector test: a complete legal container
// vector must decode, while the same declared lengths with the actual input
// truncated must fail closed as TRUNCATED by the framing that ran out.
func TestContainerFixtureRejectsTruncatedWire(t *testing.T) {
	schema := loadContainerFixture(t)

	tests := []struct {
		name    string
		wireHex string
		keep    int // leading input octets retained after truncation
	}{
		{
			name:    "two-entry message loses its final payload octet",
			wireHex: containerTwoEntryWire,
			keep:    len(containerTwoEntryWire)/2 - 1,
		},
		{
			name:    "zero-length payload message loses its final octet",
			wireHex: containerZeroPayloadWire,
			keep:    len(containerZeroPayloadWire)/2 - 1,
		},
		{
			name:    "container two-octet length indicator loses its second octet",
			wireHex: containerTwoEntryWire,
			keep:    5, // header (3) + IEI + first length octet
		},
		{
			name:    "first entry two-octet length field loses its second octet",
			wireHex: containerTwoEntryWire,
			keep:    9, // through the first octet of the Entry Length field
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			full := mustHex(t, tc.wireHex)
			if _, err := schema.Decode(full, DecodeOptions{}); err != nil {
				t.Fatalf("decode complete vector: %v", err)
			}
			if tc.keep >= len(full) {
				t.Fatalf("truncation retains %d of %d octets", tc.keep, len(full))
			}

			wire := full[:tc.keep]
			_, err := schema.Decode(wire, DecodeOptions{})
			if !IsCode(err, ErrTruncated) {
				t.Fatalf("decode %x error = %v (code %q), want TRUNCATED", wire, err, CodeOf(err))
			}
		})
	}
}

func newEmptyContainerMessage(t *testing.T, schema *Schema) *dynamicpb.Message {
	t.Helper()

	mt, ok := schema.MessageByFullName("nascodec.test.container.v1.ContainerMessage")
	if !ok {
		t.Fatal("ContainerMessage is not declared by the descriptor")
	}
	message := dynamicpb.NewMessage(mt.Desc)

	setEnum := func(name protoreflect.Name, value uint32) {
		t.Helper()
		field := message.Descriptor().Fields().ByName(name)
		if field == nil || field.Kind() != protoreflect.EnumKind {
			t.Fatalf("header field %q is missing or is not an enum", name)
		}
		message.Set(field, protoreflect.ValueOfEnum(protoreflect.EnumNumber(value)))
	}
	setUint := func(name protoreflect.Name, value uint32) {
		t.Helper()
		field := message.Descriptor().Fields().ByName(name)
		if field == nil || field.Kind() != protoreflect.Uint32Kind {
			t.Fatalf("header field %q is missing or is not uint32", name)
		}
		message.Set(field, protoreflect.ValueOfUint32(value))
	}

	setEnum("extended_protocol_discriminator", 0x7D)
	setUint("security_header_octet", 0)
	setEnum("message_type", 0xA1)
	containerField := message.Descriptor().Fields().ByName("sample_container")
	if containerField == nil || containerField.Kind() != protoreflect.MessageKind {
		t.Fatal("container message field is missing")
	}
	message.Mutable(containerField).Message()
	return message
}
