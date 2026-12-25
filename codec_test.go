package nascodec

import (
	"bytes"
	"encoding/hex"
	"os"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// fixtureDescriptorSetPath is the committed descriptor set generated from
// testdata/schema/example.proto by scripts/gen-test-fixture.sh.
const fixtureDescriptorSetPath = "testdata/schema/example.descriptor.pb"

// loadFixture loads the committed synthetic descriptor set.
func loadFixture(t *testing.T) *Schema {
	t.Helper()
	data, err := os.ReadFile(fixtureDescriptorSetPath)
	if err != nil {
		t.Fatalf("cannot read fixture descriptor set: %v", err)
	}
	schema, err := Load(data)
	if err != nil {
		t.Fatalf("cannot load fixture descriptor set: %v", err)
	}
	return schema
}

// fixtureBytes returns the raw committed descriptor set.
func fixtureBytes(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(fixtureDescriptorSetPath)
	if err != nil {
		t.Fatalf("cannot read fixture descriptor set: %v", err)
	}
	return data
}

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	data, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("invalid hex %q: %v", s, err)
	}
	return data
}

// messageField returns the value of a field by name through ProtoBuf reflection.
func messageField(m protoreflect.Message, name string) protoreflect.Value {
	fd := m.Descriptor().Fields().ByName(protoreflect.Name(name))
	if fd == nil {
		return protoreflect.Value{}
	}
	return m.Get(fd)
}

func subMessageField(m protoreflect.Message, name string) protoreflect.Message {
	return messageField(m, name).Message()
}

func repeatedField(m protoreflect.Message, name string) protoreflect.List {
	return messageField(m, name).List()
}

func oneofMember(m protoreflect.Message, oneofName string) protoreflect.FieldDescriptor {
	oneof := m.Descriptor().Oneofs().ByName(protoreflect.Name(oneofName))
	return m.WhichOneof(oneof)
}

func cloneEmpty(m proto.Message) proto.Message {
	return m.ProtoReflect().New().Interface()
}

// alphaFullWire is the canonical encoding of the Alpha message with nine
// information elements present. Every octet was assembled by hand from the
// synthetic layout declared in testdata/schema/example.proto; it is not produced
// by the engine.
const alphaFullWire = "7e0601e1" +
	"2102ac2a" + // alpha_info: mode 0xA, flag 1, level 2, spare 0, payload 0x2A
	"2207" + // alpha_tv: code 7
	"5a" + // alpha_half: type 1 IEI 0x5, value 0xA
	"230003112233" + // alpha_blob: TLV-E, three opaque octets
	"24050211232456" + // alpha_items: count 2, (1,0x123), (2,0x456)
	"25031001ab" + // alpha_variant: kind 1, length 1, number payload 0xAB
	"260105" + // alpha_alt: code 5
	"2a0101" + // alpha_feature: enabled 1
	"2b0105" // alpha_compound: code 5 (its condition is true whenever feature is requested)

const alphaFullContextKey = "sample_feature_requested"

var alphaFullContext = map[string]bool{alphaFullContextKey: true}

// alphaNoFeatureContext makes both AlphaMessage context conditions false:
// alpha_feature is not requested, and alpha_compound (requested OR NOT forced)
// is false only when the feature is not requested and it is forced.
var alphaNoFeatureContext = map[string]bool{alphaFullContextKey: false, "sample_feature_forced": true}

