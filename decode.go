package nascodec

import (
	"fmt"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

// DecodeOptions controls a NAS wire decode.
type DecodeOptions struct {
	// Context carries the caller-supplied decisions declared by
	// EXECUTABLE_WITH_CONTEXT rules. A rule that needs a key the caller did not
	// supply fails with ErrMissingContext; the engine never defaults it.
	Context map[string]bool
}

// Decoded is the result of a successful NAS wire decode. Message is a dynamic
// ProtoBuf message built from the DescriptorSet's message descriptor: no
// generated Go NAS struct is involved.
type Decoded struct {
	Schema               *Schema
	MessageType          *MessageType
	Message              proto.Message
	Wire                 []byte
	DescriptorSHA256     string
	SchemaVersion        string
	RulesRegistryVersion uint32
}

// Decode decodes one plain, unprotected 5GS NAS message. The message descriptor
// is resolved from the wire EPD and message type through the descriptor index;
// there is no message-type switch in the engine.
func (s *Schema) Decode(nas []byte, opts DecodeOptions) (*Decoded, error) {
	if len(nas) == 0 {
		return nil, &Error{Code: ErrTruncated, Offset: 0, Message: "empty NAS input"}
	}
	epd := uint32(nas[0])
	group, ok := s.epdGroups[epd]
	if !ok {
		return nil, &Error{Code: ErrUnknownEPD, Offset: 0,
			Message: fmt.Sprintf("extended protocol discriminator 0x%02X is not declared by the descriptor set", epd)}
	}
	if len(nas) <= group.selectorOffset {
		return nil, &Error{Code: ErrTruncated, Offset: len(nas), Message: "NAS header ended before the message type selector"}
	}
	mtCode := uint32(nas[group.selectorOffset])
	mt, ok := group.messages[mtCode]
	if !ok {
		return nil, &Error{Code: ErrUnknownMessageType, Offset: group.selectorOffset,
			Message: fmt.Sprintf("EPD 0x%02X message type 0x%02X is not declared by the descriptor set", epd, mtCode)}
	}

	ctx := &evalContext{
		schema:      s,
		messageType: mt,
		direction:   messageDirection(mt.Meta.Direction),
		context:     opts.Context,
	}
	r := newWireReader(nas)
	msg := dynamicpb.NewMessage(mt.Desc)
	// The root NAS message is the outermost scope. Nested IE values push
	// themselves while they are decoded, so a rule can resolve explicitly named
	// ancestor, current or direct-child message instances from the live path.
	ctx.pushScope(msg)
	defer ctx.popScope()

	// Mandatory header (V format). Field positions come from the derived bit
	// layout, so two half-octet fields may share one octet and the selector is
	// located after decoding the same metadata the encoder uses.
	if err := s.decodeHeader(mt, r, msg, ctx); err != nil {
		return nil, err
	}

	// Mandatory imperatives (LV/LV-E, no IEI). They follow the fixed header and
	// precede the optional IEI-bearing part.
	if err := s.decodeMandatoryPart(mt, msg, r, ctx); err != nil {
		return nil, err
	}

	seen := map[protoreflect.Name]bool{}
	for r.remaining() > 0 {
		offset := r.posOr0()
		b := nas[offset]
		f, alt := mt.findIE(b)
		if f == nil {
			return nil, &Error{Code: ErrUnknownIEI, Offset: offset,
				Message: fmt.Sprintf("IEI 0x%02X is not declared for %s", b, mt.Meta.Name)}
		}
		if alt != nil {
			return nil, &Error{Code: ErrUnsupportedRule, Offset: offset, RuleID: alt.ConditionRuleID, RuleKind: "alternate-iei",
				Message: "alternate IEI framing is declared but the alternate-iei rule is not implemented by this engine build"}
		}
		if !f.Desc.IsList() && seen[f.Desc.Name()] {
			return nil, &Error{Code: ErrDuplicateIE, Offset: offset, Field: string(f.Desc.Name()),
				Message: "information element occurs more than once and the schema declares it non-repeatable"}
		}
		if !f.Desc.IsList() {
			seen[f.Desc.Name()] = true
		}

		if f.Desc.Kind() != protoreflect.MessageKind {
			return nil, &Error{Code: ErrUnsupportedFormat, Offset: offset, Field: string(f.Desc.Name()),
				Message: "a NAS information element occurrence must be a message-typed field"}
		}
		if err := s.checkIEExecutable(f.Desc.Message()); err != nil {
			return nil, annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()) })
		}
		value, err := s.readIEFraming(f, r, offset)
		if err != nil {
			return nil, err
		}
		if err := validateValueOctets(f, len(value)); err != nil {
			return nil, err
		}
		if f.Desc.IsList() {
			ieMsg := dynamicpb.NewMessage(f.Desc.Message())
			if err := s.decodeMessageValue(f.Desc.Message(), ieMsg, value, ctx); err != nil {
				return nil, annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()) })
			}
			msg.Mutable(f.Desc).List().Append(protoreflect.ValueOfMessage(ieMsg))
			continue
		}
		ieMsg := msg.Mutable(f.Desc).Message()
		if err := s.decodeMessageValue(f.Desc.Message(), ieMsg, value, ctx); err != nil {
			return nil, annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()) })
		}
	}

	// Presence conditions and REPEATED_REQUIRED are validated after the whole
	// message exists, so a condition may read a sibling or ancestor field that
	// appears later in the wire order. The same walk validates Encode.
	if err := s.validateMessageConditions(mt, msg, ctx, true); err != nil {
		return nil, err
	}

	return &Decoded{
		Schema:               s,
		MessageType:          mt,
		Message:              msg,
		Wire:                 append([]byte(nil), nas...),
		DescriptorSHA256:     s.sha256,
		SchemaVersion:        s.schemaVersion,
		RulesRegistryVersion: s.registryVersion,
	}, nil
}

// decodeHeader decodes the fixed mandatory V header through the derived bit
// layout. Header fields can share octets (for example a security-header half
// and a spare half), so reading is bit-coordinate based, not whole-octet based.
func (s *Schema) decodeHeader(mt *MessageType, r *wireReader, msg protoreflect.Message, ctx *evalContext) error {
	header, err := r.readBytes(mt.fixedHeaderOctets)
	if err != nil {
		return err
	}
	if err := s.decodeFixedFields(mt, mt.headerLayout, header, msg, ctx); err != nil {
		return err
	}
	if mt.Selector != nil {
		got := uint64(fieldNumeric(msg, mt.Selector.Desc))
		if uint32(got) != mt.Meta.MessageTypeCode {
			return &Error{Code: ErrHeaderMismatch, Offset: mt.SelectorOffset, Field: string(mt.Selector.Desc.Name()),
				Message: fmt.Sprintf("header message type 0x%02X does not match descriptor metadata 0x%02X", got, mt.Meta.MessageTypeCode)}
		}
	}
	for _, layout := range mt.headerLayout {
		f := layout.field
		if f == mt.Selector || f.Desc.Kind() != protoreflect.EnumKind || f.Desc.Enum() == nil {
			continue
		}
		if f.Desc.Enum().Values().ByNumber(protoreflect.EnumNumber(mt.Meta.ExtendedProtocolDiscriminator)) == nil {
			continue
		}
		got := uint64(fieldNumeric(msg, f.Desc))
		if uint32(got) != mt.Meta.ExtendedProtocolDiscriminator {
			return &Error{Code: ErrHeaderMismatch, Offset: layout.bitOffset / 8, Field: string(f.Desc.Name()),
				Message: fmt.Sprintf("extended protocol discriminator 0x%02X does not match descriptor metadata 0x%02X", got, mt.Meta.ExtendedProtocolDiscriminator)}
		}
	}
	return nil
}

