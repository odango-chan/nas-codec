package nascodec

import (
	"fmt"
	"sort"

	"google.golang.org/protobuf/reflect/protoreflect"
)

type bitRange struct {
	start int
	end   int
	field *Field
	label string
	// conditional marks a field whose presence is conditional. Conditionally
	// exclusive alternatives may legitimately share the same bits (for example
	// the 5G mobile identity format branches); the Loader cannot evaluate the
	// caller/context predicate, so such an overlap is not proof of a structural
	// conflict.
	conditional bool
	// variablePosition marks a field whose bit coordinates are relative to its
	// own placement segment, not to the enclosing message/value origin. Two
	// such fields may share coordinates in different segments.
	variablePosition bool
}

func (r bitRange) overlaps(other bitRange) bool {
	if r.conditional || other.conditional || r.variablePosition || other.variablePosition {
		return false
	}
	return r.start < other.end && other.start < r.end
}

// validateMessageLayout validates the fixed top-level layout of one NAS
// message. Header fields use the NAS Message first-octet coordinate origin.
// The explicit selector must be one octet at a byte boundary. Header ranges
// must be contiguous and may not overlap. Explicit mandatory coordinates share
// the same origin and may not overlap a header field or another explicit
// mandatory field.
func (s *Schema) validateMessageLayout(mt *MessageType) error {
	var payloadName protoreflect.Name
	if mt.Envelope != nil && mt.Envelope.OpaquePayload.Field != "" {
		payloadName = protoreflect.Name(mt.Envelope.OpaquePayload.Field)
	}
	var header []*Field
	for _, f := range mt.Header {
		if mt.Envelope != nil && f.Desc.Name() == payloadName {
			continue
		}
		header = append(header, f)
	}

	ranges := make([]bitRange, 0, len(header))
	nextBit := 0
	for i, f := range header {
		// A non-dispatchable legacy wrapper may end its header with one
		// variable opaque bytes field. Its minimum width is sufficient for
		// coordinate overlap checks; the runtime preserves the full payload.
		requireFixed := !(mt.Selector == nil && i == len(header)-1 && f.Desc.Kind() == protoreflect.BytesKind)
		r, err := s.fieldBitRange(f, nextBit, requireFixed)
		if err != nil {
			return err
		}
		ranges = append(ranges, r)
		if r.end > nextBit {
			nextBit = r.end
		}
	}
	sort.SliceStable(ranges, func(i, j int) bool {
		if ranges[i].start != ranges[j].start {
			return ranges[i].start < ranges[j].start
		}
		return ranges[i].end < ranges[j].end
	})
	for i := 0; i < len(ranges); i++ {
		if i > 0 {
			if ranges[i].start < ranges[i-1].end {
				return newError(ErrInvalidDescriptor, "HEADER fields %s and %s overlap at bit %d",
					ranges[i-1].field.Desc.FullName(), ranges[i].field.Desc.FullName(), ranges[i].start)
			}
			if ranges[i].start != ranges[i-1].end {
				return newError(ErrInvalidDescriptor, "HEADER fields %s and %s leave an unmapped bit gap",
					ranges[i-1].field.Desc.FullName(), ranges[i].field.Desc.FullName())
			}
		}
	}
	if len(ranges) > 0 {
		if ranges[0].start != 0 {
			return newError(ErrInvalidDescriptor, "first HEADER field %s does not start at message octet 1", ranges[0].field.Desc.FullName())
		}
	}
	if mt.Selector != nil {
		found := false
		for _, r := range ranges {
			if r.field != mt.Selector {
				continue
			}
			if r.end-r.start != 8 || r.start%8 != 0 {
				return newError(ErrInvalidDescriptor, "message-type selector %s must be one octet at a byte boundary", mt.Selector.Desc.FullName())
			}
			mt.SelectorOffset = r.start / 8
			found = true
			break
		}
		if !found {
			return newError(ErrInvalidDescriptor, "message-type selector %s is not a HEADER field", mt.Selector.Desc.FullName())
		}
	}

	// Explicit mandatory coordinates share the NAS Message origin with the
	// header. Check them for overlap against the header and each other.
	var explicit []bitRange
	for _, f := range mt.Fields {
		if f.Meta.DecoderOnly || f.Meta.WireRole == wireRoleOptionalIE || f.Meta.WireRole == wireRoleHeader || f.Meta.WireRole == wireRoleSpareHalfOctet {
			continue
		}
		if f.Meta.BitOctet == nil {
			continue
		}
		r, err := s.fieldBitRange(f, 0, false)
		if err != nil {
			return err
		}
		explicit = append(explicit, r)
	}
	for _, er := range explicit {
		for _, hr := range ranges {
			if er.overlaps(hr) {
				return newError(ErrInvalidDescriptor, "mandatory field %s overlaps HEADER field %s at bit %d",
					er.field.Desc.FullName(), hr.field.Desc.FullName(), er.start)
			}
		}
	}
	for i := 0; i < len(explicit); i++ {
		for j := i + 1; j < len(explicit); j++ {
			if explicit[i].overlaps(explicit[j]) {
				return newError(ErrInvalidDescriptor, "mandatory fields %s and %s overlap at bit %d",
					explicit[i].field.Desc.FullName(), explicit[j].field.Desc.FullName(), explicit[i].start)
			}
		}
	}
	capacity := s.coordinateCapacityBits(mt.Desc)
	for _, r := range append(ranges, explicit...) {
		if uint64(r.end) > capacity {
			return newError(ErrInvalidDescriptor, "field %s bit coordinates end at bit %d, outside the declared message capacity of %d bits",
				r.field.Desc.FullName(), r.end, capacity)
		}
	}
	return nil
}

