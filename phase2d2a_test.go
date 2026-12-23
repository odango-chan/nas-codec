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

const phase2d2aFixtureDescriptorPath = "testdata/schema/phase2d2a.descriptor.pb"

func loadPhase2D2AFixture(t *testing.T) *Schema {
	t.Helper()
	raw, err := os.ReadFile(phase2d2aFixtureDescriptorPath)
	if err != nil {
		t.Fatalf("read phase2d2a fixture descriptor: %v", err)
	}
	schema, err := Load(raw, LoadOptions{})
	if err != nil {
		t.Fatalf("load phase2d2a fixture descriptor: %v", err)
	}
	return schema
}

func phase2d2aBytes(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile(phase2d2aFixtureDescriptorPath)
	if err != nil {
		t.Fatalf("read phase2d2a fixture descriptor: %v", err)
	}
	return raw
}

func p2d2aContext(overrides map[string]bool) map[string]bool {
	ctx := map[string]bool{
		"p2d2a_cond":          false,
		"p2d2a_cond_list":     false,
		"p2d2a_cond_required": false,
		"p2d2a_encode_only":   false,
	}
	for k, v := range overrides {
		ctx[k] = v
	}
	return ctx
}

func p2d2aMessage(t *testing.T, schema *Schema, fullName string) protoreflect.Message {
	t.Helper()
	mt, ok := schema.MessageByFullName(protoreflect.FullName(fullName))
	if !ok {
		t.Fatalf("schema has no synthetic message %s", fullName)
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

func p2d2aTarget(t *testing.T, schema *Schema, value uint32) protoreflect.Message {
	t.Helper()
	md, err := schema.resolveMessage("nascodec.test.p2d2a.v1.P2D2ATarget")
	if err != nil {
		t.Fatalf("resolve P2D2ATarget: %v", err)
	}
	child := dynamicpb.NewMessage(md)
	child.Set(md.Fields().ByName("value"), protoreflect.ValueOfUint32(value))
	return child
}

func p2d2aSetTarget(t *testing.T, schema *Schema, msg protoreflect.Message, fieldName string, value uint32) {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil || fd.Kind() != protoreflect.MessageKind || fd.IsList() {
		t.Fatalf("field %s is not a singular message field", fieldName)
	}
	msg.Set(fd, protoreflect.ValueOfMessage(p2d2aTarget(t, schema, value)))
}

func p2d2aAppendTargets(t *testing.T, schema *Schema, msg protoreflect.Message, fieldName string, values ...uint32) {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil || !fd.IsList() {
		t.Fatalf("field %s is not a repeated field", fieldName)
	}
	list := msg.Mutable(fd).List()
	for _, value := range values {
		list.Append(protoreflect.ValueOfMessage(p2d2aTarget(t, schema, value)))
	}
}

func p2d2aSetParameters(t *testing.T, schema *Schema, msg protoreflect.Message, types ...uint32) {
	t.Helper()
	md, err := schema.resolveMessage("nascodec.test.p2d2a.v1.P2D2AParameter")
	if err != nil {
		t.Fatalf("resolve P2D2AParameter: %v", err)
	}
	fd := msg.Descriptor().Fields().ByName("parameters")
	if fd == nil || !fd.IsList() {
		t.Fatal("P2D2APairingMessage has no repeated parameters field")
	}
	list := msg.Mutable(fd).List()
	for _, typ := range types {
		elem := dynamicpb.NewMessage(md)
		elem.Set(md.Fields().ByName("parameter_type"), protoreflect.ValueOfUint32(typ))
		elem.Set(md.Fields().ByName("value"), protoreflect.ValueOfUint32(0))
		list.Append(protoreflect.ValueOfMessage(elem))
	}
}

func p2d2aRequireCode(t *testing.T, err error, code ErrorCode, ruleID, field, message string) {
	t.Helper()
	if !IsCode(err, code) {
		t.Fatalf("error = %v, want code %s", err, code)
	}
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("error is not a structured engine error: %v", err)
	}
	if ruleID != "" && e.RuleID != ruleID {
		t.Errorf("error rule id = %q, want %q", e.RuleID, ruleID)
	}
	if field != "" && !strings.Contains(err.Error(), field) {
		t.Errorf("error does not name field %q: %v", field, err)
	}
	if message != "" && !strings.Contains(err.Error(), message) {
		t.Errorf("error does not name message %q: %v", message, err)
	}
}

// TestPhase2D2AConditionalPresenceMatrix covers the four
// (condition, presence) states for an ordinary conditional field in both
// Decode and Encode.
func TestPhase2D2AConditionalPresenceMatrix(t *testing.T) {
	schema := loadPhase2D2AFixture(t)
	const header = "7a0000b1"
	const withField = header + "410101"

	cases := []struct {
		name      string
		condition bool
		present   bool
		wantCode  ErrorCode
	}{
		{"TRUE/Present", true, true, ""},
		{"TRUE/Absent", true, false, ""},
		{"FALSE/Present", false, true, ""},
		{"FALSE/Absent", false, false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := p2d2aContext(map[string]bool{"p2d2a_cond": tc.condition})

			msg := p2d2aMessage(t, schema, "nascodec.test.p2d2a.v1.P2D2AMessage")
			if tc.present {
				p2d2aSetTarget(t, schema, msg, "cond_ie", 1)
			}
			encoded, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx})
			if tc.wantCode == "" {
				if err != nil {
					t.Fatalf("Encode: %v", err)
				}
				wantWire := mustHex(t, header)
				if tc.present {
					wantWire = mustHex(t, withField)
				}
				if !bytes.Equal(encoded, wantWire) {
					t.Fatalf("Encode wire = %x, want %x", encoded, wantWire)
				}
				decoded, err := schema.Decode(encoded, DecodeOptions{Context: ctx})
				if err != nil {
					t.Fatalf("Decode of encoded wire: %v", err)
				}
				fd := decoded.Message.ProtoReflect().Descriptor().Fields().ByName("cond_ie")
				if got := decoded.Message.ProtoReflect().Has(fd); got != tc.present {
					t.Errorf("decoded cond_ie presence = %v, want %v", got, tc.present)
				}
			} else {
				p2d2aRequireCode(t, err, tc.wantCode, "R-P2D2A-COND", "cond_ie", "P2D2AMessage")
			}

			wire := mustHex(t, header)
			if tc.present {
				wire = mustHex(t, withField)
			}
			decoded, err := schema.Decode(wire, DecodeOptions{Context: ctx})
			if tc.wantCode == "" {
				if err != nil {
					t.Fatalf("Decode: %v", err)
				}
				fd := decoded.Message.ProtoReflect().Descriptor().Fields().ByName("cond_ie")
				if got := decoded.Message.ProtoReflect().Has(fd); got != tc.present {
					t.Errorf("decoded cond_ie presence = %v, want %v", got, tc.present)
				}
			} else {
				p2d2aRequireCode(t, err, tc.wantCode, "R-P2D2A-COND", "cond_ie", "P2D2AMessage")
			}
		})
	}
}

