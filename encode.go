package nascodec

import (
	"fmt"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// EncodeOptions supplies decisions needed only when a conditional NAS wire
// layout cannot be determined from the current message and its descriptor.
// It is not a facility for supplying procedure, session or network state.
type EncodeOptions struct {
	Context map[string]bool
}

// Encode serializes a typed ProtoBuf NAS message into real 3GPP NAS wire bytes
// using the same DescriptorSet metadata and rule interpreter as Decode.
// proto.Marshal is never used as the NAS encoder.
func (s *Schema) Encode(message proto.Message, opts EncodeOptions) ([]byte, error) {
	return s.encode(message, opts, nil)
}

// encode is the shared implementation behind Encode. observer is nil in the
// production build; the Phase 2-E experiment build installs a diagnostic
// observer without changing Encode's behavior.
func (s *Schema) encode(message proto.Message, opts EncodeOptions, observer phase2eObserver) ([]byte, error) {
	if message == nil {
		return nil, newError(ErrInvalidMessage, "nil ProtoBuf message")
	}
	m := message.ProtoReflect()
	md := m.Descriptor()
	mt, ok := s.messages[md.FullName()]
	if !ok {
		return nil, &Error{Code: ErrNotNASMessage, Offset: -1, MessageTy: string(md.FullName()),
			Message: "ProtoBuf message descriptor is not a NAS message declared by the loaded DescriptorSet"}
	}
	if err := checkDescriptorCompatibility(mt.Desc, md); err != nil {
		return nil, err
	}
	ctx := &evalContext{
		schema:      s,
		messageType: mt,
		direction:   messageDirection(mt.Meta.Direction),
		context:     opts.Context,
		phase2e:     observer,
	}
	ctx.pushScope(m)
	defer ctx.popScope()
	// Check message-internal constraints before writing any octet. The shared
	// walk deliberately does not enforce caller-owned procedure/network state.
	if err := s.validateMessageConditions(mt, m, ctx, false); err != nil {
		return nil, err
	}

	out := make([]byte, 0, 64)
	header, err := s.encodeHeader(mt, m, ctx)
	if err != nil {
		return nil, err
	}
	out = append(out, header...)
	mandatory, err := s.encodeMandatoryPart(mt, m, ctx)
	if err != nil {
		return nil, err
	}
	out = append(out, mandatory...)

	for _, f := range mt.ieFields {
		if f.Desc.IsList() {
			// A repeatable IE is one occurrence per list element. Every
			// occurrence is framed by the same IEI; the list order is the wire
			// order and is preserved by Decode and Encode.
			list := m.Get(f.Desc).List()
			for i := 0; i < list.Len(); i++ {
				framed, err := s.encodeIEOccurrence(f, list.Get(i).Message(), ctx)
				if err != nil {
					return nil, err
				}
				out = append(out, framed...)
			}
			continue
		}
		if !fieldIsPresent(m, f.Desc) {
			// An absent IE needs no inclusion decision and therefore no
			// caller context.
			continue
		}
		framed, err := s.encodeIEOccurrence(f, m.Get(f.Desc).Message(), ctx)
		if err != nil {
			return nil, err
		}
		out = append(out, framed...)
	}
	return out, nil
}

// encodeIEOccurrence frames one IE occurrence. Inclusion conditions, required
// repetitions and cross-message condition references were already validated
// against the complete ProtoBuf tree by Encode's scope-aware walk.
func (s *Schema) encodeIEOccurrence(f *Field, element protoreflect.Message, ctx *evalContext) ([]byte, error) {
	if f.Desc.Kind() != protoreflect.MessageKind {
		return nil, &Error{Code: ErrUnsupportedFormat, Field: string(f.Desc.Name()), Offset: -1,
			Message: "a NAS information element occurrence must be a message-typed field"}
	}
	if err := s.checkIEExecutable(f.Desc.Message()); err != nil {
		return nil, annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()) })
	}
	value, err := s.encodeMessageValue(f.Desc.Message(), element, ctx)
	if err != nil {
		return nil, annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()) })
	}
	if err := validateValueOctets(f, len(value)); err != nil {
		return nil, err
	}
	return appendIEFrame(nil, f, value)
}

// encodeHeader writes the fixed mandatory V header through the derived bit
// layout. A trailing variable bytes field is accepted only for a
// non-dispatchable outer message; it is appended after the fixed prefix.
func (s *Schema) encodeHeader(mt *MessageType, m protoreflect.Message, ctx *evalContext) ([]byte, error) {
	return s.encodeFixedFields(mt, mt.headerLayout, mt.fixedHeaderOctets, m, false, true, ctx)
}

// encodeFixedFields writes one fixed V block through its derived bit layout.
// requireMessagePresence enforces that a mandatory message-typed V field is
// present in the ProtoBuf input; header V fields follow the header presence
// policy and are always emitted.
func (s *Schema) encodeFixedFields(mt *MessageType, layouts []headerFieldLayout, fixedOctets int, m protoreflect.Message, requireMessagePresence, checkEPD bool, ctx *evalContext) ([]byte, error) {
	fixed := make([]byte, fixedOctets)
	var variable []byte
	for _, layout := range layouts {
		f := layout.field
		fd := f.Desc
		if f.Delegation != nil {
			if err := s.checkRuleExecutable(f.Delegation); err != nil {
				return nil, annotate(err, func(e *Error) { e.Field = string(fd.Name()) })
			}
		}
		if layout.variable {
			if fd.Kind() != protoreflect.BytesKind {
				return nil, &Error{Code: ErrUnsupportedFormat, Field: string(fd.Name()), Offset: -1,
					MessageTy: string(mt.Desc.FullName()), Message: "variable-width mandatory header field must be bytes"}
			}
			raw := m.Get(fd).Bytes()
			if err := validateValueOctets(f, len(raw)); err != nil {
				return nil, err
			}
			variable = append(variable, raw...)
			continue
		}
		if fd.Kind() == protoreflect.BytesKind {
			if layout.bitOffset%8 != 0 || layout.bitWidth%8 != 0 {
				return nil, &Error{Code: ErrUnsupportedFormat, Field: string(fd.Name()), Offset: -1,
					MessageTy: string(mt.Desc.FullName()), Message: "a byte-typed mandatory header field must be octet-aligned"}
			}
			raw := m.Get(fd).Bytes()
			n := layout.bitWidth / 8
			if len(raw) != n {
				return nil, &Error{Code: ErrInvalidLength, Field: string(fd.Name()), Offset: layout.bitOffset / 8,
					MessageTy: string(mt.Desc.FullName()),
					Message:   fmt.Sprintf("mandatory header field carries %d octets, schema declares %d", len(raw), n)}
			}
			if err := validateValueOctets(f, len(raw)); err != nil {
				return nil, err
			}
			copy(fixed[layout.bitOffset/8:], raw)
			continue
		}
		if fd.Kind() == protoreflect.MessageKind {
			if requireMessagePresence && !fieldIsPresent(m, fd) {
				return nil, &Error{Code: ErrMissingMandatory, Field: string(fd.Name()), Offset: -1,
					MessageTy: string(mt.Desc.FullName()), Message: "mandatory message-typed V field is absent from the ProtoBuf message"}
			}
			if err := s.checkIEExecutable(fd.Message()); err != nil {
				return nil, annotate(err, func(e *Error) { e.Field = string(fd.Name()) })
			}
			encoded, err := s.encodeMessageValue(fd.Message(), m.Get(fd).Message(), ctx)
			if err != nil {
				return nil, annotate(err, func(e *Error) { e.Field = string(fd.Name()) })
			}
			if err := validateValueOctets(f, len(encoded)); err != nil {
				return nil, err
			}
			n := (layout.bitWidth + 7) / 8
			if len(encoded) > n {
				return nil, &Error{Code: ErrInvalidLength, Offset: layout.bitOffset / 8, Field: string(fd.Name()),
					MessageTy: string(mt.Desc.FullName()),
					Message:   fmt.Sprintf("message-typed fixed field encodes to %d octets, field width is %d bits", len(encoded), layout.bitWidth)}
			}
			var v uint64
			for _, b := range encoded {
				v = v<<8 | uint64(b)
			}
			if layout.bitWidth < 64 && v >= uint64(1)<<uint(layout.bitWidth) {
				return nil, &Error{Code: ErrInvalidMessage, Offset: layout.bitOffset / 8, Field: string(fd.Name()),
					MessageTy: string(mt.Desc.FullName()), Message: "message-typed fixed field value does not fit its declared bit width"}
			}
			writeBitsAt(fixed, layout.bitOffset, layout.bitWidth, v)
			continue
		}
		v := headerValue(m, f)
		if f == mt.Selector {
			if uint32(v) != mt.Meta.MessageTypeCode {
				return nil, &Error{Code: ErrHeaderMismatch, Offset: layout.bitOffset / 8, Field: string(fd.Name()),
					Message: fmt.Sprintf("message type value 0x%02X does not match descriptor metadata 0x%02X", v, mt.Meta.MessageTypeCode)}
			}
		} else if checkEPD && fd.Kind() == protoreflect.EnumKind && fd.Enum() != nil {
			if fd.Enum().Values().ByNumber(protoreflect.EnumNumber(mt.Meta.ExtendedProtocolDiscriminator)) != nil &&
				uint32(v) != mt.Meta.ExtendedProtocolDiscriminator {
				return nil, &Error{Code: ErrHeaderMismatch, Offset: layout.bitOffset / 8, Field: string(fd.Name()),
					Message: fmt.Sprintf("extended protocol discriminator 0x%02X does not match descriptor metadata 0x%02X", v, mt.Meta.ExtendedProtocolDiscriminator)}
			}
		}
		if err := validateValueRange(f, v); err != nil {
			return nil, err
		}
		writeBitsAt(fixed, layout.bitOffset, layout.bitWidth, v)
	}
	return append(fixed, variable...), nil
}

