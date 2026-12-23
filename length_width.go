package nascodec

import (
	"fmt"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// lengthWidthForLayoutField derives the length-field width from one
// declaration path only. The structured LENGTH_WIDTH rule (reached directly
// from the field or through its LENGTH_DERIVATION rule) is authoritative; an
// explicit layout-step width is a fallback for layouts that do not reference a
// rule, and the field's own bit width is the last declared fallback. Decode and
// Encode both call this function, so they cannot diverge.
func (s *Schema) lengthWidthForLayoutField(f *Field, deriv *Rule, msg protoreflect.Message, ctx *evalContext, explicit int32, overrides map[string]int64) (int32, bool, error) {
	if f == nil {
		return 0, false, newError(ErrInvalidDescriptor, "length-field layout step has no field")
	}
	widthRule := f.LengthWidth
	if deriv != nil {
		if deriv.Kind != ruleKindLengthDerivation || deriv.LengthDeriv == nil {
			return 0, false, &Error{Code: ErrInvalidDescriptor, RuleID: deriv.ID, Offset: -1,
				Message: "layout step references a non-length-derivation rule as its length derivation"}
		}
		if deriv.LengthDeriv.LengthField.Field != "" && deriv.LengthDeriv.LengthField.Field != string(f.Desc.Name()) {
			return 0, false, &Error{Code: ErrInvalidDescriptor, RuleID: deriv.ID, Field: string(f.Desc.Name()), Offset: -1,
				Message: fmt.Sprintf("length-derivation rule names length field %q, but the layout step uses %q", deriv.LengthDeriv.LengthField.Field, f.Desc.Name())}
		}
		if deriv.LengthDeriv.LengthField.Message != "" &&
			deriv.LengthDeriv.LengthField.Message != string(msg.Descriptor().FullName()) {
			return 0, false, &Error{Code: ErrInvalidDescriptor, RuleID: deriv.ID, MessageTy: string(msg.Descriptor().FullName()), Offset: -1,
				Message: fmt.Sprintf("length-derivation rule names message %q, but the layout element is %q", deriv.LengthDeriv.LengthField.Message, msg.Descriptor().FullName())}
		}
		if id := deriv.LengthDeriv.LengthWidthRuleID; id != "" {
			rule, err := s.resolveRule(id, ruleKindLengthWidth)
			if err != nil {
				return 0, false, err
			}
			if widthRule != nil && widthRule.ID != rule.ID {
				return 0, false, &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, Field: string(f.Desc.Name()), Offset: -1,
					Message: fmt.Sprintf("field declares length-width rule %q but its length-derivation rule declares %q", widthRule.ID, rule.ID)}
			}
			widthRule = rule
		}
	}
	if widthRule != nil {
		if err := s.checkRuleExecutable(widthRule); err != nil {
			return 0, false, err
		}
		width, err := s.evaluateLengthWidthRule(widthRule, msg, ctx, overrides)
		if err != nil {
			return 0, false, err
		}
		return width, true, nil
	}
	if explicit == lengthIndicatorOne || explicit == lengthIndicatorTwo {
		return explicit, false, nil
	}
	if f.Meta.BitWidth != nil && *f.Meta.BitWidth%8 == 0 {
		switch *f.Meta.BitWidth / 8 {
		case 1:
			return lengthIndicatorOne, false, nil
		case 2:
			return lengthIndicatorTwo, false, nil
		}
	}
	return 0, false, &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), MessageTy: string(msg.Descriptor().FullName()), Offset: -1,
		Message: "length-field width is not declared by a LENGTH_WIDTH rule, an explicit step width or a one/two-octet field width"}
}

