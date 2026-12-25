package nascodec

import (
	"fmt"
	"sort"

	"google.golang.org/protobuf/reflect/protoreflect"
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

const placementKindTrailerAfterBlock int32 = 1

// validatePlacementRuleShape checks the closed structural contract shared by
// every Placement rule. It deliberately does not claim that the runtime can
// execute the rule; runtime support remains separately gated.
func validatePlacementRuleShape(rule *Rule) error {
	if rule == nil || rule.Placement == nil {
		return newError(ErrInvalidDescriptor, "placement rule has no payload")
	}
	p := rule.Placement
	if p.Kind != placementKindTrailerAfterBlock {
		return &Error{Code: ErrUnsupportedRule, RuleID: rule.ID, RuleKind: describeRuleKind(ruleKindPlacement), Offset: -1,
			Message: fmt.Sprintf("placement kind %d is not supported", p.Kind)}
	}
	if p.AfterBlock == "" {
		return newError(ErrInvalidDescriptor, "placement rule %s has no after_block anchor", rule.ID)
	}
	if len(p.Segments) == 0 {
		// Empty Placement payloads are retained as intentionally unsupported
		// placeholders in synthetic descriptors. The referencing operation
		// still fails closed through checkRuleExecutable.
		return nil
	}
	seen := make(map[string]struct{})
	var previous uint32
	for i, segment := range p.Segments {
		if segment.Segment == 0 || (i > 0 && segment.Segment <= previous) {
			return newError(ErrInvalidDescriptor, "placement rule %s segment numbers must be positive and strictly increasing", rule.ID)
		}
		if i == 0 && segment.SharesOctetWithPrevious {
			return newError(ErrInvalidDescriptor, "placement rule %s first segment cannot share an octet with a previous segment", rule.ID)
		}
		if len(segment.Fields) == 0 {
			return newError(ErrInvalidDescriptor, "placement rule %s segment %d has no fields", rule.ID, segment.Segment)
		}
		for _, ref := range segment.Fields {
			if ref.Field == "" {
				return newError(ErrInvalidDescriptor, "placement rule %s segment %d contains a field reference without a field name", rule.ID, segment.Segment)
			}
			key := ref.Message + "\x00" + ref.Field
			if _, exists := seen[key]; exists {
				return newError(ErrInvalidDescriptor, "placement rule %s references field %s.%s more than once", rule.ID, ref.Message, ref.Field)
			}
			seen[key] = struct{}{}
		}
		previous = segment.Segment
	}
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
		for i, binding := range rule.Condition.Bindings {
			for _, prev := range rule.Condition.Bindings[:i] {
				if prev.Field.Message == binding.Field.Message && prev.Field.Field == binding.Field.Field && (prev.Scope == binding.Scope || prev.Scope == conditionScopeBoth || binding.Scope == conditionScopeBoth) {
					return newError(ErrInvalidDescriptor, "conditional rule %s has overlapping scopes for %s", rule.ID, binding.Field.Field)
				}
			}
			if err := s.validateRuleFieldRef(rule.ID, "condition binding", binding.Field); err != nil {
				return err
			}
			if err := s.validateConditionExprRefs(rule.ID, binding.Expr); err != nil {
				return err
			}
			switch binding.Scope {
			case conditionScopeEncode, conditionScopeDecode, conditionScopeBoth:
			default:
				return newError(ErrInvalidDescriptor, "conditional rule %s binding declares unknown scope %d", rule.ID, binding.Scope)
			}
			if binding.Expr == nil {
				return newError(ErrInvalidDescriptor, "conditional rule %s binding has no expression", rule.ID)
			}
			if err := s.validateConditionExpression(rule.ID, binding.Expr); err != nil {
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
		if err := validatePlacementRuleShape(rule); err != nil {
			return err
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
		if err := s.checkLengthWidthRule(rule); err != nil {
			return err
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
		if err := s.validateConsistencyPayloadStructure(rule); err != nil {
			return err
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

// validateConditionExpression validates the closed boolean expression shape
// and each leaf operand's declared vocabulary. Field references with an
// explicit message are type-checked here; contextual references are
// type-checked at evaluation time against the live message.
func (s *Schema) validateConditionExpression(ruleID string, expr *ConditionExpr) error {
	if expr == nil {
		return newError(ErrInvalidDescriptor, "conditional rule %s has an empty expression", ruleID)
	}
	nodes := 0
	if expr.Operand != nil {
		nodes++
	}
	if expr.AllOf != nil {
		nodes++
	}
	if expr.AnyOf != nil {
		nodes++
	}
	if expr.Not != nil {
		nodes++
	}
	if nodes != 1 {
		return newError(ErrInvalidDescriptor, "conditional rule %s expression node must carry exactly one operand/all_of/any_of/not", ruleID)
	}
	switch {
	case expr.Operand != nil:
		return s.validateConditionOperand(ruleID, expr.Operand)
	case expr.AllOf != nil:
		if len(expr.AllOf) == 0 {
			return newError(ErrInvalidDescriptor, "conditional rule %s all_of has no operands", ruleID)
		}
		for _, child := range expr.AllOf {
			if err := s.validateConditionExpression(ruleID, child); err != nil {
				return err
			}
		}
	case expr.AnyOf != nil:
		if len(expr.AnyOf) == 0 {
			return newError(ErrInvalidDescriptor, "conditional rule %s any_of has no operands", ruleID)
		}
		for _, child := range expr.AnyOf {
			if err := s.validateConditionExpression(ruleID, child); err != nil {
				return err
			}
		}
	case expr.Not != nil:
		return s.validateConditionExpression(ruleID, expr.Not)
	}
	return nil
}

func (s *Schema) validateConditionOperand(ruleID string, op *ConditionOperand) error {
	if op == nil {
		return newError(ErrInvalidDescriptor, "conditional rule %s has an empty operand", ruleID)
	}
	fieldSet := op.Field.Message != "" || op.Field.Field != ""
	switch op.Kind {
	case operandKindContextFlag:
		if op.ContextKey == "" {
			return newError(ErrInvalidDescriptor, "context-flag operand in rule %s has no context key", ruleID)
		}
		if op.Operator != conditionOpIsTrue && op.Operator != conditionOpIsFalse {
			return newError(ErrInvalidDescriptor, "context-flag operand in rule %s uses operator %d", ruleID, op.Operator)
		}
		if fieldSet || len(op.Integers) != 0 || len(op.EnumValues) != 0 || len(op.Directions) != 0 {
			return newError(ErrInvalidDescriptor, "context-flag operand in rule %s carries a field or comparison values", ruleID)
		}
	case operandKindFieldValue:
		if !fieldSet {
			return newError(ErrInvalidDescriptor, "field-value operand in rule %s has no field reference", ruleID)
		}
		switch op.Operator {
		case conditionOpEquals, conditionOpNotEquals, conditionOpIn, conditionOpNotIn:
		default:
			return newError(ErrInvalidDescriptor, "field-value operand in rule %s uses operator %d", ruleID, op.Operator)
		}
		if len(op.Integers) == 0 && len(op.EnumValues) == 0 {
			return newError(ErrInvalidDescriptor, "field-value operand in rule %s has no compared value", ruleID)
		}
		if op.ContextKey != "" || len(op.Directions) != 0 {
			return newError(ErrInvalidDescriptor, "field-value operand in rule %s carries unrelated context/direction data", ruleID)
		}
		if op.Field.Message != "" {
			md, err := s.resolveMessage(op.Field.Message)
			if err != nil {
				return err
			}
			fd := md.Fields().ByName(protoreflect.Name(op.Field.Field))
			if fd == nil {
				return newError(ErrInvalidDescriptor, "field-value operand in rule %s references unknown field %s.%s", ruleID, op.Field.Message, op.Field.Field)
			}
			switch fd.Kind() {
			case protoreflect.BoolKind, protoreflect.EnumKind,
				protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
				protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind,
				protoreflect.Uint32Kind, protoreflect.Fixed32Kind, protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
			default:
				return newError(ErrInvalidDescriptor, "field-value operand in rule %s references non-scalar field %s.%s", ruleID, op.Field.Message, op.Field.Field)
			}
			if len(op.EnumValues) != 0 {
				if fd.Kind() != protoreflect.EnumKind {
					return newError(ErrInvalidDescriptor, "field-value operand in rule %s declares enum names for non-enum field %s.%s", ruleID, op.Field.Message, op.Field.Field)
				}
				for _, name := range op.EnumValues {
					if fd.Enum().Values().ByName(protoreflect.Name(name)) == nil {
						return newError(ErrInvalidDescriptor, "field-value operand in rule %s references undeclared enum value %s of %s.%s", ruleID, name, op.Field.Message, op.Field.Field)
					}
				}
			}
		}
	case operandKindFieldPresence:
		if !fieldSet {
			return newError(ErrInvalidDescriptor, "field-presence operand in rule %s has no field reference", ruleID)
		}
		if op.Operator != conditionOpPresent && op.Operator != conditionOpAbsent {
			return newError(ErrInvalidDescriptor, "field-presence operand in rule %s uses operator %d", ruleID, op.Operator)
		}
		if op.ContextKey != "" || len(op.Integers) != 0 || len(op.EnumValues) != 0 || len(op.Directions) != 0 {
			return newError(ErrInvalidDescriptor, "field-presence operand in rule %s carries unrelated comparison data", ruleID)
		}
	case operandKindMessageDirection:
		if len(op.Directions) == 0 {
			return newError(ErrInvalidDescriptor, "message-direction operand in rule %s declares no direction", ruleID)
		}
		switch op.Operator {
		case conditionOpEquals, conditionOpNotEquals, conditionOpIn, conditionOpNotIn:
		default:
			return newError(ErrInvalidDescriptor, "message-direction operand in rule %s uses operator %d", ruleID, op.Operator)
		}
		if fieldSet || op.ContextKey != "" {
			return newError(ErrInvalidDescriptor, "message-direction operand in rule %s carries an unrelated field or context key", ruleID)
		}
		for _, d := range op.Directions {
			if d != directionMSToNetwork && d != directionNetworkToMS {
				return newError(ErrInvalidDescriptor, "message-direction operand in rule %s declares unknown direction %d", ruleID, d)
			}
		}
	case operandKindSequencePredecessor, operandKindSequenceSuccessor:
		// The closed vocabulary is accepted here, but the runtime evaluator
		// keeps this operand explicitly unsupported until the schema/API
		// provides a reliable sequence context.
		if !fieldSet {
			return newError(ErrInvalidDescriptor, "sequence operand in rule %s has no field reference", ruleID)
		}
	default:
		return newError(ErrInvalidDescriptor, "conditional rule %s declares unknown operand kind %d", ruleID, op.Kind)
	}
	return nil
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
		if step.Kind == layoutStepLengthField {
			if !validLengthIndicator(step.LengthWidth) {
				return newError(ErrInvalidDescriptor, "element-layout rule %s step %s declares an invalid length width %d", ruleID, step.ID, step.LengthWidth)
			}
			if step.LengthDerivationRuleID != "" {
				r, err := s.resolveRule(step.LengthDerivationRuleID, ruleKindLengthDerivation)
				if err != nil {
					return newError(ErrInvalidDescriptor, "element-layout rule %s step %s has an invalid length-derivation rule reference: %v", ruleID, step.ID, err)
				}
				if r.LengthDeriv != nil {
					if r.LengthDeriv.LengthField.Field != "" && r.LengthDeriv.LengthField.Field != step.Field {
						return newError(ErrInvalidDescriptor, "element-layout rule %s step %s uses field %q but length-derivation rule %s names %q", ruleID, step.ID, step.Field, r.ID, r.LengthDeriv.LengthField.Field)
					}
					if r.LengthDeriv.LengthField.Message != "" && r.LengthDeriv.LengthField.Message != elementMessage {
						return newError(ErrInvalidDescriptor, "element-layout rule %s step %s length-derivation rule %s names message %q instead of %q", ruleID, step.ID, r.ID, r.LengthDeriv.LengthField.Message, elementMessage)
					}
				}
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
