package nascodec

import (
	"fmt"
	"unicode/utf8"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

// DecodeOptions supplies decisions needed only when a conditional NAS wire
// layout cannot be determined from the current message and its descriptor.
// It is not a facility for supplying procedure, session or network state.
type DecodeOptions struct {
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
	SchemaVersion        string
	RulesRegistryVersion uint32
}

// Decode decodes one plain, unprotected 5GS NAS message. The message descriptor
// is resolved from the wire EPD and message type through the descriptor index;
// there is no message-type switch in the engine.
func (s *Schema) Decode(nas []byte, opts DecodeOptions) (*Decoded, error) {
	return s.decode(nas, opts, decodeHooks{})
}

// decode is the shared implementation behind Decode. The complete NAS message
// is parsed and its message-internal structural constraints are checked before
// a Decoded value is returned. No independent business-semantic validation API
// or post-decode validation phase exists.
func (s *Schema) decode(nas []byte, opts DecodeOptions, hooks decodeHooks) (*Decoded, error) {
	sess, err := s.beginParse(nas, opts.Context, hooks.observer)
	if err != nil {
		return nil, err
	}
	defer sess.close()

	validate := hooks.validate
	if validate == nil {
		validate = func(mt *MessageType, msg protoreflect.Message, ctx *evalContext) error {
			return s.validateMessageConditions(mt, msg, ctx, true)
		}
	}
	if err := validate(sess.mt, sess.msg, sess.ctx); err != nil {
		return nil, err
	}

	return &Decoded{
		Schema:               s,
		MessageType:          sess.mt,
		Message:              sess.msg.Interface(),
		Wire:                 append([]byte(nil), sess.wire...),
		SchemaVersion:        s.schemaVersion,
		RulesRegistryVersion: s.registryVersion,
	}, nil
}

// parseSession is the internal result of decoding one NAS message. The root
// message scope stays pushed on ctx until close is called, so the final
// message-internal constraint walk can reuse the original scope.
type parseSession struct {
	ctx  *evalContext
	mt   *MessageType
	msg  protoreflect.Message
	wire []byte
}

func (p *parseSession) close() {
	if p != nil && p.ctx != nil {
		p.ctx.popScope()
	}
}

// beginParse performs the structural part of Decode: EPD/message dispatch,
// header, mandatory imperative part, IEI framing and every layout, length,
// boundary, range, oneof and conditional-block decision needed to consume the
// wire. Once the complete message exists, Decode performs its message-local
// constraint walk before returning. On success the returned session owns the
// pushed root scope; the caller must call close.
//
// The context is copied at entry so caller mutation cannot change decisions
// made while interpreting a conditional wire-layout rule.
func (s *Schema) beginParse(nas []byte, context map[string]bool, observer phase2eObserver) (sess *parseSession, err error) {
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

	contextSnapshot := cloneDecodeContext(context)
	ctx := &evalContext{
		schema:      s,
		messageType: mt,
		direction:   messageDirection(mt.Meta.Direction),
		context:     contextSnapshot,
		phase2e:     observer,
	}
	r := newWireReader(nas)
	msg := dynamicpb.NewMessage(mt.Desc)
	// The root NAS message is the outermost scope. Nested IE values push
	// themselves while they are decoded, so a rule can resolve explicitly named
	// ancestor, current or direct-child message instances from the live path.
	ctx.pushScope(msg)
	defer func() {
		if err != nil {
			ctx.popScope()
		}
	}()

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

	seenIEI := map[protoreflect.Name]struct{}{}
	for r.remaining() > 0 {
		offset := r.posOr0()
		b := nas[offset]
		f, alt := mt.findIE(b)
		if f == nil {
			if err := skipUnknownIEI(b, r, offset, mt); err != nil {
				return nil, err
			}
			continue
		}
		if alt != nil {
			if err := s.acceptAlternateIEI(mt, f, alt, offset); err != nil {
				return nil, err
			}
		}
		ieiWidth := 8
		if alt != nil {
			ieiWidth = int(alt.IEIWidthBits)
			if ieiWidth == 0 {
				ieiWidth = 8
			}
		} else if f.Meta.IEIWidthBits != nil {
			ieiWidth = int(*f.Meta.IEIWidthBits)
		}
		if _, seen := seenIEI[f.Desc.Name()]; seen && !f.Desc.IsList() {
			// TS 24.501 7.6.3: when an information element is repeated,
			// only the first occurrence is handled, including when a
			// primary and an alternate IEI identify the same field.
			if _, err := s.readIEFraming(f, r, offset); err != nil {
				return nil, err
			}
			continue
		}
		seenIEI[f.Desc.Name()] = struct{}{}

		if f.Desc.Kind() != protoreflect.MessageKind {
			return nil, &Error{Code: ErrUnsupportedFormat, Offset: offset, Field: string(f.Desc.Name()),
				Message: "a NAS information element occurrence must be a message-typed field"}
		}
		if err := s.checkIEExecutable(f.Desc.Message()); err != nil {
			return nil, annotate(addOffsetBase(err, r.posOr0()-len(value)), func(e *Error) { e.Field = string(f.Desc.Name()) })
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
				return nil, annotate(addOffsetBase(err, r.posOr0()-len(value)), func(e *Error) { e.Field = string(f.Desc.Name()) })
			}
			msg.Mutable(f.Desc).List().Append(protoreflect.ValueOfMessage(ieMsg))
			continue
		}
		ieMsg := msg.Mutable(f.Desc).Message()
		if err := s.decodeMessageValue(f.Desc.Message(), ieMsg, value, ctx); err != nil {
			return nil, annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()) })
		}
	}

	return &parseSession{
		ctx:  ctx,
		mt:   mt,
		msg:  msg,
		wire: append([]byte(nil), nas...),
	}, nil
}