// TestLoadIndexesFixtureSchema verifies descriptor loading, message indexing and
// metadata derivation.
func TestLoadIndexesFixtureSchema(t *testing.T) {
	schema := loadFixture(t)
	if got := schema.SchemaVersion(); got != "1.0.0" {
		t.Errorf("schema version = %q, want 1.0.0", got)
	}
	if got := schema.RulesRegistryVersion(); got != ContractRulesRegistryVersion {
		t.Errorf("rule registry version = %d, want %d", got, ContractRulesRegistryVersion)
	}
	if got := schema.Specification(); got == "" {
		t.Error("schema declares no specification string")
	}
	if got := len(schema.Messages()); got != 3 {
		t.Fatalf("indexed NAS messages = %d, want 3", got)
	}

	alpha, ok := schema.MessageByFullName("nascodec.test.v1.AlphaMessage")
	if !ok {
		t.Fatal("AlphaMessage is not indexed")
	}
	if alpha.Meta.MessageTypeCode != 0xE1 || alpha.Meta.ExtendedProtocolDiscriminator != 0x7E {
		t.Errorf("Alpha EPD/MT = 0x%X/0x%X, want 0x7E/0xE1", alpha.Meta.ExtendedProtocolDiscriminator, alpha.Meta.MessageTypeCode)
	}
	if len(alpha.Header) != 4 {
		t.Errorf("mandatory header fields = %d, want 4", len(alpha.Header))
	}
	if len(alpha.Optional) != 11 {
		t.Errorf("optional information elements = %d, want 11", len(alpha.Optional))
	}
	if alpha.Selector == nil || alpha.Selector.Desc.Name() != "message_type" {
		t.Error("message-type selector was not derived from descriptor metadata")
	}
	if beta, ok := schema.MessageByFullName("nascodec.test.v1.BetaMessage"); !ok {
		t.Error("BetaMessage is not indexed")
	} else if beta.Meta.MessageTypeCode != 0xE2 {
		t.Errorf("Beta message type = 0x%X, want 0xE2", beta.Meta.MessageTypeCode)
	}
	if _, ok := schema.Rule("R-ALPHA-ITEM-LAYOUT"); !ok {
		t.Error("declared rule is not in the registry")
	}
	if _, ok := schema.Rule("R-ALPHA-FORWARD-LAYOUT"); !ok {
		t.Error("INCOMPLETE rule is not in the registry")
	}
}

// TestDecodeAlphaFull verifies every supported IE framing and value layout.
func TestDecodeAlphaFull(t *testing.T) {
	schema := loadFixture(t)
	decoded, err := schema.Decode(mustHex(t, alphaFullWire), DecodeOptions{Context: alphaFullContext})
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	msg := decoded.Message.ProtoReflect()

	if got := messageField(msg, "extended_protocol_discriminator").Enum(); got != 0x7E {
		t.Errorf("EPD = 0x%X, want 0x7E", got)
	}
	if got := messageField(msg, "session_identity").Uint(); got != 6 {
		t.Errorf("session identity = %d, want 6", got)
	}
	if got := messageField(msg, "procedure_transaction_identity").Uint(); got != 1 {
		t.Errorf("procedure transaction identity = %d, want 1", got)
	}
	if got := messageField(msg, "message_type").Enum(); got != 0xE1 {
		t.Errorf("message type = 0x%X, want 0xE1", got)
	}

	info := subMessageField(msg, "alpha_info")
	if got := messageField(info, "mode").Uint(); got != 0xA {
		t.Errorf("alpha_info.mode = 0x%X, want 0xA", got)
	}
	if !messageField(info, "flag").Bool() {
		t.Error("alpha_info.flag = false, want true")
	}
	if got := messageField(info, "level").Uint(); got != 2 {
		t.Errorf("alpha_info.level = %d, want 2", got)
	}
	if got := messageField(info, "payload").Uint(); got != 0x2A {
		t.Errorf("alpha_info.payload = 0x%X, want 0x2A", got)
	}
	if got := messageField(subMessageField(msg, "alpha_tv"), "code").Uint(); got != 7 {
		t.Errorf("alpha_tv.code = %d, want 7", got)
	}
	if got := messageField(subMessageField(msg, "alpha_half"), "half").Uint(); got != 0xA {
		t.Errorf("alpha_half.half = 0x%X, want 0xA", got)
	}
	if got := subMessageField(msg, "alpha_blob").Get(subMessageField(msg, "alpha_blob").Descriptor().Fields().ByName("blob")).Bytes(); !bytes.Equal(got, []byte{0x11, 0x22, 0x33}) {
		t.Errorf("alpha_blob.blob = %x, want 112233", got)
	}

	items := subMessageField(msg, "alpha_items")
	if got := messageField(items, "count").Uint(); got != 2 {
		t.Errorf("alpha_items.count = %d, want 2", got)
	}
	elements := repeatedField(items, "items")
	if elements.Len() != 2 {
		t.Fatalf("alpha_items elements = %d, want 2", elements.Len())
	}
	wantItems := []struct{ kind, level uint64 }{{1, 0x123}, {2, 0x456}}
	for i, want := range wantItems {
		item := elements.Get(i).Message()
		if got := messageField(item, "item_type").Uint(); got != want.kind {
			t.Errorf("item %d type = %d, want %d", i, got, want.kind)
		}
		if got := messageField(item, "item_level").Uint(); got != want.level {
			t.Errorf("item %d level = 0x%X, want 0x%X", i, got, want.level)
		}
	}

	variant := subMessageField(msg, "alpha_variant")
	if got := messageField(variant, "variant_kind").Uint(); got != 1 {
		t.Errorf("variant kind = %d, want 1", got)
	}
	if got := messageField(variant, "variant_length").Uint(); got != 1 {
		t.Errorf("variant length = %d, want 1", got)
	}
	member := oneofMember(variant, "variant_payload")
	if member == nil || member.Name() != "number_payload" {
		t.Fatalf("selected oneof member = %v, want number_payload", member)
	}
	if got := messageField(subMessageField(variant, "number_payload"), "number").Uint(); got != 0xAB {
		t.Errorf("number payload = 0x%X, want 0xAB", got)
	}
	if got := messageField(subMessageField(msg, "alpha_alt"), "code").Uint(); got != 5 {
		t.Errorf("alpha_alt.code = %d, want 5", got)
	}
	if got := messageField(subMessageField(msg, "alpha_feature"), "enabled").Uint(); got != 1 {
		t.Errorf("alpha_feature.enabled = %d, want 1", got)
	}
	if got := messageField(subMessageField(msg, "alpha_compound"), "code").Uint(); got != 5 {
		t.Errorf("alpha_compound.code = %d, want 5", got)
	}
}

