package nascodec

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

func placementSegmentFixture(t *testing.T, messageName string) (*Schema, protoreflect.MessageDescriptor, []*Field) {
	t.Helper()
	schema := loadFixture(t)
	md, err := schema.resolveMessage(messageName)
	if err != nil {
		t.Fatal(err)
	}
	fields, err := schema.fieldPlan(md)
	if err != nil {
		t.Fatal(err)
	}
	return schema, md, fields
}

func placementSegmentField(t *testing.T, fields []*Field, name protoreflect.Name) *Field {
	t.Helper()
	for _, field := range fields {
		if field.Desc.Name() == name {
			return field
		}
	}
	t.Fatalf("field %q not found", name)
	return nil
}

func TestPlacementSegmentRoundTripSharedOctetFields(t *testing.T) {
	schema, md, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaInfoValue")
	level := placementSegmentField(t, fields, "level")
	threeBits := uint32(3)
	level.Meta.BitWidth = &threeBits
	segment, err := compilePlacementSegment(placementSegmentPlan{
		number: 1,
		fields: []*Field{
			placementSegmentField(t, fields, "mode"),
			placementSegmentField(t, fields, "flag"),
			level,
		},
	})
	if err != nil {
		t.Fatalf("compile Placement segment: %v", err)
	}
	if segment.octets != 1 {
		t.Fatalf("segment width = %d octets, want 1", segment.octets)
	}

	source := dynamicpb.NewMessage(md)
	source.Set(md.Fields().ByName("mode"), protoreflect.ValueOfUint32(10))
	source.Set(md.Fields().ByName("flag"), protoreflect.ValueOfBool(true))
	source.Set(md.Fields().ByName("level"), protoreflect.ValueOfUint32(2))
	ctx := &evalContext{schema: schema, context: map[string]bool{}}
	ctx.pushScope(source)
	wire, err := schema.encodePlacementSegment(segment, md, source, ctx)
	ctx.popScope()
	if err != nil {
		t.Fatalf("encode Placement segment: %v", err)
	}
	if !bytes.Equal(wire, []byte{0xaa}) {
		t.Fatalf("encoded segment = % X, want AA", wire)
	}

	decoded := dynamicpb.NewMessage(md)
	decodeCtx := &evalContext{schema: schema, context: map[string]bool{}}
	decodeCtx.pushScope(decoded)
	err = schema.decodePlacementSegment(segment, md, decoded, wire, decodeCtx)
	decodeCtx.popScope()
	if err != nil {
		t.Fatalf("decode Placement segment: %v", err)
	}
	if got := decoded.Get(md.Fields().ByName("mode")).Uint(); got != 10 {
		t.Fatalf("decoded mode = %d, want 10", got)
	}
	if got := decoded.Get(md.Fields().ByName("flag")).Bool(); !got {
		t.Fatalf("decoded flag = %v, want true", got)
	}
	if got := decoded.Get(md.Fields().ByName("level")).Uint(); got != 2 {
		t.Fatalf("decoded level = %d, want 2", got)
	}
}

func TestPlacementSegmentRoundTripFixedBytes(t *testing.T) {
	schema, md, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaBlobValue")
	payload := placementSegmentField(t, fields, "blob")
	octet, msb, width := uint32(1), uint32(8), uint32(16)
	payload.Meta.BitOctet = &octet
	payload.Meta.BitMSB = &msb
	payload.Meta.BitWidth = &width
	segment, err := compilePlacementSegment(placementSegmentPlan{number: 1, fields: []*Field{payload}})
	if err != nil {
		t.Fatalf("compile bytes Placement segment: %v", err)
	}

	source := dynamicpb.NewMessage(md)
	source.Set(payload.Desc, protoreflect.ValueOfBytes([]byte{0x12, 0x34}))
	ctx := &evalContext{schema: schema, context: map[string]bool{}}
	ctx.pushScope(source)
	wire, err := schema.encodePlacementSegment(segment, md, source, ctx)
	ctx.popScope()
	if err != nil {
		t.Fatalf("encode bytes Placement segment: %v", err)
	}
	if !bytes.Equal(wire, []byte{0x12, 0x34}) {
		t.Fatalf("encoded bytes segment = % X, want 12 34", wire)
	}

	decoded := dynamicpb.NewMessage(md)
	decodeCtx := &evalContext{schema: schema, context: map[string]bool{}}
	decodeCtx.pushScope(decoded)
	err = schema.decodePlacementSegment(segment, md, decoded, wire, decodeCtx)
	decodeCtx.popScope()
	if err != nil {
		t.Fatalf("decode bytes Placement segment: %v", err)
	}
	if got := decoded.Get(payload.Desc).Bytes(); !bytes.Equal(got, []byte{0x12, 0x34}) {
		t.Fatalf("decoded bytes = % X, want 12 34", got)
	}
}

