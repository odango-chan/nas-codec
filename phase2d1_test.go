package nascodec

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

const (
	phase2d1FixtureDescriptorPath = "testdata/schema/phase2d1.descriptor.pb"
	phase2d1FixtureSchemaFile     = "phase2d1.proto"
)

func loadPhase2D1Fixture(t *testing.T) *Schema {
	t.Helper()
	raw, err := os.ReadFile(phase2d1FixtureDescriptorPath)
	if err != nil {
		t.Fatalf("read phase2d1 fixture descriptor: %v", err)
	}
	schema, err := Load(raw)
	if err != nil {
		t.Fatalf("load phase2d1 fixture descriptor: %v", err)
	}
	return schema
}

func phase2d1Bytes(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile(phase2d1FixtureDescriptorPath)
	if err != nil {
		t.Fatalf("read phase2d1 fixture descriptor: %v", err)
	}
	return raw
}

// p2d1Message builds a dynamic message with the synthetic header filled from
// its declared metadata. No message-specific encoder is used by this helper;
// it only sets the same header fields that any caller of Encode must provide.
func p2d1Message(t *testing.T, schema *Schema, fullName string) protoreflect.Message {
	t.Helper()
	mt, ok := schema.MessageByFullName(protoreflect.FullName(fullName))
	if !ok {
		t.Fatalf("schema has no synthetic NAS message %s", fullName)
	}
	msg := dynamicpb.NewMessage(mt.Desc)
	fields := msg.Descriptor().Fields()
	set := func(name protoreflect.Name, v protoreflect.Value) {
		fd := fields.ByName(name)
		if fd == nil {
			t.Fatalf("message %s has no header field %s", fullName, name)
		}
		msg.Set(fd, v)
	}
	set("extended_protocol_discriminator", protoreflect.ValueOfEnum(protoreflect.EnumNumber(mt.Meta.ExtendedProtocolDiscriminator)))
	set("session_identity", protoreflect.ValueOfUint32(0))
	set("procedure_transaction_identity", protoreflect.ValueOfUint32(0))
	set("message_type", protoreflect.ValueOfEnum(protoreflect.EnumNumber(mt.Meta.MessageTypeCode)))
	return msg
}

func p2d1SetSource(t *testing.T, msg protoreflect.Message, fieldName string, mode, enabled uint32) {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil || fd.Kind() != protoreflect.MessageKind {
		t.Fatalf("field %s is not a message field", fieldName)
	}
	child := msg.Mutable(fd).Message()
	child.Set(child.Descriptor().Fields().ByName("mode"), protoreflect.ValueOfUint32(mode))
	child.Set(child.Descriptor().Fields().ByName("enabled"), protoreflect.ValueOfUint32(enabled))
}

func p2d1TargetMessage(t *testing.T, schema *Schema, value uint32) protoreflect.Message {
	t.Helper()
	md, err := schema.resolveMessage("nascodec.test.p2d1.v1.TargetIE")
	if err != nil {
		t.Fatalf("resolve target value message: %v", err)
	}
	child := dynamicpb.NewMessage(md)
	child.Set(md.Fields().ByName("value"), protoreflect.ValueOfUint32(value))
	return child
}

func p2d1SetTarget(t *testing.T, schema *Schema, msg protoreflect.Message, fieldName string, value uint32) {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil || fd.Kind() != protoreflect.MessageKind {
		t.Fatalf("field %s is not a message field", fieldName)
	}
	msg.Set(fd, protoreflect.ValueOfMessage(p2d1TargetMessage(t, schema, value)))
}

func p2d1ScopeTargetMessage(t *testing.T, schema *Schema, value uint32) protoreflect.Message {
	t.Helper()
	md, err := schema.resolveMessage("nascodec.test.p2d1.v1.ScopeTarget")
	if err != nil {
		t.Fatalf("resolve ScopeTarget value message: %v", err)
	}
	child := dynamicpb.NewMessage(md)
	child.Set(md.Fields().ByName("value"), protoreflect.ValueOfUint32(value))
	return child
}

func p2d1ScopeProbeMessage(t *testing.T, schema *Schema, value, marker uint32) protoreflect.Message {
	t.Helper()
	md, err := schema.resolveMessage("nascodec.test.p2d1.v1.ScopeProbe")
	if err != nil {
		t.Fatalf("resolve ScopeProbe value message: %v", err)
	}
	child := dynamicpb.NewMessage(md)
	child.Set(md.Fields().ByName("value"), protoreflect.ValueOfUint32(value))
	child.Set(md.Fields().ByName("marker"), protoreflect.ValueOfUint32(marker))
	return child
}

func p2d1SetScopeTarget(t *testing.T, schema *Schema, msg protoreflect.Message, fieldName string, value uint32) protoreflect.Message {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil || fd.Kind() != protoreflect.MessageKind {
		t.Fatalf("field %s is not a message field", fieldName)
	}
	child := p2d1ScopeTargetMessage(t, schema, value)
	msg.Set(fd, protoreflect.ValueOfMessage(child))
	return child
}

func p2d1SetScopeProbe(t *testing.T, schema *Schema, msg protoreflect.Message, fieldName string, value, marker uint32) protoreflect.Message {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil || fd.Kind() != protoreflect.MessageKind {
		t.Fatalf("field %s is not a message field", fieldName)
	}
	child := p2d1ScopeProbeMessage(t, schema, value, marker)
	msg.Set(fd, protoreflect.ValueOfMessage(child))
	return child
}

func p2d1AddScopeTargetProbe(t *testing.T, schema *Schema, target protoreflect.Message, value, marker uint32) {
	t.Helper()
	fd := target.Descriptor().Fields().ByName("probes")
	if fd == nil || !fd.IsList() {
		t.Fatal("ScopeTarget has no repeated probes field")
	}
	target.Mutable(fd).List().Append(protoreflect.ValueOfMessage(p2d1ScopeProbeMessage(t, schema, value, marker)))
}

func p2d1AppendTargets(t *testing.T, schema *Schema, msg protoreflect.Message, fieldName string, values ...uint32) {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil || !fd.IsList() {
		t.Fatalf("field %s is not a repeated message field", fieldName)
	}
	list := msg.Mutable(fd).List()
	for _, value := range values {
		list.Append(protoreflect.ValueOfMessage(p2d1TargetMessage(t, schema, value)))
	}
}

