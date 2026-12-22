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
// conditional blocks are selected. The model mirrors the interpreter's generic
// capabilities; it intentionally contains no message name or rule id special
// cases.
func p2d2bEncodeBlockers(s *Schema, md protoreflect.MessageDescriptor, steps []LayoutStep, visiting map[string]bool) []string {
	return p2d2bEncodeBlockersTail(s, md, steps, visiting, true, false)
}

func p2d2bPrefixBlockers(blockers []string, prefix string) []string {
	if len(blockers) == 0 {
		return nil
	}
	out := make([]string, 0, len(blockers))
	for _, b := range blockers {
		out = append(out, prefix+b)
	}
	return out
}

func p2d2bLengthMeasures(rule *Rule) []int32 {
	if rule == nil || rule.LengthDeriv == nil {
		return nil
	}
	out := []int32{rule.LengthDeriv.DefaultMeasure}
	for _, c := range rule.LengthDeriv.Cases {
		out = append(out, c.Measure)
	}
	return out
}

// p2d2bLengthRuleBlockers checks the length measures the interpreter can
// execute. The boolean reports whether the rule can establish an element
// boundary for a terminal one-of variant.
func p2d2bLengthRuleBlockers(rule *Rule, fieldName string) ([]string, bool) {
	if rule == nil || rule.LengthDeriv == nil {
		return []string{fmt.Sprintf("LENGTH_FIELD %s has no derivation rule payload", fieldName)}, false
	}
	var blockers []string
	boundary := false
	for _, measure := range p2d2bLengthMeasures(rule) {
		switch measure {
		case lengthMeasureFollowingOctetsInElement, lengthMeasureConstantOctets:
			boundary = true
		case lengthMeasureNamedFieldOctets:
			if rule.LengthDeriv.MeasuredField == nil {
				blockers = append(blockers, fmt.Sprintf("LENGTH_FIELD %s has a named measure with no measured field", fieldName))
			}
		default:
			blockers = append(blockers, fmt.Sprintf("LENGTH_FIELD %s uses unsupported measure %d", fieldName, measure))
		}
	}
	return blockers, boundary
}

func p2d2bLayoutRuleBlockers(s *Schema, rule *Rule, visiting map[string]bool, prefix string) []string {
	if rule == nil || rule.ElementLayout == nil {
		return []string{prefix + "element layout rule has no payload"}
	}
	if err := s.checkRuleExecutable(rule); err != nil {
		return []string{prefix + fmt.Sprintf("element layout rule is not executable: %v", err)}
	}
	if visiting[rule.ID] {
		return []string{prefix + fmt.Sprintf("element layout cycle at %s", rule.ID)}
	}
	emd, err := s.resolveMessage(rule.ElementLayout.ElementMessage)
	if err != nil {
		return []string{prefix + "element message is unknown"}
	}
	visiting[rule.ID] = true
	blockers := p2d2bEncodeBlockers(s, emd, rule.ElementLayout.Steps, visiting)
	delete(visiting, rule.ID)
	return p2d2bPrefixBlockers(blockers, prefix)
}

// p2d2bValueFieldBlockers mirrors the field-plan value interpreter used when a
// child message has no element layout of its own.
func p2d2bValueFieldBlockers(s *Schema, md protoreflect.MessageDescriptor, visiting map[string]bool, prefix string) []string {
	plan, err := s.fieldPlan(md)
	if err != nil {
		return []string{prefix + fmt.Sprintf("field plan: %v", err)}
	}
	var blockers []string
	for _, f := range plan {
		if f.Meta.DecoderOnly {
			continue
		}
		if f.Desc.IsList() {
			if f.ElementLayout == nil || f.ElementLayout.ElementLayout == nil {
				blockers = append(blockers, prefix+fmt.Sprintf("field %s repeated list has no element layout", f.Desc.Name()))
				continue
			}
			blockers = append(blockers, p2d2bLayoutRuleBlockers(s, f.ElementLayout, visiting, prefix+fmt.Sprintf("field %s element ", f.Desc.Name()))...)
			continue
		}
		if f.Desc.Kind() == protoreflect.MessageKind {
			blockers = append(blockers, prefix+fmt.Sprintf("field %s is a non-repeated message-typed value field", f.Desc.Name()))
			continue
		}
		if f.Meta.BitOctet == nil || f.Meta.BitWidth == nil {
			if f.Desc.Kind() == protoreflect.BytesKind {
				if err := s.checkRuleExecutable(f.Delegation); err != nil {
					blockers = append(blockers, prefix+fmt.Sprintf("field %s delegation is not executable: %v", f.Desc.Name(), err))
				}
				continue
			}
			blockers = append(blockers, prefix+fmt.Sprintf("field %s has no bit coordinates", f.Desc.Name()))
			continue
		}
		if f.LengthDeriv != nil {
			blockers = append(blockers, prefix+fmt.Sprintf("field %s has a derived length outside an element layout", f.Desc.Name()))
		}
		if f.Count != nil {
			if err := s.checkRuleExecutable(f.Count); err != nil {
				blockers = append(blockers, prefix+fmt.Sprintf("field %s count rule is not executable: %v", f.Desc.Name(), err))
			}
		}
	}
	return blockers
}

