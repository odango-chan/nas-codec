package nascodec

import (
	"bytes"
	"os"
	"sort"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

const (
	framingDescriptorSetPath = "testdata/schema/framing.descriptor.pb"
	framingSchemaFile        = "testdata/schema/framing.proto"
)

func framingBytes(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(framingDescriptorSetPath)
	if err != nil {
		t.Fatalf("cannot read framing descriptor set: %v", err)
	}
	return data
}

func loadFramingFixture(t *testing.T) *Schema {
	t.Helper()
	schema, err := Load(framingBytes(t))
	if err != nil {
		t.Fatalf("cannot load framing descriptor set: %v", err)
	}
	return schema
}

// TestFramingDescriptorSetIsSelfContained documents the rights boundary of the
// new committed test artifact: it contains only the original synthetic framing
// schema, the public contract and descriptor.proto. No CA full schema, rule
// registry data or generated protocol model is bundled.
func TestFramingDescriptorSetIsSelfContained(t *testing.T) {
	set := &descriptorpb.FileDescriptorSet{}
	if err := proto.Unmarshal(framingBytes(t), set); err != nil {
		t.Fatalf("unmarshal framing descriptor: %v", err)
	}
	var got []string
	for _, file := range set.File {
		got = append(got, file.GetName())
	}
	sort.Strings(got)
	want := []string{
		"google/protobuf/descriptor.proto",
		"nascodec/v1/nas_options.proto",
		"testdata/schema/framing.proto",
	}
	if len(got) != len(want) {
		t.Fatalf("framing descriptor files = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("framing descriptor files = %v, want %v", got, want)
		}
	}
}

// mutateDescriptorFileOption replaces the (nascodec.v1.nas_file) option of one
// schema file in a copy of the descriptor bytes. It is used to derive failure
// cases from the committed synthetic fixtures in memory.
func mutateDescriptorFileOption(t *testing.T, base *Schema, raw []byte, schemaFile string, mutate func(protoreflect.Message)) []byte {
	t.Helper()
	set := &descriptorpb.FileDescriptorSet{}
	if err := proto.Unmarshal(raw, set); err != nil {
		t.Fatalf("unmarshal descriptor set: %v", err)
	}
	var file *descriptorpb.FileDescriptorProto
	for _, candidate := range set.File {
		if candidate.GetName() == schemaFile {
			file = candidate
			break
		}
	}
	if file == nil {
		t.Fatalf("descriptor set has no file %q", schemaFile)
	}
	meta, ok, err := decodeOption(file.GetOptions(), base.exts.file)
	if err != nil || !ok {
		t.Fatalf("decode schema file option: found=%v err=%v", ok, err)
	}
	mutate(meta)
	payload, err := proto.Marshal(meta.Interface())
	if err != nil {
		t.Fatalf("marshal modified file option: %v", err)
	}
	unknown := file.GetOptions().ProtoReflect().GetUnknown()
	unknown, err = replaceExtension(unknown, base.exts.file.Number(), payload)
	if err != nil {
		t.Fatalf("replace file option: %v", err)
	}
	file.GetOptions().ProtoReflect().SetUnknown(unknown)
	out, err := proto.Marshal(set)
	if err != nil {
		t.Fatalf("marshal modified descriptor set: %v", err)
	}
	return out
}

// TestRegistryV8LoadsByDefault verifies native acceptance of the v8 registry
// generation and that the caller's list can only narrow, never bypass, the
// engine's supported set.
func TestRegistryV8LoadsByDefault(t *testing.T) {
	base := loadFramingFixture(t)
	if got := base.SchemaVersion(); got != "5.0.0" {
		t.Errorf("schema version = %q, want 5.0.0", got)
	}
	if got := base.RulesRegistryVersion(); got != 8 {
		t.Errorf("rule registry version = %d, want 8", got)
	}
	if got := len(base.Rules()); got != 3 {
		t.Fatalf("rule registry length = %d, want 3", got)
	}
	if _, ok := base.Rule("R-FRAMING-OPTIONAL-IE"); !ok {
		t.Error("v8 registry rule is not available")
	}
	widthRule, ok := base.Rule("R-FRAMING-LENGTH-WIDTH")
	if !ok {
		t.Fatal("v8 length-width rule is not available")
	}
	if widthRule.LengthWidth == nil || widthRule.LengthWidth.DefaultWidth != lengthIndicatorOne {
		t.Errorf("v8 length-width payload was not decoded: %+v", widthRule.LengthWidth)
	}
	lengthRule, ok := base.Rule("R-FRAMING-LENGTH-DERIVATION")
	if !ok {
		t.Fatal("v8 length-derivation rule is not available")
	}
	if lengthRule.LengthDeriv == nil || lengthRule.LengthDeriv.LengthWidthRuleID != "R-FRAMING-LENGTH-WIDTH" {
		t.Errorf("v8 length-derivation width dependency = %+v, want R-FRAMING-LENGTH-WIDTH", lengthRule.LengthDeriv)
	}

	// The engine accepts its native v8 registry without caller version options.
	data := framingBytes(t)
	if _, err := Load(data); err != nil {
		t.Fatalf("load native v8 descriptor: %v", err)
	}

	// A descriptor that actually declares an unknown version is rejected.
	unknown := mutateDescriptorFileOption(t, base, data, framingSchemaFile, func(meta protoreflect.Message) {
		field := meta.Descriptor().Fields().ByName("rules_registry_version")
		if field == nil {
			t.Fatal("file option has no rules_registry_version field")
		}
		meta.Set(field, protoreflect.ValueOfUint32(6))
	})
	if _, err := Load(unknown); !IsCode(err, ErrUnsupportedRegistryVersion) {
		t.Fatalf("unknown registry version = %v, want ErrUnsupportedRegistryVersion", err)
	}
}

// TestRegistryRejectsUnknownRuleKind verifies that a registry entry with an
// unknown rule kind is rejected while loading, even before any decode/encode
// operation references it.
func TestRegistryRejectsUnknownRuleKind(t *testing.T) {
	base := loadFramingFixture(t)
	raw := mutateDescriptorFileOption(t, base, framingBytes(t), framingSchemaFile, func(meta protoreflect.Message) {
		rulesField := meta.Descriptor().Fields().ByName("rules")
		if rulesField == nil {
			t.Fatal("file option has no rules field")
		}
		rules := meta.Get(rulesField).List()
		if rules.Len() != 3 {
			t.Fatalf("fixture registry has %d rules, want 3", rules.Len())
		}
		rule := rules.Get(0).Message()
		kind := rule.Descriptor().Fields().ByName("kind")
		if kind == nil {
			t.Fatal("rule has no kind field")
		}
		rule.Set(kind, protoreflect.ValueOfEnum(99))
	})
	_, err := Load(raw)
	if !IsCode(err, ErrInvalidDescriptor) {
		t.Fatalf("unknown rule kind = %v, want ErrInvalidDescriptor", err)
	}
	if !strings.Contains(err.Error(), "unknown kind") {
		t.Errorf("unknown rule kind error does not identify the kind: %v", err)
	}
}

// TestRegistryRejectsInvalidV8RuleFieldReference verifies that a v8 rule's
// explicit field reference is validated while loading, not only when a message
// applies the rule.
func TestRegistryRejectsInvalidV8RuleFieldReference(t *testing.T) {
	base := loadFramingFixture(t)
	raw := mutateDescriptorFileOption(t, base, framingBytes(t), framingSchemaFile, func(meta protoreflect.Message) {
		rules := meta.Mutable(dynamicField(t, meta, "rules")).List()
		rule := rules.Get(0).Message()
		condition := rule.Mutable(dynamicField(t, rule, "condition")).Message()
		bindings := condition.Mutable(dynamicField(t, condition, "bindings")).List()
		binding := bindings.Get(0).Message()
		ref := binding.Mutable(dynamicField(t, binding, "field")).Message()
		ref.Set(dynamicField(t, ref, "field"), protoreflect.ValueOfString("missing_field"))
	})
	_, err := Load(raw)
	if !IsCode(err, ErrInvalidDescriptor) {
		t.Fatalf("invalid v8 rule field reference = %v, want ErrInvalidDescriptor", err)
	}
	if !strings.Contains(err.Error(), "missing_field") {
		t.Errorf("invalid field reference error does not identify the field: %v", err)
	}
}

// TestMandatoryNonIEILvAndLvE covers mandatory imperative-part fields with no
// IEI: one LV and one LV-E, after a header with shared half-octets. The
// message-type selector still resolves at octet 2 (zero-based) and the optional
// IEI-bearing part follows the mandatory imperative part.
func TestMandatoryNonIEILvAndLvE(t *testing.T) {
	schema := loadFramingFixture(t)
	mt, ok := schema.MessageByFullName("nascodec.test.framing.v1.MandatoryLvMessage")
	if !ok {
		t.Fatal("MandatoryLvMessage is not indexed")
	}
	if !mt.Dispatchable || mt.Selector == nil {
		t.Fatal("MandatoryLvMessage must be dispatchable with a selector")
	}
	if len(mt.Header) != 4 || len(mt.Mandatory) != 4 || len(mt.Optional) != 1 {
		t.Fatalf("parts = header:%d mandatory:%d optional:%d, want 4/4/1",
			len(mt.Header), len(mt.Mandatory), len(mt.Optional))
	}
	if mt.SelectorOffset != 2 {
		t.Errorf("selector offset = %d, want 2", mt.SelectorOffset)
	}

	wire := mustHex(t, "7c01910501ab0002cdef2a0111")
	decoded, err := schema.Decode(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("decode mandatory LV/LV-E message: %v", err)
	}
	msg := decoded.Message.ProtoReflect()
	if got := messageField(msg, "extended_protocol_discriminator").Enum(); got != 0x7C {
		t.Errorf("EPD = 0x%X, want 0x7C", got)
	}
	if got := messageField(msg, "security_header_type").Enum(); got != 1 {
		t.Errorf("security_header_type = %d, want 1", got)
	}
	if got := messageField(msg, "ng_ksi").Uint(); got != 5 {
		t.Errorf("ng_ksi = %d, want 5", got)
	}
	if got := messageField(subMessageField(msg, "mandatory_lv"), "value").Uint(); got != 0xAB {
		t.Errorf("mandatory LV payload = 0x%X, want 0xAB", got)
	}
	if got := messageField(subMessageField(msg, "mandatory_lve"), "value").Uint(); got != 0xCDEF {
		t.Errorf("mandatory LV-E payload = 0x%X, want 0xCDEF", got)
	}
	if got := messageField(subMessageField(msg, "optional_ie"), "value").Uint(); got != 0x11 {
		t.Errorf("optional IE payload = 0x%X, want 0x11", got)
	}
	if decoded.RulesRegistryVersion != 8 {
		t.Errorf("decoded registry version = %d, want 8", decoded.RulesRegistryVersion)
	}

	encoded, err := schema.Encode(decoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("encode mandatory LV/LV-E message: %v", err)
	}
	if !bytes.Equal(encoded, wire) {
		t.Fatalf("decode/encode bytes differ: got %x, want %x", encoded, wire)
	}

	// The mandatory imperative part is mandatory: dropping one of its fields
	// from the ProtoBuf message must fail at encode instead of producing a
	// shorter wire message.
	missing := dynamicpb.NewMessage(mt.Desc)
	proto.Merge(missing, decoded.Message)
	mandatoryLVFD := mt.Desc.Fields().ByName("mandatory_lv")
	if mandatoryLVFD == nil {
		t.Fatal("MandatoryLvMessage has no mandatory_lv field")
	}
	missing.Clear(mandatoryLVFD)
	if _, err := schema.Encode(missing, EncodeOptions{}); !IsCode(err, ErrMissingMandatory) {
		t.Fatalf("encode with a missing mandatory imperative = %v, want ErrMissingMandatory", err)
	}

	// Truncated mandatory value must fail closed with an offset-aware error.
	if _, err := schema.Decode(mustHex(t, "7c01910501ab0002cd"), DecodeOptions{}); !IsCode(err, ErrTruncated) {
		t.Fatalf("truncated LV-E value = %v, want ErrTruncated", err)
	}
}

// TestUnknownNonComprehensionIEIsIgnored verifies the 5GS unknown-IEI
// framing rules for TV/T, TLV and TLV-E IEs. Unknown comprehension-required
// IEIs remain errors.
func TestUnknownNonComprehensionIEIsIgnored(t *testing.T) {
	schema := loadFramingFixture(t)
	base := "7c01910501ab0002cdef2a0111"
	cases := []struct {
		name   string
		suffix string
	}{
		{"unknown TV/T type 1", "99"},
		{"unknown TLV type 4", "2002aabb"},
		{"unknown TLV-E type 6", "750002aabb"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wire := mustHex(t, base+tc.suffix)
			decoded, err := schema.Decode(wire, DecodeOptions{})
			if err != nil {
				t.Fatalf("decode unknown non-comprehension IE: %v", err)
			}
			if got := messageField(subMessageField(decoded.Message.ProtoReflect(), "optional_ie"), "value").Uint(); got != 0x11 {
				t.Fatalf("known optional IE = 0x%X, want 0x11", got)
			}
			encoded, err := schema.Encode(decoded.Message, EncodeOptions{})
			if err != nil {
				t.Fatalf("encode after ignoring unknown IE: %v", err)
			}
			if want := mustHex(t, base); !bytes.Equal(encoded, want) {
				t.Fatalf("encode after ignoring unknown IE = %x, want %x", encoded, want)
			}
		})
	}
}