func p2d1SetLengthWidthValue(t *testing.T, msg protoreflect.Message, discriminator *uint32, contents []byte) {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName("length_width_element")
	if fd == nil || fd.Kind() != protoreflect.MessageKind {
		t.Fatal("message has no length_width_element field")
	}
	child := msg.Mutable(fd).Message()
	fields := child.Descriptor().Fields()
	if discriminator != nil {
		child.Set(fields.ByName("discriminator"), protoreflect.ValueOfUint32(*discriminator))
	}
	child.Set(fields.ByName("contents"), protoreflect.ValueOfBytes(append([]byte(nil), contents...)))
}

func p2d1UplinkContext(requireList bool) map[string]bool {
	return map[string]bool{"p2d1_require_list": requireList}
}

func p2d1Encode(t *testing.T, schema *Schema, msg protoreflect.Message, context map[string]bool) []byte {
	t.Helper()
	out, err := schema.Encode(msg.Interface(), EncodeOptions{Context: context})
	if err != nil {
		t.Fatalf("encode synthetic message: %v", err)
	}
	return out
}

func p2d1Decode(t *testing.T, schema *Schema, wire []byte, context map[string]bool) *Decoded {
	t.Helper()
	out, err := schema.Decode(wire, DecodeOptions{Context: context})
	if err != nil {
		t.Fatalf("decode synthetic message: %v", err)
	}
	return out
}

func TestPhase2D1LengthWidthDefaultAndCases(t *testing.T) {
	schema := loadPhase2D1Fixture(t)
	disc0023 := uint32(0x0023)
	disc0041 := uint32(0x0041)
	disc0099 := uint32(0x0099)

	tests := []struct {
		name       string
		message    string
		wire       string
		context    map[string]bool
		build      func(t *testing.T, msg protoreflect.Message)
		wantLength uint32
		wantBody   []byte
	}{
		{
			name:    "MS-to-network 0023 uses one-octet length",
			message: "nascodec.test.p2d1.v1.Phase2D1Message",
			wire:    "7b0000a14601014a04002301aa",
			context: p2d1UplinkContext(false),
			build: func(t *testing.T, msg protoreflect.Message) {
				p2d1AppendTargets(t, schema, msg, "required_repeated", 1)
				p2d1SetLengthWidthValue(t, msg, &disc0023, []byte{0xAA})
			},
			wantLength: 1,
			wantBody:   []byte{0xAA},
		},
		{
			name:    "network-to-MS 0023 uses two-octet length",
			message: "nascodec.test.p2d1.v1.Phase2D1DownlinkMessage",
			wire:    "7b0000a24a0600230002bbdd450101",
			build: func(t *testing.T, msg protoreflect.Message) {
				p2d1SetTarget(t, schema, msg, "target_direction", 1)
				p2d1SetLengthWidthValue(t, msg, &disc0023, []byte{0xBB, 0xDD})
			},
			wantLength: 2,
			wantBody:   []byte{0xBB, 0xDD},
		},
		{
			name:    "unmatched discriminator uses declared default width",
			message: "nascodec.test.p2d1.v1.Phase2D1DownlinkMessage",
			wire:    "7b0000a24a05009902bbdd450101",
			build: func(t *testing.T, msg protoreflect.Message) {
				p2d1SetTarget(t, schema, msg, "target_direction", 1)
				p2d1SetLengthWidthValue(t, msg, &disc0099, []byte{0xBB, 0xDD})
			},
			wantLength: 2,
			wantBody:   []byte{0xBB, 0xDD},
		},
		{
			name:    "network-to-MS 0041 uses two-octet length",
			message: "nascodec.test.p2d1.v1.Phase2D1DownlinkMessage",
			wire:    "7b0000a24a0500410001cc450101",
			build: func(t *testing.T, msg protoreflect.Message) {
				p2d1SetTarget(t, schema, msg, "target_direction", 1)
				p2d1SetLengthWidthValue(t, msg, &disc0041, []byte{0xCC})
			},
			wantLength: 1,
			wantBody:   []byte{0xCC},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			msg := p2d1Message(t, schema, tc.message)
			tc.build(t, msg)
			encoded := p2d1Encode(t, schema, msg, tc.context)
			if want := mustHex(t, tc.wire); !bytes.Equal(encoded, want) {
				t.Fatalf("encoded wire = %x, want %x", encoded, want)
			}
			decoded := p2d1Decode(t, schema, mustHex(t, tc.wire), tc.context)
			if got := string(decoded.MessageType.Desc.FullName()); got != tc.message {
				t.Fatalf("decoded message = %s, want %s", got, tc.message)
			}
			root := decoded.Message.ProtoReflect()
			container := subMessageField(root, "length_width_element")
			if got := messageField(container, "length").Uint(); got != uint64(tc.wantLength) {
				t.Errorf("decoded length field = %d, want %d", got, tc.wantLength)
			}
			if got := messageField(container, "contents").Bytes(); !bytes.Equal(got, tc.wantBody) {
				t.Errorf("decoded contents = %x, want %x", got, tc.wantBody)
			}
			again := p2d1Encode(t, schema, decoded.Message.ProtoReflect(), tc.context)
			if !bytes.Equal(again, mustHex(t, tc.wire)) {
				t.Errorf("round trip = %x, want %x", again, mustHex(t, tc.wire))
			}
		})
	}
}

