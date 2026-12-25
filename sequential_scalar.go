package nascodec

import "google.golang.org/protobuf/reflect/protoreflect"

// sequentialScalarFieldOctets returns an explicitly declared fixed width for a
// scalar whose absolute bit position is variable. Equal min/max value-octet
// bounds provide the wire width without guessing from the scalar's value range.
func sequentialScalarFieldOctets(f *Field) (int, bool) {
	if f == nil || f.Meta.ValueMinOctets == nil || f.Meta.ValueMaxOctets == nil ||
		*f.Meta.ValueMinOctets == 0 || *f.Meta.ValueMinOctets != *f.Meta.ValueMaxOctets {
		return 0, false
	}
	switch f.Desc.Kind() {
	case protoreflect.BoolKind, protoreflect.EnumKind,
		protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
		protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind,
		protoreflect.Uint32Kind, protoreflect.Fixed32Kind, protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
	default:
		return 0, false
	}
	width := int(*f.Meta.ValueMinOctets)
	return width, width <= 8
}