// TestDecodeEncodeRoundTrip proves the NAS wire closed loop: the encoder emits
// the canonical order declared by the schema, so the re-encoded bytes are
// byte-for-byte equal.
func TestDecodeEncodeRoundTrip(t *testing.T) {
	schema := loadFixture(t)
	wire := mustHex(t, alphaFullWire)
	decoded, err := schema.Decode(wire, DecodeOptions{Context: alphaFullContext})
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	encoded, err := schema.Encode(decoded.Message, EncodeOptions{Context: alphaFullContext})
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if !bytes.Equal(encoded, wire) {
		t.Fatalf("wire round trip mismatch:\n got %x\nwant %x", encoded, wire)
	}
}

// TestProtoBufExchange exercises NAS binary -> decode -> ProtoBuf binary ->
// parse -> encode -> NAS binary. ProtoBuf serialization is deliberately kept
// distinct from NAS wire encoding.
func TestProtoBufExchange(t *testing.T) {
	schema := loadFixture(t)
	wire := mustHex(t, alphaFullWire)
	decoded, err := schema.Decode(wire, DecodeOptions{Context: alphaFullContext})
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	protoBytes, err := proto.Marshal(decoded.Message)
	if err != nil {
		t.Fatalf("proto marshal: %v", err)
	}
	if bytes.Equal(protoBytes, wire) {
		t.Fatal("ProtoBuf serialization must not equal NAS wire encoding")
	}
	parsed := cloneEmpty(decoded.Message)
	if err := proto.Unmarshal(protoBytes, parsed); err != nil {
		t.Fatalf("proto unmarshal: %v", err)
	}
	if !proto.Equal(decoded.Message, parsed) {
		t.Fatal("ProtoBuf exchange round trip is not semantically equal")
	}
	encoded, err := schema.Encode(parsed, EncodeOptions{Context: alphaFullContext})
	if err != nil {
		t.Fatalf("encode after ProtoBuf exchange: %v", err)
	}
	if !bytes.Equal(encoded, wire) {
		t.Fatalf("NAS wire differs after ProtoBuf exchange:\n got %x\nwant %x", encoded, wire)
	}
	if got, want := proto.Size(parsed), len(protoBytes); got != want {
		t.Errorf("ProtoBuf re-serialization size = %d, want %d", got, want)
	}
}

