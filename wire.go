package nascodec

// This file contains package-private bit and octet primitives used by the NAS
// codec. They do not define NAS field coordinates or message/IE framing.
// TS 24.007 coordinate conversion is kept in nas_coordinates.go. These helpers
// remain internal to this package: no cross-protocol public wire API is implied.

func bitCapacity(octets int) int { return octets * 8 }

// readBitsAt reads width bits after a 0-based bit offset counted from the most
// significant bit of the first octet. It is the coordinate-independent form of
// readBits used by the fixed header layout, where a field's start can be
// derived rather than declared.
func readBitsAt(data []byte, start, width int) (uint64, error) {
	if start < 0 {
		return 0, newError(ErrInvalidDescriptor, "negative bit offset")
	}
	if width < 0 {
		return 0, newError(ErrInvalidDescriptor, "negative bit width")
	}
	if width == 0 {
		return 0, nil
	}
	if start+width > bitCapacity(len(data)) {
		return 0, &Error{Code: ErrTruncated, Offset: start / 8,
			Message: "bit field exceeds the available value octets"}
	}
	var v uint64
	for k := 0; k < width; k++ {
		i := start + k
		octetIndex := i / 8
		bitFromMSB := i % 8
		if data[octetIndex]&(1<<uint(7-bitFromMSB)) != 0 {
			v |= 1 << uint(width-1-k)
		}
	}
	return v, nil
}

// writeBitsAt writes width bits of v into buf at a 0-based bit offset counted
// from the most significant bit of the first octet. The buffer must already be
// large enough.
func writeBitsAt(buf []byte, start, width int, v uint64) {
	if width == 0 {
		return
	}
	for k := 0; k < width; k++ {
		i := start + k
		octetIndex := i / 8
		bitFromMSB := i % 8
		mask := byte(1 << uint(7-bitFromMSB))
		if v&(1<<uint(width-1-k)) != 0 {
			buf[octetIndex] |= mask
		} else {
			buf[octetIndex] &^= mask
		}
	}
}

func ensureOctets(buf []byte, n int) []byte {
	if len(buf) >= n {
		return buf
	}
	grown := make([]byte, n)
	copy(grown, buf)
	return grown
}

// wireReader is a bounded octet reader with position-aware errors.
type wireReader struct {
	data []byte
	pos  int
}

func newWireReader(data []byte) *wireReader { return &wireReader{data: data} }

func (r *wireReader) posOr0() int { return r.pos }

func (r *wireReader) remaining() int { return len(r.data) - r.pos }

func (r *wireReader) readOctet() (byte, error) {
	if r.pos >= len(r.data) {
		return 0, &Error{Code: ErrTruncated, Offset: r.pos, Message: "expected one octet, input ended"}
	}
	b := r.data[r.pos]
	r.pos++
	return b, nil
}

func (r *wireReader) readUint(octets int) (uint64, error) {
	if octets <= 0 || octets > 8 {
		return 0, newError(ErrInvalidDescriptor, "unsupported integer width %d", octets)
	}
	if r.remaining() < octets {
		return 0, &Error{Code: ErrTruncated, Offset: r.pos, Message: "length indicator/value exceeds input"}
	}
	var v uint64
	for i := 0; i < octets; i++ {
		v = (v << 8) | uint64(r.data[r.pos+i])
	}
	r.pos += octets
	return v, nil
}

func (r *wireReader) readBytes(n int) ([]byte, error) {
	if n < 0 {
		return nil, newError(ErrInvalidLength, "negative octet count")
	}
	if r.remaining() < n {
		return nil, &Error{Code: ErrTruncated, Offset: r.pos, Message: "declared length exceeds the available input"}
	}
	out := make([]byte, n)
	copy(out, r.data[r.pos:r.pos+n])
	r.pos += n
	return out, nil
}

// writeUint appends the big-endian integer in octets bytes.
func writeUint(buf []byte, v uint64, octets int) []byte {
	for i := octets - 1; i >= 0; i-- {
		buf = append(buf, byte(v>>uint(i*8)))
	}
	return buf
}
