package nascodec

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

// TestPhase2D2AFormalDescriptorConsistencyFacts validates the two consistency
// rules embedded in the real ca-schemas DescriptorSet, not a synthetic fixture.
func TestPhase2D2AFormalDescriptorConsistencyFacts(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}

	mutual, ok := schema.Rule("R-5GMM-PAYLOAD-CONTAINER-CONTENT-EXCLUSIVITY")
	if !ok {
		t.Fatal("formal descriptor has no R-5GMM-PAYLOAD-CONTAINER-CONTENT-EXCLUSIVITY rule")
	}
	if mutual.Kind != ruleKindConsistency {
		t.Errorf("mutual-exclusion rule kind = %d, want CONSISTENCY", mutual.Kind)
	}
	if mutual.Consistency == nil {
		t.Fatal("mutual-exclusion rule has no decoded payload")
	}
	if mutual.Consistency.Kind != consistencyKindMutualExclusion {
		t.Errorf("mutual-exclusion consistency kind = %d, want MUTUAL_EXCLUSION", mutual.Consistency.Kind)
	}
	if mutual.Consistency.SequencePairing != nil {
		t.Error("mutual-exclusion rule carries a sequence-pairing payload")
	}
	wantMutual := []FieldRef{
		{Message: "ca.protocol.nas.v1.PayloadContainer", Field: "event_notification"},
		{Message: "ca.protocol.nas.v1.PayloadContainer", Field: "multiple_payloads"},
		{Message: "ca.protocol.nas.v1.PayloadContainer", Field: "payload_content"},
	}
	if !slices.Equal(mutual.Consistency.Fields, wantMutual) {
		t.Errorf("mutual-exclusion fields = %+v, want %+v", mutual.Consistency.Fields, wantMutual)
	}
	if err := schema.checkRuleExecutable(mutual); err != nil {
		t.Errorf("formal mutual-exclusion rule is not executable: %v", err)
	}

	pairing, ok := schema.Rule("R-SERVICE-LEVEL-AA-PAYLOAD-PAIRING")
	if !ok {
		t.Fatal("formal descriptor has no R-SERVICE-LEVEL-AA-PAYLOAD-PAIRING rule")
	}
	if pairing.Kind != ruleKindConsistency {
		t.Errorf("pairing rule kind = %d, want CONSISTENCY", pairing.Kind)
	}
	if pairing.Consistency == nil {
		t.Fatal("pairing rule has no decoded payload")
	}
	if pairing.Consistency.Kind != consistencyKindSequencePairing {
		t.Errorf("pairing consistency kind = %d, want SEQUENCE_PAIRING", pairing.Consistency.Kind)
	}
	sp := pairing.Consistency.SequencePairing
	if sp == nil {
		t.Fatal("pairing rule has no sequence-pairing payload")
	}
	if sp.ListField.Message != "ca.protocol.nas.v1.ServiceLevelAaContainer" || sp.ListField.Field != "parameters" {
		t.Errorf("pairing list_field = %+v, want ServiceLevelAaContainer.parameters", sp.ListField)
	}
	if sp.DiscriminatorField != "parameter_type" {
		t.Errorf("pairing discriminator = %q, want parameter_type", sp.DiscriminatorField)
	}
	if !slices.Equal(sp.FirstValues, []int64{0x0040}) {
		t.Errorf("pairing first_values = %v, want [0x40]", sp.FirstValues)
	}
	if !slices.Equal(sp.SecondValues, []int64{0x0070}) {
		t.Errorf("pairing second_values = %v, want [0x70]", sp.SecondValues)
	}
	if !sp.OneToOne || !sp.Adjacent {
		t.Errorf("pairing one_to_one/adjacent = %v/%v, want true/true", sp.OneToOne, sp.Adjacent)
	}
	if len(pairing.Consistency.Fields) != 1 || pairing.Consistency.Fields[0] != sp.ListField {
		t.Errorf("pairing bound fields = %+v, want the list field %+v", pairing.Consistency.Fields, sp.ListField)
	}
	if err := schema.checkRuleExecutable(pairing); err != nil {
		t.Errorf("formal pairing rule is not executable: %v", err)
	}
}

func p2d2aFormalPayloadContainer(t *testing.T, schema *Schema, present ...string) protoreflect.Message {
	t.Helper()
	md, err := schema.resolveMessage("ca.protocol.nas.v1.PayloadContainer")
	if err != nil {
		t.Fatalf("resolve PayloadContainer: %v", err)
	}
	msg := dynamicpb.NewMessage(md)
	for _, name := range present {
		fd := md.Fields().ByName(protoreflect.Name(name))
		if fd == nil {
			t.Fatalf("PayloadContainer has no field %s", name)
		}
		if name == "payload_content" {
			msg.Set(fd, protoreflect.ValueOfBytes([]byte{0x01}))
			continue
		}
		msg.Mutable(fd)
	}
	return msg
}

