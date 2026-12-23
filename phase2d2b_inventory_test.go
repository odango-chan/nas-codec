package nascodec

import (
	"fmt"
	"sort"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

func p2d2bStepKindName(k int32) string {
	switch k {
	case layoutStepFixedOctets:
		return "FIXED_OCTETS"
	case layoutStepField:
		return "FIELD"
	case layoutStepLengthField:
		return "LENGTH_FIELD"
	case layoutStepDiscriminator:
		return "DISCRIMINATOR_OCTET"
	case layoutStepOneofVariant:
		return "ONE_OF_VARIANT"
	case layoutStepRepeatedElement:
		return "REPEATED_ELEMENT"
	case layoutStepConditionalBlock:
		return "CONDITIONAL_BLOCK"
	case layoutStepEnd:
		return "END"
	case layoutStepDelegatedPayload:
		return "DELEGATED_PAYLOAD"
	}
	return fmt.Sprintf("KIND_%d", k)
}

// p2d2bEncodeBlockers returns every reason the current encoder cannot execute
// a step sequence. An empty result means the sequence can be encoded when its
// conditional blocks are selected. The companion report lists the same
// classification per block and per layout.
func p2d2bEncodeBlockers(s *Schema, md protoreflect.MessageDescriptor, steps []LayoutStep, visiting map[string]bool) []string {
	var blockers []string
	for i := 0; i < len(steps); i++ {
		step := steps[i]
		switch step.Kind {
		case layoutStepEnd, layoutStepFixedOctets:
		case layoutStepField:
			f, ok := s.fieldByNameOf(md, protoreflect.Name(step.Field))
			if !ok {
				blockers = append(blockers, fmt.Sprintf("FIELD %s is unknown", step.Field))
				continue
			}
			if err := s.checkRuleExecutable(f.Condition); err != nil {
				blockers = append(blockers, fmt.Sprintf("FIELD %s condition rule is not executable: %v", step.Field, err))
			}
			if f.Desc.IsList() || f.Desc.Kind() == protoreflect.MessageKind {
				blockers = append(blockers, fmt.Sprintf("FIELD %s is message/repeated", step.Field))
				continue
			}
			if f.Desc.Kind() == protoreflect.BytesKind {
				if f.Meta.BitOctet != nil && f.Meta.BitWidth != nil {
					blockers = append(blockers, fmt.Sprintf("FIELD %s is bytes with bit coordinates", step.Field))
				}
				continue
			}
			if f.Meta.BitOctet == nil || f.Meta.BitWidth == nil {
				blockers = append(blockers, fmt.Sprintf("FIELD %s has no bit coordinates", step.Field))
			}
		case layoutStepLengthField:
			f, ok := s.fieldByNameOf(md, protoreflect.Name(step.Field))
			if !ok {
				blockers = append(blockers, fmt.Sprintf("LENGTH_FIELD %s is unknown", step.Field))
				continue
			}
			if err := s.checkRuleExecutable(f.Condition); err != nil {
				blockers = append(blockers, fmt.Sprintf("LENGTH_FIELD %s condition rule is not executable: %v", step.Field, err))
			}
			if step.LengthDerivationRuleID != "" {
				deriv, ok := s.rules[step.LengthDerivationRuleID]
				if !ok {
					blockers = append(blockers, fmt.Sprintf("LENGTH_FIELD %s derivation rule is missing", step.Field))
				} else if err := s.checkRuleExecutable(deriv); err != nil {
					blockers = append(blockers, fmt.Sprintf("LENGTH_FIELD %s derivation rule is not executable: %v", step.Field, err))
				}
			}
			if i+1 >= len(steps) {
				blockers = append(blockers, fmt.Sprintf("LENGTH_FIELD %s has no following value step", step.Field))
				continue
			}
			next := steps[i+1]
			switch next.Kind {
			case layoutStepOneofVariant:
				// Executed by the LENGTH_FIELD branch.
			case layoutStepField:
				nf, ok := s.fieldByNameOf(md, protoreflect.Name(next.Field))
				if !ok || nf.Desc.Kind() != protoreflect.BytesKind || nf.Desc.IsList() || nf.Meta.BitOctet != nil || nf.Meta.BitWidth != nil {
					blockers = append(blockers, fmt.Sprintf("LENGTH_FIELD %s is followed by %s, not an unframed bytes value", step.Field, next.Field))
				}
			default:
				blockers = append(blockers, fmt.Sprintf("LENGTH_FIELD %s is followed by %s", step.Field, p2d2bStepKindName(next.Kind)))
			}
			i++
		case layoutStepOneofVariant:
			blockers = append(blockers, fmt.Sprintf("ONE_OF_VARIANT %s has no preceding LENGTH_FIELD", step.Field))
		case layoutStepRepeatedElement:
			f, ok := s.fieldByNameOf(md, protoreflect.Name(step.Field))
			if !ok || !f.Desc.IsList() {
				blockers = append(blockers, fmt.Sprintf("REPEATED_ELEMENT %s is unknown or not repeated", step.Field))
				continue
			}
			if step.Termination != layoutTerminationElementCount &&
				step.Termination != layoutTerminationContainerEnd &&
				step.Termination != layoutTerminationNextMarker {
				blockers = append(blockers, fmt.Sprintf("REPEATED_ELEMENT %s termination %d is unsupported", step.Field, step.Termination))
			}
			countID := step.CountRuleID
			if countID == "" && f.Count != nil {
				countID = f.Count.ID
			}
			if countID != "" {
				r, ok := s.rules[countID]
				if !ok {
					blockers = append(blockers, fmt.Sprintf("REPEATED_ELEMENT %s count rule %s is missing", step.Field, countID))
				} else if r.Count != nil {
					for _, ref := range []FieldRef{r.Count.CountField, r.Count.ListField} {
						if ref.Message != "" && ref.Message != string(md.FullName()) {
							blockers = append(blockers, fmt.Sprintf("REPEATED_ELEMENT %s count rule %s references another message", step.Field, countID))
						}
					}
				}
			}
			layoutRule, ok := s.rules[step.ElementLayoutRuleID]
			if !ok || layoutRule.ElementLayout == nil {
				blockers = append(blockers, fmt.Sprintf("REPEATED_ELEMENT %s element layout %s is missing", step.Field, step.ElementLayoutRuleID))
				continue
			}
			if err := s.checkRuleExecutable(layoutRule); err != nil {
				blockers = append(blockers, fmt.Sprintf("REPEATED_ELEMENT %s element layout rule is not executable: %v", step.Field, err))
			}
			emd, err := s.resolveMessage(layoutRule.ElementLayout.ElementMessage)
			if err != nil {
				blockers = append(blockers, fmt.Sprintf("REPEATED_ELEMENT %s element message is unknown", step.Field))
				continue
			}
			if visiting[layoutRule.ID] {
				blockers = append(blockers, fmt.Sprintf("element layout cycle at %s", layoutRule.ID))
				continue
			}
			visiting[layoutRule.ID] = true
			for _, b := range p2d2bEncodeBlockers(s, emd, layoutRule.ElementLayout.Steps, visiting) {
				blockers = append(blockers, "element "+layoutRule.ID+": "+b)
			}
			delete(visiting, layoutRule.ID)
		case layoutStepConditionalBlock:
			condition, err := s.resolveRule(step.ConditionRuleID, ruleKindConditional)
			if err != nil {
				blockers = append(blockers, fmt.Sprintf("CONDITIONAL_BLOCK %s condition rule is unresolved", step.ID))
			} else if err := s.checkRuleExecutable(condition); err != nil {
				blockers = append(blockers, fmt.Sprintf("CONDITIONAL_BLOCK %s condition rule is not executable: %v", step.ID, err))
			}
			for _, b := range p2d2bEncodeBlockers(s, md, step.Steps, visiting) {
				blockers = append(blockers, "nested block: "+b)
			}
		case layoutStepDiscriminator:
			blockers = append(blockers, "DISCRIMINATOR_OCTET is not implemented")
		case layoutStepDelegatedPayload:
			blockers = append(blockers, "DELEGATED_PAYLOAD is not implemented")
		default:
			blockers = append(blockers, fmt.Sprintf("step kind %d is not implemented", step.Kind))
		}
	}
	return blockers
}

func p2d2bChildStepKinds(steps []LayoutStep) []string {
	set := map[string]bool{}
	for _, s := range steps {
		set[p2d2bStepKindName(s.Kind)] = true
	}
	var out []string
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func p2d2bCountBlocks(steps []LayoutStep) int {
	n := 0
	for _, s := range steps {
		if s.Kind == layoutStepConditionalBlock {
			n++
		}
		n += p2d2bCountBlocks(s.Steps)
	}
	return n
}

// TestPhase2D2BFormalConditionalBlockInventory fixes the formal inventory that
// the Phase 2-D.2-B report records. Counts describe current executable
// capability, not Descriptor Load success: a "capable" block still has to pass
// its condition and field validation, and only the blocks named as
// wire-verified were exercised through the public Encode/Decode API.
func TestPhase2D2BFormalConditionalBlockInventory(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}

	var ids []string
	for id, r := range schema.rules {
		if r.Kind == ruleKindElementLayout && r.ElementLayout != nil && p2d2bCountBlocks(r.ElementLayout.Steps) > 0 {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)

	layouts := 0
	blocks := 0
	capableBlocks := 0
	capableLayouts := 0
	capableLayoutIDs := map[string]bool{}
	capableBlockKeys := map[string]bool{}
	conditionRules := map[string]bool{}
	for _, id := range ids {
		layouts++
		rule := schema.rules[id]
		md, err := schema.resolveMessage(rule.ElementLayout.ElementMessage)
		if err != nil {
			t.Fatalf("%s element message: %v", id, err)
		}
		layoutExecutable := schema.checkRuleExecutable(rule) == nil
		if layoutExecutable && len(p2d2bEncodeBlockers(schema, md, rule.ElementLayout.Steps, map[string]bool{})) == 0 {
			capableLayouts++
			capableLayoutIDs[id] = true
		}
		var walk func(steps []LayoutStep)
		walk = func(steps []LayoutStep) {
			for _, step := range steps {
				if step.Kind == layoutStepConditionalBlock {
					blocks++
					conditionRules[step.ConditionRuleID] = true
					if layoutExecutable && len(p2d2bEncodeBlockers(schema, md, step.Steps, map[string]bool{})) == 0 {
						capableBlocks++
						capableBlockKeys[id+"#"+step.ID] = true
					}
				}
				walk(step.Steps)
			}
		}
		walk(rule.ElementLayout.Steps)
	}

	if layouts != 35 {
		t.Errorf("layout rules containing a conditional block = %d, want 35", layouts)
	}
	if blocks != 64 {
		t.Errorf("conditional-block steps = %d, want 64", blocks)
	}
	if len(conditionRules) != 56 {
		t.Errorf("distinct conditional rules used by conditional blocks = %d, want 56", len(conditionRules))
	}
	if capableLayouts != 3 {
		t.Errorf("layouts whose complete step sequence is encodable = %d, want 3", capableLayouts)
	}
	if capableBlocks != 20 {
		t.Errorf("conditional blocks whose child sequence is encodable = %d, want 20", capableBlocks)
	}
	wantLayouts := []string{
		"R-5GMM-TNAN-INFORMATION-LAYOUT",
		"R-IPHC-CONFIGURATION-LAYOUT",
		"R-SNSSAI-TIME-VALIDITY-RECURRENCE-LAYOUT",
	}
	for _, id := range wantLayouts {
		if !capableLayoutIDs[id] {
			t.Errorf("layout %s is not encode-capable", id)
		}
	}
	// These blocks are exercised by TestPhase2D2BFormalConditionalBlockWire.
	wireTested := []string{
		"R-5GMM-TNAN-INFORMATION-LAYOUT#tngf-id-block",
		"R-5GMM-TNAN-INFORMATION-LAYOUT#ssid-block",
		"R-IPHC-CONFIGURATION-LAYOUT#additional-parameters",
		"R-5GMM-PAYLOAD-CONTAINER-LAYOUT#payload-content-block",
	}
	for _, key := range wireTested {
		if !capableBlockKeys[key] {
			t.Errorf("wire-tested block %s is not classified encode-capable", key)
		}
	}
	t.Logf("formal conditional blocks: layouts=%d blocks=%d distinctConditionRules=%d encodeCapableLayouts=%d encodeCapableBlocks=%d",
		layouts, blocks, len(conditionRules), capableLayouts, capableBlocks)
}