// decodeFixedFields decodes a fixed V block through its derived bit layout.
func (s *Schema) decodeFixedFields(mt *MessageType, layouts []headerFieldLayout, data []byte, msg protoreflect.Message, ctx *evalContext) error {
	for _, layout := range layouts {
		f := layout.field
		if layout.variable {
			return &Error{Code: ErrUnsupportedFormat, MessageTy: string(mt.Desc.FullName()),
				Field: string(f.Desc.Name()), Offset: -1,
				Message: "a variable-width mandatory V field is only valid for a non-dispatchable outer message"}
		}
		fd := f.Desc
		if f.Delegation != nil {
			if err := s.checkRuleExecutable(f.Delegation); err != nil {
				return annotate(err, func(e *Error) { e.Field = string(fd.Name()) })
			}
		}
		switch fd.Kind() {
		case protoreflect.BytesKind:
			if layout.bitOffset%8 != 0 || layout.bitWidth%8 != 0 {
				return &Error{Code: ErrUnsupportedFormat, MessageTy: string(mt.Desc.FullName()),
					Field: string(fd.Name()), Offset: layout.bitOffset / 8,
					Message: "a byte-typed fixed V field must be octet-aligned"}
			}
			start := layout.bitOffset / 8
			n := layout.bitWidth / 8
			value := append([]byte(nil), data[start:start+n]...)
			if err := validateValueOctets(f, len(value)); err != nil {
				return annotate(err, func(e *Error) { e.MessageTy = string(mt.Desc.FullName()) })
			}
			msg.Set(fd, protoreflect.ValueOfBytes(value))
		case protoreflect.MessageKind:
			value, err := fixedValueBytes(data, layout)
			if err != nil {
				return annotate(err, func(e *Error) { e.MessageTy = string(mt.Desc.FullName()) })
			}
			if err := validateValueOctets(f, len(value)); err != nil {
				return annotate(err, func(e *Error) { e.MessageTy = string(mt.Desc.FullName()) })
			}
			if err := s.checkIEExecutable(fd.Message()); err != nil {
				return annotate(err, func(e *Error) {
					e.MessageTy = string(mt.Desc.FullName())
					e.Field = string(fd.Name())
				})
			}
			ieMsg := msg.Mutable(fd).Message()
			if err := s.decodeMessageValue(fd.Message(), ieMsg, value, ctx); err != nil {
				return annotate(err, func(e *Error) {
					e.MessageTy = string(mt.Desc.FullName())
					e.Field = string(fd.Name())
				})
			}
		default:
			v, err := readBitsAt(data, layout.bitOffset, layout.bitWidth)
			if err != nil {
				return annotate(err, func(e *Error) { e.MessageTy = string(mt.Desc.FullName()) })
			}
			if err := s.setScalar(msg, fd, v); err != nil {
				return err
			}
			if err := validateValueRange(f, v); err != nil {
				return annotate(err, func(e *Error) { e.MessageTy = string(mt.Desc.FullName()) })
			}
		}
	}
	return nil
}

// fixedValueBytes extracts a fixed bit field right-aligned into its minimal
// big-endian byte representation. A half-octet message value is represented by
// the low bits of one octet, which is how the value-structure descriptors
// declare their bit coordinates.
func fixedValueBytes(data []byte, layout headerFieldLayout) ([]byte, error) {
	if layout.bitWidth <= 0 || layout.bitWidth > 64 {
		return nil, &Error{Code: ErrUnsupportedFormat, Offset: layout.bitOffset / 8,
			Message: fmt.Sprintf("message-typed fixed field width %d is not supported", layout.bitWidth)}
	}
	v, err := readBitsAt(data, layout.bitOffset, layout.bitWidth)
	if err != nil {
		return nil, err
	}
	n := (layout.bitWidth + 7) / 8
	out := make([]byte, n)
	for i := n - 1; i >= 0; i-- {
		out[i] = byte(v)
		v >>= 8
	}
	return out, nil
}

// readMandatoryValue reads the LV or LV-E framing of one mandatory non-IEI
// field and returns its value part.
func readMandatoryValue(f *Field, r *wireReader) ([]byte, error) {
	var n int
	switch f.Meta.Format {
	case ieFormatLV:
		b, err := r.readOctet()
		if err != nil {
			return nil, err
		}
		n = int(b)
	case ieFormatLVE:
		v, err := r.readUint(2)
		if err != nil {
			return nil, err
		}
		n = int(v)
	default:
		return nil, &Error{Code: ErrUnsupportedFormat, Field: string(f.Desc.Name()), Offset: r.pos,
			Message: fmt.Sprintf("mandatory non-IEI field has unsupported format %d", f.Meta.Format)}
	}
	return r.readBytes(n)
}

// decodeMandatoryPart decodes the mandatory imperative part of a message,
// i.e. mandatory fields after the selector. Its leading V-format fields are
// decoded through the derived fixed layout; the following LV/LV-E fields are
// length-framed and use the same value interpreter as an IE value.
func (s *Schema) decodeMandatoryPart(mt *MessageType, msg protoreflect.Message, r *wireReader, ctx *evalContext) error {
	if mt.fixedMandatoryVOctets > 0 {
		fixed, err := r.readBytes(mt.fixedMandatoryVOctets)
		if err != nil {
			return err
		}
		if err := s.decodeFixedFields(mt, mt.mandatoryLayout, fixed, msg, ctx); err != nil {
			return err
		}
	}
	for _, f := range mt.Mandatory {
		if f.Meta.Format == ieFormatV {
			continue
		}
		offset := r.posOr0()
		value, err := readMandatoryValue(f, r)
		if err != nil {
			return annotate(err, func(e *Error) {
				e.MessageTy = string(mt.Desc.FullName())
				e.Field = string(f.Desc.Name())
			})
		}
		if err := validateValueOctets(f, len(value)); err != nil {
			return annotate(err, func(e *Error) { e.MessageTy = string(mt.Desc.FullName()) })
		}
		if f.Delegation != nil {
			if err := s.checkRuleExecutable(f.Delegation); err != nil {
				return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()) })
			}
		}
		fd := f.Desc
		if fd.IsList() {
			return &Error{Code: ErrUnsupportedFormat, MessageTy: string(mt.Desc.FullName()), Field: string(fd.Name()), Offset: offset,
				Message: "repeated mandatory non-IEI fields are not implemented"}
		}
		switch fd.Kind() {
		case protoreflect.MessageKind:
			if err := s.checkIEExecutable(fd.Message()); err != nil {
				return annotate(err, func(e *Error) { e.Field = string(fd.Name()) })
			}
			ieMsg := msg.Mutable(fd).Message()
			if err := s.decodeMessageValue(fd.Message(), ieMsg, value, ctx); err != nil {
				return annotate(err, func(e *Error) {
					e.MessageTy = string(mt.Desc.FullName())
					e.Field = string(fd.Name())
				})
			}
		case protoreflect.BytesKind:
			msg.Set(fd, protoreflect.ValueOfBytes(append([]byte(nil), value...)))
		case protoreflect.StringKind:
			msg.Set(fd, protoreflect.ValueOfString(string(value)))
		default:
			if len(value) == 0 || len(value) > 8 {
				return &Error{Code: ErrInvalidLength, MessageTy: string(mt.Desc.FullName()), Field: string(fd.Name()), Offset: offset,
					Message: fmt.Sprintf("mandatory non-IEI scalar value is %d octets, must be 1..8", len(value))}
			}
			var v uint64
			for _, b := range value {
				v = v<<8 | uint64(b)
			}
			if err := s.setScalar(msg, fd, v); err != nil {
				return err
			}
			if err := validateValueRange(f, v); err != nil {
				return annotate(err, func(e *Error) { e.Field = string(fd.Name()) })
			}
		}
	}
	return nil
}

