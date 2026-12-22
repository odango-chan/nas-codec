package nascodec

import "fmt"

// Alternate-IEI rules are Decode-only acceptance aliases for legacy
// codepoints. Encode always emits the primary field's IEI, so a legacy
// alternate wire re-encodes canonically to the primary codepoint.

func (s *Schema) validateAlternateIEIRule(mm MessageMeta, f *Field, alt AlternateIEI, width int) error {
	rule, err := s.resolveRule(alt.ConditionRuleID, ruleKindAlternateIEI)
	if err != nil {
		return newError(ErrInvalidDescriptor, "alternate IEI 0x%X of field %s references rule %q: %v", alt.IEI, f.Desc.FullName(), alt.ConditionRuleID, err)
	}
	if rule == nil || rule.AlternateIEI == nil {
		return newError(ErrInvalidDescriptor, "alternate IEI 0x%X of field %s has no alternate-iei rule payload", alt.IEI, f.Desc.FullName())
	}
	return validateAlternateIEIPayload(mm, f, alt, width, rule.AlternateIEI)
}

func validateAlternateIEIPayload(mm MessageMeta, f *Field, alt AlternateIEI, width int, ar *AlternateIEIRule) error {
	if f.Meta.IEI == nil {
		return newError(ErrInvalidDescriptor, "alternate IEI 0x%X of field %s has no primary IEI", alt.IEI, f.Desc.FullName())
	}
	if ar.PrimaryIEI != *f.Meta.IEI {
		return newError(ErrInvalidDescriptor, "alternate-iei rule %q declares primary IEI 0x%X, but field %s uses 0x%X", alt.ConditionRuleID, ar.PrimaryIEI, f.Desc.FullName(), *f.Meta.IEI)
	}
	if ar.AlternateIEI != alt.IEI {
		return newError(ErrInvalidDescriptor, "alternate-iei rule %q declares alternate IEI 0x%X, but field %s declares 0x%X", alt.ConditionRuleID, ar.AlternateIEI, f.Desc.FullName(), alt.IEI)
	}
	if ar.IEIWidthBits != uint32(width) || alt.IEIWidthBits != uint32(width) {
		return newError(ErrInvalidDescriptor, "alternate-iei rule %q declares width %d, field %s declares width %d", alt.ConditionRuleID, ar.IEIWidthBits, f.Desc.FullName(), alt.IEIWidthBits)
	}
	if ar.MessageTypeCode != mm.MessageTypeCode || ar.MessageName != mm.Name {
		return newError(ErrInvalidDescriptor, "alternate-iei rule %q targets %s (0x%X), but field %s is in %s (0x%X)", alt.ConditionRuleID, ar.MessageName, ar.MessageTypeCode, f.Desc.FullName(), mm.Name, mm.MessageTypeCode)
	}
	return nil
}

func (s *Schema) acceptAlternateIEI(mt *MessageType, f *Field, alt *AlternateIEI, offset int) error {
	rule, err := s.resolveRule(alt.ConditionRuleID, ruleKindAlternateIEI)
	if err != nil {
		return &Error{Code: ErrInvalidDescriptor, Offset: offset, Field: string(f.Desc.Name()), MessageTy: string(mt.Desc.FullName()),
			Message: fmt.Sprintf("alternate IEI rule %q cannot be resolved: %v", alt.ConditionRuleID, err)}
	}
	if rule == nil || rule.AlternateIEI == nil {
		return &Error{Code: ErrInvalidDescriptor, Offset: offset, Field: string(f.Desc.Name()), MessageTy: string(mt.Desc.FullName()),
			Message: "alternate IEI has no alternate-iei rule payload"}
	}
	if err := s.checkRuleExecutable(rule); err != nil {
		return annotate(err, func(e *Error) {
			e.Offset = offset
			e.Field = string(f.Desc.Name())
			e.MessageTy = string(mt.Desc.FullName())
		})
	}
	width := 8
	if f.Meta.IEIWidthBits != nil {
		width = int(*f.Meta.IEIWidthBits)
	}
	if err := validateAlternateIEIPayload(mt.Meta, f, *alt, width, rule.AlternateIEI); err != nil {
		return annotate(err, func(e *Error) {
			e.Offset = offset
			e.Field = string(f.Desc.Name())
			e.MessageTy = string(mt.Desc.FullName())
			e.RuleID = alt.ConditionRuleID
		})
	}
	return nil
}
