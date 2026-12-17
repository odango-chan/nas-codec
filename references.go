package nascodec

import (
	"sort"

	"google.golang.org/protobuf/reflect/protoreflect"
)

type referencedField struct {
	ref   FieldRef
	label string
}

// validateRuleReferences resolves and retains every NasFieldReference at Load.
// References with an explicit message resolve globally. A reference with an
// empty message resolves only inside the rule's owner/current-message scope:
// the messages that use the rule and the element message of a layout rule.
// A reference that cannot be resolved in any such scope is a structural error.
// Cross-message references are retained intact and remain unsupported by the
// runtime evaluator (which returns UNSUPPORTED_RULE when it actually needs
// them).
func (s *Schema) validateRuleReferences() error {
	contexts := s.ruleOwnerContexts()

	ids := make([]string, 0, len(s.rules))
	for id := range s.rules {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		rule := s.rules[id]
		ctxList := make([]protoreflect.FullName, 0, len(contexts[id]))
		for ctx := range contexts[id] {
			ctxList = append(ctxList, ctx)
		}
		sort.Slice(ctxList, func(i, j int) bool { return ctxList[i] < ctxList[j] })
		for _, ref := range ruleFieldRefs(rule) {
			if err := s.validateFieldRef(id, ref, ctxList); err != nil {
				return err
			}
		}
	}
	return nil
}

// ruleOwnerContexts returns the message types that can apply each rule. A
// field rule is owned by the message declaring the field; a layout rule is
// owned by its element message; nested rule ids inherit the containing rule's
// owner contexts.
func (s *Schema) ruleOwnerContexts() map[string]map[protoreflect.FullName]bool {
	contexts := map[string]map[protoreflect.FullName]bool{}
	add := func(ruleID string, message protoreflect.FullName) {
		if ruleID == "" || message == "" {
			return
		}
		if contexts[ruleID] == nil {
			contexts[ruleID] = map[protoreflect.FullName]bool{}
		}
		contexts[ruleID][message] = true
	}
	addField := func(message protoreflect.FullName, f *Field) {
		for _, id := range []string{
			f.Meta.ConditionRuleID, f.Meta.ElementLayoutRuleID, f.Meta.CountRuleID,
			f.Meta.LengthDerivationRuleID, f.Meta.DelegationRuleID, f.Meta.PlacementRuleID,
			f.Meta.ConsistencyRuleID, f.Meta.LengthWidthRuleID,
		} {
			add(id, message)
		}
		for _, alt := range f.Meta.AlternateIEIs {
			add(alt.ConditionRuleID, message)
		}
	}
	for message, plan := range s.fieldsByMessage {
		for _, f := range plan {
			addField(message, f)
		}
	}
	for message, meta := range s.ieMeta {
		add(meta.ValueLayoutRuleID, message)
	}
	for message, meta := range s.wireMeta {
		add(meta.LayoutRuleID, message)
	}
	for id, rule := range s.rules {
		if rule.ElementLayout != nil && rule.ElementLayout.ElementMessage != "" {
			add(id, protoreflect.FullName(rule.ElementLayout.ElementMessage))
		}
	}
	// References nested in layout steps and length-derivation rules inherit the
	// owner context of the containing rule.
	for changed := true; changed; {
		changed = false
		for id, rule := range s.rules {
			ctxs := contexts[id]
			if len(ctxs) == 0 {
				continue
			}
			for _, nested := range nestedRuleIDs(rule) {
				if nested == "" {
					continue
				}
				if contexts[nested] == nil {
					contexts[nested] = map[protoreflect.FullName]bool{}
				}
				for ctx := range ctxs {
					if !contexts[nested][ctx] {
						contexts[nested][ctx] = true
						changed = true
					}
				}
			}
		}
	}
	return contexts
}

// nestedRuleIDs returns rule ids referenced by a rule payload. It is used only
// to propagate owner contexts, not to execute anything.
func nestedRuleIDs(rule *Rule) []string {
	var ids []string
	appendRule := func(id string) {
		if id != "" {
			ids = append(ids, id)
		}
	}
	if rule.ElementLayout != nil {
		var walk func(steps []LayoutStep)
		walk = func(steps []LayoutStep) {
			for _, step := range steps {
				appendRule(step.ConditionRuleID)
				appendRule(step.LengthDerivationRuleID)
				appendRule(step.CountRuleID)
				appendRule(step.ElementLayoutRuleID)
				appendRule(step.DelegationRuleID)
				walk(step.Steps)
			}
		}
		walk(rule.ElementLayout.Steps)
	}
	if rule.LengthDeriv != nil {
		appendRule(rule.LengthDeriv.LengthWidthRuleID)
	}
	return ids
}

