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

 
// sequentialBytesFieldOctets returns a fixed byte width when it is declared
// directly by the field metadata or by a delegated NAS boundary. A delegated
// value domain can still be transported losslessly when its NAS framing is
// fully known.
func sequentialBytesFieldOctets(f *Field) (int, bool) {
	if f == nil || f.Desc.Kind() != protoreflect.BytesKind {
		return 0, false
	}
	if f.Delegation != nil && f.Delegation.Delegated != nil {
		delegated := f.Delegation.Delegated
		if delegated.BoundaryKnown && delegated.Boundary == delegationBoundaryFixedOctets && delegated.FixedOctets > 0 {
			return int(delegated.FixedOctets), true
		}
	}
	if f.Meta.ValueMinOctets == nil || f.Meta.ValueMaxOctets == nil ||
		*f.Meta.ValueMinOctets == 0 || *f.Meta.ValueMinOctets != *f.Meta.ValueMaxOctets {
		return 0, false
	}
	return int(*f.Meta.ValueMinOctets), true
}