// fieldBitRange returns the range of one field. For implicit fields, start is
// supplied by the caller (the next sequential bit). For explicit fields, start
// is derived from bit_octet/bit_msb. width is bit_width or the fixed octet width.
func (s *Schema) fieldBitRange(f *Field, implicitStart int, requireFixed bool) (bitRange, error) {
	r := bitRange{field: f, start: implicitStart, label: string(f.Desc.FullName()),
		conditional: f.Meta.Presence == presenceConditional, variablePosition: f.Meta.VariablePosition}
	hasOctet := f.Meta.BitOctet != nil
	hasWidth := f.Meta.BitWidth != nil
	// A bit_width without bit_octet is a width declaration used by element
	// layouts, not a coordinate. Only an octet without a width is incomplete.
	if hasOctet && !hasWidth {
		return r, newError(ErrInvalidDescriptor, "field %s declares bit_octet without bit_width", f.Desc.FullName())
	}

	if hasOctet {
		octet := int(*f.Meta.BitOctet)
		if octet < 1 {
			return r, newError(ErrInvalidDescriptor, "field %s declares bit_octet %d", f.Desc.FullName(), octet)
		}
		msb := 8
		if f.Meta.BitMSB != nil {
			msb = int(*f.Meta.BitMSB)
		}
		if msb < 1 || msb > 8 {
			return r, newError(ErrInvalidDescriptor, "field %s declares bit_msb %d outside 1..8", f.Desc.FullName(), msb)
		}
		width := int(*f.Meta.BitWidth)
		if width < 1 {
			return r, newError(ErrInvalidDescriptor, "field %s declares bit_width %d", f.Desc.FullName(), width)
		}
		r.start = bitOffset(octet, msb)
		r.end = r.start + width
		return r, nil
	}
	if f.Meta.ValueMinOctets == nil {
		return r, newError(ErrInvalidDescriptor, "field %s declares no fixed octet width", f.Desc.FullName())
	}
	min := int(*f.Meta.ValueMinOctets)
	max := min
	if f.Meta.ValueMaxOctets != nil {
		max = int(*f.Meta.ValueMaxOctets)
	}
	if requireFixed && min != max {
		return r, newError(ErrInvalidDescriptor, "field %s has a variable octet width in the fixed header", f.Desc.FullName())
	}
	if min < 1 {
		return r, newError(ErrInvalidDescriptor, "field %s declares a non-positive octet width", f.Desc.FullName())
	}
	r.end = r.start + min*8
	return r, nil
}

