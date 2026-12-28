package nascodec

import (
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

func placementPlanFixtureFor(t *testing.T, messageName string) (*Schema, protoreflect.MessageDescriptor, []*Field) {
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
	cloned := make([]*Field, len(fields))
	for i, field := range fields {
		copy := *field
		cloned[i] = &copy
	}
	return schema, md, cloned
}

func placementPlanFixture(t *testing.T) (*Schema, protoreflect.MessageDescriptor, []*Field) {
	return placementPlanFixtureFor(t, "nascodec.test.v1.AlphaMessage")
}

func findPlacementTestField(t *testing.T, fields []*Field, name protoreflect.Name) *Field {
	t.Helper()
	for _, field := range fields {
		if field.Desc.Name() == name {
			return field
		}
	}
	t.Fatalf("fixture field %q not found", name)
	return nil
}

func TestBuildPlacementPlanResolvesFieldAnchor(t *testing.T) {
	schema, md, fields := placementPlanFixture(t)
	trailer := findPlacementTestField(t, fields, "alpha_tv")
	rule := &Rule{
		ID:   "R-TEST-PLACEMENT",
		Kind: ruleKindPlacement,
		Placement: &PlacementRule{
			Kind:       placementKindTrailerAfterBlock,
			AfterBlock: "alpha_info",
			Segments: []PlacementSegment{{
				Segment: 1,
				Fields:  []FieldRef{{Message: string(md.FullName()), Field: "alpha_tv"}},
			}},
		},
	}
	trailer.Meta.VariablePosition = true
	trailer.Meta.PlacementRuleID = rule.ID
	trailer.Placement = rule

	plan, err := schema.buildPlacementPlan(md, fields, rule)
	if err != nil {
		t.Fatalf("build placement plan: %v", err)
	}
	if plan.anchorField == nil || plan.anchorField.Desc.Name() != "alpha_info" {
		t.Fatalf("anchor field = %v, want alpha_info", plan.anchorField)
	}
	if plan.anchorOneof != nil {
		t.Fatalf("unexpected oneof anchor %s", plan.anchorOneof.FullName())
	}
	if len(plan.segments) != 1 || len(plan.segments[0].fields) != 1 || plan.segments[0].fields[0] != trailer {
		t.Fatalf("unexpected placement segments: %+v", plan.segments)
	}
}

func TestBuildPlacementPlanResolvesOneofAnchor(t *testing.T) {
	schema, md, fields := placementPlanFixtureFor(t, "nascodec.test.v1.AlphaVariantValue")
	trailer := findPlacementTestField(t, fields, "variant_length")
	rule := &Rule{
		ID:   "R-TEST-ONEOF-PLACEMENT",
		Kind: ruleKindPlacement,
		Placement: &PlacementRule{
			Kind:       placementKindTrailerAfterBlock,
			AfterBlock: "variant_payload",
			Segments: []PlacementSegment{{
				Segment: 1,
				Fields:  []FieldRef{{Field: "variant_length"}},
			}},
		},
	}
	trailer.Meta.VariablePosition = true
	trailer.Meta.PlacementRuleID = rule.ID
	trailer.Placement = rule

	plan, err := schema.buildPlacementPlan(md, fields, rule)
	if err != nil {
		t.Fatalf("build placement plan: %v", err)
	}
	if plan.anchorOneof == nil || plan.anchorOneof.Name() != "variant_payload" {
		t.Fatalf("anchor oneof = %v, want variant_payload", plan.anchorOneof)
	}
	if plan.anchorField != nil {
		t.Fatalf("unexpected field anchor %s", plan.anchorField.Desc.FullName())
	}
}

func TestBuildPlacementPlansCachesResolvedPlan(t *testing.T) {
	schema, md, fields := placementPlanFixture(t)
	trailer := findPlacementTestField(t, fields, "alpha_tv")
	rule := &Rule{
		ID:   "R-TEST-CACHED-PLACEMENT",
		Kind: ruleKindPlacement,
		Placement: &PlacementRule{
			Kind:       placementKindTrailerAfterBlock,
			AfterBlock: "alpha_info",
			Segments: []PlacementSegment{{
				Segment: 1,
				Fields:  []FieldRef{{Field: "alpha_tv"}},
			}},
		},
	}
	trailer.Meta.VariablePosition = true
	trailer.Meta.PlacementRuleID = rule.ID
	trailer.Placement = rule
	schema.fieldsByMessage[md.FullName()] = fields

	if err := schema.buildPlacementPlans(); err != nil {
		t.Fatalf("build placement plans: %v", err)
	}
	plan, ok := schema.placementPlan(md, rule.ID)
	if !ok || plan == nil {
		t.Fatal("placement plan was not cached")
	}
	if plan.fields["alpha_tv"] != trailer {
		t.Fatal("cached plan does not resolve the trailer field")
	}
}

func TestBuildPlacementPlansRejectsVariablePositionWithoutRule(t *testing.T) {
	schema, md, fields := placementPlanFixture(t)
	trailer := findPlacementTestField(t, fields, "alpha_tv")
	trailer.Meta.VariablePosition = true
	schema.fieldsByMessage[md.FullName()] = fields
	if err := schema.buildPlacementPlans(); err == nil {
		t.Fatal("variable_position field without placement rule was accepted")
	}
}

func TestBuildPlacementPlanRequiresOneofNameAsAnchor(t *testing.T) {
	schema, md, fields := placementPlanFixtureFor(t, "nascodec.test.v1.AlphaVariantValue")
	trailer := findPlacementTestField(t, fields, "variant_length")
	rule := &Rule{
		ID:   "R-TEST-ONEOF-MEMBER-ANCHOR",
		Kind: ruleKindPlacement,
		Placement: &PlacementRule{
			Kind:       placementKindTrailerAfterBlock,
			AfterBlock: "number_payload",
			Segments: []PlacementSegment{{
				Segment: 1,
				Fields:  []FieldRef{{Field: "variant_length"}},
			}},
		},
	}
	trailer.Meta.VariablePosition = true
	trailer.Meta.PlacementRuleID = rule.ID
	trailer.Placement = rule
	if _, err := schema.buildPlacementPlan(md, fields, rule); err == nil {
		t.Fatal("oneof member was accepted as a field anchor; the oneof name is required")
	}
}

func TestBuildPlacementPlanRejectsSegmentFieldInsideOneof(t *testing.T) {
	schema, md, fields := placementPlanFixtureFor(t, "nascodec.test.v1.AlphaVariantValue")
	trailer := findPlacementTestField(t, fields, "number_payload")
	rule := &Rule{
		ID:   "R-TEST-ONEOF-SEGMENT-FIELD",
		Kind: ruleKindPlacement,
		Placement: &PlacementRule{
			Kind:       placementKindTrailerAfterBlock,
			AfterBlock: "variant_kind",
			Segments: []PlacementSegment{{
				Segment: 1,
				Fields:  []FieldRef{{Field: "number_payload"}},
			}},
		},
	}
	trailer.Meta.VariablePosition = true
	trailer.Meta.PlacementRuleID = rule.ID
	trailer.Placement = rule
	if _, err := schema.buildPlacementPlan(md, fields, rule); err == nil {
		t.Fatal("oneof member was accepted as a Placement segment field")
	}
}

func TestBuildPlacementPlanRejectsInvalidBindings(t *testing.T) {
	tests := []struct {
		name      string
		anchor    string
		ref       FieldRef
		variable  bool
		ruleID    string
		wantError bool
	}{
		{name: "unknown anchor", anchor: "missing_anchor", ref: FieldRef{Field: "alpha_tv"}, variable: true, ruleID: "R-TEST", wantError: true},
		{name: "field not variable position", anchor: "alpha_info", ref: FieldRef{Field: "alpha_tv"}, variable: false, ruleID: "R-TEST", wantError: true},
		{name: "cross message reference", anchor: "alpha_info", ref: FieldRef{Message: "nascodec.test.v1.AlphaAltValue", Field: "code"}, variable: true, ruleID: "R-TEST", wantError: true},
		{name: "field not bound to rule", anchor: "alpha_info", ref: FieldRef{Field: "alpha_tv"}, variable: true, ruleID: "R-OTHER", wantError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schema, md, fields := placementPlanFixture(t)
			trailer := findPlacementTestField(t, fields, "alpha_tv")
			rule := &Rule{
				ID:   "R-TEST",
				Kind: ruleKindPlacement,
				Placement: &PlacementRule{
					Kind:       placementKindTrailerAfterBlock,
					AfterBlock: tt.anchor,
					Segments: []PlacementSegment{{
						Segment: 1,
						Fields:  []FieldRef{tt.ref},
					}},
				},
			}
			trailer.Meta.VariablePosition = tt.variable
			trailer.Meta.PlacementRuleID = tt.ruleID
			trailer.Placement = rule
			_, err := schema.buildPlacementPlan(md, fields, rule)
			if tt.wantError && err == nil {
				t.Fatal("invalid placement binding was accepted")
			}
		})
	}
}