func TestPhase2D1LengthWidthRejections(t *testing.T) {
	schema := loadPhase2D1Fixture(t)
	disc0023 := uint32(0x0023)

	t.Run("unknown message direction fails closed", func(t *testing.T) {
		msg := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1BothMessage")
		p2d1SetLengthWidthValue(t, msg, &disc0023, []byte{0xAA})
		if _, err := schema.Encode(msg.Interface(), EncodeOptions{}); !IsCode(err, ErrConditionViolation) {
			t.Fatalf("encode with unknown direction = %v, want ErrConditionViolation", err)
		}
		if _, err := schema.Decode(mustHex(t, "7b0000a34a04002301aa"), DecodeOptions{}); !IsCode(err, ErrConditionViolation) {
			t.Fatalf("decode with unknown direction = %v, want ErrConditionViolation", err)
		}
	})

	t.Run("missing discriminator fails closed", func(t *testing.T) {
		msg := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1DownlinkMessage")
		p2d1SetTarget(t, schema, msg, "target_direction", 1)
		p2d1SetLengthWidthValue(t, msg, nil, []byte{0xAA})
		if _, err := schema.Encode(msg.Interface(), EncodeOptions{}); !IsCode(err, ErrMissingMandatory) {
			t.Fatalf("encode with absent discriminator = %v, want ErrMissingMandatory", err)
		}
	})

	t.Run("truncated length field", func(t *testing.T) {
		if _, err := schema.Decode(mustHex(t, "7b0000a24a03002301"), DecodeOptions{}); !IsCode(err, ErrTruncated) {
			t.Fatalf("decode with truncated length field = %v, want ErrTruncated", err)
		}
	})

	t.Run("declared length beyond remaining data", func(t *testing.T) {
		if _, err := schema.Decode(mustHex(t, "7b0000a24a0500410005aa"), DecodeOptions{}); !IsCode(err, ErrInvalidLength) {
			t.Fatalf("decode with length beyond remaining data = %v, want ErrInvalidLength", err)
		}
	})

	t.Run("invalid rule width is rejected at Load", func(t *testing.T) {
		base := schema
		raw := phase2d1Bytes(t)
		mutated := mutateDescriptorFileOption(t, base, raw, phase2d1FixtureSchemaFile, func(meta protoreflect.Message) {
			rule := schemaRule(t, meta, "R-P2D1-LENGTH-WIDTH")
			lengthWidth := rule.Mutable(dynamicField(t, rule, "length_width")).Message()
			cases := lengthWidth.Mutable(dynamicField(t, lengthWidth, "cases")).List()
			first := cases.Get(0).Message()
			first.Set(dynamicField(t, first, "width"), protoreflect.ValueOfEnum(3))
		})
		if _, err := Load(mutated); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("Load with invalid width = %v, want ErrInvalidDescriptor", err)
		}
	})

	t.Run("missing discriminator field in descriptor is rejected at Load", func(t *testing.T) {
		base := schema
		raw := phase2d1Bytes(t)
		mutated := mutateDescriptorFileOption(t, base, raw, phase2d1FixtureSchemaFile, func(meta protoreflect.Message) {
			rule := schemaRule(t, meta, "R-P2D1-LENGTH-WIDTH")
			lengthWidth := rule.Mutable(dynamicField(t, rule, "length_width")).Message()
			cases := lengthWidth.Mutable(dynamicField(t, lengthWidth, "cases")).List()
			first := cases.Get(0).Message()
			setDynamicString(t, first, "discriminator_field", "missing_discriminator")
		})
		if _, err := Load(mutated); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("Load with missing discriminator field = %v, want ErrInvalidDescriptor", err)
		}
	})

	t.Run("wrong rule kind combination is rejected at Load", func(t *testing.T) {
		base := schema
		raw := phase2d1Bytes(t)
		mutated := mutateDescriptorFieldOption(t, base, raw,
			"nascodec.test.p2d1.v1.LengthWidthValue", "length", func(meta protoreflect.Message) {
				setDynamicString(t, meta, "length_width_rule_id", "R-P2D1-LENGTH-DERIV")
			})
		if _, err := Load(mutated); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("Load with mismatched length-width rule kind = %v, want ErrInvalidDescriptor", err)
		}
	})

	t.Run("declared NONE width is an explicit unsupported case", func(t *testing.T) {
		base := schema
		raw := phase2d1Bytes(t)
		mutated := mutateDescriptorFileOption(t, base, raw, phase2d1FixtureSchemaFile, func(meta protoreflect.Message) {
			rule := schemaRule(t, meta, "R-P2D1-LENGTH-WIDTH")
			lengthWidth := rule.Mutable(dynamicField(t, rule, "length_width")).Message()
			cases := lengthWidth.Mutable(dynamicField(t, lengthWidth, "cases")).List()
			first := cases.Get(0).Message()
			first.Set(dynamicField(t, first, "width"), protoreflect.ValueOfEnum(0))
		})
		mutatedSchema, err := Load(mutated)
		if err != nil {
			t.Fatalf("Load NONE width fixture: %v", err)
		}
		if _, err := mutatedSchema.Decode(mustHex(t, "7b0000a14601014a020023"), DecodeOptions{Context: p2d1UplinkContext(false)}); !IsCode(err, ErrUnsupportedRule) {
			t.Fatalf("decode NONE width = %v, want ErrUnsupportedRule", err)
		}
		msg := p2d1Message(t, mutatedSchema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1AppendTargets(t, mutatedSchema, msg, "required_repeated", 1)
		p2d1SetLengthWidthValue(t, msg, &disc0023, []byte{0xAA})
		if _, err := mutatedSchema.Encode(msg.Interface(), EncodeOptions{Context: p2d1UplinkContext(false)}); !IsCode(err, ErrUnsupportedRule) {
			t.Fatalf("encode NONE width = %v, want ErrUnsupportedRule", err)
		}
	})
}

