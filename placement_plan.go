package nascodec

import (
	"sort"

	"google.golang.org/protobuf/reflect/protoreflect"
)

type placementPlanKey struct {
	message protoreflect.FullName
	ruleID  string
}

type placementPlan struct {
	rule        *Rule
	message     protoreflect.MessageDescriptor
	anchorField *Field
	anchorOneof protoreflect.OneofDescriptor
	segments    []placementSegmentPlan
	fields      map[protoreflect.Name]*Field
}

type placementSegmentPlan struct {
	number                  uint32
	sharesOctetWithPrevious bool
	fields                  []*Field
	namedLengthTargets      map[protoreflect.Name]bool
}

// buildPlacementPlans resolves descriptor-authored Placement metadata into
// immutable, message-local plans. Runtime execution is deliberately limited to
// the fixed-width scalar and bytes segment shapes compiled by placement_segment.go;
// unsupported shapes fail closed at schema or operation time.
func (s *Schema) buildPlacementPlans() error {
	messageNames := make([]protoreflect.FullName, 0, len(s.fieldsByMessage))
	for name := range s.fieldsByMessage {
		messageNames = append(messageNames, name)
	}
	sort.Slice(messageNames, func(i, j int) bool { return messageNames[i] < messageNames[j] })

	plans := make(map[placementPlanKey]*placementPlan)
	for _, messageName := range messageNames {
		fields := s.fieldsByMessage[messageName]
		if len(fields) == 0 {
			continue
		}
		md := fields[0].Desc.ContainingMessage()
		rulesByID := make(map[string]*Rule)
		for _, field := range fields {
			if field.Meta.VariablePosition && field.Placement == nil {
				return newError(ErrInvalidDescriptor, "field %s declares variable_position without a placement rule", field.Desc.FullName())
			}
			if !field.Meta.VariablePosition && field.Placement != nil {
				return newError(ErrInvalidDescriptor, "field %s references placement rule %s without variable_position",
					field.Desc.FullName(), field.Placement.ID)
			}
			if field.Placement == nil {
				continue
			}
			rulesByID[field.Placement.ID] = field.Placement
		}
		ruleIDs := make([]string, 0, len(rulesByID))
		for id := range rulesByID {
			ruleIDs = append(ruleIDs, id)
		}
		sort.Strings(ruleIDs)
		anchors := make(map[string]string)

		for _, ruleID := range ruleIDs {
			rule := rulesByID[ruleID]
			if rule.Placement == nil || len(rule.Placement.Segments) == 0 {
				// Empty Placement payloads are intentional unsupported placeholders.
				// They remain loadable but do not produce an executable plan.
				continue
			}
			plan, err := s.buildPlacementPlan(md, fields, rule)
			if err != nil {
				return err
			}
			key := placementPlanKey{message: md.FullName(), ruleID: rule.ID}
			if _, exists := plans[key]; exists {
				return newError(ErrInvalidDescriptor, "placement rule %s has duplicate plans for message %s", rule.ID, md.FullName())
			}
			anchorKey := "field:"
			if plan.anchorField != nil {
				anchorKey += string(plan.anchorField.Desc.Name())
			} else {
				anchorKey = "oneof:" + string(plan.anchorOneof.Name())
			}
			if previous, exists := anchors[anchorKey]; exists {
				return newError(ErrInvalidDescriptor, "placement rules %s and %s share the same anchor %s in message %s",
					previous, rule.ID, anchorKey, md.FullName())
			}
			anchors[anchorKey] = rule.ID
			plans[key] = plan
		}
	}
	s.placementPlans = plans
	return nil
}