func TestUnknownComprehensionRequiredIEIsRejected(t *testing.T) {
	schema := loadFramingFixture(t)
	base := "7c01910501ab0002cdef2a0111"
	for _, iei := range []string{"0a01aa", "7e0001aa"} {
		t.Run(iei, func(t *testing.T) {
			_, err := schema.Decode(mustHex(t, base+iei), DecodeOptions{})
			if !IsCode(err, ErrUnknownIEI) {
				t.Fatalf("decode comprehension-required unknown IEI = %v, want ErrUnknownIEI", err)
			}
		})
	}
}

// TestRepeatedNonRepeatableIEKeepsFirst verifies TS 24.501 7.6.3: when an IE's
// repetition is not specified, only the first occurrence is handled and later
// occurrences are ignored.
func TestRepeatedNonRepeatableIEKeepsFirst(t *testing.T) {
	schema := loadFramingFixture(t)
	wire := mustHex(t, "7c01910501ab0002cdef2a01112a0122")
	decoded, err := schema.Decode(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("decode repeated non-repeatable IE: %v", err)
	}
	if got := messageField(subMessageField(decoded.Message.ProtoReflect(), "optional_ie"), "value").Uint(); got != 0x11 {
		t.Fatalf("first optional IE value = 0x%X, want 0x11", got)
	}
	encoded, err := schema.Encode(decoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("encode message after ignoring repeated IE: %v", err)
	}
	if want := mustHex(t, "7c01910501ab0002cdef2a0111"); !bytes.Equal(encoded, want) {
		t.Fatalf("encoded repeated IE message = %x, want %x", encoded, want)
	}
}

