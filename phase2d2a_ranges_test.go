package nascodec

import (
	"errors"
	"math"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

// mutatePhase2D2AParameterDescriptor changes the Phase 2-D.2-A synthetic
// pairing element's discriminator field type and its (nascodec.v1.nas) field
// metadata in a copy of the committed descriptor. It keeps every other part of
// the descriptor intact so Load and the runtime dispatcher see the same schema
// shape as the regular fixture.
func mutatePhase2D2AParameterDescriptor(t *testing.T, base *Schema, raw []byte, mutate func(t *testing.T, field *descriptorpb.FieldDescriptorProto, meta protoreflect.Message)) []byte {
	t.Helper()
	set := &descriptorpb.FileDescriptorSet{}
	if err := proto.Unmarshal(raw, set); err != nil {
		t.Fatalf("unmarshal phase2d2a descriptor: %v", err)
	}
	var file *descriptorpb.FileDescriptorProto
	for _, candidate := range set.File {
		if candidate.GetName() == "phase2d2a.proto" {
			file = candidate
			break
		}
	}
	if file == nil {
		t.Fatal("descriptor set has no phase2d2a.proto")
	}
	var target *descriptorpb.FieldDescriptorProto
	for _, message := range file.MessageType {
		if message.GetName() != "P2D2AParameter" {
			continue
		}
		for _, field := range message.Field {
			if field.GetName() == "parameter_type" {
				target = field
				break
			}
		}
	}
	if target == nil {
		t.Fatal("P2D2AParameter has no parameter_type discriminator field")
	}
	if target.Options == nil {
		target.Options = &descriptorpb.FieldOptions{}
	}
	meta, ok, err := decodeOption(target.GetOptions(), base.exts.field)
	if err != nil || !ok {
		t.Fatalf("decode parameter_type metadata: found=%v err=%v", ok, err)
	}
	mutate(t, target, meta)
	payload, err := proto.Marshal(meta.Interface())
	if err != nil {
		t.Fatalf("marshal parameter_type metadata: %v", err)
	}
	unknown := target.GetOptions().ProtoReflect().GetUnknown()
	unknown, err = replaceExtension(unknown, base.exts.field.Number(), payload)
	if err != nil {
		t.Fatalf("replace parameter_type metadata: %v", err)
	}
	target.GetOptions().ProtoReflect().SetUnknown(unknown)
	out, err := proto.Marshal(set)
	if err != nil {
		t.Fatalf("marshal mutated phase2d2a descriptor: %v", err)
	}
	return out
}

func setPhase2D2AFieldMetaUint64(t *testing.T, meta protoreflect.Message, name string, value uint64) {
	t.Helper()
	meta.Set(dynamicField(t, meta, name), protoreflect.ValueOfUint64(value))
}

func clearPhase2D2AFieldMeta(t *testing.T, meta protoreflect.Message, name string) {
	t.Helper()
	meta.Clear(dynamicField(t, meta, name))
}

func setPhase2D2AInt64List(t *testing.T, msg protoreflect.Message, name string, value int64) {
	t.Helper()
	list := msg.Mutable(dynamicField(t, msg, name)).List()
	list.Truncate(0)
	list.Append(protoreflect.ValueOfInt64(value))
}

// phase2D2ARangeDescriptor builds a Phase 2-D.2-A descriptor whose pairing
// discriminator has the supplied protobuf type and value_min/value_max
// metadata, with a single first and second pairing value.
func phase2D2ARangeDescriptor(t *testing.T, base *Schema, raw []byte, typ descriptorpb.FieldDescriptorProto_Type, min, max *uint64, first, second int64) []byte {
	t.Helper()
	withField := mutatePhase2D2AParameterDescriptor(t, base, raw, func(t *testing.T, field *descriptorpb.FieldDescriptorProto, meta protoreflect.Message) {
		field.Type = typ.Enum()
		if min == nil {
			clearPhase2D2AFieldMeta(t, meta, "value_min")
		} else {
			setPhase2D2AFieldMetaUint64(t, meta, "value_min", *min)
		}
		if max == nil {
			clearPhase2D2AFieldMeta(t, meta, "value_max")
		} else {
			setPhase2D2AFieldMetaUint64(t, meta, "value_max", *max)
		}
	})
	return mutateDescriptorFileOption(t, base, withField, "phase2d2a.proto", func(meta protoreflect.Message) {
		rule := schemaRule(t, meta, "R-P2D2A-PAIRING")
		consistency := rule.Mutable(dynamicField(t, rule, "consistency")).Message()
		sp := consistency.Mutable(dynamicField(t, consistency, "sequence_pairing")).Message()
		setPhase2D2AInt64List(t, sp, "first_values", first)
		setPhase2D2AInt64List(t, sp, "second_values", second)
	})
}

func p2d2aScalarValue(t *testing.T, fd protoreflect.FieldDescriptor, value int64) protoreflect.Value {
	t.Helper()
	switch fd.Kind() {
	case protoreflect.BoolKind:
		return protoreflect.ValueOfBool(value != 0)
	case protoreflect.EnumKind:
		return protoreflect.ValueOfEnum(protoreflect.EnumNumber(value))
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		return protoreflect.ValueOfInt32(int32(value))
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		return protoreflect.ValueOfInt64(value)
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		return protoreflect.ValueOfUint32(uint32(value))
	case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return protoreflect.ValueOfUint64(uint64(value))
	}
	t.Fatalf("unsupported discriminator kind %s", fd.Kind())
	return protoreflect.Value{}
}

func p2d2aPairingWithNumbers(t *testing.T, schema *Schema, numbers ...int64) protoreflect.Message {
	t.Helper()
	msg := p2d2aMessage(t, schema, "nascodec.test.p2d2a.v1.P2D2APairingMessage")
	md, err := schema.resolveMessage("nascodec.test.p2d2a.v1.P2D2AParameter")
	if err != nil {
		t.Fatalf("resolve P2D2AParameter: %v", err)
	}
	listFD := msg.Descriptor().Fields().ByName("parameters")
	if listFD == nil || !listFD.IsList() {
		t.Fatal("P2D2APairingMessage has no repeated parameters field")
	}
	disc := md.Fields().ByName("parameter_type")
	if disc == nil {
		t.Fatal("P2D2AParameter has no parameter_type field")
	}
	valueFD := md.Fields().ByName("value")
	if valueFD == nil {
		t.Fatal("P2D2AParameter has no value field")
	}
	list := msg.Mutable(listFD).List()
	for _, number := range numbers {
		elem := dynamicpb.NewMessage(md)
		elem.Set(disc, p2d2aScalarValue(t, disc, number))
		elem.Set(valueFD, protoreflect.ValueOfUint32(0))
		list.Append(protoreflect.ValueOfMessage(elem))
	}
	return msg
}

func p2d2aValidatePairingNumbers(t *testing.T, schema *Schema, numbers ...int64) error {
	t.Helper()
	msg := p2d2aPairingWithNumbers(t, schema, numbers...)
	return schema.validateMessageConsistency(msg, &evalContext{schema: schema})
}

// TestPhase2D2ADiscriminatorRangeLoadAndRuntimeAgreement loads descriptors
// covering signed, signed-negative, int32, uint32 and uint64 discriminator
// domains, then runs the same rule through the runtime dispatcher. A rule
// value accepted by Load must match the live discriminator value in the same
// signed or unsigned domain.
func TestPhase2D2ADiscriminatorRangeLoadAndRuntimeAgreement(t *testing.T) {
	base := loadPhase2D2AFixture(t)
	raw := phase2d2aBytes(t)
	zero := uint64(0)
	three := uint64(3)
	ten := uint64(10)
	maxUint32 := uint64(math.MaxUint32)
	maxUint64 := uint64(math.MaxUint64)
	cases := []struct {
		name   string
		typ    descriptorpb.FieldDescriptorProto_Type
		min    *uint64
		max    *uint64
		first  int64
		second int64
	}{
		{
			name:   "signed negative with only value_max",
			typ:    descriptorpb.FieldDescriptorProto_TYPE_INT64,
			max:    &ten,
			first:  -7,
			second: 3,
		},
		{
			name:   "signed positive value bounds",
			typ:    descriptorpb.FieldDescriptorProto_TYPE_INT64,
			min:    &three,
			max:    &ten,
			first:  3,
			second: 10,
		},
		{
			name:   "int32 boundaries with signed negative",
			typ:    descriptorpb.FieldDescriptorProto_TYPE_INT32,
			first:  math.MinInt32,
			second: math.MaxInt32,
		},
		{
			name:   "uint32 boundaries",
			typ:    descriptorpb.FieldDescriptorProto_TYPE_UINT32,
			min:    &zero,
			max:    &maxUint32,
			first:  0,
			second: math.MaxUint32,
		},
		{
			name:   "uint64 expressible rule-value boundary",
			typ:    descriptorpb.FieldDescriptorProto_TYPE_UINT64,
			max:    &maxUint64,
			first:  math.MaxInt64,
			second: 0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			descriptor := phase2D2ARangeDescriptor(t, base, raw, tc.typ, tc.min, tc.max, tc.first, tc.second)
			schema, err := Load(descriptor, LoadOptions{})
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			rule, ok := schema.Rule("R-P2D2A-PAIRING")
			if !ok || rule.Consistency == nil || rule.Consistency.SequencePairing == nil {
				t.Fatal("loaded schema has no R-P2D2A-PAIRING sequence-pairing payload")
			}
			sp := rule.Consistency.SequencePairing
			if len(sp.FirstValues) != 1 || sp.FirstValues[0] != tc.first ||
				len(sp.SecondValues) != 1 || sp.SecondValues[0] != tc.second {
				t.Fatalf("loaded pairing values = first %v second %v, want [%d] and [%d]",
					sp.FirstValues, sp.SecondValues, tc.first, tc.second)
			}

			if err := p2d2aValidatePairingNumbers(t, schema, tc.first, tc.second); err != nil {
				t.Fatalf("runtime valid pair: %v", err)
			}
			for _, unpaired := range []int64{tc.first, tc.second} {
				err := p2d2aValidatePairingNumbers(t, schema, unpaired)
				if err == nil {
					t.Fatalf("runtime unpaired discriminator %d = nil, want a consistency violation", unpaired)
				}
				p2d2aRequireCode(t, err, ErrConditionViolation, "R-P2D2A-PAIRING", "parameters", "P2D2APairingMessage")
			}
		})
	}
}