func TestPhase2D1CrossMessageConditions(t *testing.T) {
	schema := loadPhase2D1Fixture(t)
	ctx := p2d1UplinkContext(false)

	t.Run("positive value and presence references", func(t *testing.T) {
		msg := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1AppendTargets(t, schema, msg, "required_repeated", 1)
		p2d1SetSource(t, msg, "source", 1, 1)
		p2d1SetTarget(t, schema, msg, "target", 7)
		p2d1SetTarget(t, schema, msg, "target_presence", 8)
		wire := p2d1Encode(t, schema, msg, ctx)
		decoded := p2d1Decode(t, schema, wire, ctx)
		root := decoded.Message.ProtoReflect()
		if got := subMessageField(root, "target").Get(subMessageField(root, "target").Descriptor().Fields().ByName("value")).Uint(); got != 7 {
			t.Errorf("target.value = %d, want 7", got)
		}
		if got := subMessageField(root, "target_presence").Get(subMessageField(root, "target_presence").Descriptor().Fields().ByName("value")).Uint(); got != 8 {
			t.Errorf("target_presence.value = %d, want 8", got)
		}
	})

	t.Run("false cross-message value rejects encode and decode", func(t *testing.T) {
		msg := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1AppendTargets(t, schema, msg, "required_repeated", 1)
		p2d1SetSource(t, msg, "source", 0, 1)
		p2d1SetTarget(t, schema, msg, "target", 1)
		if _, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx}); !IsCode(err, ErrConditionViolation) {
			t.Fatalf("encode with false cross-message value = %v, want ErrConditionViolation", err)
		}
		if _, err := schema.Decode(mustHex(t, "7b0000a141020001420101460101"), DecodeOptions{Context: ctx}); !IsCode(err, ErrConditionViolation) {
			t.Fatalf("decode with false cross-message value = %v, want ErrConditionViolation", err)
		}
	})

	t.Run("absent referenced message makes the predicate false", func(t *testing.T) {
		msg := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1AppendTargets(t, schema, msg, "required_repeated", 1)
		p2d1SetTarget(t, schema, msg, "target", 1)
		if _, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx}); !IsCode(err, ErrConditionViolation) {
			t.Fatalf("encode with absent source = %v, want ErrConditionViolation", err)
		}
		if _, err := schema.Decode(mustHex(t, "7b0000a1420101460101"), DecodeOptions{Context: ctx}); !IsCode(err, ErrConditionViolation) {
			t.Fatalf("decode with absent source = %v, want ErrConditionViolation", err)
		}
	})

	t.Run("cross-message presence predicate", func(t *testing.T) {
		msg := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1AppendTargets(t, schema, msg, "required_repeated", 1)
		p2d1SetSource(t, msg, "source", 1, 0)
		p2d1SetTarget(t, schema, msg, "target", 1)
		p2d1SetTarget(t, schema, msg, "target_presence", 1)
		if _, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx}); !IsCode(err, ErrConditionViolation) {
			t.Fatalf("encode with absent referenced presence field = %v, want ErrConditionViolation", err)
		}
		if _, err := schema.Decode(mustHex(t, "7b0000a141020100420101440101460101"), DecodeOptions{Context: ctx}); !IsCode(err, ErrConditionViolation) {
			t.Fatalf("decode with absent referenced presence field = %v, want ErrConditionViolation", err)
		}
	})

	t.Run("message direction", func(t *testing.T) {
		uplink := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1AppendTargets(t, schema, uplink, "required_repeated", 1)
		p2d1SetTarget(t, schema, uplink, "target_direction", 1)
		if _, err := schema.Encode(uplink.Interface(), EncodeOptions{Context: ctx}); !IsCode(err, ErrConditionViolation) {
			t.Fatalf("uplink direction = %v, want ErrConditionViolation", err)
		}
		if _, err := schema.Decode(mustHex(t, "7b0000a1450101460101"), DecodeOptions{Context: ctx}); !IsCode(err, ErrConditionViolation) {
			t.Fatalf("uplink decode direction = %v, want ErrConditionViolation", err)
		}

		downlink := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1DownlinkMessage")
		p2d1SetTarget(t, schema, downlink, "target_direction", 1)
		wire := p2d1Encode(t, schema, downlink, nil)
		if want := mustHex(t, "7b0000a2450101"); !bytes.Equal(wire, want) {
			t.Fatalf("downlink direction wire = %x, want %x", wire, want)
		}
		p2d1Decode(t, schema, wire, nil)
	})

	t.Run("unreachable referenced message is a structured failure", func(t *testing.T) {
		msg := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1UnreachableMessage")
		p2d1SetTarget(t, schema, msg, "target_unreachable", 1)
		_, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx})
		if !IsCode(err, ErrUnsupportedRule) {
			t.Fatalf("encode with unreachable referenced message = %v, want ErrUnsupportedRule", err)
		}
		if !strings.Contains(err.Error(), "UnrelatedMessage") {
			t.Errorf("unreachable-reference error does not name the target message: %v", err)
		}
		if _, err := schema.Decode(mustHex(t, "7b0000a6430101"), DecodeOptions{Context: ctx}); !IsCode(err, ErrUnsupportedRule) {
			t.Fatalf("decode with unreachable referenced message = %v, want ErrUnsupportedRule", err)
		}
	})

	t.Run("ambiguous sibling instances fail closed", func(t *testing.T) {
		msg := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1AppendTargets(t, schema, msg, "required_repeated", 1)
		p2d1SetSource(t, msg, "source", 1, 1)
		p2d1SetSource(t, msg, "source2", 1, 1)
		p2d1SetTarget(t, schema, msg, "target", 1)
		if _, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx}); !IsCode(err, ErrUnsupportedRule) {
			t.Fatalf("encode with ambiguous referenced message = %v, want ErrUnsupportedRule", err)
		}
		if _, err := schema.Decode(mustHex(t, "7b0000a1410201014b020101420101460101"), DecodeOptions{Context: ctx}); !IsCode(err, ErrUnsupportedRule) {
			t.Fatalf("decode with ambiguous referenced message = %v, want ErrUnsupportedRule", err)
		}
	})
}