// appendMandatoryFrame writes the LV/LV-E framing of one mandatory non-IEI
// field.
func appendMandatoryFrame(out []byte, f *Field, value []byte) ([]byte, error) {
	switch f.Meta.Format {
	case ieFormatLV:
		if len(value) > 255 {
			return nil, &Error{Code: ErrInvalidLength, Field: string(f.Desc.Name()), Offset: -1,
				Message: "mandatory LV value exceeds one-octet length"}
		}
		out = append(out, byte(len(value)))
	case ieFormatLVE:
		if len(value) > 65535 {
			return nil, &Error{Code: ErrInvalidLength, Field: string(f.Desc.Name()), Offset: -1,
				Message: "mandatory LV-E value exceeds two-octet length"}
		}
		out = append(out, byte(len(value)>>8), byte(len(value)))
	default:
		return nil, &Error{Code: ErrUnsupportedFormat, Field: string(f.Desc.Name()), Offset: -1,
			Message: fmt.Sprintf("mandatory non-IEI field has unsupported format %d", f.Meta.Format)}
	}
	return append(out, value...), nil
}

// encodeMandatoryPart encodes the mandatory imperative part in encoding order.
func (s *Schema) encodeMandatoryPart(mt *MessageType, m protoreflect.Message, ctx *evalContext) ([]byte, error) {
	var out []byte
	if mt.fixedMandatoryVOctets > 0 {
		fixed, err := s.encodeFixedFields(mt, mt.mandatoryLayout, mt.fixedMandatoryVOctets, m, true, false, ctx)
		if err != nil {
			return nil, err
		}
		out = append(out, fixed...)
	}
	for _, f := range mt.Mandatory {
		if f.Meta.Format == ieFormatV {
			continue
		}
		// Mandatory scalar/bytes/string fields are always emitted, including
		// their zero value; only a missing message-typed value is unambiguously
		// absent from a proto3 message.
		if f.Desc.Kind() == protoreflect.MessageKind && !fieldIsPresent(m, f.Desc) {
			return nil, &Error{Code: ErrMissingMandatory, Field: string(f.Desc.Name()), Offset: -1,
				MessageTy: string(mt.Desc.FullName()), Message: "mandatory non-IEI field is absent from the ProtoBuf message"}
		}
		if f.Delegation != nil {
			if err := s.checkRuleExecutable(f.Delegation); err != nil {
				return nil, annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()) })
			}
		}
		fd := f.Desc
		if fd.IsList() {
			return nil, &Error{Code: ErrUnsupportedFormat, MessageTy: string(mt.Desc.FullName()), Field: string(fd.Name()), Offset: -1,
				Message: "repeated mandatory non-IEI fields are not implemented"}
		}
		var value []byte
		switch fd.Kind() {
		case protoreflect.MessageKind:
			if err := s.checkIEExecutable(fd.Message()); err != nil {
				return nil, annotate(err, func(e *Error) { e.Field = string(fd.Name()) })
			}
			encoded, err := s.encodeMessageValue(fd.Message(), m.Get(fd).Message(), ctx)
			if err != nil {
				return nil, annotate(err, func(e *Error) {
					e.MessageTy = string(mt.Desc.FullName())
					e.Field = string(fd.Name())
				})
			}
			value = encoded
		case protoreflect.BytesKind:
			value = append([]byte(nil), m.Get(fd).Bytes()...)
		case protoreflect.StringKind:
			value = []byte(m.Get(fd).String())
		default:
			if f.Meta.ValueMinOctets == nil {
				return nil, &Error{Code: ErrUnsupportedRule, MessageTy: string(mt.Desc.FullName()), Field: string(fd.Name()), Offset: -1,
					Message: "mandatory non-IEI scalar field declares no fixed octet width"}
			}
			width := int(*f.Meta.ValueMinOctets)
			if f.Meta.ValueMaxOctets != nil && int(*f.Meta.ValueMaxOctets) != width {
				return nil, &Error{Code: ErrUnsupportedRule, MessageTy: string(mt.Desc.FullName()), Field: string(fd.Name()), Offset: -1,
					Message: "mandatory non-IEI scalar field has a variable octet width"}
			}
			if width < 1 || width > 8 {
				return nil, &Error{Code: ErrInvalidDescriptor, MessageTy: string(mt.Desc.FullName()), Field: string(fd.Name()), Offset: -1,
					Message: fmt.Sprintf("mandatory non-IEI scalar width %d is not supported", width)}
			}
			v := scalarEncodeValue(fd, m)
			if err := validateValueRange(f, v); err != nil {
				return nil, err
			}
			value = writeUint(nil, v, width)
		}
		if err := validateValueOctets(f, len(value)); err != nil {
			return nil, err
		}
		framed, err := appendMandatoryFrame(out, f, value)
		if err != nil {
			return nil, err
		}
		out = framed
	}
	return out, nil
}