// coordinateCapacityBits is the upper bound available for coordinates in one
// message. An information-element value structure uses its declared maximum
// value-part width. Otherwise the declared field maxima are summed; a missing
// maximum is conservatively treated as the NAS 65535-octet ceiling.
func (s *Schema) coordinateCapacityBits(md protoreflect.MessageDescriptor) uint64 {
	name := md.FullName()
	if im, ok := s.ieMeta[name]; ok && im.ValueMaxOctets != nil {
		return uint64(*im.ValueMaxOctets) * 8
	}
	if wm, ok := s.wireMeta[name]; ok && wm.ValueOctets != nil {
		return uint64(*wm.ValueOctets) * 8
	}
	var total uint64
	fields := md.Fields()
	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
		if meta, ok, err := decodeOption(fd.Options(), s.exts.field); err == nil && ok {
			fm, err := convertFieldMeta(meta)
			if err == nil {
				if fm.DecoderOnly {
					continue
				}
				if fm.ValueMaxOctets != nil {
					total += uint64(*fm.ValueMaxOctets)
					continue
				}
				if fm.ValueMinOctets != nil {
					total += uint64(*fm.ValueMinOctets)
					continue
				}
			}
		}
		total += 65535
	}
	if total == 0 {
		total = 65535
	}
	return total * 8
}

// validateValueCoordinates validates the IE Value Part coordinate space of a
// message that is not a top-level NAS message, plus the fixed bit regions and
// any explicit coordinates in any message. Each message/IE value is its own
// origin; no coordinate_base field or implicit global origin is used.
func (s *Schema) validateValueCoordinates(md protoreflect.MessageDescriptor) error {
	fields := md.Fields()
	var ranges []bitRange
	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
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
		if fm.DecoderOnly {
			continue
		}
		if fm.BitOctet == nil {
			continue
		}
		if fm.BitWidth == nil {
			return newError(ErrInvalidDescriptor, "field %s declares bit_octet without bit_width", fd.FullName())
		}
		f := &Field{Desc: fd, Meta: fm}
		r, err := s.fieldBitRange(f, 0, false)
		if err != nil {
			return err
		}
		ranges = append(ranges, r)
	}
	if wm, ok := s.wireMeta[md.FullName()]; ok {
		for i := range wm.FixedBitRegions {
			region := wm.FixedBitRegions[i]
			if region.BitOctet < 1 {
				return newError(ErrInvalidDescriptor, "fixed bit region of %s declares bit_octet %d", md.FullName(), region.BitOctet)
			}
			msb := region.BitMSB
			if msb < 1 || msb > 8 {
				return newError(ErrInvalidDescriptor, "fixed bit region of %s declares bit_msb %d", md.FullName(), msb)
			}
			if region.BitWidth < 1 {
				return newError(ErrInvalidDescriptor, "fixed bit region of %s declares bit_width %d", md.FullName(), region.BitWidth)
			}
			// A fixed bit region is declared as a single-octet run: the
			// starting MSB is its highest bit and the run may not cross into
			// the next octet. Multi-octet extension regions are one record per
			// octet by contract.
			if region.BitWidth > region.BitMSB {
				return newError(ErrInvalidDescriptor, "fixed bit region of %s declares bit_width %d greater than bit_msb %d", md.FullName(), region.BitWidth, region.BitMSB)
			}
			if region.Value >= uint64(1)<<region.BitWidth {
				return newError(ErrInvalidDescriptor, "fixed bit region of %s declares value %d outside its %d-bit width", md.FullName(), region.Value, region.BitWidth)
			}
			start := bitOffset(int(region.BitOctet), int(msb))
			ranges = append(ranges, bitRange{start: start, end: start + int(region.BitWidth), label: fmt.Sprintf("%s fixed bit region", md.FullName())})
		}
	}
	sort.SliceStable(ranges, func(i, j int) bool {
		if ranges[i].start != ranges[j].start {
			return ranges[i].start < ranges[j].start
		}
		return ranges[i].end < ranges[j].end
	})
	capacity := s.coordinateCapacityBits(md)
	for i := 0; i < len(ranges); i++ {
		if uint64(ranges[i].end) > capacity {
			name := ranges[i].label
			if ranges[i].field != nil {
				name = string(ranges[i].field.Desc.FullName())
			} else if name == "" {
				name = string(md.FullName())
			}
			return newError(ErrInvalidDescriptor, "field or region %s ends at bit %d, outside the value-part capacity of %d bits", name, ranges[i].end, capacity)
		}
		for j := 0; j < i; j++ {
			if ranges[j].overlaps(ranges[i]) {
				left, right := ranges[j].label, ranges[i].label
				if ranges[j].field != nil {
					left = string(ranges[j].field.Desc.FullName())
				}
				if ranges[i].field != nil {
					right = string(ranges[i].field.Desc.FullName())
				}
				return newError(ErrInvalidDescriptor, "bit coordinates overlap in %s between %s and %s", md.FullName(), left, right)
			}
		}
	}
	return nil
}