// TestPhase2D2AConditionalRepeatedPresence applies the same four-state matrix
// to a repeated conditional field.
func TestPhase2D2AConditionalRepeatedPresence(t *testing.T) {
	schema := loadPhase2D2AFixture(t)
	const header = "7a0000b1"
	const withField = header + "420101"

	cases := []struct {
		name      string
		condition bool
		present   bool
		wantCode  ErrorCode
	}{
		{"TRUE/Present", true, true, ""},
		{"TRUE/Absent", true, false, ""},
		{"FALSE/Present", false, true, ""},
		{"FALSE/Absent", false, false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := p2d2aContext(map[string]bool{"p2d2a_cond_list": tc.condition})
			msg := p2d2aMessage(t, schema, "nascodec.test.p2d2a.v1.P2D2AMessage")
			if tc.present {
				p2d2aAppendTargets(t, schema, msg, "cond_repeated", 1)
			}
			_, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx})
			if tc.wantCode == "" {
				if err != nil {
					t.Fatalf("Encode: %v", err)
				}
			} else {
				p2d2aRequireCode(t, err, tc.wantCode, "R-P2D2A-COND-LIST", "cond_repeated", "P2D2AMessage")
			}

			wire := mustHex(t, header)
			if tc.present {
				wire = mustHex(t, withField)
			}
			decoded, err := schema.Decode(wire, DecodeOptions{Context: ctx})
			if tc.wantCode == "" {
				if err != nil {
					t.Fatalf("Decode: %v", err)
				}
				fd := decoded.Message.ProtoReflect().Descriptor().Fields().ByName("cond_repeated")
				if got := decoded.Message.ProtoReflect().Get(fd).List().Len(); (got > 0) != tc.present {
					t.Errorf("decoded cond_repeated presence = %v, want %v", got > 0, tc.present)
				}
			} else {
				p2d2aRequireCode(t, err, tc.wantCode, "R-P2D2A-COND-LIST", "cond_repeated", "P2D2AMessage")
			}
		})
	}
}