// checkDescriptorCompatibility rejects a ProtoBuf message whose shape does not
// match the DescriptorSet's message descriptor (for example a generated type from
// a different schema version).
func checkDescriptorCompatibility(want, got protoreflect.MessageDescriptor) error {
	if want.FullName() != got.FullName() {
		return &Error{Code: ErrNotNASMessage, Offset: -1, MessageTy: string(got.FullName()),
			Message: "message descriptor full name differs from the schema"}
	}
	if want.Fields().Len() != got.Fields().Len() {
		return &Error{Code: ErrNotNASMessage, Offset: -1, MessageTy: string(got.FullName()),
			Message: "message field count differs from the schema; the message was built from a different schema"}
	}
	for i := 0; i < want.Fields().Len(); i++ {
		wd := want.Fields().Get(i)
		gd := got.Fields().ByNumber(wd.Number())
		if gd == nil || gd.Kind() != wd.Kind() || gd.Cardinality() != wd.Cardinality() {
			return &Error{Code: ErrNotNASMessage, Offset: -1, MessageTy: string(got.FullName()),
				Message: fmt.Sprintf("field %d differs from the schema", wd.Number())}
		}
	}
	return nil
}

// headerValue reads one mandatory header field as an integer.
func headerValue(m protoreflect.Message, f *Field) uint64 {
	v := m.Get(f.Desc)
	switch f.Desc.Kind() {
	case protoreflect.EnumKind:
		return uint64(v.Enum())
	case protoreflect.BoolKind:
		if v.Bool() {
			return 1
		}
		return 0
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind, protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return v.Uint()
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
		protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		return uint64(v.Int())
	}
	return 0
}

func validateScalarRange(f *Field, v uint64) error {
	if f.Meta.ValueMin != nil && v < *f.Meta.ValueMin {
		return &Error{Code: ErrValueRange, Field: string(f.Desc.Name()), Offset: -1,
			Message: fmt.Sprintf("value %d is below the declared minimum %d", v, *f.Meta.ValueMin)}
	}
	if f.Meta.ValueMax != nil && v > *f.Meta.ValueMax {
		// Only enforce maxima that fit the carrier width; a header field's
		// value_max may describe an IE value domain.
		if f.Meta.ValueMaxOctets == nil {
			return &Error{Code: ErrValueRange, Field: string(f.Desc.Name()), Offset: -1,
				Message: fmt.Sprintf("value %d is above the declared maximum %d", v, *f.Meta.ValueMax)}
		}
	}
	return nil
}

// appendIEFrame writes the IEI/value framing of one occurrence.
func appendIEFrame(out []byte, f *Field, value []byte) ([]byte, error) {
	if f.Meta.IEI == nil {
		return nil, &Error{Code: ErrInvalidDescriptor, Field: string(f.Desc.Name()), Offset: -1,
			Message: "optional field has no IEI metadata"}
	}
	iei := byte(*f.Meta.IEI)
	width := 8
	if f.Meta.IEIWidthBits != nil {
		width = int(*f.Meta.IEIWidthBits)
	}
	switch f.Meta.Format {
	case ieFormatT:
		if width != 8 {
			return nil, &Error{Code: ErrUnsupportedFormat, Field: string(f.Desc.Name()), Offset: -1,
				Message: "a type-only IE requires an 8-bit IEI"}
		}
		if len(value) != 0 {
			return nil, &Error{Code: ErrInvalidMessage, Field: string(f.Desc.Name()), Offset: -1,
				Message: "a type-only IE cannot carry a value part"}
		}
		out = append(out, iei)
		return out, nil
	case ieFormatTV:
		if width == 4 {
			if len(value) != 1 {
				return nil, &Error{Code: ErrInvalidLength, Field: string(f.Desc.Name()), Offset: -1,
					Message: "type 1 IE value must be one half octet"}
			}
			out = append(out, iei<<4|(value[0]&0x0F))
			return out, nil
		}
		out = append(out, iei)
		out = append(out, value...)
		return out, nil
	case ieFormatTLV:
		if len(value) > 255 {
			return nil, &Error{Code: ErrInvalidLength, Field: string(f.Desc.Name()), Offset: -1,
				Message: "TLV value exceeds one-octet length"}
		}
		out = append(out, iei, byte(len(value)))
		out = append(out, value...)
		return out, nil
	case ieFormatTLVE:
		if len(value) > 65535 {
			return nil, &Error{Code: ErrInvalidLength, Field: string(f.Desc.Name()), Offset: -1,
				Message: "TLV-E value exceeds two-octet length"}
		}
		out = append(out, iei, byte(len(value)>>8), byte(len(value)))
		out = append(out, value...)
		return out, nil
	}
	return nil, &Error{Code: ErrUnsupportedFormat, Field: string(f.Desc.Name()), Offset: -1,
		Message: fmt.Sprintf("IE format %d is not implemented by this engine build", f.Meta.Format)}
}

// encodeMessageValue encodes one IE value part / message value part.
func (s *Schema) encodeMessageValue(md protoreflect.MessageDescriptor, msg protoreflect.Message, ctx *evalContext) ([]byte, error) {
	if err := s.checkIEExecutable(md); err != nil {
		return nil, err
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
			return nil, newError(ErrInvalidDescriptor, "layout rule %q is referenced but not registered", layoutRuleID)
		}
		return s.encodeLayout(rule, md, msg, ctx)
	}
	return s.encodeValueFields(md, msg, ctx)
}

