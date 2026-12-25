package nascodec

import (
	"fmt"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// pendingLengthLayoutKind identifies how a deferred length value is obtained.
type pendingLengthLayoutKind int

const (
	pendingLengthFollowing pendingLengthLayoutKind = iota
	pendingLengthNamed
	pendingLengthConstant
)

// pendingLayoutLength is a length field whose value is filled after the rest of
// its element has been encoded. A FOLLOWING or CONSTANT measure counts the
// octets after the length field to the end of the element; a NAMED measure uses
// the captured size of one named field.
type pendingLayoutLength struct {
	kind           pendingLengthLayoutKind
	measuredField  string
	field          *Field
	byteOffset     int
	byteWidth      int
	atBits         bool
	bitStart       int
	bitWidth       int
	includesSelf   bool
	constantOctets uint32
}

// effectiveLengthMeasure resolves the measure declared by a length-derivation
// rule for one live message instance. Discriminator cases are selected with the
// same closed value vocabulary used by COUNT rules.
// hasEnclosingLengthBoundary reports whether the current element layout has
// already declared a length that delimits its remaining octets. Named-field
// measurements do not establish an enclosing boundary.
func (e *layoutEncoder) hasEnclosingLengthBoundary() bool {
	if e == nil {
		return false
	}
	for _, pending := range e.pendingLengths {
		if pending.kind == pendingLengthFollowing || pending.kind == pendingLengthConstant {
			return true
		}
	}
	return false
}

type effectiveLengthMeasure struct {
	measure        int32
	constantOctets uint32
	measuredField  *FieldRef
	includesSelf   bool
}

// lengthRuleEstablishesBoundary reports whether every measure the rule can
// select fixes the element end. A following-octets or constant measure does; a
// named-field measure does not (it constrains one named field only).
func lengthRuleEstablishesBoundary(rule *Rule) bool {
	if rule == nil || rule.LengthDeriv == nil {
		return false
	}
	isBoundary := func(m int32) bool {
		return m == lengthMeasureFollowingOctetsInElement || m == lengthMeasureConstantOctets
	}
	if !isBoundary(rule.LengthDeriv.DefaultMeasure) {
		return false
	}
	for _, c := range rule.LengthDeriv.Cases {
		if !isBoundary(c.Measure) {
			return false
		}
	}
	return true
}

func (s *Schema) effectiveLengthMeasure(rule *Rule, msg protoreflect.Message) (effectiveLengthMeasure, error) {
	if rule == nil || rule.LengthDeriv == nil {
		return effectiveLengthMeasure{}, &Error{Code: ErrInvalidDescriptor, Offset: -1,
			Message: "length derivation rule has no payload"}
	}
	ld := rule.LengthDeriv
	current := msg.Descriptor().FullName()
	if err := checkCrossMessageFieldRef(rule, "length field", ld.LengthField, current); err != nil {
		return effectiveLengthMeasure{}, err
	}
	if ld.MeasuredField != nil {
		if err := checkCrossMessageFieldRef(rule, "measured field", *ld.MeasuredField, current); err != nil {
			return effectiveLengthMeasure{}, err
		}
	}
	if ld.DiscriminatorField != nil {
		if err := checkCrossMessageFieldRef(rule, "length discriminator", *ld.DiscriminatorField, current); err != nil {
			return effectiveLengthMeasure{}, err
		}
	}
	out := effectiveLengthMeasure{
		measure:        ld.DefaultMeasure,
		measuredField:  ld.MeasuredField,
		includesSelf:   ld.IncludesLengthFieldItself,
		constantOctets: 0,
	}
	if ld.DiscriminatorField != nil && len(ld.Cases) > 0 {
		dfd := msg.Descriptor().Fields().ByName(protoreflect.Name(ld.DiscriminatorField.Field))
		if dfd == nil {
			return effectiveLengthMeasure{}, &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, Offset: -1,
				Message: "length derivation discriminator field does not exist"}
		}
		disc := fieldNumeric(msg, dfd)
		for _, c := range ld.Cases {
			matched, err := matchLengthDerivationCase(c, dfd, disc)
			if err != nil {
				return effectiveLengthMeasure{}, err
			}
			if matched {
				out.measure = c.Measure
				out.constantOctets = c.ConstantOctets
				break
			}
		}
	}
	switch out.measure {
	case lengthMeasureFollowingOctetsInElement,
		lengthMeasureNamedFieldOctets,
		lengthMeasureConstantOctets:
	default:
		return effectiveLengthMeasure{}, &Error{Code: ErrUnsupportedRule, RuleID: rule.ID, Offset: -1,
			Message: "length measure is not implemented by this engine build"}
	}
	if out.measure == lengthMeasureNamedFieldOctets && out.measuredField == nil {
		return effectiveLengthMeasure{}, &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, Offset: -1,
			Message: "named-field length rule has no measured field"}
	}
	return out, nil
}