// TestPhase2D2ARepeatedRequiredRegression preserves the existing
// REPEATED_REQUIRED semantics for unconditional and conditional lists.
func TestPhase2D2ARepeatedRequiredRegression(t *testing.T) {
	schema := loadPhase2D2AFixture(t)

	t.Run("unconditional required repeated rejects zero elements", func(t *testing.T) {
		msg := p2d2aMessage(t, schema, "nascodec.test.p2d2a.v1.P2D2ARepeatedMessage")
		if _, err := schema.Encode(msg.Interface(), EncodeOptions{}); !IsCode(err, ErrMissingMandatory) {
			t.Fatalf("Encode zero elements = %v, want MISSING_MANDATORY", err)
		}
		if _, err := schema.Decode(mustHex(t, "7a0000b4"), DecodeOptions{}); !IsCode(err, ErrMissingMandatory) {
			t.Fatalf("Decode zero elements = %v, want MISSING_MANDATORY", err)
		}

		valid := p2d2aMessage(t, schema, "nascodec.test.p2d2a.v1.P2D2ARepeatedMessage")
		p2d2aAppendTargets(t, schema, valid, "required_repeated", 1)
		wire, err := schema.Encode(valid.Interface(), EncodeOptions{})
		if err != nil {
			t.Fatalf("Encode one element: %v", err)
		}
		if want := mustHex(t, "7a0000b4440101"); !bytes.Equal(wire, want) {
			t.Fatalf("Encode one element = %x, want %x", wire, want)
		}
		if _, err := schema.Decode(wire, DecodeOptions{}); err != nil {
			t.Fatalf("Decode one element: %v", err)
		}
	})

	cases := []struct {
		name      string
		condition bool
		present   bool
		wantCode  ErrorCode
	}{
		{"TRUE/Present", true, true, ""},
		{"TRUE/Absent", true, false, ""},
		{"FALSE/Present", false, true, ""},
		{"FALSE/Absent", false, false, ""},
	}
	for _, tc := range cases {
		t.Run("conditional "+tc.name, func(t *testing.T) {
			ctx := p2d2aContext(map[string]bool{"p2d2a_cond_required": tc.condition})
			msg := p2d2aMessage(t, schema, "nascodec.test.p2d2a.v1.P2D2AMessage")
			if tc.present {
				p2d2aAppendTargets(t, schema, msg, "conditional_required_repeated", 1)
			}
			_, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx})
			if tc.wantCode == "" {
				if err != nil {
					t.Fatalf("Encode: %v", err)
				}
			} else {
				p2d2aRequireCode(t, err, tc.wantCode, "R-P2D2A-COND-REQUIRED", "conditional_required_repeated", "P2D2AMessage")
			}

			wire := "7a0000b1"
			if tc.present {
				wire += "430101"
			}
			_, err = schema.Decode(mustHex(t, wire), DecodeOptions{Context: ctx})
			if tc.wantCode == "" {
				if err != nil {
					t.Fatalf("Decode: %v", err)
				}
			} else {
				p2d2aRequireCode(t, err, tc.wantCode, "R-P2D2A-COND-REQUIRED", "conditional_required_repeated", "P2D2AMessage")
			}
		})
	}
}

// TestPhase2D2AUnconditionalFieldBehavior proves that adding conditional
// presence does not change fields that carry no condition.
func TestPhase2D2AUnconditionalFieldBehavior(t *testing.T) {
	schema := loadPhase2D2AFixture(t)
	for _, present := range []bool{false, true} {
		msg := p2d2aMessage(t, schema, "nascodec.test.p2d2a.v1.P2D2AMessage")
		wireHex := "7a0000b1"
		if present {
			p2d2aSetTarget(t, schema, msg, "plain_optional", 1)
			wireHex += "460101"
		}
		wire, err := schema.Encode(msg.Interface(), EncodeOptions{Context: p2d2aContext(nil)})
		if err != nil {
			t.Fatalf("Encode present=%v: %v", present, err)
		}
		if want := mustHex(t, wireHex); !bytes.Equal(wire, want) {
			t.Fatalf("Encode present=%v = %x, want %x", present, wire, want)
		}
		if _, err := schema.Decode(wire, DecodeOptions{Context: p2d2aContext(nil)}); err != nil {
			t.Fatalf("Decode present=%v: %v", present, err)
		}
	}
}

