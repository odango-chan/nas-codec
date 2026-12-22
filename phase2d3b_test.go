package nascodec

import (
	"bytes"
	"os"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

const phase2d3bFixtureDescriptorPath = "testdata/schema/phase2d3b.descriptor.pb"

func loadPhase2D3BFixture(t *testing.T) *Schema {
	t.Helper()
	raw, err := os.ReadFile(phase2d3bFixtureDescriptorPath)
	if err != nil {
		t.Fatalf("read phase2d3b fixture descriptor: %v", err)
	}
	schema, err := Load(raw, LoadOptions{})
	if err != nil {
		t.Fatalf("load phase2d3b fixture descriptor: %v", err)
	}
	return schema
}

func p2d3bMessage(t *testing.T, schema *Schema) protoreflect.Message {
	t.Helper()
	mt, ok := schema.MessageByFullName("nascodec.test.p2d3b.v1.P2D3BMessage")
	if !ok {
		t.Fatal("schema has no synthetic P2D3BMessage")
	}
	msg := dynamicpb.NewMessage(mt.Desc)
	fields := msg.Descriptor().Fields()
	set := func(name string, value protoreflect.Value) {
		fd := fields.ByName(protoreflect.Name(name))
		if fd == nil {
			t.Fatalf("P2D3BMessage has no header field %s", name)
		}
		msg.Set(fd, value)
	}
	set("extended_protocol_discriminator", protoreflect.ValueOfEnum(protoreflect.EnumNumber(mt.Meta.ExtendedProtocolDiscriminator)))
	set("session_identity", protoreflect.ValueOfUint32(0))
	set("procedure_transaction_identity", protoreflect.ValueOfUint32(0))
	set("message_type", protoreflect.ValueOfEnum(protoreflect.EnumNumber(mt.Meta.MessageTypeCode)))
	return msg
}

func p2d3bChild(t *testing.T, msg protoreflect.Message, fieldName string) protoreflect.Message {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil || fd.Kind() != protoreflect.MessageKind || fd.IsList() {
		t.Fatalf("%s has no singular message field %s", msg.Descriptor().FullName(), fieldName)
	}
	return msg.Mutable(fd).Message()
}

func p2d3bFillMixed(t *testing.T, mixed protoreflect.Message, head uint32, data []byte, mid uint32, tail []byte) {
	t.Helper()
	p2d2bSetUint(t, mixed, "head", head)
	p2d2bSetBytes(t, mixed, "data", data)
	p2d2bSetUint(t, mixed, "mid", mid)
	p2d2bSetBytes(t, mixed, "tail", tail)
}

type p2d3bPositiveCase struct {
	name     string
	context  map[string]bool
	build    func(t *testing.T, msg protoreflect.Message)
	wantWire string
	verify   func(t *testing.T, decoded *Decoded)
}

func runP2D3BPositiveCases(t *testing.T, schema *Schema, cases []p2d3bPositiveCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := p2d3bMessage(t, schema)
			tc.build(t, msg)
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
				tc.verify(t, decoded)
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

func TestPhase2D3BBytesBitCoordinatesRoundTrip(t *testing.T) {
	schema := loadPhase2D3BFixture(t)
	runP2D3BPositiveCases(t, schema, []p2d3bPositiveCase{
		{
			name: "absolute and sequential bytes with surrounding scalar and spare bits",
			build: func(t *testing.T, msg protoreflect.Message) {
				mixed := p2d3bChild(t, msg, "mixed_ie")
				p2d3bFillMixed(t, mixed, 0x0A, []byte{0x11, 0x22}, 0x33, []byte{0x44, 0x55})
			},
			wantWire: "7b0000c171065a1122334455",
			verify: func(t *testing.T, decoded *Decoded) {
				mixed := p2d3bChild(t, decoded.Message.ProtoReflect(), "mixed_ie")
				if got := mixed.Get(mixed.Descriptor().Fields().ByName("head")).Uint(); got != 0x0A {
					t.Errorf("head = 0x%x, want 0x0a", got)
				}
				if got := mixed.Get(mixed.Descriptor().Fields().ByName("data")).Bytes(); !bytes.Equal(got, []byte{0x11, 0x22}) {
					t.Errorf("data = %x, want 1122", got)
				}
				if got := mixed.Get(mixed.Descriptor().Fields().ByName("mid")).Uint(); got != 0x33 {
					t.Errorf("mid = 0x%x, want 0x33", got)
				}
				if got := mixed.Get(mixed.Descriptor().Fields().ByName("tail")).Bytes(); !bytes.Equal(got, []byte{0x44, 0x55}) {
					t.Errorf("tail = %x, want 4455", got)
				}
			},
		},
		{
			name:    "bytes inside a conditional block",
			context: map[string]bool{"p2d3b_blob": true},
			build: func(t *testing.T, msg protoreflect.Message) {
				conditional := p2d3bChild(t, msg, "conditional_ie")
				p2d2bSetUint(t, conditional, "base", 0x11)
				p2d2bSetBytes(t, conditional, "blob", []byte{0x22, 0x33})
			},
			wantWire: "7b0000c17403112233",
			verify: func(t *testing.T, decoded *Decoded) {
				conditional := p2d3bChild(t, decoded.Message.ProtoReflect(), "conditional_ie")
				if got := conditional.Get(conditional.Descriptor().Fields().ByName("blob")).Bytes(); !bytes.Equal(got, []byte{0x22, 0x33}) {
					t.Errorf("blob = %x, want 2233", got)
				}
			},
		},
		{
			name:    "bytes absent when the conditional block is false",
			context: map[string]bool{"p2d3b_blob": false},
			build: func(t *testing.T, msg protoreflect.Message) {
				conditional := p2d3bChild(t, msg, "conditional_ie")
				p2d2bSetUint(t, conditional, "base", 0x11)
			},
			wantWire: "7b0000c1740111",
			verify: func(t *testing.T, decoded *Decoded) {
				conditional := p2d3bChild(t, decoded.Message.ProtoReflect(), "conditional_ie")
				if conditional.Has(conditional.Descriptor().Fields().ByName("blob")) {
					t.Error("blob is present although the conditional block is false")
				}
			},
		},
		{
			name: "bytes inside a nested message layout",
			build: func(t *testing.T, msg protoreflect.Message) {
				root := p2d3bChild(t, msg, "nested_ie")
				p2d2bSetUint(t, root, "prefix", 0x77)
				mixed := p2d3bChild(t, root, "mixed")
				p2d3bFillMixed(t, mixed, 0x0A, []byte{0x11, 0x22}, 0x33, []byte{0x44, 0x55})
			},
			wantWire: "7b0000c17507775a1122334455",
			verify: func(t *testing.T, decoded *Decoded) {
				root := p2d3bChild(t, decoded.Message.ProtoReflect(), "nested_ie")
				mixed := root.Get(root.Descriptor().Fields().ByName("mixed")).Message()
				if got := mixed.Get(mixed.Descriptor().Fields().ByName("data")).Bytes(); !bytes.Equal(got, []byte{0x11, 0x22}) {
					t.Errorf("nested data = %x, want 1122", got)
				}
			},
		},
	})
}

func TestPhase2D3BBytesBitCoordinatesFailures(t *testing.T) {
	schema := loadPhase2D3BFixture(t)

	t.Run("missing fixed-width bytes value", func(t *testing.T) {
		msg := p2d3bMessage(t, schema)
		mixed := p2d3bChild(t, msg, "mixed_ie")
		p2d2bSetUint(t, mixed, "head", 0x0A)
		p2d2bSetUint(t, mixed, "mid", 0x33)
		p2d2bSetBytes(t, mixed, "tail", []byte{0x44, 0x55})
		wire, err := schema.Encode(msg.Interface(), EncodeOptions{})
		if wire != nil {
			t.Errorf("Encode returned partial wire %x with error %v", wire, err)
		}
		p2d2bRequireCode(t, err, ErrMissingMandatory, "", "", "nascodec.test.p2d3b.v1.P2D3BMixed")
	})

	t.Run("empty fixed-width bytes value", func(t *testing.T) {
		msg := p2d3bMessage(t, schema)
		mixed := p2d3bChild(t, msg, "mixed_ie")
		p2d2bSetUint(t, mixed, "head", 0x0A)
		p2d2bSetBytes(t, mixed, "data", []byte{})
		p2d2bSetUint(t, mixed, "mid", 0x33)
		p2d2bSetBytes(t, mixed, "tail", []byte{0x44, 0x55})
		_, err := schema.Encode(msg.Interface(), EncodeOptions{})
		p2d2bRequireCode(t, err, ErrMissingMandatory, "", "", "nascodec.test.p2d3b.v1.P2D3BMixed")
	})

	t.Run("wrong fixed-width bytes length", func(t *testing.T) {
		msg := p2d3bMessage(t, schema)
		mixed := p2d3bChild(t, msg, "mixed_ie")
		p2d3bFillMixed(t, mixed, 0x0A, []byte{0x11}, 0x33, []byte{0x44, 0x55})
		_, err := schema.Encode(msg.Interface(), EncodeOptions{})
		p2d2bRequireCode(t, err, ErrInvalidLength, "", "", "nascodec.test.p2d3b.v1.P2D3BMixed")
	})

	t.Run("wrong sequential bytes length", func(t *testing.T) {
		msg := p2d3bMessage(t, schema)
		mixed := p2d3bChild(t, msg, "mixed_ie")
		p2d3bFillMixed(t, mixed, 0x0A, []byte{0x11, 0x22}, 0x33, []byte{0x44})
		_, err := schema.Encode(msg.Interface(), EncodeOptions{})
		p2d2bRequireCode(t, err, ErrInvalidLength, "", "", "nascodec.test.p2d3b.v1.P2D3BMixed")
	})

	t.Run("non-octet-aligned start fails closed", func(t *testing.T) {
		msg := p2d3bMessage(t, schema)
		ie := p2d3bChild(t, msg, "misaligned_start_ie")
		p2d2bSetBytes(t, ie, "data", []byte{0x01, 0x02})
		wire, err := schema.Encode(msg.Interface(), EncodeOptions{})
		if wire != nil {
			t.Errorf("Encode returned partial wire %x with error %v", wire, err)
		}
		p2d2bRequireCode(t, err, ErrUnsupportedRule, "", "", "nascodec.test.p2d3b.v1.P2D3BMisalignedStart")
	})

	t.Run("non-octet-aligned width fails closed", func(t *testing.T) {
		msg := p2d3bMessage(t, schema)
		ie := p2d3bChild(t, msg, "misaligned_width_ie")
		p2d2bSetBytes(t, ie, "data", []byte{0x01, 0x02})
		_, err := schema.Encode(msg.Interface(), EncodeOptions{})
		p2d2bRequireCode(t, err, ErrUnsupportedRule, "", "", "nascodec.test.p2d3b.v1.P2D3BMisalignedWidth")
	})

	t.Run("conditional value present while its condition is false", func(t *testing.T) {
		msg := p2d3bMessage(t, schema)
		conditional := p2d3bChild(t, msg, "conditional_ie")
		p2d2bSetUint(t, conditional, "base", 0x11)
		p2d2bSetBytes(t, conditional, "blob", []byte{0x22, 0x33})
		_, err := schema.Encode(msg.Interface(), EncodeOptions{Context: map[string]bool{"p2d3b_blob": false}})
		p2d2bRequireCode(t, err, ErrConditionViolation, "R-P2D3B-BLOB", "blob", "nascodec.test.p2d3b.v1.P2D3BConditional")
	})

	t.Run("truncated fixed-width bytes on Decode", func(t *testing.T) {
		_, err := schema.Decode(mustHex(t, "7b0000c171025a11"), DecodeOptions{})
		p2d2bRequireCode(t, err, ErrTruncated, "", "", "")
	})

	t.Run("wrong fixed spare bits on Decode", func(t *testing.T) {
		_, err := schema.Decode(mustHex(t, "7b0000c171066a1122334455"), DecodeOptions{})
		p2d2bRequireCode(t, err, ErrFixedBits, "", "", "")
	})

	t.Run("conditional false with a present blob leaves trailing octets", func(t *testing.T) {
		_, err := schema.Decode(mustHex(t, "7b0000c17403112233"), DecodeOptions{Context: map[string]bool{"p2d3b_blob": false}})
		p2d2bRequireCode(t, err, ErrTrailingOctets, "", "", "")
	})

	t.Run("conditional true without its blob is truncated", func(t *testing.T) {
		_, err := schema.Decode(mustHex(t, "7b0000c1740111"), DecodeOptions{Context: map[string]bool{"p2d3b_blob": true}})
		p2d2bRequireCode(t, err, ErrTruncated, "", "", "")
	})

	t.Run("non-octet-aligned start fails closed on Decode", func(t *testing.T) {
		_, err := schema.Decode(mustHex(t, "7b0000c1720401020304"), DecodeOptions{})
		p2d2bRequireCode(t, err, ErrUnsupportedRule, "", "", "nascodec.test.p2d3b.v1.P2D3BMisalignedStart")
	})
}