// findIE resolves a leading IEI octet to a declared optional/conditional field.
// An 8-bit IEI match takes precedence over a 4-bit (type 1) match.
func (mt *MessageType) findIE(b byte) (*Field, *AlternateIEI) {
	for _, f := range mt.ieFields {
		width := 8
		if f.Meta.IEIWidthBits != nil {
			width = int(*f.Meta.IEIWidthBits)
		}
		if width == 8 && f.Meta.IEI != nil && byte(*f.Meta.IEI) == b {
			return f, nil
		}
	}
	for _, f := range mt.ieFields {
		width := 8
		if f.Meta.IEIWidthBits != nil {
			width = int(*f.Meta.IEIWidthBits)
		}
		if width != 4 || f.Meta.IEI == nil {
			continue
		}
		if byte(*f.Meta.IEI) == b>>4 && f.Meta.Format == ieFormatTV && f.Meta.Category == 1 {
			return f, nil
		}
	}
	for _, f := range mt.ieFields {
		for i := range f.Meta.AlternateIEIs {
			alt := f.Meta.AlternateIEIs[i]
			width := int(alt.IEIWidthBits)
			if width == 0 {
				width = 8
			}
			match := (width == 8 && byte(alt.IEI) == b) || (width == 4 && byte(alt.IEI) == b>>4)
			if match {
				return f, &f.Meta.AlternateIEIs[i]
			}
		}
	}
	return nil, nil
}

// readIEFraming consumes the IEI/LI framing of one occurrence and returns the
// value part octets.
func (s *Schema) readIEFraming(f *Field, r *wireReader, offset int) ([]byte, error) {
	switch f.Meta.Format {
	case ieFormatT:
		// Type only: the occurrence consumes its IEI and carries no value part.
		// IEI widths other than eight bits are rejected by the Loader because a
		// type-1 occurrence shares its only octet with a value.
		if _, err := r.readOctet(); err != nil {
			return nil, err
		}
		return nil, nil
	case ieFormatTV:
		width := 8
		if f.Meta.IEIWidthBits != nil {
			width = int(*f.Meta.IEIWidthBits)
		}
		if width == 4 {
			// Type 1 IE: the IEI occupies the high half octet and the value the
			// low half octet.
			b, err := r.readOctet()
			if err != nil {
				return nil, err
			}
			return []byte{b & 0x0F}, nil
		}
		if _, err := r.readOctet(); err != nil {
			return nil, err
		}
		n, err := fixedTVOctets(f)
		if err != nil {
			return nil, err
		}
		return r.readBytes(n)
	case ieFormatTLV:
		if _, err := r.readOctet(); err != nil {
			return nil, err
		}
		l, err := r.readOctet()
		if err != nil {
			return nil, err
		}
		return r.readBytes(int(l))
	case ieFormatTLVE:
		if _, err := r.readOctet(); err != nil {
			return nil, err
		}
		l, err := r.readUint(2)
		if err != nil {
			return nil, err
		}
		return r.readBytes(int(l))
	default:
		return nil, &Error{Code: ErrUnsupportedFormat, Offset: offset, Field: string(f.Desc.Name()),
			Message: fmt.Sprintf("IE format %d is not implemented by this engine build", f.Meta.Format)}
	}
}

func fixedTVOctets(f *Field) (int, error) {
	if f.Meta.ValueMinOctets == nil {
		return 0, &Error{Code: ErrInvalidDescriptor, Field: string(f.Desc.Name()), Offset: -1,
			Message: "TV information element declares no value octet count"}
	}
	n := int(*f.Meta.ValueMinOctets)
	if f.Meta.ValueMaxOctets != nil && int(*f.Meta.ValueMaxOctets) != n {
		return 0, &Error{Code: ErrUnsupportedFormat, Field: string(f.Desc.Name()), Offset: -1,
			Message: "TV information element with variable value length is not implemented"}
	}
	return n, nil
}

func validateValueOctets(f *Field, n int) error {
	if f.Meta.ValueMinOctets != nil && n < int(*f.Meta.ValueMinOctets) {
		return &Error{Code: ErrInvalidLength, Field: string(f.Desc.Name()), Offset: -1,
			Message: fmt.Sprintf("value part is %d octets, minimum is %d", n, *f.Meta.ValueMinOctets)}
	}
	if f.Meta.ValueMaxOctets != nil && n > int(*f.Meta.ValueMaxOctets) {
		return &Error{Code: ErrInvalidLength, Field: string(f.Desc.Name()), Offset: -1,
			Message: fmt.Sprintf("value part is %d octets, maximum is %d", n, *f.Meta.ValueMaxOctets)}
	}
	return nil
}

// decodeMessageValue decodes one IE value part / message value part.
func (s *Schema) decodeMessageValue(md protoreflect.MessageDescriptor, msg protoreflect.Message, data []byte, ctx *evalContext) error {
	if err := s.checkIEExecutable(md); err != nil {
		return err
	}
	layoutRuleID := ""
	if wm, ok := s.wireMeta[md.FullName()]; ok {
		layoutRuleID = wm.LayoutRuleID
	}
	if layoutRuleID == "" {
		if im, ok := s.ieMeta[md.FullName()]; ok {
			layoutRuleID = im.ValueLayoutRuleID
		}
	}
	if layoutRuleID != "" {
		rule, ok := s.rules[layoutRuleID]
		if !ok {
			return newError(ErrInvalidDescriptor, "layout rule %q is referenced but not registered", layoutRuleID)
		}
		consumed, err := s.decodeLayout(rule, md, msg, data, ctx)
		if err != nil {
			return err
		}
		if consumed != len(data) {
			return &Error{Code: ErrTrailingOctets, Offset: consumed, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("%d value octets remain after the value layout ended", len(data)-consumed)}
		}
		return nil
	}
	return s.decodeValueFields(md, msg, data, ctx)
}

// valueDecoder tracks the octet position and the furthest consumed bit of a value
// part decode.
type valueDecoder struct {
	data   []byte
	cursor int
	endBit int
}

func (d *valueDecoder) noteBitEnd(end int) {
	if end > d.endBit {
		d.endBit = end
	}
}