// TestMandatoryVMessageFields covers message-typed V fields after the selector,
// including two half-octet message values sharing one octet and one full-octet
// message value that follows it.
func TestMandatoryVMessageFields(t *testing.T) {
	schema := loadFramingFixture(t)
	mt, ok := schema.MessageByFullName("nascodec.test.framing.v1.MandatoryVMessage")
	if !ok {
		t.Fatal("MandatoryVMessage is not indexed")
	}
	if !mt.Dispatchable || mt.Selector == nil || mt.SelectorOffset != 2 {
		t.Fatalf("MandatoryVMessage dispatch metadata = %v/%v/%d, want true/set/2",
			mt.Dispatchable, mt.Selector, mt.SelectorOffset)
	}
	if len(mt.Header) != 4 || len(mt.Mandatory) != 3 || len(mt.Optional) != 0 {
		t.Fatalf("parts = header:%d mandatory:%d optional:%d, want 4/3/0",
			len(mt.Header), len(mt.Mandatory), len(mt.Optional))
	}

	wire := mustHex(t, "7c0193a55a")
	decoded, err := schema.Decode(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("decode mandatory V message: %v", err)
	}
	msg := decoded.Message.ProtoReflect()
	high := subMessageField(msg, "high_half")
	if got := messageField(high, "identifier").Uint(); got != 2 {
		t.Errorf("high_half.identifier = %d, want 2", got)
	}
	if !messageField(high, "flag").Bool() {
		t.Error("high_half.flag = false, want true")
	}
	low := subMessageField(msg, "low_half")
	if got := messageField(low, "identifier").Uint(); got != 5 {
		t.Errorf("low_half.identifier = %d, want 5", got)
	}
	if messageField(low, "flag").Bool() {
		t.Error("low_half.flag = true, want false")
	}
	if got := messageField(subMessageField(msg, "full_value"), "value").Uint(); got != 0x5A {
		t.Errorf("full_value.value = 0x%X, want 0x5A", got)
	}
	encoded, err := schema.Encode(decoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("encode mandatory V message: %v", err)
	}
	if !bytes.Equal(encoded, wire) {
		t.Fatalf("mandatory V round trip = %x, want %x", encoded, wire)
	}
}