func (s *Schema) encodeValueFields(md protoreflect.MessageDescriptor, msg protoreflect.Message, ctx *evalContext) ([]byte, error) {
	ctx.pushScope(msg)
	defer ctx.popScope()
	plan, err := s.fieldPlan(md)
	if err != nil {
		return nil, err
	}
	e := &layoutEncoder{}
	groups, err := s.valuePlanOneofGroups(md, plan)
	if err != nil {
		return nil, err
	}
	processedOneofs := make(map[protoreflect.FullName]bool)
	placementPlans := s.placementPlansForMessage(md)
	placementFields := placementFieldSet(placementPlans)
	variableTail := len(placementPlans) > 0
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
				return nil, newError(ErrInvalidDescriptor, "value-plan oneof %s has no field group", oneof.FullName())
			}
			variable, err := s.encodeValueOneof(group, md, msg, ctx, e)
			if err != nil {
				return nil, err
			}
			if variable {
				variableTail = true
			}
			selected := msg.WhichOneof(oneof)
			fieldAnchor := ""
			if selected != nil {
				fieldAnchor = string(selected.Name())
			}
			if err := s.encodePlacementAfterAnchor(md, fieldAnchor, string(oneof.Name()), msg, ctx, e); err != nil {
				return nil, err
			}
			continue
		}
		if fd.IsList() {
			list := msg.Get(fd).List()
			if list.Len() == 0 {
				if err := s.encodePlacementAfterAnchor(md, string(fd.Name()), "", msg, ctx, e); err != nil {
					return nil, err
				}
				continue
			}
			if f.ElementLayout == nil || f.ElementLayout.ElementLayout == nil {
				return nil, &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), MessageTy: string(md.FullName()), Offset: -1,
					Message: "repeated field without a declared element-layout rule is not supported"}
			}
			if f.Count != nil {
				derived, err := s.deriveCount(f.Count, msg, ctx)
				if err != nil {
					return nil, err
				}
				if derived != list.Len() {
					return nil, &Error{Code: ErrInvalidLength, Field: string(fd.Name()), RuleID: f.Count.ID, Offset: -1,
						MessageTy: string(md.FullName()), Message: fmt.Sprintf("count rule derives %d but the list carries %d elements", derived, list.Len())}
				}
				if err := validateCountBounds(f.Count, list.Len()); err != nil {
					return nil, err
				}
			}
			for i := 0; i < list.Len(); i++ {
				elem := list.Get(i).Message()
				bytes, err := s.encodeLayout(f.ElementLayout, fd.Message(), elem, ctx)
				if err != nil {
					return nil, err
				}
				e.appendBytes(bytes)
			}
			if err := s.encodePlacementAfterAnchor(md, string(fd.Name()), "", msg, ctx, e); err != nil {
				return nil, err
			}
			continue
		}
		if fd.Kind() == protoreflect.MessageKind {
			variable, err := s.encodeValueMessageField(f, plan, i, md, msg, ctx, e)
			if err != nil {
				return nil, err
			}
			if variable {
				variableTail = true
			}
			if err := s.encodePlacementAfterAnchor(md, string(fd.Name()), "", msg, ctx, e); err != nil {
				return nil, err
			}
			continue
		}
		if fd.Kind() == protoreflect.StringKind {
			if f.Meta.BitOctet != nil || f.Meta.BitWidth != nil {
				return nil, &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), MessageTy: string(md.FullName()), Offset: -1,
					Message: "string value field with bit coordinates is not supported"}
			}
			if !valuePlanFieldTerminal(plan, i) {
				return nil, &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), MessageTy: string(md.FullName()), Offset: -1,
					Message: "non-terminal string value field is not supported"}
			}
			if err := s.checkRuleExecutable(f.Delegation); err != nil {
				return nil, annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
			}
			raw, err := stringFieldBytes(fd, msg)
			if err != nil {
				return nil, annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
			}
			if err := validateValueOctets(f, len(raw)); err != nil {
				return nil, annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
			}
			e.appendBytes(raw)
			variableTail = true
			if err := s.encodePlacementAfterAnchor(md, string(fd.Name()), "", msg, ctx, e); err != nil {
				return nil, err
			}
			continue
		}
		if f.LengthDeriv != nil {
			if err := s.registerValueLengthField(f, md, msg, ctx, e); err != nil {
				return nil, err
			}
			if err := s.encodePlacementAfterAnchor(md, string(fd.Name()), "", msg, ctx, e); err != nil {
				return nil, err
			}
			continue
		}
		if f.Meta.BitOctet == nil || f.Meta.BitWidth == nil {
			if fd.Kind() == protoreflect.BytesKind {
				if !valuePlanFieldTerminal(plan, i) {
					return nil, &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), MessageTy: string(md.FullName()), Offset: -1,
						Message: "non-terminal unframed bytes value field is not supported"}
				}
				if err := s.checkRuleExecutable(f.Delegation); err != nil {
					return nil, annotate(err, func(err *Error) { err.Field = string(fd.Name()) })
				}
				raw := msg.Get(fd).Bytes()
				if err := validateValueOctets(f, len(raw)); err != nil {
					return nil, annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
				}
				e.appendBytes(raw)
				variableTail = true
				continue
			}
			return nil, &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), MessageTy: string(md.FullName()), Offset: -1,
				Message: "value field has no bit coordinates and no supported generic fallback"}
		}
		if fd.Kind() == protoreflect.BytesKind {
			// A byte field with bit coordinates (for example the trailing spare
			// octets of 5GSM capability) is written octet-aligned at its start
			// coordinate; an empty value means the optional trailing octets are
			// absent.
			raw := msg.Get(fd).Bytes()
			if len(raw) == 0 {
				continue
			}
			if f.Meta.BitMSB != nil && *f.Meta.BitMSB != 8 {
				return nil, &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), MessageTy: string(md.FullName()), Offset: -1,
					Message: "byte field with a non-octet-aligned start coordinate is not implemented"}
			}
			if len(raw)*8 > int(*f.Meta.BitWidth) {
				return nil, &Error{Code: ErrInvalidMessage, Field: string(fd.Name()), MessageTy: string(md.FullName()), Offset: -1,
					Message: "byte field value exceeds its declared bit width"}
			}
			e.writeBytesAt(int(*f.Meta.BitOctet), raw)
			if err := s.encodePlacementAfterAnchor(md, string(fd.Name()), "", msg, ctx, e); err != nil {
				return nil, err
			}
			continue
		}
		if f.Meta.Presence != presenceMandatory && !fieldIsPresent(msg, fd) {
			// Implicit-presence value fields at their default value are not
			// written; the canonical value length is derived from the widest
			// populated field.
			continue
		}
		v, err := s.valueFieldEncodeValue(f, msg, ctx)
		if err != nil {
			return nil, err
		}
		if f.Meta.BitOctet != nil && f.Meta.BitWidth != nil {
			if err := validateScalarRange(f, v); err != nil {
				return nil, annotate(err, func(err *Error) { err.Field = string(fd.Name()) })
			}
			octet := int(*f.Meta.BitOctet)
			msb := 8
			if f.Meta.BitMSB != nil {
				msb = int(*f.Meta.BitMSB)
			}
			width := int(*f.Meta.BitWidth)
			e.writeBits(octet, msb, width, v)
			if err := s.encodePlacementAfterAnchor(md, string(fd.Name()), "", msg, ctx, e); err != nil {
				return nil, err
			}
			continue
		}
	}
	valueOctets := e.maxOctet()
	if !variableTail {
		valueOctets, err = s.deriveValueOctets(md, valueOctets)
		if err != nil {
			return nil, err
		}
	}
	if len(e.pendingLengths) > 0 {
		if e.maxOctet() > valueOctets {
			return nil, &Error{Code: ErrInvalidMessage, Offset: -1, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("encoded value needs %d octets but the schema declares %d", e.maxOctet(), valueOctets)}
		}
		e.ensureOctets(valueOctets)
		e.noteOctetEnd(valueOctets)
		if err := s.finalizeLayoutLengths(e, md); err != nil {
			return nil, err
		}
	}
	value, err := e.finish(valueOctets, md)
	if err != nil {
		return nil, err
	}
	if err := s.writeFixedRegions(md, value); err != nil {
		return nil, err
	}
	if err := s.validateMessageValueOctets(md, len(value)); err != nil {
		return nil, err
	}
	return value, nil
}

// valueFieldEncodeValue reads a scalar field value for encoding, deriving count
// or length fields from their rules when declared.
func (s *Schema) valueFieldEncodeValue(f *Field, msg protoreflect.Message, ctx *evalContext) (uint64, error) {
	if f.Count != nil {
		derived, err := s.deriveCount(f.Count, msg, ctx)
		if err != nil {
			return 0, err
		}
		if err := validateCountBounds(f.Count, derived); err != nil {
			return 0, err
		}
		return uint64(derived), nil
	}
	if f.LengthDeriv != nil {
		return 0, &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), RuleID: f.LengthDeriv.ID, Offset: -1,
			Message: "derived length field outside an element layout is not implemented"}
	}
	return scalarEncodeValue(f.Desc, msg), nil
}

func scalarEncodeValue(fd protoreflect.FieldDescriptor, msg protoreflect.Message) uint64 {
	v := msg.Get(fd)
	switch fd.Kind() {
	case protoreflect.EnumKind:
		return uint64(v.Enum())
	case protoreflect.BoolKind:
		if v.Bool() {
			return 1
		}
		return 0
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind, protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return v.Uint()
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
		protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		return uint64(v.Int())
	}
	return 0
}