// evaluateLengthWidthRule chooses the width declared by one LENGTH_WIDTH rule.
// The rule's structured cases are matched by their explicitly named
// discriminator field and by the message direction. The declared default width
// is used when no case matches; a discriminator value that matches a case whose
// direction cannot be established is an explicit failure, and duplicate
// matching cases with different widths are rejected as ambiguous.
func (s *Schema) evaluateLengthWidthRule(rule *Rule, msg protoreflect.Message, ctx *evalContext, overrides map[string]int64) (int32, error) {
	if rule == nil || rule.LengthWidth == nil {
		return 0, newError(ErrInvalidDescriptor, "length-width rule has no payload")
	}
	if err := s.checkLengthWidthRule(rule); err != nil {
		return 0, err
	}
	lw := rule.LengthWidth
	matched := false
	var width int32
	for _, c := range lw.Cases {
		fd := msg.Descriptor().Fields().ByName(protoreflect.Name(c.DiscriminatorField))
		if fd == nil {
			return 0, &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, Field: c.DiscriminatorField,
				MessageTy: string(msg.Descriptor().FullName()), Offset: -1,
				Message: "length-width case references a discriminator field that the element message does not declare"}
		}
		if err := checkLengthWidthDiscriminatorField(rule.ID, fd); err != nil {
			return 0, err
		}
		if !fieldIsPresent(msg, fd) {
			return 0, &Error{Code: ErrMissingMandatory, RuleID: rule.ID, Field: c.DiscriminatorField,
				MessageTy: string(msg.Descriptor().FullName()), Offset: -1,
				Message: "length-width discriminator field is absent; the width cannot be selected"}
		}
		value := fieldNumeric(msg, fd)
		if overrides != nil {
			if override, ok := overrides[string(fd.Name())]; ok {
				value = override
			}
		}
		if value != int64(c.WhenValue) {
			continue
		}
		if c.Direction != directionUnspecified {
			if ctx == nil || ctx.direction == directionUnspecified {
				return 0, &Error{Code: ErrConditionViolation, RuleID: rule.ID, Field: c.DiscriminatorField,
					MessageTy: string(msg.Descriptor().FullName()), Offset: -1,
					Message: "direction-dependent length-width case cannot be evaluated: message direction is unknown"}
			}
			if ctx.direction != c.Direction {
				continue
			}
		}
		if matched && width != c.Width {
			return 0, &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, Field: c.DiscriminatorField,
				MessageTy: string(msg.Descriptor().FullName()), Offset: -1,
				Message: "more than one length-width case matches with different widths"}
		}
		matched = true
		width = c.Width
	}
	if matched {
		return width, nil
	}
	return lw.DefaultWidth, nil
}

func checkLengthWidthDiscriminatorField(ruleID string, fd protoreflect.FieldDescriptor) error {
	if fd.IsList() || fd.IsMap() {
		return &Error{Code: ErrInvalidDescriptor, RuleID: ruleID, Field: string(fd.Name()), Offset: -1,
			Message: "length-width discriminator is a repeated or map field"}
	}
	switch fd.Kind() {
	case protoreflect.BoolKind, protoreflect.EnumKind,
		protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
		protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind,
		protoreflect.Uint32Kind, protoreflect.Fixed32Kind, protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return nil
	}
	return &Error{Code: ErrInvalidDescriptor, RuleID: ruleID, Field: string(fd.Name()), Offset: -1,
		Message: fmt.Sprintf("length-width discriminator has unsupported scalar kind %s", fd.Kind())}
}

// layoutLengthWidthMayBeNone reports whether the length-width rule applicable
// to a layout length field can select NONE. It is used to fail closed when a
// sharing oneof exists but its type 1 metadata shape cannot be resolved.
func (s *Schema) layoutLengthWidthMayBeNone(f *Field, deriv *Rule) (bool, error) {
	widthRule := f.LengthWidth
	if deriv != nil && deriv.LengthDeriv != nil && deriv.LengthDeriv.LengthWidthRuleID != "" {
		rule, err := s.resolveRule(deriv.LengthDeriv.LengthWidthRuleID, ruleKindLengthWidth)
		if err != nil {
			return false, err
		}
		if widthRule != nil && widthRule.ID != rule.ID {
			return false, &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, Field: string(f.Desc.Name()), Offset: -1,
				Message: fmt.Sprintf("field declares length-width rule %q but its length-derivation rule declares %q", widthRule.ID, rule.ID)}
		}
		widthRule = rule
	}
	if widthRule == nil || widthRule.LengthWidth == nil {
		return false, nil
	}
	if err := s.checkRuleExecutable(widthRule); err != nil {
		return false, err
	}
	if widthRule.LengthWidth.DefaultWidth == lengthIndicatorNone {
		return true, nil
	}
	for _, c := range widthRule.LengthWidth.Cases {
		if c.Width == lengthIndicatorNone {
			return true, nil
		}
	}
	return false, nil
}