// cloneDecodeContext preserves a nil context as nil and returns an independent
// copy otherwise.
func cloneDecodeContext(context map[string]bool) map[string]bool {
	if context == nil {
		return nil
	}
	out := make(map[string]bool, len(context))
	for key, value := range context {
		out[key] = value
	}
	return out
}

// decodeHeader decodes the fixed mandatory V header through the derived bit
// layout. Header fields can share octets (for example a security-header half
// and a spare half), so reading is bit-coordinate based, not whole-octet based.
func (s *Schema) decodeHeader(mt *MessageType, r *wireReader, msg protoreflect.Message, ctx *evalContext) error {
	headerBase := r.posOr0()
	header, err := r.readBytes(mt.fixedHeaderOctets)
	if err != nil {
		return err
	}
	if err := s.decodeFixedFields(mt, mt.headerLayout, header, msg, ctx); err != nil {
		return addOffsetBase(err, headerBase)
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
				return annotate(addOffsetBase(err, r.posOr0()-len(value)), func(e *Error) {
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
		fixedBase := r.posOr0()
		fixed, err := r.readBytes(mt.fixedMandatoryVOctets)
		if err != nil {
			return err
		}
		if err := s.decodeFixedFields(mt, mt.mandatoryLayout, fixed, msg, ctx); err != nil {
			return addOffsetBase(err, fixedBase)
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
				return annotate(addOffsetBase(err, r.posOr0()-len(value)), func(e *Error) {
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

// skipUnknownIEI applies the 5GS unknown-IEI framing rules from TS 24.007
// 11.2.4. Unknown non-comprehension IEs are skipped by their inferred format;
// comprehension-required unknown IEIs remain errors (TS 24.501 7.6.1).
func skipUnknownIEI(b byte, r *wireReader, offset int, mt *MessageType) error {
	unknownRequired := func() error {
		return &Error{Code: ErrUnknownIEI, Offset: offset, MessageTy: string(mt.Desc.FullName()),
			Message: fmt.Sprintf("unknown IEI 0x%02X is comprehension-required", b)}
	}

	// Bit 8 set: TV type 1 or T type 2, both one octet long.
	if b&0x80 != 0 {
		_, err := r.readOctet()
		return err
	}

	// For 5GMM/5GSM, IEIs 0x70..0x7F are TLV-E (two-octet length).
	if b&0xF0 == 0x70 {
		// Type 6 IEIs with bits 2..7 all set are comprehension-required.
		if b&0x7E == 0x7E {
			return unknownRequired()
		}
		if _, err := r.readOctet(); err != nil {
			return err
		}
		length, err := r.readUint(2)
		if err != nil {
			return err
		}
		_, err = r.readBytes(int(length))
		return err
	}

	// Other unknown IEIs are TLV. Type 4 IEIs with bits 5..8 all zero
	// are comprehension-required.
	if b&0xF0 == 0 {
		return unknownRequired()
	}
	if _, err := r.readOctet(); err != nil {
		return err
	}
	length, err := r.readOctet()
	if err != nil {
		return err
	}
	_, err = r.readBytes(int(length))
	return err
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
	groups, err := s.valuePlanOneofGroups(md, plan)
	if err != nil {
		return err
	}
	placementPlans := s.placementPlansForMessage(md)
	placementFields := placementFieldSet(placementPlans)
	if err := s.validateMessageValueOctets(md, len(data)); err != nil {
		return err
	}
	processedOneofs := make(map[protoreflect.FullName]bool)
	dec := &valueDecoder{data: data}
	var valueLengthChecks []valueLengthCheck
	var skippedConditional []*Field
	totalBits := bitCapacity(len(data))
	for i, f := range plan {
		if f.Meta.DecoderOnly {
			continue
		}
		fd := f.Desc
		if placementFields[fd.Name()] {
			continue
		}
		if oneof := fd.ContainingOneof(); oneof != nil && !oneof.IsSynthetic() {
			if processedOneofs[oneof.FullName()] {
				continue
			}
			processedOneofs[oneof.FullName()] = true
			group := groups[oneof.FullName()]
			if group == nil {
				return newError(ErrInvalidDescriptor, "value-plan oneof %s has no field group", oneof.FullName())
			}
			if err := s.decodeValueOneof(group, md, msg, data, dec, ctx); err != nil {
				return err
			}
			selected := msg.WhichOneof(oneof)
			fieldAnchor := ""
			if selected != nil {
				fieldAnchor = string(selected.Name())
			}
			if err := s.decodePlacementAfterAnchor(md, fieldAnchor, string(oneof.Name()), msg, data, dec, ctx); err != nil {
				return err
			}
			continue
		}
		if f.Condition != nil && f.Condition.Condition != nil {
			applies, satisfied, err := s.evaluateConditionForOperation(f, msg, ctx, true)
			if err != nil {
				return err
			}
			if applies && !satisfied {
				if f.Meta.BitOctet != nil && f.Meta.BitWidth != nil {
					skippedConditional = append(skippedConditional, f)
					continue
				}
			}
		}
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
				if !countSourceFieldAvailable(msg, cfd) {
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
					return addOffsetBase(err, dec.cursor)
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
					derived, err := s.deriveCount(f.Count, msg, ctx)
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
			if err := s.decodePlacementAfterAnchor(md, string(fd.Name()), "", msg, data, dec, ctx); err != nil {
				return err
			}
			continue
		}
		if fd.Kind() == protoreflect.MessageKind {
			if err := s.decodeValueMessageField(f, plan, i, md, msg, data, dec, ctx); err != nil {
				return err
			}
			if err := s.decodePlacementAfterAnchor(md, string(fd.Name()), "", msg, data, dec, ctx); err != nil {
				return err
			}
			continue
		}
		if fd.Kind() == protoreflect.StringKind {
			if f.Meta.BitOctet != nil || f.Meta.BitWidth != nil {
				return &Error{Code: ErrUnsupportedRule, Offset: dec.cursor, MessageTy: string(md.FullName()), Field: string(fd.Name()),
					Message: "string value field with bit coordinates is not supported"}
			}
			if !valuePlanFieldTerminal(plan, i) {
				return &Error{Code: ErrUnsupportedRule, Offset: dec.cursor, MessageTy: string(md.FullName()), Field: string(fd.Name()),
					Message: "non-terminal string value field is not supported"}
			}
			if err := s.checkRuleExecutable(f.Delegation); err != nil {
				return annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
			}
			raw := data[dec.cursor:]
			if !utf8.Valid(raw) {
				return &Error{Code: ErrInvalidMessage, Field: string(fd.Name()), Offset: dec.cursor, MessageTy: string(md.FullName()),
					Message: "string value is not valid UTF-8"}
			}
			if err := validateValueOctets(f, len(raw)); err != nil {
				return annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
			}
			msg.Set(fd, protoreflect.ValueOfString(string(raw)))
			dec.cursor = len(data)
			dec.noteBitEnd(totalBits)
			continue
		}
		if f.Meta.BitOctet == nil || f.Meta.BitWidth == nil {
			if fd.Kind() == protoreflect.BytesKind {
				// Delegated enclosing-remaining bytes: the value part remainder
				// is preserved as typed octets.
				if !valuePlanFieldTerminal(plan, i) {
					return &Error{Code: ErrUnsupportedRule, Offset: dec.cursor, MessageTy: string(md.FullName()), Field: string(fd.Name()),
						Message: "non-terminal unframed bytes value field is not supported"}
				}
				if err := s.checkRuleExecutable(f.Delegation); err != nil {
					return annotate(err, func(e *Error) { e.Field = string(fd.Name()) })
				}
				raw := data[dec.cursor:]
				if err := validateValueOctets(f, len(raw)); err != nil {
					return annotate(err, func(e *Error) { e.Field = string(fd.Name()); e.MessageTy = string(md.FullName()) })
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
			if f.Meta.Presence == presenceMandatory || f.LengthDeriv != nil {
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
			if tag := (startBit + n + 7) / 8; tag > dec.cursor {
				dec.cursor = tag
			}
			if err := s.decodePlacementAfterAnchor(md, string(fd.Name()), "", msg, data, dec, ctx); err != nil {
				return err
			}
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
		if f.LengthDeriv != nil {
			check, err := s.newValueLengthCheck(f, md, msg, v, startBit, width)
			if err != nil {
				return err
			}
			valueLengthChecks = append(valueLengthChecks, check)
		}
		if err := s.decodePlacementAfterAnchor(md, string(fd.Name()), "", msg, data, dec, ctx); err != nil {
			return err
		}
	}
	for _, check := range valueLengthChecks {
		if err := check.validate(totalBits); err != nil {
			return err
		}
	}

	if err := s.validateFixedRegions(md, data, &dec.endBit); err != nil {
		return err
	}
	if len(skippedConditional) > 0 {
		if err := s.checkSkippedConditionalBits(md, msg, plan, data, totalBits, skippedConditional); err != nil {
			return err
		}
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
	if err := s.validatePlacementLayoutAnchors(md, rule.ElementLayout.Steps); err != nil {
		return 0, err
	}
	d := &layoutDecoder{data: data, limit: len(data), pendingOneofDiscriminators: map[string]uint64{}}
	if err := s.decodeLayoutSteps(rule.ElementLayout.Steps, md, msg, d, ctx, true); err != nil {
		return 0, err
	}
	consumed := d.consumed()
	if consumed > len(data) {
		return 0, &Error{Code: ErrTruncated, Offset: len(data), MessageTy: string(md.FullName()),
			Message: "element layout reads beyond the available octets"}
	}
	if consumed > d.limit {
		return 0, &Error{Code: ErrInvalidLength, Offset: d.limit, MessageTy: string(md.FullName()),
			Message: "element layout consumed beyond its declared length boundary"}
	}
	for _, end := range d.declaredEnds {
		if end != consumed {
			return 0, &Error{Code: ErrInvalidLength, Offset: consumed, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("declared length requires the element to end at octet %d, but it decoded %d octets", end, consumed)}
		}
	}
	if len(d.namedLengths) != 0 {
		for field := range d.namedLengths {
			return 0, &Error{Code: ErrInvalidLength, Offset: consumed, MessageTy: string(md.FullName()), Field: field,
				Message: "named length field measures a field that was not decoded in this element"}
		}
	}
	if len(d.pendingOneofDiscriminators) != 0 {
		for field := range d.pendingOneofDiscriminators {
			return 0, &Error{Code: ErrUnsupportedRule, Offset: consumed, MessageTy: string(md.FullName()), Field: field,
				Message: "discriminator octet did not select a oneof variant in this element"}
		}
	}
	if err := s.validateLayoutCounts(d, md, msg, ctx); err != nil {
		return 0, err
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
	data                       []byte
	cursor                     int
	baseOctet                  int
	maxEnd                     int
	limit                      int
	declaredEnds               []int
	namedLengths               map[string]int
	pendingCounts              []pendingLayoutCount
	pendingOneofDiscriminators map[string]uint64
	sharedOneofs               map[string]sharedOneofState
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

func (d *layoutDecoder) consumed() int {
	if d.cursor > d.maxEnd {
		return d.cursor
	}
	return d.maxEnd
}

func (s *Schema) decodeLayoutSteps(steps []LayoutStep, md protoreflect.MessageDescriptor, msg protoreflect.Message, d *layoutDecoder, ctx *evalContext, tail bool) error {
	return s.decodeLayoutStepsMode(steps, md, msg, d, ctx, tail, false)
}

func (s *Schema) decodeLayoutStepsMode(steps []LayoutStep, md protoreflect.MessageDescriptor, msg protoreflect.Message, d *layoutDecoder, ctx *evalContext, tail, placementSegmentMode bool) error {
	placementFields := map[protoreflect.Name]bool{}
	if !placementSegmentMode {
		placementFields = placementFieldSet(s.placementPlansForMessage(md))
	}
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
			if placementFields[f.Desc.Name()] {
				continue
			}
			hasPlacement := s.hasPlacementAfterAnchor(md, step.Field, "")
			terminal := tail && layoutSequenceEndsAtStep(steps, i) && !hasPlacement
			skip, err := s.checkLayoutFieldCondition(f, msg, ctx, true)
			if err != nil {
				return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
			}
			if skip {
				continue
			}
			// An optional field at the end of a length-bounded element is
			// absent when the element boundary has already been reached.
			if f.Meta.Presence == presenceOptional && f.Condition == nil && terminal && len(d.declaredEnds) > 0 && d.cursor == d.limit {
				continue
			}
			if f.Desc.IsList() {
				if err := s.decodeLayoutRepeatedField(step, f, md, msg, d, ctx, terminal); err != nil {
					return err
				}
				if err := s.decodePlacementAfterLayoutAnchorMode(md, step.Field, "", msg, d, ctx, placementSegmentMode); err != nil {
					return err
				}
				continue
			}
			if f.Desc.Kind() == protoreflect.MessageKind {
				if err := s.decodeLayoutMessageField(step, f, md, msg, d, ctx, terminal); err != nil {
					return err
				}
				if err := s.decodePlacementAfterLayoutAnchorMode(md, step.Field, "", msg, d, ctx, placementSegmentMode); err != nil {
					return err
				}
				continue
			}
			if f.Desc.Kind() == protoreflect.BytesKind && f.Delegation != nil {
				if err := s.checkRuleExecutable(f.Delegation); err != nil {
					return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
				}
			}
			if f.Desc.Kind() == protoreflect.BytesKind && f.Meta.BitWidth != nil {
				if err := s.decodeLayoutFixedBytesField(step, f, md, msg, d); err != nil {
					return err
				}
				if err := s.decodePlacementAfterLayoutAnchorMode(md, step.Field, "", msg, d, ctx, placementSegmentMode); err != nil {
					return err
				}
				continue
			}
			if f.Desc.Kind() == protoreflect.BytesKind {
				if width, ok := sequentialBytesFieldOctets(f); ok {
					if d.cursor+width > d.limit {
						return &Error{Code: ErrTruncated, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
							Message: fmt.Sprintf("fixed-width bytes field needs %d octets but only %d are available", width, d.limit-d.cursor)}
					}
					raw := append([]byte(nil), d.data[d.cursor:d.cursor+width]...)
					if err := validateValueOctets(f, len(raw)); err != nil {
						return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
					}
					msg.Set(f.Desc, protoreflect.ValueOfBytes(raw))
					d.cursor += width
					if d.cursor > d.maxEnd {
						d.maxEnd = d.cursor
					}
					if err := s.decodePlacementAfterLayoutAnchorMode(md, step.Field, "", msg, d, ctx, placementSegmentMode); err != nil {
						return err
					}
					continue
				}
			}
			if f.Desc.Kind() == protoreflect.BytesKind && f.Meta.BitOctet != nil && f.Meta.BitWidth == nil {
				return &Error{Code: ErrInvalidDescriptor, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
					Message: "bytes field declares bit_octet without bit_width"}
			}
			if f.Meta.BitOctet == nil || f.Meta.BitWidth == nil {
				if f.Desc.Kind() == protoreflect.BytesKind {
					n, haveLength := d.consumeNamedLength(step.Field)
					if !haveLength && step.LengthFromField != "" {
						sourceLength, ok, err := s.layoutLengthFromField(md, msg, step.LengthFromField)
						if err != nil {
							return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
						}
						if !ok {
							return &Error{Code: ErrMissingMandatory, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.LengthFromField,
								Message: "bytes field length source has not been decoded"}
						}
						n, haveLength = sourceLength, true
					}
					if haveLength {
						if n < 0 || d.cursor+n > d.limit {
							return &Error{Code: ErrInvalidLength, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
								Message: fmt.Sprintf("declared length %d exceeds the available %d octets", n, d.limit-d.cursor)}
						}
						raw := append([]byte(nil), d.data[d.cursor:d.cursor+n]...)
						msg.Set(f.Desc, protoreflect.ValueOfBytes(raw))
						d.cursor += n
						if end := d.cursor * 8; end > d.maxEnd*8 {
							d.maxEnd = d.cursor
						}
						if err := s.decodePlacementAfterLayoutAnchorMode(md, step.Field, "", msg, d, ctx, placementSegmentMode); err != nil {
							return err
						}
						continue
					}
					if hasPlacement || !tail || !layoutStepsEndAfter(steps, i) {
						return &Error{Code: ErrUnsupportedRule, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
							Message: "unframed bytes field step is only supported as the final element value"}
					}
					raw := append([]byte(nil), d.data[d.cursor:d.limit]...)
					msg.Set(f.Desc, protoreflect.ValueOfBytes(raw))
					d.cursor = d.limit
					if end := d.cursor * 8; end > d.maxEnd*8 {
						d.maxEnd = d.cursor
					}
					if err := s.decodePlacementAfterLayoutAnchorMode(md, step.Field, "", msg, d, ctx, placementSegmentMode); err != nil {
						return err
					}
					continue
				}
				if width, ok := sequentialScalarFieldOctets(f); ok {
					if d.cursor+width > d.limit {
						return &Error{Code: ErrTruncated, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
							Message: "sequential scalar field exceeds the available element octets"}
					}
					var value uint64
					for j := 0; j < width; j++ {
						value = value<<8 | uint64(d.data[d.cursor+j])
					}
					if err := s.setScalar(msg, f.Desc, value); err != nil {
						return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
					}
					if err := validateValueRange(f, value); err != nil {
						return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
					}
					d.cursor += width
					if d.cursor > d.maxEnd {
						d.maxEnd = d.cursor
					}
					if err := s.decodePlacementAfterLayoutAnchorMode(md, step.Field, "", msg, d, ctx, placementSegmentMode); err != nil {
						return err
					}
					continue
				}
				rule, err := s.resolveLayoutCountRule(step, f)
				if err != nil {
					return err
				}
				if rule != nil {
					if err := validateSequentialCountRuleField(rule, step, md); err != nil {
						return err
					}
					n, ok := sequentialCountFieldOctets(f)
					if !ok {
						return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
							Message: "sequential count field width or MSB is not octet-aligned"}
					}
					if d.cursor+n > d.limit {
						return &Error{Code: ErrTruncated, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
							Message: "sequential count field exceeds the available element octets"}
					}
					if declared, ok := d.consumeNamedLength(step.Field); ok && declared != n {
						return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
							Message: fmt.Sprintf("declared length %d differs from the %d octets spanned by the sequential count field", declared, n)}
					}
					var v uint64
					for j := 0; j < n; j++ {
						v = (v << 8) | uint64(d.data[d.cursor+j])
					}
					if err := s.setScalar(msg, f.Desc, v); err != nil {
						return annotate(err, func(e *Error) {
							e.Field = step.Field
							e.MessageTy = string(md.FullName())
						})
					}
					if err := validateValueRange(f, v); err != nil {
						return annotate(err, func(e *Error) { e.Field = step.Field })
					}
					d.addCountCheck(step.Field, rule)
					d.cursor += n
					if d.cursor > d.maxEnd {
						d.maxEnd = d.cursor
					}
					if err := s.decodePlacementAfterLayoutAnchorMode(md, step.Field, "", msg, d, ctx, placementSegmentMode); err != nil {
						return err
					}
					continue
				}
				return &Error{Code: ErrUnsupportedRule, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
					Message: "layout field step without bit coordinates is not implemented"}
			}
			octet := int(*f.Meta.BitOctet) + d.baseOctet
			msb := 8
			if f.Meta.BitMSB != nil {
				msb = int(*f.Meta.BitMSB)
			}
			width := int(*f.Meta.BitWidth)
			start := bitOffset(octet, msb)
			if start+width > bitCapacity(d.limit) {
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
			if f.Count != nil {
				d.addCountCheck(step.Field, f.Count)
			}
			if declared, ok := d.consumeNamedLength(step.Field); ok {
				span, err := layoutScalarEncodedOctets(f)
				if err != nil {
					return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
				}
				if span != declared {
					return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
						Message: fmt.Sprintf("declared length %d differs from the %d octets spanned by the scalar field", declared, span)}
				}
			}
			if f.LengthDeriv != nil {
				if err := s.recordDerivedLengthScalar(step, f, md, msg, d, v); err != nil {
					return err
				}
			}
			if end := (start + width + 7) / 8; end > d.cursor {
				d.cursor = end
			}
			if end := start + width; end > d.maxEnd*8 {
				d.maxEnd = (end + 7) / 8
			}
			if err := s.decodePlacementAfterLayoutAnchorMode(md, step.Field, "", msg, d, ctx, placementSegmentMode); err != nil {
				return err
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
			spec, specErr := s.sharedOneofSpecAfterLength(steps, i, md)
			if specErr != nil {
				return annotate(specErr, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
			}
			if sharedOneofStepAfterLength(steps, i) && !sharedOneofSpecUsable(spec) {
				mayNone, err := s.layoutLengthWidthMayBeNone(f, deriv)
				if err != nil {
					return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
				}
				if mayNone {
					return &Error{Code: ErrUnsupportedRule, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
						Message: "shares_discriminator_octet layout shape is not supported for type 1 length-width NONE"}
				}
			}
			var sharedState *sharedOneofState
			normalized := false
			var width32 int32
			var err error
			if sharedOneofSpecUsable(spec) {
				width32, sharedState, normalized, err = s.trySharedLengthWidthDecode(spec, f, deriv, msg, ctx, step.LengthWidth)
				if err != nil {
					return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
				}
			}
			if !normalized {
				width32, _, err = s.lengthWidthForLayoutField(f, deriv, msg, ctx, step.LengthWidth, nil)
				if err != nil {
					return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
				}
			}
			if width32 == lengthIndicatorNone {
				if !normalized || sharedState == nil || !sharedOneofSpecUsable(spec) {
					return &Error{Code: ErrUnsupportedRule, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
						Message: "length-width NONE requires a shared-discriminator type 1 octet"}
				}
				if err := s.setScalar(msg, spec.discriminator.Desc, sharedState.typeValue); err != nil {
					return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
				}
				if d.sharedOneofs == nil {
					d.sharedOneofs = map[string]sharedOneofState{}
				}
				d.sharedOneofs[spec.oneofField] = *sharedState
				continue
			}
			if width32 != 1 && width32 != 2 {
				return &Error{Code: ErrUnsupportedRule, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
					Message: "length field width other than one or two octets is not implemented"}
			}
			if deriv == nil {
				return &Error{Code: ErrUnsupportedRule, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
					Message: "length field step declares no length-derivation rule"}
			}
			width := int(width32)
			startCursor := d.cursor
			if d.cursor+width > d.limit {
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
			if err := validateValueRange(f, l); err != nil {
				return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
			}
			d.cursor += width
			if end := d.cursor * 8; end > d.maxEnd*8 {
				d.maxEnd = d.cursor
			}
			measure, err := s.effectiveLengthMeasure(deriv, msg)
			if err != nil {
				return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
			}
			switch measure.measure {
			case lengthMeasureFollowingOctetsInElement:
				end := d.cursor + int(l)
				if measure.includesSelf {
					if uint64(width) > l {
						return &Error{Code: ErrInvalidLength, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
							Message: "inclusive length is smaller than the length field itself"}
					}
					end = startCursor + int(l)
				}
				if err := d.addDeclaredEnd(end); err != nil {
					return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
				}
			case lengthMeasureConstantOctets:
				if l != uint64(measure.constantOctets) {
					return &Error{Code: ErrInvalidLength, Offset: startCursor, MessageTy: string(md.FullName()), Field: step.Field,
						Message: fmt.Sprintf("length field carries %d, but the constant length rule requires %d", l, measure.constantOctets)}
				}
				end := startCursor + width + int(measure.constantOctets)
				if measure.includesSelf {
					end = startCursor + int(measure.constantOctets)
				}
				if err := d.addDeclaredEnd(end); err != nil {
					return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
				}
			case lengthMeasureNamedFieldOctets:
				if measure.measuredField == nil {
					return &Error{Code: ErrInvalidDescriptor, Offset: startCursor, MessageTy: string(md.FullName()), Field: step.Field,
						Message: "named-field length rule has no measured field"}
				}
				if l > uint64(1<<62) {
					return &Error{Code: ErrInvalidLength, Offset: startCursor, MessageTy: string(md.FullName()), Field: step.Field,
						Message: "named length value is too large"}
				}
				namedValue := l
				if measure.includesSelf {
					if l < uint64(width) {
						return &Error{Code: ErrInvalidLength, Offset: startCursor, MessageTy: string(md.FullName()), Field: step.Field,
							Message: "inclusive named length is smaller than the length field itself"}
					}
					namedValue = l - uint64(width)
				}
				if err := d.addNamedLength(measure.measuredField.Field, int(namedValue)); err != nil {
					return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
				}
			default:
				return &Error{Code: ErrUnsupportedRule, Offset: startCursor, MessageTy: string(md.FullName()), Field: step.Field,
					Message: "length measure is not implemented by this engine build"}
			}

		case layoutStepOneofVariant:
			// A preceding length step already resolved conditional sharing:
			// sharedOneofs holds the embedded case; other values start fresh.
			if i > 0 && steps[i-1].Kind == layoutStepLengthField {
				step.SharesDiscriminatorOctet = false
			}
			if err := s.decodeOneofVariant(step, md, msg, d, ctx, tail && layoutSequenceEndsAtStep(steps, i) && !s.hasPlacementAfterAnchor(md, "", step.Field)); err != nil {
				return err
			}
			if err := s.decodePlacementAfterLayoutAnchorMode(md, "", step.Field, msg, d, ctx, placementSegmentMode); err != nil {
				return err
			}

		case layoutStepRepeatedElement:
			if err := s.decodeRepeatedElement(step, md, msg, d, ctx, tail && layoutSequenceEndsAtStep(steps, i) && !s.hasPlacementAfterAnchor(md, step.Field, "")); err != nil {
				return err
			}
			if err := s.decodePlacementAfterLayoutAnchorMode(md, step.Field, "", msg, d, ctx, placementSegmentMode); err != nil {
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
			terminalBlock := tail && layoutSequenceEndsAtStep(steps, i)
			if ok {
				if err := s.decodeLayoutStepsMode(step.Steps, md, msg, d, ctx, terminalBlock, placementSegmentMode); err != nil {
					return err
				}
			} else if terminalBlock && d.cursor < d.limit && conditionRuleReferencesBlockTargets(rule, step, md, true) {
				// The block's presence condition reads fields that only the
				// block body produces. For a terminal block, any remaining
				// octets belong to that body: decode it, then require the
				// condition to hold with the decoded fields in place.
				if err := s.decodeLayoutStepsMode(step.Steps, md, msg, d, ctx, true, placementSegmentMode); err != nil {
					return err
				}
				ok, err = s.evaluateRuleForBlock(rule, step, msg, ctx, true)
				if err != nil {
					return err
				}
				if !ok {
					return &Error{Code: ErrConditionViolation, RuleID: rule.ID, Offset: d.cursor, MessageTy: string(md.FullName()),
						Message: "self-referential conditional block was decoded but its condition is false"}
				}
			}

		case layoutStepFixedOctets:
			if d.cursor+int(step.Octets) > d.limit {
				return &Error{Code: ErrTruncated, Offset: d.cursor, MessageTy: string(md.FullName()),
					Message: "fixed octets exceed the available element octets"}
			}
			d.cursor += int(step.Octets)

		case layoutStepDiscriminator:
			if err := s.decodeLayoutDiscriminator(step, md, d); err != nil {
				return err
			}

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

func (s *Schema) decodeRepeatedElement(step LayoutStep, md protoreflect.MessageDescriptor, msg protoreflect.Message, d *layoutDecoder, ctx *evalContext, terminal bool) error {
	f, ok := s.fieldByNameOf(md, protoreflect.Name(step.Field))
	if !ok || !f.Desc.IsList() {
		return &Error{Code: ErrInvalidDescriptor, Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "repeated-element step references an unknown or non-repeated field " + step.Field}
	}
	declaredLength, haveLength := d.consumeNamedLength(step.Field)
	if !haveLength && step.LengthFromField != "" {
		sourceLength, ok, err := s.layoutLengthFromField(md, msg, step.LengthFromField)
		if err != nil {
			return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
		}
		if !ok {
			return &Error{Code: ErrMissingMandatory, Field: step.LengthFromField, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "repeated field length source has not been decoded"}
		}
		declaredLength, haveLength = sourceLength, true
	}
	if haveLength {
		if declaredLength < 0 || d.cursor+declaredLength > d.limit {
			return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("declared repeated field length %d exceeds the available %d octets", declaredLength, d.limit-d.cursor)}
		}
		if step.Termination == layoutTerminationNextMarker {
			return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "a length-delimited repeated list with next-marker termination is not implemented"}
		}
	} else if step.Termination == layoutTerminationContainerEnd && !terminal {
		return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "container-end repeated list cannot precede another layout block without an explicit length boundary"}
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
			if !countSourceFieldAvailable(msg, cfd) {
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
	if s.layoutRuleMayConsumeRemaining(layoutRule, map[string]bool{}) {
		if !terminal || step.Termination == layoutTerminationNextMarker || (count >= 0 && count > 1) {
			return &Error{Code: ErrUnsupportedRule, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
				Message: "repeated element layout may consume the remaining octets and cannot be delimited for this list"}
		}
	}
	list := msg.Mutable(f.Desc).List()
	oldLimit := d.limit
	declaredEnd := d.cursor
	if haveLength {
		declaredEnd = d.cursor + declaredLength
		d.limit = declaredEnd
	}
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
			if d.cursor >= d.limit {
				break
			}
			if d.cursor+width > d.limit {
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
		if d.cursor >= d.limit && count < 0 {
			break
		}
		elem := dynamicpb.NewMessage(f.Desc.Message())
		consumed, err := s.decodeLayout(layoutRule, f.Desc.Message(), elem, d.data[d.cursor:d.limit], ctx)
		if err != nil {
			return addOffsetBase(err, d.cursor)
		}
		if consumed < 0 || (consumed == 0 && count < 0) {
			return &Error{Code: ErrInvalidLength, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
				Message: "list element layout consumed no octets"}
		}
		list.Append(protoreflect.ValueOfMessage(elem))
		d.cursor += consumed
	}
	if haveLength {
		if d.cursor != declaredEnd {
			return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("declared repeated field length %d does not match the %d octets consumed by its elements", declaredLength, d.cursor-(declaredEnd-declaredLength))}
		}
		d.limit = oldLimit
	}
	if count >= 0 && countRule != nil {
		if list.Len() != count {
			return &Error{Code: ErrInvalidLength, Offset: d.cursor, MessageTy: string(md.FullName()), RuleID: countRule.ID,
				Message: "decoded element count differs from the encoded count field"}
		}
		derived, err := s.deriveCount(countRule, msg, ctx)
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
func (s *Schema) deriveCount(rule *Rule, msg protoreflect.Message, ctx *evalContext) (int, error) {
	if rule == nil || rule.Count == nil {
		return 0, newError(ErrInvalidDescriptor, "nil count rule")
	}
	cr := rule.Count
	current := msg.Descriptor().FullName()
	if err := checkCrossMessageFieldRef(rule, "count field", cr.CountField, current); err != nil {
		return 0, err
	}
	if cr.DiscriminatorField != nil {
		if err := checkCrossMessageFieldRef(rule, "count discriminator", *cr.DiscriminatorField, current); err != nil {
			return 0, err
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
		return s.resolveListLength(listRef, msg, ctx, rule)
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

// resolveListLength resolves the repeated list a count rule measures. A
// list declared on another message must name a live message instance reachable
// through the active scope stack (current, ancestor or direct child). An absent
// reachable child has an empty list.
func (s *Schema) resolveListLength(ref FieldRef, msg protoreflect.Message, ctx *evalContext, rule *Rule) (int, error) {
	if ref.Field == "" {
		return 0, &Error{Code: ErrInvalidDescriptor, Offset: -1,
			Message: "count rule list field has no field name"}
	}
	target := msg
	if ref.Message != "" && ref.Message != string(msg.Descriptor().FullName()) {
		md, err := s.resolveMessage(ref.Message)
		if err != nil {
			return 0, err
		}
		instance, present, reachable, err := s.resolveMessageInstance(ref.Message, msg, ctx)
		if err != nil {
			return 0, err
		}
		if !reachable {
			id := ""
			if rule != nil {
				id = rule.ID
			}
			return 0, &Error{Code: ErrUnsupportedRule, RuleID: id, Field: ref.Field, MessageTy: ref.Message, Offset: -1,
				Message: "count rule list field message is not present in the active scope"}
		}
		fd := md.Fields().ByName(protoreflect.Name(ref.Field))
		if fd == nil || !fd.IsList() {
			id := ""
			if rule != nil {
				id = rule.ID
			}
			return 0, &Error{Code: ErrUnsupportedRule, RuleID: id, Field: ref.Field, MessageTy: ref.Message, Offset: -1,
				Message: "count rule list field in another message does not exist or is not repeated"}
		}
		if !present {
			return 0, nil
		}
		target = instance
	}
	fd := target.Descriptor().Fields().ByName(protoreflect.Name(ref.Field))
	if fd == nil {
		return 0, &Error{Code: ErrInvalidDescriptor, Field: ref.Field, Offset: -1,
			Message: "count rule list field does not exist"}
	}
	if !fd.IsList() {
		return 0, &Error{Code: ErrInvalidDescriptor, Field: ref.Field, Offset: -1,
			Message: "count rule list field is not repeated"}
	}
	return target.Get(fd).List().Len(), nil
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
		before := *e
		fn(e)
		// Preserve the most specific location supplied by the inner operation.
		if before.Field != "" {
			e.Field = before.Field
		}
		if before.RuleID != "" {
			e.RuleID = before.RuleID
		}
		if before.RuleKind != "" {
			e.RuleKind = before.RuleKind
		}
		if before.MessageTy != "" {
			e.MessageTy = before.MessageTy
		}
		if before.ContextKey != "" {
			e.ContextKey = before.ContextKey
		}
		if before.Offset >= 0 {
			e.Offset = before.Offset
		}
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