// TestPhase2D2AConditionScopeAndContext covers a binding whose scope excludes
// Decode and the fail-closed handling of a caller context key that is absent.
func TestPhase2D2AConditionScopeAndContext(t *testing.T) {
	schema := loadPhase2D2AFixture(t)
	const header = "7a0000b1"
	const withEncodeOnly = header + "450101"

	t.Run("Encode-only scope is skipped on Decode", func(t *testing.T) {
		// The Encode-scoped key is not supplied at all: Decode must not
		// evaluate that binding, whether the field is present or absent.
		ctx := map[string]bool{
			"p2d2a_cond":          false,
			"p2d2a_cond_list":     false,
			"p2d2a_cond_required": false,
		}
		for _, wireHex := range []string{header, withEncodeOnly} {
			if _, err := schema.Decode(mustHex(t, wireHex), DecodeOptions{Context: ctx}); err != nil {
				t.Fatalf("Decode %s: %v", wireHex, err)
			}
		}
	})

	t.Run("Encode does not require external context for field presence", func(t *testing.T) {
		msg := p2d2aMessage(t, schema, "nascodec.test.p2d2a.v1.P2D2AMessage")
		for name, context := range map[string]map[string]bool{
			"missing": nil,
			"true":    p2d2aContext(map[string]bool{"p2d2a_encode_only": true}),
			"false":   p2d2aContext(map[string]bool{"p2d2a_encode_only": false}),
		} {
			t.Run(name, func(t *testing.T) {
				wire, err := schema.Encode(msg.Interface(), EncodeOptions{Context: context})
				if err != nil {
					t.Fatalf("Encode absent field: %v", err)
				}
				if want := mustHex(t, header); !bytes.Equal(wire, want) {
					t.Fatalf("Encode absent field = %x, want %x", wire, want)
				}
				if _, err := schema.Decode(wire, DecodeOptions{Context: context}); err != nil {
					t.Fatalf("Decode absent field: %v", err)
				}
			})
		}
		p2d2aSetTarget(t, schema, msg, "encode_only_ie", 1)
		for name, context := range map[string]map[string]bool{
			"missing": nil,
			"true":    p2d2aContext(map[string]bool{"p2d2a_encode_only": true}),
			"false":   p2d2aContext(map[string]bool{"p2d2a_encode_only": false}),
		} {
			t.Run("present/"+name, func(t *testing.T) {
				wire, err := schema.Encode(msg.Interface(), EncodeOptions{Context: context})
				if err != nil {
					t.Fatalf("Encode present field: %v", err)
				}
				if want := mustHex(t, withEncodeOnly); !bytes.Equal(wire, want) {
					t.Fatalf("Encode present field = %x, want %x", wire, want)
				}
				if _, err := schema.Decode(wire, DecodeOptions{Context: context}); err != nil {
					t.Fatalf("Decode present field: %v", err)
				}
			})
		}
	})

	t.Run("missing external context preserves actual wire presence", func(t *testing.T) {
		missing := map[string]bool{
			"p2d2a_cond_list":     false,
			"p2d2a_cond_required": false,
			"p2d2a_encode_only":   false,
		}
		msg := p2d2aMessage(t, schema, "nascodec.test.p2d2a.v1.P2D2AMessage")
		wire, err := schema.Encode(msg.Interface(), EncodeOptions{Context: missing})
		if err != nil {
			t.Fatalf("Encode absent field without p2d2a_cond: %v", err)
		}
		if _, err := schema.Decode(wire, DecodeOptions{Context: missing}); err != nil {
			t.Fatalf("Decode absent field without p2d2a_cond: %v", err)
		}
		p2d2aSetTarget(t, schema, msg, "cond_ie", 1)
		wire, err = schema.Encode(msg.Interface(), EncodeOptions{Context: missing})
		if err != nil {
			t.Fatalf("Encode present field without p2d2a_cond: %v", err)
		}
		if _, err := schema.Decode(wire, DecodeOptions{Context: missing}); err != nil {
			t.Fatalf("Decode present field without p2d2a_cond: %v", err)
		}
	})
}