func (s *Schema) buildPlacementPlan(md protoreflect.MessageDescriptor, fields []*Field, rule *Rule) (*placementPlan, error) {
	if rule == nil || rule.Placement == nil {
		return nil, newError(ErrInvalidDescriptor, "placement plan has no rule payload")
	}
	if err := validatePlacementRuleShape(rule); err != nil {
		return nil, err
	}

	byName := make(map[protoreflect.Name]*Field, len(fields))
	for _, field := range fields {
		byName[field.Desc.Name()] = field
	}

	plan := &placementPlan{
		rule:    rule,
		message: md,
		fields:  make(map[protoreflect.Name]*Field),
	}
	anchorName := protoreflect.Name(rule.Placement.AfterBlock)
	if anchor := byName[anchorName]; anchor != nil {
		if oneof := anchor.Desc.ContainingOneof(); oneof != nil && !oneof.IsSynthetic() {
			return nil, newError(ErrInvalidDescriptor, "placement rule %s anchor %q is a oneof member; reference the oneof name instead",
				rule.ID, rule.Placement.AfterBlock)
		}
		plan.anchorField = anchor
	} else if oneof := md.Oneofs().ByName(anchorName); oneof != nil {
		plan.anchorOneof = oneof
	} else {
		return nil, newError(ErrInvalidDescriptor, "placement rule %s anchor %q does not name a field or oneof in %s",
			rule.ID, rule.Placement.AfterBlock, md.FullName())
	}

	for _, segment := range rule.Placement.Segments {
		segmentPlan := placementSegmentPlan{
			number:                  segment.Segment,
			sharesOctetWithPrevious: segment.SharesOctetWithPrevious,
		}
		for _, ref := range segment.Fields {
			if ref.Message != "" && protoreflect.FullName(ref.Message) != md.FullName() {
				return nil, newError(ErrInvalidDescriptor, "placement rule %s field %s.%s is outside message %s",
					rule.ID, ref.Message, ref.Field, md.FullName())
			}
			name := protoreflect.Name(ref.Field)
			field := byName[name]
			if field == nil {
				return nil, newError(ErrInvalidDescriptor, "placement rule %s references unknown field %s.%s",
					rule.ID, md.FullName(), name)
			}
			if !field.Meta.VariablePosition || field.Meta.PlacementRuleID != rule.ID || field.Placement == nil || field.Placement.ID != rule.ID {
				return nil, newError(ErrInvalidDescriptor, "placement rule %s field %s is not bound to the same variable-position rule",
					rule.ID, field.Desc.FullName())
			}
			if oneof := field.Desc.ContainingOneof(); oneof != nil && !oneof.IsSynthetic() {
				return nil, newError(ErrUnsupportedRule, "placement rule %s segment field %s belongs to oneof %s",
					rule.ID, field.Desc.FullName(), oneof.FullName())
			}
			if field.Meta.DecoderOnly {
				return nil, newError(ErrInvalidDescriptor, "placement rule %s references decoder-only field %s", rule.ID, field.Desc.FullName())
			}
			if plan.anchorField == field || (plan.anchorOneof != nil && field.Desc.ContainingOneof() == plan.anchorOneof) {
				return nil, newError(ErrInvalidDescriptor, "placement rule %s uses trailer field %s inside its own anchor",
					rule.ID, field.Desc.FullName())
			}
			if _, exists := plan.fields[name]; exists {
				return nil, newError(ErrInvalidDescriptor, "placement rule %s references field %s more than once",
					rule.ID, field.Desc.FullName())
			}
			plan.fields[name] = field
			segmentPlan.fields = append(segmentPlan.fields, field)
		}
		plan.segments = append(plan.segments, segmentPlan)
	}

	for _, field := range fields {
		if field.Placement == nil || field.Placement.ID != rule.ID {
			continue
		}
		if _, ok := plan.fields[field.Desc.Name()]; !ok {
			return nil, newError(ErrInvalidDescriptor, "field %s references placement rule %s but is absent from its segments",
				field.Desc.FullName(), rule.ID)
		}
	}
	namedLengthTargets := make(map[protoreflect.Name]bool)
	for i := range plan.segments {
		segment := &plan.segments[i]
		segment.namedLengthTargets = make(map[protoreflect.Name]bool, len(namedLengthTargets))
		for name := range namedLengthTargets {
			segment.namedLengthTargets[name] = true
		}
		for _, field := range segment.fields {
			if field.LengthDeriv == nil || field.LengthDeriv.LengthDeriv == nil ||
				field.LengthDeriv.LengthDeriv.MeasuredField == nil {
				continue
			}
			presenceKnown := field.Meta.Presence == presenceMandatory ||
				(field.Condition != nil && field.Condition.Condition != nil)
			widthKnown := field.Meta.LengthIndicator != lengthIndicatorNone ||
				(field.Meta.BitWidth != nil && *field.Meta.BitWidth > 0 && *field.Meta.BitWidth%8 == 0) ||
				field.LengthDeriv.LengthDeriv.LengthWidthRuleID != ""
			if !presenceKnown || !widthKnown {
				continue
			}
			target := protoreflect.Name(field.LengthDeriv.LengthDeriv.MeasuredField.Field)
			if _, belongsToPlan := plan.fields[target]; belongsToPlan {
				namedLengthTargets[target] = true
			}
		}
	}
	if len(plan.fields) == 0 {
		return nil, newError(ErrInvalidDescriptor, "placement rule %s has no variable-position fields in %s", rule.ID, md.FullName())
	}
	return plan, nil
}

func (s *Schema) placementPlan(md protoreflect.MessageDescriptor, ruleID string) (*placementPlan, bool) {
	plan, ok := s.placementPlans[placementPlanKey{message: md.FullName(), ruleID: ruleID}]
	return plan, ok
}