func TestValueFieldsEncodeDecodePlacementAfterFieldAnchor(t *testing.T) {
	schema, md, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaInfoValue")
	payload := placementSegmentField(t, fields, "payload")
	octet, msb, width := uint32(1), uint32(8), uint32(8)
	payload.Meta.BitOctet = &octet
	payload.Meta.BitMSB = &msb
	payload.Meta.BitWidth = &width
	payload.Meta.VariablePosition = true
	payload.Meta.PlacementRuleID = "R-TEST-FIELD-ANCHOR"
	rule := &Rule{
		ID:   "R-TEST-FIELD-ANCHOR",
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
	payload.Placement = rule
	plan, err := schema.buildPlacementPlan(md, fields, rule)
	if err != nil {
		t.Fatalf("build Placement plan: %v", err)
	}
	schema.placementPlans = map[placementPlanKey]*placementPlan{
		{message: md.FullName(), ruleID: rule.ID}: plan,
	}

	source := dynamicpb.NewMessage(md)
	source.Set(md.Fields().ByName("mode"), protoreflect.ValueOfUint32(10))
	source.Set(md.Fields().ByName("flag"), protoreflect.ValueOfBool(true))
	source.Set(md.Fields().ByName("level"), protoreflect.ValueOfUint32(2))
	source.Set(payload.Desc, protoreflect.ValueOfUint32(0x42))
	ctx := &evalContext{schema: schema, context: map[string]bool{}}
	wire, err := schema.encodeValueFields(md, source, ctx)
	if err != nil {
		t.Fatalf("encode value with Placement trailer: %v", err)
	}
	if !bytes.Equal(wire, []byte{0xac, 0x42}) {
		t.Fatalf("encoded value = % X, want AC 42", wire)
	}

	decoded := dynamicpb.NewMessage(md)
	decodeCtx := &evalContext{schema: schema, context: map[string]bool{}}
	if err := schema.decodeValueFields(md, decoded, wire, decodeCtx); err != nil {
		t.Fatalf("decode value with Placement trailer: %v", err)
	}
	if got := decoded.Get(payload.Desc).Uint(); got != 0x42 {
		t.Fatalf("decoded Placement payload = 0x%X, want 0x42", got)
	}
	if got := decoded.Get(md.Fields().ByName("mode")).Uint(); got != 10 {
		t.Fatalf("decoded mode = %d, want 10", got)
	}
	if got := decoded.Get(md.Fields().ByName("flag")).Bool(); !got {
		t.Fatalf("decoded flag = %v, want true", got)
	}
	if got := decoded.Get(md.Fields().ByName("level")).Uint(); got != 2 {
		t.Fatalf("decoded level = %d, want 2", got)
	}
}

func TestValueFieldsEncodeDecodePlacementAfterOneofAnchor(t *testing.T) {
	schema, md, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaVariantValue")
	trailer := placementSegmentField(t, fields, "variant_length")
	octet, msb, width := uint32(1), uint32(8), uint32(8)
	trailer.Meta.BitOctet = &octet
	trailer.Meta.BitMSB = &msb
	trailer.Meta.BitWidth = &width
	trailer.Meta.VariablePosition = true
	trailer.Meta.PlacementRuleID = "R-TEST-ONEOF-ANCHOR"
	trailer.LengthDeriv = nil
	rule := &Rule{
		ID:   "R-TEST-ONEOF-ANCHOR",
		Kind: ruleKindPlacement,
		Placement: &PlacementRule{
			Kind:       placementKindTrailerAfterBlock,
			AfterBlock: "variant_payload",
			Segments: []PlacementSegment{{
				Segment: 1,
				Fields:  []FieldRef{{Message: string(md.FullName()), Field: "variant_length"}},
			}},
		},
	}
	trailer.Placement = rule
	plan, err := schema.buildPlacementPlan(md, fields, rule)
	if err != nil {
		t.Fatalf("build Placement plan: %v", err)
	}
	schema.placementPlans = map[placementPlanKey]*placementPlan{
		{message: md.FullName(), ruleID: rule.ID}: plan,
	}

	numberField := md.Fields().ByName("number_payload")
	numberMeta := placementSegmentField(t, fields, "number_payload")
	blobField := placementSegmentField(t, fields, "blob_payload")
	blobField.Meta.EncodingOrder = numberMeta.Meta.EncodingOrder

	source := dynamicpb.NewMessage(md)
	source.Set(md.Fields().ByName("variant_kind"), protoreflect.ValueOfUint32(1))
	source.Set(trailer.Desc, protoreflect.ValueOfUint32(0x33))
	numberPayload := source.Mutable(numberField).Message()
	numberPayload.Set(numberPayload.Descriptor().Fields().ByName("number"), protoreflect.ValueOfUint32(0x55))
	ctx := &evalContext{schema: schema, context: map[string]bool{}}
	wire, err := schema.encodeValueFields(md, source, ctx)
	if err != nil {
		t.Fatalf("encode value with oneof Placement trailer: %v", err)
	}
	if !bytes.Equal(wire, []byte{0x10, 0x55, 0x33}) {
		t.Fatalf("encoded oneof value = % X, want 10 55 33", wire)
	}

	decoded := dynamicpb.NewMessage(md)
	decodeCtx := &evalContext{schema: schema, context: map[string]bool{}}
	if err := schema.decodeValueFields(md, decoded, wire, decodeCtx); err != nil {
		t.Fatalf("decode value with oneof Placement trailer: %v", err)
	}
	if got := decoded.Get(trailer.Desc).Uint(); got != 0x33 {
		t.Fatalf("decoded Placement trailer = 0x%X, want 0x33", got)
	}
	selected := decoded.WhichOneof(md.Oneofs().ByName("variant_payload"))
	if selected == nil || selected.Name() != "number_payload" {
		t.Fatalf("decoded oneof member = %v, want number_payload", selected)
	}
}

func TestCompilePlacementSegmentRejectsCrossSegmentSharedOctet(t *testing.T) {
	_, _, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaInfoValue")
	mode := placementSegmentField(t, fields, "mode")
	_, err := compilePlacementSegment(placementSegmentPlan{
		number:                  2,
		sharesOctetWithPrevious: true,
		fields:                  []*Field{mode},
	})
	if err == nil {
		t.Fatal("cross-segment shared octet was silently treated as an independent segment")
	}
}

func TestCompilePlacementSegmentRejectsUndeclaredBitGaps(t *testing.T) {
	_, _, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaInfoValue")
	_, err := compilePlacementSegment(placementSegmentPlan{
		number: 1,
		fields: []*Field{
			placementSegmentField(t, fields, "mode"),
			placementSegmentField(t, fields, "flag"),
			placementSegmentField(t, fields, "level"),
		},
	})
	if err == nil {
		t.Fatal("Placement segment with undeclared spare bit was accepted")
	}
}

func TestCompilePlacementSegmentRejectsOverlappingFields(t *testing.T) {
	_, _, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaInfoValue")
	mode := placementSegmentField(t, fields, "mode")
	flag := placementSegmentField(t, fields, "flag")
	flag.Meta.BitOctet = mode.Meta.BitOctet
	flag.Meta.BitMSB = mode.Meta.BitMSB
	flag.Meta.BitWidth = mode.Meta.BitWidth
	if _, err := compilePlacementSegment(placementSegmentPlan{number: 1, fields: []*Field{mode, flag}}); err == nil {
		t.Fatal("overlapping Placement segment fields were accepted")
	}
}