// deriveValueOctets returns the encoded value-part width: the declared fixed
// width when the IE has one, otherwise the widest populated field, bounded below
// by the declared minimum.
func (s *Schema) deriveValueOctets(md protoreflect.MessageDescriptor, fieldOctets int) (int, error) {
	if wm, ok := s.wireMeta[md.FullName()]; ok && wm.ValueOctets != nil && *wm.ValueOctets == 0 && fieldOctets == 0 {
		// An explicitly empty value (for example an empty ePCO support
		// indicator) must stay zero octets; the generic fallback below would
		// otherwise invent one octet.
		return 0, nil
	}
	if im, ok := s.ieMeta[md.FullName()]; ok {
		if im.ValueMinOctets != nil && im.ValueMaxOctets != nil && *im.ValueMinOctets == *im.ValueMaxOctets {
			return int(*im.ValueMinOctets), nil
		}
	}
	if n, ok := s.fixedValuePlanOctets(md); ok {
		return n, nil
	}
	n := fieldOctets
	if wm, ok := s.wireMeta[md.FullName()]; ok && wm.ValueOctets != nil {
		if int(*wm.ValueOctets) > n {
			n = int(*wm.ValueOctets)
		}
	}
	if im, ok := s.ieMeta[md.FullName()]; ok && im.ValueMinOctets != nil {
		if int(*im.ValueMinOctets) > n {
			n = int(*im.ValueMinOctets)
		}
	}
	if n == 0 {
		n = 1
	}
	return n, nil
}

// layoutEncoder grows an octet buffer while writing fields at absolute bit
// coordinates and sequential steps at a cursor.
type layoutEncoder struct {
	data                       []byte
	cursor                     int
	baseOctet                  int
	maxEnd                     int
	pendingLengths             []*pendingLayoutLength
	capturedLengths            map[string][]int
	writtenOneofDiscriminators map[string]uint64
	sharedOneofs               map[string]sharedOneofState
}

func (e *layoutEncoder) ensureOctets(n int) {
	if len(e.data) < n {
		grown := make([]byte, n)
		copy(grown, e.data)
		e.data = grown
	}
}

func (e *layoutEncoder) noteOctetEnd(n int) {
	if n > e.maxEnd {
		e.maxEnd = n
	}
	if n > e.cursor {
		e.cursor = n
	}
}

func (e *layoutEncoder) maxOctet() int {
	if e.cursor > e.maxEnd {
		return e.cursor
	}
	return e.maxEnd
}

func (e *layoutEncoder) writeBits(octet, msb, width int, v uint64) {
	octet += e.baseOctet
	e.ensureOctets((bitOffset(octet, msb) + width + 7) / 8)
	writeBits(e.data, octet, msb, width, v)
	e.noteOctetEnd((bitOffset(octet, msb) + width + 7) / 8)
}

func (e *layoutEncoder) writeBytesAt(octet int, raw []byte) {
	octet += e.baseOctet
	e.ensureOctets(octet - 1 + len(raw))
	copy(e.data[octet-1:], raw)
	e.noteOctetEnd(octet - 1 + len(raw))
}

func (e *layoutEncoder) appendBytes(b []byte) {
	e.ensureOctets(e.cursor + len(b))
	copy(e.data[e.cursor:], b)
	e.cursor += len(b)
	e.noteOctetEnd(e.cursor)
}

func (e *layoutEncoder) writeUintCursor(v uint64, n int) {
	e.ensureOctets(e.cursor + n)
	for i := 0; i < n; i++ {
		e.data[e.cursor+i] = byte(v >> uint((n-1-i)*8))
	}
	e.cursor += n
	e.noteOctetEnd(e.cursor)
}

// finish pads to valueOctets, enforces the declared width, writes fixed bit
// regions and returns the value part.
func (e *layoutEncoder) finish(valueOctets int, md protoreflect.MessageDescriptor) ([]byte, error) {
	if e.maxOctet() > valueOctets {
		return nil, &Error{Code: ErrInvalidMessage, Offset: -1, MessageTy: string(md.FullName()),
			Message: fmt.Sprintf("encoded value needs %d octets but the schema declares %d", e.maxOctet(), valueOctets)}
	}
	e.ensureOctets(valueOctets)
	out := e.data[:valueOctets]
	return out, nil
}

// encodeLayout interprets one element layout program and returns the element
// octets.
func (s *Schema) encodeLayout(rule *Rule, md protoreflect.MessageDescriptor, msg protoreflect.Message, ctx *evalContext) ([]byte, error) {
	ctx.pushScope(msg)
	defer ctx.popScope()
	if ctx.layoutDepth >= maxLayoutRecursionDepth {
		return nil, &Error{Code: ErrUnsupportedRule, Offset: -1, MessageTy: string(md.FullName()),
			Message: fmt.Sprintf("nested element layout depth exceeds the supported limit of %d", maxLayoutRecursionDepth)}
	}
	ctx.layoutDepth++
	defer func() { ctx.layoutDepth-- }()
	if rule == nil || rule.ElementLayout == nil {
		return nil, &Error{Code: ErrInvalidDescriptor, Offset: -1, Message: "element layout rule has no payload"}
	}
	if err := s.checkRuleExecutable(rule); err != nil {
		return nil, err
	}
	if rule.ElementLayout.ElementMessage != "" && rule.ElementLayout.ElementMessage != string(md.FullName()) {
		return nil, &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, Offset: -1,
			Message: "element layout declares a different element message"}
	}
	if err := s.validatePlacementLayoutAnchors(md, rule.ElementLayout.Steps); err != nil {
		return nil, err
	}
	e := &layoutEncoder{}
	ended, err := s.encodeLayoutSteps(rule.ElementLayout.Steps, md, msg, e, ctx, true)
	if err != nil {
		return nil, err
	}
	if !ended {
		return nil, &Error{Code: ErrInvalidDescriptor, Offset: -1, MessageTy: string(md.FullName()),
			Message: "element layout has no end step"}
	}
	if err := s.finalizeLayoutLengths(e, md); err != nil {
		return nil, err
	}
	out, err := e.finish(e.maxOctet(), md)
	if err != nil {
		return nil, err
	}
	if err := s.writeFixedRegions(md, out); err != nil {
		return nil, err
	}
	return out, nil
}

// encodeLayoutSteps executes one ordered layout-step sequence against the
// shared element encoder. It is used for the top-level element layout and for
// every nested CONDITIONAL_BLOCK. A nested END ends only its own sequence,
// matching decodeLayoutSteps; the top-level caller requires its sequence to
// reach END. Every step writes through the same encoder and evaluation
// context, so the cursor, bit coordinates, computed lengths and live message
// scopes keep their existing semantics across block boundaries.
func (s *Schema) encodeLayoutSteps(steps []LayoutStep, md protoreflect.MessageDescriptor, msg protoreflect.Message, e *layoutEncoder, ctx *evalContext, tail bool) (bool, error) {
	return s.encodeLayoutStepsMode(steps, md, msg, e, ctx, tail, false)
}