// TestDecodeBetaMessage proves a second message in the same descriptor set is
// served by the same generic engine.
func TestDecodeBetaMessage(t *testing.T) {
	schema := loadFixture(t)
	wire := mustHex(t, "7e0601e2310109")
	decoded, err := schema.Decode(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got := decoded.MessageType.Meta.Name; got != "SAMPLE BETA REQUEST" {
		t.Errorf("message name = %q", got)
	}
	if got := messageField(decoded.Message.ProtoReflect(), "message_type").Enum(); got != 0xE2 {
		t.Errorf("message type = 0x%X, want 0xE2", got)
	}
	if got := messageField(subMessageField(decoded.Message.ProtoReflect(), "beta_info"), "code").Uint(); got != 9 {
		t.Errorf("beta_info.code = %d, want 9", got)
	}
	encoded, err := schema.Encode(decoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if !bytes.Equal(encoded, wire) {
		t.Fatalf("Beta round trip mismatch: got %x want %x", encoded, wire)
	}
}

// TestDecodeVariantBlobMember covers the second oneof member selected by the
// same sibling discriminator: an opaque payload framed by the derived length.
func TestDecodeVariantBlobMember(t *testing.T) {
	schema := loadFixture(t)
	wire := mustHex(t, "7e0601e1250420026869")
	decoded, err := schema.Decode(wire, DecodeOptions{Context: alphaNoFeatureContext})
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	variant := subMessageField(decoded.Message.ProtoReflect(), "alpha_variant")
	if got := messageField(variant, "variant_kind").Uint(); got != 2 {
		t.Errorf("variant kind = %d, want 2", got)
	}
	if got := messageField(variant, "variant_length").Uint(); got != 2 {
		t.Errorf("variant length = %d, want 2", got)
	}
	member := oneofMember(variant, "variant_payload")
	if member == nil || member.Name() != "blob_payload" {
		t.Fatalf("selected oneof member = %v, want blob_payload", member)
	}
	blob := subMessageField(variant, "blob_payload")
	got := blob.Get(blob.Descriptor().Fields().ByName("blob")).Bytes()
	if !bytes.Equal(got, []byte{0x68, 0x69}) {
		t.Errorf("blob payload = %x, want 6869", got)
	}
	encoded, err := schema.Encode(decoded.Message, EncodeOptions{Context: alphaNoFeatureContext})
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if !bytes.Equal(encoded, wire) {
		t.Fatalf("variant blob round trip mismatch: got %x want %x", encoded, wire)
	}
}

// TestDecodeNegative verifies that malformed and unsupported wire input fails
// with the documented error code instead of being silently skipped.
func TestDecodeNegative(t *testing.T) {
	schema := loadFixture(t)
	cases := []struct {
		name string
		wire string
		want ErrorCode
	}{
		{"unknown EPD", "7f0601e1", ErrUnknownEPD},
		{"unknown message type", "7e0601e9", ErrUnknownMessageType},
		{"truncated header", "7e06", ErrTruncated},
		{"truncated TLV value", "7e0601e12105ac", ErrTruncated},
		{"value wider than declared bounds", "7e0601e12103ac2a00", ErrInvalidLength},
		{"spare bit not zero", "7e0601e12102ad2a", ErrFixedBits},
		{"value above declared maximum", "7e0601e12102acff", ErrValueRange},
		{"trailing octets in IE value", "7e0601e125041001ab00", ErrTrailingOctets},
		{"direction-forbidden IE", "7e0601e2320100", ErrConditionViolation},
		{"unknown oneof discriminator", "7e0601e12503300100", ErrOneofSelection},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := schema.Decode(mustHex(t, tc.wire), DecodeOptions{})
			if err == nil {
				t.Fatal("decode unexpectedly succeeded")
			}
			if !IsCode(err, tc.want) {
				t.Fatalf("decode error = %v (code %s), want %s", err, CodeOf(err), tc.want)
			}
		})
	}

	t.Run("unknown non-comprehension IEI is skipped", func(t *testing.T) {
		decoded, err := schema.Decode(mustHex(t, "7e0601e13f00"), DecodeOptions{})
		if err != nil {
			t.Fatalf("decode unknown non-comprehension IEI: %v", err)
		}
		if got := string(decoded.MessageType.Desc.FullName()); got != "ca.protocol.nas.v1.AlphaMessage" {
			t.Fatalf("decoded message = %s, want AlphaMessage", got)
		}
	})

	t.Run("duplicate non-repeatable TV IE keeps first occurrence", func(t *testing.T) {
		decoded, err := schema.Decode(mustHex(t, "7e0601e122072207"), DecodeOptions{})
		if err != nil {
			t.Fatalf("decode repeated TV IE: %v", err)
		}
		value := subMessageField(decoded.Message.ProtoReflect(), "alpha_tv")
		if got := messageField(value, "code").Uint(); got != 7 {
			t.Fatalf("alpha_tv.code = %d, want first occurrence value 7", got)
		}
	})
}