func TestPhase2D1MessageInstanceCandidates(t *testing.T) {
	schema := loadPhase2D1Fixture(t)
	scopeTarget := "nascodec.test.p2d1.v1.ScopeTarget"

	newCtx := func(scopes ...protoreflect.Message) *evalContext {
		ctx := &evalContext{schema: schema, direction: directionMSToNetwork, context: p2d1UplinkContext(false)}
		for _, scope := range scopes {
			ctx.pushScope(scope)
		}
		return ctx
	}
	sameInstance := func(a, b protoreflect.Message) bool {
		return a != nil && b != nil && a.Interface() == b.Interface()
	}

	t.Run("unique ancestor instance", func(t *testing.T) {
		root := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		probe := p2d1ScopeProbeMessage(t, schema, 1, 1)
		ctx := newCtx(root, probe)
		got, present, reachable, err := schema.resolveMessageInstance("nascodec.test.p2d1.v1.Phase2D1Message", probe, ctx)
		if err != nil {
			t.Fatalf("resolve unique ancestor: %v", err)
		}
		if !present || !reachable || !sameInstance(got, root) {
			t.Fatalf("resolve unique ancestor = (present=%v, reachable=%v, same=%v), want the active NAS root", present, reachable, sameInstance(got, root))
		}
	})

	t.Run("unique direct child instance", func(t *testing.T) {
		root := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1SetScopeTarget(t, schema, root, "scope_target", 1)
		expected := subMessageField(root, "scope_target")
		ctx := newCtx(root, nil)
		got, present, reachable, err := schema.resolveMessageInstance(scopeTarget, root, ctx)
		if err != nil {
			t.Fatalf("resolve unique direct child: %v", err)
		}
		if !present || !reachable || !sameInstance(got, expected) {
			t.Fatalf("resolve unique direct child = (present=%v, reachable=%v, same=%v), want the single declared child", present, reachable, sameInstance(got, expected))
		}
	})

	t.Run("two different direct child instances are ambiguous", func(t *testing.T) {
		root := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1SetScopeTarget(t, schema, root, "scope_target", 1)
		p2d1SetScopeTarget(t, schema, root, "scope_target_sibling", 1)
		ctx := newCtx(root, nil)
		_, _, _, err := schema.resolveMessageInstance(scopeTarget, root, ctx)
		if !IsCode(err, ErrUnsupportedRule) {
			t.Fatalf("resolve two direct children = %v, want ErrUnsupportedRule", err)
		}
		if !strings.Contains(err.Error(), "2 distinct active instances") {
			t.Errorf("ambiguous child error does not report the candidate count: %v", err)
		}
	})

	t.Run("current type resolves to the current instance, not its same-type sibling", func(t *testing.T) {
		root := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1SetScopeTarget(t, schema, root, "scope_target", 1)
		p2d1SetScopeTarget(t, schema, root, "scope_target_sibling", 1)
		active := subMessageField(root, "scope_target")
		ctx := newCtx(root, active)
		got, present, reachable, err := schema.resolveMessageInstance(scopeTarget, active, ctx)
		if err != nil {
			t.Fatalf("resolve current instance: %v", err)
		}
		if !present || !reachable || !sameInstance(got, active) {
			t.Fatalf("resolve current = (present=%v, reachable=%v, same=%v), want the current instance", present, reachable, sameInstance(got, active))
		}
	})

	t.Run("nested probe resolves nearest enclosing instance instead of an outer sibling", func(t *testing.T) {
		root := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		active := p2d1SetScopeTarget(t, schema, root, "scope_target", 1)
		p2d1SetScopeTarget(t, schema, root, "scope_target_sibling", 2)
		p2d1AddScopeTargetProbe(t, schema, active, 1, 0)
		probes := repeatedField(active, "probes")
		if probes.Len() != 1 {
			t.Fatalf("nested probe count = %d, want 1", probes.Len())
		}
		probe := probes.Get(0).Message()
		ctx := newCtx(root, active, probe)
		got, present, reachable, err := schema.resolveMessageInstance(scopeTarget, probe, ctx)
		if err != nil {
			t.Fatalf("resolve nearest enclosing instance: %v", err)
		}
		if !present || !reachable || !sameInstance(got, active) {
			t.Fatalf("resolve nearest enclosing = (present=%v, reachable=%v, same=%v), want the active ancestor", present, reachable, sameInstance(got, active))
		}
	})

	t.Run("same instance in scope chain and parent field counts once", func(t *testing.T) {
		root := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1SetScopeTarget(t, schema, root, "scope_target", 1)
		active := subMessageField(root, "scope_target")
		ctx := newCtx(root, active)
		got, present, reachable, err := schema.resolveMessageInstance(scopeTarget, active, ctx)
		if err != nil {
			t.Fatalf("resolve same instance twice: %v", err)
		}
		if !present || !reachable || !sameInstance(got, active) {
			t.Fatalf("resolve same instance twice = (present=%v, reachable=%v, same=%v), want that single instance", present, reachable, sameInstance(got, active))
		}
	})

	t.Run("multiple present list elements in one scope remain ambiguous", func(t *testing.T) {
		root := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1AppendTargets(t, schema, root, "required_repeated", 1, 2)
		ctx := newCtx(root)
		_, _, _, err := schema.resolveMessageInstance("nascodec.test.p2d1.v1.TargetIE", root, ctx)
		if !IsCode(err, ErrUnsupportedRule) {
			t.Fatalf("resolve repeated child instances = %v, want ErrUnsupportedRule", err)
		}
		if !strings.Contains(err.Error(), "2 distinct active instances") {
			t.Errorf("ambiguous repeated-child error does not report the candidate count: %v", err)
		}
	})

	t.Run("unreachable message", func(t *testing.T) {
		root := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		ctx := newCtx(root, nil)
		got, present, reachable, err := schema.resolveMessageInstance("nascodec.test.p2d1.v1.UnrelatedMessage", root, ctx)
		if err != nil {
			t.Fatalf("resolve unreachable message: %v", err)
		}
		if got != nil || present || reachable {
			t.Fatalf("resolve unreachable = (msg=%v, present=%v, reachable=%v), want (nil, false, false)", got, present, reachable)
		}
	})

	t.Run("reachable but absent optional message", func(t *testing.T) {
		root := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		ctx := newCtx(root, nil)
		got, present, reachable, err := schema.resolveMessageInstance("nascodec.test.p2d1.v1.SourceIE", root, ctx)
		if err != nil {
			t.Fatalf("resolve reachable absent message: %v", err)
		}
		if got != nil || present || !reachable {
			t.Fatalf("resolve reachable absent = (msg=%v, present=%v, reachable=%v), want (nil, false, true)", got, present, reachable)
		}
	})
}

