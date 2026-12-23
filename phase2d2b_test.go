package nascodec

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

const phase2d2bFixtureDescriptorPath = "testdata/schema/phase2d2b.descriptor.pb"

func loadPhase2D2BFixture(t *testing.T) *Schema {
	t.Helper()
	raw, err := os.ReadFile(phase2d2bFixtureDescriptorPath)
	if err != nil {
		t.Fatalf("read phase2d2b fixture descriptor: %v", err)
	}
	schema, err := Load(raw, LoadOptions{})
	if err != nil {
		t.Fatalf("load phase2d2b fixture descriptor: %v", err)
	}
	return schema
}

// Proto3 implicit scalars cannot distinguish unset from zero. Use the same
// layout with an optional scalar for tests that require explicit presence.
func p2d2bExplicitGate(t *testing.T, name string) *Schema {
	t.Helper()
	raw, err := os.ReadFile(phase2d2bFixtureDescriptorPath)
	if err != nil {
		t.Fatal(err)
	}
	var set descriptorpb.FileDescriptorSet
	if err := proto.Unmarshal(raw, &set); err != nil {
		t.Fatal(err)
	}
	for _, file := range set.File {
		for _, msg := range file.MessageType {
			if msg.GetName() != name {
				continue
			}
			for _, field := range msg.Field {
				if field.GetName() != "gated" {
					continue
				}
				field.Proto3Optional = proto.Bool(true)
				field.OneofIndex = proto.Int32(int32(len(msg.OneofDecl)))
				msg.OneofDecl = append(msg.OneofDecl, &descriptorpb.OneofDescriptorProto{Name: proto.String("_gated")})
				data, err := proto.Marshal(&set)
				if err != nil {
					t.Fatal(err)
				}
				schema, err := Load(data, LoadOptions{})
				if err != nil {
					t.Fatal(err)
				}
				return schema
			}
		}
	}
	t.Fatalf("missing %s.gated", name)
	return nil
}

func p2d2bMessage(t *testing.T, schema *Schema, pti uint32) protoreflect.Message {
	t.Helper()
	mt, ok := schema.MessageByFullName("nascodec.test.p2d2b.v1.P2D2BMessage")
	if !ok {
		t.Fatal("schema has no synthetic P2D2BMessage")
	}
	msg := dynamicpb.NewMessage(mt.Desc)
	fields := msg.Descriptor().Fields()
	set := func(name string, value protoreflect.Value) {
		fd := fields.ByName(protoreflect.Name(name))
		if fd == nil {
			t.Fatalf("P2D2BMessage has no header field %s", name)
		}
		msg.Set(fd, value)
	}
	set("extended_protocol_discriminator", protoreflect.ValueOfEnum(protoreflect.EnumNumber(mt.Meta.ExtendedProtocolDiscriminator)))
	set("session_identity", protoreflect.ValueOfUint32(0))
	set("procedure_transaction_identity", protoreflect.ValueOfUint32(pti))
	set("message_type", protoreflect.ValueOfEnum(protoreflect.EnumNumber(mt.Meta.MessageTypeCode)))
	return msg
}

func p2d2bIE(t *testing.T, msg protoreflect.Message, fieldName string) protoreflect.Message {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil || fd.Kind() != protoreflect.MessageKind || fd.IsList() {
		t.Fatalf("P2D2BMessage has no singular message field %s", fieldName)
	}
	return msg.Mutable(fd).Message()
}

func p2d2bSetUint(t *testing.T, msg protoreflect.Message, fieldName string, value uint32) {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil {
		t.Fatalf("%s has no field %s", msg.Descriptor().FullName(), fieldName)
	}
	msg.Set(fd, protoreflect.ValueOfUint32(value))
}

func p2d2bSetBytes(t *testing.T, msg protoreflect.Message, fieldName string, value []byte) {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil {
		t.Fatalf("%s has no field %s", msg.Descriptor().FullName(), fieldName)
	}
	msg.Set(fd, protoreflect.ValueOfBytes(append([]byte(nil), value...)))
}