// TestSharedHalfOctetHeader verifies lower/upper half-octet packing, the
// selector position after the half-octet octet, and the spare-value metadata
// check without any field-name heuristic.
func TestSharedHalfOctetHeader(t *testing.T) {
	schema := loadFramingFixture(t)

	// The low nibble carries security_header_type=1, the high nibble spare=0.
	// Octet 4 carries ng_ksi=15 in its low nibble and spare_2=0 in its high
	// nibble.
	wire := mustHex(t, "7c01910f01ab0002cdef2a0111")
	decoded, err := schema.Decode(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("decode shared-half header: %v", err)
	}
	msg := decoded.Message.ProtoReflect()
	if got := messageField(msg, "security_header_type").Enum(); got != 1 {
		t.Errorf("security_header_type = %d, want 1", got)
	}
	if got := messageField(msg, "spare_half_octet").Uint(); got != 0 {
		t.Errorf("spare_half_octet = %d, want 0", got)
	}
	if got := messageField(msg, "ng_ksi").Uint(); got != 15 {
		t.Errorf("ng_ksi = %d, want 15", got)
	}
	if got := messageField(msg, "spare_half_octet_2").Uint(); got != 0 {
		t.Errorf("spare_half_octet_2 = %d, want 0", got)
	}
	if decoded.MessageType.SelectorOffset != 2 {
		t.Errorf("selector offset = %d, want 2", decoded.MessageType.SelectorOffset)
	}
	encoded, err := schema.Encode(decoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("encode shared-half header: %v", err)
	}
	if !bytes.Equal(encoded, wire) {
		t.Fatalf("shared-half round trip = %x, want %x", encoded, wire)
	}

	// A schema may declare the high half first in encoding order; positions
	// come from bit coordinates, not from declaration order.
	highFirst := mustHex(t, "7ca592")
	decoded, err = schema.Decode(highFirst, DecodeOptions{})
	if err != nil {
		t.Fatalf("decode high-first halves: %v", err)
	}
	msg = decoded.Message.ProtoReflect()
	if got := messageField(msg, "high_half").Uint(); got != 0xA {
		t.Errorf("high_half = 0x%X, want 0xA", got)
	}
	if got := messageField(msg, "low_half").Uint(); got != 5 {
		t.Errorf("low_half = %d, want 5", got)
	}
	if decoded.MessageType.SelectorOffset != 2 {
		t.Errorf("high-first selector offset = %d, want 2", decoded.MessageType.SelectorOffset)
	}
	encoded, err = schema.Encode(decoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("encode high-first halves: %v", err)
	}
	if !bytes.Equal(encoded, highFirst) {
		t.Fatalf("high-first round trip = %x, want %x", encoded, highFirst)
	}
}

