package nascodec

import (
	"fmt"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// fixedBytesLayoutShape validates and returns the contract-fixed layout shape
// of a byte-typed FIELD step. Only octet-aligned forms are implemented:
//
//   - bit_octet + bit_width: the bytes start at that absolute octet;
//   - bit_width only: the bytes occupy the next fixed-width slots at the
//     current sequential cursor.
//
// A width that is not a whole number of octets, or an absolute start that is
// not octet-aligned, has no defined Registry v5 byte-slice semantics in this
// engine and fails closed instead of being truncated or padded.
func fixedBytesLayoutShape(f *Field) (widthOctets, startOctet int, hasStart bool, err error) {
	if f == nil || f.Meta.BitWidth == nil {
		return 0, 0, false, &Error{Code: ErrUnsupportedRule, Offset: -1,
			Message: "byte field has no declared fixed bit width"}
	}
	width := int(*f.Meta.BitWidth)
	if width <= 0 || width%8 != 0 {
		return 0, 0, false, &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: -1,
			Message: fmt.Sprintf("byte field width %d bits is not octet-aligned", width)}
	}
	msb := 8
	if f.Meta.BitMSB != nil {
		msb = int(*f.Meta.BitMSB)
	}
	if msb != 8 {
		return 0, 0, false, &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: -1,
			Message: fmt.Sprintf("byte field starts at bit_msb %d, which is not octet-aligned", msb)}
	}
	if f.Meta.BitOctet == nil {
		return width / 8, 0, false, nil
	}
	start := int(*f.Meta.BitOctet)
	if start < 1 {
		return 0, 0, false, &Error{Code: ErrInvalidDescriptor, Field: string(f.Desc.Name()), Offset: -1,
			Message: fmt.Sprintf("byte field declares bit_octet %d", start)}
	}
	return width / 8, start, true, nil
}

// encodeLayoutFixedBytesField writes one byte-typed layout FIELD step whose
// bit width fixes the value size. The caller-provided bytes must already have
// exactly the declared octet count; the engine neither truncates nor zero-pads
// them.
func (s *Schema) encodeLayoutFixedBytesField(step LayoutStep, f *Field, md protoreflect.MessageDescriptor, msg protoreflect.Message, e *layoutEncoder, ctx *evalContext) error {
	n, start, hasStart, err := fixedBytesLayoutShape(f)
	if err != nil {
		return annotate(err, func(e *Error) {
			e.MessageTy = string(md.FullName())
			e.Field = step.Field
		})
	}
	if err := validateValueOctets(f, n); err != nil {
		return annotate(err, func(e *Error) {
			e.MessageTy = string(md.FullName())
			e.Field = step.Field
		})
	}
	if !fieldIsPresent(msg, f.Desc) {
		if f.Condition != nil {
			applies, satisfied, err := s.evaluateConditionForOperation(f, msg, ctx, false)
			if err != nil {
				return annotate(err, func(e *Error) {
					e.MessageTy = string(md.FullName())
					e.Field = step.Field
				})
			}
			if applies && !satisfied {
				return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
					Message: "conditional bytes layout field is absent but its FIELD step is not gated by a CONDITIONAL_BLOCK"}
			}
		}
		return &Error{Code: ErrMissingMandatory, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
			Message: "fixed-width bytes layout field is absent from the ProtoBuf message"}
	}
	raw := msg.Get(f.Desc).Bytes()
	if len(raw) != n {
		return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
			Message: fmt.Sprintf("bytes layout field carries %d octets, schema declares a fixed width of %d octets", len(raw), n)}
	}
	if err := validateValueOctets(f, len(raw)); err != nil {
		return annotate(err, func(e *Error) {
			e.MessageTy = string(md.FullName())
			e.Field = step.Field
		})
	}
	if err := s.validatePlainLengthSource(md, msg, step, len(raw)); err != nil {
		return err
	}
	if hasStart {
		e.writeBytesAt(start, raw)
	} else {
		e.appendBytes(raw)
	}
	e.captureLayoutField(step.Field, len(raw))
	return nil
}

// decodeLayoutFixedBytesField reads one byte-typed layout FIELD step whose bit
// width fixes the value size. It preserves exactly the declared octets and
// advances the element cursor to the end of the slice.
func (s *Schema) decodeLayoutFixedBytesField(step LayoutStep, f *Field, md protoreflect.MessageDescriptor, msg protoreflect.Message, d *layoutDecoder) error {
	n, start, hasStart, err := fixedBytesLayoutShape(f)
	if err != nil {
		return annotate(err, func(e *Error) {
			e.MessageTy = string(md.FullName())
			e.Field = step.Field
		})
	}
	if err := validateValueOctets(f, n); err != nil {
		return annotate(err, func(e *Error) {
			e.MessageTy = string(md.FullName())
			e.Field = step.Field
		})
	}
	if lengths, ok := d.consumeNamedLength(step.Field); ok {
		if lengths != n {
			return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("declared length %d differs from the fixed byte width %d", lengths, n)}
		}
	} else if step.LengthFromField != "" {
		declared, ok, err := s.layoutLengthFromField(md, msg, step.LengthFromField)
		if err != nil {
			return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
		}
		if !ok {
			return &Error{Code: ErrMissingMandatory, Field: step.LengthFromField, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "fixed-width bytes field length source has not been decoded"}
		}
		if declared != n {
			return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("declared length %d differs from the fixed byte width %d", declared, n)}
		}
	}
	var startOctet int
	if hasStart {
		startOctet = start + d.baseOctet
		endOctet := startOctet - 1 + n
		if endOctet > d.limit {
			return &Error{Code: ErrTruncated, Field: step.Field, Offset: startOctet - 1, MessageTy: string(md.FullName()),
				Message: "fixed-width bytes field exceeds the available element octets"}
		}
	} else {
		startOctet = d.cursor + 1
		if d.cursor+n > d.limit {
			return &Error{Code: ErrTruncated, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "fixed-width bytes field exceeds the available element octets"}
		}
	}
	raw := append([]byte(nil), d.data[startOctet-1:startOctet-1+n]...)
	msg.Set(f.Desc, protoreflect.ValueOfBytes(raw))
	endOctet := startOctet - 1 + n
	if endOctet > d.cursor {
		d.cursor = endOctet
	}
	if endOctet*8 > d.maxEnd*8 {
		d.maxEnd = endOctet
	}
	return nil
}
