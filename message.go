package nascodec

import (
	"sort"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// supportedRuleKinds is the closed set of rule kinds this engine build can
// execute. Every other declared rule kind fails closed when it is actually
// referenced by the requested operation.
var supportedRuleKinds = map[int32]bool{
	ruleKindConditional:        true,
	ruleKindElementLayout:      true,
	ruleKindCount:              true,
	ruleKindLengthDerivation:   true,
	ruleKindLengthWidth:        true,
	ruleKindDelegatedStructure: true,
	ruleKindConsistency:        true,
	ruleKindAlternateIEI:       true,
	ruleKindPlacement:          true,
}

func (s *Schema) buildMessageType(md protoreflect.MessageDescriptor, mm MessageMeta) (*MessageType, error) {
	mt := &MessageType{
		Desc:         md,
		Meta:         mm,
		FieldByName:  map[protoreflect.Name]*Field{},
		Dispatchable: mm.MessageTypeCode != 0,
	}
	if wm, ok := s.wireMeta[md.FullName()]; ok {
		mt.Wire = wm
	}
	if em, ok := s.envMeta[md.FullName()]; ok {
		mt.Envelope = em
	}

	plan, ok := s.fieldsByMessage[md.FullName()]
	if !ok {
		return nil, newError(ErrInvalidDescriptor, "field plan for %s is missing", md.FullName())
	}
	mt.Fields = append(mt.Fields, plan...)
	for name, f := range s.fieldByName[md.FullName()] {
		mt.FieldByName[name] = f
	}

	sort.SliceStable(mt.Fields, func(i, j int) bool {
		a, b := mt.Fields[i].Meta.EncodingOrder, mt.Fields[j].Meta.EncodingOrder
		if a == nil || b == nil {
			if a == nil && b == nil {
				return mt.Fields[i].Desc.Number() < mt.Fields[j].Desc.Number()
			}
			return a != nil
		}
		if *a != *b {
			return *a < *b
		}
		return mt.Fields[i].Desc.Number() < mt.Fields[j].Desc.Number()
	})

	iei8 := map[uint32]bool{}
	iei4 := map[uint32]bool{}
	var headerRoleFields []*Field
	seenOrders := map[uint32]*Field{}
	for _, f := range mt.Fields {
		if len(f.Meta.AlternateIEIs) > 0 && (f.Meta.DecoderOnly || f.Meta.WireRole != wireRoleOptionalIE) {
			return nil, newError(ErrInvalidDescriptor, "field %s declares alternate_iei but is not an OPTIONAL_IE", f.Desc.FullName())
		}
		if f.Meta.DecoderOnly {
			if f.Meta.WireRole != wireRoleUnspecified {
				return nil, newError(ErrInvalidDescriptor, "decoder-only field %s must not declare a wire_role", f.Desc.FullName())
			}
			continue
		}
		if f.Meta.WireRole == wireRoleUnspecified {
			return nil, newError(ErrInvalidDescriptor, "top-level field %s declares no wire_role", f.Desc.FullName())
		}
		if f.Meta.EncodingOrder == nil {
			return nil, newError(ErrInvalidDescriptor, "field %s declares no encoding_order; wire order must be deterministic", f.Desc.FullName())
		}
		if *f.Meta.EncodingOrder == 0 {
			return nil, newError(ErrInvalidDescriptor, "field %s declares encoding_order 0; the canonical order is 1-based", f.Desc.FullName())
		}
		if previous, exists := seenOrders[*f.Meta.EncodingOrder]; exists {
			return nil, newError(ErrInvalidDescriptor, "fields %s and %s share encoding_order %d", previous.Desc.FullName(), f.Desc.FullName(), *f.Meta.EncodingOrder)
		}
		seenOrders[*f.Meta.EncodingOrder] = f

		switch f.Meta.WireRole {
		case wireRoleHeader:
			if f.Meta.IEI != nil && f.Meta.Presence == presenceMandatory {
				return nil, newError(ErrUnsupportedFormat, "mandatory IEI field %s is not supported", f.Desc.FullName())
			}
			if f.Meta.IEI != nil || f.Meta.Presence != presenceMandatory || f.Meta.Format != ieFormatV {
				return nil, newError(ErrInvalidDescriptor, "HEADER field %s must be mandatory non-IEI V", f.Desc.FullName())
			}
			if f.Meta.LengthIndicator != lengthIndicatorNone {
				return nil, newError(ErrInvalidDescriptor, "HEADER field %s declares length_indicator %d, want none", f.Desc.FullName(), f.Meta.LengthIndicator)
			}
			headerRoleFields = append(headerRoleFields, f)
		case wireRoleSpareHalfOctet:
			if f.Meta.IEI != nil || f.Meta.Presence != presenceMandatory || f.Meta.Format != ieFormatV {
				return nil, newError(ErrInvalidDescriptor, "SPARE_HALF_OCTET field %s must be mandatory non-IEI V", f.Desc.FullName())
			}
			if f.Meta.BitOctet == nil || f.Meta.BitWidth == nil || *f.Meta.BitWidth != 4 ||
				f.Meta.ValueBits == nil || *f.Meta.ValueBits != 4 {
				return nil, newError(ErrInvalidDescriptor, "SPARE_HALF_OCTET field %s must declare a four-bit value and bit coordinates", f.Desc.FullName())
			}
			if f.Meta.LengthIndicator != lengthIndicatorNone {
				return nil, newError(ErrInvalidDescriptor, "SPARE_HALF_OCTET field %s declares length_indicator %d, want none", f.Desc.FullName(), f.Meta.LengthIndicator)
			}
			mt.Spare = append(mt.Spare, f)
		case wireRoleMandatoryIE:
			if f.Meta.IEI != nil && f.Meta.Presence == presenceMandatory {
				return nil, newError(ErrUnsupportedFormat, "mandatory IEI field %s is not supported", f.Desc.FullName())
			}
			if f.Meta.IEI != nil || f.Meta.Presence != presenceMandatory {
				return nil, newError(ErrInvalidDescriptor, "MANDATORY_IE field %s must be mandatory and have no IEI", f.Desc.FullName())
			}
			switch f.Meta.Format {
			case ieFormatV:
				if f.Meta.LengthIndicator != lengthIndicatorNone {
					return nil, newError(ErrInvalidDescriptor, "mandatory V field %s declares length_indicator %d, want none", f.Desc.FullName(), f.Meta.LengthIndicator)
				}
			case ieFormatLV:
				if f.Meta.LengthIndicator != lengthIndicatorOne {
					return nil, newError(ErrInvalidDescriptor, "mandatory LV field %s declares length_indicator %d, want one octet", f.Desc.FullName(), f.Meta.LengthIndicator)
				}
			case ieFormatLVE:
				if f.Meta.LengthIndicator != lengthIndicatorTwo {
					return nil, newError(ErrInvalidDescriptor, "mandatory LV-E field %s declares length_indicator %d, want two octets", f.Desc.FullName(), f.Meta.LengthIndicator)
				}
			default:
				return nil, newError(ErrInvalidDescriptor, "MANDATORY_IE field %s has unsupported format %d", f.Desc.FullName(), f.Meta.Format)
			}
		case wireRoleOptionalIE:
			if f.Meta.IEI != nil && f.Meta.Presence == presenceMandatory {
				return nil, newError(ErrUnsupportedFormat, "mandatory IEI field %s is not supported", f.Desc.FullName())
			}
			if f.Meta.Format == ieFormatError || f.Meta.Format == ieFormatUnspecified || f.Meta.IEI == nil {
				return nil, newError(ErrInvalidDescriptor, "OPTIONAL_IE field %s must declare an IEI and supported format", f.Desc.FullName())
			}
			if f.Desc.Kind() != protoreflect.MessageKind {
				return nil, newError(ErrInvalidDescriptor, "OPTIONAL_IE field %s must be message-typed", f.Desc.FullName())
			}
			if f.Desc.IsList() {
				if f.Meta.Repetition != repetitionRepeated && f.Meta.Repetition != repetitionRepeatedRequired {
					return nil, newError(ErrInvalidDescriptor, "repeated OPTIONAL_IE field %s must declare repeated repetition", f.Desc.FullName())
				}
			} else if f.Meta.Repetition == repetitionRepeated || f.Meta.Repetition == repetitionRepeatedRequired {
				return nil, newError(ErrInvalidDescriptor, "OPTIONAL_IE field %s declares repeated repetition but is not a ProtoBuf repeated field", f.Desc.FullName())
			}
			if err := validateOptionalIEFormat(f); err != nil {
				return nil, err
			}
			switch f.Meta.Presence {
			case presenceOptional:
				mt.Optional = append(mt.Optional, f)
			case presenceConditional:
				if f.Condition == nil {
					return nil, newError(ErrInvalidDescriptor, "conditional IEI field %s declares no condition rule", f.Desc.FullName())
				}
				mt.Conditional = append(mt.Conditional, f)
			default:
				return nil, newError(ErrInvalidDescriptor, "OPTIONAL_IE field %s must declare optional or conditional presence (declared %d)", f.Desc.FullName(), f.Meta.Presence)
			}
			width := 8
			if f.Meta.IEIWidthBits != nil {
				width = int(*f.Meta.IEIWidthBits)
			}
			switch width {
			case 8:
				if *f.Meta.IEI > 0xFF {
					return nil, newError(ErrInvalidDescriptor, "8-bit IEI 0x%X in %s does not fit its declared width", *f.Meta.IEI, md.FullName())
				}
				if iei8[*f.Meta.IEI] {
					return nil, newError(ErrInvalidDescriptor, "duplicate 8-bit IEI 0x%02X in %s", *f.Meta.IEI, md.FullName())
				}
				iei8[*f.Meta.IEI] = true
			case 4:
				if *f.Meta.IEI > 0xF {
					return nil, newError(ErrInvalidDescriptor, "4-bit IEI 0x%X in %s does not fit its declared width", *f.Meta.IEI, md.FullName())
				}
				if iei4[*f.Meta.IEI] {
					return nil, newError(ErrInvalidDescriptor, "duplicate 4-bit IEI 0x%X in %s", *f.Meta.IEI, md.FullName())
				}
				iei4[*f.Meta.IEI] = true
			default:
				return nil, &Error{Code: ErrInvalidIEIWidth, Field: string(f.Desc.Name()), Offset: -1, Message: "IEI width must be 4 or 8 bits"}
			}
			if err := validateAlternateIEIs(f, width); err != nil {
				return nil, err
			}
			for _, alt := range f.Meta.AlternateIEIs {
				if err := s.validateAlternateIEIRule(mm, f, alt, width); err != nil {
					return nil, err
				}
				switch width {
				case 8:
					if iei8[alt.IEI] {
						return nil, newError(ErrInvalidDescriptor, "alternate 8-bit IEI 0x%02X of field %s collides with an accepted IEI in %s", alt.IEI, f.Desc.FullName(), md.FullName())
					}
					iei8[alt.IEI] = true
				case 4:
					if iei4[alt.IEI] {
						return nil, newError(ErrInvalidDescriptor, "alternate 4-bit IEI 0x%X of field %s collides with an accepted IEI in %s", alt.IEI, f.Desc.FullName(), md.FullName())
					}
					iei4[alt.IEI] = true
				}
			}
			mt.ieFields = append(mt.ieFields, f)
		default:
			return nil, newError(ErrInvalidDescriptor, "field %s declares unknown wire_role %d", f.Desc.FullName(), f.Meta.WireRole)
		}
	}

	// Resolve the selector only from explicitly declared HEADER fields. A
	// security envelope has its own composite selector and is not dispatched.
	if mt.Envelope != nil {
		if mm.MessageTypeCode != 0 {
			return nil, newError(ErrInvalidDescriptor, "envelope message %s must not declare a message_type_code", md.FullName())
		}
	} else if mt.Dispatchable {
		for _, f := range headerRoleFields {
			if f.Desc.Kind() != protoreflect.EnumKind {
				continue
			}
			enum := f.Desc.Enum()
			if enum == nil || enum.Values().ByNumber(protoreflect.EnumNumber(mm.MessageTypeCode)) == nil {
				continue
			}
			if mt.Selector != nil {
				return nil, newError(ErrInvalidDescriptor, "message %s has more than one candidate message-type selector field", md.FullName())
			}
			mt.Selector = f
		}
		if mt.Selector == nil {
			return nil, newError(ErrInvalidDescriptor, "message %s has no HEADER-role message-type selector", md.FullName())
		}
		if mt.Selector.Meta.EncodingOrder == nil {
			return nil, newError(ErrInvalidDescriptor, "message-type selector %s declares no encoding_order", mt.Selector.Desc.FullName())
		}
	}

	selectorOrder := uint32(0)
	haveSelectorOrder := mt.Selector != nil
	if haveSelectorOrder {
		selectorOrder = *mt.Selector.Meta.EncodingOrder
	}
	maxHeaderOrder := uint32(0)
	haveHeaderOrder := false
	for _, f := range mt.Fields {
		if f.Meta.DecoderOnly {
			continue
		}
		if f.Meta.WireRole != wireRoleHeader && f.Meta.WireRole != wireRoleSpareHalfOctet {
			continue
		}
		order := *f.Meta.EncodingOrder
		if haveSelectorOrder && f.Meta.WireRole == wireRoleSpareHalfOctet && order > selectorOrder {
			continue
		}
		if !haveHeaderOrder || order > maxHeaderOrder {
			maxHeaderOrder = order
			haveHeaderOrder = true
		}
	}
	for _, f := range mt.Fields {
		if f.Meta.DecoderOnly {
			continue
		}
		order := *f.Meta.EncodingOrder
		switch f.Meta.WireRole {
		case wireRoleHeader:
			if haveSelectorOrder && order > selectorOrder {
				return nil, newError(ErrInvalidDescriptor, "HEADER field %s appears after the message-type selector", f.Desc.FullName())
			}
			mt.Header = append(mt.Header, f)
		case wireRoleSpareHalfOctet:
			if haveSelectorOrder && order > selectorOrder {
				mt.Mandatory = append(mt.Mandatory, f)
			} else {
				mt.Header = append(mt.Header, f)
			}
		case wireRoleMandatoryIE:
			if haveHeaderOrder && order <= maxHeaderOrder {
				return nil, newError(ErrInvalidDescriptor, "MANDATORY_IE field %s does not follow all HEADER fields", f.Desc.FullName())
			}
			mt.Mandatory = append(mt.Mandatory, f)
		case wireRoleOptionalIE:
			if haveSelectorOrder && order <= selectorOrder {
				return nil, newError(ErrInvalidDescriptor, "OPTIONAL_IE field %s does not follow the message-type selector", f.Desc.FullName())
			}
		}
	}
	if mt.Envelope != nil {
		if err := s.validateEnvelope(mt); err != nil {
			return nil, err
		}
	}
	if err := validatePartEncodingOrder(mt); err != nil {
		return nil, err
	}
	if err := s.validateMessageLayout(mt); err != nil {
		return nil, err
	}
	if err := s.buildHeaderLayout(mt); err != nil {
		return nil, err
	}
	// Non-dispatchable wrappers may carry a variable opaque mandatory payload;
	// their payload is not interpreted by the plain NAS V-block layout builder.
	if mt.Dispatchable && mt.Envelope == nil {
		if err := s.buildMandatoryLayout(mt); err != nil {
			return nil, err
		}
	}

	// Register the EPD group. Messages sharing an EPD must agree on the selector
	// offset: the plain NAS header layout is a family-level fact.
	if mt.Dispatchable {
		epd := mm.ExtendedProtocolDiscriminator
		group, ok := s.epdGroups[epd]
		if !ok {
			group = &epdGroup{epd: epd, selectorOffset: mt.SelectorOffset, selectorWidth: 1, messages: map[uint32]*MessageType{}}
			s.epdGroups[epd] = group
		} else if group.selectorOffset != mt.SelectorOffset {
			return nil, newError(ErrInvalidDescriptor, "EPD 0x%02X groups messages with different message-type selector offsets", epd)
		}
		if _, exists := group.messages[mm.MessageTypeCode]; exists {
			return nil, newError(ErrInvalidDescriptor, "EPD 0x%02X message type 0x%02X is declared by more than one message", epd, mm.MessageTypeCode)
		}
		group.messages[mm.MessageTypeCode] = mt
	}

	return mt, nil
}

// validateOptionalIEFormat enforces the format constraints of an IEI-bearing
// optional occurrence. An IEI selects an occurrence of format T, TV, TLV or
// TLV-E; V, LV and LV-E have no type octet and therefore cannot be optional IEI
// occurrences. A four-bit type-1 IEI is only valid for TV. The format itself
// determines the length indicator used by the framing interpreter.
func validateOptionalIEFormat(f *Field) error {
	switch f.Meta.Format {
	case ieFormatT, ieFormatTV, ieFormatTLV, ieFormatTLVE:
	default:
		return newError(ErrInvalidDescriptor, "OPTIONAL_IE field %s has format %d, which cannot carry an IEI", f.Desc.FullName(), f.Meta.Format)
	}
	if f.Meta.IEIWidthBits != nil && *f.Meta.IEIWidthBits == 4 && f.Meta.Format != ieFormatTV {
		return newError(ErrInvalidDescriptor, "OPTIONAL_IE field %s declares a four-bit IEI but format %d is not TV", f.Desc.FullName(), f.Meta.Format)
	}
	if f.Meta.Format == ieFormatT {
		// A type-only IE carries no value part. Its value message must therefore
		// be empty, and any declared value length bounds must describe zero
		// octets. This rejects a schema that would silently drop modelled
		// fields on Encode or invent them on Decode.
		if f.Meta.IEIWidthBits != nil && *f.Meta.IEIWidthBits != 8 {
			return newError(ErrInvalidDescriptor, "type-only IE %s must use an 8-bit IEI", f.Desc.FullName())
		}
		if f.Meta.LengthIndicator != lengthIndicatorNone {
			return newError(ErrInvalidDescriptor, "type-only IE %s must declare no length indicator", f.Desc.FullName())
		}
		if f.Desc.Kind() != protoreflect.MessageKind || f.Desc.Message().Fields().Len() != 0 {
			return newError(ErrInvalidDescriptor, "type-only IE %s must have an empty message value structure", f.Desc.FullName())
		}
		if f.Meta.ValueMinOctets != nil && *f.Meta.ValueMinOctets != 0 {
			return newError(ErrInvalidDescriptor, "type-only IE %s declares a minimum value length", f.Desc.FullName())
		}
		if f.Meta.ValueMaxOctets != nil && *f.Meta.ValueMaxOctets != 0 {
			return newError(ErrInvalidDescriptor, "type-only IE %s declares a maximum value length", f.Desc.FullName())
		}
	}
	return nil
}

// validateAlternateIEIs checks that an alternate codepoint can be framed by the
// same occurrence: same IEI width, value fits, and no codepoint is repeated.
func validateAlternateIEIs(f *Field, width int) error {
	seen := map[uint32]bool{}
	if f.Meta.IEI != nil {
		seen[*f.Meta.IEI] = true
	}
	for _, alt := range f.Meta.AlternateIEIs {
		if alt.IEIWidthBits != 4 && alt.IEIWidthBits != 8 {
			return newError(ErrInvalidDescriptor, "alternate IEI %d of field %s declares width %d, want 4 or 8", alt.IEI, f.Desc.FullName(), alt.IEIWidthBits)
		}
		if int(alt.IEIWidthBits) != width {
			return newError(ErrInvalidDescriptor, "alternate IEI %d of field %s declares width %d, want the occurrence width %d", alt.IEI, f.Desc.FullName(), alt.IEIWidthBits, width)
		}
		if (width == 4 && alt.IEI > 0xF) || (width == 8 && alt.IEI > 0xFF) {
			return newError(ErrInvalidDescriptor, "alternate IEI 0x%X of field %s does not fit its declared width", alt.IEI, f.Desc.FullName())
		}
		if seen[alt.IEI] {
			return newError(ErrInvalidDescriptor, "alternate IEI 0x%X of field %s repeats an accepted IEI", alt.IEI, f.Desc.FullName())
		}
		seen[alt.IEI] = true
	}
	return nil
}

// validatePartEncodingOrder checks the canonical three-part message shape: the
// fixed V header first, then the mandatory non-IEI imperative part, then the
// optional/conditional IEI-bearing part. Every wire-positioned field has an
// explicit encoding_order, so no fallback order is needed here.
func validatePartEncodingOrder(mt *MessageType) error {
	parts := []struct {
		name   string
		fields []*Field
	}{
		{"mandatory header", mt.Header},
		{"mandatory imperative part", mt.Mandatory},
		{"optional/conditional IE part", mt.ieFields},
	}
	prevMax := -1
	prevName := ""
	for _, part := range parts {
		if len(part.fields) == 0 {
			continue
		}
		minOrder, maxOrder := -1, -1
		for _, f := range part.fields {
			order := int(*f.Meta.EncodingOrder)
			if minOrder == -1 || order < minOrder {
				minOrder = order
			}
			if maxOrder == -1 || order > maxOrder {
				maxOrder = order
			}
		}
		if minOrder == -1 {
			continue
		}
		if prevMax != -1 && minOrder <= prevMax {
			return newError(ErrInvalidDescriptor, "message %s encoding_order places %s before %s ended (order %d)",
				mt.Desc.FullName(), part.name, prevName, minOrder)
		}
		prevMax = maxOrder
		prevName = part.name
	}
	return nil
}

// buildHeaderLayout derives the fixed header placement. Header fields precede
// or include the message-type selector.
//
// The only variable-width V header field accepted is a trailing bytes field of
// a non-dispatchable message (the opaque payload of an outer wrapper). It is
// kept in the header layout but is not part of the fixed header prefix.
func (s *Schema) buildHeaderLayout(mt *MessageType) error {
	layouts, octets, err := deriveFixedLayout(mt.Desc, mt.Header, 0, mt.Selector == nil, "mandatory header")
	if err != nil {
		return err
	}
	mt.headerLayout = layouts
	mt.fixedHeaderOctets = octets
	if mt.Selector != nil {
		found := false
		for _, layout := range mt.headerLayout {
			if layout.field != mt.Selector {
				continue
			}
			if layout.variable || layout.bitWidth != 8 || layout.bitOffset%8 != 0 {
				return newError(ErrInvalidDescriptor, "message-type selector %s must be one octet at a byte boundary", mt.Selector.Desc.FullName())
			}
			mt.SelectorOffset = layout.bitOffset / 8
			found = true
			break
		}
		if !found {
			return newError(ErrInvalidDescriptor, "message-type selector %s is not in the mandatory header", mt.Selector.Desc.FullName())
		}
	}
	return nil
}

// buildMandatoryLayout derives the fixed layout of the leading V-format fields
// of the mandatory imperative part. Length-prefixed LV/LV-E mandatory fields
// follow that block; a V field after a length-framed field is rejected because
// the engine would not know where the variable block ends.
func (s *Schema) buildMandatoryLayout(mt *MessageType) error {
	var vFields []*Field
	seenLength := false
	for _, f := range mt.Mandatory {
		switch f.Meta.Format {
		case ieFormatV:
			if seenLength {
				return newError(ErrInvalidDescriptor, "mandatory V field %s follows a length-framed mandatory field", f.Desc.FullName())
			}
			vFields = append(vFields, f)
		case ieFormatLV, ieFormatLVE:
			seenLength = true
		default:
			return newError(ErrInvalidDescriptor, "mandatory non-IEI field %s has unsupported format %d", f.Desc.FullName(), f.Meta.Format)
		}
	}
	if len(vFields) == 0 {
		return nil
	}
	baseBits := mt.fixedHeaderOctets * 8
	layouts, octets, err := deriveFixedLayout(mt.Desc, vFields, baseBits, false, "mandatory imperative part")
	if err != nil {
		return err
	}
	mt.mandatoryLayout = layouts
	mt.fixedMandatoryVOctets = octets
	return nil
}

// deriveFixedLayout derives the relative bit placement of one fixed V block.
// Encoding order defines the declaration order; explicit bit coordinates win
// over that order so two half-octet fields can share one octet. baseBits is the
// absolute bit position where the block starts (zero for the header, the end of
// the fixed header for the mandatory V block). No message or field name is
// consulted.
func deriveFixedLayout(desc protoreflect.MessageDescriptor, fields []*Field, baseBits int, allowTrailingVariable bool, label string) ([]headerFieldLayout, int, error) {
	occupied := []bool{}
	maxEnd := 0
	mark := func(start, end int) error {
		for len(occupied) < end {
			occupied = append(occupied, false)
		}
		for b := start; b < end; b++ {
			if occupied[b] {
				return newError(ErrInvalidDescriptor, "%s fields of %s overlap at bit %d", label, desc.FullName(), b)
			}
			occupied[b] = true
		}
		return nil
	}
	alignOctet := func(n int) int { return (n + 7) / 8 * 8 }
	layouts := make([]headerFieldLayout, 0, len(fields))
	for i, f := range fields {
		layout := headerFieldLayout{field: f}
		if f.Desc.IsList() {
			return nil, 0, newError(ErrInvalidDescriptor, "%s field %s must not be repeated", label, f.Desc.FullName())
		}
		switch f.Desc.Kind() {
		case protoreflect.BoolKind, protoreflect.EnumKind,
			protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
			protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind,
			protoreflect.Uint32Kind, protoreflect.Fixed32Kind,
			protoreflect.Uint64Kind, protoreflect.Fixed64Kind,
			protoreflect.BytesKind, protoreflect.MessageKind:
		default:
			return nil, 0, newError(ErrInvalidDescriptor, "%s field %s has unsupported kind %s", label, f.Desc.FullName(), f.Desc.Kind())
		}
		explicitBits := f.Meta.BitOctet != nil || f.Meta.BitWidth != nil
		if explicitBits {
			if f.Meta.BitOctet == nil || f.Meta.BitWidth == nil {
				return nil, 0, newError(ErrInvalidDescriptor, "%s field %s declares only part of its bit coordinates", label, f.Desc.FullName())
			}
			if *f.Meta.BitOctet < 1 {
				return nil, 0, newError(ErrInvalidDescriptor, "%s field %s declares bit_octet 0", label, f.Desc.FullName())
			}
			msb := 8
			if f.Meta.BitMSB != nil {
				msb = int(*f.Meta.BitMSB)
			}
			if msb < 1 || msb > 8 {
				return nil, 0, newError(ErrInvalidDescriptor, "%s field %s declares bit_msb %d", label, f.Desc.FullName(), msb)
			}
			width := int(*f.Meta.BitWidth)
			if width == 0 {
				return nil, 0, newError(ErrInvalidDescriptor, "%s field %s declares a zero bit width", label, f.Desc.FullName())
			}
			if f.Desc.Kind() != protoreflect.BytesKind && width > 64 {
				return nil, 0, newError(ErrInvalidDescriptor, "%s field %s declares an unsupported %d-bit width", label, f.Desc.FullName(), width)
			}
			absolute := bitOffset(int(*f.Meta.BitOctet), msb)
			if absolute < baseBits {
				return nil, 0, newError(ErrInvalidDescriptor, "%s field %s starts before its containing V block", label, f.Desc.FullName())
			}
			layout.bitOffset = absolute - baseBits
			layout.bitWidth = width
		} else {
			if f.Meta.ValueMinOctets == nil {
				return nil, 0, newError(ErrInvalidDescriptor, "%s field %s declares no octet width", label, f.Desc.FullName())
			}
			minWidth := int(*f.Meta.ValueMinOctets)
			maxWidth := minWidth
			if f.Meta.ValueMaxOctets != nil {
				maxWidth = int(*f.Meta.ValueMaxOctets)
			}
			layout.bitOffset = alignOctet(maxEnd)
			switch {
			case minWidth == maxWidth:
				if minWidth == 0 {
					return nil, 0, newError(ErrInvalidDescriptor, "%s field %s declares a zero octet width", label, f.Desc.FullName())
				}
				if f.Desc.Kind() != protoreflect.BytesKind && minWidth > 8 {
					return nil, 0, newError(ErrInvalidDescriptor, "%s field %s declares an unsupported %d-octet width", label, f.Desc.FullName(), minWidth)
				}
				layout.bitWidth = minWidth * 8
			case f.Desc.Kind() == protoreflect.BytesKind && allowTrailingVariable && i == len(fields)-1 && maxWidth > minWidth:
				// Opaque trailing payload of a non-dispatchable outer message.
				layout.variable = true
			default:
				return nil, 0, newError(ErrInvalidDescriptor, "%s field %s has a variable octet width", label, f.Desc.FullName())
			}
		}
		if layout.variable {
			if layout.bitOffset != maxEnd {
				return nil, 0, newError(ErrInvalidDescriptor, "variable %s field %s is not contiguous with the fixed block", label, f.Desc.FullName())
			}
			layouts = append(layouts, layout)
			continue
		}
		end := layout.bitOffset + layout.bitWidth
		if err := mark(layout.bitOffset, end); err != nil {
			return nil, 0, err
		}
		if end > maxEnd {
			maxEnd = end
		}
		layouts = append(layouts, layout)
	}
	for b := 0; b < maxEnd; b++ {
		if !occupied[b] {
			return nil, 0, newError(ErrInvalidDescriptor, "%s fields of %s leave a gap at bit %d", label, desc.FullName(), b)
		}
	}
	if maxEnd%8 != 0 {
		return nil, 0, newError(ErrInvalidDescriptor, "%s of %s ends at bit %d, which is not octet-aligned", label, desc.FullName(), maxEnd)
	}
	return layouts, maxEnd / 8, nil
}

// resolveFieldRules resolves and kind-checks every rule reference of a field.
func (s *Schema) resolveFieldRules(f *Field) error {
	var err error
	if f.Condition, err = s.resolveRule(f.Meta.ConditionRuleID, ruleKindConditional); err != nil {
		return err
	}
	if f.ElementLayout, err = s.resolveRule(f.Meta.ElementLayoutRuleID, ruleKindElementLayout); err != nil {
		return err
	}
	if f.Count, err = s.resolveRule(f.Meta.CountRuleID, ruleKindCount); err != nil {
		return err
	}
	if f.LengthDeriv, err = s.resolveRule(f.Meta.LengthDerivationRuleID, ruleKindLengthDerivation); err != nil {
		return err
	}
	if f.Delegation, err = s.resolveRule(f.Meta.DelegationRuleID, ruleKindDelegatedStructure); err != nil {
		return err
	}
	if f.Placement, err = s.resolveRule(f.Meta.PlacementRuleID, ruleKindPlacement); err != nil {
		return err
	}
	if f.Consistency, err = s.resolveRule(f.Meta.ConsistencyRuleID, ruleKindConsistency); err != nil {
		return err
	}
	if f.LengthWidth, err = s.resolveRule(f.Meta.LengthWidthRuleID, ruleKindLengthWidth); err != nil {
		return err
	}
	for _, alt := range f.Meta.AlternateIEIs {
		if _, err := s.resolveRule(alt.ConditionRuleID, ruleKindAlternateIEI); err != nil {
			return err
		}
	}
	return s.validateLengthWidthFieldUsage(f)
}

func (s *Schema) resolveRule(id string, wantKind int32) (*Rule, error) {
	if id == "" {
		return nil, nil
	}
	r, ok := s.rules[id]
	if !ok {
		return nil, newError(ErrInvalidDescriptor, "rule %q is referenced but not registered", id)
	}
	if r.Kind != wantKind {
		return nil, newError(ErrInvalidDescriptor, "rule %q is registered as %s but referenced as %s", id, describeRuleKind(r.Kind), describeRuleKind(wantKind))
	}
	return r, nil
}

// checkRuleExecutable verifies that the engine may execute a referenced rule.
// INCOMPLETE and unsupported rule kinds/operand kinds fail closed.
func (s *Schema) checkRuleExecutable(r *Rule) error {
	if r == nil {
		return nil
	}
	if r.Readiness == readinessIncomplete {
		return &Error{Code: ErrIncompleteRule, RuleID: r.ID, RuleKind: describeRuleKind(r.Kind), Offset: -1,
			Message: "schema records this rule as INCOMPLETE; the engine must not guess the wire boundary"}
	}
	if r.Kind == ruleKindPlacement && (r.Placement == nil || len(r.Placement.Segments) == 0) {
		return &Error{Code: ErrUnsupportedRule, RuleID: r.ID, RuleKind: describeRuleKind(r.Kind), Offset: -1,
			Message: "Placement rule has no executable segment plan"}
	}
	if !supportedRuleKinds[r.Kind] {
		return &Error{Code: ErrUnsupportedRule, RuleID: r.ID, RuleKind: describeRuleKind(r.Kind), Offset: -1,
			Message: "rule kind is not implemented by this engine build"}
	}
	if r.Kind == ruleKindDelegatedStructure {
		if r.Delegated == nil {
			return &Error{Code: ErrInvalidDescriptor, RuleID: r.ID, Offset: -1, Message: "delegated rule has no payload"}
		}
		if !r.Delegated.BoundaryKnown {
			return &Error{Code: ErrDelegationRequired, RuleID: r.ID, RuleKind: describeRuleKind(r.Kind), Offset: -1,
				Message: "delegated payload has no known NAS boundary; the engine must fail closed"}
		}
		switch r.Delegated.Boundary {
		case delegationBoundaryLengthDelimited, delegationBoundaryEnclosingRemaining, delegationBoundaryFixedOctets, delegationBoundaryVariantOctets:
			// Implemented by preserving the framed payload octets.
		default:
			return &Error{Code: ErrDelegationRequired, RuleID: r.ID, RuleKind: describeRuleKind(r.Kind), Offset: -1,
				Message: "delegated payload boundary kind is not implemented"}
		}
	}
	if r.Kind == ruleKindConditional && r.Condition != nil {
		for _, binding := range r.Condition.Bindings {
			if err := checkConditionExprSupported(binding.Expr); err != nil {
				return err
			}
		}
	}
	if r.Kind == ruleKindLengthWidth {
		if err := s.checkLengthWidthRule(r); err != nil {
			return err
		}
	}
	if r.Kind == ruleKindConsistency {
		if r.Consistency == nil {
			return &Error{Code: ErrInvalidDescriptor, RuleID: r.ID, Offset: -1,
				Message: "consistency rule has no payload"}
		}
		if !implementedConsistencyKind(r.Consistency.Kind) {
			return &Error{Code: ErrUnsupportedRule, RuleID: r.ID, RuleKind: describeRuleKind(r.Kind), Offset: -1,
				Message: "consistency rule kind is not implemented by this engine build"}
		}
	}
	return nil
}

func checkConditionExprSupported(expr *ConditionExpr) error {
	if expr == nil {
		return nil
	}
	if expr.Operand != nil {
		switch expr.Operand.Kind {
		case operandKindContextFlag, operandKindFieldValue, operandKindFieldPresence, operandKindMessageDirection:
			return nil
		default:
			return &Error{Code: ErrUnsupportedRule, RuleKind: "conditional", Offset: -1,
				Message: "condition operand kind is not implemented by this engine build"}
		}
	}
	for _, e := range expr.AllOf {
		if err := checkConditionExprSupported(e); err != nil {
			return err
		}
	}
	for _, e := range expr.AnyOf {
		if err := checkConditionExprSupported(e); err != nil {
			return err
		}
	}
	return checkConditionExprSupported(expr.Not)
}

// ieRules collects every rule reachable from an information element value
// structure (including nested element messages). The result is a derived cache.
func (s *Schema) ieRules(md protoreflect.MessageDescriptor) ([]*Rule, error) {
	if cached, ok := s.ieRuleCache[md.FullName()]; ok {
		return cached, nil
	}
	seenRule := map[string]bool{}
	type messageWalkKey struct {
		name    protoreflect.FullName
		variant bool
	}
	type layoutWalkKey struct {
		id      string
		variant bool
	}
	seenMsg := map[messageWalkKey]bool{}
	// layoutVisiting tracks the element-layout rules on the active walk path;
	// layoutVisited tracks fully walked rules. A rule is legitimately reusable
	// across layouts, so only re-entering a rule that is still on the active
	// path is a cycle.
	layoutVisiting := map[string]bool{}
	layoutVisited := map[layoutWalkKey]bool{}
	var out []*Rule
	addRule := func(r *Rule, variant bool) {
		// Do not preflight delegation within an unselected oneof subtree.
		// The selected child is checked when executed. All references still
		// resolve during the walk, including those in unselected branches.
		if r != nil && r.Kind == ruleKindDelegatedStructure && variant {
			return
		}
		if r == nil || seenRule[r.ID] {
			return
		}
		seenRule[r.ID] = true
		if r.Kind == ruleKindConsistency {
			// A CONSISTENCY rule constrains the values/presence of a bound
			// field. It is checked on the live instance when that field is
			// present (see validateMessageConditions), not as a type-level
			// preflight over every reachable oneof branch. This keeps an
			// unsupported consistency rule on an unselected branch from
			// blocking a message that does not carry it.
			return
		}
		out = append(out, r)
	}
	var walkLayout func(rule *Rule, variant bool) error
	var walkMessage func(desc protoreflect.MessageDescriptor, variant bool) error
	var walkSteps func(steps []LayoutStep, variant bool) error
	walkSteps = func(steps []LayoutStep, variant bool) error {
		for _, step := range steps {
			if step.ConditionRuleID != "" {
				r, err := s.resolveRule(step.ConditionRuleID, ruleKindConditional)
				if err != nil {
					return err
				}
				addRule(r, variant)
			}
			if step.LengthDerivationRuleID != "" {
				r, err := s.resolveRule(step.LengthDerivationRuleID, ruleKindLengthDerivation)
				if err != nil {
					return err
				}
				addRule(r, variant)
			}
			if step.CountRuleID != "" {
				r, err := s.resolveRule(step.CountRuleID, ruleKindCount)
				if err != nil {
					return err
				}
				addRule(r, variant)
			}
			if step.DelegationRuleID != "" {
				r, err := s.resolveRule(step.DelegationRuleID, ruleKindDelegatedStructure)
				if err != nil {
					return err
				}
				addRule(r, variant)
			}
			if step.ElementLayoutRuleID != "" {
				r, err := s.resolveRule(step.ElementLayoutRuleID, ruleKindElementLayout)
				if err != nil {
					return err
				}
				addRule(r, variant)
				if err := walkLayout(r, variant); err != nil {
					return err
				}
			}
			if len(step.Steps) > 0 {
				if err := walkSteps(step.Steps, variant); err != nil {
					return err
				}
			}
		}
		return nil
	}
	walkLayout = func(rule *Rule, variant bool) error {
		if rule == nil || rule.ElementLayout == nil {
			return nil
		}
		// A fully walked rule is legitimate reuse: its whole reachable rule set
		// was already collected, so walking it again adds nothing. Re-entering a
		// rule that is still on the active path is a reference cycle; recursing
		// would never terminate, so the descriptor set is rejected.
		key := layoutWalkKey{id: rule.ID, variant: variant}
		if layoutVisited[key] {
			return nil
		}
		if layoutVisiting[rule.ID] {
			return &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, RuleKind: describeRuleKind(rule.Kind), Offset: -1,
				Message: "element layout rule participates in a reference cycle"}
		}
		layoutVisiting[rule.ID] = true
		// A layout program is executable only when every rule it references
		// resolves. The error must not be dropped: a partial rule set would let
		// checkIEExecutable accept a structure the interpreter cannot execute.
		if err := walkSteps(rule.ElementLayout.Steps, variant); err != nil {
			return err
		}
		delete(layoutVisiting, rule.ID)
		layoutVisited[key] = true
		return nil
	}
	walkMessage = func(desc protoreflect.MessageDescriptor, variant bool) error {
		key := messageWalkKey{name: desc.FullName(), variant: variant}
		if seenMsg[key] {
			return nil
		}
		seenMsg[key] = true
		if wm, ok := s.wireMeta[desc.FullName()]; ok && wm.LayoutRuleID != "" {
			r, err := s.resolveRule(wm.LayoutRuleID, ruleKindElementLayout)
			if err != nil {
				return err
			}
			addRule(r, variant)
			if err := walkLayout(r, variant); err != nil {
				return err
			}
		}
		if im, ok := s.ieMeta[desc.FullName()]; ok && im.ValueLayoutRuleID != "" {
			r, err := s.resolveRule(im.ValueLayoutRuleID, ruleKindElementLayout)
			if err != nil {
				return err
			}
			addRule(r, variant)
			if err := walkLayout(r, variant); err != nil {
				return err
			}
		}
		fields := desc.Fields()
		for i := 0; i < fields.Len(); i++ {
			fd := fields.Get(i)
			oneof := fd.ContainingOneof()
			childVariant := variant || (oneof != nil && !oneof.IsSynthetic())
			meta, ok, err := decodeOption(fd.Options(), s.exts.field)
			if err != nil {
				return err
			}
			if !ok {
				continue
			}
			fm, err := convertFieldMeta(meta)
			if err != nil {
				return err
			}
			if fm.ConditionRuleID != "" {
				r, err := s.resolveRule(fm.ConditionRuleID, ruleKindConditional)
				if err != nil {
					return err
				}
				addRule(r, variant)
			}
			if fm.CountRuleID != "" {
				r, err := s.resolveRule(fm.CountRuleID, ruleKindCount)
				if err != nil {
					return err
				}
				addRule(r, variant)
			}
			if fm.LengthDerivationRuleID != "" {
				r, err := s.resolveRule(fm.LengthDerivationRuleID, ruleKindLengthDerivation)
				if err != nil {
					return err
				}
				addRule(r, variant)
			}
			if fm.DelegationRuleID != "" {
				r, err := s.resolveRule(fm.DelegationRuleID, ruleKindDelegatedStructure)
				if err != nil {
					return err
				}
				addRule(r, variant)
			}
			if fm.PlacementRuleID != "" {
				r, err := s.resolveRule(fm.PlacementRuleID, ruleKindPlacement)
				if err != nil {
					return err
				}
				addRule(r, variant)
			}
			if fm.ConsistencyRuleID != "" {
				r, err := s.resolveRule(fm.ConsistencyRuleID, ruleKindConsistency)
				if err != nil {
					return err
				}
				addRule(r, variant)
			}
			if fm.LengthWidthRuleID != "" {
				r, err := s.resolveRule(fm.LengthWidthRuleID, ruleKindLengthWidth)
				if err != nil {
					return err
				}
				addRule(r, variant)
			}
			for _, alt := range fm.AlternateIEIs {
				if alt.ConditionRuleID != "" {
					r, err := s.resolveRule(alt.ConditionRuleID, ruleKindAlternateIEI)
					if err != nil {
						return err
					}
					addRule(r, variant)
				}
			}
			if fm.ElementLayoutRuleID != "" {
				r, err := s.resolveRule(fm.ElementLayoutRuleID, ruleKindElementLayout)
				if err != nil {
					return err
				}
				addRule(r, variant)
				if err := walkLayout(r, variant); err != nil {
					return err
				}
				if layout := r.ElementLayout; layout != nil {
					if elementDesc, err := s.resolveMessage(layout.ElementMessage); err == nil && elementDesc != nil {
						if err := walkMessage(elementDesc, childVariant); err != nil {
							return err
						}
					} else if err != nil {
						return err
					}
				}
			}
			if fd.Kind() == protoreflect.MessageKind {
				if err := walkMessage(fd.Message(), childVariant); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := walkMessage(md, false); err != nil {
		return nil, err
	}
	s.ieRuleCache[md.FullName()] = out
	return out, nil
}

// checkIEExecutable fails closed when an IE value structure needs a rule that
// this engine build cannot execute.
func (s *Schema) checkIEExecutable(md protoreflect.MessageDescriptor) error {
	rules, err := s.ieRules(md)
	if err != nil {
		return err
	}
	for _, r := range rules {
		if err := s.checkRuleExecutable(r); err != nil {
			if e, ok := err.(*Error); ok {
				e.MessageTy = string(md.FullName())
			}
			return err
		}
	}
	return nil
}

func (s *Schema) resolveMessage(name string) (protoreflect.MessageDescriptor, error) {
	d, err := s.files.FindDescriptorByName(protoreflect.FullName(name))
	if err != nil {
		return nil, newError(ErrInvalidDescriptor, "cannot resolve message %q: %v", name, err)
	}
	md, ok := d.(protoreflect.MessageDescriptor)
	if !ok {
		return nil, newError(ErrInvalidDescriptor, "%q is not a message descriptor", name)
	}
	return md, nil
}

// messageDirection maps the descriptive direction string declared by the
// message metadata to the closed direction vocabulary. A value the engine does
// not understand stays unknown so that a direction-dependent rule fails closed.
func messageDirection(direction string) int32 {
	switch strings.ToLower(strings.TrimSpace(direction)) {
	case "ue to network", "ms to network", "mobile originated", "uplink":
		return directionMSToNetwork
	case "network to ue", "network to ms", "mobile terminated", "downlink":
		return directionNetworkToMS
	}
	return directionUnspecified
}

// ieFormatError is a marker used while validating field metadata.
const ieFormatError int32 = -1

// buildFieldPlan decodes and caches the (nas) metadata of every field of a
// message. The plan is derived from the DescriptorSet; it is not authored.
func (s *Schema) buildFieldPlan(md protoreflect.MessageDescriptor) error {
	if _, ok := s.fieldsByMessage[md.FullName()]; ok {
		return nil
	}
	_, isNASMessage, err := decodeOption(md.Options(), s.exts.message)
	if err != nil {
		return err
	}
	fields := md.Fields()
	plan := make([]*Field, 0, fields.Len())
	byName := map[protoreflect.Name]*Field{}
	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
		var fm FieldMeta
		meta, ok, err := decodeOption(fd.Options(), s.exts.field)
		if err != nil {
			return err
		}
		if ok {
			fm, err = convertFieldMeta(meta)
			if err != nil {
				return err
			}
		}
		if fm.WireRole != wireRoleUnspecified && !isNASMessage {
			return newError(ErrInvalidDescriptor, "wire_role is only valid on fields of a nas_message; found %s.%s", md.FullName(), fd.Name())
		}
		if len(fm.AlternateIEIs) > 0 && !isNASMessage {
			return newError(ErrInvalidDescriptor, "alternate_iei is only valid on fields of a nas_message; found %s.%s", md.FullName(), fd.Name())
		}
		field := &Field{Desc: fd, Meta: fm}
		if err := s.resolveFieldRules(field); err != nil {
			return err
		}
		plan = append(plan, field)
		byName[fd.Name()] = field
	}
	sort.SliceStable(plan, func(i, j int) bool {
		a, b := plan[i].Meta.EncodingOrder, plan[j].Meta.EncodingOrder
		if a == nil || b == nil {
			if a == nil && b == nil {
				return plan[i].Desc.Number() < plan[j].Desc.Number()
			}
			return a != nil
		}
		if *a != *b {
			return *a < *b
		}
		return plan[i].Desc.Number() < plan[j].Desc.Number()
	})
	s.fieldsByMessage[md.FullName()] = plan
	s.fieldByName[md.FullName()] = byName
	return nil
}

// fieldPlan returns the derived plan for any message in the descriptor set.
func (s *Schema) fieldPlan(md protoreflect.MessageDescriptor) ([]*Field, error) {
	if plan, ok := s.fieldsByMessage[md.FullName()]; ok {
		return plan, nil
	}
	if err := s.buildFieldPlan(md); err != nil {
		return nil, err
	}
	return s.fieldsByMessage[md.FullName()], nil
}

// fieldByNameOf returns one field of a message.
func (s *Schema) fieldByNameOf(md protoreflect.MessageDescriptor, name protoreflect.Name) (*Field, bool) {
	if plan, ok := s.fieldByName[md.FullName()]; ok {
		f, ok := plan[name]
		return f, ok
	}
	if err := s.buildFieldPlan(md); err != nil {
		return nil, false
	}
	f, ok := s.fieldByName[md.FullName()][name]
	return f, ok
}