// TestPhase2D2AFormalMutualExclusionLiveInstances runs the formal rule's
// validator against live PayloadContainer instances built from the real
// ca-schemas message descriptor. The same dispatcher is called by Decode and
// Encode; zero, single, double and triple field presence are covered.
func TestPhase2D2AFormalMutualExclusionLiveInstances(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	cases := []struct {
		name    string
		present []string
		wantErr bool
	}{
		{"zero fields", nil, false},
		{"only event notification", []string{"event_notification"}, false},
		{"only multiple payloads", []string{"multiple_payloads"}, false},
		{"only payload content", []string{"payload_content"}, false},
		{"event notification and payload content", []string{"event_notification", "payload_content"}, true},
		{"multiple payloads and payload content", []string{"multiple_payloads", "payload_content"}, true},
		{"event notification and multiple payloads", []string{"event_notification", "multiple_payloads"}, true},
		{"all three readings", []string{"event_notification", "multiple_payloads", "payload_content"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := p2d2aFormalPayloadContainer(t, schema, tc.present...)
			ctx := &evalContext{schema: schema, direction: directionMSToNetwork}
			ctx.pushScope(msg)
			err := schema.validateMessageConsistency(msg, ctx)
			ctx.popScope()
			if !tc.wantErr {
				if err != nil {
					t.Fatalf("consistency validation: %v", err)
				}
				return
			}
			p2d2aRequireCode(t, err, ErrConditionViolation, "R-5GMM-PAYLOAD-CONTAINER-CONTENT-EXCLUSIVITY", tc.present[len(tc.present)-1], "PayloadContainer")
			for _, name := range tc.present {
				if !strings.Contains(err.Error(), name) {
					t.Errorf("consistency error does not name field %q: %v", name, err)
				}
			}
		})
	}
}

// p2d2aFormalSLAMessage builds a ServiceLevelAuthenticationCommand carrying a
// ServiceLevelAaContainer with the requested parameter type sequence.
func p2d2aFormalSLAMessage(t *testing.T, schema *Schema, types ...uint32) (*MessageType, protoreflect.Message) {
	t.Helper()
	mt, ok := schema.MessageByFullName("ca.protocol.nas.v1.ServiceLevelAuthenticationCommand")
	if !ok {
		t.Fatal("formal descriptor has no ServiceLevelAuthenticationCommand")
	}
	msg := dynamicpb.NewMessage(mt.Desc)
	fields := msg.Descriptor().Fields()
	set := func(name string, value protoreflect.Value) {
		fd := fields.ByName(protoreflect.Name(name))
		if fd == nil {
			t.Fatalf("ServiceLevelAuthenticationCommand has no field %s", name)
		}
		msg.Set(fd, value)
	}
	set("extended_protocol_discriminator", protoreflect.ValueOfEnum(protoreflect.EnumNumber(mt.Meta.ExtendedProtocolDiscriminator)))
	set("pdu_session_identity", protoreflect.ValueOfUint32(0))
	set("procedure_transaction_identity", protoreflect.ValueOfUint32(0))
	set("message_type", protoreflect.ValueOfEnum(protoreflect.EnumNumber(mt.Meta.MessageTypeCode)))

	containerFD := fields.ByName("service_level_aa_container")
	if containerFD == nil {
		t.Fatal("ServiceLevelAuthenticationCommand has no service_level_aa_container field")
	}
	container := msg.Mutable(containerFD).Message()
	paramsFD := container.Descriptor().Fields().ByName("parameters")
	if paramsFD == nil || !paramsFD.IsList() {
		t.Fatal("ServiceLevelAaContainer has no repeated parameters field")
	}
	paramMD := paramsFD.Message()
	list := container.Mutable(paramsFD).List()
	for _, typ := range types {
		param := dynamicpb.NewMessage(paramMD)
		pf := param.Descriptor().Fields()
		param.Set(pf.ByName("parameter_type"), protoreflect.ValueOfEnum(protoreflect.EnumNumber(typ)))
		lengthFD := pf.ByName("length")
		if lengthFD == nil {
			t.Fatal("ServiceLevelAaParameter has no length field")
		}
		param.Set(lengthFD, protoreflect.ValueOfUint32(1))
		switch typ {
		case 0x40:
			child := param.Mutable(pf.ByName("service_level_aa_payload_type")).Message()
			childFD := child.Descriptor().Fields().ByName("payload_type")
			if childFD == nil {
				t.Fatal("ServiceLevelAaPayloadTypeIndicator has no payload_type field")
			}
			child.Set(childFD, protoreflect.ValueOfEnum(1))
		case 0x70:
			child := param.Mutable(pf.ByName("service_level_aa_payload")).Message()
			childFD := child.Descriptor().Fields().ByName("payload")
			if childFD == nil {
				t.Fatal("ServiceLevelAaPayload has no payload field")
			}
			child.Set(childFD, protoreflect.ValueOfBytes([]byte{0xAA}))
		case 0x30:
			param.Mutable(pf.ByName("service_level_aa_response"))
		default:
			t.Fatalf("unsupported formal parameter type 0x%X in test", typ)
		}
		list.Append(protoreflect.ValueOfMessage(param))
	}
	return mt, msg
}