func (s *Schema) encodeLayoutStepsMode(steps []LayoutStep, md protoreflect.MessageDescriptor, msg protoreflect.Message, e *layoutEncoder, ctx *evalContext, tail, placementSegmentMode bool) (bool, error) {
	placementFields := map[protoreflect.Name]bool{}
	if !placementSegmentMode {
		placementFields = placementFieldSet(s.placementPlansForMessage(md))
	}
	for i := 0; i < len(steps); i++ {
		step := steps[i]
		switch step.Kind {
		case layoutStepEnd:
			return true, nil

		case layoutStepField:
			f, ok := s.fieldByNameOf(md, protoreflect.Name(step.Field))
			if !ok {
				return false, &Error{Code: ErrInvalidDescriptor, Offset: -1, MessageTy: string(md.FullName()),
					Message: "layout step references an unknown field " + step.Field}
			}
			if placementFields[f.Desc.Name()] {
				continue
			}
			hasPlacement := s.hasPlacementAfterAnchor(md, step.Field, "")
			terminal := tail && layoutSequenceEndsAtStep(steps, i) && !hasPlacement
			skip, err := s.checkLayoutFieldCondition(f, msg, ctx, false)
			if err != nil {
				return false, annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
			}
			if skip {
				continue
			}
			// An absent optional tail contributes no bytes. Non-tail optional
			// fields still require an explicit structural condition/boundary.
			if f.Meta.Presence == presenceOptional && f.Condition == nil && terminal && e.hasEnclosingLengthBoundary() && !fieldIsPresent(msg, f.Desc) {
				continue
			}
			if f.Desc.IsList() {
				if err := s.encodeLayoutRepeatedField(step, f, md, msg, e, ctx, terminal); err != nil {
					return false, err
				}
				continue
			}
			if f.Desc.Kind() == protoreflect.MessageKind {
				if err := s.encodeLayoutMessageField(step, f, md, msg, e, ctx, terminal); err != nil {
					return false, err
				}
				if err := s.encodePlacementAfterAnchorMode(md, step.Field, "", msg, ctx, e, placementSegmentMode); err != nil {
					return false, err
				}
				continue
			}
			if f.LengthDeriv != nil {
				if err := s.encodeLayoutDerivedLengthField(step, f, md, msg, e, ctx); err != nil {
					return false, err
				}
				if err := s.encodePlacementAfterAnchorMode(md, step.Field, "", msg, ctx, e, placementSegmentMode); err != nil {
					return false, err
				}
				continue
			}
			if f.Desc.Kind() == protoreflect.BytesKind && f.Delegation != nil {
				if err := s.checkRuleExecutable(f.Delegation); err != nil {
					return false, annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
				}
			}
			if f.Desc.Kind() == protoreflect.BytesKind {
				if f.Meta.BitWidth != nil {
					if err := s.encodeLayoutFixedBytesField(step, f, md, msg, e, ctx); err != nil {
						return false, err
					}
					if err := s.encodePlacementAfterAnchorMode(md, step.Field, "", msg, ctx, e, placementSegmentMode); err != nil {
						return false, err
					}
					continue
				}
				if width, ok := sequentialBytesFieldOctets(f); ok {
					raw := msg.Get(f.Desc).Bytes()
					if len(raw) != width {
						return false, &Error{Code: ErrInvalidLength, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
							Message: fmt.Sprintf("fixed-width bytes field has %d octets; expected %d", len(raw), width)}
					}
					if err := validateValueOctets(f, len(raw)); err != nil {
						return false, annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
					}
					e.appendBytes(raw)
					e.captureLayoutField(step.Field, len(raw))
					if err := s.encodePlacementAfterAnchorMode(md, step.Field, "", msg, ctx, e, placementSegmentMode); err != nil {
						return false, err
					}
					continue
				}
				if f.Meta.BitOctet != nil {
					return false, &Error{Code: ErrInvalidDescriptor, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
						Message: "bytes field declares bit_octet without bit_width"}
				}
				if !terminal && step.LengthFromField == "" && !e.hasNamedPending(step.Field) {
					return false, &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
						Message: "unframed bytes field cannot precede another layout block without an explicit length boundary"}
				}
				raw := msg.Get(f.Desc).Bytes()
				if err := s.validatePlainLengthSource(md, msg, step, len(raw)); err != nil {
					return false, err
				}
				e.appendBytes(raw)
				e.captureLayoutField(step.Field, len(raw))
				if err := s.encodePlacementAfterAnchorMode(md, step.Field, "", msg, ctx, e, placementSegmentMode); err != nil {
					return false, err
				}
				continue
			}
			if f.Meta.BitOctet == nil || f.Meta.BitWidth == nil {
				if width, ok := sequentialScalarFieldOctets(f); ok {
					value, err := s.valueFieldEncodeValue(f, msg, ctx)
					if err != nil {
						return false, annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
					}
					if err := validateScalarRange(f, value); err != nil {
						return false, annotate(err, func(e *Error) { e.Field = step.Field })
					}
					if !sequentialCountFitsWidth(width, int(value)) {
						return false, &Error{Code: ErrInvalidLength, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
							Message: fmt.Sprintf("value %d does not fit the %d-octet sequential scalar field", value, width)}
					}
					e.writeUintCursor(value, width)
					e.captureLayoutField(step.Field, width)
					if err := s.encodePlacementAfterAnchorMode(md, step.Field, "", msg, ctx, e, placementSegmentMode); err != nil {
						return false, err
					}
					continue
				}
				rule, err := s.resolveLayoutCountRule(step, f)
				if err != nil {
					return false, err
				}
				if rule != nil {
					if err := validateSequentialCountRuleField(rule, step, md); err != nil {
						return false, err
					}
					n, ok := sequentialCountFieldOctets(f)
					if !ok {
						return false, &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
							Message: "sequential count field width or MSB is not octet-aligned"}
					}
					derived, err := s.deriveCount(rule, msg, ctx)
					if err != nil {
						return false, annotate(err, func(err *Error) {
							err.Field = step.Field
							err.MessageTy = string(md.FullName())
						})
					}
					if err := validateCountBounds(rule, derived); err != nil {
						return false, annotate(err, func(err *Error) {
							err.Field = step.Field
							err.MessageTy = string(md.FullName())
						})
					}
					if err := validateScalarRange(f, uint64(derived)); err != nil {
						return false, annotate(err, func(err *Error) { err.Field = step.Field })
					}
					if !sequentialCountFitsWidth(n, derived) {
						return false, &Error{Code: ErrInvalidLength, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
							Message: fmt.Sprintf("derived count %d does not fit the %d-octet sequential count field", derived, n)}
					}
					e.writeUintCursor(uint64(derived), n)
					e.captureLayoutField(step.Field, n)
					if err := s.encodePlacementAfterAnchorMode(md, step.Field, "", msg, ctx, e, placementSegmentMode); err != nil {
						return false, err
					}
					continue
				}
				return false, &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
					Message: "layout field step without bit coordinates is not implemented"}
			}
			v, err := s.valueFieldEncodeValue(f, msg, ctx)
			if err != nil {
				return false, err
			}
			if err := validateScalarRange(f, v); err != nil {
				return false, annotate(err, func(err *Error) { err.Field = step.Field })
			}
			octet := int(*f.Meta.BitOctet)
			msb := 8
			if f.Meta.BitMSB != nil {
				msb = int(*f.Meta.BitMSB)
			}
			e.writeBits(octet, msb, int(*f.Meta.BitWidth), v)
			if n, err := layoutScalarEncodedOctets(f); err == nil {
				e.captureLayoutField(step.Field, n)
			}
			if err := s.encodePlacementAfterAnchorMode(md, step.Field, "", msg, ctx, e, placementSegmentMode); err != nil {
				return false, err
			}

		case layoutStepLengthField:
			f, ok := s.fieldByNameOf(md, protoreflect.Name(step.Field))
			if !ok {
				return false, &Error{Code: ErrInvalidDescriptor, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
					Message: "length field step references an unknown field " + step.Field}
			}
			var deriv *Rule
			if step.LengthDerivationRuleID != "" {
				r, ok := s.rules[step.LengthDerivationRuleID]
				if !ok {
					return false, newError(ErrInvalidDescriptor, "length derivation rule %q is referenced but not registered", step.LengthDerivationRuleID)
				}
				if r.Kind != ruleKindLengthDerivation {
					return false, newError(ErrInvalidDescriptor, "rule %q is registered as %s but referenced as length derivation", r.ID, describeRuleKind(r.Kind))
				}
				if err := s.checkRuleExecutable(r); err != nil {
					return false, err
				}
				deriv = r
			}
			var sharedSpec *sharedOctetSpec
			if sharedOneofStepAfterLength(steps, i) {
				var specErr error
				sharedSpec, specErr = s.sharedOneofSpecAfterLength(steps, i, md)
				if specErr != nil {
					return false, annotate(specErr, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
				}
				if !sharedOneofSpecUsable(sharedSpec) {
					mayNone, err := s.layoutLengthWidthMayBeNone(f, deriv)
					if err != nil {
						return false, annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
					}
					if mayNone {
						return false, &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
							Message: "shares_discriminator_octet layout shape is not supported for type 1 length-width NONE"}
					}
				}
			}
			width32, _, err := s.lengthWidthForLayoutField(f, deriv, msg, ctx, step.LengthWidth, nil)
			if err != nil {
				return false, annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
			}
			if width32 == lengthIndicatorNone {
				state, stateErr := s.sharedStateForEncode(sharedSpec, msg)
				if stateErr != nil {
					return false, annotate(stateErr, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
				}
				if state == nil {
					return false, &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
						Message: "length-width NONE has no shared-discriminator type 1 member"}
				}
				if e.sharedOneofs == nil {
					e.sharedOneofs = map[string]sharedOneofState{}
				}
				e.sharedOneofs[sharedSpec.oneofField] = *state
				continue
			}
			if deriv == nil {
				return false, &Error{Code: ErrUnsupportedRule, Offset: -1, MessageTy: string(md.FullName()), Field: step.Field,
					Message: "length field step declares no length-derivation rule"}
			}
			width := int(width32)
			if width != 1 && width != 2 {
				return false, &Error{Code: ErrUnsupportedRule, Offset: -1, MessageTy: string(md.FullName()), Field: step.Field,
					Message: "length field width other than one or two octets is not implemented"}
			}
			measure, err := s.effectiveLengthMeasure(deriv, msg)
			if err != nil {
				return false, annotate(err, func(e *Error) {
					e.Field = step.Field
					e.MessageTy = string(md.FullName())
				})
			}
			offset := e.cursor
			e.writeUintCursor(0, width)
			pending := pendingLayoutLength{
				field:        f,
				byteOffset:   offset,
				byteWidth:    width,
				includesSelf: measure.includesSelf,
			}
			switch measure.measure {
			case lengthMeasureFollowingOctetsInElement:
				pending.kind = pendingLengthFollowing
			case lengthMeasureConstantOctets:
				pending.kind = pendingLengthConstant
				pending.constantOctets = measure.constantOctets
			case lengthMeasureNamedFieldOctets:
				if measure.measuredField == nil {
					return false, &Error{Code: ErrInvalidDescriptor, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
						Message: "named-field length rule has no measured field"}
				}
				pending.kind = pendingLengthNamed
				pending.measuredField = measure.measuredField.Field
			default:
				return false, &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
					Message: "length measure is not implemented by this engine build"}
			}
			e.registerLayoutPendingLength(pending)

		case layoutStepOneofVariant:
			// A preceding length step already resolved conditional sharing:
			// sharedOneofs holds the embedded case; other values start fresh.
			if i > 0 && steps[i-1].Kind == layoutStepLengthField {
				step.SharesDiscriminatorOctet = false
			}
			if err := s.encodeOneofVariant(step, md, msg, e, ctx, tail && layoutSequenceEndsAtStep(steps, i) && !s.hasPlacementAfterAnchor(md, "", step.Field)); err != nil {
				return false, err
			}
			if err := s.encodePlacementAfterAnchorMode(md, "", step.Field, msg, ctx, e, placementSegmentMode); err != nil {
				return false, err
			}

		case layoutStepRepeatedElement:
			if err := s.encodeRepeatedElement(step, md, msg, e, ctx, tail && layoutSequenceEndsAtStep(steps, i) && !s.hasPlacementAfterAnchor(md, step.Field, "")); err != nil {
				return false, err
			}
			if err := s.encodePlacementAfterAnchorMode(md, step.Field, "", msg, ctx, e, placementSegmentMode); err != nil {
				return false, err
			}

		case layoutStepConditionalBlock:
			rule, err := s.resolveRule(step.ConditionRuleID, ruleKindConditional)
			if err != nil {
				return false, err
			}
			if err := s.checkRuleExecutable(rule); err != nil {
				return false, err
			}
			ok, err := s.evaluateRuleForBlock(rule, step, msg, ctx, false)
			if err != nil {
				return false, err
			}
			if ok {
				if _, err := s.encodeLayoutStepsMode(step.Steps, md, msg, e, ctx, tail && layoutSequenceEndsAtStep(steps, i), placementSegmentMode); err != nil {
					return false, err
				}
				continue
			}
			// The block is not part of the encoded wire. A present field that
			// the block lays out cannot be represented; reject it instead of
			// silently dropping data. Fields that carry their own conditional
			// rule were already validated against the same contract by
			// validateMessageConditions.
			if err := s.validateSkippedConditionalBlock(rule, step, md, msg); err != nil {
				return false, err
			}

		case layoutStepFixedOctets:
			e.appendBytes(make([]byte, step.Octets))

		case layoutStepDiscriminator:
			if err := s.encodeLayoutDiscriminator(step, md, msg, e, ctx); err != nil {
				return false, err
			}

		case layoutStepDelegatedPayload:
			return false, &Error{Code: ErrDelegationRequired, RuleID: step.DelegationRuleID, Offset: -1, MessageTy: string(md.FullName()),
				Message: "delegated payload layout step is not implemented by this engine build"}

		default:
			return false, &Error{Code: ErrUnsupportedRule, Offset: -1, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("layout step kind %d is not implemented", step.Kind)}
		}
	}
	return false, nil
}