func p2d2bMessageFieldStepBlockers(s *Schema, step LayoutStep, f *Field, visiting map[string]bool, terminal, bounded bool) []string {
	childMD := f.Desc.Message()
	if err := s.checkIEExecutable(childMD); err != nil {
		return []string{fmt.Sprintf("message field %s child is not executable: %v", step.Field, err)}
	}
	rule, err := s.layoutRuleForMessageField(step, f, childMD)
	if err != nil {
		return []string{fmt.Sprintf("message field %s layout: %v", step.Field, err)}
	}
	if rule != nil {
		if !terminal && s.layoutRuleMayConsumeRemaining(rule, map[string]bool{}) {
			return []string{fmt.Sprintf("message field %s child layout may consume the remaining octets before a later step", step.Field)}
		}
		return p2d2bLayoutRuleBlockers(s, rule, visiting, fmt.Sprintf("message field %s: ", step.Field))
	}
	if !bounded {
		if _, fixed := s.fixedMessageValueOctets(childMD); !fixed {
			return []string{fmt.Sprintf("message field %s boundary is not determinable from a length, fixed size or element layout", step.Field)}
		}
	}
	return p2d2bValueFieldBlockers(s, childMD, visiting, fmt.Sprintf("message field %s: ", step.Field))
}

func p2d2bRepeatedFieldStepBlockers(s *Schema, step LayoutStep, f *Field, md protoreflect.MessageDescriptor, visiting map[string]bool, terminal bool) []string {
	var blockers []string
	countID := step.CountRuleID
	if countID == "" && f.Count != nil {
		countID = f.Count.ID
	}
	if countID != "" {
		r, ok := s.rules[countID]
		if !ok {
			blockers = append(blockers, fmt.Sprintf("repeated field %s count rule %s is missing", step.Field, countID))
		} else {
			if err := s.checkRuleExecutable(r); err != nil {
				blockers = append(blockers, fmt.Sprintf("repeated field %s count rule is not executable: %v", step.Field, err))
			}
			if r.Count != nil {
				for _, ref := range []FieldRef{r.Count.CountField, r.Count.ListField} {
					if ref.Message != "" && ref.Message != string(md.FullName()) {
						blockers = append(blockers, fmt.Sprintf("repeated field %s count rule %s references another message", step.Field, countID))
					}
				}
			}
		}
	}
	known := countID != "" || f.Meta.CountSourceField != ""
	if !known && !terminal {
		blockers = append(blockers, fmt.Sprintf("repeated field %s has no count and may consume the remaining parent octets", step.Field))
	}
	elementRule, err := s.repeatedLayoutElementRule(step, f)
	if err != nil {
		blockers = append(blockers, fmt.Sprintf("repeated field %s element layout: %v", step.Field, err))
	}
	if f.Desc.Kind() == protoreflect.MessageKind {
		childMD := f.Desc.Message()
		if err := s.checkIEExecutable(childMD); err != nil {
			blockers = append(blockers, fmt.Sprintf("repeated field %s child is not executable: %v", step.Field, err))
		}
		if elementRule != nil {
			if s.layoutRuleMayConsumeRemaining(elementRule, map[string]bool{}) {
				blockers = append(blockers, fmt.Sprintf("repeated field %s element layout may consume the remaining octets", step.Field))
			}
			blockers = append(blockers, p2d2bLayoutRuleBlockers(s, elementRule, visiting, fmt.Sprintf("repeated field %s: ", step.Field))...)
		} else if _, fixed := s.fixedMessageValueOctets(childMD); fixed {
			blockers = append(blockers, p2d2bValueFieldBlockers(s, childMD, visiting, fmt.Sprintf("repeated field %s: ", step.Field))...)
		} else {
			blockers = append(blockers, fmt.Sprintf("repeated field %s element has no element layout or fixed value structure", step.Field))
		}
		return blockers
	}
	if elementRule != nil {
		blockers = append(blockers, fmt.Sprintf("repeated field %s declares an element layout for a non-message element", step.Field))
	}
	if f.Meta.BitOctet == nil &&
		!(f.Meta.ValueMinOctets != nil && f.Meta.ValueMaxOctets != nil && *f.Meta.ValueMinOctets == *f.Meta.ValueMaxOctets) {
		blockers = append(blockers, fmt.Sprintf("repeated field %s scalar element has no fixed width or bit coordinates", step.Field))
	}
	return blockers
}

