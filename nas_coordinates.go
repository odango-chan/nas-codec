package nascodec

// This file contains the NAS-specific coordinate adapter for bit fields.
//
// The NAS options contract declares a 1-based octet and a 1-based bit number
// where bit 1 is the least significant bit of the octet and bit 8 is the most
// significant bit. TS 24.007 clause 11.2.1.1 maps that coordinate to the
// zero-based, MSB-first offsets consumed by the package-private primitives in
// wire.go.
//
// Keep this mapping in the NAS implementation. It is not a generic protocol
// coordinate system and is not exported as a shared wire API.

func nasBitOffset(octet, msb int) int {
	return (octet-1)*8 + (8 - msb)
}

// readBits reads width bits from data at the NAS schema coordinates.
func readBits(data []byte, octet, msb, width int) (uint64, error) {
	if octet < 1 {
		return 0, newError(ErrInvalidDescriptor, "bit_octet must be >= 1, got %d", octet)
	}
	if msb < 1 || msb > 8 {
		return 0, newError(ErrInvalidDescriptor, "bit_msb must be in 1..8, got %d", msb)
	}
	if width < 0 {
		return 0, newError(ErrInvalidDescriptor, "negative bit width")
	}
	return readBitsAt(data, nasBitOffset(octet, msb), width)
}

// writeBits writes width bits of v into buf at the NAS schema coordinates.
// The buffer must already be large enough.
func writeBits(buf []byte, octet, msb, width int, v uint64) {
	if width == 0 {
		return
	}
	writeBitsAt(buf, nasBitOffset(octet, msb), width, v)
}

// ensureBits grows the buffer so that width bits at NAS schema coordinates fit.
func ensureBits(buf []byte, octet, msb, width int) []byte {
	if width == 0 {
		return buf
	}
	need := (nasBitOffset(octet, msb) + width + 7) / 8
	return ensureOctets(buf, need)
}