// validateSkippedConditionalBlock rejects a field that the skipped conditional
// block would have encoded. The conditional block declares the only encoding
// position for those fields; silently omitting a present value would lose data
// without a wire-level indication.
func (s *Schema) validateSkippedConditionalBlock(rule *Rule, step LayoutStep, md protoreflect.MessageDescriptor, msg protoreflect.Message) error {
	targets := layoutBlockTargetFields(step, md)
	fields := md.Fields()
	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
		if !targets[string(fd.Name())] {
			continue
		}
		if fieldIsPresent(msg, fd) {
			return &Error{Code: ErrConditionViolation, RuleID: rule.ID, Field: string(fd.Name()),
				MessageTy: string(md.FullName()), Offset: -1,
				Message: "field is present inside a conditional block whose condition is false for Encode"}
		}
	}
	return nil
}

func (s *Schema) encodeRepeatedElement(step LayoutStep, md protoreflect.MessageDescriptor, msg protoreflect.Message, e *layoutEncoder, ctx *evalContext, terminal bool) error {
	f, ok := s.fieldByNameOf(md, protoreflect.Name(step.Field))
	if !ok || !f.Desc.IsList() {
		return &Error{Code: ErrInvalidDescriptor, Offset: -1, MessageTy: string(md.FullName()),
			Message: "repeated-element step references an unknown or non-repeated field " + step.Field}
	}
	list := msg.Get(f.Desc).List()
	countRuleID := step.CountRuleID
	if countRuleID == "" && f.Count != nil {
		countRuleID = f.Count.ID
	}
	if countRuleID != "" {
		r, ok := s.rules[countRuleID]
		if !ok {
			return newError(ErrInvalidDescriptor, "count rule %q is referenced but not registered", countRuleID)
		}
		if err := s.checkRuleExecutable(r); err != nil {
			return err
		}
		derived, err := s.deriveCount(r, msg, ctx)
		if err != nil {
			return err
		}
		if derived != list.Len() {
			return &Error{Code: ErrInvalidLength, Offset: -1, MessageTy: string(md.FullName()), RuleID: r.ID,
				Message: fmt.Sprintf("count rule derives %d but the list carries %d elements", derived, list.Len())}
		}
		if err := validateCountBounds(r, list.Len()); err != nil {
			return err
		}
	}
	if list.Len() == 0 {
		if err := s.validatePlainLengthSource(md, msg, step, 0); err != nil {
			return err
		}
		e.captureLayoutField(step.Field, 0)
		return nil
	}
	layoutRule, ok := s.rules[step.ElementLayoutRuleID]
	if !ok {
		return newError(ErrInvalidDescriptor, "element layout rule %q is referenced but not registered", step.ElementLayoutRuleID)
	}
	if step.Termination != layoutTerminationElementCount &&
		step.Termination != layoutTerminationContainerEnd &&
		step.Termination != layoutTerminationNextMarker {
		return &Error{Code: ErrUnsupportedRule, Offset: -1, MessageTy: string(md.FullName()),
			Message: fmt.Sprintf("repeated-element termination %d is not implemented", step.Termination)}
	}
	bounded := step.LengthFromField != "" || e.hasNamedPending(step.Field)
	if step.Termination == layoutTerminationContainerEnd && !terminal && !bounded {
		return &Error{Code: ErrUnsupportedRule, Offset: -1, MessageTy: string(md.FullName()), Field: step.Field,
			Message: "container-end repeated list cannot precede another layout block without an explicit length boundary"}
	}
	if s.layoutRuleMayConsumeRemaining(layoutRule, map[string]bool{}) {
		// For a terminal container-end list, a fallback that was never
		// selected cannot consume the following elements.
		fixedChoices := terminal && step.Termination == layoutTerminationContainerEnd &&
			list.Len() > 1 && s.fixedDiscriminatedList(layoutRule, list)
		if !terminal || (list.Len() > 1 && !fixedChoices) || step.Termination == layoutTerminationNextMarker {
			return &Error{Code: ErrUnsupportedRule, Offset: -1, MessageTy: string(md.FullName()), Field: step.Field,
				Message: "repeated element layout may consume the remaining octets and cannot be delimited for this list"}
		}
	}
	total := 0
	for i := 0; i < list.Len(); i++ {
		bytes, err := s.encodeLayout(layoutRule, f.Desc.Message(), list.Get(i).Message(), ctx)
		if err != nil {
			return err
		}
		if step.Termination == layoutTerminationNextMarker {
			width := int(step.TerminatorWidthOctets)
			if width <= 0 {
				return &Error{Code: ErrInvalidDescriptor, Offset: -1, MessageTy: string(md.FullName()), Field: step.Field,
					Message: "next-marker termination declares no terminator width"}
			}
			if len(bytes) < width {
				return &Error{Code: ErrInvalidLength, Offset: -1, MessageTy: string(md.FullName()), Field: step.Field,
					Message: "encoded list element is shorter than the next-marker width"}
			}
			var marker uint64
			for j := 0; j < width; j++ {
				marker = marker<<8 | uint64(bytes[j])
			}
			for _, value := range step.TerminatorValues {
				if uint64(value) == marker {
					return &Error{Code: ErrInvalidLength, Offset: -1, MessageTy: string(md.FullName()), Field: step.Field,
						Message: "encoded list element starts with a declared next-marker, which would make Decode ambiguous"}
				}
			}
		}
		e.appendBytes(bytes)
		total += len(bytes)
	}
	if err := s.validatePlainLengthSource(md, msg, step, total); err != nil {
		return err
	}
	e.captureLayoutField(step.Field, total)
	return nil
}

