package nascodec

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// implementedConsistencyKind reports whether the consistency interpreter has
// an executable validator for the declared kind. A kind that is not
// implemented still loads, but fails closed when an operation triggers it.
func implementedConsistencyKind(kind int32) bool {
	switch kind {
	case consistencyKindMutualExclusion, consistencyKindSequencePairing:
		return true
	default:
		return false
	}
}

func describeConsistencyKind(kind int32) string {
	switch kind {
	case consistencyKindUnspecified:
		return "unspecified"
	case consistencyKindSequencePairing:
		return "sequence-pairing"
	case consistencyKindPresencePairing:
		return "presence-pairing"
	case consistencyKindMutualExclusion:
		return "mutual-exclusion"
	}
	return fmt.Sprintf("unknown(%d)", kind)
}

// consistencyComparableScalar reports whether a discriminator field can be
// compared with the numeric first/second value sets of a sequence pairing.
func consistencyComparableScalar(fd protoreflect.FieldDescriptor) bool {
	if fd == nil || fd.IsList() || fd.IsMap() {
		return false
	}
	switch fd.Kind() {
	case protoreflect.BoolKind, protoreflect.EnumKind,
		protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
		protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind,
		protoreflect.Uint32Kind, protoreflect.Fixed32Kind,
		protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return true
	}
	return false
}

// resolveConsistencyField resolves a consistency rule field reference against
// the live message instance. A contextual reference (empty message) and an
// explicit reference to the current message resolve to the current instance.
// An explicit reference to another message is resolved through the same
// active-scope instance rules as condition operands; a reachable but absent
// instance contributes an absent field rather than a guessed instance.
func (s *Schema) resolveConsistencyField(ref FieldRef, msg protoreflect.Message, ctx *evalContext, rule *Rule) (protoreflect.Message, protoreflect.FieldDescriptor, bool, error) {
	if ref.Field == "" {
		return nil, nil, false, &Error{Code: ErrInvalidDescriptor, RuleID: ruleID(rule), Offset: -1,
			Message: "consistency rule field reference has no field name"}
	}
	current := msg.Descriptor()
	if ref.Message == "" || ref.Message == string(current.FullName()) {
		fd := current.Fields().ByName(protoreflect.Name(ref.Field))
		if fd == nil {
			return nil, nil, false, &Error{Code: ErrInvalidDescriptor, RuleID: ruleID(rule), Field: ref.Field,
				MessageTy: string(current.FullName()), Offset: -1,
				Message: "consistency rule references an unknown field"}
		}
		return msg, fd, fieldIsPresent(msg, fd), nil
	}
	tmd, err := s.resolveMessage(ref.Message)
	if err != nil {
		return nil, nil, false, &Error{Code: ErrInvalidDescriptor, RuleID: ruleID(rule), Field: ref.Field,
			Offset: -1, Message: err.Error()}
	}
	fd := tmd.Fields().ByName(protoreflect.Name(ref.Field))
	if fd == nil {
		return nil, nil, false, &Error{Code: ErrInvalidDescriptor, RuleID: ruleID(rule), Field: ref.Field,
			MessageTy: ref.Message, Offset: -1, Message: "consistency rule references an unknown field"}
	}
	instance, present, reachable, err := s.resolveMessageInstance(ref.Message, msg, ctx)
	if err != nil {
		return nil, nil, false, err
	}
	if !reachable {
		return nil, nil, false, &Error{Code: ErrUnsupportedRule, RuleID: ruleID(rule), Field: ref.Field,
			MessageTy: ref.Message, Offset: -1,
			Message: "consistency rule references another message that is not present in the active decode/encode scope"}
	}
	if !present {
		return nil, fd, false, nil
	}
	return instance, fd, fieldIsPresent(instance, fd), nil
}

func ruleID(rule *Rule) string {
	if rule == nil {
		return ""
	}
	return rule.ID
}