// decodeValueFields decodes a value part whose structure is driven by the field
// plan (bit coordinates, repeated list + element layout, delegated bytes).
func (s *Schema) decodeValueFields(md protoreflect.MessageDescriptor, msg protoreflect.Message, data []byte, ctx *evalContext) error {
	ctx.pushScope(msg)
	defer ctx.popScope()
	plan, err := s.fieldPlan(md)
	if err != nil {
		return err
	}
	dec := &valueDecoder{data: data}
	totalBits := bitCapacity(len(data))
	for _, f := range plan {
		if f.Meta.DecoderOnly {
			continue
		}
		fd := f.Desc
		if fd.IsList() {
			if f.ElementLayout == nil || f.ElementLayout.ElementLayout == nil {
				return &Error{Code: ErrUnsupportedRule, Offset: dec.cursor, MessageTy: string(md.FullName()), Field: string(fd.Name()),
					Message: "repeated field without a declared element-layout rule is not supported"}
			}
			count := -1
			if f.Meta.CountSourceField != "" {
				cfd := md.Fields().ByName(protoreflect.Name(f.Meta.CountSourceField))
				if cfd == nil {
					return newError(ErrInvalidDescriptor, "count source field %q does not exist in %s", f.Meta.CountSourceField, md.FullName())
				}
				if !fieldIsPresent(msg, cfd) {
					return &Error{Code: ErrMissingMandatory, Offset: dec.cursor, MessageTy: string(md.FullName()),
						Field: string(cfd.Name()), Message: "repeated list count field is missing"}
				}
				count = int(fieldNumeric(msg, cfd))
				if count < 0 || count > maxDecodedRepeatedElements {
					return &Error{Code: ErrInvalidLength, Offset: dec.cursor, MessageTy: string(md.FullName()),
						Field: string(cfd.Name()), Message: fmt.Sprintf("count field carries %d elements, above the %d element safety limit", count, maxDecodedRepeatedElements)}
				}
				if err := validateCountBounds(f.Count, count); err != nil {
					return annotate(err, func(e *Error) { e.Field = string(cfd.Name()) })
				}
			}
			list := msg.Mutable(fd).List()
			for {
				if count >= 0 && list.Len() >= count {
					break
				}
				if dec.cursor >= len(data) && count < 0 {
					break
				}
				elem := dynamicpb.NewMessage(fd.Message())
				consumed, err := s.decodeLayout(f.ElementLayout, fd.Message(), elem, data[dec.cursor:], ctx)
				if err != nil {
					return err
				}
				if consumed < 0 || (consumed == 0 && count < 0) {
					return &Error{Code: ErrInvalidLength, Offset: dec.cursor, MessageTy: string(md.FullName()),
						Field: string(fd.Name()), Message: "element layout consumed no octets"}
				}
				list.Append(protoreflect.ValueOfMessage(elem))
				dec.cursor += consumed
			}
			if count >= 0 {
				if list.Len() != count {
					return &Error{Code: ErrInvalidLength, Offset: dec.cursor, MessageTy: string(md.FullName()),
						Field: string(fd.Name()), Message: "decoded element count differs from the encoded count field"}
				}
				if f.Count != nil {
					derived, err := s.deriveCount(f.Count, msg)
					if err != nil {
						return err
					}
					if derived != count {
						return &Error{Code: ErrInvalidLength, Offset: dec.cursor, MessageTy: string(md.FullName()), RuleID: f.Count.ID,
							Field: string(fd.Name()), Message: fmt.Sprintf("count rule derives %d but the count field encodes %d", derived, count)}
					}
				}
			}
			dec.noteBitEnd(dec.cursor * 8)
			continue
		}
		if fd.Kind() == protoreflect.MessageKind {
			return &Error{Code: ErrUnsupportedRule, Offset: dec.cursor, MessageTy: string(md.FullName()), Field: string(fd.Name()),
				Message: "non-repeated message-typed value field is not implemented outside an element layout"}
		}
		if f.Meta.BitOctet == nil || f.Meta.BitWidth == nil {
			if fd.Kind() == protoreflect.BytesKind {
				// Delegated enclosing-remaining bytes: the value part remainder
				// is preserved as typed octets.
				if err := s.checkRuleExecutable(f.Delegation); err != nil {
					return annotate(err, func(e *Error) { e.Field = string(fd.Name()) })
				}
				msg.Set(fd, protoreflect.ValueOfBytes(append([]byte(nil), data[dec.cursor:]...)))
				dec.cursor = len(data)
				dec.noteBitEnd(totalBits)
				continue
			}
			return &Error{Code: ErrUnsupportedRule, Offset: dec.cursor, MessageTy: string(md.FullName()), Field: string(fd.Name()),
				Message: "value field has no bit coordinates and no supported generic fallback"}
		}
		octet := int(*f.Meta.BitOctet)
		msb := 8
		if f.Meta.BitMSB != nil {
			msb = int(*f.Meta.BitMSB)
		}
		width := int(*f.Meta.BitWidth)
		startBit := bitOffset(octet, msb)
		if startBit >= totalBits {
			if f.Meta.Presence == presenceMandatory {
				return &Error{Code: ErrMissingMandatory, Offset: dec.cursor, MessageTy: string(md.FullName()), Field: string(fd.Name()),
					Message: "mandatory value field starts beyond the available value octets"}
			}
			continue
		}
		if fd.Kind() == protoreflect.BytesKind {
			available := totalBits - startBit
			n := width
			if n > available {
				n = available
			}
			if n%8 != 0 {
				return &Error{Code: ErrInvalidLength, Offset: startBit / 8, MessageTy: string(md.FullName()), Field: string(fd.Name()),
					Message: "byte field is not octet-aligned within the available value octets"}
			}
			raw := make([]byte, n/8)
			for i := range raw {
				v, err := readBits(data, octet+i, 8, 8)
				if err != nil {
					return err
				}
				raw[i] = byte(v)
			}
			msg.Set(fd, protoreflect.ValueOfBytes(raw))
			dec.noteBitEnd(startBit + n)
			continue
		}
		v, err := readBits(data, octet, msb, width)
		if err != nil {
			return annotate(err, func(e *Error) { e.Field = string(fd.Name()) })
		}
		if err := s.setScalar(msg, fd, v); err != nil {
			return err
		}
		if err := validateValueRange(f, v); err != nil {
			return annotate(err, func(e *Error) { e.Field = string(fd.Name()) })
		}
		dec.noteBitEnd(startBit + width)
		if tag := (startBit + width + 7) / 8; tag > dec.cursor {
			dec.cursor = tag
		}
	}

	if err := s.validateFixedRegions(md, data, &dec.endBit); err != nil {
		return err
	}
	if dec.endBit < totalBits {
		return &Error{Code: ErrTrailingOctets, Offset: dec.endBit / 8, MessageTy: string(md.FullName()),
			Message: fmt.Sprintf("%d trailing bits are not declared by the value structure", totalBits-dec.endBit)}
	}
	return nil
}

func validateValueRange(f *Field, v uint64) error {
	if f.Meta.ValueMin != nil && v < *f.Meta.ValueMin {
		return &Error{Code: ErrValueRange, Field: string(f.Desc.Name()), Offset: -1,
			Message: fmt.Sprintf("value %d is below the declared minimum %d", v, *f.Meta.ValueMin)}
	}
	if f.Meta.ValueMax != nil && v > *f.Meta.ValueMax {
		return &Error{Code: ErrValueRange, Field: string(f.Desc.Name()), Offset: -1,
			Message: fmt.Sprintf("value %d is above the declared maximum %d", v, *f.Meta.ValueMax)}
	}
	return nil
}

func validateCountBounds(rule *Rule, count int) error {
	if rule == nil || rule.Count == nil {
		return nil
	}
	if count < int(rule.Count.MinCount) {
		return &Error{Code: ErrValueRange, RuleID: rule.ID, Offset: -1,
			Message: fmt.Sprintf("count %d is below the rule minimum %d", count, rule.Count.MinCount)}
	}
	if rule.Count.MaxCount != 0 && count > int(rule.Count.MaxCount) {
		return &Error{Code: ErrValueRange, RuleID: rule.ID, Offset: -1,
			Message: fmt.Sprintf("count %d is above the rule maximum %d", count, rule.Count.MaxCount)}
	}
	return nil
}

// validateFixedRegions validates every declared spare/fixed bit region that lies
// inside the present value octets and advances endBit over them.
func (s *Schema) validateFixedRegions(md protoreflect.MessageDescriptor, data []byte, endBit *int) error {
	wm, ok := s.wireMeta[md.FullName()]
	if !ok {
		return nil
	}
	total := bitCapacity(len(data))
	for _, region := range wm.FixedBitRegions {
		start := bitOffset(int(region.BitOctet), int(region.BitMSB))
		if start >= total {
			// The region belongs to trailing octets that this value does not
			// carry; the schema expresses them as optional extension octets.
			continue
		}
		if start+int(region.BitWidth) > total {
			return &Error{Code: ErrTruncated, Offset: start / 8, MessageTy: string(md.FullName()),
				Message: "fixed bit region extends beyond the value octets"}
		}
		v, err := readBits(data, int(region.BitOctet), int(region.BitMSB), int(region.BitWidth))
		if err != nil {
			return err
		}
		if v != region.Value {
			return &Error{Code: ErrFixedBits, Offset: start / 8, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("spare/reserved bit region carries %d, schema requires %d", v, region.Value)}
		}
		if endBit != nil {
			end := start + int(region.BitWidth)
			if end > *endBit {
				*endBit = end
			}
		}
	}
	return nil
}

