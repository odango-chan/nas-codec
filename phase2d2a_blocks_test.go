package nascodec

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

const phase2d2aBlocksFixtureDescriptorPath = "testdata/schema/phase2d2a_blocks.descriptor.pb"

func loadPhase2D2ABlocksFixture(t *testing.T) *Schema {
	t.Helper()
	raw, err := os.ReadFile(phase2d2aBlocksFixtureDescriptorPath)
	if err != nil {
		t.Fatalf("read phase2d2a blocks fixture descriptor: %v", err)
	}
	schema, err := Load(raw, LoadOptions{})
	if err != nil {
		t.Fatalf("load phase2d2a blocks fixture descriptor: %v", err)
	}
	return schema
}

func p2d2abMessage(t *testing.T, schema *Schema) protoreflect.Message {
	t.Helper()
	mt, ok := schema.MessageByFullName("nascodec.test.p2d2ab.v1.P2D2ABMessage")
	if !ok {
		t.Fatal("schema has no synthetic P2D2ABMessage")
	}
	msg := dynamicpb.NewMessage(mt.Desc)
	fields := msg.Descriptor().Fields()
	set := func(name protoreflect.Name, v protoreflect.Value) {
		fd := fields.ByName(name)
		if fd == nil {
			t.Fatalf("P2D2ABMessage has no header field %s", name)
		}
		msg.Set(fd, v)
	}
	set("extended_protocol_discriminator", protoreflect.ValueOfEnum(protoreflect.EnumNumber(mt.Meta.ExtendedProtocolDiscriminator)))
	set("session_identity", protoreflect.ValueOfUint32(0))
	set("procedure_transaction_identity", protoreflect.ValueOfUint32(0))
	set("message_type", protoreflect.ValueOfEnum(protoreflect.EnumNumber(mt.Meta.MessageTypeCode)))
	return msg
}

func p2d2abSetElement(t *testing.T, msg protoreflect.Message, fieldName string, values map[string]uint32) {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil || fd.Kind() != protoreflect.MessageKind || fd.IsList() {
		t.Fatalf("%s is not a singular message field", fieldName)
	}
	child := msg.Mutable(fd).Message()
	fields := child.Descriptor().Fields()
	for name, value := range values {
		cfd := fields.ByName(protoreflect.Name(name))
		if cfd == nil {
			t.Fatalf("element %s has no field %s", child.Descriptor().FullName(), name)
		}
		child.Set(cfd, protoreflect.ValueOfUint32(value))
	}
}

func p2d2abContext(overrides map[string]bool) map[string]bool {
	ctx := map[string]bool{}
	for k, v := range overrides {
		ctx[k] = v
	}
	return ctx
}

