package nascodec

import (
	"google.golang.org/protobuf/reflect/protoreflect"
	"sort"
)

// validateRuleRegistryReferences validates the structured references carried by
// every rule payload, including rules that no message currently references.
// Field references whose Message is empty are contextual (they name a field of
// the message that applies the rule) and are validated when that rule is
// applied; explicit message references and element-layout step fields are
// globally checkable and are checked here.
func (s *Schema) validateRuleRegistryReferences() error {
	ids := make([]string, 0, len(s.rules))
	for id := range s.rules {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if err := s.validateRulePayloadReferences(s.rules[id]); err != nil {
			return err
		}
	}
	// Cycle validation is registry-wide rather than reachable-only: a detached
	// element layout with a cycle is still an invalid registry and must not
	// wait for the first message that happens to reference it.
	visiting := map[string]bool{}
	visited := map[string]bool{}
	for _, id := range ids {
		if err := s.validateLayoutRuleCycle(id, visiting, visited); err != nil {
			return err
		}
	}
	return nil
}

// validateLayoutRuleCycle walks one element-layout rule and all nested layout
// references. A rule on the active path is a reference cycle; a completely
// visited rule is legitimate reuse.
func (s *Schema) validateLayoutRuleCycle(id string, visiting, visited map[string]bool) error {
	if id == "" || visited[id] {
		return nil
	}
	if visiting[id] {
		return &Error{Code: ErrInvalidDescriptor, RuleID: id, RuleKind: describeRuleKind(ruleKindElementLayout), Offset: -1,
			Message: "element layout rule participates in a reference cycle"}
	}
	rule, ok := s.rules[id]
	if !ok || rule.ElementLayout == nil {
		return nil
	}
	visiting[id] = true
	var walk func(steps []LayoutStep) error
	walk = func(steps []LayoutStep) error {
		for _, step := range steps {
			if step.ElementLayoutRuleID != "" {
				if err := s.validateLayoutRuleCycle(step.ElementLayoutRuleID, visiting, visited); err != nil {
					return err
				}
			}
			if err := walk(step.Steps); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(rule.ElementLayout.Steps); err != nil {
		return err
	}
	delete(visiting, id)
	visited[id] = true
	return nil
}

func (s *Schema) validateRulePayloadReferences(rule *Rule) error {
	if rule == nil {
		return nil
	}
	switch rule.Kind {
	case ruleKindConditional:
		if rule.Condition == nil {
			return newError(ErrInvalidDescriptor, "conditional rule %s has no payload", rule.ID)
		}
		for _, binding := range rule.Condition.Bindings {
			if err := s.validateRuleFieldRef(rule.ID, "condition binding", binding.Field); err != nil {
				return err
			}
			if err := s.validateConditionExprRefs(rule.ID, binding.Expr); err != nil {
				return err
			}
		}
	case ruleKindElementLayout:
		if rule.ElementLayout == nil {
			return newError(ErrInvalidDescriptor, "element-layout rule %s has no payload", rule.ID)
		}
		element := rule.ElementLayout.ElementMessage
		if element != "" {
			if _, err := s.resolveMessage(element); err != nil {
				return newError(ErrInvalidDescriptor, "element-layout rule %s references an unknown element message %q", rule.ID, element)
			}
			if err := s.validateLayoutStepRefs(rule.ID, element, rule.ElementLayout.Steps); err != nil {
				return err
			}
		}
	case ruleKindPlacement:
		if rule.Placement == nil {
			return newError(ErrInvalidDescriptor, "placement rule %s has no payload", rule.ID)
		}
		for _, segment := range rule.Placement.Segments {
			for _, ref := range segment.Fields {
				if err := s.validateRuleFieldRef(rule.ID, "placement segment", ref); err != nil {
					return err
				}
			}
		}
	case ruleKindLengthWidth:
		if rule.LengthWidth == nil {
			return newError(ErrInvalidDescriptor, "length-width rule %s has no payload", rule.ID)
		}
	case ruleKindAlternateIEI:
		if rule.AlternateIEI == nil {
			return newError(ErrInvalidDescriptor, "alternate-iei rule %s has no payload", rule.ID)
		}
	case ruleKindCount:
		if rule.Count == nil {
			return newError(ErrInvalidDescriptor, "count rule %s has no payload", rule.ID)
		}
		if err := s.validateRuleFieldRef(rule.ID, "count field", rule.Count.CountField); err != nil {
			return err
		}
		if err := s.validateRuleFieldRef(rule.ID, "count list field", rule.Count.ListField); err != nil {
			return err
		}
		if rule.Count.DiscriminatorField != nil {
			if err := s.validateRuleFieldRef(rule.ID, "count discriminator", *rule.Count.DiscriminatorField); err != nil {
				return err
			}
		}
		for _, c := range rule.Count.Cases {
			if c.ListField != nil {
				if err := s.validateRuleFieldRef(rule.ID, "count case list field", *c.ListField); err != nil {
					return err
				}
			}
		}
	case ruleKindLengthDerivation:
		if rule.LengthDeriv == nil {
			return newError(ErrInvalidDescriptor, "length-derivation rule %s has no payload", rule.ID)
		}
		if err := s.validateRuleFieldRef(rule.ID, "length field", rule.LengthDeriv.LengthField); err != nil {
			return err
		}
		if rule.LengthDeriv.MeasuredField != nil {
			if err := s.validateRuleFieldRef(rule.ID, "measured field", *rule.LengthDeriv.MeasuredField); err != nil {
				return err
			}
		}
		if rule.LengthDeriv.DiscriminatorField != nil {
			if err := s.validateRuleFieldRef(rule.ID, "length discriminator", *rule.LengthDeriv.DiscriminatorField); err != nil {
				return err
			}
		}
		if rule.LengthDeriv.LengthWidthRuleID != "" {
			if _, err := s.resolveRule(rule.LengthDeriv.LengthWidthRuleID, ruleKindLengthWidth); err != nil {
				return err
			}
		}
	case ruleKindConsistency:
		if rule.Consistency == nil {
			return newError(ErrInvalidDescriptor, "consistency rule %s has no payload", rule.ID)
		}
		for _, ref := range rule.Consistency.Fields {
			if err := s.validateRuleFieldRef(rule.ID, "consistency field", ref); err != nil {
				return err
			}
		}
		if rule.Consistency.SequencePairing != nil {
			if err := s.validateRuleFieldRef(rule.ID, "sequence-pairing list", rule.Consistency.SequencePairing.ListField); err != nil {
				return err
			}
		}
	case ruleKindDelegatedStructure:
		if rule.Delegated == nil {
			return newError(ErrInvalidDescriptor, "delegated rule %s has no payload", rule.ID)
		}
	}
	return nil
}

func (s *Schema) validateConditionExprRefs(ruleID string, expr *ConditionExpr) error {
	if expr == nil {
		return nil
	}
	if expr.Operand != nil && expr.Operand.Field.Message != "" {
		if err := s.validateRuleFieldRef(ruleID, "condition operand", expr.Operand.Field); err != nil {
			return err
		}
	}
	for _, child := range expr.AllOf {
		if err := s.validateConditionExprRefs(ruleID, child); err != nil {
			return err
		}
	}
	for _, child := range expr.AnyOf {
		if err := s.validateConditionExprRefs(ruleID, child); err != nil {
			return err
		}
	}
	return s.validateConditionExprRefs(ruleID, expr.Not)
}

func (s *Schema) validateLayoutStepRefs(ruleID, elementMessage string, steps []LayoutStep) error {
	md, err := s.resolveMessage(elementMessage)
	if err != nil {
		return err
	}
	for _, step := range steps {
		if step.Field != "" {
			if md.Fields().ByName(protoreflect.Name(step.Field)) == nil &&
				md.Oneofs().ByName(protoreflect.Name(step.Field)) == nil {
				return newError(ErrInvalidDescriptor, "element-layout rule %s step %s references unknown field or oneof %q in %s",
					ruleID, step.ID, step.Field, elementMessage)
			}
		}
		if step.LengthFromField != "" && md.Fields().ByName(protoreflect.Name(step.LengthFromField)) == nil {
			return newError(ErrInvalidDescriptor, "element-layout rule %s step %s references unknown length source field %q in %s",
				ruleID, step.ID, step.LengthFromField, elementMessage)
		}
		refs := []struct {
			id   string
			kind int32
			name string
		}{
			{step.ConditionRuleID, ruleKindConditional, "condition"},
			{step.LengthDerivationRuleID, ruleKindLengthDerivation, "length-derivation"},
			{step.CountRuleID, ruleKindCount, "count"},
			{step.DelegationRuleID, ruleKindDelegatedStructure, "delegated"},
			{step.ElementLayoutRuleID, ruleKindElementLayout, "element-layout"},
		}
		for _, ref := range refs {
			if ref.id == "" {
				continue
			}
			if _, err := s.resolveRule(ref.id, ref.kind); err != nil {
				return newError(ErrInvalidDescriptor, "element-layout rule %s step %s has an invalid %s rule reference: %v",
					ruleID, step.ID, ref.name, err)
			}
		}
		if err := s.validateLayoutStepRefs(ruleID, elementMessage, step.Steps); err != nil {
			return err
		}
	}
	return nil
}

func (s *Schema) validateRuleFieldRef(ruleID, where string, ref FieldRef) error {
	if ref.Message == "" {
		// Contextual field reference; the applying message is not known from
		// the rule alone.
		return nil
	}
	md, err := s.resolveMessage(ref.Message)
	if err != nil {
		return newError(ErrInvalidDescriptor, "rule %s %s references unknown message %q", ruleID, where, ref.Message)
	}
	if ref.Field == "" {
		return newError(ErrInvalidDescriptor, "rule %s %s names message %q but no field", ruleID, where, ref.Message)
	}
	if md.Fields().ByName(protoreflect.Name(ref.Field)) == nil {
		return newError(ErrInvalidDescriptor, "rule %s %s references unknown field %q in %s", ruleID, where, ref.Field, ref.Message)
	}
	return nil
}
