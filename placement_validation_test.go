package nascodec

import "testing"

func validPlacementRule() *Rule {
	return &Rule{
		ID:   "R-TEST-PLACEMENT",
		Kind: ruleKindPlacement,
		Placement: &PlacementRule{
			Kind:       placementKindTrailerAfterBlock,
			AfterBlock: "variable_block",
			Segments: []PlacementSegment{
				{Segment: 1, Fields: []FieldRef{{Message: "test.Message", Field: "first"}}},
				{Segment: 2, Fields: []FieldRef{{Message: "test.Message", Field: "second"}}},
			},
		},
	}
}

func TestValidatePlacementRuleShape(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		if err := validatePlacementRuleShape(validPlacementRule()); err != nil {
			t.Fatalf("valid placement rejected: %v", err)
		}
	})

	t.Run("unsupported placeholder without segments", func(t *testing.T) {
		rule := validPlacementRule()
		rule.Placement.Segments = nil
		if err := validatePlacementRuleShape(rule); err != nil {
			t.Fatalf("unsupported placeholder rejected during load validation: %v", err)
		}
	})

	tests := []struct {
		name   string
		mutate func(*Rule)
	}{
		{
			name:   "unknown kind",
			mutate: func(r *Rule) { r.Placement.Kind = 99 },
		},
		{
			name:   "missing anchor",
			mutate: func(r *Rule) { r.Placement.AfterBlock = "" },
		},
		{
			name:   "zero segment index",
			mutate: func(r *Rule) { r.Placement.Segments[0].Segment = 0 },
		},
		{
			name:   "non increasing segment index",
			mutate: func(r *Rule) { r.Placement.Segments[1].Segment = 1 },
		},
		{
			name:   "first segment shares previous",
			mutate: func(r *Rule) { r.Placement.Segments[0].SharesOctetWithPrevious = true },
		},
		{
			name:   "empty segment",
			mutate: func(r *Rule) { r.Placement.Segments[0].Fields = nil },
		},
		{
			name:   "field name missing",
			mutate: func(r *Rule) { r.Placement.Segments[0].Fields[0].Field = "" },
		},
		{
			name:   "duplicate field reference",
			mutate: func(r *Rule) { r.Placement.Segments[1].Fields[0] = r.Placement.Segments[0].Fields[0] },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := validPlacementRule()
			tt.mutate(rule)
			if err := validatePlacementRuleShape(rule); err == nil {
				t.Fatal("invalid placement accepted")
			}
		})
	}
}