// validateEnvelope checks the generic envelope shape. It never looks at a
// message name, a field name convention, a message_type_code default or a
// free-form note to discover the selector or payload.
func (s *Schema) validateEnvelope(mt *MessageType) error {
	em := mt.Envelope
	if em == nil {
		return nil
	}
	if em.Role != envelopeRoleSecurityProtected {
		return newError(ErrInvalidDescriptor, "envelope %s declares unsupported envelope role %d", mt.Desc.FullName(), em.Role)
	}
	if em.PayloadBoundary != envelopeBoundaryToEnd {
		return newError(ErrInvalidDescriptor, "envelope %s declares unsupported opaque payload boundary %d", mt.Desc.FullName(), em.PayloadBoundary)
	}
	if len(em.Selector) == 0 {
		return newError(ErrInvalidDescriptor, "envelope %s has no selector terms", mt.Desc.FullName())
	}
	seen := map[protoreflect.Name]bool{}
	for _, term := range em.Selector {
		if term.Field.Message != "" && term.Field.Message != string(mt.Desc.FullName()) {
			return newError(ErrInvalidDescriptor, "envelope selector field %s.%s references another message", mt.Desc.FullName(), term.Field.Field)
		}
		if term.Field.Field == "" {
			return newError(ErrInvalidDescriptor, "envelope %s has a selector term with no field", mt.Desc.FullName())
		}
		name := protoreflect.Name(term.Field.Field)
		if seen[name] {
			return newError(ErrInvalidDescriptor, "envelope %s selector names field %s more than once", mt.Desc.FullName(), name)
		}
		seen[name] = true
		f, ok := mt.FieldByName[name]
		if !ok {
			return newError(ErrInvalidDescriptor, "envelope %s selector names unknown field %s", mt.Desc.FullName(), name)
		}
		if f.Meta.DecoderOnly || f.Meta.EncodingOrder == nil || f.Meta.WireRole != wireRoleHeader || f.Desc.IsList() || f.Desc.IsMap() {
			return newError(ErrInvalidDescriptor, "envelope %s selector field %s must be a scalar wire HEADER field", mt.Desc.FullName(), name)
		}
		if len(term.Integers) == 0 && len(term.Enums) == 0 {
			return newError(ErrInvalidDescriptor, "envelope %s selector term for %s has no accepted values", mt.Desc.FullName(), name)
		}
		if f.Desc.Kind() == protoreflect.EnumKind {
			enum := f.Desc.Enum()
			for _, nameValue := range term.Enums {
				// Enum values that are not declared are invalid; no fallback,
				// no zero-value default and no textual message-name match.
				if enum == nil || enum.Values().ByName(protoreflect.Name(nameValue)) == nil {
					return newError(ErrInvalidDescriptor, "envelope %s selector term for %s names undeclared enum value %q", mt.Desc.FullName(), name, nameValue)
				}
				if !envelopeSelectorValueFits(f, int64(enum.Values().ByName(protoreflect.Name(nameValue)).Number())) {
					return newError(ErrInvalidDescriptor, "envelope %s selector term for %s has enum value %q outside its wire width", mt.Desc.FullName(), name, nameValue)
				}
			}
			// The contract permits either numeric enum values or enum names.
			// Reject overflow before converting int64 to EnumNumber (int32).
			for _, v := range term.Integers {
				if !envelopeSelectorValueFits(f, v) || enum == nil || enum.Values().ByNumber(protoreflect.EnumNumber(v)) == nil {
					return newError(ErrInvalidDescriptor, "envelope %s selector term for %s uses invalid enum number %d", mt.Desc.FullName(), name, v)
				}
			}
		} else if len(term.Enums) != 0 {
			return newError(ErrInvalidDescriptor, "envelope %s selector term for non-enum field %s uses enum names", mt.Desc.FullName(), name)
		} else {
			for _, v := range term.Integers {
				if !envelopeSelectorValueFits(f, v) {
					return newError(ErrInvalidDescriptor, "envelope %s selector term for %s uses integer %d outside its scalar type or wire width", mt.Desc.FullName(), name, v)
				}
			}
		}
	}

	payloadRef := em.OpaquePayload
	if payloadRef.Field == "" {
		return newError(ErrInvalidDescriptor, "envelope %s has no opaque payload field", mt.Desc.FullName())
	}
	if payloadRef.Message != "" && payloadRef.Message != string(mt.Desc.FullName()) {
		return newError(ErrInvalidDescriptor, "envelope %s opaque payload references another message", mt.Desc.FullName())
	}
	payload, ok := mt.FieldByName[protoreflect.Name(payloadRef.Field)]
	if !ok {
		return newError(ErrInvalidDescriptor, "envelope %s opaque payload names unknown field %s", mt.Desc.FullName(), payloadRef.Field)
	}
	if payload.Meta.DecoderOnly || payload.Meta.EncodingOrder == nil {
		return newError(ErrInvalidDescriptor, "envelope %s opaque payload %s must be a wire field with encoding_order", mt.Desc.FullName(), payloadRef.Field)
	}
	if payload.Meta.WireRole != wireRoleMandatoryIE || payload.Meta.IEI != nil || payload.Meta.Presence != presenceMandatory || payload.Meta.Format != ieFormatV {
		return newError(ErrInvalidDescriptor, "envelope %s opaque payload %s must be a MANDATORY_IE non-IEI V field", mt.Desc.FullName(), payloadRef.Field)
	}
	if payload.Desc.Kind() != protoreflect.BytesKind || payload.Desc.IsList() {
		return newError(ErrInvalidDescriptor, "envelope %s opaque payload %s must be a non-repeated bytes field", mt.Desc.FullName(), payloadRef.Field)
	}
	if payload.Meta.ValueMinOctets == nil || payload.Meta.ValueMaxOctets == nil || *payload.Meta.ValueMaxOctets <= *payload.Meta.ValueMinOctets {
		return newError(ErrInvalidDescriptor, "envelope %s opaque payload %s must declare a variable octet length", mt.Desc.FullName(), payloadRef.Field)
	}
	if em.PayloadMin != nil && *em.PayloadMin != *payload.Meta.ValueMinOctets {
		return newError(ErrInvalidDescriptor, "envelope %s opaque payload minimum differs from field %s", mt.Desc.FullName(), payloadRef.Field)
	}
	if em.PayloadMax != nil && *em.PayloadMax != *payload.Meta.ValueMaxOctets {
		return newError(ErrInvalidDescriptor, "envelope %s opaque payload maximum differs from field %s", mt.Desc.FullName(), payloadRef.Field)
	}
	// The payload must be the final wire field so "to envelope end" is an
	// unambiguous boundary.
	payloadOrder := *payload.Meta.EncodingOrder
	for _, f := range mt.Fields {
		if f.Meta.DecoderOnly || f == payload {
			continue
		}
		if f.Meta.EncodingOrder != nil && *f.Meta.EncodingOrder > payloadOrder {
			return newError(ErrInvalidDescriptor, "envelope %s has field %s after the opaque payload", mt.Desc.FullName(), f.Desc.FullName())
		}
	}
	return nil
}