// consistencyRuleRefs returns the field references whose presence triggers a
// consistency rule on a live message. A rule with no referenced field is
// still triggered by the presence of the field that declares it.
func consistencyRuleRefs(rule *Rule) []FieldRef {
	if rule == nil || rule.Consistency == nil {
		return nil
	}
	c := rule.Consistency
	refs := append([]FieldRef(nil), c.Fields...)
	if c.SequencePairing != nil && (c.SequencePairing.ListField.Message != "" || c.SequencePairing.ListField.Field != "") {
		duplicate := false
		for _, ref := range refs {
			if ref == c.SequencePairing.ListField {
				duplicate = true
				break
			}
		}
		if !duplicate {
			refs = append(refs, c.SequencePairing.ListField)
		}
	}
	return refs
}

// validateMessageConsistency is the generic consistency dispatcher for one
// live message instance. The rules are discovered from the field metadata of
// the message; no NAS message type or field name is hard-coded. A rule only
// runs when at least one participating field instance is present, which keeps
// an unsupported consistency kind on an unselected branch from blocking an
// operation that does not carry the constrained field. An implemented rule
// whose fields are all absent is vacuously satisfied (zero-field semantics for
// MUTUAL_EXCLUSION and an empty list for SEQUENCE_PAIRING).
func (s *Schema) validateMessageConsistency(msg protoreflect.Message, ctx *evalContext) error {
	md := msg.Descriptor()
	plan, err := s.fieldPlan(md)
	if err != nil {
		return err
	}
	rules := map[string]*Rule{}
	attachedPresent := map[string]bool{}
	for _, f := range plan {
		if f.Meta.DecoderOnly || f.Consistency == nil {
			continue
		}
		rules[f.Consistency.ID] = f.Consistency
		if fieldIsPresent(msg, f.Desc) {
			attachedPresent[f.Consistency.ID] = true
		}
	}
	if len(rules) == 0 {
		return nil
	}
	ids := make([]string, 0, len(rules))
	for id := range rules {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		rule := rules[id]
		triggered := attachedPresent[id]
		if !triggered {
			for _, ref := range consistencyRuleRefs(rule) {
				_, _, present, err := s.resolveConsistencyField(ref, msg, ctx, rule)
				if err != nil {
					return annotate(err, func(e *Error) { e.MessageTy = string(md.FullName()) })
				}
				if present {
					triggered = true
					break
				}
			}
		}
		if !triggered {
			continue
		}
		if err := s.checkRuleExecutable(rule); err != nil {
			return annotate(err, func(e *Error) { e.MessageTy = string(md.FullName()) })
		}
		if err := s.validateConsistencyRule(rule, msg, ctx); err != nil {
			return err
		}
	}
	return nil
}

// validateConsistencyRule dispatches an executable consistency rule to the
// validator for its declared kind. The payload shape and parameters were
// validated at Load; an unsupported kind still fails closed here.
func (s *Schema) validateConsistencyRule(rule *Rule, msg protoreflect.Message, ctx *evalContext) error {
	if rule == nil || rule.Consistency == nil {
		return &Error{Code: ErrInvalidDescriptor, RuleID: ruleID(rule), Offset: -1,
			Message: "consistency rule has no payload"}
	}
	switch rule.Consistency.Kind {
	case consistencyKindMutualExclusion:
		return s.validateMutualExclusion(rule, msg, ctx)
	case consistencyKindSequencePairing:
		return s.validateSequencePairing(rule, msg, ctx)
	default:
		return &Error{Code: ErrUnsupportedRule, RuleID: rule.ID, RuleKind: describeRuleKind(rule.Kind), Offset: -1,
			Message: "consistency rule kind is not implemented by this engine build"}
	}
}

// validateMutualExclusion rejects a live message in which more than one bound
// field is present. Zero or one present field is allowed here; whether zero is
// legal is decided independently by the conditional-presence rules.
func (s *Schema) validateMutualExclusion(rule *Rule, msg protoreflect.Message, ctx *evalContext) error {
	var present []string
	for _, ref := range rule.Consistency.Fields {
		_, fd, isPresent, err := s.resolveConsistencyField(ref, msg, ctx, rule)
		if err != nil {
			return err
		}
		if isPresent {
			present = append(present, string(fd.Name()))
		}
	}
	if len(present) <= 1 {
		return nil
	}
	return &Error{Code: ErrConditionViolation, RuleID: rule.ID, RuleKind: describeRuleKind(rule.Kind),
		MessageTy: string(msg.Descriptor().FullName()), Field: present[len(present)-1], Offset: -1,
		Message: fmt.Sprintf("mutual-exclusion consistency rule violated: %d bound fields are present (%s)",
			len(present), strings.Join(present, ", "))}
}