// setScalar writes an unsigned wire integer into a scalar field, preserving enum
// numeric values.
func (s *Schema) setScalar(msg protoreflect.Message, fd protoreflect.FieldDescriptor, v uint64) error {
	switch fd.Kind() {
	case protoreflect.BoolKind:
		msg.Set(fd, protoreflect.ValueOfBool(v != 0))
	case protoreflect.EnumKind:
		msg.Set(fd, protoreflect.ValueOfEnum(protoreflect.EnumNumber(v)))
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		msg.Set(fd, protoreflect.ValueOfUint32(uint32(v)))
	case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		msg.Set(fd, protoreflect.ValueOfUint64(v))
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		msg.Set(fd, protoreflect.ValueOfInt32(int32(v)))
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		msg.Set(fd, protoreflect.ValueOfInt64(int64(v)))
	default:
		return &Error{Code: ErrUnsupportedFormat, Field: string(fd.Name()), Offset: -1,
			Message: fmt.Sprintf("scalar kind %s is not implemented", fd.Kind())}
	}
	return nil
}

// decodeLayout interprets one element layout program against one message.
func (s *Schema) decodeLayout(rule *Rule, md protoreflect.MessageDescriptor, msg protoreflect.Message, data []byte, ctx *evalContext) (int, error) {
	ctx.pushScope(msg)
	defer ctx.popScope()
	if ctx.layoutDepth >= maxLayoutRecursionDepth {
		return 0, &Error{Code: ErrUnsupportedRule, Offset: -1, MessageTy: string(md.FullName()),
			Message: fmt.Sprintf("nested element layout depth exceeds the supported limit of %d", maxLayoutRecursionDepth)}
	}
	ctx.layoutDepth++
	defer func() { ctx.layoutDepth-- }()
	if rule == nil || rule.ElementLayout == nil {
		return 0, &Error{Code: ErrInvalidDescriptor, Offset: -1, Message: "element layout rule has no payload"}
	}
	if err := s.checkRuleExecutable(rule); err != nil {
		return 0, err
	}
	if rule.ElementLayout.ElementMessage != "" && rule.ElementLayout.ElementMessage != string(md.FullName()) {
		return 0, &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, Offset: -1,
			Message: "element layout declares a different element message"}
	}
	d := &layoutDecoder{data: data}
	if err := s.decodeLayoutSteps(rule.ElementLayout.Steps, md, msg, d, ctx, true); err != nil {
		return 0, err
	}
	consumed := d.consumed()
	if consumed > len(data) {
		return 0, &Error{Code: ErrTruncated, Offset: len(data), MessageTy: string(md.FullName()),
			Message: "element layout reads beyond the available octets"}
	}
	end := consumed * 8
	if err := s.validateFixedRegions(md, data[:consumed], &end); err != nil {
		return 0, err
	}
	if end > consumed*8 {
		return 0, &Error{Code: ErrInvalidLength, Offset: consumed, MessageTy: string(md.FullName()),
			Message: "fixed bit region extends beyond the decoded element"}
	}
	return consumed, nil
}

type layoutDecoder struct {
	data               []byte
	cursor             int
	maxEnd             int
	pendingLength      *int
	pendingLengthRule  string
	pendingLengthField string
}

// layoutStepsEndAfter reports whether only END steps follow index i. It is used
// by the generic bytes field step, which can take the remaining element octets
// only when it is the terminal value of the layout.
func layoutStepsEndAfter(steps []LayoutStep, i int) bool {
	for j := i + 1; j < len(steps); j++ {
		if steps[j].Kind != layoutStepEnd {
			return false
		}
	}
	return true
}

// validatePendingLayoutLength validates a length measured by the preceding
// LENGTH_FIELD step against its declared LENGTH_DERIVATION rule.
func (s *Schema) validatePendingLayoutLength(d *layoutDecoder, msg protoreflect.Message, measured int) error {
	if d == nil || d.pendingLengthRule == "" {
		return nil
	}
	rule, ok := s.rules[d.pendingLengthRule]
	if !ok {
		return newError(ErrInvalidDescriptor, "length derivation rule %q is referenced but not registered", d.pendingLengthRule)
	}
	if err := s.checkRuleExecutable(rule); err != nil {
		return err
	}
	return s.validateDerivedLength(rule, msg, measured)
}

func (d *layoutDecoder) consumed() int {
	if d.cursor > d.maxEnd {
		return d.cursor
	}
	return d.maxEnd
}