func TestPhase2D1MessageInstanceDecodeEncodeSymmetry(t *testing.T) {
	schema := loadPhase2D1Fixture(t)
	ctx := p2d1UplinkContext(false)

	newRoot := func(t *testing.T) protoreflect.Message {
		t.Helper()
		msg := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1AppendTargets(t, schema, msg, "required_repeated", 1)
		return msg
	}

	t.Run("unique ancestor and the same instance as its own parent field", func(t *testing.T) {
		msg := newRoot(t)
		p2d1SetScopeProbe(t, schema, msg, "scope_probe", 0, 1)
		wireHex := "7b0000a146010153020001"
		encoded := p2d1Encode(t, schema, msg, ctx)
		if want := mustHex(t, wireHex); !bytes.Equal(encoded, want) {
			t.Fatalf("encoded wire = %x, want %x", encoded, want)
		}
		decoded := p2d1Decode(t, schema, encoded, ctx)
		probe := subMessageField(decoded.Message.ProtoReflect(), "scope_probe")
		if got := messageField(probe, "marker").Uint(); got != 1 {
			t.Errorf("decoded scope_probe.marker = %d, want 1", got)
		}
	})

	t.Run("unique direct child instance", func(t *testing.T) {
		msg := newRoot(t)
		p2d1SetScopeTarget(t, schema, msg, "scope_target", 1)
		p2d1SetScopeProbe(t, schema, msg, "scope_probe", 1, 1)
		wireHex := "7b0000a146010151010153020101"
		encoded := p2d1Encode(t, schema, msg, ctx)
		if want := mustHex(t, wireHex); !bytes.Equal(encoded, want) {
			t.Fatalf("encoded wire = %x, want %x", encoded, want)
		}
		decoded := p2d1Decode(t, schema, encoded, ctx)
		target := subMessageField(decoded.Message.ProtoReflect(), "scope_target")
		if got := messageField(target, "value").Uint(); got != 1 {
			t.Errorf("decoded scope_target.value = %d, want 1", got)
		}
	})

	t.Run("two distinct direct children remain ambiguous in both directions", func(t *testing.T) {
		msg := newRoot(t)
		p2d1SetScopeTarget(t, schema, msg, "scope_target", 1)
		p2d1SetScopeTarget(t, schema, msg, "scope_target_sibling", 1)
		p2d1SetScopeProbe(t, schema, msg, "scope_probe", 1, 0)
		if _, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx}); !IsCode(err, ErrUnsupportedRule) || !strings.Contains(err.Error(), "ambiguous") {
			t.Fatalf("encode two child instances = %v, want ErrUnsupportedRule", err)
		}
		if _, err := schema.Decode(mustHex(t, "7b0000a146010151010152010153020100"), DecodeOptions{Context: ctx}); !IsCode(err, ErrUnsupportedRule) || !strings.Contains(err.Error(), "ambiguous") {
			t.Fatalf("decode two child instances = %v, want ErrUnsupportedRule", err)
		}
	})

	t.Run("near parent resolves instead of a same-type sibling under an ancestor", func(t *testing.T) {
		msg := newRoot(t)
		active := p2d1SetScopeTarget(t, schema, msg, "scope_target", 1)
		p2d1AddScopeTargetProbe(t, schema, active, 1, 0)
		p2d1SetScopeTarget(t, schema, msg, "scope_target_sibling", 2)
		wire := p2d1Encode(t, schema, msg, ctx)
		decoded := p2d1Decode(t, schema, wire, ctx)
		root := decoded.Message.ProtoReflect()
		gotActive := subMessageField(root, "scope_target")
		gotSibling := subMessageField(root, "scope_target_sibling")
		if got := messageField(gotActive, "value").Uint(); got != 1 {
			t.Errorf("decoded scope_target.value = %d, want 1", got)
		}
		if got := messageField(gotSibling, "value").Uint(); got != 2 {
			t.Errorf("decoded scope_target_sibling.value = %d, want 2", got)
		}
		probes := repeatedField(gotActive, "probes")
		if probes.Len() != 1 {
			t.Fatalf("decoded active probe count = %d, want 1", probes.Len())
		}
		if got := messageField(probes.Get(0).Message(), "value").Uint(); got != 1 {
			t.Errorf("decoded active probe value = %d, want 1", got)
		}
		if again := p2d1Encode(t, schema, decoded.Message.ProtoReflect(), ctx); !bytes.Equal(again, wire) {
			t.Errorf("re-Encode = %x, want %x", again, wire)
		}
	})

	t.Run("same instance in scope chain and parent field is counted once in both directions", func(t *testing.T) {
		msg := newRoot(t)
		active := p2d1SetScopeTarget(t, schema, msg, "scope_target", 1)
		p2d1AddScopeTargetProbe(t, schema, active, 1, 1)
		wireHex := "7b0000a14601015103010101"
		encoded := p2d1Encode(t, schema, msg, ctx)
		if want := mustHex(t, wireHex); !bytes.Equal(encoded, want) {
			t.Fatalf("encoded wire = %x, want %x", encoded, want)
		}
		decoded := p2d1Decode(t, schema, encoded, ctx)
		target := subMessageField(decoded.Message.ProtoReflect(), "scope_target")
		probes := repeatedField(target, "probes")
		if probes.Len() != 1 {
			t.Fatalf("decoded scope_target.probes length = %d, want 1", probes.Len())
		}
		if got := messageField(probes.Get(0).Message(), "value").Uint(); got != 1 {
			t.Errorf("decoded scope_target.probes[0].value = %d, want 1", got)
		}
	})

	t.Run("unreachable message fails closed in both directions", func(t *testing.T) {
		msg := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1UnreachableMessage")
		p2d1SetTarget(t, schema, msg, "target_unreachable", 1)
		if _, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx}); !IsCode(err, ErrUnsupportedRule) {
			t.Fatalf("encode unreachable message = %v, want ErrUnsupportedRule", err)
		}
		if _, err := schema.Decode(mustHex(t, "7b0000a6430101"), DecodeOptions{Context: ctx}); !IsCode(err, ErrUnsupportedRule) {
			t.Fatalf("decode unreachable message = %v, want ErrUnsupportedRule", err)
		}
	})

	t.Run("reachable but absent optional message uses absent semantics in both directions", func(t *testing.T) {
		msg := newRoot(t)
		p2d1SetTarget(t, schema, msg, "target", 1)
		if _, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx}); !IsCode(err, ErrConditionViolation) {
			t.Fatalf("encode absent optional message = %v, want ErrConditionViolation", err)
		}
		if _, err := schema.Decode(mustHex(t, "7b0000a1420101460101"), DecodeOptions{Context: ctx}); !IsCode(err, ErrConditionViolation) {
			t.Fatalf("decode absent optional message = %v, want ErrConditionViolation", err)
		}
	})
}