func p2d2bSetEnum(t *testing.T, msg protoreflect.Message, fieldName string, value int32) {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil {
		t.Fatalf("%s has no field %s", msg.Descriptor().FullName(), fieldName)
	}
	msg.Set(fd, protoreflect.ValueOfEnum(protoreflect.EnumNumber(value)))
}

func p2d2bSetBool(t *testing.T, msg protoreflect.Message, fieldName string, value bool) {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil {
		t.Fatalf("%s has no field %s", msg.Descriptor().FullName(), fieldName)
	}
	msg.Set(fd, protoreflect.ValueOfBool(value))
}

func p2d2bAppendItem(t *testing.T, msg protoreflect.Message, fieldName string, set func(protoreflect.Message)) {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil || !fd.IsList() || fd.Message() == nil {
		t.Fatalf("%s has no repeated message field %s", msg.Descriptor().FullName(), fieldName)
	}
	item := dynamicpb.NewMessage(fd.Message())
	set(item)
	msg.Mutable(fd).List().Append(protoreflect.ValueOfMessage(item))
}

func p2d2bHas(t *testing.T, msg protoreflect.Message, fieldName string) bool {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil {
		t.Fatalf("%s has no field %s", msg.Descriptor().FullName(), fieldName)
	}
	return msg.Has(fd)
}

// p2d2bPositiveCase drives the same positive wire path for every scenario:
// Encode produces independently fixed wire bytes, Decode accepts exactly those
// bytes, the decoded message satisfies the semantic checks, and re-Encode of
// the decoded message is byte-identical.
type p2d2bPositiveCase struct {
	name     string
	header   string
	ieField  string
	context  map[string]bool
	build    func(t *testing.T, ie protoreflect.Message)
	wantWire string
	verify   func(t *testing.T, decoded protoreflect.Message)
}

func runP2D2BPositiveCases(t *testing.T, schema *Schema, cases []p2d2bPositiveCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pti := uint32(0)
			if strings.HasPrefix(tc.wantWire, "7d0001") {
				pti = 1
			}
			msg := p2d2bMessage(t, schema, pti)
			ie := p2d2bIE(t, msg, tc.ieField)
			if tc.build != nil {
				tc.build(t, ie)
			}
			wire, err := schema.Encode(msg.Interface(), EncodeOptions{Context: tc.context})
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			want := mustHex(t, tc.wantWire)
			if !bytes.Equal(wire, want) {
				t.Fatalf("Encode wire = %x, want %x", wire, want)
			}
			decoded, err := schema.Decode(wire, DecodeOptions{Context: tc.context})
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			if tc.verify != nil {
				tc.verify(t, decoded.Message.ProtoReflect())
			}
			again, err := schema.Encode(decoded.Message, EncodeOptions{Context: tc.context})
			if err != nil {
				t.Fatalf("re-Encode: %v", err)
			}
			if !bytes.Equal(again, want) {
				t.Fatalf("Decode->Encode wire = %x, want %x", again, want)
			}
		})
	}
}

func p2d2bRequireCode(t *testing.T, err error, code ErrorCode, ruleID, field, messageTy string) {
	t.Helper()
	if !IsCode(err, code) {
		t.Fatalf("error = %v, want %s", err, code)
	}
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("error is not a structured engine error: %v", err)
	}
	if ruleID != "" && e.RuleID != ruleID {
		t.Errorf("error rule id = %q, want %q", e.RuleID, ruleID)
	}
	if field != "" && e.Field != field {
		t.Errorf("error field = %q, want %q", e.Field, field)
	}
	if messageTy != "" && e.MessageTy != messageTy {
		t.Errorf("error message type = %q, want %q", e.MessageTy, messageTy)
	}
}