func (s *Schema) decodeLayoutSteps(steps []LayoutStep, md protoreflect.MessageDescriptor, msg protoreflect.Message, d *layoutDecoder, ctx *evalContext, tail bool) error {
	for i, step := range steps {
		switch step.Kind {
		case layoutStepEnd:
			return nil

		case layoutStepField:
			f, ok := s.fieldByNameOf(md, protoreflect.Name(step.Field))
			if !ok {
				return &Error{Code: ErrInvalidDescriptor, Offset: d.cursor, MessageTy: string(md.FullName()),
					Message: "layout step references an unknown field " + step.Field}
			}
			if f.Desc.IsList() {
				if err := s.decodeLayoutRepeatedField(step, f, md, msg, d, ctx, tail && layoutSequenceEndsAtStep(steps, i)); err != nil {
					return err
				}
				continue
			}
			if f.Desc.Kind() == protoreflect.MessageKind {
				if err := s.decodeLayoutMessageField(step, f, md, msg, d, ctx, tail && layoutSequenceEndsAtStep(steps, i)); err != nil {
					return err
				}
				continue
			}
			if f.Desc.Kind() == protoreflect.BytesKind && f.Meta.BitWidth != nil {
				if err := s.decodeLayoutFixedBytesField(step, f, md, msg, d); err != nil {
					return err
				}
				continue
			}
			if f.Desc.Kind() == protoreflect.BytesKind && f.Meta.BitOctet != nil && f.Meta.BitWidth == nil {
				return &Error{Code: ErrInvalidDescriptor, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
					Message: "bytes field declares bit_octet without bit_width"}
			}
			if f.Meta.BitOctet == nil || f.Meta.BitWidth == nil {
				if f.Desc.Kind() == protoreflect.BytesKind {
					if d.pendingLength != nil {
						if step.LengthFromField != "" && step.LengthFromField != d.pendingLengthField {
							return &Error{Code: ErrUnsupportedRule, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
								Message: "pending length field is not the declared length source for this bytes field"}
						}
						n := *d.pendingLength
						if d.cursor+n > len(d.data) {
							return &Error{Code: ErrInvalidLength, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
								Message: fmt.Sprintf("declared length %d exceeds the available %d octets", n, len(d.data)-d.cursor)}
						}
						raw := append([]byte(nil), d.data[d.cursor:d.cursor+n]...)
						msg.Set(f.Desc, protoreflect.ValueOfBytes(raw))
						d.cursor += n
						if err := s.validatePendingLayoutLength(d, msg, n); err != nil {
							return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
						}
						d.pendingLength = nil
						d.pendingLengthRule = ""
						d.pendingLengthField = ""
						if end := d.cursor * 8; end > d.maxEnd*8 {
							d.maxEnd = d.cursor
						}
						continue
					}
					if !layoutStepsEndAfter(steps, i) {
						return &Error{Code: ErrUnsupportedRule, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
							Message: "unframed bytes field step is only supported as the final element value"}
					}
					raw := append([]byte(nil), d.data[d.cursor:]...)
					msg.Set(f.Desc, protoreflect.ValueOfBytes(raw))
					d.cursor = len(d.data)
					if end := d.cursor * 8; end > d.maxEnd*8 {
						d.maxEnd = d.cursor
					}
					continue
				}
				return &Error{Code: ErrUnsupportedRule, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
					Message: "layout field step without bit coordinates is not implemented"}
			}
			octet := int(*f.Meta.BitOctet)
			msb := 8
			if f.Meta.BitMSB != nil {
				msb = int(*f.Meta.BitMSB)
			}
			width := int(*f.Meta.BitWidth)
			start := bitOffset(octet, msb)
			if start+width > bitCapacity(len(d.data)) {
				return &Error{Code: ErrTruncated, Offset: start / 8, MessageTy: string(md.FullName()), Field: step.Field,
					Message: "element field exceeds the available octets"}
			}
			v, err := readBits(d.data, octet, msb, width)
			if err != nil {
				return err
			}
			if err := s.setScalar(msg, f.Desc, v); err != nil {
				return err
			}
			if err := validateValueRange(f, v); err != nil {
				return annotate(err, func(e *Error) { e.Field = step.Field })
			}
			if end := (start + width + 7) / 8; end > d.cursor {
				d.cursor = end
			}
			if end := start + width; end > d.maxEnd*8 {
				d.maxEnd = (end + 7) / 8
			}

		case layoutStepLengthField:
			f, ok := s.fieldByNameOf(md, protoreflect.Name(step.Field))
			if !ok {
				return &Error{Code: ErrInvalidDescriptor, Offset: d.cursor, MessageTy: string(md.FullName()),
					Message: "length field step references an unknown field " + step.Field}
			}
			var deriv *Rule
			if step.LengthDerivationRuleID != "" {
				r, ok := s.rules[step.LengthDerivationRuleID]
				if !ok {
					return newError(ErrInvalidDescriptor, "length derivation rule %q is referenced but not registered", step.LengthDerivationRuleID)
				}
				if r.Kind != ruleKindLengthDerivation {
					return newError(ErrInvalidDescriptor, "rule %q is registered as %s but referenced as length derivation", r.ID, describeRuleKind(r.Kind))
				}
				if err := s.checkRuleExecutable(r); err != nil {
					return err
				}
				deriv = r
			}
			width32, _, err := s.lengthWidthForLayoutField(f, deriv, msg, ctx, step.LengthWidth)
			if err != nil {
				return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
			}
			if width32 == lengthIndicatorNone {
				return &Error{Code: ErrUnsupportedRule, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
					Message: "length-width NONE (a value sharing the discriminator octet) is not implemented by this engine build"}
			}
			if width32 != 1 && width32 != 2 {
				return &Error{Code: ErrUnsupportedRule, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
					Message: "length field width other than one or two octets is not implemented"}
			}
			width := int(width32)
			if d.cursor+width > len(d.data) {
				return &Error{Code: ErrTruncated, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
					Message: "length field exceeds the available octets"}
			}
			var l uint64
			for i := 0; i < width; i++ {
				l = l<<8 | uint64(d.data[d.cursor+i])
			}
			if err := s.setScalar(msg, f.Desc, l); err != nil {
				return err
			}
			d.cursor += width
			v := int(l)
			d.pendingLength = &v
			d.pendingLengthRule = step.LengthDerivationRuleID
			d.pendingLengthField = step.Field
			if end := d.cursor * 8; end > d.maxEnd*8 {
				d.maxEnd = d.cursor
			}

		case layoutStepOneofVariant:
			if err := s.decodeOneofVariant(step, md, msg, d, ctx); err != nil {
				return err
			}

		case layoutStepRepeatedElement:
			if err := s.decodeRepeatedElement(step, md, msg, d, ctx); err != nil {
				return err
			}

		case layoutStepConditionalBlock:
			rule, err := s.resolveRule(step.ConditionRuleID, ruleKindConditional)
			if err != nil {
				return err
			}
			if err := s.checkRuleExecutable(rule); err != nil {
				return err
			}
			ok, err := s.evaluateRuleForBlock(rule, step, msg, ctx, true)
			if err != nil {
				return err
			}
			if ok {
				if err := s.decodeLayoutSteps(step.Steps, md, msg, d, ctx, tail && layoutSequenceEndsAtStep(steps, i)); err != nil {
					return err
				}
			}

		case layoutStepFixedOctets:
			if d.cursor+int(step.Octets) > len(d.data) {
				return &Error{Code: ErrTruncated, Offset: d.cursor, MessageTy: string(md.FullName()),
					Message: "fixed octets exceed the available element octets"}
			}
			d.cursor += int(step.Octets)

		case layoutStepDiscriminator:
			if _, ok := s.rules[step.DelegationRuleID]; ok {
				return &Error{Code: ErrDelegationRequired, RuleID: step.DelegationRuleID, Offset: d.cursor,
					MessageTy: string(md.FullName()), Message: "discriminator octet framing is not implemented"}
			}
			return &Error{Code: ErrUnsupportedRule, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "discriminator-octet layout step is not implemented"}

		case layoutStepDelegatedPayload:
			return &Error{Code: ErrDelegationRequired, RuleID: step.DelegationRuleID, Offset: d.cursor,
				MessageTy: string(md.FullName()), Message: "delegated payload layout step is not implemented by this engine build"}

		default:
			return &Error{Code: ErrUnsupportedRule, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("layout step kind %d is not implemented", step.Kind)}
		}
	}
	return nil
}

func (s *Schema) decodeOneofVariant(step LayoutStep, md protoreflect.MessageDescriptor, msg protoreflect.Message, d *layoutDecoder, ctx *evalContext) error {
	oneof := md.Oneofs().ByName(protoreflect.Name(step.Field))
	if oneof == nil {
		return &Error{Code: ErrInvalidDescriptor, Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "one-of-variant step references an unknown oneof " + step.Field}
	}
	selected, fallback, err := s.selectOneofMember(oneof, md, msg)
	if err != nil {
		return err
	}
	if selected == nil {
		return &Error{Code: ErrOneofSelection, Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "no declared member matches the discriminator on the wire"}
	}
	if fallback {
		// A fallback member is only legal when its delegated framing boundary
		// is fully known; otherwise it must fail closed.
		if err := s.checkRuleExecutable(selected.Delegation); err != nil {
			return annotate(err, func(e *Error) { e.Field = string(selected.Desc.Name()) })
		}
	}
	if selected.Desc.Kind() != protoreflect.MessageKind {
		return &Error{Code: ErrUnsupportedFormat, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
			Message: "oneof variant member is not a message"}
	}
	if d.pendingLength == nil {
		return &Error{Code: ErrUnsupportedRule, Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "oneof variant without a preceding length field is not implemented"}
	}
	n := *d.pendingLength
	if d.cursor+n > len(d.data) {
		return &Error{Code: ErrInvalidLength, Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: fmt.Sprintf("declared variant length %d exceeds the available octets", n)}
	}
	sub := d.data[d.cursor : d.cursor+n]
	member := dynamicpb.NewMessage(selected.Desc.Message())
	if wm, ok := s.wireMeta[selected.Desc.Message().FullName()]; ok && wm.LayoutRuleID != "" {
		rule := s.rules[wm.LayoutRuleID]
		consumed, err := s.decodeLayout(rule, selected.Desc.Message(), member, sub, ctx)
		if err != nil {
			return err
		}
		if consumed != n {
			return &Error{Code: ErrInvalidLength, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "oneof variant value does not fill its declared length"}
		}
	} else {
		if err := s.decodeValueFields(selected.Desc.Message(), member, sub, ctx); err != nil {
			return err
		}
	}
	msg.Set(selected.Desc, protoreflect.ValueOfMessage(member))
	if d.pendingLengthRule != "" {
		rule, ok := s.rules[d.pendingLengthRule]
		if !ok {
			return newError(ErrInvalidDescriptor, "length derivation rule %q is referenced but not registered", d.pendingLengthRule)
		}
		if err := s.checkRuleExecutable(rule); err != nil {
			return err
		}
		if err := s.validateDerivedLength(rule, msg, n); err != nil {
			return err
		}
	}
	d.cursor += n
	if end := d.cursor * 8; end > d.maxEnd*8 {
		d.maxEnd = d.cursor
	}
	d.pendingLength = nil
	d.pendingLengthRule = ""
	d.pendingLengthField = ""
	return nil
}

