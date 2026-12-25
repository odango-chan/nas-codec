package nascodec

import (
	"bytes"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestConditionScopeCurrentAncestorAndDirectChild(t *testing.T) {
	schema := loadPhase2D1Fixture(t)
	context := p2d1UplinkContext(false)
	newEvalContext := func(scopes ...protoreflect.Message) *evalContext {
		ctx := &evalContext{schema: schema, direction: directionMSToNetwork, context: context}
		for _, scope := range scopes {
			ctx.pushScope(scope)
		}
		return ctx
	}

	t.Run("explicit current message reference", func(t *testing.T) {
		root := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		rule, ok := schema.Rule("R-P2D1-SCOPE-ROOT-REF")
		if !ok || rule.Condition == nil || len(rule.Condition.Bindings) != 1 {
			t.Fatal("R-P2D1-SCOPE-ROOT-REF is missing its single binding")
		}
		ctx := newEvalContext(root)
		ok, err := schema.evaluateExpression(rule.Condition.Bindings[0].Expr, root, ctx)
		if err != nil || !ok {
			t.Fatalf("evaluate explicit current-reference expression = (%v, %v), want (true, nil)", ok, err)
		}
		got, present, reachable, err := schema.resolveMessageInstance("nascodec.test.p2d1.v1.Phase2D1Message", root, ctx)
		if err != nil {
			t.Fatalf("resolve explicit current message: %v", err)
		}
		if !present || !reachable || got.Interface() != root.Interface() {
			t.Fatalf("resolve explicit current = (present=%v, reachable=%v, same=%v), want the current instance", present, reachable, got != nil && got.Interface() == root.Interface())
		}
	})

	t.Run("direct child message reference", func(t *testing.T) {
		root := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		p2d1SetSource(t, root, "source", 1, 1)
		expected := subMessageField(root, "source")
		rule, ok := schema.Rule("R-P2D1-TARGET-CROSS-MSG")
		if !ok || rule.Condition == nil || len(rule.Condition.Bindings) != 1 {
			t.Fatal("R-P2D1-TARGET-CROSS-MSG is missing its single binding")
		}
		ctx := newEvalContext(root)
		ok, err := schema.evaluateExpression(rule.Condition.Bindings[0].Expr, root, ctx)
		if err != nil || !ok {
			t.Fatalf("evaluate direct-child expression = (%v, %v), want (true, nil)", ok, err)
		}
		got, present, reachable, err := schema.resolveMessageInstance("nascodec.test.p2d1.v1.SourceIE", root, ctx)
		if err != nil {
			t.Fatalf("resolve direct child message: %v", err)
		}
		if !present || !reachable || got.Interface() != expected.Interface() {
			t.Fatalf("resolve direct child = (present=%v, reachable=%v, same=%v), want the contained child", present, reachable, got != nil && got.Interface() == expected.Interface())
		}
	})

	t.Run("nearest ancestor message reference ignores an outer sibling", func(t *testing.T) {
		root := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
		active := p2d1SetScopeTarget(t, schema, root, "scope_target", 1)
		p2d1SetScopeTarget(t, schema, root, "scope_target_sibling", 2)
		p2d1AddScopeTargetProbe(t, schema, active, 1, 0)
		probe := repeatedField(active, "probes").Get(0).Message()
		ctx := newEvalContext(root, active, probe)

		rule, ok := schema.Rule("R-P2D1-SCOPE-TARGET")
		if !ok || rule.Condition == nil || len(rule.Condition.Bindings) != 1 {
			t.Fatal("R-P2D1-SCOPE-TARGET is missing its single binding")
		}
		ok, err := schema.evaluateExpression(rule.Condition.Bindings[0].Expr, probe, ctx)
		if err != nil || !ok {
			t.Fatalf("evaluate nearest-ancestor expression = (%v, %v), want (true, nil)", ok, err)
		}
		got, present, reachable, err := schema.resolveMessageInstance("nascodec.test.p2d1.v1.ScopeTarget", probe, ctx)
		if err != nil {
			t.Fatalf("resolve nearest ancestor message: %v", err)
		}
		if !present || !reachable || got.Interface() != active.Interface() {
			t.Fatalf("resolve nearest ancestor = (present=%v, reachable=%v, same=%v), want the active ancestor", present, reachable, got != nil && got.Interface() == active.Interface())
		}
		rootRule, ok := schema.Rule("R-P2D1-SCOPE-ROOT-REF")
		if !ok || rootRule.Condition == nil || len(rootRule.Condition.Bindings) != 1 {
			t.Fatal("R-P2D1-SCOPE-ROOT-REF is missing its single binding")
		}
		ok, err = schema.evaluateExpression(rootRule.Condition.Bindings[0].Expr, probe, ctx)
		if err != nil || !ok {
			t.Fatalf("evaluate outer ancestor expression = (%v, %v), want (true, nil)", ok, err)
		}
	})
}

// The root carries two ScopeTarget instances of the same descriptor type. Each
// has a repeated list of ScopeProbe children whose conditions reference a
// ScopeTarget. The nearest enclosing ScopeTarget owns each child's condition.
func TestConditionScopeRepeatedChildrenUseOnlyTheirParent(t *testing.T) {
	schema := loadPhase2D1Fixture(t)
	context := p2d1UplinkContext(false)
	msg := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
	p2d1AppendTargets(t, schema, msg, "required_repeated", 1)
	active := p2d1SetScopeTarget(t, schema, msg, "scope_target", 1)
	p2d1AddScopeTargetProbe(t, schema, active, 1, 0)
	p2d1AddScopeTargetProbe(t, schema, active, 1, 0)
	sibling := p2d1SetScopeTarget(t, schema, msg, "scope_target_sibling", 2)
	p2d1AddScopeTargetProbe(t, schema, sibling, 0, 0)
	p2d1AddScopeTargetProbe(t, schema, sibling, 0, 0)

	wire := p2d1Encode(t, schema, msg, context)
	decoded := p2d1Decode(t, schema, wire, context)
	root := decoded.Message.ProtoReflect()
	for _, tc := range []struct {
		field    string
		want     uint64
		probeVal uint64
		probes   int
	}{
		{field: "scope_target", want: 1, probeVal: 1, probes: 2},
		{field: "scope_target_sibling", want: 2, probeVal: 0, probes: 2},
	} {
		parent := subMessageField(root, tc.field)
		if got := messageField(parent, "value").Uint(); got != tc.want {
			t.Errorf("%s.value = %d, want %d", tc.field, got, tc.want)
		}
		probes := repeatedField(parent, "probes")
		if probes.Len() != tc.probes {
			t.Fatalf("%s.probes length = %d, want %d", tc.field, probes.Len(), tc.probes)
		}
		for i := 0; i < probes.Len(); i++ {
			if got := messageField(probes.Get(i).Message(), "value").Uint(); got != tc.probeVal {
				t.Errorf("%s.probes[%d].value = %d, want %d", tc.field, i, got, tc.probeVal)
			}
		}
	}
	if again := p2d1Encode(t, schema, decoded.Message.ProtoReflect(), context); !bytes.Equal(again, wire) {
		t.Fatalf("re-Encode = %x, want %x", again, wire)
	}
}

func TestConditionScopeSiblingCannotSatisfyCondition(t *testing.T) {
	schema := loadPhase2D1Fixture(t)
	msg := p2d1Message(t, schema, "nascodec.test.p2d1.v1.Phase2D1Message")
	p2d1AppendTargets(t, schema, msg, "required_repeated", 1)
	active := p2d1SetScopeTarget(t, schema, msg, "scope_target", 2)
	p2d1AddScopeTargetProbe(t, schema, active, 1, 0)
	p2d1SetScopeTarget(t, schema, msg, "scope_target_sibling", 1)

	_, err := schema.Encode(msg.Interface(), EncodeOptions{Context: p2d1UplinkContext(false)})
	if !IsCode(err, ErrConditionViolation) {
		t.Fatalf("Encode with only a sibling target satisfying the condition = %v, want ErrConditionViolation", err)
	}
	if strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("sibling isolation failure was reported as ambiguity: %v", err)
	}
}
