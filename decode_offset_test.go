package nascodec

import (
	"errors"
	"testing"
)

// TestDecodeNestedIEErrorOffsetUsesAbsoluteNASCoordinates protects the public
// Error.Offset contract across the top-level IE value slice.
func TestDecodeNestedIEErrorOffsetUsesAbsoluteNASCoordinates(t *testing.T) {
	schema := loadFixture(t)
	wire := mustHex(t, "7e0601e12503300100")
	_, err := schema.Decode(wire, DecodeOptions{})
	if err == nil {
		t.Fatal("decode unexpectedly succeeded")
	}
	var detail *Error
	if !errors.As(err, &detail) {
		t.Fatalf("decode error %T is not *Error", err)
	}
	if detail.Code != ErrOneofSelection {
		t.Fatalf("decode error code = %s, want %s", detail.Code, ErrOneofSelection)
	}
	if detail.Offset != 6 {
		t.Fatalf("decode error offset = %d, want absolute NAS offset 6 (error: %v)", detail.Offset, err)
	}
}