// TestDecodeFailsClosedForUnsupportedMetadata verifies two fail-closed paths:
// an INCOMPLETE rule and a referenced rule kind the engine does not implement.
// Alternate IEI acceptance is covered by the Round 5 alternate-IEI tests.
func TestDecodeFailsClosedForUnsupportedMetadata(t *testing.T) {
	schema := loadFixture(t)

	_, err := schema.Decode(mustHex(t, "7e0601e1280100"), DecodeOptions{})
	if !IsCode(err, ErrIncompleteRule) {
		t.Fatalf("INCOMPLETE rule = %v, want ErrIncompleteRule", err)
	}
	if e, ok := err.(*Error); !ok || e.RuleID != "R-ALPHA-FORWARD-LAYOUT" {
		t.Errorf("INCOMPLETE rule error does not name the rule id: %v", err)
	}

	_, err = schema.Decode(mustHex(t, "7e0601e1290100"), DecodeOptions{})
	if !IsCode(err, ErrUnsupportedRule) {
		t.Fatalf("unimplemented rule kind = %v, want ErrUnsupportedRule", err)
	}
}

// TestContextDecisionIsNotCodecPresenceState verifies that a complete IEI
// message does not need a caller's prior-procedure/business decision just to
// preserve the actual field presence found on the wire.
func TestContextDecisionIsNotCodecPresenceState(t *testing.T) {
	schema := loadFixture(t)
	wire := mustHex(t, alphaFullWire)
	for name, context := range map[string]map[string]bool{
		"missing": nil,
		"false":   {alphaFullContextKey: false},
		"true":    alphaFullContext,
	} {
		t.Run(name, func(t *testing.T) {
			decoded, err := schema.Decode(wire, DecodeOptions{Context: context})
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			encoded, err := schema.Encode(decoded.Message, EncodeOptions{Context: context})
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			if !bytes.Equal(encoded, wire) {
				t.Fatalf("round trip = %x, want %x", encoded, wire)
			}
		})
	}
}

// TestEncodeErrors verifies encode-side validation.
func TestEncodeErrors(t *testing.T) {
	schema := loadFixture(t)

	decoded, err := schema.Decode(mustHex(t, "7e0601e12102ac2a"), DecodeOptions{Context: alphaNoFeatureContext})
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	message := decoded.Message.ProtoReflect()
	messageTypeField := message.Descriptor().Fields().ByName("message_type")
	message.Set(messageTypeField, protoreflect.ValueOfEnum(0xE2))
	if _, err := schema.Encode(message.Interface(), EncodeOptions{Context: alphaNoFeatureContext}); !IsCode(err, ErrHeaderMismatch) {
		t.Fatalf("encode with header mismatch = %v, want ErrHeaderMismatch", err)
	}

	if _, err := schema.Encode(subMessageField(decoded.Message.ProtoReflect(), "alpha_info").Interface(), EncodeOptions{}); !IsCode(err, ErrNotNASMessage) {
		t.Fatalf("encode of an IE value = %v, want ErrNotNASMessage", err)
	}

	variantDecoded, err := schema.Decode(mustHex(t, "7e0601e125031001ab"), DecodeOptions{Context: alphaNoFeatureContext})
	if err != nil {
		t.Fatalf("decode variant: %v", err)
	}
	variant := subMessageField(variantDecoded.Message.ProtoReflect(), "alpha_variant")
	oneof := variant.Descriptor().Oneofs().ByName("variant_payload")
	for i := 0; i < oneof.Fields().Len(); i++ {
		variant.Clear(oneof.Fields().Get(i))
	}
	if _, err := schema.Encode(variantDecoded.Message, EncodeOptions{Context: alphaNoFeatureContext}); !IsCode(err, ErrMissingMandatory) {
		t.Fatalf("encode with missing oneof member = %v, want ErrMissingMandatory", err)
	}

	// A delegated structure whose boundary is not known must fail closed even
	// when it is reached through a rule reference.
	rule := &Rule{ID: "R-TEST-UNKNOWN-DELEGATION", Kind: ruleKindDelegatedStructure, Readiness: readinessDelegated,
		Delegated: &DelegatedRule{BoundaryKnown: false}}
	if err := schema.checkRuleExecutable(rule); !IsCode(err, ErrDelegationRequired) {
		t.Fatalf("unknown delegation boundary = %v, want ErrDelegationRequired", err)
	}
}