func TestPhase2D2BConditionalBlockEncodeSingleField(t *testing.T) {
	schema := loadPhase2D2BFixture(t)
	const (
		ie       = "nascodec.test.p2d2b.v1.P2D2BSingleGate"
		rule     = "R-P2D2B-SINGLE"
		ieField  = "single_ie"
		trueWire = "7d0000c17102a155"
	)
	trueCtx := map[string]bool{"p2d2b_single": true}
	falseCtx := map[string]bool{"p2d2b_single": false}

	runP2D2BPositiveCases(t, schema, []p2d2bPositiveCase{
		{
			name:    "condition true encodes a default-zero scalar field",
			ieField: ieField,
			context: trueCtx,
			build: func(t *testing.T, e protoreflect.Message) {
				p2d2bSetUint(t, e, "base", 0xA1)
				p2d2bSetUint(t, e, "gated", 0)
			},
			wantWire: "7d0000c17102a100",
		},
		{
			name:    "condition true encodes the single field",
			ieField: ieField,
			context: trueCtx,
			build: func(t *testing.T, e protoreflect.Message) {
				p2d2bSetUint(t, e, "base", 0xA1)
				p2d2bSetUint(t, e, "gated", 0x55)
			},
			wantWire: trueWire,
			verify: func(t *testing.T, decoded protoreflect.Message) {
				e := p2d2bIE(t, decoded, ieField)
				if got := e.Get(e.Descriptor().Fields().ByName("base")).Uint(); got != 0xA1 {
					t.Errorf("base = 0x%X, want 0xA1", got)
				}
				if got := e.Get(e.Descriptor().Fields().ByName("gated")).Uint(); got != 0x55 {
					t.Errorf("gated = 0x%X, want 0x55", got)
				}
				if !p2d2bHas(t, e, "gated") {
					t.Error("gated is absent after Decode")
				}
			},
		},
		{
			name:     "condition false omits the block when the field is absent",
			ieField:  ieField,
			context:  falseCtx,
			build:    func(t *testing.T, e protoreflect.Message) { p2d2bSetUint(t, e, "base", 0xA1) },
			wantWire: "7d0000c17101a1",
			verify: func(t *testing.T, decoded protoreflect.Message) {
				e := p2d2bIE(t, decoded, ieField)
				if p2d2bHas(t, e, "gated") {
					t.Error("gated is present after Decode of a skipped block")
				}
			},
		},
	})

	t.Run("condition false with a forbidden present field fails", func(t *testing.T) {
		msg := p2d2bMessage(t, schema, 0)
		ie := p2d2bIE(t, msg, ieField)
		p2d2bSetUint(t, ie, "base", 0xA1)
		p2d2bSetUint(t, ie, "gated", 0x55)
		_, err := schema.Encode(msg.Interface(), EncodeOptions{Context: falseCtx})
		p2d2bRequireCode(t, err, ErrConditionViolation, rule, "gated", "nascodec.test.p2d2b.v1.P2D2BSingleGate")
	})

	t.Run("condition true with a missing required field fails", func(t *testing.T) {
		schema := p2d2bExplicitGate(t, "P2D2BSingleGate")
		msg := p2d2bMessage(t, schema, 0)
		ie := p2d2bIE(t, msg, ieField)
		p2d2bSetUint(t, ie, "base", 0xA1)
		_, err := schema.Encode(msg.Interface(), EncodeOptions{Context: trueCtx})
		p2d2bRequireCode(t, err, ErrMissingMandatory, rule, "gated", "nascodec.test.p2d2b.v1.P2D2BSingleGate")
	})

	t.Run("condition true with missing caller context fails closed", func(t *testing.T) {
		msg := p2d2bMessage(t, schema, 0)
		ie := p2d2bIE(t, msg, ieField)
		p2d2bSetUint(t, ie, "base", 0xA1)
		p2d2bSetUint(t, ie, "gated", 0x55)
		_, err := schema.Encode(msg.Interface(), EncodeOptions{})
		p2d2bRequireCode(t, err, ErrMissingContext, "", "", "")
	})
}