// selectOneofMember selects the member of oneof that the discriminator carried by
// a sibling field points at. A member without a discriminator value is a
// forward-compatibility fallback and is only accepted when a delegated-structure
// rule with a known boundary frames it.
func (s *Schema) selectOneofMember(oneof protoreflect.OneofDescriptor, md protoreflect.MessageDescriptor, msg protoreflect.Message) (*Field, bool, error) {
	var fallback *Field
	for i := 0; i < oneof.Fields().Len(); i++ {
		mfd := oneof.Fields().Get(i)
		f, ok := s.fieldByNameOf(md, mfd.Name())
		if !ok {
			return nil, false, &Error{Code: ErrInvalidDescriptor, MessageTy: string(md.FullName()),
				Message: "oneof member has no field metadata: " + string(mfd.Name())}
		}
		if f.Meta.Discriminator == nil {
			if f.Meta.DelegationRuleID != "" {
				fallback = f
			}
			continue
		}
		if f.Meta.DiscriminatorSourceKind != 0 && f.Meta.DiscriminatorSourceKind != discriminatorSourceSiblingField {
			return nil, false, &Error{Code: ErrUnsupportedRule, MessageTy: string(md.FullName()), Field: string(fm(mfd)),
				Message: "only sibling-field oneof discriminators are implemented"}
		}
		srcName := protoreflect.Name(f.Meta.DiscriminatorSourceField)
		srcFD := md.Fields().ByName(srcName)
		if srcFD == nil {
			return nil, false, &Error{Code: ErrInvalidDescriptor, MessageTy: string(md.FullName()),
				Message: "oneof discriminator source field does not exist: " + f.Meta.DiscriminatorSourceField}
		}
		if fieldIsPresent(msg, srcFD) && fieldNumeric(msg, srcFD) == int64(*f.Meta.Discriminator) {
			return f, false, nil
		}
	}
	if fallback != nil {
		return fallback, true, nil
	}
	return nil, false, nil
}

func fm(fd protoreflect.FieldDescriptor) string { return string(fd.Name()) }

func (s *Schema) decodeRepeatedElement(step LayoutStep, md protoreflect.MessageDescriptor, msg protoreflect.Message, d *layoutDecoder, ctx *evalContext) error {
	f, ok := s.fieldByNameOf(md, protoreflect.Name(step.Field))
	if !ok || !f.Desc.IsList() {
		return &Error{Code: ErrInvalidDescriptor, Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "repeated-element step references an unknown or non-repeated field " + step.Field}
	}
	countRuleID := step.CountRuleID
	if countRuleID == "" && f.Count != nil {
		countRuleID = f.Count.ID
	}
	count := -1
	var countRule *Rule
	if countRuleID != "" {
		r, ok := s.rules[countRuleID]
		if !ok {
			return newError(ErrInvalidDescriptor, "count rule %q is referenced but not registered", countRuleID)
		}
		if err := s.checkRuleExecutable(r); err != nil {
			return err
		}
		countRule = r
		if step.Termination == layoutTerminationElementCount {
			if err := checkCrossMessageFieldRef(r, "count field", r.Count.CountField, md.FullName()); err != nil {
				return err
			}
			cfd := md.Fields().ByName(protoreflect.Name(r.Count.CountField.Field))
			if cfd == nil {
				return &Error{Code: ErrInvalidDescriptor, MessageTy: string(md.FullName()),
					Message: "count rule count field does not exist"}
			}
			if !fieldIsPresent(msg, cfd) {
				return &Error{Code: ErrMissingMandatory, Offset: d.cursor, MessageTy: string(md.FullName()), Field: string(cfd.Name()),
					Message: "element count field is missing before the repeated list"}
			}
			count = int(fieldNumeric(msg, cfd))
			if count < 0 || count > maxDecodedRepeatedElements {
				return &Error{Code: ErrInvalidLength, Offset: d.cursor, MessageTy: string(md.FullName()), Field: string(cfd.Name()),
					Message: fmt.Sprintf("element count %d is outside the supported range 0..%d", count, maxDecodedRepeatedElements)}
			}
		}
	}
	if step.Termination != layoutTerminationElementCount &&
		step.Termination != layoutTerminationContainerEnd &&
		step.Termination != layoutTerminationNextMarker {
		return &Error{Code: ErrUnsupportedRule, Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: fmt.Sprintf("repeated-element termination %d is not implemented", step.Termination)}
	}
	layoutRule, ok := s.rules[step.ElementLayoutRuleID]
	if !ok {
		return newError(ErrInvalidDescriptor, "element layout rule %q is referenced but not registered", step.ElementLayoutRuleID)
	}
	list := msg.Mutable(f.Desc).List()
	for {
		if count >= 0 && list.Len() >= count {
			break
		}
		if step.Termination == layoutTerminationNextMarker {
			width := int(step.TerminatorWidthOctets)
			if width <= 0 {
				return &Error{Code: ErrInvalidDescriptor, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
					Message: "next-marker termination declares no terminator width"}
			}
			if d.cursor >= len(d.data) {
				break
			}
			if d.cursor+width > len(d.data) {
				return &Error{Code: ErrTruncated, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
					Message: "next-marker terminator extends beyond the available octets"}
			}
			var marker uint64
			for j := 0; j < width; j++ {
				marker = marker<<8 | uint64(d.data[d.cursor+j])
			}
			terminates := false
			for _, value := range step.TerminatorValues {
				if uint64(value) == marker {
					terminates = true
					break
				}
			}
			if terminates {
				break
			}
		}
		if d.cursor >= len(d.data) && count < 0 {
			break
		}
		elem := dynamicpb.NewMessage(f.Desc.Message())
		consumed, err := s.decodeLayout(layoutRule, f.Desc.Message(), elem, d.data[d.cursor:], ctx)
		if err != nil {
			return err
		}
		if consumed < 0 || (consumed == 0 && count < 0) {
			return &Error{Code: ErrInvalidLength, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
				Message: "list element layout consumed no octets"}
		}
		list.Append(protoreflect.ValueOfMessage(elem))
		d.cursor += consumed
	}
	if count >= 0 && countRule != nil {
		if list.Len() != count {
			return &Error{Code: ErrInvalidLength, Offset: d.cursor, MessageTy: string(md.FullName()), RuleID: countRule.ID,
				Message: "decoded element count differs from the encoded count field"}
		}
		derived, err := s.deriveCount(countRule, msg)
		if err != nil {
			return err
		}
		if derived != count {
			return &Error{Code: ErrInvalidLength, Offset: d.cursor, MessageTy: string(md.FullName()), RuleID: countRule.ID,
				Message: fmt.Sprintf("count rule derives %d but the count field encodes %d", derived, count)}
		}
	}
	if end := d.cursor * 8; end > d.maxEnd*8 {
		d.maxEnd = d.cursor
	}
	return nil
}

// deriveCount evaluates a count rule against a message. It is used both to
// validate a decoded count field and to derive the value on encode.
func (s *Schema) deriveCount(rule *Rule, msg protoreflect.Message) (int, error) {
	if rule == nil || rule.Count == nil {
		return 0, newError(ErrInvalidDescriptor, "nil count rule")
	}
	cr := rule.Count
	current := msg.Descriptor().FullName()
	if err := checkCrossMessageFieldRef(rule, "count field", cr.CountField, current); err != nil {
		return 0, err
	}
	if err := checkCrossMessageFieldRef(rule, "count list field", cr.ListField, current); err != nil {
		return 0, err
	}
	if cr.DiscriminatorField != nil {
		if err := checkCrossMessageFieldRef(rule, "count discriminator", *cr.DiscriminatorField, current); err != nil {
			return 0, err
		}
	}
	for _, c := range cr.Cases {
		if c.ListField != nil {
			if err := checkCrossMessageFieldRef(rule, "count case list field", *c.ListField, current); err != nil {
				return 0, err
			}
		}
	}
	source := cr.DefaultSource
	constant := cr.DefaultConstant
	listRef := cr.ListField
	if cr.DiscriminatorField != nil && len(cr.Cases) > 0 {
		dfd := msg.Descriptor().Fields().ByName(protoreflect.Name(cr.DiscriminatorField.Field))
		if dfd == nil {
			return 0, newError(ErrInvalidDescriptor, "count rule discriminator field does not exist")
		}
		disc := fieldNumeric(msg, dfd)
		for _, c := range cr.Cases {
			matched, err := matchCountCase(c, dfd, disc)
			if err != nil {
				return 0, err
			}
			if matched {
				source = c.Source
				constant = c.Constant
				if c.ListField != nil {
					listRef = *c.ListField
				}
				break
			}
		}
	}
	switch source {
	case countSourceConstant:
		return int(constant), nil
	case countSourceEncodedElementCount:
		list, err := s.resolveListField(listRef, msg)
		if err != nil {
			return 0, err
		}
		return list.Len(), nil
	}
	return 0, &Error{Code: ErrUnsupportedRule, RuleID: rule.ID, Offset: -1,
		Message: "count source is not implemented by this engine build"}
}

