package nascodec

import (
	"bytes"
	"os"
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
	segment, err := schema.compilePlacementSegment(placementSegmentPlan{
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
	_, err = schema.decodePlacementSegment(segment, md, decoded, wire, decodeCtx)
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
	payload.Delegation = nil
	segment, err := schema.compilePlacementSegment(placementSegmentPlan{number: 1, fields: []*Field{payload}})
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
	_, err = schema.decodePlacementSegment(segment, md, decoded, wire, decodeCtx)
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

func TestElementLayoutEncodeDecodePlacementAfterFieldAnchor(t *testing.T) {
	schema, md, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaInfoValue")
	payload := placementSegmentField(t, fields, "payload")
	octet, msb, width := uint32(1), uint32(8), uint32(8)
	payload.Meta.BitOctet = &octet
	payload.Meta.BitMSB = &msb
	payload.Meta.BitWidth = &width
	payload.Meta.VariablePosition = true
	payload.Meta.PlacementRuleID = "R-TEST-LAYOUT-PLACEMENT"
	payload.Meta.Presence = presenceMandatory
	placement := &Rule{
		ID:   "R-TEST-LAYOUT-PLACEMENT",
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
	layout := &Rule{
		ID:        "R-TEST-LAYOUT",
		Kind:      ruleKindElementLayout,
		Readiness: readinessExecutable,
		ElementLayout: &ElementLayoutRule{
			ElementMessage: string(md.FullName()),
			Steps: []LayoutStep{
				{Kind: layoutStepField, Field: "mode"},
				{Kind: layoutStepField, Field: "flag"},
				{Kind: layoutStepField, Field: "level"},
				{Kind: layoutStepEnd},
			},
		},
	}
	schema.rules[layout.ID] = layout

	source := dynamicpb.NewMessage(md)
	source.Set(md.Fields().ByName("mode"), protoreflect.ValueOfUint32(10))
	source.Set(md.Fields().ByName("flag"), protoreflect.ValueOfBool(true))
	source.Set(md.Fields().ByName("level"), protoreflect.ValueOfUint32(2))
	source.Set(payload.Desc, protoreflect.ValueOfUint32(0x42))
	ctx := &evalContext{schema: schema, context: map[string]bool{}}
	wire, err := schema.encodeLayout(layout, md, source, ctx)
	if err != nil {
		t.Fatalf("encode Element Layout with Placement trailer: %v", err)
	}
	if !bytes.Equal(wire, []byte{0xac, 0x42}) {
		t.Fatalf("encoded Element Layout = % X, want AC 42", wire)
	}

	decoded := dynamicpb.NewMessage(md)
	decodeCtx := &evalContext{schema: schema, context: map[string]bool{}}
	consumed, err := schema.decodeLayout(layout, md, decoded, wire, decodeCtx)
	if err != nil {
		t.Fatalf("decode Element Layout with Placement trailer: %v", err)
	}
	if consumed != 2 {
		t.Fatalf("decoded Element Layout consumed %d octets, want 2", consumed)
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

func TestElementLayoutRejectsMissingPlacementAnchor(t *testing.T) {
	schema, md, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaInfoValue")
	payload := placementSegmentField(t, fields, "payload")
	octet, msb, width := uint32(1), uint32(8), uint32(8)
	payload.Meta.BitOctet = &octet
	payload.Meta.BitMSB = &msb
	payload.Meta.BitWidth = &width
	payload.Meta.VariablePosition = true
	payload.Meta.PlacementRuleID = "R-TEST-MISSING-LAYOUT-ANCHOR"
	placement := &Rule{
		ID:   "R-TEST-MISSING-LAYOUT-ANCHOR",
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
	err = schema.validatePlacementLayoutAnchors(md, []LayoutStep{
		{Kind: layoutStepField, Field: "flag"},
		{Kind: layoutStepEnd},
	})
	if err == nil {
		t.Fatal("Element Layout without the declared Placement anchor was accepted")
	}
	err = schema.validatePlacementLayoutAnchors(md, []LayoutStep{
		{Kind: layoutStepLengthField, Field: "mode"},
		{Kind: layoutStepEnd},
	})
	if err == nil {
		t.Fatal("a length-prefix step was incorrectly accepted as a completed Placement anchor")
	}

	err = schema.validatePlacementLayoutAnchors(md, []LayoutStep{
		{Kind: layoutStepLengthField, Field: "mode"},
		{Kind: layoutStepEnd},
	})
	if err == nil {
		t.Fatal("a length-prefix step was incorrectly accepted as a completed Placement block anchor")
	}
}

func TestPlacementNamedLengthSpansSequentialSegments(t *testing.T) {
	schema, md, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaInfoValue")
	lengthField := placementSegmentField(t, fields, "level")
	payload := placementSegmentField(t, fields, "payload")
	lengthOctet, msb, width := uint32(1), uint32(8), uint32(8)
	lengthField.Meta.BitOctet = &lengthOctet
	lengthField.Meta.BitMSB = &msb
	lengthField.Meta.BitWidth = &width
	lengthField.Meta.LengthIndicator = 1
	lengthField.Meta.Presence = presenceMandatory
	lengthField.Meta.VariablePosition = true
	lengthField.Meta.PlacementRuleID = "R-TEST-CROSS-SEGMENT-LENGTH"
	payloadOctet := uint32(1)
	payload.Meta.BitOctet = &payloadOctet
	payload.Meta.BitMSB = &msb
	payload.Meta.BitWidth = &width
	payload.Meta.Presence = presenceMandatory
	payload.Meta.VariablePosition = true
	payload.Meta.PlacementRuleID = "R-TEST-CROSS-SEGMENT-LENGTH"

	lengthRule := &Rule{
		ID:   "R-TEST-CROSS-SEGMENT-LENGTH-DERIVATION",
		Kind: ruleKindLengthDerivation,
		LengthDeriv: &LengthDerivationRule{
			LengthField:    FieldRef{Message: string(md.FullName()), Field: "level"},
			DefaultMeasure: lengthMeasureNamedFieldOctets,
			MeasuredField:  &FieldRef{Message: string(md.FullName()), Field: "payload"},
		},
	}
	schema.rules[lengthRule.ID] = lengthRule
	lengthField.LengthDeriv = lengthRule
	rule := &Rule{
		ID:   "R-TEST-CROSS-SEGMENT-LENGTH",
		Kind: ruleKindPlacement,
		Placement: &PlacementRule{
			Kind:       placementKindTrailerAfterBlock,
			AfterBlock: "mode",
			Segments: []PlacementSegment{
				{Segment: 1, Fields: []FieldRef{{Message: string(md.FullName()), Field: "level"}}},
				{Segment: 2, Fields: []FieldRef{{Message: string(md.FullName()), Field: "payload"}}},
			},
		},
	}
	lengthField.Placement = rule
	payload.Placement = rule
	plan, err := schema.buildPlacementPlan(md, fields, rule)
	if err != nil {
		t.Fatalf("build cross-segment named-length Placement plan: %v", err)
	}
	schema.placementPlans = map[placementPlanKey]*placementPlan{
		{message: md.FullName(), ruleID: rule.ID}: plan,
	}
	if !plan.segments[1].namedLengthTargets[protoreflect.Name("payload")] {
		t.Fatal("later Placement segment did not inherit the earlier named-length dependency")
	}
	layout := &Rule{
		ID:        "R-TEST-CROSS-SEGMENT-PARENT-LAYOUT",
		Kind:      ruleKindElementLayout,
		Readiness: readinessExecutable,
		ElementLayout: &ElementLayoutRule{
			ElementMessage: string(md.FullName()),
			Steps: []LayoutStep{
				{Kind: layoutStepField, Field: "mode"},
				{Kind: layoutStepEnd},
			},
		},
	}
	schema.rules[layout.ID] = layout
	source := dynamicpb.NewMessage(md)
	source.Set(md.Fields().ByName("mode"), protoreflect.ValueOfUint32(10))
	source.Set(lengthField.Desc, protoreflect.ValueOfUint32(0))
	source.Set(payload.Desc, protoreflect.ValueOfUint32(0x42))
	ctx := &evalContext{schema: schema, context: map[string]bool{}}
	wire, err := schema.encodeLayout(layout, md, source, ctx)
	if err != nil {
		t.Fatalf("encode cross-segment named-length Placement: %v", err)
	}
	if !bytes.Equal(wire, []byte{0xa0, 0x01, 0x42}) {
		t.Fatalf("encoded cross-segment Placement = % X, want A0 01 42", wire)
	}
	decoded := dynamicpb.NewMessage(md)
	consumed, err := schema.decodeLayout(layout, md, decoded, wire, ctx)
	if err != nil {
		t.Fatalf("decode cross-segment named-length Placement: %v", err)
	}
	if consumed != 3 {
		t.Fatalf("decoded cross-segment Placement consumed %d octets, want 3", consumed)
	}
	if got := decoded.Get(lengthField.Desc).Uint(); got != 1 {
		t.Fatalf("decoded named length = %d, want 1", got)
	}
	if got := decoded.Get(payload.Desc).Uint(); got != 0x42 {
		t.Fatalf("decoded named-length payload = 0x%X, want 0x42", got)
	}
}

func TestPlacementSequentialSegmentRejectsUnframedBytesSymmetrically(t *testing.T) {
	schema, md, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaForwardValue")
	payload := placementSegmentField(t, fields, "payload")
	source := dynamicpb.NewMessage(md)
	source.Set(payload.Desc, protoreflect.ValueOfBytes([]byte{0x12, 0x34}))
	ctx := &evalContext{schema: schema, context: map[string]bool{}}
	steps := []LayoutStep{
		{Kind: layoutStepField, Field: "payload"},
		{Kind: layoutStepEnd},
	}
	enc := &layoutEncoder{}
	if _, err := schema.encodeLayoutStepsMode(steps, md, source, enc, ctx, false, true); err == nil {
		t.Fatal("encoder accepted an unframed bytes field before the parent boundary")
	}

	decoded := dynamicpb.NewMessage(md)
	dec := &layoutDecoder{data: []byte{0x12, 0x34}, limit: 2, pendingOneofDiscriminators: map[string]uint64{}}
	if err := schema.decodeLayoutStepsMode(steps, md, decoded, dec, ctx, false, true); err == nil {
		t.Fatal("decoder accepted an unframed bytes field before the parent boundary")
	}
}

func TestPlacementSequentialSegmentRoundTripCountedRepeatedField(t *testing.T) {
	schema, md, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaItemsValue")
	items := placementSegmentField(t, fields, "items")
	items.Meta.Presence = presenceMandatory
	items.Meta.VariablePosition = true
	items.Meta.PlacementRuleID = "R-TEST-SEQUENTIAL-PLACEMENT"
	rule := &Rule{
		ID:   "R-TEST-SEQUENTIAL-PLACEMENT",
		Kind: ruleKindPlacement,
		Placement: &PlacementRule{
			Kind:       placementKindTrailerAfterBlock,
			AfterBlock: "count",
			Segments: []PlacementSegment{{
				Segment: 1,
				Fields:  []FieldRef{{Message: string(md.FullName()), Field: "items"}},
			}},
		},
	}
	items.Placement = rule
	plan, err := schema.buildPlacementPlan(md, fields, rule)
	if err != nil {
		t.Fatalf("build sequential Placement plan: %v", err)
	}
	schema.placementPlans = map[placementPlanKey]*placementPlan{
		{message: md.FullName(), ruleID: rule.ID}: plan,
	}
	wirePlan, err := schema.compilePlacementSegment(plan.segments[0])
	if err != nil {
		t.Fatalf("compile repeated Placement segment: %v", err)
	}
	if wirePlan.fixed || len(wirePlan.steps) != 2 || wirePlan.steps[0].Kind != layoutStepRepeatedElement {
		t.Fatalf("repeated Placement segment did not compile to a sequential repeated-element layout: %+v", wirePlan)
	}
	layout := &Rule{
		ID:        "R-TEST-SEQUENTIAL-PARENT-LAYOUT",
		Kind:      ruleKindElementLayout,
		Readiness: readinessExecutable,
		ElementLayout: &ElementLayoutRule{
			ElementMessage: string(md.FullName()),
			Steps: []LayoutStep{
				{Kind: layoutStepField, Field: "count"},
				{Kind: layoutStepEnd},
			},
		},
	}
	schema.rules[layout.ID] = layout

	countField := md.Fields().ByName("count")
	itemsField := md.Fields().ByName("items")
	source := dynamicpb.NewMessage(md)
	source.Set(countField, protoreflect.ValueOfUint32(1))
	item := dynamicpb.NewMessage(itemsField.Message())
	item.Set(itemsField.Message().Fields().ByName("item_type"), protoreflect.ValueOfUint32(1))
	item.Set(itemsField.Message().Fields().ByName("item_level"), protoreflect.ValueOfUint32(0x123))
	source.Mutable(itemsField).List().Append(protoreflect.ValueOfMessage(item))
	ctx := &evalContext{schema: schema, context: map[string]bool{}}
	wire, err := schema.encodeLayout(layout, md, source, ctx)
	if err != nil {
		t.Fatalf("encode sequential Placement layout: %v", err)
	}
	if !bytes.Equal(wire, []byte{0x01, 0x11, 0x23}) {
		t.Fatalf("encoded sequential Placement layout = % X, want 01 11 23", wire)
	}

	decoded := dynamicpb.NewMessage(md)
	consumed, err := schema.decodeLayout(layout, md, decoded, wire, ctx)
	if err != nil {
		t.Fatalf("decode sequential Placement layout: %v", err)
	}
	if consumed != 3 {
		t.Fatalf("decoded sequential Placement layout consumed %d octets, want 3", consumed)
	}
	if got := decoded.Get(countField).Uint(); got != 1 {
		t.Fatalf("decoded count = %d, want 1", got)
	}
	got := decoded.Get(itemsField).List()
	if got.Len() != 1 {
		t.Fatalf("decoded repeated Placement items = %d, want 1", got.Len())
	}
	if value := got.Get(0).Message().Get(itemsField.Message().Fields().ByName("item_level")).Uint(); value != 0x123 {
		t.Fatalf("decoded repeated Placement item_level = 0x%X, want 0x123", value)
	}
}

func TestPlacementOneofAnchorThroughSelectedFieldStep(t *testing.T) {
	schema, md, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaVariantValue")
	trailer := placementSegmentField(t, fields, "variant_length")
	octet, msb, width := uint32(1), uint32(8), uint32(8)
	trailer.Meta.BitOctet = &octet
	trailer.Meta.BitMSB = &msb
	trailer.Meta.BitWidth = &width
	trailer.Meta.Presence = presenceMandatory
	trailer.Meta.VariablePosition = true
	trailer.Meta.PlacementRuleID = "R-TEST-ONEOF-PLACEMENT"
	trailer.LengthDeriv = nil
	trailer.Meta.LengthDerivationRuleID = ""
	rule := &Rule{
		ID:   "R-TEST-ONEOF-PLACEMENT",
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
	layoutSteps := []LayoutStep{{Kind: layoutStepField, Field: "number_payload"}, {Kind: layoutStepEnd}}
	if !layoutStepsContainPlacementAnchor(md, layoutSteps, plan) {
		t.Fatal("layout field step for a selected oneof member was not recognized as the Placement anchor")
	}

	oneof := md.Oneofs().ByName("variant_payload")
	numberField := md.Fields().ByName("number_payload")
	selected := dynamicpb.NewMessage(md)
	selected.Set(numberField, protoreflect.ValueOfMessage(dynamicpb.NewMessage(numberField.Message())))
	selected.Set(trailer.Desc, protoreflect.ValueOfUint32(0x42))
	ctx := &evalContext{schema: schema, context: map[string]bool{}}
	enc := &layoutEncoder{}
	if err := schema.encodePlacementAfterAnchor(md, "number_payload", "", selected, ctx, enc); err != nil {
		t.Fatalf("encode Placement after selected oneof member: %v", err)
	}
	if !bytes.Equal(enc.data, []byte{0x42}) {
		t.Fatalf("encoded oneof Placement trailer = % X, want 42", enc.data)
	}

	unselected := dynamicpb.NewMessage(md)
	unselectedEnc := &layoutEncoder{}
	if err := schema.encodePlacementAfterAnchor(md, "number_payload", "", unselected, ctx, unselectedEnc); err != nil {
		t.Fatalf("encode Placement after unselected oneof member: %v", err)
	}
	if len(unselectedEnc.data) != 0 {
		t.Fatalf("unselected oneof branch emitted Placement bytes % X", unselectedEnc.data)
	}

	decoded := dynamicpb.NewMessage(md)
	decoded.Set(numberField, protoreflect.ValueOfMessage(dynamicpb.NewMessage(numberField.Message())))
	dec := &layoutDecoder{data: []byte{0x42}, limit: 1}
	if err := schema.decodePlacementAfterLayoutAnchor(md, "number_payload", "", decoded, dec, ctx); err != nil {
		t.Fatalf("decode Placement after selected oneof member: %v", err)
	}
	if got := decoded.Get(trailer.Desc).Uint(); got != 0x42 {
		t.Fatalf("decoded oneof Placement trailer = 0x%X, want 0x42", got)
	}
	if dec.cursor != 1 {
		t.Fatalf("decoded oneof Placement cursor = %d, want 1", dec.cursor)
	}
	_ = oneof
}

func TestContainerEndRepeatedElementRejectsFollowingPlacementBlock(t *testing.T) {
	schema, md, _ := placementSegmentFixture(t, "nascodec.test.v1.AlphaItemsValue")
	step := LayoutStep{
		Kind:                layoutStepRepeatedElement,
		Field:               "items",
		ElementLayoutRuleID: "R-ALPHA-ITEM-LAYOUT",
		Termination:         layoutTerminationContainerEnd,
	}
	ctx := &evalContext{schema: schema, context: map[string]bool{}}

	encoded := dynamicpb.NewMessage(md)
	itemsField := md.Fields().ByName("items")
	item := dynamicpb.NewMessage(itemsField.Message())
	item.Set(itemsField.Message().Fields().ByName("item_type"), protoreflect.ValueOfUint32(1))
	item.Set(itemsField.Message().Fields().ByName("item_level"), protoreflect.ValueOfUint32(0x123))
	encoded.Mutable(itemsField).List().Append(protoreflect.ValueOfMessage(item))
	if err := schema.encodeRepeatedElement(step, md, encoded, &layoutEncoder{}, ctx, false); err == nil {
		t.Fatal("encoder allowed a container-end list before a following Placement block")
	}

	decoded := dynamicpb.NewMessage(md)
	dec := &layoutDecoder{data: []byte{0x11, 0x22}, limit: 2}
	if err := schema.decodeRepeatedElement(step, md, decoded, dec, ctx, false); err == nil {
		t.Fatal("decoder allowed a container-end list to consume a following Placement block")
	}
}

func TestCompilePlacementSegmentRejectsOptionalFieldWithoutCondition(t *testing.T) {
	schema, _, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaInfoValue")
	payload := placementSegmentField(t, fields, "payload")
	octet, msb, width := uint32(1), uint32(8), uint32(8)
	payload.Meta.BitOctet = &octet
	payload.Meta.BitMSB = &msb
	payload.Meta.BitWidth = &width
	payload.Meta.Presence = presenceOptional
	payload.Condition = nil
	if _, err := schema.compilePlacementSegment(placementSegmentPlan{number: 1, fields: []*Field{payload}}); err == nil {
		t.Fatal("optional Placement field without a machine-readable presence condition was accepted")
	} else if !IsCode(err, ErrUnsupportedRule) {
		t.Fatalf("optional Placement field error = %v, want UNSUPPORTED_RULE", err)
	}
}

func TestPlacementQoSRuleMinimalReproduction(t *testing.T) {
	path := os.Getenv("NAS_PLACEMENT_DESCRIPTOR")
	if path == "" {
		t.Skip("NAS_PLACEMENT_DESCRIPTOR is not set")
	}
	t.Setenv("NAS_CODEC_FULL_DESCRIPTOR", path)
	t.Setenv("CA_NAS_DESCRIPTOR", path)
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; formal QoS schema is external")
	}
	var plan *placementPlan
	for _, candidate := range schema.placementPlans {
		if candidate.rule.ID == "R-QOSRULE-TRAILER-OCTETS" {
			plan = candidate
			break
		}
	}
	if plan == nil {
		t.Fatal("formal QoS Rule Placement plan is missing")
	}
	if plan.anchorOneof == nil || string(plan.anchorOneof.Name()) != "packet_filter_list" {
		t.Fatalf("QoS Placement anchor = %v, want oneof packet_filter_list", plan.anchorOneof)
	}
	if len(plan.segments) != 2 {
		t.Fatalf("QoS Placement segment count = %d, want 2", len(plan.segments))
	}

	precedence := plan.segments[0].fields[0]
	if precedence.Meta.ConditionRuleID != "R-QOSRULE-PRECEDENCE" ||
		precedence.Condition == nil || precedence.Condition.Condition == nil {
		t.Fatal("QoS precedence presence condition was not resolved from the structured Registry rule")
	}
	md := plan.message
	for _, field := range plan.segments[1].fields {
		if field.Meta.ConditionRuleID != "R-QOSRULE-QFI-OCTET" ||
			field.Condition == nil || field.Condition.Condition == nil {
			t.Fatalf("unresolved condition for %s", field.Desc.Name())
		}
	}
	deleted := dynamicpb.NewMessage(md)
	deleted.Set(md.Fields().ByName("rule_operation_code"), protoreflect.ValueOfEnum(2))
	ctx := &evalContext{schema: schema, context: map[string]bool{}}
	ctx.pushScope(deleted)
	for _, segment := range plan.segments {
		if present, err := schema.placementSegmentPresentForEncode(segment, md, deleted, ctx); err != nil || present {
			t.Fatalf("delete encode segment %d present=%v err=%v", segment.number, present, err)
		}
		if present, err := schema.placementSegmentPresentForDecode(segment, md, deleted, ctx); err != nil || present {
			t.Fatalf("delete decode segment %d present=%v err=%v", segment.number, present, err)
		}
	}
	ctx.popScope()
	for _, tc := range []struct {
		priority uint32
		seg      bool
		qfi      uint32
		want     byte
	}{{0, false, 1, 0x01}, {255, true, 63, 0x7f}, {42, true, 9, 0x49}} {
		source, dest := dynamicpb.NewMessage(md), dynamicpb.NewMessage(md)
		op := md.Fields().ByName("rule_operation_code")
		source.Set(op, protoreflect.ValueOfEnum(1))
		dest.Set(op, protoreflect.ValueOfEnum(1))
		source.Set(precedence.Desc, protoreflect.ValueOfUint32(tc.priority))
		source.Set(md.Fields().ByName("segregation"), protoreflect.ValueOfBool(tc.seg))
		source.Set(md.Fields().ByName("qos_flow_identifier"), protoreflect.ValueOfUint32(tc.qfi))
		enc := &evalContext{schema: schema, context: map[string]bool{}}
		dec := &evalContext{schema: schema, context: map[string]bool{}}
		enc.pushScope(source)
		dec.pushScope(dest)
		for i, segment := range plan.segments {
			wp, err := schema.compilePlacementSegment(segment)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := schema.decodePlacementSegment(wp, md, dest, nil, dec); !IsCode(err, ErrTruncated) {
				t.Fatalf("segment %d missing octet: %v", i+1, err)
			}
			want := []byte{byte(tc.priority), tc.want}[i]
			got, err := schema.encodePlacementSegment(wp, md, source, enc)
			if err != nil || !bytes.Equal(got, []byte{want}) {
				t.Fatalf("segment %d encoded %x, want %02x: %v", i+1, got, want, err)
			}
			n, err := schema.decodePlacementSegment(wp, md, dest, got, dec)
			if err != nil || n != 1 {
				t.Fatalf("segment %d consumed %d: %v", i+1, n, err)
			}
			for _, field := range segment.fields {
				if dest.Get(field.Desc).Interface() != source.Get(field.Desc).Interface() ||
					(field.Desc.HasPresence() && !dest.Has(field.Desc)) {
					t.Fatalf("segment %d did not preserve %s", i+1, field.Desc.Name())
				}
			}
		}
		dec.popScope()
		enc.popScope()
	}
}

func TestPlacementQoSRuleElementLayoutRoundTrip(t *testing.T) {
	path := os.Getenv("NAS_PLACEMENT_DESCRIPTOR")
	if path == "" {
		t.Skip("NAS_PLACEMENT_DESCRIPTOR is not set")
	}
	t.Setenv("NAS_CODEC_FULL_DESCRIPTOR", path)
	t.Setenv("CA_NAS_DESCRIPTOR", path)
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; formal QoS schema is external")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.QosRule")
	if err != nil {
		t.Fatal(err)
	}
	layout := schema.rules["R-QOSRULE-LAYOUT"]
	if layout == nil {
		t.Fatal("formal QoS Rule Element Layout is missing")
	}

	source := dynamicpb.NewMessage(md)
	setUint := func(name string, value uint32) {
		t.Helper()
		field := md.Fields().ByName(protoreflect.Name(name))
		if field == nil {
			t.Fatalf("QoS Rule field %q is missing", name)
		}
		source.Set(field, protoreflect.ValueOfUint32(value))
	}
	setUint("qos_rule_identifier", 1)
	source.Set(md.Fields().ByName("rule_operation_code"), protoreflect.ValueOfEnum(1))
	source.Set(md.Fields().ByName("qos_rule_precedence"), protoreflect.ValueOfUint32(42))
	source.Set(md.Fields().ByName("segregation"), protoreflect.ValueOfBool(true))
	source.Set(md.Fields().ByName("qos_flow_identifier"), protoreflect.ValueOfUint32(9))

	packetFiltersField := md.Fields().ByName("packet_filters")
	packetFilterList := dynamicpb.NewMessage(packetFiltersField.Message())
	packetFilters := packetFilterList.Descriptor().Fields().ByName("packet_filters")
	packetFilter := dynamicpb.NewMessage(packetFilters.Message())
	packetFilter.Set(packetFilter.Descriptor().Fields().ByName("direction"), protoreflect.ValueOfEnum(1))
	packetFilter.Set(packetFilter.Descriptor().Fields().ByName("identifier"), protoreflect.ValueOfUint32(0))
	componentsField := packetFilter.Descriptor().Fields().ByName("components")
	component := dynamicpb.NewMessage(componentsField.Message())
	matchAll := component.Descriptor().Fields().ByName("match_all")
	component.Set(matchAll, protoreflect.ValueOfMessage(dynamicpb.NewMessage(matchAll.Message())))
	packetFilter.Mutable(componentsField).List().Append(protoreflect.ValueOfMessage(component))
	packetFilterList.Mutable(packetFilters).List().Append(protoreflect.ValueOfMessage(packetFilter))
	source.Set(packetFiltersField, protoreflect.ValueOfMessage(packetFilterList))

	ctx := &evalContext{schema: schema, context: map[string]bool{}}
	wire, err := schema.encodeLayout(layout, md, source, ctx)
	if err != nil {
		t.Fatalf("encode complete QoS Rule: %v", err)
	}
	want := []byte{0x01, 0x00, 0x06, 0x21, 0x10, 0x01, 0x01, 0x2a, 0x49}
	if !bytes.Equal(wire, want) {
		t.Fatalf("encoded QoS Rule = % X, want % X", wire, want)
	}

	decoded := dynamicpb.NewMessage(md)
	consumed, err := schema.decodeLayout(layout, md, decoded, wire, ctx)
	if err != nil {
		t.Fatalf("decode complete QoS Rule: %v", err)
	}
	if consumed != len(wire) {
		t.Fatalf("decoded QoS Rule consumed %d octets, want %d", consumed, len(wire))
	}
	if got := decoded.Get(md.Fields().ByName("qos_rule_precedence")).Uint(); got != 42 {
		t.Fatalf("decoded QoS precedence = %d, want 42", got)
	}
	if got := decoded.Get(md.Fields().ByName("qos_flow_identifier")).Uint(); got != 9 {
		t.Fatalf("decoded QoS flow identifier = %d, want 9", got)
	}
	decodedList := decoded.Get(packetFiltersField).Message().Get(packetFilters).List()
	if decodedList.Len() != 1 {
		t.Fatalf("decoded packet filter count = %d, want 1", decodedList.Len())
	}
	decodedComponents := decodedList.Get(0).Message().Get(componentsField).List()
	if decodedComponents.Len() != 1 {
		t.Fatalf("decoded packet filter component count = %d, want 1", decodedComponents.Len())
	}
	if selected := decodedComponents.Get(0).Message().WhichOneof(component.Descriptor().Oneofs().ByName("component")); selected == nil || selected.Name() != "match_all" {
		t.Fatalf("decoded packet filter component variant = %v, want match_all", selected)
	}
	reencoded, err := schema.encodeLayout(layout, md, decoded, ctx)
	if err != nil {
		t.Fatalf("re-encode decoded QoS Rule: %v", err)
	}
	if !bytes.Equal(reencoded, wire) {
		t.Fatalf("re-encoded QoS Rule = % X, want % X", reencoded, wire)
	}
}

func TestPlacementQoSFullPDUUpstreamDerivedVector(t *testing.T) {
	path := os.Getenv("NAS_PLACEMENT_DESCRIPTOR")
	if path == "" {
		t.Skip("NAS_PLACEMENT_DESCRIPTOR is not set")
	}
	t.Setenv("NAS_CODEC_FULL_DESCRIPTOR", path)
	t.Setenv("CA_NAS_DESCRIPTOR", path)
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("formal Placement descriptor is external")
	}

	// Upstream-derived fixture from free5gc/nas@ff5ea67383b7b5841247aab712889890b4c67d55:
	// the "w/o optional IEs" case supplies the message header, QoS Rule and
	// Session AMBR; the mandatory PDU Address IE is taken from "Real packet 001".
	wire := mustHex(t, "2e0501c211000901000631310101ff09060600640600c82905010a3c0006")
	decoded, err := schema.Decode(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("decode full PDU Session Establishment Accept: %v", err)
	}
	if got := decoded.Message.ProtoReflect().Descriptor().FullName(); got != "ca.protocol.nas.v1.PduSessionEstablishmentAccept" {
		t.Fatalf("decoded message = %s, want PDU Session Establishment Accept", got)
	}

	message := decoded.Message.ProtoReflect()
	authorizedRulesField := message.Descriptor().Fields().ByName("authorized_qos_rules")
	if authorizedRulesField == nil || !message.Has(authorizedRulesField) {
		t.Fatal("decoded message has no Authorized QoS Rules IE")
	}
	authorizedRules := message.Get(authorizedRulesField).Message()
	rulesField := authorizedRules.Descriptor().Fields().ByName("qos_rules")
	if rulesField == nil {
		t.Fatal("Authorized QoS Rules wrapper has no rules field")
	}
	rules := authorizedRules.Get(rulesField).List()
	if rules.Len() != 1 {
		t.Fatalf("decoded QoS Rule count = %d, want 1", rules.Len())
	}
	for i, want := range []struct {
		id         uint64
		precedence uint64
		qfi        uint64
	}{{1, 255, 9}} {
		rule := rules.Get(i).Message()
		for name, expected := range map[string]uint64{
			"qos_rule_identifier": want.id,
			"qos_rule_precedence": want.precedence,
			"qos_flow_identifier": want.qfi,
		} {
			field := rule.Descriptor().Fields().ByName(protoreflect.Name(name))
			if field == nil {
				t.Fatalf("QoS Rule %d is missing field %s", i+1, name)
			}
			if got := rule.Get(field).Uint(); got != expected {
				t.Fatalf("QoS Rule %d field %s = %d, want %d", i+1, name, got, expected)
			}
		}
	}
	firstRule := rules.Get(0).Message()
	packetFiltersField := firstRule.Descriptor().Fields().ByName("packet_filters")
	if packetFiltersField == nil || !firstRule.Has(packetFiltersField) {
		t.Fatal("first QoS Rule has no packet-filter list")
	}
	packetFilters := firstRule.Get(packetFiltersField).Message()
	listField := packetFilters.Descriptor().Fields().ByName("packet_filters")
	if listField == nil || packetFilters.Get(listField).List().Len() != 1 {
		t.Fatal("first QoS Rule does not contain exactly one packet filter")
	}

	reencoded, err := schema.Encode(decoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("re-encode full PDU Session Establishment Accept: %v", err)
	}
	if !bytes.Equal(reencoded, wire) {
		t.Fatalf("full PDU Session Establishment Accept round trip differs: got % X, want % X", reencoded, wire)
	}
}

func TestPlacementQoSFullPDUEmptyPacketFilterList(t *testing.T) {
	path := os.Getenv("NAS_PLACEMENT_DESCRIPTOR")
	if path == "" {
		t.Skip("NAS_PLACEMENT_DESCRIPTOR is not set")
	}
	t.Setenv("NAS_CODEC_FULL_DESCRIPTOR", path)
	t.Setenv("CA_NAS_DESCRIPTOR", path)
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("formal Placement descriptor is external")
	}

	// Derived from free5gc/nas@ff5ea67383b7b5841247aab712889890b4c67d55,
	// TestPDUSessEstAcceptUnmarshalBinary / "Real packet 001". Keep both QoS
	// Rules (the second has zero packet filters) and the mandatory PDU Address,
	// while omitting unrelated optional IEs.
	wire := mustHex(t, "2e0a00c211000f01000631310101ff09020003201709060600640600c82905010a3c0006")
	decoded, err := schema.Decode(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("decode PDU Session Establishment Accept with empty packet-filter list: %v", err)
	}
	message := decoded.Message.ProtoReflect()
	authorizedRulesField := message.Descriptor().Fields().ByName("authorized_qos_rules")
	if authorizedRulesField == nil || !message.Has(authorizedRulesField) {
		t.Fatal("decoded message has no Authorized QoS Rules IE")
	}
	authorizedRules := message.Get(authorizedRulesField).Message()
	rulesField := authorizedRules.Descriptor().Fields().ByName("qos_rules")
	if rulesField == nil {
		t.Fatal("Authorized QoS Rules wrapper has no qos_rules field")
	}
	rules := authorizedRules.Get(rulesField).List()
	if rules.Len() != 2 {
		t.Fatalf("decoded QoS Rule count = %d, want 2", rules.Len())
	}
	secondRule := rules.Get(1).Message()
	for name, expected := range map[string]uint64{
		"qos_rule_identifier": 2,
		"qos_rule_precedence": 23,
		"qos_flow_identifier": 9,
	} {
		field := secondRule.Descriptor().Fields().ByName(protoreflect.Name(name))
		if field == nil {
			t.Fatalf("second QoS Rule is missing field %s", name)
		}
		if got := secondRule.Get(field).Uint(); got != expected {
			t.Fatalf("second QoS Rule field %s = %d, want %d", name, got, expected)
		}
	}
	reencoded, err := schema.Encode(decoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("re-encode PDU Session Establishment Accept with empty packet-filter list: %v", err)
	}
	if !bytes.Equal(reencoded, wire) {
		t.Fatalf("empty packet-filter list round trip differs: got % X, want % X", reencoded, wire)
	}
}

func TestPlacementFormalRegistryInventory(t *testing.T) {
	path := os.Getenv("NAS_PLACEMENT_DESCRIPTOR")
	if path == "" {
		t.Skip("NAS_PLACEMENT_DESCRIPTOR is not set")
	}
	t.Setenv("NAS_CODEC_FULL_DESCRIPTOR", path)
	t.Setenv("CA_NAS_DESCRIPTOR", path)
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; formal registry is external")
	}
	if got := len(schema.placementPlans); got != 10 {
		t.Fatalf("formal Placement plan count = %d, want 10", got)
	}

	supportedSegments := 0
	layoutCoveredSegments := 0
	unsupportedSegments := 0
	for _, plan := range schema.placementPlans {
		if plan.anchorField == nil && plan.anchorOneof == nil {
			t.Errorf("Placement rule %s has no resolved anchor", plan.rule.ID)
		}
		layoutFound := false
		for _, rule := range schema.rules {
			if rule.ElementLayout == nil || rule.ElementLayout.ElementMessage != string(plan.message.FullName()) {
				continue
			}
			layoutFound = true
			if err := schema.validatePlacementLayoutAnchors(plan.message, rule.ElementLayout.Steps); err != nil {
				t.Errorf("Placement %s Element Layout %s anchor is not executable: %v", plan.rule.ID, rule.ID, err)
			}
			break
		}
		if !layoutFound {
			t.Logf("Placement %s has no message-level Element Layout; value-path anchor validation applies", plan.rule.ID)
		}
		// A complete ordered Element Layout is a valid execution path for the
		// trailer even when its fields are not independently compilable as
		// Placement segments. Count that path separately from the segment codec.
		if schema.placementCoveredBySequentialLayout(plan) {
			for _, segment := range plan.segments {
				layoutCoveredSegments++
				t.Logf("Placement %s segment %d: covered by ordered Element Layout", plan.rule.ID, segment.number)
			}
			continue
		}
		for _, segment := range plan.segments {
			if _, err := schema.compilePlacementSegment(segment); err != nil {
				unsupportedSegments++
				t.Logf("Placement %s segment %d remains fail-closed: %v", plan.rule.ID, segment.number, err)
				for _, field := range segment.fields {
					bitOctet, bitWidth := uint32(0), uint32(0)
					if field.Meta.BitOctet != nil {
						bitOctet = *field.Meta.BitOctet
					}
					if field.Meta.BitWidth != nil {
						bitWidth = *field.Meta.BitWidth
					}
					minOctets, maxOctets := uint32(0), uint32(0)
					if field.Meta.ValueMinOctets != nil {
						minOctets = *field.Meta.ValueMinOctets
					}
					if field.Meta.ValueMaxOctets != nil {
						maxOctets = *field.Meta.ValueMaxOctets
					}
					t.Logf("  field=%s kind=%s bit_octet=%d bit_width=%d value_octets=%d..%d presence=%d condition=%t length_derivation=%t count=%t element_layout=%t delegation=%t",
						field.Desc.Name(), field.Desc.Kind(), bitOctet, bitWidth, minOctets, maxOctets, field.Meta.Presence,
						field.Condition != nil && field.Condition.Condition != nil, field.LengthDeriv != nil, field.Count != nil,
						field.ElementLayout != nil, field.Delegation != nil)
				}
				continue
			}
			supportedSegments++
			t.Logf("Placement %s segment %d: segment codec executable", plan.rule.ID, segment.number)
		}
	}
	totalSegments := supportedSegments + layoutCoveredSegments + unsupportedSegments
	if totalSegments != 24 {
		t.Fatalf("formal Placement segment count = %d, want 24", totalSegments)
	}
	if supportedSegments != 3 || layoutCoveredSegments != 21 || unsupportedSegments != 0 {
		t.Fatalf("formal Placement execution coverage = %d segment-codec + %d Element-Layout + %d fail-closed; want 3 + 21 + 0",
			supportedSegments, layoutCoveredSegments, unsupportedSegments)
	}
	t.Logf("formal Placement inventory: 10 rules; %d/%d segments executable (segment codec: %d; Element Layout: %d; fail-closed: %d)",
		totalSegments, totalSegments, supportedSegments, layoutCoveredSegments, unsupportedSegments)
}

func TestCompilePlacementSegmentRejectsCrossSegmentSharedOctet(t *testing.T) {
	schema, _, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaInfoValue")
	mode := placementSegmentField(t, fields, "mode")
	_, err := schema.compilePlacementSegment(placementSegmentPlan{
		number:                  2,
		sharesOctetWithPrevious: true,
		fields:                  []*Field{mode},
	})
	if err == nil {
		t.Fatal("cross-segment shared octet was silently treated as an independent segment")
	}
}

func TestPlacementSegmentDecodeRejectsAmbiguousOptionalPresence(t *testing.T) {
	schema, md, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaVariantValue")
	trailer := placementSegmentField(t, fields, "variant_length")
	trailer.Meta.Presence = presenceOptional
	msg := dynamicpb.NewMessage(md)
	ctx := &evalContext{schema: schema, context: map[string]bool{}}
	if _, err := schema.placementSegmentPresentForDecode(
		placementSegmentPlan{number: 1, fields: []*Field{trailer}}, md, msg, ctx,
	); err == nil {
		t.Fatal("optional Placement segment without a presence condition was accepted")
	}
}

func TestCompilePlacementSegmentRejectsUndeclaredBitGaps(t *testing.T) {
	schema, _, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaInfoValue")
	_, err := schema.compilePlacementSegment(placementSegmentPlan{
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
	schema, _, fields := placementSegmentFixture(t, "nascodec.test.v1.AlphaInfoValue")
	mode := placementSegmentField(t, fields, "mode")
	flag := placementSegmentField(t, fields, "flag")
	flag.Meta.BitOctet = mode.Meta.BitOctet
	flag.Meta.BitMSB = mode.Meta.BitMSB
	flag.Meta.BitWidth = mode.Meta.BitWidth
	if _, err := schema.compilePlacementSegment(placementSegmentPlan{number: 1, fields: []*Field{mode, flag}}); err == nil {
		t.Fatal("overlapping Placement segment fields were accepted")
	}
}

// TestPlacementQoSModifyWithoutPacketFiltersRoundTrip exercises the complete
// QoS Rule Element Layout for operation 6. The Packet Filter List oneof is
// absent, but the precedence and QFI trailer remains present. Delete Existing
// Rule is the contrast: it carries only the operation octet after the length.
func TestPlacementQoSModifyWithoutPacketFiltersRoundTrip(t *testing.T) {
	path := os.Getenv("NAS_PLACEMENT_DESCRIPTOR")
	if path == "" {
		t.Skip("NAS_PLACEMENT_DESCRIPTOR is not set")
	}
	t.Setenv("NAS_CODEC_FULL_DESCRIPTOR", path)
	t.Setenv("CA_NAS_DESCRIPTOR", path)
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("formal Placement descriptor is external")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.QosRule")
	if err != nil {
		t.Fatal(err)
	}
	layout := schema.rules["R-QOSRULE-LAYOUT"]
	if layout == nil {
		t.Fatal("formal QoS Rule Element Layout is missing")
	}
	field := func(name string) protoreflect.FieldDescriptor {
		t.Helper()
		fd := md.Fields().ByName(protoreflect.Name(name))
		if fd == nil {
			t.Fatalf("QoS Rule field %q is missing", name)
		}
		return fd
	}
	operation := field("rule_operation_code")
	packetFilterOneof := md.Oneofs().ByName("packet_filter_list")
	if packetFilterOneof == nil {
		t.Fatal("QoS Rule packet_filter_list oneof is missing")
	}

	tests := []struct {
		name        string
		operation   protoreflect.EnumNumber
		want        []byte
		withTrailer bool
	}{
		{
			name:        "modify without modifying packet filters",
			operation:   6,
			want:        []byte{0x01, 0x00, 0x03, 0xC0, 0x01, 0x01},
			withTrailer: true,
		},
		{
			name:        "delete existing rule",
			operation:   2,
			want:        []byte{0x01, 0x00, 0x01, 0x40},
			withTrailer: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := dynamicpb.NewMessage(md)
			source.Set(field("qos_rule_identifier"), protoreflect.ValueOfUint32(1))
			source.Set(operation, protoreflect.ValueOfEnum(tc.operation))
			source.Set(field("number_of_packet_filters"), protoreflect.ValueOfUint32(0))
			if tc.withTrailer {
				source.Set(field("qos_rule_precedence"), protoreflect.ValueOfUint32(1))
				source.Set(field("segregation"), protoreflect.ValueOfBool(false))
				source.Set(field("qos_flow_identifier"), protoreflect.ValueOfUint32(1))
				source.Set(field("qfi_spare_bit"), protoreflect.ValueOfUint32(0))
			}
			if selected := source.WhichOneof(packetFilterOneof); selected != nil {
				t.Fatalf("source unexpectedly selected packet-filter variant %s", selected.Name())
			}

			encCtx := &evalContext{schema: schema, context: map[string]bool{}}
			wire, err := schema.encodeLayout(layout, md, source, encCtx)
			if err != nil {
				t.Fatalf("encode QoS Rule: %v", err)
			}
			if !bytes.Equal(wire, tc.want) {
				t.Fatalf("encoded QoS Rule = % X, want % X", wire, tc.want)
			}

			decoded := dynamicpb.NewMessage(md)
			decCtx := &evalContext{schema: schema, context: map[string]bool{}}
			consumed, err := schema.decodeLayout(layout, md, decoded, wire, decCtx)
			if err != nil {
				t.Fatalf("decode QoS Rule: %v", err)
			}
			if consumed != len(wire) {
				t.Fatalf("decoded %d octets, want %d", consumed, len(wire))
			}
			if got := decoded.Get(operation).Enum(); got != tc.operation {
				t.Fatalf("decoded operation = %d, want %d", got, tc.operation)
			}
			if got := decoded.Get(field("number_of_packet_filters")).Uint(); got != 0 {
				t.Fatalf("decoded packet-filter count = %d, want 0", got)
			}
			if selected := decoded.WhichOneof(packetFilterOneof); selected != nil {
				t.Fatalf("decoded packet-filter list unexpectedly selected %s", selected.Name())
			}

			if tc.withTrailer {
				for name, want := range map[string]uint64{
					"qos_rule_precedence": 1,
					"qos_flow_identifier": 1,
					"qfi_spare_bit":       0,
				} {
					if got := decoded.Get(field(name)).Uint(); got != want {
						t.Fatalf("decoded %s = %d, want %d", name, got, want)
					}
				}
				if !decoded.Has(field("qos_rule_precedence")) ||
					!decoded.Has(field("segregation")) ||
					!decoded.Has(field("qos_flow_identifier")) {
					t.Fatal("modify-without-filter operation did not restore all conditional trailer fields")
				}
			} else {
				for _, name := range []string{"qos_rule_precedence", "segregation", "qos_flow_identifier"} {
					if decoded.Has(field(name)) {
						t.Fatalf("delete operation unexpectedly restored %s", name)
					}
				}
			}

			reencCtx := &evalContext{schema: schema, context: map[string]bool{}}
			reencoded, err := schema.encodeLayout(layout, md, decoded, reencCtx)
			if err != nil {
				t.Fatalf("re-encode decoded QoS Rule: %v", err)
			}
			if !bytes.Equal(reencoded, wire) {
				t.Fatalf("re-encoded QoS Rule = % X, want % X", reencoded, wire)
			}
		})
	}
}
