package nascodec

import (
	"google.golang.org/protobuf/reflect/protoreflect"
	"testing"
)

func TestPresenceImplications(t *testing.T) {
	s := loadFixture(t)
	p, err := s.Parse(mustHex(t, alphaFullWire), DecodeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	m := p.Message().ProtoReflect()
	f, ok := s.fieldByNameOf(m.Descriptor(), protoreflect.Name("alpha_feature"))
	if !ok {
		t.Fatal("missing feature")
	}
	b := &f.Condition.Condition.Bindings[0]
	for _, rel := range []int32{necessaryOnly, sufficientOnly, biconditional, advisory} {
		b.PresenceRelation = rel
		for _, present := range []bool{false, true} {
			for _, decode := range []bool{false, true} {
				ctx := &evalContext{schema: s, messageType: p.mt}
				ctx.pushScope(m)
				_, _, err := s.requiredPresence(f, m, ctx, decode, present)
				skip := rel == advisory || rel == necessaryOnly && !present || rel == sufficientOnly && present
				if skip && err != nil || !skip && !IsCode(err, ErrMissingContext) {
					t.Fatalf("relation %d present %t missing context: %v", rel, present, err)
				}
				for _, c := range []bool{false, true} {
					ctx.context = map[string]bool{alphaFullContextKey: c}
					applies, want, err := s.requiredPresence(f, m, ctx, decode, present)
					valid := map[int32]bool{advisory: true, necessaryOnly: !present || c, sufficientOnly: !c || present, biconditional: present == c}[rel]
					if err != nil || !applies || (want == present) != valid {
						t.Fatalf("relation %d P=%t C=%t decode=%t err=%v", rel, present, c, decode, err)
					}
				}
				ctx.popScope()
			}
		}
	}
}

func TestDirectionalPresence(t *testing.T) {
	s := loadFixture(t)
	r := s.rules["R-ALPHA-FEATURE"]
	d := r.Condition.Bindings[0]
	d.Scope = conditionScopeDecode
	d.PresenceRelation = sufficientOnly
	e := d
	e.Scope = conditionScopeEncode
	e.PresenceRelation = necessaryOnly
	r.Condition.Bindings = []ConditionBinding{d, e}
	opts := DecodeOptions{Context: map[string]bool{alphaFullContextKey: false, "sample_feature_forced": false}}
	decoded, err := s.Decode(mustHex(t, alphaFullWire), opts)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := s.Encode(decoded.Message, EncodeOptions{Context: opts.Context}); len(out) != 0 || !IsCode(err, ErrConditionViolation) {
		t.Fatalf("encode %x %v", out, err)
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
