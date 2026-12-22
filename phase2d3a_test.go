package nascodec

import (
	"bytes"
	"os"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

const phase2d3aFixtureDescriptorPath = "testdata/schema/phase2d3a.descriptor.pb"

func loadPhase2D3AFixture(t *testing.T) *Schema {
	t.Helper()
	raw, err := os.ReadFile(phase2d3aFixtureDescriptorPath)
	if err != nil {
		t.Fatalf("read phase2d3a fixture descriptor: %v", err)
	}
	schema, err := Load(raw, LoadOptions{})
	if err != nil {
		t.Fatalf("load phase2d3a fixture descriptor: %v", err)
	}
	return schema
}

func p2d3aMessage(t *testing.T, schema *Schema, pti uint32) protoreflect.Message {
	t.Helper()
	mt, ok := schema.MessageByFullName("nascodec.test.p2d3a.v1.P2D3AMessage")
	if !ok {
		t.Fatal("schema has no synthetic P2D3AMessage")
	}
	msg := dynamicpb.NewMessage(mt.Desc)
	fields := msg.Descriptor().Fields()
	set := func(name string, value protoreflect.Value) {
		fd := fields.ByName(protoreflect.Name(name))
		if fd == nil {
			t.Fatalf("P2D3AMessage has no header field %s", name)
		}
		msg.Set(fd, value)
	}
	set("extended_protocol_discriminator", protoreflect.ValueOfEnum(protoreflect.EnumNumber(mt.Meta.ExtendedProtocolDiscriminator)))
	set("session_identity", protoreflect.ValueOfUint32(0))
	set("procedure_transaction_identity", protoreflect.ValueOfUint32(pti))
	set("message_type", protoreflect.ValueOfEnum(protoreflect.EnumNumber(mt.Meta.MessageTypeCode)))
	return msg
}

func p2d3aMutableMessage(t *testing.T, msg protoreflect.Message, fieldName string) protoreflect.Message {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil || fd.Kind() != protoreflect.MessageKind || fd.IsList() {
		t.Fatalf("%s has no singular message field %s", msg.Descriptor().FullName(), fieldName)
	}
	return msg.Mutable(fd).Message()
}

func p2d3aFillChild(t *testing.T, parent protoreflect.Message, fieldName string, kind uint32, values ...uint32) protoreflect.Message {
	t.Helper()
	child := p2d3aMutableMessage(t, parent, fieldName)
	p2d2bSetUint(t, child, "kind", kind)
	list := child.Mutable(child.Descriptor().Fields().ByName("values")).List()
	for _, v := range values {
		list.Append(protoreflect.ValueOfUint32(v))
	}
	return child
}

func p2d3aAppendZeroItems(t *testing.T, listMessage protoreflect.Message, count int) {
	t.Helper()
	fd := listMessage.Descriptor().Fields().ByName("items")
	if fd == nil || !fd.IsList() || fd.Message() == nil {
		t.Fatalf("%s has no repeated items message field", listMessage.Descriptor().FullName())
	}
	list := listMessage.Mutable(fd).List()
	for i := 0; i < count; i++ {
		list.Append(protoreflect.ValueOfMessage(dynamicpb.NewMessage(fd.Message())))
	}
}

type p2d3aItemSpec struct {
	id          uint32
	condKind    *uint32
	condValues  []uint32
	childKind   uint32
	childValues []uint32
}

type p2d3aRootSpec struct {
	mode           uint32
	gate           bool
	gatedScalars   []uint32
	gatedBase      uint32
	gatedExtra     *uint32
	child1Kind     uint32
	child1Values   []uint32
	child2Kind     uint32
	child2Values   []uint32
	lengthKind     uint32
	lengthValues   []uint32
	lengthOverride *uint32
	items          []p2d3aItemSpec
	zeroItems      int
}

func p2d3aFillRoot(t *testing.T, root protoreflect.Message, spec p2d3aRootSpec) {
	t.Helper()
	p2d2bSetUint(t, root, "mode", spec.mode)
	if spec.gate {
		gs := root.Mutable(root.Descriptor().Fields().ByName("gated_scalars")).List()
		for _, v := range spec.gatedScalars {
			gs.Append(protoreflect.ValueOfUint32(v))
		}
		gated := p2d3aMutableMessage(t, root, "gated_child")
		p2d2bSetUint(t, gated, "base", spec.gatedBase)
		if spec.gatedExtra != nil {
			p2d2bSetUint(t, gated, "extra", *spec.gatedExtra)
		}
	}
	p2d3aFillChild(t, root, "child", spec.child1Kind, spec.child1Values...)
	p2d3aFillChild(t, root, "child2", spec.child2Kind, spec.child2Values...)
	ld := p2d3aMutableMessage(t, root, "length_delimited")
	p2d3aFillChild(t, ld, "child", spec.lengthKind, spec.lengthValues...)
	if spec.lengthOverride != nil {
		p2d2bSetUint(t, ld, "child_length", *spec.lengthOverride)
	}
	ml := p2d3aMutableMessage(t, root, "message_list")
	items := ml.Mutable(ml.Descriptor().Fields().ByName("items")).List()
	itemDesc := ml.Descriptor().Fields().ByName("items").Message()
	for _, itemSpec := range spec.items {
		item := dynamicpb.NewMessage(itemDesc)
		p2d2bSetUint(t, item, "id", itemSpec.id)
		if itemSpec.condKind != nil {
			p2d3aFillChild(t, item, "conditional_child", *itemSpec.condKind, itemSpec.condValues...)
		}
		p2d3aFillChild(t, item, "child", itemSpec.childKind, itemSpec.childValues...)
		items.Append(protoreflect.ValueOfMessage(item))
	}
	zl := p2d3aMutableMessage(t, root, "zero_list")
	p2d3aAppendZeroItems(t, zl, spec.zeroItems)
}

type p2d3aPositiveCase struct {
	name     string
	context  map[string]bool
	build    func(t *testing.T, msg protoreflect.Message)
	wantWire string
	verify   func(t *testing.T, decoded *Decoded)
}

func runP2D3APositiveCases(t *testing.T, schema *Schema, cases []p2d3aPositiveCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := p2d3aMessage(t, schema, 0)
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

func p2d3aRootOf(t *testing.T, decoded *Decoded) protoreflect.Message {
	t.Helper()
	return p2d2bIE(t, decoded.Message.ProtoReflect(), "root_ie")
}

// TestPhase2D3AMessageFieldCompositeRoundTrip covers singular message fields,
// consecutive and multi-level nested messages, repeated message and scalar
// FIELD steps, mixed lengths, the parent/child condition and zero-length
// elements. Every wire expectation is fixed independently in the table.
func TestPhase2D3AMessageFieldCompositeRoundTrip(t *testing.T) {
	schema := loadPhase2D3AFixture(t)
	extra := uint32(0x20)
	condKind := uint32(0x05)
	gatedContext := map[string]bool{"p2d3a_gate": true}

	runP2D3APositiveCases(t, schema, []p2d3aPositiveCase{
		{
			name:    "gate true with parent-driven child field",
			context: gatedContext,
			build: func(t *testing.T, msg protoreflect.Message) {
				root := p2d3aMutableMessage(t, msg, "root_ie")
				p2d3aFillRoot(t, root, p2d3aRootSpec{
					mode:         1,
					gate:         true,
					gatedScalars: []uint32{0xAA, 0xBB},
					gatedBase:    0x10,
					gatedExtra:   &extra,
					child1Kind:   1,
					child1Values: []uint32{0x11, 0x22},
					child2Kind:   2,
					lengthKind:   3,
					lengthValues: []uint32{0x33},
					items: []p2d3aItemSpec{{
						id:        0x40,
						childKind: 4,
					}},
					zeroItems: 2,
				})
			},
			wantWire: "7c0000c171150102aabb1020010211220200030301330140040002",
			verify: func(t *testing.T, decoded *Decoded) {
				root := p2d3aRootOf(t, decoded)
				gated := root.Get(root.Descriptor().Fields().ByName("gated_child")).Message()
				if got := gated.Get(gated.Descriptor().Fields().ByName("extra")).Uint(); got != 0x20 {
					t.Errorf("gated_child.extra = 0x%x, want 0x20", got)
				}
				zero := p2d3aMutableMessage(t, root, "zero_list")
				if got := zero.Get(zero.Descriptor().Fields().ByName("items")).List().Len(); got != 2 {
					t.Errorf("zero_list.items = %d, want 2", got)
				}
			},
		},
		{
			name:    "gate false omits the block and nested messages still decode",
			context: map[string]bool{"p2d3a_gate": false},
			build: func(t *testing.T, msg protoreflect.Message) {
				root := p2d3aMutableMessage(t, msg, "root_ie")
				p2d3aFillRoot(t, root, p2d3aRootSpec{
					mode:         0,
					child1Kind:   1,
					child1Values: []uint32{0x11, 0x22},
					child2Kind:   2,
					lengthKind:   3,
					lengthValues: []uint32{0x33},
					items: []p2d3aItemSpec{{
						id:        0x40,
						childKind: 4,
					}},
					zeroItems: 0,
				})
			},
			wantWire: "7c0000c1711000010211220200030301330140040000",
			verify: func(t *testing.T, decoded *Decoded) {
				root := p2d3aRootOf(t, decoded)
				if p2d2bHas(t, root, "gated_child") {
					t.Error("gated_child is present although the gate is false")
				}
				zero := p2d3aMutableMessage(t, root, "zero_list")
				if got := zero.Get(zero.Descriptor().Fields().ByName("items")).List().Len(); got != 0 {
					t.Errorf("zero_list.items = %d, want 0", got)
				}
			},
		},
		{
			name:    "repeated message fields with different lengths and per-instance conditions",
			context: map[string]bool{"p2d3a_gate": false},
			build: func(t *testing.T, msg protoreflect.Message) {
				root := p2d3aMutableMessage(t, msg, "root_ie")
				p2d3aFillRoot(t, root, p2d3aRootSpec{
					mode:         2,
					child1Kind:   1,
					child1Values: []uint32{0x11},
					child2Kind:   2,
					lengthKind:   3,
					lengthValues: []uint32{0x33},
					items: []p2d3aItemSpec{
						{id: 1, condKind: &condKind, condValues: []uint32{0x55}, childKind: 4},
						{id: 2, childKind: 6, childValues: []uint32{0x66, 0x77}},
					},
					zeroItems: 0,
				})
			},
			wantWire: "7c0000c171170201011102000303013302010501550400020602667700",
			verify: func(t *testing.T, decoded *Decoded) {
				root := p2d3aRootOf(t, decoded)
				list := root.Get(root.Descriptor().Fields().ByName("message_list")).Message().Get(root.Get(root.Descriptor().Fields().ByName("message_list")).Message().Descriptor().Fields().ByName("items")).List()
				if list.Len() != 2 {
					t.Fatalf("message_list.items = %d, want 2", list.Len())
				}
				first := list.Get(0).Message()
				if !p2d2bHas(t, first, "conditional_child") {
					t.Error("first item lost its conditional child")
				}
				second := list.Get(1).Message()
				if p2d2bHas(t, second, "conditional_child") {
					t.Error("second item gained a conditional child")
				}
			},
		},
		{
			name:    "gate true with parent condition false in the child",
			context: gatedContext,
			build: func(t *testing.T, msg protoreflect.Message) {
				root := p2d3aMutableMessage(t, msg, "root_ie")
				p2d3aFillRoot(t, root, p2d3aRootSpec{
					mode:         0,
					gate:         true,
					gatedScalars: []uint32{0xCC},
					gatedBase:    0x30,
					child1Kind:   1,
					child2Kind:   2,
					lengthKind:   3,
				})
			},
			wantWire: "7c0000c1710d0001cc30010002000203000000",
			verify: func(t *testing.T, decoded *Decoded) {
				root := p2d3aRootOf(t, decoded)
				gated := p2d3aMutableMessage(t, root, "gated_child")
				if p2d2bHas(t, gated, "extra") {
					t.Error("gated_child.extra is present although the parent mode is not 1")
				}
			},
		},
		{
			name:    "empty children and zero counts",
			context: map[string]bool{"p2d3a_gate": false},
			build: func(t *testing.T, msg protoreflect.Message) {
				root := p2d3aMutableMessage(t, msg, "root_ie")
				p2d3aFillRoot(t, root, p2d3aRootSpec{})
			},
			wantWire: "7c0000c1710a00000000000200000000",
		},
		{
			name:    "caller-supplied length is derived from the child value",
			context: map[string]bool{"p2d3a_gate": false},
			build: func(t *testing.T, msg protoreflect.Message) {
				root := p2d3aMutableMessage(t, msg, "root_ie")
				wrong := uint32(0x7F)
				p2d3aFillRoot(t, root, p2d3aRootSpec{
					mode:           0,
					lengthKind:     3,
					lengthValues:   []uint32{0x33},
					lengthOverride: &wrong,
				})
			},
			wantWire: "7c0000c1710b0000000000030301330000",
		},
		{
			name:    "caller-supplied count is derived from the repeated list",
			context: nil,
			build: func(t *testing.T, msg protoreflect.Message) {
				child := p2d3aMutableMessage(t, msg, "child_ie")
				p2d2bSetUint(t, child, "kind", 0x05)
				p2d2bSetUint(t, child, "count", 0x7F)
				child.Mutable(child.Descriptor().Fields().ByName("values")).List().Append(protoreflect.ValueOfUint32(0x11))
			},
			wantWire: "7c0000c17503050111",
		},
	})
}

func TestPhase2D3AMessageFieldLengthDelimited(t *testing.T) {
	schema := loadPhase2D3AFixture(t)
	runP2D3APositiveCases(t, schema, []p2d3aPositiveCase{
		{
			name: "derived length with one child message",
			build: func(t *testing.T, msg protoreflect.Message) {
				ld := p2d3aMutableMessage(t, msg, "length_ie")
				p2d3aFillChild(t, ld, "child", 3, 0x33)
			},
			wantWire: "7c0000c1760403030133",
		},
		{
			name: "caller-supplied length is replaced by the derived length",
			build: func(t *testing.T, msg protoreflect.Message) {
				ld := p2d3aMutableMessage(t, msg, "length_ie")
				p2d3aFillChild(t, ld, "child", 3, 0x33)
				p2d2bSetUint(t, ld, "child_length", 0x7F)
			},
			wantWire: "7c0000c1760403030133",
		},
	})

	t.Run("declared length larger than the remaining value is rejected", func(t *testing.T) {
		_, err := schema.Decode(mustHex(t, "7c0000c1760405030133"), DecodeOptions{})
		p2d2bRequireCode(t, err, ErrInvalidLength, "", "", "")
	})
	t.Run("declared length smaller than the child value is rejected", func(t *testing.T) {
		_, err := schema.Decode(mustHex(t, "7c0000c1760402030133"), DecodeOptions{})
		p2d2bRequireCode(t, err, ErrTruncated, "", "", "")
	})
}

func TestPhase2D3AMessageFieldOpenBoundary(t *testing.T) {
	schema := loadPhase2D3AFixture(t)
	runP2D3APositiveCases(t, schema, []p2d3aPositiveCase{
		{
			name: "terminal open-ended child uses the enclosing value boundary",
			build: func(t *testing.T, msg protoreflect.Message) {
				root := p2d3aMutableMessage(t, msg, "open_ie")
				p2d2bSetUint(t, root, "prefix", 0xAA)
				open := p2d3aMutableMessage(t, root, "open")
				p2d2bSetBytes(t, open, "data", []byte{0xBB, 0xCC, 0xDD})
			},
			wantWire: "7c0000c17304aabbccdd",
		},
	})

	t.Run("non-terminal open-ended child fails closed on Encode", func(t *testing.T) {
		msg := p2d3aMessage(t, schema, 0)
		root := p2d3aMutableMessage(t, msg, "bad_open_ie")
		p2d2bSetUint(t, root, "prefix", 0xAA)
		open := p2d3aMutableMessage(t, root, "open")
		p2d2bSetBytes(t, open, "data", []byte{0xBB, 0xCC, 0xDD})
		p2d3aFillChild(t, root, "suffix", 0)
		wire, err := schema.Encode(msg.Interface(), EncodeOptions{})
		if wire != nil {
			t.Errorf("Encode returned partial wire %x with error %v", wire, err)
		}
		p2d2bRequireCode(t, err, ErrUnsupportedRule, "", "bad_open_ie", "nascodec.test.p2d3a.v1.P2D3ABadOpenRoot")
	})
	t.Run("non-terminal open-ended child fails closed on Decode", func(t *testing.T) {
		_, err := schema.Decode(mustHex(t, "7c0000c17406aabbccdd0000"), DecodeOptions{})
		p2d2bRequireCode(t, err, ErrUnsupportedRule, "", "bad_open_ie", "nascodec.test.p2d3a.v1.P2D3ABadOpenRoot")
	})
}

func TestPhase2D3AMessageFieldRequiredChild(t *testing.T) {
	schema := loadPhase2D3AFixture(t)
	runP2D3APositiveCases(t, schema, []p2d3aPositiveCase{
		{
			name: "required child message is present",
			build: func(t *testing.T, msg protoreflect.Message) {
				root := p2d3aMutableMessage(t, msg, "required_ie")
				p2d2bSetUint(t, root, "head", 0xAA)
				p2d3aFillChild(t, root, "nested", 0x05)
			},
			wantWire: "7c0000c17203aa0500",
		},
	})

	t.Run("absent required child message fails with MISSING_MANDATORY", func(t *testing.T) {
		msg := p2d3aMessage(t, schema, 0)
		root := p2d3aMutableMessage(t, msg, "required_ie")
		p2d2bSetUint(t, root, "head", 0xAA)
		wire, err := schema.Encode(msg.Interface(), EncodeOptions{})
		if wire != nil {
			t.Errorf("Encode returned partial wire %x with error %v", wire, err)
		}
		p2d2bRequireCode(t, err, ErrMissingMandatory, "", "required_ie", "nascodec.test.p2d3a.v1.P2D3ARequired")
	})
}

func TestPhase2D3AMessageFieldTruncatedChild(t *testing.T) {
	schema := loadPhase2D3AFixture(t)
	ctx := map[string]bool{"p2d3a_gate": true}
	full := mustHex(t, "7c0000c171150102aabb1020010211220200030301330140040002")
	truncated := append([]byte(nil), full[:len(full)-1]...)
	truncated[5]-- // the IE value length now matches the shortened value
	if _, err := schema.Decode(truncated, DecodeOptions{Context: ctx}); err == nil {
		t.Fatal("Decode accepted a value truncated inside the final nested message")
	} else {
		p2d2bRequireCode(t, err, ErrTruncated, "", "", "")
	}
}

func TestPhase2D3AMessageFieldCountMismatch(t *testing.T) {
	schema := loadPhase2D3AFixture(t)
	// The child count byte claims two bare scalar elements but only one
	// element octet remains.
	_, err := schema.Decode(mustHex(t, "7c0000c17503050211"), DecodeOptions{})
	p2d2bRequireCode(t, err, ErrTruncated, "", "", "")
}