// TestHalfOctetInvalidValues verifies metadata-driven range checks for shared
// half fields, including a declared fixed-zero spare half. The check uses the
// field's own value_min/value_max metadata, not its name.
func TestHalfOctetInvalidValues(t *testing.T) {
	schema := loadFramingFixture(t)
	cases := []struct {
		name string
		wire string
		want ErrorCode
	}{
		{"nonzero spare high nibble in octet 2", "7c11910501ab0002cdef", ErrValueRange},
		{"nonzero spare high nibble in octet 4", "7c01911501ab0002cdef", ErrValueRange},
		{"security header above its declared range", "7c02910501ab0002cdef", ErrValueRange},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := schema.Decode(mustHex(t, tc.wire), DecodeOptions{})
			if !IsCode(err, tc.want) {
				t.Fatalf("decode = %v, want %v", err, tc.want)
			}
		})
	}

	// Encode rejects the same invalid spare value instead of writing it.
	valid := mustHex(t, "7c01910501ab0002cdef2a0111")
	decoded, err := schema.Decode(valid, DecodeOptions{})
	if err != nil {
		t.Fatalf("decode valid header: %v", err)
	}
	spare := decoded.Message.ProtoReflect().Descriptor().Fields().ByName("spare_half_octet")
	decoded.Message.ProtoReflect().Set(spare, protoreflect.ValueOfUint32(1))
	if _, err := schema.Encode(decoded.Message, EncodeOptions{}); !IsCode(err, ErrValueRange) {
		t.Fatalf("encode invalid spare = %v, want ErrValueRange", err)
	}
}

