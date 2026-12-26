package nascodec

import (
	"errors"
	"testing"

	"google.golang.org/protobuf/types/dynamicpb"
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
	// count_ie declares three child items, but its nested child length cannot
	// satisfy the declared parent count. The error must point to the nested length octet.
	wire := mustHex(t, "7e0601e1770403021122")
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
	if detail.Offset != 7 {
		t.Fatalf("decode error offset = %d, want absolute NAS offset 7 (error: %v)", detail.Offset, err)
	}
}

func TestDecodePlacementSegmentErrorOffsetUsesAbsoluteNASCoordinates(t *testing.T) {
	schema, md, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaInfoValue")
	payload := placementSegmentField(t, fields, "payload")
	octet, msb, width := uint32(1), uint32(8), uint32(16)
	payload.Meta.BitOctet = &octet
	payload.Meta.BitMSB = &msb
	payload.Meta.BitWidth = &width
	payload.Meta.Presence = presenceMandatory
	payload.Meta.VariablePosition = true
	payload.Meta.PlacementRuleID = "R-TEST-OFFSET-PLACEMENT"
	placement := &Rule{ID: "R-TEST-OFFSET-PLACEMENT", Kind: ruleKindPlacement, Placement: &PlacementRule{Kind: placementKindTrailerAfterBlock, AfterBlock: "mode", Segments: []PlacementSegment{{Segment: 1, Fields: []FieldRef{{Message: string(md.FullName()), Field: "payload"}}}}}}
	payload.Placement = placement
	plan, err := schema.buildPlacementPlan(md, fields, placement)
	if err != nil {
		t.Fatalf("build Placement plan: %v", err)
	}
	schema.placementPlans = map[placementPlanKey]*placementPlan{{message: md.FullName(), ruleID: placement.ID}: plan}
	msg := dynamicpb.NewMessage(md)
	dec := &valueDecoder{data: []byte{0xaa, 0xbb, 0xcc}, cursor: 2}
	ctx := &evalContext{schema: schema, context: map[string]bool{}}
	err = schema.decodePlacementAfterAnchor(md, "mode", "", msg, dec.data, dec, ctx)
	if !IsCode(err, ErrTruncated) {
		t.Fatalf("Placement decode error = %v, want ErrTruncated", err)
	}
	var detail *Error
	if !errors.As(err, &detail) {
		t.Fatalf("Placement decode error %T is not *Error", err)
	}
	if detail.Offset != 3 {
		t.Fatalf("Placement error offset = %d, want absolute offset 3 (error: %v)", detail.Offset, err)
	}
}

// TestSchemaDecodePlacementSegmentErrorOffsetUsesAbsoluteNASCoordinates
// verifies the complete public Decode path, including both the Placement
// segment slice base and the enclosing top-level IE value base.
func TestSchemaDecodePlacementSegmentErrorOffsetUsesAbsoluteNASCoordinates(t *testing.T) {
	schema, md, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaInfoValue")
	payload := placementSegmentField(t, fields, "payload")
	octet, msb, width := uint32(1), uint32(8), uint32(16)
	payload.Meta.BitOctet = &octet
	payload.Meta.BitMSB = &msb
	payload.Meta.BitWidth = &width
	payload.Meta.Presence = presenceMandatory
	payload.Meta.VariablePosition = true
	payload.Meta.PlacementRuleID = "R-TEST-OFFSET-PLACEMENT-E2E"

	placement := &Rule{
		ID:   "R-TEST-OFFSET-PLACEMENT-E2E",
		Kind: ruleKindPlacement,
		Placement: &PlacementRule{
			Kind:       placementKindTrailerAfterBlock,
			AfterBlock: "mode",
			Segments: []PlacementSegment{{
				Segment: 1,
				Fields:  []FieldRef{{Message: string(md.FullName()), Field: "payload"}},
			}},
		},
	}
	payload.Placement = placement
	plan, err := schema.buildPlacementPlan(md, fields, placement)
	if err != nil {
		t.Fatalf("build Placement plan: %v", err)
	}
	schema.placementPlans = map[placementPlanKey]*placementPlan{
		{message: md.FullName(), ruleID: placement.ID}: plan,
	}

	// Header occupies octets 0..3; IEI and length occupy 4..5.
	// The value starts at octet 6. Its first octet contains the anchor and
	// the second octet is too short for the two-octet Placement payload.
	wire := mustHex(t, "7e0601e12102acbb")
	_, err = schema.Decode(wire, DecodeOptions{})
	if !IsCode(err, ErrTruncated) {
		t.Fatalf("Decode error = %v (code %q), want TRUNCATED", err, CodeOf(err))
	}
	var detail *Error
	if !errors.As(err, &detail) {
		t.Fatalf("Decode error %T is not *Error", err)
	}
	if detail.Offset != 8 {
		t.Fatalf("Decode Placement error offset = %d, want absolute NAS offset 8 (error: %v)", detail.Offset, err)
	}
}