// TestCompoundCondition proves that caller-owned context flags in an
// ordinary IE-presence rule do not gate Decode. Actual wire presence is kept.
func TestCompoundCondition(t *testing.T) {
	schema := loadFixture(t)
	cases := []struct {
		name    string
		wire    string
		context map[string]bool
		wantErr ErrorCode
	}{
		/* alpha_feature is included when requested, so the requested case carries both IEs. */
		{"requested", "7e0601e12a01012b0105", map[string]bool{"sample_feature_requested": true, "sample_feature_forced": false}, ""},
		{"not forced", "7e0601e12b0105", map[string]bool{"sample_feature_requested": false, "sample_feature_forced": false}, ""},
		{"forced only", "7e0601e12b0105", map[string]bool{"sample_feature_requested": false, "sample_feature_forced": true}, ""},
		{"missing key", "7e0601e12b0105", map[string]bool{"sample_feature_requested": false}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decoded, err := schema.Decode(mustHex(t, tc.wire), DecodeOptions{Context: tc.context})
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("decode: %v", err)
				}
				if got := messageField(subMessageField(decoded.Message.ProtoReflect(), "alpha_compound"), "code").Uint(); got != 5 {
					t.Errorf("compound value = %d, want 5", got)
				}
				return
			}
			if !IsCode(err, tc.wantErr) {
				t.Fatalf("decode error = %v, want %s", err, tc.wantErr)
			}
		})
	}
}

// TestDeclaredUnsupportedRuleKinds checks that rules the engine cannot execute
// are still decoded into the registry, so rejecting them is an explicit
// unsupported-kind decision rather than a missing-rule accident.
func TestPlacementRuleExecutableOnlyWithSegments(t *testing.T) {
	schema := loadFixture(t)
	rule := &Rule{
		ID:   "R-TEST-PLACEMENT",
		Kind: ruleKindPlacement,
		Placement: &PlacementRule{
			Kind:       placementKindTrailerAfterBlock,
			AfterBlock: "anchor",
			Segments: []PlacementSegment{{
				Segment: 1,
				Fields:  []FieldRef{{Message: "nascodec.test.v1.AlphaInfoValue", Field: "payload"}},
			}},
		},
	}
	if err := schema.checkRuleExecutable(rule); err != nil {
		t.Fatalf("non-empty Placement rule should pass the executable-kind gate: %v", err)
	}

	placeholder := &Rule{ID: "R-EMPTY-PLACEMENT", Kind: ruleKindPlacement, Placement: &PlacementRule{}}
	if err := schema.checkRuleExecutable(placeholder); err == nil {
		t.Fatal("empty Placement placeholder must remain non-executable")
	} else if !IsCode(err, ErrUnsupportedRule) {
		t.Fatalf("empty Placement placeholder error = %v, want UNSUPPORTED_RULE", err)
	}
}

func TestDeclaredUnsupportedRuleKinds(t *testing.T) {
	schema := loadFixture(t)
	for id, wantKind := range map[string]int32{
		"R-ALPHA-LENGTH-WIDTH": ruleKindLengthWidth,
		"R-ALPHA-CONSISTENCY":  ruleKindConsistency,
	} {
		rule, ok := schema.Rule(id)
		if !ok {
			t.Fatalf("rule %q is not registered", id)
		}
		if rule.Kind != wantKind {
			t.Errorf("rule %q kind = %d, want %d", id, rule.Kind, wantKind)
		}
	}
}