func TestPhase2D1RepeatedRequiredSemantics(t *testing.T) {
	schema := loadPhase2D1Fixture(t)
	ctx := p2d1UplinkContext(false)

	t.Run("REPEATED_REQUIRED rejects zero elements on decode and encode", func(t *testing.T) {
		msg := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		if _, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx}); !IsCode(err, ErrMissingMandatory) {
			t.Fatalf("encode required-repeated zero = %v, want ErrMissingMandatory", err)
		}
		if _, err := schema.Decode(mustHex(t, "7b0000a1"), DecodeOptions{Context: ctx}); !IsCode(err, ErrMissingMandatory) {
			t.Fatalf("decode required-repeated zero = %v, want ErrMissingMandatory", err)
		}
	})

	t.Run("REPEATED_OPTIONAL permits zero and preserves wire order", func(t *testing.T) {
		msg := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1AppendTargets(t, schema, msg, "required_repeated", 1, 2)
		wire := p2d1Encode(t, schema, msg, ctx)
		decoded := p2d1Decode(t, schema, wire, ctx)
		root := decoded.Message.ProtoReflect()
		required := repeatedField(root, "required_repeated")
		if required.Len() != 2 {
			t.Fatalf("required_repeated length = %d, want 2", required.Len())
		}
		for i, want := range []uint64{1, 2} {
			elem := required.Get(i).Message()
			if got := elem.Get(elem.Descriptor().Fields().ByName("value")).Uint(); got != want {
				t.Errorf("required_repeated[%d] = %d, want %d", i, got, want)
			}
		}
		if got := repeatedField(root, "optional_repeated").Len(); got != 0 {
			t.Errorf("optional_repeated length = %d, want 0", got)
		}

		p2d1AppendTargets(t, schema, msg, "optional_repeated", 3, 4)
		wire = p2d1Encode(t, schema, msg, ctx)
		decoded = p2d1Decode(t, schema, wire, ctx)
		root = decoded.Message.ProtoReflect()
		optional := repeatedField(root, "optional_repeated")
		if optional.Len() != 2 {
			t.Fatalf("optional_repeated length = %d, want 2", optional.Len())
		}
		for i, want := range []uint64{3, 4} {
			elem := optional.Get(i).Message()
			if got := elem.Get(elem.Descriptor().Fields().ByName("value")).Uint(); got != want {
				t.Errorf("optional_repeated[%d] = %d, want %d", i, got, want)
			}
		}
	})

	t.Run("conditional REPEATED_REQUIRED does not require prior business context", func(t *testing.T) {
		msg := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1AppendTargets(t, schema, msg, "required_repeated", 1)
		wire := p2d1Encode(t, schema, msg, p2d1UplinkContext(false))
		p2d1Decode(t, schema, wire, p2d1UplinkContext(false))

		if _, err := schema.Encode(msg.Interface(), EncodeOptions{Context: p2d1UplinkContext(true)}); err != nil {
			t.Fatalf("Encode with external condition true: %v", err)
		}
		if _, err := schema.Decode(wire, DecodeOptions{Context: p2d1UplinkContext(true)}); err != nil {
			t.Fatalf("Decode with external condition true: %v", err)
		}

		withEntry := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1AppendTargets(t, schema, withEntry, "required_repeated", 1)
		p2d1AppendTargets(t, schema, withEntry, "conditional_required_repeated", 1)
		if _, err := schema.Encode(withEntry.Interface(), EncodeOptions{Context: p2d1UplinkContext(false)}); err != nil {
			t.Fatalf("Encode with external condition false: %v", err)
		}
		conditionalWire := mustHex(t, "7b0000a1460101480101")
		if _, err := schema.Decode(conditionalWire, DecodeOptions{Context: p2d1UplinkContext(false)}); err != nil {
			t.Fatalf("Decode with external condition false: %v", err)
		}
		p2d1Decode(t, schema, conditionalWire, p2d1UplinkContext(true))
	})

	t.Run("missing caller context does not block field presence", func(t *testing.T) {
		msg := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1AppendTargets(t, schema, msg, "required_repeated", 1)
		if _, err := schema.Encode(msg.Interface(), EncodeOptions{}); err != nil {
			t.Fatalf("Encode without conditional-list business context: %v", err)
		}
		if _, err := schema.Decode(mustHex(t, "7b0000a1460101"), DecodeOptions{}); err != nil {
			t.Fatalf("Decode without conditional-list business context: %v", err)
		}
	})

	t.Run("value-level REPEATED_REQUIRED rejects zero entries", func(t *testing.T) {
		msg := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1AppendTargets(t, schema, msg, "required_repeated", 1)
		root := msg
		fd := root.Descriptor().Fields().ByName("required_list_ie")
		_ = root.Mutable(fd)
		if _, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx}); !IsCode(err, ErrMissingMandatory) {
			t.Fatalf("encode value-level empty required list = %v, want ErrMissingMandatory", err)
		}
		if _, err := schema.Decode(mustHex(t, "7b0000a14601014c00"), DecodeOptions{Context: ctx}); !IsCode(err, ErrMissingMandatory) {
			t.Fatalf("decode value-level empty required list = %v, want ErrMissingMandatory", err)
		}

		valid := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1AppendTargets(t, schema, valid, "required_repeated", 1)
		fd = valid.Descriptor().Fields().ByName("required_list_ie")
		listValue := valid.Mutable(fd).Message()
		entries := listValue.Mutable(listValue.Descriptor().Fields().ByName("entries")).List()
		entries.Append(protoreflect.ValueOfMessage(p2d1TargetMessage(t, schema, 7)))
		wire := p2d1Encode(t, schema, valid, ctx)
		if want := mustHex(t, "7b0000a14601014c0107"); !bytes.Equal(wire, want) {
			t.Fatalf("value-level required list wire = %x, want %x", wire, want)
		}
		decoded := p2d1Decode(t, schema, wire, ctx)
		value := subMessageField(decoded.Message.ProtoReflect(), "required_list_ie")
		gotEntries := repeatedField(value, "entries")
		if gotEntries.Len() != 1 {
			t.Fatalf("decoded required list length = %d, want 1", gotEntries.Len())
		}
	})
}

func TestPhase2D1ScopeResolution(t *testing.T) {
	schema := loadPhase2D1Fixture(t)
	rule, ok := schema.Rule("R-P2D1-TARGET-CROSS-MSG")
	if !ok || rule.Condition == nil || len(rule.Condition.Bindings) != 1 {
		t.Fatal("R-P2D1-TARGET-CROSS-MSG is missing its single binding")
	}
	expr := rule.Condition.Bindings[0].Expr

	parent := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
	p2d1SetSource(t, parent, "source", 1, 1)
	child := p2d1TargetMessage(t, schema, 9)

	ctx := &evalContext{schema: schema, direction: directionMSToNetwork, context: p2d1UplinkContext(false)}
	ctx.pushScope(parent)
	ctx.pushScope(child)
	ok, err := schema.evaluateExpression(expr, child, ctx)
	if err != nil {
		t.Fatalf("evaluate expression with ancestor scope: %v", err)
	}
	if !ok {
		t.Fatal("expression with ancestor scope evaluated false, want true")
	}

	ctx = &evalContext{schema: schema, direction: directionMSToNetwork, context: p2d1UplinkContext(false)}
	if _, err := schema.evaluateExpression(expr, child, ctx); !IsCode(err, ErrUnsupportedRule) {
		t.Fatalf("expression without an active SourceIE scope = %v, want ErrUnsupportedRule", err)
	}

	ctx = &evalContext{schema: schema, direction: directionMSToNetwork, context: p2d1UplinkContext(false)}
	ctx.pushScope(parent)
	if ok, err := schema.evaluateExpression(expr, parent, ctx); err != nil || !ok {
		t.Fatalf("expression with the current NAS message scope = (%v, %v), want (true, nil)", ok, err)
	}
}