// ruleFieldRefs returns every NasFieldReference carried by one rule payload.
func ruleFieldRefs(rule *Rule) []referencedField {
	var refs []referencedField
	add := func(ref FieldRef, label string) {
		if ref.Field != "" || ref.Message != "" {
			refs = append(refs, referencedField{ref: ref, label: label})
		}
	}
	if rule.Condition != nil {
		for i, binding := range rule.Condition.Bindings {
			refs = append(refs, referencedField{ref: binding.Field, label: "condition binding " + integerLabel(i)})
			refs = append(refs, conditionExprRefs(binding.Expr, "condition operand")...)
		}
	}
	if rule.Count != nil {
		add(rule.Count.CountField, "count field")
		add(rule.Count.ListField, "counted list")
		if rule.Count.DiscriminatorField != nil {
			add(*rule.Count.DiscriminatorField, "count discriminator")
		}
		for _, c := range rule.Count.Cases {
			if c.ListField != nil {
				add(*c.ListField, "count case list")
			}
		}
	}
	if rule.LengthDeriv != nil {
		add(rule.LengthDeriv.LengthField, "length field")
		if rule.LengthDeriv.MeasuredField != nil {
			add(*rule.LengthDeriv.MeasuredField, "measured field")
		}
		if rule.LengthDeriv.DiscriminatorField != nil {
			add(*rule.LengthDeriv.DiscriminatorField, "length discriminator")
		}
	}
	if rule.Consistency != nil {
		for _, ref := range rule.Consistency.Fields {
			add(ref, "consistency field")
		}
		if rule.Consistency.SequencePairing != nil {
			add(rule.Consistency.SequencePairing.ListField, "sequence-pairing list")
		}
	}
	if rule.Placement != nil {
		for _, segment := range rule.Placement.Segments {
			for _, ref := range segment.Fields {
				add(ref, "placement field")
			}
		}
	}
	return refs
}

func conditionExprRefs(expr *ConditionExpr, label string) []referencedField {
	if expr == nil {
		return nil
	}
	var out []referencedField
	if expr.Operand != nil && (expr.Operand.Field.Field != "" || expr.Operand.Field.Message != "") {
		out = append(out, referencedField{ref: expr.Operand.Field, label: label})
	}
	for _, child := range expr.AllOf {
		out = append(out, conditionExprRefs(child, label)...)
	}
	for _, child := range expr.AnyOf {
		out = append(out, conditionExprRefs(child, label)...)
	}
	out = append(out, conditionExprRefs(expr.Not, label)...)
	return out
}

func integerLabel(i int) string {
	const digits = "0123456789"
	if i == 0 {
		return "0"
	}
	var buf [20]byte
	n := len(buf)
	for i > 0 {
		n--
		buf[n] = digits[i%10]
		i /= 10
	}
	return string(buf[n:])
}

func (s *Schema) validateFieldRef(ruleID string, found referencedField, contexts []protoreflect.FullName) error {
	ref := found.ref
	if ref.Field == "" {
		return newError(ErrInvalidDescriptor, "rule %q %s has an empty field name", ruleID, found.label)
	}
	if ref.Message != "" {
		md, err := s.resolveMessage(ref.Message)
		if err != nil {
			return newError(ErrInvalidDescriptor, "rule %q %s references unknown message %q", ruleID, found.label, ref.Message)
		}
		if md.Fields().ByName(protoreflect.Name(ref.Field)) == nil {
			return newError(ErrInvalidDescriptor, "rule %q %s references unknown field %s.%s", ruleID, found.label, ref.Message, ref.Field)
		}
		return nil
	}
	if len(contexts) == 0 {
		// An unqualified reference in an unreferenced rule has no owner scope
		// to validate yet. Defer it until a message applies the rule; explicit
		// references and references with known owner contexts are still checked
		// eagerly at Load.
		return nil
	}
	for _, ctx := range contexts {
		md, err := s.resolveMessage(string(ctx))
		if err != nil {
			continue
		}
		if md.Fields().ByName(protoreflect.Name(ref.Field)) != nil {
			return nil
		}
	}
	return newError(ErrInvalidDescriptor, "rule %q %s references field %q, which is not declared in the rule's owner scope %v",
		ruleID, found.label, ref.Field, contexts)
}
