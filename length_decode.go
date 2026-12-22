package nascodec

import (
	"fmt"

	"google.golang.org/protobuf/reflect/protoreflect"
)

func (d *layoutDecoder) namedLength(field string) (int, bool) {
	if d == nil || d.namedLengths == nil {
		return 0, false
	}
	n, ok := d.namedLengths[field]
	return n, ok
}

func (d *layoutDecoder) consumeNamedLength(field string) (int, bool) {
	if d == nil || d.namedLengths == nil {
		return 0, false
	}
	n, ok := d.namedLengths[field]
	if ok {
		delete(d.namedLengths, field)
	}
	return n, ok
}

func (d *layoutDecoder) addNamedLength(field string, n int) error {
	if field == "" {
		return &Error{Code: ErrInvalidDescriptor, Offset: d.cursor,
			Message: "named length rule has an empty measured field"}
	}
	if n < 0 {
		return &Error{Code: ErrInvalidLength, Offset: d.cursor, Field: field,
			Message: "named length carries a negative octet count"}
	}
	if d.namedLengths == nil {
		d.namedLengths = map[string]int{}
	}
	if _, exists := d.namedLengths[field]; exists {
		return &Error{Code: ErrUnsupportedRule, Offset: d.cursor, Field: field,
			Message: "two length fields measure the same named field in one element"}
	}
	d.namedLengths[field] = n
	return nil
}

func (d *layoutDecoder) addDeclaredEnd(end int) error {
	if end < d.cursor {
		return &Error{Code: ErrInvalidLength, Offset: d.cursor,
			Message: fmt.Sprintf("declared length ends at octet %d, before the current cursor %d", end, d.cursor)}
	}
	if end > len(d.data) {
		return &Error{Code: ErrInvalidLength, Offset: len(d.data),
			Message: fmt.Sprintf("declared length ends at octet %d, beyond the %d available", end, len(d.data))}
	}
	if end < d.limit {
		d.limit = end
	}
	d.declaredEnds = append(d.declaredEnds, end)
	return nil
}

// layoutLengthFromField reads a sibling length value that was decoded before
// the value field it delimiters. An explicit-presence field must be present; an
// implicit scalar's zero default is a legitimate zero length.
func (s *Schema) layoutLengthFromField(md protoreflect.MessageDescriptor, msg protoreflect.Message, source string) (int, bool, error) {
	fd := md.Fields().ByName(protoreflect.Name(source))
	if fd == nil {
		return 0, false, &Error{Code: ErrInvalidDescriptor, Field: source, Offset: -1, MessageTy: string(md.FullName()),
			Message: "length source field does not exist"}
	}
	switch fd.Kind() {
	case protoreflect.BoolKind, protoreflect.EnumKind,
		protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
		protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind,
		protoreflect.Uint32Kind, protoreflect.Fixed32Kind, protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
	default:
		return 0, false, &Error{Code: ErrInvalidDescriptor, Field: source, Offset: -1, MessageTy: string(md.FullName()),
			Message: "length source field is not a scalar numeric field"}
	}
	if !fieldIsPresent(msg, fd) && fd.HasPresence() {
		return 0, false, nil
	}
	n := int(fieldNumeric(msg, fd))
	if n < 0 {
		return 0, false, &Error{Code: ErrInvalidLength, Field: source, Offset: -1, MessageTy: string(md.FullName()),
			Message: "length source field carries a negative value"}
	}
	return n, true, nil
}

// layoutBoundedData returns the remaining element octets up to the current
// declared length boundary.
func (d *layoutDecoder) layoutBoundedData() []byte {
	if d.limit < len(d.data) {
		return d.data[:d.limit]
	}
	return d.data
}

// pendingLayoutCount is a decoded count field whose count rule is validated
// after the whole element has been read, so lists in child or later fields are
// available for cross-message and cross-field resolution.
type pendingLayoutCount struct {
	fieldName string
	rule      *Rule
}

func (d *layoutDecoder) addCountCheck(field string, rule *Rule) {
	if d == nil || rule == nil {
		return
	}
	d.pendingCounts = append(d.pendingCounts, pendingLayoutCount{fieldName: field, rule: rule})
}

func (s *Schema) validateLayoutCounts(d *layoutDecoder, md protoreflect.MessageDescriptor, msg protoreflect.Message, ctx *evalContext) error {
	for _, pc := range d.pendingCounts {
		fd := md.Fields().ByName(protoreflect.Name(pc.fieldName))
		if fd == nil {
			return &Error{Code: ErrInvalidDescriptor, Field: pc.fieldName, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "decoded count field does not exist"}
		}
		derived, err := s.deriveCount(pc.rule, msg, ctx)
		if err != nil {
			return annotate(err, func(e *Error) {
				e.Field = pc.fieldName
				e.MessageTy = string(md.FullName())
			})
		}
		actual := int(fieldNumeric(msg, fd))
		if err := validateCountBounds(pc.rule, actual); err != nil {
			return annotate(err, func(e *Error) {
				e.Field = pc.fieldName
				e.MessageTy = string(md.FullName())
			})
		}
		if derived != actual {
			return &Error{Code: ErrInvalidLength, RuleID: pc.rule.ID, Field: pc.fieldName, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("count rule derives %d but the count field carries %d", derived, actual)}
		}
	}
	return nil
}

// recordDerivedLengthScalar applies a decoded scalar FIELD that carries a
// length-derivation rule. The scalar is a length indicator placed at explicit
// bit coordinates.
func (s *Schema) recordDerivedLengthScalar(step LayoutStep, f *Field, md protoreflect.MessageDescriptor, msg protoreflect.Message, d *layoutDecoder, value uint64) error {
	if f.LengthDeriv == nil {
		return nil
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
	switch measure.measure {
	case lengthMeasureNamedFieldOctets:
		if measure.measuredField == nil {
			return &Error{Code: ErrInvalidDescriptor, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "named-field length rule has no measured field"}
		}
		if value > uint64(1<<62) {
			return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "named length value is too large"}
		}
		namedValue := value
		if measure.includesSelf {
			span, err := layoutScalarEncodedOctets(f)
			if err != nil {
				return annotate(err, func(err *Error) {
					err.Field = step.Field
					err.MessageTy = string(md.FullName())
				})
			}
			if value < uint64(span) {
				return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
					Message: "inclusive named length is smaller than the length field itself"}
			}
			namedValue = value - uint64(span)
		}
		if err := d.addNamedLength(measure.measuredField.Field, int(namedValue)); err != nil {
			return annotate(err, func(err *Error) {
				err.Field = step.Field
				err.MessageTy = string(md.FullName())
			})
		}
		return nil
	case lengthMeasureConstantOctets:
		if value != uint64(measure.constantOctets) {
			return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("length field carries %d, but the constant length rule requires %d", value, measure.constantOctets)}
		}
		return nil
	}
	return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
		Message: "length-derived scalar field with a following-octets measure is not implemented"}
}