func TestPhase2D2BConditionalBlockEncodeMultipleFields(t *testing.T) {
	schema := loadPhase2D2BFixture(t)
	const ieField = "multi_ie"
	runP2D2BPositiveCases(t, schema, []p2d2bPositiveCase{
		{
			name:    "condition true encodes every field in declaration order",
			ieField: ieField,
			context: map[string]bool{"p2d2b_multi": true},
			build: func(t *testing.T, e protoreflect.Message) {
				p2d2bSetUint(t, e, "base", 0xA1)
				p2d2bSetUint(t, e, "a", 0x11)
				p2d2bSetUint(t, e, "b", 0x22)
				p2d2bSetUint(t, e, "c", 0x33)
			},
			wantWire: "7d0000c17204a1112233",
			verify: func(t *testing.T, decoded protoreflect.Message) {
				e := p2d2bIE(t, decoded, ieField)
				for name, want := range map[string]uint64{"a": 0x11, "b": 0x22, "c": 0x33} {
					if got := e.Get(e.Descriptor().Fields().ByName(protoreflect.Name(name))).Uint(); got != want {
						t.Errorf("%s = 0x%X, want 0x%X", name, got, want)
					}
				}
			},
		},
		{
			name:     "condition false omits every field",
			ieField:  ieField,
			context:  map[string]bool{"p2d2b_multi": false},
			build:    func(t *testing.T, e protoreflect.Message) { p2d2bSetUint(t, e, "base", 0xA1) },
			wantWire: "7d0000c17201a1",
			verify: func(t *testing.T, decoded protoreflect.Message) {
				e := p2d2bIE(t, decoded, ieField)
				for _, name := range []string{"a", "b", "c"} {
					if p2d2bHas(t, e, name) {
						t.Errorf("%s is present after Decode of a skipped block", name)
					}
				}
			},
		},
	})
}

func TestPhase2D2BConditionalBlockEncodeConsecutiveBlocks(t *testing.T) {
	schema := loadPhase2D2BFixture(t)
	const ieField = "sequence_ie"
	baseBuild := func(one, two bool, t *testing.T, e protoreflect.Message) {
		p2d2bSetUint(t, e, "pre", 0xA1)
		if one {
			p2d2bSetUint(t, e, "one_length", 2)
			p2d2bSetBytes(t, e, "one_value", []byte{0x11, 0x22})
		}
		if two {
			p2d2bSetUint(t, e, "two_length", 1)
			p2d2bSetBytes(t, e, "two_value", []byte{0x33})
		}
		p2d2bSetUint(t, e, "post_length", 1)
		p2d2bSetBytes(t, e, "post_value", []byte{0xFF})
	}
	cases := []p2d2bPositiveCase{
		{
			name:     "one true two true",
			ieField:  ieField,
			context:  map[string]bool{"p2d2b_one": true, "p2d2b_two": true},
			build:    func(t *testing.T, e protoreflect.Message) { baseBuild(true, true, t, e) },
			wantWire: "7d0000c17308a1021122013301ff",
		},
		{
			name:     "one true two false",
			ieField:  ieField,
			context:  map[string]bool{"p2d2b_one": true, "p2d2b_two": false},
			build:    func(t *testing.T, e protoreflect.Message) { baseBuild(true, false, t, e) },
			wantWire: "7d0000c17306a102112201ff",
		},
		{
			name:     "one false two true",
			ieField:  ieField,
			context:  map[string]bool{"p2d2b_one": false, "p2d2b_two": true},
			build:    func(t *testing.T, e protoreflect.Message) { baseBuild(false, true, t, e) },
			wantWire: "7d0000c17305a1013301ff",
		},
		{
			name:     "one false two false",
			ieField:  ieField,
			context:  map[string]bool{"p2d2b_one": false, "p2d2b_two": false},
			build:    func(t *testing.T, e protoreflect.Message) { baseBuild(false, false, t, e) },
			wantWire: "7d0000c17303a101ff",
		},
	}
	runP2D2BPositiveCases(t, schema, cases)

	// Re-encoded decoded values keep the two selected blocks and the trailing
	// ordinary field in order; the field-level checks are covered by Decode.
	t.Run("selected block values survive Decode", func(t *testing.T) {
		wire := mustHex(t, "7d0000c17308a1021122013301ff")
		ctx := map[string]bool{"p2d2b_one": true, "p2d2b_two": true}
		decoded, err := schema.Decode(wire, DecodeOptions{Context: ctx})
		if err != nil {
			t.Fatalf("Decode: %v", err)
		}
		e := p2d2bIE(t, decoded.Message.ProtoReflect(), ieField)
		if got := e.Get(e.Descriptor().Fields().ByName("one_value")).Bytes(); !bytes.Equal(got, []byte{0x11, 0x22}) {
			t.Errorf("one_value = %x, want 1122", got)
		}
		if got := e.Get(e.Descriptor().Fields().ByName("two_value")).Bytes(); !bytes.Equal(got, []byte{0x33}) {
			t.Errorf("two_value = %x, want 33", got)
		}
		if got := e.Get(e.Descriptor().Fields().ByName("post_value")).Bytes(); !bytes.Equal(got, []byte{0xFF}) {
			t.Errorf("post_value = %x, want ff", got)
		}
	})
}

