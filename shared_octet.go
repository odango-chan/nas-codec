package nascodec

import (
	"fmt"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

// sharedOneofState carries the discriminator/value split for a type 1
// embedded IE whose value shares the discriminator octet. The discriminator
// holds the IEI in its high bits and the value in its low valueBits bits.
type sharedOneofState struct {
	discriminator *Field
	valueBits     int
	lowValue      uint64
	typeValue     uint64
}

type sharedOctetSpec struct {
	oneofField    string
	discriminator *Field
	fieldWidth    int
	members       map[uint32]int
}

func sharedOneofStepAfterLength(steps []LayoutStep, index int) bool {
	return index+1 < len(steps) && steps[index+1].Kind == layoutStepOneofVariant && steps[index+1].SharesDiscriminatorOctet
}

func sharedOneofSpecUsable(spec *sharedOctetSpec) bool {
	return spec != nil && spec.discriminator != nil && len(spec.members) > 0
}

// sharedMessageValueBits returns the declared half-octet value width of one
// embedded type 1 IE. The formal schema marks the value field with value_bits.
func (s *Schema) sharedMessageValueBits(md protoreflect.MessageDescriptor) (int, bool) {
	plan, ok := s.fieldsByMessage[md.FullName()]
	if !ok {
		return 0, false
	}
	bits := 0
	for _, f := range plan {
		if f.Meta.ValueBits == nil {
			continue
		}
		v := int(*f.Meta.ValueBits)
		if v <= 0 {
			return 0, false
		}
		if bits != 0 && bits != v {
			return 0, false
		}
		bits = v
	}
	if bits == 0 {
		return 0, false
	}
	return bits, true
}

// sharedOneofSpecAfterLength detects a oneof step that follows a length-field
// step and declares shares_discriminator_octet. It resolves the discriminator
// field and the type-1 members whose half-octet value may be embedded in it.
// Unsupported shapes (ancestor/embedded/wire sources or non-current-message
// fields) return nil so the caller fails closed only if a NONE length width is
// actually selected.
func (s *Schema) sharedOneofSpecAfterLength(steps []LayoutStep, index int, md protoreflect.MessageDescriptor) (*sharedOctetSpec, error) {
	if index+1 >= len(steps) {
		return nil, nil
	}
	next := steps[index+1]
	if next.Kind != layoutStepOneofVariant || !next.SharesDiscriminatorOctet {
		return nil, nil
	}
	oneof := md.Oneofs().ByName(protoreflect.Name(next.Field))
	if oneof == nil {
		return nil, &Error{Code: ErrInvalidDescriptor, Offset: -1, MessageTy: string(md.FullName()),
			Message: fmt.Sprintf("shared-discriminator oneof %q does not exist", next.Field)}
	}
	members, err := s.oneofMemberFields(oneof, md)
	if err != nil {
		return nil, err
	}
	sourceName := ""
	for _, f := range members {
		if f.Meta.DiscriminatorSourceField == "" {
			continue
		}
		if kind := f.Meta.DiscriminatorSourceKind; kind != 0 && kind != discriminatorSourceSiblingField {
			return nil, nil
		}
		if f.Meta.DiscriminatorSourceMessage != "" && f.Meta.DiscriminatorSourceMessage != string(md.FullName()) {
			return nil, nil
		}
		if sourceName == "" {
			sourceName = f.Meta.DiscriminatorSourceField
		} else if sourceName != f.Meta.DiscriminatorSourceField {
			return nil, nil
		}
	}
	if sourceName == "" {
		return nil, nil
	}
	disc, ok := s.fieldByNameOf(md, protoreflect.Name(sourceName))
	if !ok || disc.Meta.BitOctet == nil || disc.Meta.BitWidth == nil {
		return nil, nil
	}
	fieldWidth := int(*disc.Meta.BitWidth)
	if fieldWidth <= 0 || fieldWidth > 64 {
		return nil, nil
	}
	memberBits := map[uint32]int{}
	for _, f := range members {
		if f.Meta.Discriminator == nil || f.Desc.Kind() != protoreflect.MessageKind {
			continue
		}
		bits, ok := s.sharedMessageValueBits(f.Desc.Message())
		if !ok || bits <= 0 || bits >= fieldWidth {
			continue
		}
		if prev, ok := memberBits[*f.Meta.Discriminator]; ok && prev != bits {
			return nil, nil
		}
		memberBits[*f.Meta.Discriminator] = bits
	}
	return &sharedOctetSpec{oneofField: next.Field, discriminator: disc, fieldWidth: fieldWidth, members: memberBits}, nil
}

// trySharedLengthWidthDecode normalizes a type 1 embedded IE for the preceding
// LENGTH_FIELD step. It only returns a candidate when the discriminator octet
// contains a type-1 member's IEI in its high bits and the overridden
// length-width rule selects NONE.
func (s *Schema) trySharedLengthWidthDecode(spec *sharedOctetSpec, f *Field, deriv *Rule, msg protoreflect.Message, ctx *evalContext, explicit int32) (int32, *sharedOneofState, bool, error) {
	if spec == nil || spec.discriminator == nil || len(spec.members) == 0 {
		return 0, nil, false, nil
	}
	fd := spec.discriminator.Desc
	raw := fieldNumeric(msg, fd)
	if raw < 0 {
		return 0, nil, false, nil
	}
	var found *sharedOneofState
	for disc, bits := range spec.members {
		typeBits := spec.fieldWidth - bits
		if typeBits <= 0 || typeBits > 64 {
			continue
		}
		if uint64(disc) >= uint64(1)<<uint(typeBits) {
			continue
		}
		if uint64(raw)>>uint(bits) != uint64(disc) {
			continue
		}
		overrides := map[string]int64{string(fd.Name()): int64(disc)}
		width, _, err := s.lengthWidthForLayoutField(f, deriv, msg, ctx, explicit, overrides)
		if err != nil {
			return 0, nil, false, err
		}
		if width != lengthIndicatorNone {
			continue
		}
		if found != nil {
			return 0, nil, false, &Error{Code: ErrInvalidLength, Offset: -1, MessageTy: string(msg.Descriptor().FullName()), Field: string(fd.Name()),
				Message: "more than one shared-discriminator member matches the encoded octet"}
		}
		mask := uint64(1)<<uint(bits) - 1
		found = &sharedOneofState{discriminator: spec.discriminator, valueBits: bits, lowValue: uint64(raw) & mask, typeValue: uint64(disc)}
	}
	if found == nil {
		return 0, nil, false, nil
	}
	return lengthIndicatorNone, found, true, nil
}

// sharedStateForEncode resolves the type-1 member selected by the current
// discriminator value without mutating the layout.
func (s *Schema) sharedStateForEncode(spec *sharedOctetSpec, msg protoreflect.Message) (*sharedOneofState, error) {
	if spec == nil || spec.discriminator == nil || len(spec.members) == 0 {
		return nil, nil
	}
	typeVal := fieldNumeric(msg, spec.discriminator.Desc)
	if typeVal < 0 {
		return nil, &Error{Code: ErrValueRange, Offset: -1, Field: string(spec.discriminator.Desc.Name()),
			MessageTy: string(msg.Descriptor().FullName()), Message: "shared discriminator value is negative"}
	}
	bits, ok := spec.members[uint32(typeVal)]
	if !ok {
		return nil, nil
	}
	typeBits := spec.fieldWidth - bits
	if typeBits <= 0 || typeBits > 64 || uint64(typeVal) >= uint64(1)<<uint(typeBits) {
		return nil, &Error{Code: ErrValueRange, Offset: -1, Field: string(spec.discriminator.Desc.Name()),
			MessageTy: string(msg.Descriptor().FullName()), Message: "shared discriminator type does not fit the discriminator octet"}
	}
	return &sharedOneofState{discriminator: spec.discriminator, valueBits: bits, typeValue: uint64(typeVal)}, nil
}

func (s *Schema) encodeSharedOneofVariant(step LayoutStep, md protoreflect.MessageDescriptor, msg protoreflect.Message, f *Field, e *layoutEncoder, ctx *evalContext, state sharedOneofState) error {
	if f == nil || f.Desc.Kind() != protoreflect.MessageKind || state.discriminator == nil {
		return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
			Message: "shared discriminator octet is only implemented for message-typed type 1 members"}
	}
	if err := s.checkIEExecutable(f.Desc.Message()); err != nil {
		return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
	}
	memberRule, err := s.oneofMemberLayoutRule(step, f)
	if err != nil {
		return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
	}
	member := msg.Get(f.Desc).Message()
	var value []byte
	if memberRule != nil {
		value, err = s.encodeLayout(memberRule, f.Desc.Message(), member, ctx)
	} else {
		value, err = s.encodeMessageValue(f.Desc.Message(), member, ctx)
	}
	if err != nil {
		return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
	}
	if err := validateValueOctets(f, len(value)); err != nil {
		return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
	}
	if len(value) > 1 {
		return &Error{Code: ErrInvalidLength, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
			Message: fmt.Sprintf("shared type 1 value encodes to %d octets; only a half-octet value is supported", len(value))}
	}
	var payload uint64
	if len(value) == 1 {
		payload = uint64(value[0])
	}
	if state.valueBits <= 0 || state.valueBits >= 64 || payload >= uint64(1)<<uint(state.valueBits) {
		return &Error{Code: ErrValueRange, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
			Message: "shared type 1 value does not fit the declared half-octet"}
	}
	fd := state.discriminator.Desc
	typeVal := fieldNumeric(msg, fd)
	if typeVal < 0 || f.Meta.Discriminator == nil || uint32(typeVal) != *f.Meta.Discriminator {
		return &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), Offset: -1, MessageTy: string(md.FullName()),
			Message: "shared oneof member does not match the discriminator value"}
	}
	width := 0
	if state.discriminator.Meta.BitWidth != nil {
		width = int(*state.discriminator.Meta.BitWidth)
	}
	typeBits := width - state.valueBits
	if state.discriminator.Meta.BitOctet == nil || width <= 0 || width > 64 || typeBits <= 0 || typeBits > 64 || uint64(typeVal) >= uint64(1)<<uint(typeBits) {
		return &Error{Code: ErrInvalidDescriptor, Field: string(fd.Name()), Offset: -1, MessageTy: string(md.FullName()),
			Message: "shared discriminator field has no usable octet/value split"}
	}
	msb := 8
	if state.discriminator.Meta.BitMSB != nil {
		msb = int(*state.discriminator.Meta.BitMSB)
	}
	combined := uint64(typeVal)<<uint(state.valueBits) | payload
	e.writeBits(int(*state.discriminator.Meta.BitOctet), msb, width, combined)
	return nil
}

func (s *Schema) decodeSharedOneofVariant(step LayoutStep, md protoreflect.MessageDescriptor, msg protoreflect.Message, f *Field, d *layoutDecoder, ctx *evalContext, state sharedOneofState) error {
	if f == nil || f.Desc.Kind() != protoreflect.MessageKind {
		return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "shared discriminator octet is only implemented for message-typed type 1 members"}
	}
	if state.valueBits <= 0 || state.valueBits > 8 || state.lowValue >= uint64(1)<<uint(state.valueBits) {
		return &Error{Code: ErrInvalidLength, Field: string(f.Desc.Name()), Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "shared type 1 value does not fit the half-octet"}
	}
	if err := s.checkIEExecutable(f.Desc.Message()); err != nil {
		return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
	}
	value := []byte{byte(state.lowValue)}
	if err := validateValueOctets(f, len(value)); err != nil {
		return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
	}
	child := dynamicpb.NewMessage(f.Desc.Message())
	if err := s.decodeMessageValue(f.Desc.Message(), child, value, ctx); err != nil {
		return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
	}
	msg.Set(f.Desc, protoreflect.ValueOfMessage(child))
	return nil
}