func matchLengthDerivationCase(c LengthDerivationCase, dfd protoreflect.FieldDescriptor, disc int64) (bool, error) {
	for _, v := range c.WhenValues {
		if v == disc {
			return true, nil
		}
	}
	if dfd.Kind() == protoreflect.EnumKind {
		enum := dfd.Enum()
		for _, name := range c.WhenEnumValues {
			ev := enum.Values().ByName(protoreflect.Name(name))
			if ev == nil {
				return false, &Error{Code: ErrInvalidDescriptor, Field: string(dfd.Name()), Offset: -1,
					Message: "length derivation rule references an undeclared enum value " + name}
			}
			if int64(ev.Number()) == disc {
				return true, nil
			}
		}
	}
	return false, nil
}

// captureLayoutField records the encoded size of one executed named field.
func (e *layoutEncoder) captureLayoutField(field string, n int) {
	if e == nil || field == "" {
		return
	}
	if e.capturedLengths == nil {
		e.capturedLengths = map[string][]int{}
	}
	e.capturedLengths[field] = append(e.capturedLengths[field], n)
}

// layoutScalarEncodedOctets returns the number of octets spanned by a scalar
// field's declared bit range. It is the "encoded value" length for a scalar
// named by NAS_LENGTH_MEASURE_NAMED_FIELD_OCTETS.
func layoutScalarEncodedOctets(f *Field) (int, error) {
	if f == nil || f.Meta.BitOctet == nil || f.Meta.BitWidth == nil {
		return 0, &Error{Code: ErrUnsupportedRule, Offset: -1,
			Message: "scalar length measurement requires declared bit coordinates"}
	}
	msb := 8
	if f.Meta.BitMSB != nil {
		msb = int(*f.Meta.BitMSB)
	}
	start := bitOffset(int(*f.Meta.BitOctet), msb)
	end := start + int(*f.Meta.BitWidth)
	if end <= start {
		return 0, &Error{Code: ErrInvalidDescriptor, Field: string(f.Desc.Name()), Offset: -1,
			Message: "scalar length measurement sees an empty bit range"}
	}
	return (end-1)/8 - start/8 + 1, nil
}