// p2d2aFormalBypassConsistencyWire encodes the header and mandatory part of
// one formal message without running the tree validator. It is test plumbing
// used only to obtain a real Decode input for a pairing violation that public
// Encode correctly refuses to produce.
func p2d2aFormalBypassConsistencyWire(t *testing.T, schema *Schema, mt *MessageType, msg protoreflect.Message) []byte {
	t.Helper()
	ctx := &evalContext{schema: schema, messageType: mt, direction: messageDirection(mt.Meta.Direction)}
	ctx.pushScope(msg)
	defer ctx.popScope()
	header, err := schema.encodeHeader(mt, msg, ctx)
	if err != nil {
		t.Fatalf("bypass header encode: %v", err)
	}
	mandatory, err := schema.encodeMandatoryPart(mt, msg, ctx)
	if err != nil {
		t.Fatalf("bypass mandatory encode: %v", err)
	}
	out := append([]byte(nil), header...)
	out = append(out, mandatory...)
	return out
}

// TestPhase2D2AFormalSequencePairing runs the formal Service-level-AA pairing
// rule through the public Decode and Encode APIs on the real ca-schemas
// descriptors.
func TestPhase2D2AFormalSequencePairing(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	cases := []struct {
		name    string
		types   []uint32
		wantErr bool
	}{
		{"valid single pair", []uint32{0x40, 0x70}, false},
		{"valid multiple pairs", []uint32{0x40, 0x70, 0x40, 0x70}, false},
		{"unknown pairing discriminator", []uint32{0x30}, false},
		{"missing first", []uint32{0x70}, true},
		{"missing second", []uint32{0x40}, true},
		{"reversed order", []uint32{0x70, 0x40}, true},
		{"non adjacent", []uint32{0x40, 0x30, 0x70}, true},
		{"duplicate first", []uint32{0x40, 0x40, 0x70}, true},
		{"duplicate second", []uint32{0x40, 0x70, 0x70}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mt, msg := p2d2aFormalSLAMessage(t, schema, tc.types...)
			encoded, err := schema.Encode(msg.Interface(), EncodeOptions{})
			if tc.wantErr {
				p2d2aRequireCode(t, err, ErrConditionViolation, "R-SERVICE-LEVEL-AA-PAYLOAD-PAIRING", "parameters", "ServiceLevelAaContainer")
				if err != nil && !strings.Contains(err.Error(), "parameter_type") {
					t.Errorf("pairing error does not identify the discriminator: %v", err)
				}
				wire := p2d2aFormalBypassConsistencyWire(t, schema, mt, msg)
				_, err = schema.Decode(wire, DecodeOptions{})
				p2d2aRequireCode(t, err, ErrConditionViolation, "R-SERVICE-LEVEL-AA-PAYLOAD-PAIRING", "parameters", "ServiceLevelAaContainer")
				return
			}
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			decoded, err := schema.Decode(encoded, DecodeOptions{})
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			containerFD := decoded.Message.ProtoReflect().Descriptor().Fields().ByName("service_level_aa_container")
			container := decoded.Message.ProtoReflect().Get(containerFD).Message()
			list := container.Get(container.Descriptor().Fields().ByName("parameters")).List()
			if list.Len() != len(tc.types) {
				t.Fatalf("decoded parameters length = %d, want %d", list.Len(), len(tc.types))
			}
			for i, want := range tc.types {
				elem := list.Get(i).Message()
				got := elem.Get(elem.Descriptor().Fields().ByName("parameter_type")).Enum()
				if uint32(got) != want {
					t.Errorf("parameters[%d].parameter_type = 0x%X, want 0x%X", i, got, want)
				}
			}
			again, err := schema.Encode(decoded.Message, EncodeOptions{})
			if err != nil {
				t.Fatalf("re-Encode: %v", err)
			}
			if !bytes.Equal(again, encoded) {
				t.Errorf("re-encoded wire = %x, want %x", again, encoded)
			}
		})
	}
}