// checkLengthWidthRule validates the structured rule payload. It is used both
// at Load and defensively before execution, because a rule is executable only
// when every case has a declared, decidable shape.
func (s *Schema) checkLengthWidthRule(rule *Rule) error {
	if rule == nil || rule.LengthWidth == nil {
		return newError(ErrInvalidDescriptor, "length-width rule has no payload")
	}
	lw := rule.LengthWidth
	if !validLengthIndicator(lw.DefaultWidth) {
		return &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, RuleKind: describeRuleKind(rule.Kind), Offset: -1,
			Message: fmt.Sprintf("length-width default width %d is not one of NONE, ONE_OCTET or TWO_OCTETS", lw.DefaultWidth)}
	}
	type caseKey struct {
		field     string
		when      uint32
		direction int32
	}
	seen := map[caseKey]bool{}
	for _, c := range lw.Cases {
		if c.DiscriminatorField == "" {
			return &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, RuleKind: describeRuleKind(rule.Kind), Offset: -1,
				Message: "length-width case has no discriminator field"}
		}
		if !validLengthIndicator(c.Width) {
			return &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, RuleKind: describeRuleKind(rule.Kind),
				Field: c.DiscriminatorField, Offset: -1,
				Message: fmt.Sprintf("length-width case width %d is not one of NONE, ONE_OCTET or TWO_OCTETS", c.Width)}
		}
		switch c.Direction {
		case directionUnspecified, directionMSToNetwork, directionNetworkToMS:
		default:
			return &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, RuleKind: describeRuleKind(rule.Kind),
				Field: c.DiscriminatorField, Offset: -1,
				Message: fmt.Sprintf("length-width case declares unknown direction %d", c.Direction)}
		}
		key := caseKey{field: c.DiscriminatorField, when: c.WhenValue, direction: c.Direction}
		if seen[key] {
			return &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, RuleKind: describeRuleKind(rule.Kind),
				Field: c.DiscriminatorField, Offset: -1,
				Message: "length-width rule declares duplicate discriminator/direction cases"}
		}
		seen[key] = true
	}
	return nil
}

func validLengthIndicator(width int32) bool {
	return width == lengthIndicatorNone || width == lengthIndicatorOne || width == lengthIndicatorTwo
}

// validateLengthWidthFieldUsage checks a field's LENGTH_WIDTH declaration
// against the message that contains the field. This catches a case whose
// discriminator field does not exist before the first Decode/Encode call.
func (s *Schema) validateLengthWidthFieldUsage(f *Field) error {
	if f == nil {
		return nil
	}
	message := f.Desc.ContainingMessage()
	if message == nil {
		return nil
	}
	checkRule := func(rule *Rule) error {
		if rule == nil {
			return nil
		}
		if err := s.checkLengthWidthRule(rule); err != nil {
			return err
		}
		for _, c := range rule.LengthWidth.Cases {
			fd := message.Fields().ByName(protoreflect.Name(c.DiscriminatorField))
			if fd == nil {
				return &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, Field: c.DiscriminatorField,
					MessageTy: string(message.FullName()), Offset: -1,
					Message: "length-width case references a discriminator field that the containing message does not declare"}
			}
			if err := checkLengthWidthDiscriminatorField(rule.ID, fd); err != nil {
				return err
			}
		}
		if f.Meta.LengthIndicator != lengthIndicatorNone && f.Meta.LengthIndicator != rule.LengthWidth.DefaultWidth {
			return &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, Field: string(f.Desc.Name()), Offset: -1,
				Message: "field length_indicator disagrees with the declared length-width default"}
		}
		return nil
	}
	if err := checkRule(f.LengthWidth); err != nil {
		return err
	}
	if f.LengthDeriv != nil && f.LengthDeriv.LengthDeriv != nil && f.LengthDeriv.LengthDeriv.LengthWidthRuleID != "" {
		rule, err := s.resolveRule(f.LengthDeriv.LengthDeriv.LengthWidthRuleID, ruleKindLengthWidth)
		if err != nil {
			return err
		}
		if f.LengthWidth != nil && f.LengthWidth.ID != rule.ID {
			return &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, Field: string(f.Desc.Name()), Offset: -1,
				Message: fmt.Sprintf("field declares length-width rule %q but its length-derivation rule declares %q", f.LengthWidth.ID, rule.ID)}
		}
		if err := checkRule(rule); err != nil {
			return err
		}
	}
	return nil
}