// TestSecurityWrapperIsNotDispatchable verifies that the wrapper descriptor is
// loaded and modeled but receives no invented message type and is not added to
// the EPD dispatch group.
func TestSecurityWrapperIsNotDispatchable(t *testing.T) {
	schema := loadFramingFixture(t)
	wrapper, ok := schema.MessageByFullName("nascodec.test.framing.v1.SecurityWrapperMessage")
	if !ok {
		t.Fatal("wrapper message is not indexed")
	}
	if wrapper.Dispatchable {
		t.Error("wrapper must not be dispatchable")
	}
	if wrapper.Selector != nil {
		t.Error("wrapper must not have a fabricated message-type selector")
	}
	if wrapper.Meta.MessageTypeCode != 0 {
		t.Errorf("wrapper message type code = 0x%X, want 0", wrapper.Meta.MessageTypeCode)
	}
	if len(wrapper.Mandatory) != 0 || len(wrapper.Optional) != 0 {
		t.Errorf("wrapper parts = mandatory:%d optional:%d, want 0/0", len(wrapper.Mandatory), len(wrapper.Optional))
	}
	if len(wrapper.Header) != 6 {
		t.Errorf("wrapper header fields = %d, want 6", len(wrapper.Header))
	}

	group, ok := schema.epdGroups[0x7C]
	if !ok {
		t.Fatal("EPD 0x7C dispatch group is missing")
	}
	if got := len(group.messages); got != 3 {
		t.Fatalf("EPD 0x7C dispatchable messages = %d, want 3", got)
	}
	if _, exists := group.messages[0]; exists {
		t.Fatal("wrapper was assigned a fabricated message type 0")
	}
	if group.messages[0x91] == nil || group.messages[0x92] == nil || group.messages[0x93] == nil {
		t.Error("normal synthetic messages are missing from the dispatch group")
	}

	// The wrapper's structured header can still be encoded as fields. No MAC
	// computation, integrity check, ciphering or other security processing is
	// performed; the bytes are carried verbatim.
	msg := dynamicpb.NewMessage(wrapper.Desc)
	fields := wrapper.Desc.Fields()
	msg.Set(fields.ByName("extended_protocol_discriminator"), protoreflect.ValueOfEnum(0x7C))
	msg.Set(fields.ByName("security_header_type"), protoreflect.ValueOfEnum(1))
	msg.Set(fields.ByName("spare_half_octet"), protoreflect.ValueOfUint32(0))
	msg.Set(fields.ByName("message_authentication_code"), protoreflect.ValueOfBytes([]byte{1, 2, 3, 4}))
	msg.Set(fields.ByName("sequence_number"), protoreflect.ValueOfUint32(7))
	msg.Set(fields.ByName("plain_payload"), protoreflect.ValueOfBytes([]byte{0xAA, 0xBB}))
	encoded, err := schema.Encode(msg, EncodeOptions{})
	if err != nil {
		t.Fatalf("encode wrapper fields: %v", err)
	}
	want := mustHex(t, "7c010102030407aabb")
	if !bytes.Equal(encoded, want) {
		t.Fatalf("wrapper encoding = %x, want %x", encoded, want)
	}
}

