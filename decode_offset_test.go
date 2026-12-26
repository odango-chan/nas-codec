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
	if detail.Offset != 8 {
		t.Fatalf("decode error offset = %d, want absolute NAS offset 8 (error: %v)", detail.Offset, err)
	}
}

// TestAddOffsetBasePreservesNoLocationSentinel protects errors that have no
// corresponding position in the original NAS wire input.
func TestAddOffsetBasePreservesNoLocationSentinel(t *testing.T) {
	err := &Error{Code: ErrUnsupportedRule, Offset: -1}
	got := addOffsetBase(err, 17)
	var detail *Error
	if !errors.As(got, &detail) {
		t.Fatalf("error %T is not *Error", got)
	}
	if detail.Offset != -1 {
		t.Fatalf("offset = %d, want -1", detail.Offset)
	}
}

func TestDecodeRepeatedElementErrorOffsetUsesAbsoluteNASCoordinates(t *testing.T) {
	schema := loadFixture(t)
	// The first AlphaItem is complete. The second has only its first octet,
	// so decoding item_level (12 bits) fails at the second element's start.
	wire := mustHex(t, "7e0601e1240402112345")
	_, err := schema.Decode(wire, DecodeOptions{})
	if err == nil {
		t.Fatal("decode unexpectedly succeeded")
	}
	var detail *Error
	if !errors.As(err, &detail) {
		t.Fatalf("decode error %T is not *Error", err)
	}
	if detail.Code != ErrTruncated {
		t.Fatalf("decode error code = %s, want %s", detail.Code, ErrTruncated)
	}
	if detail.Offset != 9 {
		t.Fatalf("decode error offset = %d, want absolute NAS offset 9 (error: %v)", detail.Offset, err)
	}
}

func TestDecodeNestedLayoutMessageErrorOffsetUsesAbsoluteNASCoordinates(t *testing.T) {
	schema := loadFixture(t)
	// count_ie declares two child items, while its nested child layout contains
	// only one. The failure occurs inside the nested message's repeated list.
	wire := mustHex(t, "7e0601e17703020111")
	_, err := schema.Decode(wire, DecodeOptions{})
	if err == nil {
		t.Fatal("decode unexpectedly succeeded")
	}
	var detail *Error
	if !errors.As(err, &detail) {
		t.Fatalf("decode error %T is not *Error", err)
	}
	if detail.Code != ErrTruncated {
		t.Fatalf("decode error code = %s, want %s (error: %v)", detail.Code, ErrTruncated, err)
	}
	if detail.Offset != 9 {
		t.Fatalf("decode error offset = %d, want absolute NAS offset 9 (error: %v)", detail.Offset, err)
	}
}