// TestPhase2D2AConditionalBlockBindingScope covers conditional-block binding
// scope and target selection in both operations.
func TestPhase2D2AConditionalBlockBindingScope(t *testing.T) {
	schema := loadPhase2D2ABlocksFixture(t)
	const header = "7c0000b5"
	values := map[string]uint32{"base": 0xA1, "gated": 0x55}
	baseValues := map[string]uint32{"base": 0xA1}

	t.Run("Decode-only binding apply on Decode and is skipped on Encode", func(t *testing.T) {
		t.Run("Decode true decodes the block", func(t *testing.T) {
			msg, err := schema.Decode(mustHex(t, header+"6102a155"),
				DecodeOptions{Context: p2d2abContext(map[string]bool{"p2d2ab_decode_only": true})})
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			assertP2D2ABElementPresent(t, msg.Message.ProtoReflect(), "decode_only_ie", "gated", true)
		})
		t.Run("Decode false skips the block", func(t *testing.T) {
			msg, err := schema.Decode(mustHex(t, header+"6101a1"),
				DecodeOptions{Context: p2d2abContext(map[string]bool{"p2d2ab_decode_only": false})})
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			assertP2D2ABElementPresent(t, msg.Message.ProtoReflect(), "decode_only_ie", "gated", false)
		})
		t.Run("Decode without context fails closed", func(t *testing.T) {
			_, err := schema.Decode(mustHex(t, header+"6101a1"), DecodeOptions{})
			if !IsCode(err, ErrMissingContext) {
				t.Fatalf("Decode without p2d2ab_decode_only = %v, want MISSING_CONTEXT", err)
			}
		})
		t.Run("Encode does not execute the Decode-only binding", func(t *testing.T) {
			msg := p2d2abMessage(t, schema)
			p2d2abSetElement(t, msg, "decode_only_ie", values)
			_, err := schema.Encode(msg.Interface(), EncodeOptions{})
			p2d2abRequireBlockScopeError(t, err, "R-P2D2AB-DECODE-ONLY")
		})
	})

	t.Run("Encode-only binding applies on Encode and is skipped on Decode", func(t *testing.T) {
		t.Run("Encode missing context fails closed", func(t *testing.T) {
			msg := p2d2abMessage(t, schema)
			p2d2abSetElement(t, msg, "encode_only_ie", values)
			if _, err := schema.Encode(msg.Interface(), EncodeOptions{}); !IsCode(err, ErrMissingContext) {
				t.Fatalf("Encode without p2d2ab_encode_only = %v, want MISSING_CONTEXT", err)
			}
		})
		t.Run("Encode false skips the block", func(t *testing.T) {
			msg := p2d2abMessage(t, schema)
			p2d2abSetElement(t, msg, "encode_only_ie", baseValues)
			wire, err := schema.Encode(msg.Interface(), EncodeOptions{
				Context: p2d2abContext(map[string]bool{"p2d2ab_encode_only": false}),
			})
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			if want := mustHex(t, header+"6201a1"); !bytes.Equal(wire, want) {
				t.Fatalf("Encode wire = %x, want %x", wire, want)
			}
		})
		t.Run("Encode false with a present block field fails", func(t *testing.T) {
			msg := p2d2abMessage(t, schema)
			p2d2abSetElement(t, msg, "encode_only_ie", values)
			_, err := schema.Encode(msg.Interface(), EncodeOptions{
				Context: p2d2abContext(map[string]bool{"p2d2ab_encode_only": false}),
			})
			p2d2abRequireSkippedBlockError(t, err, "R-P2D2AB-ENCODE-ONLY")
		})
		t.Run("Encode true encodes the block", func(t *testing.T) {
			msg := p2d2abMessage(t, schema)
			p2d2abSetElement(t, msg, "encode_only_ie", values)
			wire, err := schema.Encode(msg.Interface(), EncodeOptions{
				Context: p2d2abContext(map[string]bool{"p2d2ab_encode_only": true}),
			})
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			if want := mustHex(t, header+"6202a155"); !bytes.Equal(wire, want) {
				t.Fatalf("Encode wire = %x, want %x", wire, want)
			}
		})
		t.Run("Decode does not execute the Encode-only binding", func(t *testing.T) {
			for _, tc := range []struct {
				name string
				ctx  map[string]bool
			}{
				{"missing context", nil},
				{"true", map[string]bool{"p2d2ab_encode_only": true}},
			} {
				t.Run(tc.name, func(t *testing.T) {
					_, err := schema.Decode(mustHex(t, header+"6202a155"), DecodeOptions{Context: tc.ctx})
					p2d2abRequireBlockScopeError(t, err, "R-P2D2AB-ENCODE-ONLY")
				})
			}
		})
	})

	t.Run("BOTH binding applies in both operations", func(t *testing.T) {
		t.Run("Encode false skips and Decode false skips", func(t *testing.T) {
			ctx := p2d2abContext(map[string]bool{"p2d2ab_both": false})
			msg := p2d2abMessage(t, schema)
			p2d2abSetElement(t, msg, "both_ie", baseValues)
			wire, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx})
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			if want := mustHex(t, header+"6301a1"); !bytes.Equal(wire, want) {
				t.Fatalf("Encode wire = %x, want %x", wire, want)
			}
			decoded, err := schema.Decode(mustHex(t, header+"6301a1"), DecodeOptions{Context: ctx})
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			assertP2D2ABElementPresent(t, decoded.Message.ProtoReflect(), "both_ie", "gated", false)
		})
		t.Run("Encode false with a present block field fails", func(t *testing.T) {
			msg := p2d2abMessage(t, schema)
			p2d2abSetElement(t, msg, "both_ie", values)
			_, err := schema.Encode(msg.Interface(), EncodeOptions{
				Context: p2d2abContext(map[string]bool{"p2d2ab_both": false}),
			})
			p2d2abRequireSkippedBlockError(t, err, "R-P2D2AB-BOTH")
		})
		t.Run("Decode true decodes the block", func(t *testing.T) {
			ctx := p2d2abContext(map[string]bool{"p2d2ab_both": true})
			decoded, err := schema.Decode(mustHex(t, header+"6302a155"), DecodeOptions{Context: ctx})
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			assertP2D2ABElementPresent(t, decoded.Message.ProtoReflect(), "both_ie", "gated", true)
		})
		t.Run("Encode true encodes the block", func(t *testing.T) {
			msg := p2d2abMessage(t, schema)
			p2d2abSetElement(t, msg, "both_ie", values)
			wire, err := schema.Encode(msg.Interface(), EncodeOptions{
				Context: p2d2abContext(map[string]bool{"p2d2ab_both": true}),
			})
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			if want := mustHex(t, header+"6302a155"); !bytes.Equal(wire, want) {
				t.Fatalf("Encode wire = %x, want %x", wire, want)
			}
		})
		t.Run("missing context fails in both operations", func(t *testing.T) {
			msg := p2d2abMessage(t, schema)
			p2d2abSetElement(t, msg, "both_ie", values)
			if _, err := schema.Encode(msg.Interface(), EncodeOptions{}); !IsCode(err, ErrMissingContext) {
				t.Fatalf("Encode without p2d2ab_both = %v, want MISSING_CONTEXT", err)
			}
			if _, err := schema.Decode(mustHex(t, header+"6301a1"), DecodeOptions{}); !IsCode(err, ErrMissingContext) {
				t.Fatalf("Decode without p2d2ab_both = %v, want MISSING_CONTEXT", err)
			}
		})
	})

	t.Run("multi-binding mixed scope evaluates only bindings in scope", func(t *testing.T) {
		// The block contains mixed_a (Encode-only binding) and mixed_b
		// (Decode-only binding). Each operation has one applicable binding;
		// the context key of the other binding is deliberately absent. A
		// missing-context error would prove the inapplicable binding was
		// wrongly evaluated.
		t.Run("Decode true uses the Decode-only binding", func(t *testing.T) {
			decoded, err := schema.Decode(mustHex(t, header+"6403a11122"),
				DecodeOptions{Context: p2d2abContext(map[string]bool{"p2d2ab_mixed_b": true})})
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			assertP2D2ABElementPresent(t, decoded.Message.ProtoReflect(), "mixed_ie", "mixed_a", true)
			assertP2D2ABElementPresent(t, decoded.Message.ProtoReflect(), "mixed_ie", "mixed_b", true)
		})
		t.Run("Decode false skips the block", func(t *testing.T) {
			decoded, err := schema.Decode(mustHex(t, header+"6401a1"),
				DecodeOptions{Context: p2d2abContext(map[string]bool{"p2d2ab_mixed_b": false})})
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			assertP2D2ABElementPresent(t, decoded.Message.ProtoReflect(), "mixed_ie", "mixed_a", false)
			assertP2D2ABElementPresent(t, decoded.Message.ProtoReflect(), "mixed_ie", "mixed_b", false)
		})
		t.Run("Encode false uses the Encode-only binding", func(t *testing.T) {
			msg := p2d2abMessage(t, schema)
			p2d2abSetElement(t, msg, "mixed_ie", baseValues)
			wire, err := schema.Encode(msg.Interface(), EncodeOptions{
				Context: p2d2abContext(map[string]bool{"p2d2ab_mixed_a": false}),
			})
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			if want := mustHex(t, header+"6401a1"); !bytes.Equal(wire, want) {
				t.Fatalf("Encode wire = %x, want %x", wire, want)
			}
		})
		t.Run("Encode false with present block fields fails", func(t *testing.T) {
			msg := p2d2abMessage(t, schema)
			p2d2abSetElement(t, msg, "mixed_ie", map[string]uint32{"base": 0xA1, "mixed_a": 0x11, "mixed_b": 0x22})
			_, err := schema.Encode(msg.Interface(), EncodeOptions{
				Context: p2d2abContext(map[string]bool{"p2d2ab_mixed_a": false}),
			})
			p2d2abRequireSkippedBlockError(t, err, "R-P2D2AB-MIXED")
		})
		t.Run("Encode true uses the Encode-only binding and encodes the block", func(t *testing.T) {
			msg := p2d2abMessage(t, schema)
			p2d2abSetElement(t, msg, "mixed_ie", map[string]uint32{"base": 0xA1, "mixed_a": 0x11, "mixed_b": 0x22})
			wire, err := schema.Encode(msg.Interface(), EncodeOptions{
				Context: p2d2abContext(map[string]bool{"p2d2ab_mixed_a": true}),
			})
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			if want := mustHex(t, header+"6403a11122"); !bytes.Equal(wire, want) {
				t.Fatalf("Encode wire = %x, want %x", wire, want)
			}
		})
	})

	t.Run("binding must match the block fields and element message", func(t *testing.T) {
		t.Run("field mismatch fails closed without evaluating the expression", func(t *testing.T) {
			msg := p2d2abMessage(t, schema)
			p2d2abSetElement(t, msg, "mismatch_ie", map[string]uint32{"base": 0xA1, "other": 0x33, "target": 0x44})
			_, err := schema.Encode(msg.Interface(), EncodeOptions{})
			p2d2abRequireBlockTargetError(t, err, "R-P2D2AB-MISMATCH")
			_, err = schema.Decode(mustHex(t, header+"6502a133"), DecodeOptions{})
			p2d2abRequireBlockTargetError(t, err, "R-P2D2AB-MISMATCH")
		})
		t.Run("message mismatch fails closed without evaluating the expression", func(t *testing.T) {
			msg := p2d2abMessage(t, schema)
			p2d2abSetElement(t, msg, "mismatch_msg_ie", map[string]uint32{"base": 0xA1, "target": 0x44})
			_, err := schema.Encode(msg.Interface(), EncodeOptions{})
			p2d2abRequireBlockTargetError(t, err, "R-P2D2AB-MISMATCH-MSG")
			_, err = schema.Decode(mustHex(t, header+"6601a1"), DecodeOptions{})
			p2d2abRequireBlockTargetError(t, err, "R-P2D2AB-MISMATCH-MSG")
		})
	})
}