// TestPhase2D2ADiscriminatorRangeLoadRejectsInvalidValues checks that Load
// refuses out-of-range, out-of-domain and unsupported discriminator values
// with a structured engine error.
func TestPhase2D2ADiscriminatorRangeLoadRejectsInvalidValues(t *testing.T) {
	base := loadPhase2D2AFixture(t)
	raw := phase2d2aBytes(t)
	zero := uint64(0)
	three := uint64(3)
	ten := uint64(10)
	five := uint64(5)
	aboveMaxInt64 := uint64(math.MaxInt64) + 1
	cases := []struct {
		name   string
		typ    descriptorpb.FieldDescriptorProto_Type
		min    *uint64
		max    *uint64
		first  int64
		second int64
		want   string
	}{
		{
			name:   "signed negative with value_min",
			typ:    descriptorpb.FieldDescriptorProto_TYPE_INT64,
			min:    &zero,
			first:  -1,
			second: 1,
			want:   "below the declared minimum",
		},
		{
			name:   "signed positive below value_min",
			typ:    descriptorpb.FieldDescriptorProto_TYPE_INT64,
			min:    &three,
			max:    &ten,
			first:  2,
			second: 10,
			want:   "below the declared minimum 3",
		},
		{
			name:   "signed positive above value_max",
			typ:    descriptorpb.FieldDescriptorProto_TYPE_INT64,
			min:    &three,
			max:    &ten,
			first:  3,
			second: 11,
			want:   "above the declared maximum 10",
		},
		{
			name:   "int32 below domain minimum",
			typ:    descriptorpb.FieldDescriptorProto_TYPE_INT32,
			first:  math.MinInt32 - 1,
			second: 0,
			want:   "outside the domain of discriminator parameter_type",
		},
		{
			name:   "int32 above domain maximum",
			typ:    descriptorpb.FieldDescriptorProto_TYPE_INT32,
			first:  0,
			second: math.MaxInt32 + 1,
			want:   "outside the domain of discriminator parameter_type",
		},
		{
			name:   "uint32 negative",
			typ:    descriptorpb.FieldDescriptorProto_TYPE_UINT32,
			first:  -1,
			second: 1,
			want:   "outside the domain of discriminator parameter_type",
		},
		{
			name:   "uint32 above domain maximum",
			typ:    descriptorpb.FieldDescriptorProto_TYPE_UINT32,
			first:  0,
			second: math.MaxUint32 + 1,
			want:   "outside the domain of discriminator parameter_type",
		},
		{
			name:   "uint64 negative",
			typ:    descriptorpb.FieldDescriptorProto_TYPE_UINT64,
			first:  -1,
			second: 0,
			want:   "outside the domain of discriminator parameter_type",
		},
		{
			name:   "uint64 above value_max",
			typ:    descriptorpb.FieldDescriptorProto_TYPE_UINT64,
			max:    &five,
			first:  6,
			second: 0,
			want:   "above the declared maximum 5",
		},
		{
			name:   "uint64 below value_min above expressible rule values",
			typ:    descriptorpb.FieldDescriptorProto_TYPE_UINT64,
			min:    &aboveMaxInt64,
			first:  math.MaxInt64,
			second: 0,
			want:   "below the declared minimum",
		},
		{
			name:   "unsupported discriminator kind",
			typ:    descriptorpb.FieldDescriptorProto_TYPE_DOUBLE,
			first:  0,
			second: 1,
			want:   "not a comparable scalar",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			descriptor := phase2D2ARangeDescriptor(t, base, raw, tc.typ, tc.min, tc.max, tc.first, tc.second)
			_, err := Load(descriptor, LoadOptions{})
			if err == nil {
				t.Fatal("Load = nil, want INVALID_DESCRIPTOR")
			}
			var e *Error
			if !errors.As(err, &e) {
				t.Fatalf("Load error = %v, want a structured *Error", err)
			}
			if e.Code != ErrInvalidDescriptor {
				t.Fatalf("Load error code = %s, want %s", e.Code, ErrInvalidDescriptor)
			}
			if !strings.Contains(err.Error(), "R-P2D2A-PAIRING") {
				t.Errorf("Load error does not name the rule: %v", err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("Load error does not contain %q: %v", tc.want, err)
			}
		})
	}
}