// TestPhase2D2AMutualExclusion exercises zero, single, double and triple field
// presence through both Decode and Encode.
func TestPhase2D2AMutualExclusion(t *testing.T) {
	schema := loadPhase2D2AFixture(t)
	fields := []string{"exclusive_a", "exclusive_b", "exclusive_c"}
	iei := map[string]string{
		"exclusive_a": "510101",
		"exclusive_b": "520101",
		"exclusive_c": "530101",
	}
	header := "7a0000b2"

	cases := []struct {
		name    string
		present []string
		wantErr bool
	}{
		{"zero fields", nil, false},
		{"single field", []string{"exclusive_a"}, false},
		{"single field b", []string{"exclusive_b"}, false},
		{"single field c", []string{"exclusive_c"}, false},
		{"two fields a b", []string{"exclusive_a", "exclusive_b"}, true},
		{"two fields a c", []string{"exclusive_a", "exclusive_c"}, true},
		{"two fields b c", []string{"exclusive_b", "exclusive_c"}, true},
		{"three fields", fields, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := p2d2aMessage(t, schema, "nascodec.test.p2d2a.v1.P2D2AConsistencyMessage")
			wireHex := header
			for _, name := range tc.present {
				p2d2aSetTarget(t, schema, msg, name, 1)
				wireHex += iei[name]
			}
			wire, err := schema.Encode(msg.Interface(), EncodeOptions{})
			if tc.wantErr {
				p2d2aRequireCode(t, err, ErrConditionViolation, "R-P2D2A-MUTUAL", tc.present[len(tc.present)-1], "P2D2AConsistencyMessage")
				for _, name := range tc.present {
					if err == nil || !strings.Contains(err.Error(), name) {
						t.Errorf("mutual-exclusion error does not name field %q: %v", name, err)
					}
				}
				_, err = schema.Decode(mustHex(t, wireHex), DecodeOptions{})
				p2d2aRequireCode(t, err, ErrConditionViolation, "R-P2D2A-MUTUAL", tc.present[len(tc.present)-1], "P2D2AConsistencyMessage")
				for _, name := range tc.present {
					if err == nil || !strings.Contains(err.Error(), name) {
						t.Errorf("decode mutual-exclusion error does not name field %q: %v", name, err)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			if want := mustHex(t, wireHex); !bytes.Equal(wire, want) {
				t.Fatalf("Encode wire = %x, want %x", wire, want)
			}
			decoded, err := schema.Decode(wire, DecodeOptions{})
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			for _, name := range tc.present {
				fd := decoded.Message.ProtoReflect().Descriptor().Fields().ByName(protoreflect.Name(name))
				if !decoded.Message.ProtoReflect().Has(fd) {
					t.Errorf("decoded field %s is absent", name)
				}
			}
		})
	}
}

// TestPhase2D2ASequencePairing covers valid pairs, grouping, order, adjacency,
// duplicates and unknown discriminator values through both Decode and Encode.
func TestPhase2D2ASequencePairing(t *testing.T) {
	schema := loadPhase2D2AFixture(t)
	wireFor := func(types ...uint32) string {
		out := "7a0000b3"
		for _, typ := range types {
			out += "5402" + twoHex(byte(typ)) + "00"
		}
		return out
	}
	cases := []struct {
		name    string
		types   []uint32
		wantErr bool
	}{
		{"valid single pair", []uint32{0x40, 0x70}, false},
		{"valid multiple pairs", []uint32{0x40, 0x70, 0x40, 0x70}, false},
		{"unknown discriminator only", []uint32{0x10}, false},
		{"unknown discriminator before a pair", []uint32{0x10, 0x40, 0x70}, false},
		{"missing first", []uint32{0x70}, true},
		{"missing second", []uint32{0x40}, true},
		{"reversed order", []uint32{0x70, 0x40}, true},
		{"non adjacent", []uint32{0x40, 0x10, 0x70}, true},
		{"duplicate first", []uint32{0x40, 0x40, 0x70}, true},
		{"duplicate second", []uint32{0x40, 0x70, 0x70}, true},
		{"trailing unpaired first", []uint32{0x40, 0x70, 0x40}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := p2d2aMessage(t, schema, "nascodec.test.p2d2a.v1.P2D2APairingMessage")
			p2d2aSetParameters(t, schema, msg, tc.types...)
			wire, err := schema.Encode(msg.Interface(), EncodeOptions{})
			if tc.wantErr {
				p2d2aRequireCode(t, err, ErrConditionViolation, "R-P2D2A-PAIRING", "parameters", "P2D2APairingMessage")
				if err != nil && !strings.Contains(err.Error(), "parameter_type") {
					t.Errorf("sequence-pairing error does not identify the discriminator: %v", err)
				}
				_, err = schema.Decode(mustHex(t, wireFor(tc.types...)), DecodeOptions{})
				p2d2aRequireCode(t, err, ErrConditionViolation, "R-P2D2A-PAIRING", "parameters", "P2D2APairingMessage")
				return
			}
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			if want := mustHex(t, wireFor(tc.types...)); !bytes.Equal(wire, want) {
				t.Fatalf("Encode wire = %x, want %x", wire, want)
			}
			decoded, err := schema.Decode(wire, DecodeOptions{})
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			list := decoded.Message.ProtoReflect().Get(decoded.Message.ProtoReflect().Descriptor().Fields().ByName("parameters")).List()
			if list.Len() != len(tc.types) {
				t.Fatalf("decoded parameters length = %d, want %d", list.Len(), len(tc.types))
			}
			for i, want := range tc.types {
				elem := list.Get(i).Message()
				if got := elem.Get(elem.Descriptor().Fields().ByName("parameter_type")).Uint(); got != uint64(want) {
					t.Errorf("parameters[%d].parameter_type = 0x%X, want 0x%X", i, got, want)
				}
			}
		})
	}
}

func twoHex(b byte) string {
	const digits = "0123456789abcdef"
	return string([]byte{digits[b>>4], digits[b&0x0F]})
}

// TestPhase2D2AConsistencyLoadValidation exercises the structural Load checks
// that do not depend on a runtime message instance.
func TestPhase2D2AConsistencyLoadValidation(t *testing.T) {
	base := loadPhase2D2AFixture(t)
	raw := phase2d2aBytes(t)
	const schemaFile = "phase2d2a.proto"

	mutateRule := func(t *testing.T, id string, mutate func(t *testing.T, consistency protoreflect.Message, rule protoreflect.Message)) []byte {
		t.Helper()
		return mutateDescriptorFileOption(t, base, raw, schemaFile, func(meta protoreflect.Message) {
			rule := schemaRule(t, meta, id)
			consistency := rule.Mutable(dynamicField(t, rule, "consistency")).Message()
			mutate(t, consistency, rule)
		})
	}

	t.Run("rule kind and payload must agree", func(t *testing.T) {
		mutated := mutateDescriptorFileOption(t, base, raw, schemaFile, func(meta protoreflect.Message) {
			rule := schemaRule(t, meta, "R-P2D2A-COND")
			rule.Mutable(dynamicField(t, rule, "consistency"))
		})
		if _, err := Load(mutated, LoadOptions{}); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("Load with mismatched rule kind/payload = %v, want INVALID_DESCRIPTOR", err)
		}
	})

	t.Run("sequence-pairing requires its payload", func(t *testing.T) {
		mutated := mutateRule(t, "R-P2D2A-PAIRING", func(t *testing.T, consistency protoreflect.Message, _ protoreflect.Message) {
			consistency.Clear(dynamicField(t, consistency, "sequence_pairing"))
		})
		if _, err := Load(mutated, LoadOptions{}); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("Load without sequence_pairing = %v, want INVALID_DESCRIPTOR", err)
		}
	})

	t.Run("mutual-exclusion rejects a sequence-pairing payload", func(t *testing.T) {
		mutated := mutateRule(t, "R-P2D2A-MUTUAL", func(t *testing.T, consistency protoreflect.Message, _ protoreflect.Message) {
			consistency.Mutable(dynamicField(t, consistency, "sequence_pairing"))
		})
		if _, err := Load(mutated, LoadOptions{}); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("Load with mismatched consistency payload = %v, want INVALID_DESCRIPTOR", err)
		}
	})

	t.Run("mutual-exclusion rejects duplicate field references", func(t *testing.T) {
		mutated := mutateRule(t, "R-P2D2A-MUTUAL", func(t *testing.T, consistency protoreflect.Message, _ protoreflect.Message) {
			fields := consistency.Mutable(dynamicField(t, consistency, "fields")).List()
			first := fields.Get(0).Message()
			second := fields.Get(1).Message()
			second.Set(dynamicField(t, second, "field"), protoreflect.ValueOfString(string(first.Get(dynamicField(t, first, "field")).String())))
			second.Set(dynamicField(t, second, "message"), protoreflect.ValueOfString(string(first.Get(dynamicField(t, first, "message")).String())))
		})
		if _, err := Load(mutated, LoadOptions{}); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("Load with duplicate mutual-exclusion fields = %v, want INVALID_DESCRIPTOR", err)
		}
	})

	t.Run("mutual-exclusion requires at least two fields", func(t *testing.T) {
		mutated := mutateRule(t, "R-P2D2A-MUTUAL", func(t *testing.T, consistency protoreflect.Message, _ protoreflect.Message) {
			fields := consistency.Mutable(dynamicField(t, consistency, "fields")).List()
			for fields.Len() > 1 {
				fields.Truncate(fields.Len() - 1)
			}
		})
		if _, err := Load(mutated, LoadOptions{}); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("Load with one mutual-exclusion field = %v, want INVALID_DESCRIPTOR", err)
		}
	})

	t.Run("sequence-pairing list field must be repeated message", func(t *testing.T) {
		mutated := mutateRule(t, "R-P2D2A-PAIRING", func(t *testing.T, consistency protoreflect.Message, _ protoreflect.Message) {
			sp := consistency.Mutable(dynamicField(t, consistency, "sequence_pairing")).Message()
			list := sp.Mutable(dynamicField(t, sp, "list_field")).Message()
			setDynamicString(t, list, "field", "message_type")
			fields := consistency.Mutable(dynamicField(t, consistency, "fields")).List()
			first := fields.Get(0).Message()
			setDynamicString(t, first, "field", "message_type")
		})
		if _, err := Load(mutated, LoadOptions{}); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("Load with non-list pairing field = %v, want INVALID_DESCRIPTOR", err)
		}
	})

	t.Run("sequence-pairing discriminator must exist", func(t *testing.T) {
		mutated := mutateRule(t, "R-P2D2A-PAIRING", func(t *testing.T, consistency protoreflect.Message, _ protoreflect.Message) {
			sp := consistency.Mutable(dynamicField(t, consistency, "sequence_pairing")).Message()
			setDynamicString(t, sp, "discriminator_field", "missing_discriminator")
		})
		if _, err := Load(mutated, LoadOptions{}); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("Load with missing discriminator = %v, want INVALID_DESCRIPTOR", err)
		}
	})

	t.Run("sequence-pairing values are distinct and non-overlapping", func(t *testing.T) {
		mutated := mutateRule(t, "R-P2D2A-PAIRING", func(t *testing.T, consistency protoreflect.Message, _ protoreflect.Message) {
			sp := consistency.Mutable(dynamicField(t, consistency, "sequence_pairing")).Message()
			first := sp.Mutable(dynamicField(t, sp, "first_values")).List()
			second := sp.Mutable(dynamicField(t, sp, "second_values")).List()
			second.Set(0, first.Get(0))
		})
		if _, err := Load(mutated, LoadOptions{}); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("Load with overlapping pairing values = %v, want INVALID_DESCRIPTOR", err)
		}
	})

	t.Run("sequence-pairing values must fit the discriminator domain", func(t *testing.T) {
		mutated := mutateRule(t, "R-P2D2A-PAIRING", func(t *testing.T, consistency protoreflect.Message, _ protoreflect.Message) {
			sp := consistency.Mutable(dynamicField(t, consistency, "sequence_pairing")).Message()
			first := sp.Mutable(dynamicField(t, sp, "first_values")).List()
			first.Set(0, protoreflect.ValueOfInt64(0x140))
		})
		if _, err := Load(mutated, LoadOptions{}); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("Load with out-of-domain pairing value = %v, want INVALID_DESCRIPTOR", err)
		}
	})
}