// writeFixedRegions writes the declared fixed/spare bit values into the produced
// value part.
func (s *Schema) writeFixedRegions(md protoreflect.MessageDescriptor, value []byte) error {
	wm, ok := s.wireMeta[md.FullName()]
	if !ok {
		return nil
	}
	total := bitCapacity(len(value))
	for _, region := range wm.FixedBitRegions {
		start := bitOffset(int(region.BitOctet), int(region.BitMSB))
		if start >= total {
			// Optional extension octets that this value does not carry.
			continue
		}
		if start+int(region.BitWidth) > total {
			return &Error{Code: ErrInvalidMessage, Offset: start / 8, MessageTy: string(md.FullName()),
				Message: "fixed bit region extends beyond the produced value octets"}
		}
		if region.Value > (1<<uint(region.BitWidth))-1 {
			return &Error{Code: ErrInvalidDescriptor, MessageTy: string(md.FullName()),
				Message: "fixed bit region value does not fit its width"}
		}
		writeBits(value, int(region.BitOctet), int(region.BitMSB), int(region.BitWidth), region.Value)
	}
	return nil
}

// fixedDiscriminatedList accepts only a type octet followed by a selected
// fixed-size message. Other shapes retain the conservative boundary check.
func (s *Schema) fixedDiscriminatedList(rule *Rule, list protoreflect.List) bool {
	if rule == nil || rule.ElementLayout == nil || list.Len() == 0 {
		return false
	}
	steps := rule.ElementLayout.Steps
	if len(steps) != 3 || steps[0].Kind != layoutStepDiscriminator || steps[0].Octets != 1 ||
		steps[1].Kind != layoutStepOneofVariant || steps[1].SharesDiscriminatorOctet ||
		steps[0].Field != steps[1].Field || steps[2].Kind != layoutStepEnd {
		return false
	}
	md := list.Get(0).Message().Descriptor()
	group := md.Oneofs().ByName(protoreflect.Name(steps[1].Field))
	if group == nil {
		return false
	}
	for i := 0; i < list.Len(); i++ {
		msg := list.Get(i).Message()
		if !msg.IsValid() || msg.Descriptor() != md {
			return false
		}
		selected := msg.WhichOneof(group)
		if selected == nil || selected.Kind() != protoreflect.MessageKind {
			return false
		}
		field, ok := s.fieldByNameOf(md, selected.Name())
		if !ok || field.Meta.Discriminator == nil || field.Meta.DelegationRuleID != "" ||
			field.Meta.DiscriminatorSourceKind != discriminatorSourceWireTypeOctet || *field.Meta.Discriminator > 255 {
			return false
		}
		sub, err := s.oneofMemberLayoutRule(steps[1], field)
		if err != nil || sub != nil {
			return false
		}
		if _, fixed := s.fixedMessageValueOctets(selected.Message()); !fixed {
			return false
		}
	}
	return true
}