// validateSequencePairing validates one-to-one adjacent pairing on the live
// repeated list in instance order. Values matching neither first nor second
// are unrelated elements and are ignored unless they break adjacency.
func (s *Schema) validateSequencePairing(rule *Rule, msg protoreflect.Message, ctx *evalContext) error {
	sp := rule.Consistency.SequencePairing
	if sp == nil {
		return &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, Offset: -1,
			Message: "sequence-pairing consistency rule has no payload"}
	}
	if !sp.OneToOne || !sp.Adjacent {
		return &Error{Code: ErrUnsupportedRule, RuleID: rule.ID, RuleKind: describeRuleKind(rule.Kind), Offset: -1,
			Message: "sequence-pairing consistency rule requires one_to_one and adjacent pairing"}
	}
	target, listFD, _, err := s.resolveConsistencyField(sp.ListField, msg, ctx, rule)
	if err != nil {
		return err
	}
	if listFD == nil || !listFD.IsList() || listFD.Kind() != protoreflect.MessageKind {
		return &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, Field: sp.ListField.Field, Offset: -1,
			Message: "sequence-pairing list_field is not a repeated message field"}
	}
	if target == nil {
		return nil
	}
	element := listFD.Message()
	disc := element.Fields().ByName(protoreflect.Name(sp.DiscriminatorField))
	if !consistencyComparableScalar(disc) {
		return &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, Field: sp.DiscriminatorField, Offset: -1,
			MessageTy: string(element.FullName()),
			Message:   "sequence-pairing discriminator is not a comparable scalar field"}
	}
	first := make(map[int64]bool, len(sp.FirstValues))
	for _, value := range sp.FirstValues {
		first[value] = true
	}
	second := make(map[int64]bool, len(sp.SecondValues))
	for _, value := range sp.SecondValues {
		second[value] = true
	}
	list := target.Get(listFD).List()
	kindOf := func(i int) int {
		v := fieldNumeric(list.Get(i).Message(), disc)
		switch {
		case first[v]:
			return 1
		case second[v]:
			return 2
		default:
			return 0
		}
	}
	fail := func(i, valueKind int) error {
		value := fieldNumeric(list.Get(i).Message(), disc)
		state := "first"
		if valueKind == 2 {
			state = "second"
		}
		return &Error{Code: ErrConditionViolation, RuleID: rule.ID, RuleKind: describeRuleKind(rule.Kind),
			MessageTy: string(msg.Descriptor().FullName()), Field: sp.ListField.Field, Offset: -1,
			Message: fmt.Sprintf("sequence-pairing consistency rule violated: %s discriminator %s=%d at list index %d is not paired adjacently",
				state, disc.Name(), value, i)}
	}
	for i := 0; i < list.Len(); i++ {
		switch kindOf(i) {
		case 1:
			if i+1 >= list.Len() || kindOf(i+1) != 2 {
				return fail(i, 1)
			}
		case 2:
			if i == 0 || kindOf(i-1) != 1 {
				return fail(i, 2)
			}
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Load-time structural validation of consistency rules.
// ---------------------------------------------------------------------------

// validateConsistencyPayloadStructure checks the consistency payload shape and
// its rule-local parameters. It intentionally does not inspect any live
// message instance: presence, instance order and ambiguity are runtime facts.
func (s *Schema) validateConsistencyPayloadStructure(rule *Rule) error {
	c := rule.Consistency
	if c == nil {
		return newError(ErrInvalidDescriptor, "consistency rule %s has no payload", rule.ID)
	}
	switch c.Kind {
	case consistencyKindSequencePairing:
		if c.SequencePairing == nil {
			return newError(ErrInvalidDescriptor, "sequence-pairing consistency rule %s has no sequence_pairing payload", rule.ID)
		}
		if c.SequencePairing.ListField.Field == "" {
			return newError(ErrInvalidDescriptor, "sequence-pairing consistency rule %s declares no list_field", rule.ID)
		}
		if c.SequencePairing.DiscriminatorField == "" {
			return newError(ErrInvalidDescriptor, "sequence-pairing consistency rule %s declares no discriminator field", rule.ID)
		}
		if len(c.SequencePairing.FirstValues) == 0 {
			return newError(ErrInvalidDescriptor, "sequence-pairing consistency rule %s declares no first_values", rule.ID)
		}
		if len(c.SequencePairing.SecondValues) == 0 {
			return newError(ErrInvalidDescriptor, "sequence-pairing consistency rule %s declares no second_values", rule.ID)
		}
		if err := validateDistinctPairingValues(rule.ID, "first", c.SequencePairing.FirstValues); err != nil {
			return err
		}
		if err := validateDistinctPairingValues(rule.ID, "second", c.SequencePairing.SecondValues); err != nil {
			return err
		}
		first := map[int64]bool{}
		for _, v := range c.SequencePairing.FirstValues {
			first[v] = true
		}
		for _, v := range c.SequencePairing.SecondValues {
			if first[v] {
				return newError(ErrInvalidDescriptor, "sequence-pairing consistency rule %s uses value %d as both first and second", rule.ID, v)
			}
		}
		return validateUniqueConsistencyFields(rule.ID, c.Fields)
	case consistencyKindMutualExclusion:
		if c.SequencePairing != nil {
			return newError(ErrInvalidDescriptor, "mutual-exclusion consistency rule %s carries a sequence_pairing payload", rule.ID)
		}
		if len(c.Fields) < 2 {
			return newError(ErrInvalidDescriptor, "mutual-exclusion consistency rule %s binds %d fields, want at least 2", rule.ID, len(c.Fields))
		}
		return validateUniqueConsistencyFields(rule.ID, c.Fields)
	case consistencyKindPresencePairing:
		if c.SequencePairing != nil {
			return newError(ErrInvalidDescriptor, "presence-pairing consistency rule %s carries a sequence_pairing payload", rule.ID)
		}
		if len(c.Fields) < 2 {
			return newError(ErrInvalidDescriptor, "presence-pairing consistency rule %s binds %d fields, want at least 2", rule.ID, len(c.Fields))
		}
		return validateUniqueConsistencyFields(rule.ID, c.Fields)
	case consistencyKindUnspecified:
		return newError(ErrInvalidDescriptor, "consistency rule %s declares no consistency kind", rule.ID)
	default:
		return newError(ErrInvalidDescriptor, "consistency rule %s declares unknown consistency kind %d", rule.ID, c.Kind)
	}
}

func validateDistinctPairingValues(ruleID, label string, values []int64) error {
	seen := map[int64]bool{}
	for _, v := range values {
		if seen[v] {
			return newError(ErrInvalidDescriptor, "sequence-pairing consistency rule %s repeats %s value %d", ruleID, label, v)
		}
		seen[v] = true
	}
	return nil
}

func validateUniqueConsistencyFields(ruleID string, fields []FieldRef) error {
	seen := map[FieldRef]bool{}
	for _, ref := range fields {
		if ref.Field == "" {
			return newError(ErrInvalidDescriptor, "consistency rule %s declares an empty field name", ruleID)
		}
		if seen[ref] {
			return newError(ErrInvalidDescriptor, "consistency rule %s binds the same field reference %s.%s more than once", ruleID, ref.Message, ref.Field)
		}
		seen[ref] = true
	}
	return nil
}

// validateConsistencyRuleFields resolves the field-dependent parts of a
// consistency rule at Load: the repeated list element message, the
// discriminator field and its value domain. Owner contexts are the messages
// that can apply the rule; contextual references with no owner are deferred to
// the runtime, where the applying message is known.
func (s *Schema) validateConsistencyRuleFields(rule *Rule, contexts []protoreflect.FullName) error {
	c := rule.Consistency
	if c == nil || c.Kind != consistencyKindSequencePairing {
		return nil
	}
	sp := c.SequencePairing
	if sp == nil {
		return nil
	}
	resolutions, err := s.resolveRuleFieldRefInContexts(rule.ID, "sequence-pairing list", sp.ListField, contexts)
	if err != nil {
		return err
	}
	for _, res := range resolutions {
		fd := res.field
		if !fd.IsList() || fd.Kind() != protoreflect.MessageKind {
			return newError(ErrInvalidDescriptor, "sequence-pairing consistency rule %s list_field %s.%s is not a repeated message field",
				rule.ID, res.message.FullName(), fd.Name())
		}
		element := fd.Message()
		disc := element.Fields().ByName(protoreflect.Name(sp.DiscriminatorField))
		if disc == nil {
			return newError(ErrInvalidDescriptor, "sequence-pairing consistency rule %s discriminator field %q is not declared in %s",
				rule.ID, sp.DiscriminatorField, element.FullName())
		}
		if !consistencyComparableScalar(disc) {
			return newError(ErrInvalidDescriptor, "sequence-pairing consistency rule %s discriminator field %s.%s is not a comparable scalar",
				rule.ID, element.FullName(), disc.Name())
		}
		for _, value := range append(append([]int64(nil), sp.FirstValues...), sp.SecondValues...) {
			if err := validateConsistencyDiscriminatorValue(rule.ID, disc, value); err != nil {
				return err
			}
			if f, ok := s.fieldByNameOf(element, disc.Name()); ok {
				if err := validateConsistencyDiscriminatorRange(rule.ID, disc, &f.Meta, value); err != nil {
					return err
				}
			}
		}
	}
	if len(c.Fields) != 0 {
		for _, ref := range c.Fields {
			if !consistencyFieldRefCompatible(ref, sp.ListField) {
				return newError(ErrInvalidDescriptor, "sequence-pairing consistency rule %s binds %s.%s which conflicts with list_field %s.%s",
					rule.ID, ref.Message, ref.Field, sp.ListField.Message, sp.ListField.Field)
			}
		}
	}
	return nil
}

// consistencyFieldRefCompatible reports whether two field references can name
// the same field. An empty message is contextual and therefore compatible with
// an explicit message naming the same field.
func consistencyFieldRefCompatible(a, b FieldRef) bool {
	if a.Field != b.Field {
		return false
	}
	if a.Message != "" && b.Message != "" && a.Message != b.Message {
		return false
	}
	return true
}

type resolvedRuleField struct {
	message protoreflect.MessageDescriptor
	field   protoreflect.FieldDescriptor
}

// resolveRuleFieldRefInContexts resolves a rule field reference either against
// its explicit message or against every owner message context in which a
// contextual reference is declared.
func (s *Schema) resolveRuleFieldRefInContexts(ruleID, where string, ref FieldRef, contexts []protoreflect.FullName) ([]resolvedRuleField, error) {
	if ref.Field == "" {
		return nil, newError(ErrInvalidDescriptor, "rule %s %s has an empty field name", ruleID, where)
	}
	if ref.Message != "" {
		md, err := s.resolveMessage(ref.Message)
		if err != nil {
			return nil, newError(ErrInvalidDescriptor, "rule %s %s references unknown message %q", ruleID, where, ref.Message)
		}
		fd := md.Fields().ByName(protoreflect.Name(ref.Field))
		if fd == nil {
			return nil, newError(ErrInvalidDescriptor, "rule %s %s references unknown field %s.%s", ruleID, where, ref.Message, ref.Field)
		}
		return []resolvedRuleField{{message: md, field: fd}}, nil
	}
	var out []resolvedRuleField
	for _, context := range contexts {
		md, err := s.resolveMessage(string(context))
		if err != nil {
			continue
		}
		fd := md.Fields().ByName(protoreflect.Name(ref.Field))
		if fd == nil {
			continue
		}
		out = append(out, resolvedRuleField{message: md, field: fd})
	}
	if len(out) == 0 && len(contexts) != 0 {
		return nil, newError(ErrInvalidDescriptor, "rule %s %s references field %q, which is not declared in the rule's owner scope %v",
			ruleID, where, ref.Field, contexts)
	}
	return out, nil
}

// validateConsistencyDiscriminatorValue checks that a declared first/second
// value is within the discriminator's value domain. This is a structural
// check; whether the value occurs in a particular list is a runtime fact.
func validateConsistencyDiscriminatorValue(ruleID string, fd protoreflect.FieldDescriptor, value int64) error {
	bad := func() error {
		return newError(ErrInvalidDescriptor, "sequence-pairing consistency rule %s uses value %d outside the domain of discriminator %s (%s)",
			ruleID, value, fd.Name(), fd.Kind())
	}
	switch fd.Kind() {
	case protoreflect.BoolKind:
		if value != 0 && value != 1 {
			return bad()
		}
	case protoreflect.EnumKind:
		if fd.Enum() == nil || fd.Enum().Values().ByNumber(protoreflect.EnumNumber(value)) == nil {
			return bad()
		}
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		if value < math.MinInt32 || value > math.MaxInt32 {
			return bad()
		}
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		if value < 0 || value > math.MaxUint32 {
			return bad()
		}
	case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		if value < 0 {
			return bad()
		}
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		// Every int64 lies in the declared domain.
	default:
		return bad()
	}
	return nil
}

// validateConsistencyDiscriminatorRange checks a declared first/second value
// against the discriminator field's value_min/value_max metadata. Those bounds
// are unsigned metadata, so a negative signed discriminator value must not be
// converted to uint64 before comparison: that conversion would make the value
// look like an enormous positive number and wrongly exceed a value_max. The
// protobuf field kind decides whether the comparison is signed or unsigned,
// and a kind outside both domains fails closed.
func validateConsistencyDiscriminatorRange(ruleID string, fd protoreflect.FieldDescriptor, meta *FieldMeta, value int64) error {
	if meta == nil || (meta.ValueMin == nil && meta.ValueMax == nil) {
		return nil
	}
	signed := false
	switch fd.Kind() {
	case protoreflect.BoolKind,
		protoreflect.Uint32Kind, protoreflect.Fixed32Kind,
		protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		// Non-negative domains. The domain validator already rejects negative
		// values for the integer kinds and values other than 0/1 for bool.
	case protoreflect.EnumKind,
		protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
		protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		signed = true
	default:
		return newError(ErrInvalidDescriptor, "sequence-pairing consistency rule %s uses discriminator %s (%s) whose value range cannot be compared",
			ruleID, fd.Name(), fd.Kind())
	}
	if value < 0 {
		if signed {
			if meta.ValueMin != nil {
				return newError(ErrInvalidDescriptor, "sequence-pairing consistency rule %s uses value %d below the declared minimum of discriminator %s",
					ruleID, value, fd.Name())
			}
			// value_max is unsigned metadata and therefore never negative, so
			// a negative signed value is always below the declared maximum.
			return nil
		}
		return newError(ErrInvalidDescriptor, "sequence-pairing consistency rule %s uses value %d outside the domain of discriminator %s (%s)",
			ruleID, value, fd.Name(), fd.Kind())
	}
	u := uint64(value)
	if meta.ValueMin != nil && u < *meta.ValueMin {
		return newError(ErrInvalidDescriptor, "sequence-pairing consistency rule %s uses value %d below the declared minimum %d of discriminator %s",
			ruleID, value, *meta.ValueMin, fd.Name())
	}
	if meta.ValueMax != nil && u > *meta.ValueMax {
		return newError(ErrInvalidDescriptor, "sequence-pairing consistency rule %s uses value %d above the declared maximum %d of discriminator %s",
			ruleID, value, *meta.ValueMax, fd.Name())
	}
	return nil
}

// validateConsistencyRules runs the field-dependent Load validation for every
// consistency rule in the registry. It is called after all rule references
// have been validated and after every message field plan exists.
func (s *Schema) validateConsistencyRules() error {
	contexts := s.ruleOwnerContexts()
	ids := make([]string, 0, len(s.rules))
	for id := range s.rules {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		rule := s.rules[id]
		if rule == nil || rule.Kind != ruleKindConsistency {
			continue
		}
		ctxList := make([]protoreflect.FullName, 0, len(contexts[id]))
		for ctx := range contexts[id] {
			ctxList = append(ctxList, ctx)
		}
		sort.Slice(ctxList, func(i, j int) bool { return ctxList[i] < ctxList[j] })
		if err := s.validateConsistencyRuleFields(rule, ctxList); err != nil {
			return err
		}
	}
	return nil
}