func assertP2D2ABElementPresent(t *testing.T, msg protoreflect.Message, ieField, elementField string, want bool) {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(ieField))
	if fd == nil {
		t.Fatalf("message has no IE field %s", ieField)
	}
	if !msg.Has(fd) {
		t.Fatalf("IE field %s is absent", ieField)
	}
	elem := msg.Get(fd).Message()
	efd := elem.Descriptor().Fields().ByName(protoreflect.Name(elementField))
	if efd == nil {
		t.Fatalf("element has no field %s", elementField)
	}
	if got := elem.Has(efd); got != want {
		t.Errorf("element field %s presence = %v, want %v", elementField, got, want)
	}
}

func p2d2abRequireBlockScopeError(t *testing.T, err error, ruleID string) {
	t.Helper()
	if !IsCode(err, ErrUnsupportedRule) {
		t.Fatalf("error = %v, want UNSUPPORTED_RULE", err)
	}
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("error is not a structured engine error: %v", err)
	}
	if e.RuleID != ruleID {
		t.Errorf("error rule id = %q, want %q", e.RuleID, ruleID)
	}
	if !strings.Contains(err.Error(), "no binding whose scope covers this operation") {
		t.Errorf("error does not report the inapplicable scope: %v", err)
	}
	if IsCode(err, ErrMissingContext) {
		t.Errorf("inapplicable binding was evaluated: %v", err)
	}
}

func p2d2abRequireBlockTargetError(t *testing.T, err error, ruleID string) {
	t.Helper()
	if !IsCode(err, ErrUnsupportedRule) {
		t.Fatalf("error = %v, want UNSUPPORTED_RULE", err)
	}
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("error is not a structured engine error: %v", err)
	}
	if e.RuleID != ruleID {
		t.Errorf("error rule id = %q, want %q", e.RuleID, ruleID)
	}
	if !strings.Contains(err.Error(), "no binding for the fields inside the block") {
		t.Errorf("error does not report the missing block binding: %v", err)
	}
}

func p2d2abRequireSkippedBlockError(t *testing.T, err error, ruleID string) {
	t.Helper()
	if !IsCode(err, ErrConditionViolation) {
		t.Fatalf("error = %v, want CONDITION_VIOLATION", err)
	}
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("error is not a structured engine error: %v", err)
	}
	if e.RuleID != ruleID {
		t.Errorf("error rule id = %q, want %q", e.RuleID, ruleID)
	}
	if !strings.Contains(err.Error(), "field is present inside a conditional block whose condition is false for Encode") {
		t.Errorf("error does not report the skipped block presence: %v", err)
	}
}