func p2d2bEncodeBlockersTail(s *Schema, md protoreflect.MessageDescriptor, steps []LayoutStep, visiting map[string]bool, tail, elementBoundary bool) []string {
	var blockers []string
	localBoundary := elementBoundary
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
			terminal := tail && layoutSequenceEndsAtStep(steps, i)
			if f.Desc.IsList() {
				blockers = append(blockers, p2d2bRepeatedFieldStepBlockers(s, step, f, md, visiting, terminal)...)
				continue
			}
			if f.Desc.Kind() == protoreflect.MessageKind {
				blockers = append(blockers, p2d2bMessageFieldStepBlockers(s, step, f, visiting, terminal, false)...)
				continue
			}
			if f.LengthDeriv != nil {
				if f.Meta.BitOctet == nil || f.Meta.BitWidth == nil {
					blockers = append(blockers, fmt.Sprintf("FIELD %s length-derived scalar has no bit coordinates", step.Field))
				}
				ruleBlockers, _ := p2d2bLengthRuleBlockers(f.LengthDeriv, step.Field)
				blockers = append(blockers, ruleBlockers...)
				for _, measure := range p2d2bLengthMeasures(f.LengthDeriv) {
					if measure == lengthMeasureFollowingOctetsInElement {
						blockers = append(blockers, fmt.Sprintf("FIELD %s length-derived scalar has a following-octets measure", step.Field))
					}
				}
				continue
			}
			if f.Desc.Kind() == protoreflect.BytesKind {
				if f.Meta.BitWidth != nil {
					width := int(*f.Meta.BitWidth)
					msb := 8
					if f.Meta.BitMSB != nil {
						msb = int(*f.Meta.BitMSB)
					}
					if width <= 0 || width%8 != 0 || msb != 8 {
						blockers = append(blockers, fmt.Sprintf("FIELD %s is bytes with non-octet-aligned bit coordinates", step.Field))
					}
					continue
				}
				if f.Meta.BitOctet != nil {
					blockers = append(blockers, fmt.Sprintf("FIELD %s declares bit_octet without bit_width", step.Field))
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
				} else {
					ruleBlockers, boundary := p2d2bLengthRuleBlockers(deriv, step.Field)
					blockers = append(blockers, ruleBlockers...)
					if boundary {
						localBoundary = true
					}
				}
			} else {
				blockers = append(blockers, fmt.Sprintf("LENGTH_FIELD %s has no derivation rule", step.Field))
			}
		case layoutStepOneofVariant:
			if !localBoundary || !tail || !layoutSequenceEndsAtStep(steps, i) {
				blockers = append(blockers, fmt.Sprintf("ONE_OF_VARIANT %s needs a preceding following/constant length boundary and a terminal position", step.Field))
			}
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
			blockers = append(blockers, p2d2bLayoutRuleBlockers(s, layoutRule, visiting, "element "+layoutRule.ID+": ")...)
			if s.layoutRuleMayConsumeRemaining(layoutRule, map[string]bool{}) {
				blockers = append(blockers, fmt.Sprintf("REPEATED_ELEMENT %s element layout may consume the remaining octets", step.Field))
			}
		case layoutStepConditionalBlock:
			condition, err := s.resolveRule(step.ConditionRuleID, ruleKindConditional)
			if err != nil {
				blockers = append(blockers, fmt.Sprintf("CONDITIONAL_BLOCK %s condition rule is unresolved", step.ID))
			} else if err := s.checkRuleExecutable(condition); err != nil {
				blockers = append(blockers, fmt.Sprintf("CONDITIONAL_BLOCK %s condition rule is not executable: %v", step.ID, err))
			}
			nested := p2d2bEncodeBlockersTail(s, md, step.Steps, visiting, tail && layoutSequenceEndsAtStep(steps, i), localBoundary)
			blockers = append(blockers, p2d2bPrefixBlockers(nested, "nested block: ")...)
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
	t.Logf("formal conditional blocks: layouts=%d blocks=%d distinctConditionRules=%d encodeCapableLayouts=%d encodeCapableBlocks=%d",
		layouts, blocks, len(conditionRules), capableLayouts, capableBlocks)
	t.Logf("encode-capable layout ids: %v", sortedKeys(capableLayoutIDs))
	t.Logf("encode-capable block keys: %v", sortedKeys(capableBlockKeys))
	// Expected values are updated after each capability phase; the counts are
	// fixed here so a capability change cannot silently alter the matrix.
	if capableLayouts != 22 {
		t.Errorf("layouts whose complete step sequence is encodable = %d, want 22", capableLayouts)
	}
	if capableBlocks != 49 {
		t.Errorf("conditional blocks whose child sequence is encodable = %d, want 49", capableBlocks)
	}
	wantLayouts := []string{
		"R-5GMM-EXT-CAG-ADDITIONAL-INFO-ELEMENT",
		"R-5GMM-EXT-CAG-ENTRY-ELEMENT",
		"R-5GMM-EXTENDED-REJECTED-NSSAI-ENTRY-LAYOUT",
		"R-5GMM-EXTENDED-REJECTED-NSSAI-PARTIAL-LIST-LAYOUT",
		"R-5GMM-MAPPED-NSSAI-CONTENT-LAYOUT",
		"R-5GMM-NSAG-SNSSAI-ELEMENT",
		"R-5GMM-ODACD-SNSSAI-VALUE-LAYOUT",
		"R-5GMM-PAYLOAD-CONTAINER-LAYOUT",
		"R-5GMM-REJECTED-NSSAI-ENTRY-LAYOUT",
		"R-5GMM-SOR-PLMN-LIST-LAYOUT",
		"R-5GMM-SOR-SNPN-SI-LAYOUT",
		"R-ETHERNET-CONNECTION-INFORMATION-LAYOUT",
		"R-MBS-SECURITY-KEYS-SET-LAYOUT",
		"R-MBS-TMGI-SESSION-ID-LAYOUT",
		"R-5GMM-PAGING-RESTRICTION-LAYOUT",
		"R-5GMM-SOR-LOCATION-VALIDITY-LAYOUT",
		"R-5GMM-TNAN-INFORMATION-LAYOUT",
		"R-IPHC-CONFIGURATION-LAYOUT",
		"R-PROTOCOL-DESCRIPTION-ENTRY-LAYOUT",
		"R-RECEIVED-MBS-INFORMATION-LAYOUT",
		"R-SNSSAI-TIME-VALIDITY-RECURRENCE-LAYOUT",
		"R-SNSSAI-TIME-VALIDITY-WINDOW-LAYOUT",
	}
	for _, id := range wantLayouts {
		if !capableLayoutIDs[id] {
			t.Errorf("layout %s is not encode-capable", id)
		}
	}
	wireTestedBlocks := []string{
		"R-5GMM-TNAN-INFORMATION-LAYOUT#tngf-id-block",
		"R-5GMM-TNAN-INFORMATION-LAYOUT#ssid-block",
		"R-IPHC-CONFIGURATION-LAYOUT#additional-parameters",
		"R-5GMM-PAYLOAD-CONTAINER-LAYOUT#payload-content-block",
		"R-5GMM-PAYLOAD-CONTAINER-LAYOUT#event-notification-block",
		"R-5GMM-PAYLOAD-CONTAINER-LAYOUT#multiple-payloads-block",
		"R-ETHERNET-CONNECTION-INFORMATION-LAYOUT#vlan-tag-id-block",
		"R-MBS-SECURITY-KEYS-SET-LAYOUT#mtk",
		"R-5GMM-PAGING-RESTRICTION-LAYOUT#masks-block",
		"R-5GMM-SOR-LOCATION-VALIDITY-LAYOUT#tac-list-block",
		"R-SNSSAI-TIME-VALIDITY-WINDOW-LAYOUT#recurrence",
		"R-SNSSAI-TIME-VALIDITY-RECURRENCE-LAYOUT#recurrence-end-time",
	}
	for _, key := range wireTestedBlocks {
		if !capableBlockKeys[key] {
			t.Errorf("wire/direct-layout-tested block %s is not classified encode-capable", key)
		}
	}
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