func matchCountCase(c CountCase, dfd protoreflect.FieldDescriptor, disc int64) (bool, error) {
	for _, v := range c.WhenValues {
		if v == disc {
			return true, nil
		}
	}
	if dfd.Kind() == protoreflect.EnumKind {
		enum := dfd.Enum()
		for _, name := range c.WhenEnumValues {
			v := enum.Values().ByName(protoreflect.Name(name))
			if v == nil {
				return false, &Error{Code: ErrInvalidDescriptor, Field: string(dfd.Name()), Offset: -1,
					Message: "count rule references an undeclared enum value " + name}
			}
			if int64(v.Number()) == disc {
				return true, nil
			}
		}
	}
	return false, nil
}

func (s *Schema) resolveListField(ref FieldRef, msg protoreflect.Message) (protoreflect.List, error) {
	if ref.Message != "" && ref.Message != string(msg.Descriptor().FullName()) {
		return nil, &Error{Code: ErrUnsupportedRule, Field: ref.Field, Offset: -1,
			Message: "count rule list field in another message is not implemented"}
	}
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(ref.Field))
	if fd == nil {
		return nil, &Error{Code: ErrInvalidDescriptor, Field: ref.Field, Offset: -1,
			Message: "count rule list field does not exist"}
	}
	if !fd.IsList() {
		return nil, &Error{Code: ErrInvalidDescriptor, Field: ref.Field, Offset: -1,
			Message: "count rule list field is not repeated"}
	}
	return msg.Get(fd).List(), nil
}

// validateDerivedLength validates a derived length against its rule.
func (s *Schema) validateDerivedLength(rule *Rule, msg protoreflect.Message, measuredOctets int) error {
	if rule == nil || rule.LengthDeriv == nil {
		return newError(ErrInvalidDescriptor, "length derivation rule has no payload")
	}
	current := msg.Descriptor().FullName()
	if err := checkCrossMessageFieldRef(rule, "length field", rule.LengthDeriv.LengthField, current); err != nil {
		return err
	}
	if rule.LengthDeriv.MeasuredField != nil {
		if err := checkCrossMessageFieldRef(rule, "measured field", *rule.LengthDeriv.MeasuredField, current); err != nil {
			return err
		}
	}
	if rule.LengthDeriv.DiscriminatorField != nil {
		if err := checkCrossMessageFieldRef(rule, "length discriminator", *rule.LengthDeriv.DiscriminatorField, current); err != nil {
			return err
		}
	}
	measure := rule.LengthDeriv.DefaultMeasure
	if rule.LengthDeriv.DiscriminatorField != nil && len(rule.LengthDeriv.Cases) > 0 {
		dfd := msg.Descriptor().Fields().ByName(protoreflect.Name(rule.LengthDeriv.DiscriminatorField.Field))
		if dfd == nil {
			return newError(ErrInvalidDescriptor, "length derivation discriminator field does not exist")
		}
		disc := fieldNumeric(msg, dfd)
		for _, c := range rule.LengthDeriv.Cases {
			matched := false
			for _, v := range c.WhenValues {
				if v == disc {
					matched = true
				}
			}
			if !matched && dfd.Kind() == protoreflect.EnumKind {
				enum := dfd.Enum()
				for _, name := range c.WhenEnumValues {
					ev := enum.Values().ByName(protoreflect.Name(name))
					if ev != nil && int64(ev.Number()) == disc {
						matched = true
					}
				}
			}
			if matched {
				measure = c.Measure
				if measure == lengthMeasureConstantOctets {
					if int(c.ConstantOctets) != measuredOctets {
						return &Error{Code: ErrInvalidLength, RuleID: rule.ID, Offset: -1,
							Message: fmt.Sprintf("derived length is %d, constant case requires %d", measuredOctets, c.ConstantOctets)}
					}
				}
				return nil
			}
		}
	}
	switch measure {
	case lengthMeasureFollowingOctetsInElement:
		return nil
	case lengthMeasureConstantOctets:
		return &Error{Code: ErrUnsupportedRule, RuleID: rule.ID, Offset: -1,
			Message: "constant-octets length rule without a discriminator case is not implemented"}
	case lengthMeasureNamedFieldOctets:
		if rule.LengthDeriv.MeasuredField == nil {
			return &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, Offset: -1,
				Message: "named-field length rule has no measured field"}
		}
		fd := msg.Descriptor().Fields().ByName(protoreflect.Name(rule.LengthDeriv.MeasuredField.Field))
		if fd == nil {
			return &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, Offset: -1,
				Message: "measured field does not exist"}
		}
		var n int
		switch fd.Kind() {
		case protoreflect.BytesKind:
			n = len(msg.Get(fd).Bytes())
		case protoreflect.MessageKind:
			// A message-typed measured field carries no separately stored byte
			// length. Its encoded length is the declared length boundary itself:
			// the length-delimited interpreter decodes the child from exactly
			// that many octets and requires it to consume all of them, and the
			// encoder writes the produced child size. There is therefore no
			// independent value to compare here.
			return nil
		default:
			return &Error{Code: ErrUnsupportedRule, RuleID: rule.ID, Offset: -1,
				Message: "named-field length rule measures a non-bytes field, which is not implemented"}
		}
		if n != measuredOctets {
			return &Error{Code: ErrInvalidLength, RuleID: rule.ID, Offset: -1,
				Message: fmt.Sprintf("derived length is %d, named field is %d octets", measuredOctets, n)}
		}
		return nil
	}
	return &Error{Code: ErrUnsupportedRule, RuleID: rule.ID, Offset: -1,
		Message: "length measure is not implemented by this engine build"}
}

// scopeIncludes reports whether a condition scope applies to decode or encode.
func scopeIncludes(scope int32, decode bool) bool {
	if scope == conditionScopeBoth {
		return true
	}
	if decode {
		return scope == conditionScopeDecode
	}
	return scope == conditionScopeEncode
}

// annotate enriches an *Error with caller context. Non-engine errors pass
// through unchanged.
func annotate(err error, fn func(*Error)) error {
	if err == nil {
		return nil
	}
	if e, ok := err.(*Error); ok {
		fn(e)
	}
	return err
}

// checkCrossMessageFieldRef keeps cross-message field resolution explicitly
// unsupported. The reference must be contextual (Message empty) or must name
// the current message; another message's field path is never guessed from a
// full name or a matching field name. COUNT and LENGTH_DERIVATION use this
// check because their runtime resolution reads a field of the current message.
func checkCrossMessageFieldRef(rule *Rule, what string, ref FieldRef, current protoreflect.FullName) error {
	if ref.Message == "" || ref.Message == string(current) {
		return nil
	}
	var ruleID string
	var ruleKind string
	if rule != nil {
		ruleID = rule.ID
		ruleKind = describeRuleKind(rule.Kind)
	}
	return &Error{Code: ErrUnsupportedRule, RuleID: ruleID, RuleKind: ruleKind, Field: ref.Field, Offset: -1,
		Message: fmt.Sprintf("%s references message %s; cross-message field resolution is not implemented", what, ref.Message)}
}