// TestFullDescriptorLoadFromEnvironment is the full-schema acceptance check.
// The CA full DescriptorSet is not copied into this repository; set
// NAS_CODEC_FULL_DESCRIPTOR to its path to run this test.
func TestFullDescriptorLoadFromEnvironment(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	if got := schema.SchemaVersion(); got != "2.4.0" {
		t.Errorf("schema version = %q, want 2.4.0", got)
	}
	if got := schema.RulesRegistryVersion(); got != 8 {
		t.Errorf("registry version = %d, want 8", got)
	}
	if got := len(schema.Rules()); got != 833 {
		t.Errorf("rules = %d, want 833", got)
	}
	if got := len(schema.Messages()); got != 58 {
		t.Errorf("messages = %d, want 58", got)
	}
	dispatchable, wrappers, header, headerDispatchable, mandatory, mandatoryLength := 0, 0, 0, 0, 0, 0
	optional, conditional, decoderOnly := 0, 0, 0
	selectorOffsets := map[int]int{}
	for _, mt := range schema.Messages() {
		if mt.Dispatchable {
			dispatchable++
			headerDispatchable += len(mt.Header)
			selectorOffsets[mt.SelectorOffset]++
		} else {
			wrappers++
			if mt.Selector != nil {
				t.Errorf("non-dispatchable message %s has a selector", mt.Desc.FullName())
			}
		}
		optional += len(mt.Optional)
		conditional += len(mt.Conditional)
		mandatory += len(mt.Mandatory)
		header += len(mt.Header)
		for _, f := range mt.Mandatory {
			if f.Meta.Format == ieFormatLV || f.Meta.Format == ieFormatLVE {
				mandatoryLength++
			}
		}
		for _, f := range mt.Fields {
			if f.Meta.DecoderOnly {
				decoderOnly++
				continue
			}
			// Presence, not the presence of an IEI, must decide the wire
			// role. The formal schema has no mandatory IEI and no optional
			// non-IEI field; such declarations would fail Load in any case.
			if f.Meta.IEI != nil && f.Meta.Presence == presenceMandatory {
				t.Errorf("message %s field %s declares a mandatory IEI", mt.Desc.FullName(), f.Desc.Name())
			}
			if f.Meta.IEI == nil && f.Meta.Presence != presenceMandatory {
				t.Errorf("message %s field %s has no IEI but is not mandatory", mt.Desc.FullName(), f.Desc.Name())
			}
		}
	}
	if dispatchable != 57 || wrappers != 1 {
		t.Errorf("dispatchable/non-dispatchable = %d/%d, want 57/1", dispatchable, wrappers)
	}
	if header != 233 || headerDispatchable != 228 {
		t.Errorf("header fields = %d (%d dispatchable), want 233 (228 dispatchable)", header, headerDispatchable)
	}
	if mandatory != 71 || mandatoryLength != 26 {
		t.Errorf("mandatory imperative fields = %d (%d LV/LV-E), want 71 (26 LV/LV-E)", mandatory, mandatoryLength)
	}
	if optional != 362 || conditional != 3 || decoderOnly != 1 {
		t.Errorf("IE classification optional/conditional/decoder-only = %d/%d/%d, want 362/3/1", optional, conditional, decoderOnly)
	}
	if selectorOffsets[2] != 37 || selectorOffsets[3] != 20 || len(selectorOffsets) != 2 {
		t.Errorf("message-type selector offsets = %v, want octet 2:37 and octet 3:20", selectorOffsets)
	}
	authRequest, ok := schema.MessageByFullName("ca.protocol.nas.v1.AuthenticationRequest")
	if !ok {
		t.Fatal("AuthenticationRequest is missing")
	}
	if authRequest.SelectorOffset != 2 || len(authRequest.Header) != 4 || len(authRequest.Mandatory) != 3 {
		t.Errorf("AuthenticationRequest selector/header/mandatory = %d/%d/%d, want 2/4/3",
			authRequest.SelectorOffset, len(authRequest.Header), len(authRequest.Mandatory))
	}
	// D-02 evidence: top-level bit coordinates are relative to the NAS message
	// start. AuthenticationRequest's SHT is in message octet 2 and the
	// mandatory ng_ksi is in message octet 4, after the three-octet header.
	for _, tc := range []struct {
		name  string
		octet uint32
		msb   uint32
		width uint32
	}{
		{"security_header_type", 2, 4, 4},
		{"ng_ksi", 4, 4, 4},
	} {
		f := authRequest.FieldByName[protoreflect.Name(tc.name)]
		if f == nil || f.Meta.BitOctet == nil || f.Meta.BitMSB == nil || f.Meta.BitWidth == nil {
			t.Errorf("AuthenticationRequest.%s has no bit coordinates", tc.name)
			continue
		}
		if *f.Meta.BitOctet != tc.octet || *f.Meta.BitMSB != tc.msb || *f.Meta.BitWidth != tc.width {
			t.Errorf("AuthenticationRequest.%s bit coordinates = (%d,%d,%d), want (%d,%d,%d)",
				tc.name, *f.Meta.BitOctet, *f.Meta.BitMSB, *f.Meta.BitWidth, tc.octet, tc.msb, tc.width)
		}
	}
	// D-02 evidence: IE value-structure coordinates are relative to the IE
	// value part start. NasKeySetIdentifier declares its identifier in value
	// octet 1, bits 3..1, and its TSC flag in bit 4.
	valueFields := schema.fieldsByMessage[protoreflect.FullName("ca.protocol.nas.v1.NasKeySetIdentifier")]
	if len(valueFields) != 2 {
		t.Fatalf("NasKeySetIdentifier value fields = %d, want 2", len(valueFields))
	}
	for _, tc := range []struct {
		name  string
		octet uint32
		msb   uint32
		width uint32
	}{
		{"nas_key_set_identifier", 1, 3, 3},
		{"tsc", 1, 4, 1},
	} {
		var found *Field
		for _, f := range valueFields {
			if f.Desc.Name() == protoreflect.Name(tc.name) {
				found = f
				break
			}
		}
		if found == nil || found.Meta.BitOctet == nil || found.Meta.BitMSB == nil || found.Meta.BitWidth == nil {
			t.Errorf("NasKeySetIdentifier.%s has no bit coordinates", tc.name)
			continue
		}
		if *found.Meta.BitOctet != tc.octet || *found.Meta.BitMSB != tc.msb || *found.Meta.BitWidth != tc.width {
			t.Errorf("NasKeySetIdentifier.%s bit coordinates = (%d,%d,%d), want (%d,%d,%d)",
				tc.name, *found.Meta.BitOctet, *found.Meta.BitMSB, *found.Meta.BitWidth, tc.octet, tc.msb, tc.width)
		}
	}
	estAccept, ok := schema.MessageByFullName("ca.protocol.nas.v1.PduSessionEstablishmentAccept")
	if !ok {
		t.Fatal("PduSessionEstablishmentAccept is missing")
	}
	if estAccept.SelectorOffset != 3 || len(estAccept.Header) != 4 || len(estAccept.Mandatory) != 4 {
		t.Errorf("PduSessionEstablishmentAccept selector/header/mandatory = %d/%d/%d, want 3/4/4",
			estAccept.SelectorOffset, len(estAccept.Header), len(estAccept.Mandatory))
	}
}