// finalizeLayoutLengths resolves every deferred length after the complete
// element has been encoded. Placeholder bytes/bits were reserved when the
// length field was encountered, so writing the values here cannot change the
// element size.
func (s *Schema) finalizeLayoutLengths(e *layoutEncoder, md protoreflect.MessageDescriptor) error {
	finalSize := e.maxOctet()
	for _, p := range e.pendingLengths {
		var value uint64
		switch p.kind {
		case pendingLengthFollowing, pendingLengthConstant:
			if p.atBits {
				if p.bitWidth <= 0 || p.bitWidth > 64 || p.bitStart%8 != 0 || p.bitWidth%8 != 0 {
					return &Error{Code: ErrUnsupportedRule, Field: string(p.field.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
						Message: "following-octets length measure requires an octet-aligned bit-coordinate scalar of at most eight octets"}
				}
			}
			widthOctets := p.byteWidth
			contentStart := p.byteOffset + p.byteWidth
			if p.atBits {
				widthOctets = p.bitWidth / 8
				contentStart = p.bitStart/8 + widthOctets
			}
			measured := finalSize - contentStart
			if measured < 0 {
				return &Error{Code: ErrInvalidLength, Field: string(p.field.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
					Message: "length field ends after the encoded element"}
			}
			if p.includesSelf {
				measured += widthOctets
			}
			if p.kind == pendingLengthConstant {
				if uint64(measured) != uint64(p.constantOctets) {
					return &Error{Code: ErrInvalidLength, Field: string(p.field.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
						Message: fmt.Sprintf("following content is %d octets, but the constant length rule requires %d", measured, p.constantOctets)}
				}
				value = uint64(p.constantOctets)
			} else {
				value = uint64(measured)
			}
		case pendingLengthNamed:
			captures := e.capturedLengths[p.measuredField]
			if len(captures) == 0 {
				return &Error{Code: ErrMissingMandatory, Field: string(p.field.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
					Message: fmt.Sprintf("length field measures named field %s, which was not encoded", p.measuredField)}
			}
			if len(captures) > 1 {
				return &Error{Code: ErrInvalidLength, Field: string(p.field.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
					Message: fmt.Sprintf("length field measures named field %s, which was encoded more than once", p.measuredField)}
			}
			measured := captures[0]
			if p.includesSelf {
				if p.atBits {
					span, err := layoutScalarEncodedOctets(p.field)
					if err != nil {
						return annotate(err, func(err *Error) {
							err.Field = string(p.field.Desc.Name())
							err.Offset = -1
							err.MessageTy = string(md.FullName())
						})
					}
					measured += span
				} else {
					measured += p.byteWidth
				}
			}
			value = uint64(measured)
		default:
			return &Error{Code: ErrInvalidDescriptor, Field: string(p.field.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: "unknown deferred length kind"}
		}

		if p.atBits {
			if p.bitWidth <= 0 {
				return &Error{Code: ErrInvalidDescriptor, Field: string(p.field.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
					Message: "derived length field has no bit width"}
			}
			if p.bitWidth < 64 && value >= uint64(1)<<uint(p.bitWidth) {
				return &Error{Code: ErrInvalidLength, Field: string(p.field.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
					Message: fmt.Sprintf("derived length %d does not fit the %d-bit length field", value, p.bitWidth)}
			}
			writeBitsAt(e.data, p.bitStart, p.bitWidth, value)
		} else {
			if p.byteWidth != 1 && p.byteWidth != 2 {
				return &Error{Code: ErrUnsupportedRule, Field: string(p.field.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
					Message: "deferred length field width other than one or two octets is not implemented"}
			}
			if value > uint64(1)<<uint(8*p.byteWidth)-1 {
				return &Error{Code: ErrInvalidLength, Field: string(p.field.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
					Message: fmt.Sprintf("derived length %d does not fit the %d-octet length field", value, p.byteWidth)}
			}
			for i := 0; i < p.byteWidth; i++ {
				e.data[p.byteOffset+i] = byte(value >> uint((p.byteWidth-1-i)*8))
			}
		}
		if err := validateScalarRange(p.field, value); err != nil {
			return annotate(err, func(err *Error) {
				err.Field = string(p.field.Desc.Name())
				err.Offset = -1
				err.MessageTy = string(md.FullName())
			})
		}
	}
	e.pendingLengths = nil
	return nil
}

// registerLayoutPendingLength records a deferred LENGTH_FIELD value.
func (e *layoutEncoder) registerLayoutPendingLength(p pendingLayoutLength) {
	e.pendingLengths = append(e.pendingLengths, &p)
}

// reserveBitRange ensures an absolute bit-coordinate field is part of the
// element even when its value is filled in after the rest of the element.
func (e *layoutEncoder) reserveBitRange(octet, msb, width int) {
	end := (bitOffset(octet, msb) + width + 7) / 8
	e.ensureOctets(end)
	e.noteOctetEnd(end)
}

func (e *layoutEncoder) hasNamedPending(field string) bool {
	for _, p := range e.pendingLengths {
		if p.kind == pendingLengthNamed && p.measuredField == field {
			return true
		}
	}
	return false
}

// layoutLengthSourceIsDerived reports whether a length source field carries its
// own derivation rule. Such a source is filled by the deferred length
// machinery; a source without a rule must agree with the encoded value size.
func (s *Schema) layoutLengthSourceIsDerived(md protoreflect.MessageDescriptor, source string) bool {
	f, ok := s.fieldByNameOf(md, protoreflect.Name(source))
	if !ok {
		return false
	}
	return f.LengthDeriv != nil || f.Meta.LengthDerivationRuleID != ""
}

// validatePlainLengthSource enforces a length_from_field whose source has no
// derivation rule: the sibling field supplies the declared value and must equal
// the encoded value size. A derived source is filled by finalizeLayoutLengths
// and is not compared against the caller's stale value.
func (s *Schema) validatePlainLengthSource(md protoreflect.MessageDescriptor, msg protoreflect.Message, step LayoutStep, n int) error {
	if step.LengthFromField == "" || s.layoutLengthSourceIsDerived(md, step.LengthFromField) {
		return nil
	}
	src, ok := s.fieldByNameOf(md, protoreflect.Name(step.LengthFromField))
	if !ok {
		return &Error{Code: ErrInvalidDescriptor, Field: step.LengthFromField, Offset: -1, MessageTy: string(md.FullName()),
			Message: "length source field does not exist"}
	}
	switch src.Desc.Kind() {
	case protoreflect.BoolKind, protoreflect.EnumKind,
		protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
		protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind,
		protoreflect.Uint32Kind, protoreflect.Fixed32Kind, protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
	default:
		return &Error{Code: ErrInvalidDescriptor, Field: step.LengthFromField, Offset: -1, MessageTy: string(md.FullName()),
			Message: "length source field is not a scalar numeric field"}
	}
	if !fieldIsPresent(msg, src.Desc) && src.Desc.HasPresence() {
		return &Error{Code: ErrMissingMandatory, Field: step.LengthFromField, Offset: -1, MessageTy: string(md.FullName()),
			Message: "plain length source field is absent"}
	}
	if got := int(fieldNumeric(msg, src.Desc)); got != n {
		return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
			Message: fmt.Sprintf("length_from_field %s carries %d, but the encoded value is %d octets", step.LengthFromField, got, n)}
	}
	return nil
}

// encodeLayoutDerivedLengthField handles a scalar FIELD step whose field carries
// a length-derivation rule. The field is a length indicator expressed as an
// ordinary scalar with bit coordinates.
func (s *Schema) encodeLayoutDerivedLengthField(step LayoutStep, f *Field, md protoreflect.MessageDescriptor, msg protoreflect.Message, e *layoutEncoder, ctx *evalContext) error {
	if f.LengthDeriv == nil {
		return &Error{Code: ErrInvalidDescriptor, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
			Message: "field declares a length derivation rule that was not resolved"}
	}
	if err := s.checkRuleExecutable(f.LengthDeriv); err != nil {
		return annotate(err, func(err *Error) {
			err.Field = step.Field
			err.MessageTy = string(md.FullName())
		})
	}
	measure, err := s.effectiveLengthMeasure(f.LengthDeriv, msg)
	if err != nil {
		return annotate(err, func(err *Error) {
			err.Field = step.Field
			err.MessageTy = string(md.FullName())
		})
	}
	if f.Meta.BitOctet == nil || f.Meta.BitWidth == nil {
		return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
			Message: "length-derived scalar field without bit coordinates is not implemented"}
	}
	octet := int(*f.Meta.BitOctet)
	msb := 8
	if f.Meta.BitMSB != nil {
		msb = int(*f.Meta.BitMSB)
	}
	width := int(*f.Meta.BitWidth)
	start := bitOffset(octet, msb)
	switch measure.measure {
	case lengthMeasureNamedFieldOctets:
		if measure.measuredField == nil {
			return &Error{Code: ErrInvalidDescriptor, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
				Message: "named-field length rule has no measured field"}
		}
		e.reserveBitRange(octet, msb, width)
		e.registerLayoutPendingLength(pendingLayoutLength{
			kind:          pendingLengthNamed,
			measuredField: measure.measuredField.Field,
			field:         f,
			atBits:        true,
			bitStart:      start,
			bitWidth:      width,
			includesSelf:  measure.includesSelf,
		})
		return nil
	case lengthMeasureConstantOctets:
		value := uint64(measure.constantOctets)
		if width <= 0 || (width < 64 && value >= uint64(1)<<uint(width)) {
			return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
				Message: "constant length does not fit the length field width"}
		}
		if err := validateScalarRange(f, value); err != nil {
			return annotate(err, func(err *Error) { err.Field = step.Field; err.MessageTy = string(md.FullName()) })
		}
		e.reserveBitRange(octet, msb, width)
		writeBitsAt(e.data, start, width, value)
		return nil
	}
	return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
		Message: "length-derived scalar field with a following-octets measure is not implemented"}
}