func TestPhase2D1ConditionOperandValidation(t *testing.T) {
	base := loadPhase2D1Fixture(t)
	raw := phase2d1Bytes(t)

	mutateOperand := func(t *testing.T, mutate func(t *testing.T, field protoreflect.Message)) []byte {
		t.Helper()
		return mutateDescriptorFileOption(t, base, raw, phase2d1FixtureSchemaFile, func(meta protoreflect.Message) {
			rule := schemaRule(t, meta, "R-P2D1-TARGET-CROSS-MSG")
			condition := rule.Mutable(dynamicField(t, rule, "condition")).Message()
			bindings := condition.Mutable(dynamicField(t, condition, "bindings")).List()
			binding := bindings.Get(0).Message()
			expression := binding.Mutable(dynamicField(t, binding, "expression")).Message()
			operand := expression.Mutable(dynamicField(t, expression, "operand")).Message()
			field := operand.Mutable(dynamicField(t, operand, "field")).Message()
			mutate(t, field)
		})
	}

	t.Run("explicit reference to a non-scalar field is rejected at Load", func(t *testing.T) {
		mutated := mutateOperand(t, func(t *testing.T, field protoreflect.Message) {
			setDynamicString(t, field, "message", "nascodec.test.p2d1.v1.UnrelatedMessage")
			setDynamicString(t, field, "field", "payload")
		})
		if _, err := Load(mutated); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("Load with non-scalar condition field = %v, want ErrInvalidDescriptor", err)
		}
	})

	t.Run("unknown field in an explicit reference is rejected at Load", func(t *testing.T) {
		mutated := mutateOperand(t, func(t *testing.T, field protoreflect.Message) {
			setDynamicString(t, field, "field", "does_not_exist")
		})
		if _, err := Load(mutated); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("Load with unknown condition field = %v, want ErrInvalidDescriptor", err)
		}
	})

	t.Run("unknown referenced message is rejected at Load", func(t *testing.T) {
		mutated := mutateOperand(t, func(t *testing.T, field protoreflect.Message) {
			setDynamicString(t, field, "message", "nascodec.test.p2d1.v1.DoesNotExist")
			setDynamicString(t, field, "field", "mode")
		})
		if _, err := Load(mutated); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("Load with unknown condition message = %v, want ErrInvalidDescriptor", err)
		}
	})

	t.Run("invalid binding scope is rejected at Load", func(t *testing.T) {
		mutated := mutateDescriptorFileOption(t, base, raw, phase2d1FixtureSchemaFile, func(meta protoreflect.Message) {
			rule := schemaRule(t, meta, "R-P2D1-TARGET-CROSS-MSG")
			condition := rule.Mutable(dynamicField(t, rule, "condition")).Message()
			bindings := condition.Mutable(dynamicField(t, condition, "bindings")).List()
			binding := bindings.Get(0).Message()
			binding.Set(dynamicField(t, binding, "scope"), protoreflect.ValueOfEnum(0))
		})
		if _, err := Load(mutated); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("Load with invalid binding scope = %v, want ErrInvalidDescriptor", err)
		}
	})

	t.Run("contextual field reference type is checked at evaluation time", func(t *testing.T) {
		mutated := mutateOperand(t, func(t *testing.T, field protoreflect.Message) {
			setDynamicString(t, field, "message", "")
			setDynamicString(t, field, "field", "required_repeated")
		})
		schema, err := Load(mutated)
		if err != nil {
			t.Fatalf("Load contextual-type fixture: %v", err)
		}
		msg := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1AppendTargets(t, schema, msg, "required_repeated", 1)
		p2d1SetTarget(t, schema, msg, "target", 1)
		if _, err := schema.Encode(msg.Interface(), EncodeOptions{Context: p2d1UplinkContext(false)}); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("encode with contextual non-scalar field = %v, want ErrInvalidDescriptor", err)
		}
		if _, err := schema.Decode(mustHex(t, "7b0000a1420101460101"), DecodeOptions{Context: p2d1UplinkContext(false)}); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("decode with contextual non-scalar field = %v, want ErrInvalidDescriptor", err)
		}
	})

	t.Run("sequence predecessor remains an explicit unsupported operand", func(t *testing.T) {
		rule, ok := base.Rule("R-P2D1-SEQUENCE")
		if !ok || rule.Condition == nil || len(rule.Condition.Bindings) != 1 {
			t.Fatal("R-P2D1-SEQUENCE is missing from the synthetic fixture")
		}
		operand := rule.Condition.Bindings[0].Expr.Operand
		if operand == nil || operand.Kind != operandKindSequencePredecessor {
			t.Fatalf("sequence rule operand = %+v, want sequence predecessor", operand)
		}
		msg := p2d1Message(t, base, "nascodec.test.p2d1.v1.Phase2D1SequenceMessage")
		p2d1SetTarget(t, base, msg, "sequence_operand", 1)
		if _, err := base.Encode(msg.Interface(), EncodeOptions{}); !IsCode(err, ErrUnsupportedRule) {
			t.Fatalf("encode with sequence operand = %v, want ErrUnsupportedRule", err)
		}
		if _, err := base.Decode(mustHex(t, "7b0000a4490101"), DecodeOptions{}); !IsCode(err, ErrUnsupportedRule) {
			t.Fatalf("decode with sequence operand = %v, want ErrUnsupportedRule", err)
		}
	})

	t.Run("consistency rule is checked on the live field instance", func(t *testing.T) {
		headerOnly := p2d1Message(t, base, "nascodec.test.p2d1.v1.Phase2D1ConsistencyMessage")
		if _, err := base.Encode(headerOnly.Interface(), EncodeOptions{}); err != nil {
			t.Fatalf("encode message without the bound field: %v", err)
		}
		p2d1Decode(t, base, mustHex(t, "7b0000a5"), nil)

		withField := p2d1Message(t, base, "nascodec.test.p2d1.v1.Phase2D1ConsistencyMessage")
		p2d1SetTarget(t, base, withField, "consistent_ie", 1)
		if _, err := base.Encode(withField.Interface(), EncodeOptions{}); !IsCode(err, ErrUnsupportedRule) {
			t.Fatalf("encode with present consistency field = %v, want ErrUnsupportedRule", err)
		}
		if _, err := base.Decode(mustHex(t, "7b0000a54d0101"), DecodeOptions{}); !IsCode(err, ErrUnsupportedRule) {
			t.Fatalf("decode with present consistency field = %v, want ErrUnsupportedRule", err)
		}
	})
}
