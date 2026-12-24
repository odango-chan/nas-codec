package nascodec

import (
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestExternalContextDoesNotControlFieldPresence(t *testing.T) {
	s := loadFixture(t)
	decoded, err := s.Decode(mustHex(t, alphaFullWire), DecodeOptions{})
	if err != nil {
		t.Fatalf("Decode without business context: %v", err)
	}
	m := decoded.Message.ProtoReflect()
	f, ok := s.fieldByNameOf(m.Descriptor(), protoreflect.Name("alpha_feature"))
	if !ok {
		t.Fatal("missing feature")
	}
	for _, rel := range []int32{necessaryOnly, sufficientOnly, biconditional, advisory} {
		b := &f.Condition.Condition.Bindings[0]
		b.PresenceRelation = rel
		for _, present := range []bool{false, true} {
			for _, decode := range []bool{false, true} {
				for _, context := range []map[string]bool{
					nil,
					{alphaFullContextKey: false},
					{alphaFullContextKey: true},
				} {
					ctx := &evalContext{schema: s, messageType: decoded.MessageType, context: context}
					ctx.pushScope(m)
					applies, satisfied, err := s.requiredPresence(f, m, ctx, decode, present)
					ctx.popScope()
					if err != nil || !applies || satisfied != present {
						t.Fatalf("relation %d P=%t decode=%t context=%v: applies=%t satisfied=%t err=%v; want actual wire/message presence",
							rel, present, decode, context, applies, satisfied, err)
					}
				}
			}
		}
	}
}

func TestDirectionalBusinessPresenceDoesNotGateCodec(t *testing.T) {
	s := loadFixture(t)
	r := s.rules["R-ALPHA-FEATURE"]
	d := r.Condition.Bindings[0]
	d.Scope = conditionScopeDecode
	d.PresenceRelation = sufficientOnly
	e := d
	e.Scope = conditionScopeEncode
	e.PresenceRelation = necessaryOnly
	r.Condition.Bindings = []ConditionBinding{d, e}

	wire := mustHex(t, alphaFullWire)
	decoded, err := s.Decode(wire, DecodeOptions{Context: map[string]bool{alphaFullContextKey: false}})
	if err != nil {
		t.Fatalf("Decode must not enforce external business-state presence: %v", err)
	}
	out, err := s.Encode(decoded.Message, EncodeOptions{Context: map[string]bool{alphaFullContextKey: false}})
	if err != nil {
		t.Fatalf("Encode must not enforce external business-state presence: %v", err)
	}
	if len(out) == 0 {
		t.Fatal("Encode returned no NAS bytes")
	}
}

func TestPresenceRelationLoadGate(t *testing.T) {
	base := loadFramingFixture(t)
	for _, v := range []protoreflect.EnumNumber{0, 99} {
		raw := mutateDescriptorFileOption(t, base, framingBytes(t), framingSchemaFile, func(meta protoreflect.Message) {
			rule := meta.Mutable(dynamicField(t, meta, "rules")).List().Get(0).Message()
			c := rule.Mutable(dynamicField(t, rule, "condition")).Message()
			b := c.Mutable(dynamicField(t, c, "bindings")).List().Get(0).Message()
			b.Set(dynamicField(t, b, "presence_relation"), protoreflect.ValueOfEnum(v))
		})
		if _, err := Load(raw, LoadOptions{}); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("relation %d: %v", v, err)
		}
	}
}
