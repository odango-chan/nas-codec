package nascodec

import (
	"fmt"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// placementSegmentFieldPlan is a field's bit range relative to the first octet
// of its Placement segment.
type placementSegmentFieldPlan struct {
	field *Field
	octet int
	msb   int
	width int
	bytes bool
}

// placementSegmentWirePlan is one fixed-width Placement segment. Multiple
// fields may occupy disjoint bit ranges in the same octet.
type placementSegmentWirePlan struct {
	fields []*placementSegmentFieldPlan
	octets int
}

func compilePlacementSegment(segment placementSegmentPlan) (*placementSegmentWirePlan, error) {
	plan := &placementSegmentWirePlan{}
	occupied := make(map[int]bool)
	maxEnd := 0

	for _, field := range segment.fields {
		if field == nil || field.Meta.BitOctet == nil || field.Meta.BitWidth == nil {
			name := "<nil>"
			if field != nil {
				name = string(field.Desc.FullName())
			}
			return nil, newError(ErrUnsupportedRule, "placement segment %d field %s has no fixed bit coordinates", segment.number, name)
		}
		if field.Desc.IsList() || field.Desc.Kind() == protoreflect.MessageKind || field.Desc.Kind() == protoreflect.StringKind {
			return nil, newError(ErrUnsupportedRule, "placement segment %d field %s is not a fixed scalar or bytes field",
				segment.number, field.Desc.FullName())
		}
		if *field.Meta.BitOctet == 0 || *field.Meta.BitWidth == 0 {
			return nil, newError(ErrInvalidDescriptor, "placement segment %d field %s has a zero bit coordinate or width",
				segment.number, field.Desc.FullName())
		}
		msb := 8
		if field.Meta.BitMSB != nil {
			msb = int(*field.Meta.BitMSB)
		}
		width := int(*field.Meta.BitWidth)
		if msb < 1 || msb > 8 {
			return nil, newError(ErrInvalidDescriptor, "placement segment %d field %s has invalid bit_msb %d",
				segment.number, field.Desc.FullName(), msb)
		}

		isBytes := field.Desc.Kind() == protoreflect.BytesKind
		if isBytes {
			if msb != 8 || width%8 != 0 {
				return nil, newError(ErrUnsupportedRule, "placement segment %d bytes field %s must be octet-aligned",
					segment.number, field.Desc.FullName())
			}
		} else {
			switch field.Desc.Kind() {
			case protoreflect.BoolKind, protoreflect.EnumKind,
				protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
				protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind,
				protoreflect.Uint32Kind, protoreflect.Fixed32Kind,
				protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
			default:
				return nil, newError(ErrUnsupportedRule, "placement segment %d field %s has unsupported scalar kind %s",
					segment.number, field.Desc.FullName(), field.Desc.Kind())
			}
			if width > 64 {
				return nil, newError(ErrUnsupportedRule, "placement segment %d scalar field %s exceeds 64 bits",
					segment.number, field.Desc.FullName())
			}
		}

		start := bitOffset(int(*field.Meta.BitOctet), msb)
		end := start + width
		for bit := start; bit < end; bit++ {
			if occupied[bit] {
				return nil, newError(ErrInvalidDescriptor, "placement segment %d fields overlap at relative bit %d",
					segment.number, bit)
			}
			occupied[bit] = true
		}
		if end > maxEnd {
			maxEnd = end
		}
		plan.fields = append(plan.fields, &placementSegmentFieldPlan{
			field: field, octet: int(*field.Meta.BitOctet), msb: msb, width: width, bytes: isBytes,
		})
	}

	if len(plan.fields) == 0 {
		return nil, newError(ErrInvalidDescriptor, "placement segment %d has no fields", segment.number)
	}
	plan.octets = (maxEnd + 7) / 8
	return plan, nil
}

func (s *Schema) encodePlacementSegment(plan *placementSegmentWirePlan, md protoreflect.MessageDescriptor, msg protoreflect.Message, ctx *evalContext) ([]byte, error) {
	if plan == nil || plan.octets == 0 {
		return nil, newError(ErrInvalidDescriptor, "placement segment has no compiled wire plan")
	}
	e := &layoutEncoder{}
	for _, item := range plan.fields {
		field := item.field
		if field.Condition != nil && field.Condition.Condition != nil {
			applies, satisfied, err := s.evaluateConditionForOperation(field, msg, ctx, false)
			if err != nil {
				return nil, annotate(err, func(e *Error) {
					e.Field = string(field.Desc.Name())
					e.MessageTy = string(md.FullName())
				})
			}
			if applies && !satisfied {
				continue
			}
		}
		if !fieldIsPresent(msg, field.Desc) {
			if field.Meta.Presence == presenceMandatory {
				return nil, &Error{Code: ErrMissingMandatory, Field: string(field.Desc.Name()), MessageTy: string(md.FullName()), Offset: -1,
					Message: "mandatory Placement segment field is absent"}
			}
			continue
		}
		if item.bytes {
			raw := msg.Get(field.Desc).Bytes()
			if len(raw)*8 != item.width {
				return nil, &Error{Code: ErrInvalidLength, Field: string(field.Desc.Name()), MessageTy: string(md.FullName()), Offset: -1,
					Message: fmt.Sprintf("Placement segment bytes field has %d bits; expected %d", len(raw)*8, item.width)}
			}
			e.writeBytesAt(item.octet, raw)
			continue
		}
		value, err := s.valueFieldEncodeValue(field, msg, ctx)
		if err != nil {
			return nil, annotate(err, func(e *Error) {
				e.Field = string(field.Desc.Name())
				e.MessageTy = string(md.FullName())
			})
		}
		if err := validateScalarRange(field, value); err != nil {
			return nil, annotate(err, func(e *Error) { e.Field = string(field.Desc.Name()) })
		}
		e.writeBits(item.octet, item.msb, item.width, value)
	}
	e.ensureOctets(plan.octets)
	return append([]byte(nil), e.data[:plan.octets]...), nil
}

func (s *Schema) decodePlacementSegment(plan *placementSegmentWirePlan, md protoreflect.MessageDescriptor, msg protoreflect.Message, data []byte, ctx *evalContext) error {
	if plan == nil || plan.octets == 0 {
		return newError(ErrInvalidDescriptor, "placement segment has no compiled wire plan")
	}
	if len(data) < plan.octets {
		return &Error{Code: ErrTruncated, MessageTy: string(md.FullName()), Offset: len(data),
			Message: fmt.Sprintf("Placement segment needs %d octets but only %d are available", plan.octets, len(data))}
	}
	for _, item := range plan.fields {
		field := item.field
		if field.Condition != nil && field.Condition.Condition != nil {
			applies, satisfied, err := s.evaluateConditionForOperation(field, msg, ctx, true)
			if err != nil {
				return annotate(err, func(e *Error) {
					e.Field = string(field.Desc.Name())
					e.MessageTy = string(md.FullName())
				})
			}
			if applies && !satisfied {
				continue
			}
		}
		if item.bytes {
			start := item.octet - 1
			end := start + item.width/8
			if end > len(data) {
				return &Error{Code: ErrTruncated, Field: string(field.Desc.Name()), MessageTy: string(md.FullName()), Offset: start,
					Message: "Placement segment bytes field exceeds the segment boundary"}
			}
			msg.Set(field.Desc, protoreflect.ValueOfBytes(append([]byte(nil), data[start:end]...)))
			continue
		}
		value, err := readBits(data, item.octet, item.msb, item.width)
		if err != nil {
			return annotate(err, func(e *Error) {
				e.Field = string(field.Desc.Name())
				e.MessageTy = string(md.FullName())
			})
		}
		if err := s.setScalar(msg, field.Desc, value); err != nil {
			return annotate(err, func(e *Error) {
				e.Field = string(field.Desc.Name())
				e.MessageTy = string(md.FullName())
			})
		}
		if err := validateValueRange(field, value); err != nil {
			return annotate(err, func(e *Error) { e.Field = string(field.Desc.Name()) })
		}
	}
	return nil
}
