package nascodec

import (
	"bytes"
	"os"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

const phase2d3cFixtureDescriptorPath = "testdata/schema/phase2d3c.descriptor.pb"

func loadPhase2D3CFixture(t *testing.T) *Schema {
	t.Helper()
	raw, err := os.ReadFile(phase2d3cFixtureDescriptorPath)
	if err != nil {
		t.Fatalf("read phase2d3c fixture descriptor: %v", err)
	}
	schema, err := Load(raw, LoadOptions{})
	if err != nil {
		t.Fatalf("load phase2d3c fixture descriptor: %v", err)
	}
	return schema
}

func p2d3cMessage(t *testing.T, schema *Schema) protoreflect.Message {
	t.Helper()
	mt, ok := schema.MessageByFullName("nascodec.test.p2d3c.v1.P2D3CMessage")
	if !ok {
		t.Fatal("schema has no synthetic P2D3CMessage")
	}
	msg := dynamicpb.NewMessage(mt.Desc)
	fields := msg.Descriptor().Fields()
	set := func(name string, value protoreflect.Value) {
		fd := fields.ByName(protoreflect.Name(name))
		if fd == nil {
			t.Fatalf("P2D3CMessage has no header field %s", name)
		}
		msg.Set(fd, value)
	}
	set("extended_protocol_discriminator", protoreflect.ValueOfEnum(protoreflect.EnumNumber(mt.Meta.ExtendedProtocolDiscriminator)))
	set("session_identity", protoreflect.ValueOfUint32(0))
	set("procedure_transaction_identity", protoreflect.ValueOfUint32(0))
	set("message_type", protoreflect.ValueOfEnum(protoreflect.EnumNumber(mt.Meta.MessageTypeCode)))
	return msg
}

func p2d3cChild(t *testing.T, msg protoreflect.Message, fieldName string) protoreflect.Message {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil || fd.Kind() != protoreflect.MessageKind || fd.IsList() {
		t.Fatalf("%s has no singular message field %s", msg.Descriptor().FullName(), fieldName)
	}
	return msg.Mutable(fd).Message()
}

type p2d3cPositiveCase struct {
	name     string
	context  map[string]bool
	build    func(t *testing.T, msg protoreflect.Message)
	wantWire string
	verify   func(t *testing.T, decoded *Decoded)
}

func runP2D3CPositiveCases(t *testing.T, schema *Schema, cases []p2d3cPositiveCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := p2d3cMessage(t, schema)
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

func TestSequentialCountFieldWidthOverflow(t *testing.T) {
	if !sequentialCountFitsWidth(1, 0) || !sequentialCountFitsWidth(1, 255) {
		t.Fatal("one-octet count did not accept 0 and 255")
	}
	if sequentialCountFitsWidth(1, 256) {
		t.Fatal("one-octet count accepted 256")
	}
	if !sequentialCountFitsWidth(2, 65535) || sequentialCountFitsWidth(2, 65536) {
		t.Fatal("two-octet count capacity check is wrong")
	}
	if !sequentialCountFitsWidth(8, 1<<62) {
		t.Fatal("eight-octet count rejected a representable int")
	}
	if sequentialCountFitsWidth(1, -1) {
		t.Fatal("negative count accepted")
	}
}

func TestPhase2D3CLengthDerivationRoundTrip(t *testing.T) {
	schema := loadPhase2D3CFixture(t)
	gateTrue := map[string]bool{"p2d3c_gate": true, "p2d3c_items": false}
	gateFalse := map[string]bool{"p2d3c_gate": false, "p2d3c_items": false}

	runP2D3CPositiveCases(t, schema, []p2d3cPositiveCase{
		{
			name:    "following length covers multiple fields and a selected block",
			context: gateTrue,
			build: func(t *testing.T, msg protoreflect.Message) {
				multi := p2d3cChild(t, msg, "multi_ie")
				p2d2bSetUint(t, multi, "length", 0x7F)
				p2d2bSetUint(t, multi, "prefix", 0x11)
				p2d2bSetUint(t, multi, "suffix", 0x22)
				p2d2bSetUint(t, multi, "gated", 0x33)
			},
			wantWire: "7a0000c1710403112233",
		},
		{
			name:    "following length changes when the block is unselected",
			context: gateFalse,
			build: func(t *testing.T, msg protoreflect.Message) {
				multi := p2d3cChild(t, msg, "multi_ie")
				p2d2bSetUint(t, multi, "length", 0x7F)
				p2d2bSetUint(t, multi, "prefix", 0x11)
				p2d2bSetUint(t, multi, "suffix", 0x22)
			},
			wantWire: "7a0000c17103021122",
		},
		{
			name: "named scalar length measures bytes",
			build: func(t *testing.T, msg protoreflect.Message) {
				named := p2d3cChild(t, msg, "named_ie")
				p2d2bSetUint(t, named, "length", 0x7F)
				p2d2bSetBytes(t, named, "payload", []byte{0xAA, 0xBB, 0xCC})
			},
			wantWire: "7a0000c1720403aabbcc",
		},
		{
			name: "outer following length contains an inner named scalar length",
			build: func(t *testing.T, msg protoreflect.Message) {
				outer := p2d3cChild(t, msg, "outer_ie")
				p2d2bSetUint(t, outer, "length", 0x7F)
				p2d2bSetUint(t, outer, "id_length", 0x7F)
				p2d2bSetBytes(t, outer, "identifier", []byte{0xAA, 0xBB})
				p2d2bSetBytes(t, outer, "extra", []byte{0xCC, 0xDD})
				child := p2d3cChild(t, outer, "child")
				p2d2bSetUint(t, child, "value", 0xEE)
			},
			wantWire: "7a0000c173070602aabbccddee",
		},
		{
			name:    "length inside a block measures a repeated list outside the block",
			context: map[string]bool{"p2d3c_gate": false, "p2d3c_items": true},
			build: func(t *testing.T, msg protoreflect.Message) {
				repeated := p2d3cChild(t, msg, "repeat_ie")
				p2d2bSetUint(t, repeated, "items_length", 0x7F)
				items := repeated.Mutable(repeated.Descriptor().Fields().ByName("items")).List()
				for _, v := range []uint32{0x11, 0x22, 0x33} {
					item := dynamicpb.NewMessage(repeated.Descriptor().Fields().ByName("items").Message())
					p2d2bSetUint(t, item, "value", v)
					items.Append(protoreflect.ValueOfMessage(item))
				}
			},
			wantWire: "7a0000c1740403112233",
		},
		{
			name:    "length inside a block with an empty repeated list",
			context: map[string]bool{"p2d3c_gate": false, "p2d3c_items": true},
			build: func(t *testing.T, msg protoreflect.Message) {
				repeated := p2d3cChild(t, msg, "repeat_ie")
				p2d2bSetUint(t, repeated, "items_length", 0x7F)
			},
			wantWire: "7a0000c1740100",
		},
		{
			name:    "unselected length block with no items",
			context: map[string]bool{"p2d3c_gate": false, "p2d3c_items": false},
			build: func(t *testing.T, msg protoreflect.Message) {
				_ = p2d3cChild(t, msg, "repeat_ie")
			},
			wantWire: "7a0000c17400",
		},
		{
			name: "discriminator selects a constant length",
			build: func(t *testing.T, msg protoreflect.Message) {
				constant := p2d3cChild(t, msg, "constant_ie")
				p2d2bSetUint(t, constant, "mode", 1)
				p2d2bSetUint(t, constant, "length", 0x7F)
				p2d2bSetBytes(t, constant, "payload", []byte{0xAA, 0xBB})
			},
			wantWire: "7a0000c175040102aabb",
		},
		{
			name: "other discriminator selects following length",
			build: func(t *testing.T, msg protoreflect.Message) {
				constant := p2d3cChild(t, msg, "constant_ie")
				p2d2bSetUint(t, constant, "mode", 2)
				p2d2bSetUint(t, constant, "length", 0x7F)
				p2d2bSetBytes(t, constant, "payload", []byte{0xAA, 0xBB, 0xCC})
			},
			wantWire: "7a0000c175050203aabbcc",
		},
		{
			name: "named length measures a scalar octet span",
			build: func(t *testing.T, msg protoreflect.Message) {
				counter := p2d3cChild(t, msg, "counter_ie")
				p2d2bSetUint(t, counter, "length", 0x7F)
				p2d2bSetUint(t, counter, "counter", 0x1234)
			},
			wantWire: "7a0000c17603021234",
		},
		{
			name: "cross-message count is derived from the child list",
			build: func(t *testing.T, msg protoreflect.Message) {
				container := p2d3cChild(t, msg, "count_ie")
				p2d2bSetUint(t, container, "count", 0x7F)
				child := p2d3cChild(t, container, "child")
				items := child.Mutable(child.Descriptor().Fields().ByName("items")).List()
				for _, v := range []uint32{0xAA, 0xBB} {
					item := dynamicpb.NewMessage(child.Descriptor().Fields().ByName("items").Message())
					p2d2bSetUint(t, item, "value", v)
					items.Append(protoreflect.ValueOfMessage(item))
				}
			},
			wantWire: "7a0000c177040202aabb",
		},
		{
			name: "cross-message count with an empty child list",
			build: func(t *testing.T, msg protoreflect.Message) {
				container := p2d3cChild(t, msg, "count_ie")
				p2d2bSetUint(t, container, "count", 0x7F)
				_ = p2d3cChild(t, container, "child")
			},
			wantWire: "7a0000c177020000",
		},
		{
			name:    "bare conditional message field is encoded when its condition is true",
			context: map[string]bool{"p2d3c_bare_msg": true},
			build: func(t *testing.T, msg protoreflect.Message) {
				bare := p2d3cChild(t, msg, "bare_msg_ie")
				p2d2bSetUint(t, bare, "base", 0x11)
				child := p2d3cChild(t, bare, "child")
				p2d2bSetUint(t, child, "value", 0x22)
			},
			wantWire: "7a0000c178021122",
		},
		{
			name:    "bare conditional bytes field is encoded when its condition is true",
			context: map[string]bool{"p2d3c_bare_bytes": true},
			build: func(t *testing.T, msg protoreflect.Message) {
				bare := p2d3cChild(t, msg, "bare_bytes_ie")
				p2d2bSetUint(t, bare, "base", 0x11)
				p2d2bSetBytes(t, bare, "blob", []byte{0xAA, 0xBB})
			},
			wantWire: "7a0000c1790311aabb",
		},
		{
			name: "octet-aligned repeated bytes elements",
			build: func(t *testing.T, msg protoreflect.Message) {
				root := p2d3cChild(t, msg, "rep_bytes_ie")
				chunks := root.Mutable(root.Descriptor().Fields().ByName("chunks")).List()
				chunks.Append(protoreflect.ValueOfBytes([]byte{0xAA, 0xBB}))
				chunks.Append(protoreflect.ValueOfBytes([]byte{0xCC, 0xDD}))
			},
			wantWire: "7a0000c17a04aabbccdd",
		},
		{
			name: "repeated 64-bit scalar elements",
			build: func(t *testing.T, msg protoreflect.Message) {
				root := p2d3cChild(t, msg, "rep64_ie")
				values := root.Mutable(root.Descriptor().Fields().ByName("values")).List()
				values.Append(protoreflect.ValueOfUint64(0x0102030405060708))
				values.Append(protoreflect.ValueOfUint64(0x1112131415161718))
			},
			wantWire: "7a0000c17c1001020304050607081112131415161718",
		},
		{
			name: "named length includes the length field itself",
			build: func(t *testing.T, msg protoreflect.Message) {
				inclusive := p2d3cChild(t, msg, "inclusive_ie")
				p2d2bSetUint(t, inclusive, "length", 0x7F)
				p2d2bSetBytes(t, inclusive, "payload", []byte{0xAA, 0xBB})
			},
			wantWire: "7a0000c17d0303aabb",
		},
	})
}

func TestPhase2D3CLengthDerivationFailures(t *testing.T) {
	schema := loadPhase2D3CFixture(t)
	gateFalse := map[string]bool{"p2d3c_gate": false, "p2d3c_items": false}

	t.Run("conditional scalar present while its condition is false", func(t *testing.T) {
		msg := p2d3cMessage(t, schema)
		multi := p2d3cChild(t, msg, "multi_ie")
		p2d2bSetUint(t, multi, "prefix", 0x11)
		p2d2bSetUint(t, multi, "suffix", 0x22)
		p2d2bSetUint(t, multi, "gated", 0x33)
		_, err := schema.Encode(msg.Interface(), EncodeOptions{Context: gateFalse})
		p2d2bRequireCode(t, err, ErrConditionViolation, "R-P2D3C-GATE", "gated", "nascodec.test.p2d3c.v1.P2D3CMulti")
	})

	t.Run("constant measure rejects different following content", func(t *testing.T) {
		msg := p2d3cMessage(t, schema)
		constant := p2d3cChild(t, msg, "constant_ie")
		p2d2bSetUint(t, constant, "mode", 1)
		p2d2bSetBytes(t, constant, "payload", []byte{0xAA, 0xBB, 0xCC})
		_, err := schema.Encode(msg.Interface(), EncodeOptions{})
		p2d2bRequireCode(t, err, ErrInvalidLength, "", "", "nascodec.test.p2d3c.v1.P2D3CConstant")
	})

	t.Run("following length larger than the available element", func(t *testing.T) {
		_, err := schema.Decode(mustHex(t, "7a0000c17103051122"), DecodeOptions{Context: gateFalse})
		p2d2bRequireCode(t, err, ErrInvalidLength, "", "", "")
	})

	t.Run("named length larger than the available payload", func(t *testing.T) {
		_, err := schema.Decode(mustHex(t, "7a0000c1720305aabb"), DecodeOptions{})
		p2d2bRequireCode(t, err, ErrInvalidLength, "", "", "")
	})

	t.Run("nested scalar length disagrees with the scalar span", func(t *testing.T) {
		_, err := schema.Decode(mustHex(t, "7a0000c17603011234"), DecodeOptions{})
		p2d2bRequireCode(t, err, ErrInvalidLength, "", "", "")
	})

	t.Run("outer length boundary disagrees after the inner length", func(t *testing.T) {
		_, err := schema.Decode(mustHex(t, "7a0000c173080702aabbccddeeff"), DecodeOptions{})
		p2d2bRequireCode(t, err, ErrInvalidLength, "", "", "")
	})

	t.Run("constant mode with the wrong declared length", func(t *testing.T) {
		_, err := schema.Decode(mustHex(t, "7a0000c175050103aabbcc"), DecodeOptions{})
		p2d2bRequireCode(t, err, ErrInvalidLength, "", "", "")
	})

	t.Run("repeated list length larger than the available items", func(t *testing.T) {
		_, err := schema.Decode(mustHex(t, "7a0000c1740405112233"), DecodeOptions{Context: map[string]bool{"p2d3c_items": true}})
		p2d2bRequireCode(t, err, ErrInvalidLength, "", "", "")
	})

	t.Run("cross-message count disagrees with the child list", func(t *testing.T) {
		_, err := schema.Decode(mustHex(t, "7a0000c177040502aabb"), DecodeOptions{})
		p2d2bRequireCode(t, err, ErrInvalidLength, "", "", "")
	})

	t.Run("bare conditional message field cannot be skipped symmetrically", func(t *testing.T) {
		msg := p2d3cMessage(t, schema)
		bare := p2d3cChild(t, msg, "bare_msg_ie")
		p2d2bSetUint(t, bare, "base", 0x11)
		_, err := schema.Encode(msg.Interface(), EncodeOptions{Context: map[string]bool{"p2d3c_bare_msg": false}})
		p2d2bRequireCode(t, err, ErrUnsupportedRule, "", "", "nascodec.test.p2d3c.v1.P2D3CBareMessage")
	})

	t.Run("bare conditional bytes field cannot be skipped symmetrically", func(t *testing.T) {
		msg := p2d3cMessage(t, schema)
		bare := p2d3cChild(t, msg, "bare_bytes_ie")
		p2d2bSetUint(t, bare, "base", 0x11)
		_, err := schema.Encode(msg.Interface(), EncodeOptions{Context: map[string]bool{"p2d3c_bare_bytes": false}})
		p2d2bRequireCode(t, err, ErrUnsupportedRule, "", "", "nascodec.test.p2d3c.v1.P2D3CBareBytes")
	})

	t.Run("non-octet-aligned repeated bytes element fails closed", func(t *testing.T) {
		msg := p2d3cMessage(t, schema)
		root := p2d3cChild(t, msg, "rep_bytes_unaligned_ie")
		chunks := root.Mutable(root.Descriptor().Fields().ByName("chunks")).List()
		chunks.Append(protoreflect.ValueOfBytes([]byte{0xAA, 0xBB}))
		_, err := schema.Encode(msg.Interface(), EncodeOptions{})
		p2d2bRequireCode(t, err, ErrUnsupportedRule, "", "", "nascodec.test.p2d3c.v1.P2D3CRepBytesUnaligned")
	})
}

func TestPhase2D3CLayoutDepthGuard(t *testing.T) {
	schema := loadPhase2D3CFixture(t)
	rule, ok := schema.Rule("R-P2D3C-NAMED-LAYOUT")
	if !ok {
		t.Fatal("fixture has no named layout rule")
	}
	md, err := schema.resolveMessage("nascodec.test.p2d3c.v1.P2D3CNamed")
	if err != nil {
		t.Fatal(err)
	}
	ctx := &evalContext{schema: schema, layoutDepth: maxLayoutRecursionDepth}
	if _, err := schema.encodeLayout(rule, md, dynamicpb.NewMessage(md), ctx); err == nil {
		t.Fatal("encodeLayout exceeded the depth guard without an error")
	} else {
		p2d2bRequireCode(t, err, ErrUnsupportedRule, "", "", "")
	}
	ctx = &evalContext{schema: schema, layoutDepth: maxLayoutRecursionDepth}
	if _, err := schema.decodeLayout(rule, md, dynamicpb.NewMessage(md), nil, ctx); err == nil {
		t.Fatal("decodeLayout exceeded the depth guard without an error")
	} else {
		p2d2bRequireCode(t, err, ErrUnsupportedRule, "", "", "")
	}
}