// TestFullDescriptorAuthenticationRequestSpotCheck is a deliberately narrow
// check that the mandatory V block works through the real full descriptor. It
// is not a full NAS Decode/Encode pass; the vector is specification-derived.
func TestFullDescriptorAuthenticationRequestSpotCheck(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	// octet 4 is the mandatory V octet: ng_ksi low nibble 0x0B and spare high
	// nibble 0x0. ng_ksi therefore carries identifier 3 and tsc=true.
	wire := mustHex(t, "7e00560b020102")
	// The request carries no authentication parameters and no EAP message, so
	// the caller declares both external preconditions false.
	context := map[string]bool{
		"procedure_is_5g_aka_authentication":            false,
		"procedure_is_eap_based_primary_authentication": false,
	}
	decoded, err := schema.Decode(wire, DecodeOptions{Context: context})
	if err != nil {
		t.Fatalf("spot-check AuthenticationRequest decode: %v", err)
	}
	if got := decoded.MessageType.Meta.MessageTypeCode; got != 0x56 {
		t.Errorf("message type = 0x%X, want 0x56", got)
	}
	if got := messageField(decoded.Message.ProtoReflect(), "message_type").Enum(); got != 0x56 {
		t.Errorf("message_type field = 0x%X, want 0x56", got)
	}
	ngKsi := subMessageField(decoded.Message.ProtoReflect(), "ng_ksi")
	if got := messageField(ngKsi, "nas_key_set_identifier").Uint(); got != 3 {
		t.Errorf("ng_ksi.nas_key_set_identifier = %d, want 3", got)
	}
	if !messageField(ngKsi, "tsc").Bool() {
		t.Error("ng_ksi.tsc = false, want true")
	}
	if got := messageField(decoded.Message.ProtoReflect(), "spare_half_octet_2").Uint(); got != 0 {
		t.Errorf("spare_half_octet_2 = %d, want 0", got)
	}
	abba := subMessageField(decoded.Message.ProtoReflect(), "abba")
	if got := messageField(abba, "value").Bytes(); !bytes.Equal(got, []byte{1, 2}) {
		t.Errorf("abba.value = %x, want 0102", got)
	}
	encoded, err := schema.Encode(decoded.Message, EncodeOptions{Context: context})
	if err != nil {
		t.Fatalf("spot-check AuthenticationRequest encode: %v", err)
	}
	if !bytes.Equal(encoded, wire) {
		t.Errorf("spot-check round trip = %x, want %x", encoded, wire)
	}
}

func loadExternalFullDescriptor(t *testing.T) *Schema {
	t.Helper()
	path := os.Getenv("NAS_CODEC_FULL_DESCRIPTOR")
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read full descriptor: %v", err)
	}
	schema, err := Load(data)
	if err != nil {
		t.Fatalf("default Load of the full descriptor: %v", err)
	}
	return schema
}

func TestRejectSemanticOnlyWireRules(t *testing.T) {
	for _, tc := range []struct {
		name   string
		path   string
		source string
		id     string
	}{
		{"wrong kind", framingDescriptorSetPath, framingSchemaFile, "R-FRAMING-LENGTH-WIDTH"},
		{"nested block", phase2d2bFixtureDescriptorPath, "phase2d2b.proto", "R-P2D2B-NESTED-INNER"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := os.ReadFile(tc.path)
			if err != nil {
				t.Fatal(err)
			}
			base, err := Load(data)
			if err != nil {
				t.Fatal(err)
			}
			raw := mutateDescriptorFileOption(t, base, data, tc.source, func(meta protoreflect.Message) {
				rules := meta.Get(meta.Descriptor().Fields().ByName("rules")).List()
				for i := 0; i < rules.Len(); i++ {
					r := rules.Get(i).Message()
					fields := r.Descriptor().Fields()
					if r.Get(fields.ByName("id")).String() == tc.id {
						r.Set(fields.ByName("readiness"), protoreflect.ValueOfEnum(protoreflect.EnumNumber(readinessSemanticOnly)))
						return
					}
				}
				t.Fatalf("missing fixture rule %s", tc.id)
			})
			if _, err := Load(raw); !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), tc.id) {
				t.Fatalf("expected invalid descriptor identifying %s, got %v", tc.id, err)
			}
		})
	}
}