func TestPhase2D2BConditionalBlockEncodeNested(t *testing.T) {
	schema := loadPhase2D2BFixture(t)
	const ieField = "nested_ie"
	outerInnerBuild := func(outer, inner bool, t *testing.T, e protoreflect.Message) {
		p2d2bSetUint(t, e, "base", 0xB0)
		if outer {
			p2d2bSetUint(t, e, "outer_length", 2)
			p2d2bSetBytes(t, e, "outer_value", []byte{0x11, 0x22})
		}
		if outer && inner {
			p2d2bSetUint(t, e, "inner_length", 1)
			p2d2bSetBytes(t, e, "inner_value", []byte{0x33})
		}
	}
	runP2D2BPositiveCases(t, schema, []p2d2bPositiveCase{
		{
			name:     "outer true inner true",
			ieField:  ieField,
			context:  map[string]bool{"p2d2b_outer": true, "p2d2b_inner": true},
			build:    func(t *testing.T, e protoreflect.Message) { outerInnerBuild(true, true, t, e) },
			wantWire: "7d0000c17406b00211220133",
		},
		{
			name:     "outer true inner false",
			ieField:  ieField,
			context:  map[string]bool{"p2d2b_outer": true, "p2d2b_inner": false},
			build:    func(t *testing.T, e protoreflect.Message) { outerInnerBuild(true, false, t, e) },
			wantWire: "7d0000c17404b0021122",
		},
		{
			name:     "outer false inner false",
			ieField:  ieField,
			context:  map[string]bool{"p2d2b_outer": false, "p2d2b_inner": false},
			build:    func(t *testing.T, e protoreflect.Message) { outerInnerBuild(false, false, t, e) },
			wantWire: "7d0000c17401b0",
		},
		{
			name:     "outer false skips an inner block whose flag is true",
			ieField:  ieField,
			context:  map[string]bool{"p2d2b_outer": false, "p2d2b_inner": true},
			build:    func(t *testing.T, e protoreflect.Message) { outerInnerBuild(false, false, t, e) },
			wantWire: "7d0000c17401b0",
		},
	})

	t.Run("outer false does not evaluate an unreachable inner context key", func(t *testing.T) {
		msg := p2d2bMessage(t, schema, 0)
		ie := p2d2bIE(t, msg, ieField)
		p2d2bSetUint(t, ie, "base", 0xB0)
		wire, err := schema.Encode(msg.Interface(), EncodeOptions{Context: map[string]bool{"p2d2b_outer": false}})
		if err != nil {
			t.Fatalf("Encode: %v", err)
		}
		if want := mustHex(t, "7d0000c17401b0"); !bytes.Equal(wire, want) {
			t.Fatalf("Encode wire = %x, want %x", wire, want)
		}
	})

	t.Run("outer true inner true without inner context fails closed", func(t *testing.T) {
		msg := p2d2bMessage(t, schema, 0)
		ie := p2d2bIE(t, msg, ieField)
		p2d2bSetUint(t, ie, "base", 0xB0)
		p2d2bSetUint(t, ie, "outer_length", 2)
		p2d2bSetBytes(t, ie, "outer_value", []byte{0x11, 0x22})
		p2d2bSetUint(t, ie, "inner_length", 1)
		p2d2bSetBytes(t, ie, "inner_value", []byte{0x33})
		_, err := schema.Encode(msg.Interface(), EncodeOptions{Context: map[string]bool{"p2d2b_outer": true}})
		p2d2bRequireCode(t, err, ErrMissingContext, "", "", "")
	})

	t.Run("outer false with a present inner field fails", func(t *testing.T) {
		msg := p2d2bMessage(t, schema, 0)
		ie := p2d2bIE(t, msg, ieField)
		p2d2bSetUint(t, ie, "base", 0xB0)
		p2d2bSetUint(t, ie, "inner_length", 1)
		p2d2bSetBytes(t, ie, "inner_value", []byte{0x33})
		_, err := schema.Encode(msg.Interface(), EncodeOptions{
			Context: map[string]bool{"p2d2b_outer": false, "p2d2b_inner": true},
		})
		p2d2bRequireCode(t, err, ErrConditionViolation, "", "inner_length", "")
	})
}