// envelopeSelectorValueFits checks the Protobuf scalar representation and the
// declared fixed wire width without truncating an out-of-range selector.
func envelopeSelectorValueFits(f *Field, v int64) bool {
	var typeBits uint64
	var signed bool
	switch f.Desc.Kind() {
	case protoreflect.EnumKind, protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		typeBits, signed = 32, true
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		typeBits, signed = 64, true
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		typeBits = 32
	case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		typeBits = 64
	default:
		return false
	}
	if signed && typeBits == 32 && (v < -1<<31 || v > 1<<31-1) {
		return false
	}
	if !signed && (v < 0 || (typeBits == 32 && uint64(v) > 1<<32-1)) {
		return false
	}
	var wireBits uint64
	switch {
	case f.Meta.BitWidth != nil:
		wireBits = uint64(*f.Meta.BitWidth)
	case f.Meta.ValueBits != nil:
		wireBits = uint64(*f.Meta.ValueBits)
	case f.Meta.ValueMinOctets != nil && f.Meta.ValueMaxOctets != nil && *f.Meta.ValueMinOctets == *f.Meta.ValueMaxOctets:
		wireBits = uint64(*f.Meta.ValueMinOctets) * 8
	default:
		return false
	}
	if wireBits == 0 {
		return false
	}
	if v < 0 {
		return signed && (wireBits >= 64 || v >= -(int64(1)<<(wireBits-1)))
	}
	if wireBits >= 64 {
		return true
	}
	if signed {
		return uint64(v) < uint64(1)<<(wireBits-1)
	}
	return uint64(v) < uint64(1)<<wireBits
}