func TestPhase2D2BConditionalBlockEncodeNonByteAligned(t *testing.T) {
	schema := loadPhase2D2BFixture(t)
	const ieField = "bit_ie"
	runP2D2BPositiveCases(t, schema, []p2d2bPositiveCase{
		{
			name:    "condition true writes the low half octet",
			ieField: ieField,
			context: map[string]bool{"p2d2b_bits": true},
			build: func(t *testing.T, e protoreflect.Message) {
				p2d2bSetUint(t, e, "base", 0xA)
				p2d2bSetUint(t, e, "gated", 0x5)
			},
			wantWire: "7d0000c17801a5",
		},
		{
			name:    "condition false leaves the low half octet unset",
			ieField: ieField,
			context: map[string]bool{"p2d2b_bits": false},
			build: func(t *testing.T, e protoreflect.Message) {
				p2d2bSetUint(t, e, "base", 0xA)
			},
			wantWire: "7d0000c17801a0",
		},
	})
}

func TestPhase2D2BConditionalBlockEncodeCrossMessage(t *testing.T) {
	schema := loadPhase2D2BFixture(t)
	const ieField = "cross_ie"
	runP2D2BPositiveCases(t, schema, []p2d2bPositiveCase{
		{
			name:    "enclosing message field selects the block",
			ieField: ieField,
			context: map[string]bool{},
			build: func(t *testing.T, e protoreflect.Message) {
				p2d2bSetUint(t, e, "base", 0xC1)
				p2d2bSetUint(t, e, "gated", 0xC2)
			},
			wantWire: "7d0001c17502c1c2",
		},
		{
			name:    "enclosing message field deselects the block",
			ieField: ieField,
			context: map[string]bool{},
			build: func(t *testing.T, e protoreflect.Message) {
				p2d2bSetUint(t, e, "base", 0xC1)
			},
			wantWire: "7d0000c17501c1",
		},
	})

	t.Run("cross-message false with a present field fails", func(t *testing.T) {
		msg := p2d2bMessage(t, schema, 0)
		ie := p2d2bIE(t, msg, ieField)
		p2d2bSetUint(t, ie, "base", 0xC1)
		p2d2bSetUint(t, ie, "gated", 0xC2)
		_, err := schema.Encode(msg.Interface(), EncodeOptions{})
		p2d2bRequireCode(t, err, ErrConditionViolation, "R-P2D2B-CROSS", "gated", "nascodec.test.p2d2b.v1.P2D2BCrossGate")
	})

	t.Run("cross-message true with a missing field fails", func(t *testing.T) {
		schema := p2d2bExplicitGate(t, "P2D2BCrossGate")
		msg := p2d2bMessage(t, schema, 1)
		ie := p2d2bIE(t, msg, ieField)
		p2d2bSetUint(t, ie, "base", 0xC1)
		_, err := schema.Encode(msg.Interface(), EncodeOptions{})
		p2d2bRequireCode(t, err, ErrMissingMandatory, "R-P2D2B-CROSS", "gated", "nascodec.test.p2d2b.v1.P2D2BCrossGate")
	})
}

func TestPhase2D2BConditionalBlockEncodeRepeatedInstances(t *testing.T) {
	schema := loadPhase2D2BFixture(t)
	const ieField = "repeated_ie"
	runP2D2BPositiveCases(t, schema, []p2d2bPositiveCase{
		{
			name:    "each repeated element decides its own block",
			ieField: ieField,
			context: map[string]bool{},
			build: func(t *testing.T, e protoreflect.Message) {
				p2d2bSetUint(t, e, "head", 0xAA)
				p2d2bAppendItem(t, e, "items", func(item protoreflect.Message) {
					p2d2bSetUint(t, item, "base", 0x10)
					p2d2bSetUint(t, item, "gate", 1)
					p2d2bSetUint(t, item, "gated", 0x11)
				})
				p2d2bAppendItem(t, e, "items", func(item protoreflect.Message) {
					p2d2bSetUint(t, item, "base", 0x20)
					p2d2bSetUint(t, item, "gate", 0)
				})
				p2d2bAppendItem(t, e, "items", func(item protoreflect.Message) {
					p2d2bSetUint(t, item, "base", 0x30)
					p2d2bSetUint(t, item, "gate", 1)
					p2d2bSetUint(t, item, "gated", 0x33)
				})
			},
			wantWire: "7d0000c17609aa1001112000300133",
			verify: func(t *testing.T, decoded protoreflect.Message) {
				e := p2d2bIE(t, decoded, ieField)
				items := e.Get(e.Descriptor().Fields().ByName("items")).List()
				if items.Len() != 3 {
					t.Fatalf("decoded items = %d, want 3", items.Len())
				}
				wantPresent := []bool{true, false, true}
				for i, want := range wantPresent {
					item := items.Get(i).Message()
					if got := p2d2bHas(t, item, "gated"); got != want {
						t.Errorf("items[%d].gated presence = %v, want %v", i, got, want)
					}
				}
			},
		},
	})
}

func TestPhase2D2BConditionalBlockEncodeUnsupportedStep(t *testing.T) {
	schema := loadPhase2D2BFixture(t)
	const ieField = "unsupported_ie"

	t.Run("condition false with an absent child succeeds", func(t *testing.T) {
		runP2D2BPositiveCases(t, schema, []p2d2bPositiveCase{{
			name:     "condition false skips the unsupported child",
			ieField:  ieField,
			context:  map[string]bool{"p2d2b_unsupported": false},
			build:    func(t *testing.T, e protoreflect.Message) { p2d2bSetUint(t, e, "base", 0xB1) },
			wantWire: "7d0000c17701b1",
		}})
	})

	t.Run("condition true with a message child without a determinable boundary returns a structured error", func(t *testing.T) {
		msg := p2d2bMessage(t, schema, 0)
		ie := p2d2bIE(t, msg, ieField)
		p2d2bSetUint(t, ie, "base", 0xB1)
		child := ie.Mutable(ie.Descriptor().Fields().ByName("child")).Message()
		p2d2bSetUint(t, child, "value", 7)
		wire, err := schema.Encode(msg.Interface(), EncodeOptions{
			Context: map[string]bool{"p2d2b_unsupported": true},
		})
		if err == nil {
			t.Fatalf("Encode succeeded with %x, want UNSUPPORTED_RULE", wire)
		}
		if wire != nil {
			t.Errorf("Encode returned partial wire %x with error %v", wire, err)
		}
		p2d2bRequireCode(t, err, ErrUnsupportedRule, "", "child", "")
		if !strings.Contains(err.Error(), "message field boundary cannot be determined") {
			t.Errorf("error does not retain the specific blocking reason: %v", err)
		}
	})

	t.Run("condition false with a present child is not silently dropped", func(t *testing.T) {
		msg := p2d2bMessage(t, schema, 0)
		ie := p2d2bIE(t, msg, ieField)
		p2d2bSetUint(t, ie, "base", 0xB1)
		child := ie.Mutable(ie.Descriptor().Fields().ByName("child")).Message()
		p2d2bSetUint(t, child, "value", 7)
		wire, err := schema.Encode(msg.Interface(), EncodeOptions{
			Context: map[string]bool{"p2d2b_unsupported": false},
		})
		if wire != nil {
			t.Errorf("Encode returned partial wire %x with error %v", wire, err)
		}
		p2d2bRequireCode(t, err, ErrConditionViolation, "R-P2D2B-UNSUPPORTED", "child", "nascodec.test.p2d2b.v1.P2D2BUnsupportedGate")
	})
}
