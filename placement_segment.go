package nascodec

import (
	"fmt"
	"sort"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// placementSegmentFieldPlan is a field's bit range relative to the first octet
// of its Placement segment.
type placementSegmentFieldPlan struct {
	field *Field
	octet int
	msb   int
	width int
	bytes bool
}

// placementSegmentWirePlan is a compiled Placement segment. Fixed-coordinate
// segments use fields/octets; sequential segments use Element Layout steps.
type placementSegmentWirePlan struct {
	fields []*placementSegmentFieldPlan
	octets int
	steps  []LayoutStep
	fixed  bool
}

func (s *Schema) compilePlacementSegment(segment placementSegmentPlan) (*placementSegmentWirePlan, error) {
	if segment.sharesOctetWithPrevious {
		return nil, newError(ErrUnsupportedRule, "Placement segment %d shares an octet with the previous segment; cross-segment bit composition is not implemented",
			segment.number)
	}
	plan, err := compileFixedPlacementSegment(segment)
	if err == nil {
		return plan, nil
	}
	if IsCode(err, ErrInvalidDescriptor) {
		return nil, err
	}
	return s.compileSequentialPlacementSegment(segment)
}

func validatePlacementCoordinatePresence(segment placementSegmentPlan) error {
	conditionID := ""
	hasUnconditional := false
	for _, field := range segment.fields {
		if field == nil || field.Meta.BitOctet == nil || field.Meta.BitWidth == nil {
			continue
		}
		if field.Condition != nil && field.Condition.Condition != nil {
			if hasUnconditional || (conditionID != "" && conditionID != field.Condition.ID) {
				return newError(ErrUnsupportedRule, "Placement segment %d mixes independently conditional fixed-coordinate fields; segment presence cannot be inferred safely",
					segment.number)
			}
			conditionID = field.Condition.ID
			continue
		}
		if field.Meta.Presence != presenceMandatory {
			return newError(ErrUnsupportedRule, "Placement segment %d fixed-coordinate field %s has no machine-readable presence condition",
				segment.number, field.Desc.FullName())
		}
		if conditionID != "" {
			return newError(ErrUnsupportedRule, "Placement segment %d mixes conditional and unconditional fixed-coordinate fields",
				segment.number)
		}
		hasUnconditional = true
	}
	return nil
}

func compileFixedPlacementSegment(segment placementSegmentPlan) (*placementSegmentWirePlan, error) {
	if err := validatePlacementCoordinatePresence(segment); err != nil {
		return nil, err
	}
	plan := &placementSegmentWirePlan{fixed: true}
	occupied := make(map[int]bool)
	maxEnd := 0

	for _, field := range segment.fields {
		if field == nil || field.Meta.BitOctet == nil || field.Meta.BitWidth == nil {
			name := "<nil>"
			if field != nil {
				name = string(field.Desc.FullName())
			}
			return nil, newError(ErrUnsupportedRule, "placement segment %d field %s has no fixed bit coordinates", segment.number, name)
		}
		if field.Desc.IsList() || field.Desc.Kind() == protoreflect.MessageKind || field.Desc.Kind() == protoreflect.StringKind {
			return nil, newError(ErrUnsupportedRule, "placement segment %d field %s is not a fixed scalar or bytes field",
				segment.number, field.Desc.FullName())
		}
		if field.Meta.DecoderOnly || field.LengthDeriv != nil || field.Count != nil || field.Delegation != nil || field.ElementLayout != nil {
			return nil, newError(ErrUnsupportedRule, "placement segment %d field %s requires a derived, delegated, or decoder-only codec",
				segment.number, field.Desc.FullName())
		}
		if field.Meta.Presence != presenceMandatory && (field.Condition == nil || field.Condition.Condition == nil) {
			return nil, newError(ErrUnsupportedRule, "placement segment %d optional field %s has no machine-readable presence condition",
				segment.number, field.Desc.FullName())
		}
		if *field.Meta.BitOctet == 0 || *field.Meta.BitWidth == 0 {
			return nil, newError(ErrInvalidDescriptor, "placement segment %d field %s has a zero bit coordinate or width",
				segment.number, field.Desc.FullName())
		}
		msb := 8
		if field.Meta.BitMSB != nil {
			msb = int(*field.Meta.BitMSB)
		}
		width := int(*field.Meta.BitWidth)
		if msb < 1 || msb > 8 {
			return nil, newError(ErrInvalidDescriptor, "placement segment %d field %s has invalid bit_msb %d",
				segment.number, field.Desc.FullName(), msb)
		}

		isBytes := field.Desc.Kind() == protoreflect.BytesKind
		if isBytes {
			if msb != 8 || width%8 != 0 {
				return nil, newError(ErrUnsupportedRule, "placement segment %d bytes field %s must be octet-aligned",
					segment.number, field.Desc.FullName())
			}
		} else {
			switch field.Desc.Kind() {
			case protoreflect.BoolKind, protoreflect.EnumKind,
				protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
				protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind,
				protoreflect.Uint32Kind, protoreflect.Fixed32Kind,
				protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
			default:
				return nil, newError(ErrUnsupportedRule, "placement segment %d field %s has unsupported scalar kind %s",
					segment.number, field.Desc.FullName(), field.Desc.Kind())
			}
			if width > 64 {
				return nil, newError(ErrUnsupportedRule, "placement segment %d scalar field %s exceeds 64 bits",
					segment.number, field.Desc.FullName())
			}
		}

		start := bitOffset(int(*field.Meta.BitOctet), msb)
		end := start + width
		for bit := start; bit < end; bit++ {
			if occupied[bit] {
				return nil, newError(ErrInvalidDescriptor, "placement segment %d fields overlap at relative bit %d",
					segment.number, bit)
			}
			occupied[bit] = true
		}
		if end > maxEnd {
			maxEnd = end
		}
		plan.fields = append(plan.fields, &placementSegmentFieldPlan{
			field: field, octet: int(*field.Meta.BitOctet), msb: msb, width: width, bytes: isBytes,
		})
	}

	if len(plan.fields) == 0 {
		return nil, newError(ErrInvalidDescriptor, "placement segment %d has no fields", segment.number)
	}
	plan.octets = (maxEnd + 7) / 8
	for bit := 0; bit < plan.octets*8; bit++ {
		if !occupied[bit] {
			return nil, newError(ErrInvalidDescriptor, "placement segment %d leaves relative bit %d without a declared field",
				segment.number, bit)
		}
	}
	for _, field := range segment.fields {
		plan.steps = append(plan.steps, LayoutStep{Kind: layoutStepField, Field: string(field.Desc.Name())})
	}
	plan.steps = append(plan.steps, LayoutStep{Kind: layoutStepEnd})
	return plan, nil
}

func (s *Schema) compileSequentialPlacementSegment(segment placementSegmentPlan) (*placementSegmentWirePlan, error) {
	if err := validatePlacementCoordinatePresence(segment); err != nil {
		return nil, err
	}
	plan := &placementSegmentWirePlan{}
	occupied := make(map[int]bool)
	maxEnd := 0
	sawSequentialField := false
	for _, field := range segment.fields {
		if field == nil {
			continue
		}
		if field.Meta.BitOctet == nil || field.Meta.BitWidth == nil {
			sawSequentialField = true
			continue
		}
		if sawSequentialField {
			return nil, newError(ErrUnsupportedRule, "placement segment %d has bit-positioned field %s after a sequential field; mixed ordering is ambiguous",
				segment.number, field.Desc.FullName())
		}
		msb := 8
		if field.Meta.BitMSB != nil {
			msb = int(*field.Meta.BitMSB)
		}
		start := bitOffset(int(*field.Meta.BitOctet), msb)
		end := start + int(*field.Meta.BitWidth)
		for bit := start; bit < end; bit++ {
			if occupied[bit] {
				return nil, newError(ErrInvalidDescriptor, "placement segment %d fields overlap at relative bit %d", segment.number, bit)
			}
			occupied[bit] = true
		}
		if end > maxEnd {
			maxEnd = end
		}
	}
	for bit := 0; bit < maxEnd; bit++ {
		if !occupied[bit] {
			return nil, newError(ErrInvalidDescriptor, "placement segment %d leaves relative bit %d without a declared field", segment.number, bit)
		}
	}
	for i, field := range segment.fields {
		if field == nil {
			return nil, newError(ErrInvalidDescriptor, "placement segment %d contains a nil field", segment.number)
		}
		if field.Meta.DecoderOnly || field.Delegation != nil {
			return nil, newError(ErrUnsupportedRule, "placement segment %d field %s requires a delegated or decoder-only codec",
				segment.number, field.Desc.FullName())
		}
		if field.Meta.Presence != presenceMandatory && (field.Condition == nil || field.Condition.Condition == nil) {
			return nil, newError(ErrUnsupportedRule, "placement segment %d optional field %s has no machine-readable presence condition",
				segment.number, field.Desc.FullName())
		}
		hasNamedLength := segment.namedLengthTargets[field.Desc.Name()]
		for _, previous := range segment.fields[:i] {
			if previous.LengthDeriv == nil || previous.LengthDeriv.LengthDeriv == nil ||
				previous.LengthDeriv.LengthDeriv.MeasuredField == nil {
				continue
			}
			if previous.LengthDeriv.LengthDeriv.MeasuredField.Field == string(field.Desc.Name()) {
				hasNamedLength = true
				break
			}
		}
		step := LayoutStep{Field: string(field.Desc.Name())}
		switch {
		case field.LengthDeriv != nil:
			step.Kind = layoutStepLengthField
			step.LengthDerivationRuleID = field.LengthDeriv.ID
			step.LengthWidth = field.Meta.LengthIndicator
			if step.LengthWidth == lengthIndicatorNone && field.Meta.BitWidth != nil && *field.Meta.BitWidth%8 == 0 {
				step.LengthWidth = int32(*field.Meta.BitWidth / 8)
			}
			if step.LengthWidth == lengthIndicatorNone {
				if field.LengthDeriv.LengthDeriv == nil || field.LengthDeriv.LengthDeriv.LengthWidthRuleID == "" {
					return nil, newError(ErrUnsupportedRule, "placement segment %d length field %s has no declared length width",
						segment.number, field.Desc.FullName())
				}
			}
		case field.Desc.IsList():
			layout, err := s.valueMessageFieldLayoutRule(field)
			if err != nil {
				return nil, err
			}
			if layout == nil {
				return nil, newError(ErrUnsupportedRule, "placement segment %d repeated field %s has no element layout",
					segment.number, field.Desc.FullName())
			}
			step.Kind = layoutStepRepeatedElement
			step.ElementLayoutRuleID = layout.ID
			if field.Count != nil && !s.layoutRuleMayConsumeRemaining(layout, map[string]bool{}) {
				step.CountRuleID = field.Count.ID
				step.Termination = layoutTerminationElementCount
			} else {
				if !hasNamedLength {
					return nil, newError(ErrUnsupportedRule, "placement segment %d repeated field %s has no explicit count/fixed-element or named-length boundary",
						segment.number, field.Desc.FullName())
				}
				step.Termination = layoutTerminationContainerEnd
			}
		case field.Desc.Kind() == protoreflect.MessageKind:
			layout, err := s.valueMessageFieldLayoutRule(field)
			if err != nil {
				return nil, err
			}
			if layout == nil {
				return nil, newError(ErrUnsupportedRule, "placement segment %d message field %s has no executable value layout",
					segment.number, field.Desc.FullName())
			}
			if s.layoutRuleMayConsumeRemaining(layout, map[string]bool{}) && !hasNamedLength {
				return nil, newError(ErrUnsupportedRule, "placement segment %d message field %s has no explicit length boundary",
					segment.number, field.Desc.FullName())
			}
			step.Kind = layoutStepField
		case field.Desc.Kind() == protoreflect.BytesKind:
			if _, fixed := sequentialBytesFieldOctets(field); !fixed && !hasNamedLength {
				return nil, newError(ErrUnsupportedRule, "placement segment %d bytes field %s has no fixed or named-length boundary",
					segment.number, field.Desc.FullName())
			}
			step.Kind = layoutStepField
		case field.Meta.BitOctet != nil && field.Meta.BitWidth != nil:
			step.Kind = layoutStepField
		default:
			return nil, newError(ErrUnsupportedRule, "placement segment %d scalar field %s has no declared wire width",
				segment.number, field.Desc.FullName())
		}
		plan.steps = append(plan.steps, step)
	}
	if len(plan.steps) == 0 {
		return nil, newError(ErrInvalidDescriptor, "placement segment %d has no executable fields", segment.number)
	}
	plan.steps = append(plan.steps, LayoutStep{Kind: layoutStepEnd})
	return plan, nil
}

func (s *Schema) encodePlacementSegment(plan *placementSegmentWirePlan, md protoreflect.MessageDescriptor, msg protoreflect.Message, ctx *evalContext) ([]byte, error) {
	if plan == nil || !plan.fixed || plan.octets == 0 {
		return nil, newError(ErrInvalidDescriptor, "placement segment has no fixed-width wire plan")
	}
	e := &layoutEncoder{}
	for _, item := range plan.fields {
		field := item.field
		required := field.Meta.Presence == presenceMandatory
		if field.Condition != nil && field.Condition.Condition != nil {
			applies, satisfied, err := s.evaluateConditionForOperation(field, msg, ctx, false)
			if err != nil {
				return nil, annotate(err, func(e *Error) {
					e.Field = string(field.Desc.Name())
					e.MessageTy = string(md.FullName())
				})
			}
			if !applies || !satisfied {
				continue
			}
			required = true
		}
		// Segment presence is already resolved. A required implicit scalar
		// has a value even when proto3 omits its default from reflection.
		if !fieldIsPresent(msg, field.Desc) && !(required && implicitScalarValueAvailable(field.Desc)) {
			if required {
				return nil, &Error{Code: ErrMissingMandatory, Field: string(field.Desc.Name()), MessageTy: string(md.FullName()), Offset: -1,
					Message: "required Placement segment field is absent"}
			}
			continue
		}
		if item.bytes {
			raw := msg.Get(field.Desc).Bytes()
			if len(raw)*8 != item.width {
				return nil, &Error{Code: ErrInvalidLength, Field: string(field.Desc.Name()), MessageTy: string(md.FullName()), Offset: -1,
					Message: fmt.Sprintf("Placement segment bytes field has %d bits; expected %d", len(raw)*8, item.width)}
			}
			if err := validateValueOctets(field, len(raw)); err != nil {
				return nil, annotate(err, func(e *Error) { e.Field = string(field.Desc.Name()); e.MessageTy = string(md.FullName()) })
			}
			e.writeBytesAt(item.octet, raw)
			continue
		}
		value, err := s.valueFieldEncodeValue(field, msg, ctx)
		if err != nil {
			return nil, annotate(err, func(e *Error) {
				e.Field = string(field.Desc.Name())
				e.MessageTy = string(md.FullName())
			})
		}
		if err := validateScalarRange(field, value); err != nil {
			return nil, annotate(err, func(e *Error) { e.Field = string(field.Desc.Name()) })
		}
		e.writeBits(item.octet, item.msb, item.width, value)
	}
	e.ensureOctets(plan.octets)
	return append([]byte(nil), e.data[:plan.octets]...), nil
}

func (s *Schema) placementPlansForMessage(md protoreflect.MessageDescriptor) []*placementPlan {
	plans := make([]*placementPlan, 0)
	for key, plan := range s.placementPlans {
		if key.message == md.FullName() && !s.placementCoveredBySequentialLayout(plan) {
			plans = append(plans, plan)
		}
	}
	sort.Slice(plans, func(i, j int) bool { return plans[i].rule.ID < plans[j].rule.ID })
	return plans
}

// placementCoveredBySequentialLayout reports whether an Element Layout
// already describes the complete Placement trailer in wire order. The layout
// remains authoritative for field boundaries and optional-tail handling.
func flattenPlacementLayoutSteps(steps []LayoutStep) []LayoutStep {
	flat := make([]LayoutStep, 0, len(steps))
	for _, step := range steps {
		if step.Kind == layoutStepConditionalBlock {
			flat = append(flat, flattenPlacementLayoutSteps(step.Steps)...)
			continue
		}
		flat = append(flat, step)
	}
	return flat
}

func (s *Schema) placementCoveredBySequentialLayout(plan *placementPlan) bool {
	if plan == nil || (plan.anchorField == nil && plan.anchorOneof == nil) || len(plan.segments) == 0 {
		return false
	}
	for _, rule := range s.rules {
		if rule.ElementLayout == nil || rule.ElementLayout.ElementMessage != string(plan.message.FullName()) {
			continue
		}
		steps := flattenPlacementLayoutSteps(rule.ElementLayout.Steps)
		for i, step := range steps {
			anchorMatches := plan.anchorField != nil && step.Field == string(plan.anchorField.Desc.Name())
			if plan.anchorOneof != nil {
				anchorMatches = step.Kind == layoutStepOneofVariant && step.Field == string(plan.anchorOneof.Name())
			}
			if !anchorMatches {
				continue
			}
			j := i + 1
			covered := true
			for _, segment := range plan.segments {
				if segment.sharesOctetWithPrevious {
					covered = false
					break
				}
				for _, field := range segment.fields {
					if j >= len(steps) {
						covered = false
						break
					}
					next := steps[j]
					if next.Field != string(field.Desc.Name()) ||
						(next.Kind != layoutStepField && next.Kind != layoutStepRepeatedElement && next.Kind != layoutStepLengthField) {
						covered = false
						break
					}
					j++
				}
				if !covered {
					break
				}
			}
			if covered && j < len(steps) && steps[j].Kind == layoutStepEnd {
				return true
			}
		}
	}
	return false
}

func placementFieldSet(plans []*placementPlan) map[protoreflect.Name]bool {
	fields := make(map[protoreflect.Name]bool)
	for _, plan := range plans {
		for name := range plan.fields {
			fields[name] = true
		}
	}
	return fields
}

func placementPlanMatchesFieldAnchor(md protoreflect.MessageDescriptor, plan *placementPlan, fieldName string) bool {
	if fieldName == "" {
		return false
	}
	if plan.anchorField != nil && fieldName == string(plan.anchorField.Desc.Name()) {
		return true
	}
	if plan.anchorOneof == nil {
		return false
	}
	field := md.Fields().ByName(protoreflect.Name(fieldName))
	return field != nil && field.ContainingOneof() == plan.anchorOneof
}

func layoutStepsContainPlacementAnchor(md protoreflect.MessageDescriptor, steps []LayoutStep, plan *placementPlan) bool {
	for _, step := range steps {
		switch step.Kind {
		case layoutStepField, layoutStepRepeatedElement:
			if placementPlanMatchesFieldAnchor(md, plan, step.Field) {
				return true
			}
		case layoutStepOneofVariant:
			if plan.anchorOneof != nil && step.Field == string(plan.anchorOneof.Name()) {
				return true
			}
		case layoutStepConditionalBlock:
			if layoutStepsContainPlacementAnchor(md, step.Steps, plan) {
				return true
			}
		}
	}
	return false
}

func (s *Schema) validatePlacementLayoutAnchors(md protoreflect.MessageDescriptor, steps []LayoutStep) error {
	for _, plan := range s.placementPlansForMessage(md) {
		if !layoutStepsContainPlacementAnchor(md, steps, plan) {
			return &Error{Code: ErrInvalidDescriptor, RuleID: plan.rule.ID, MessageTy: string(md.FullName()), Offset: -1,
				Message: "Placement anchor is not present in the message Element Layout"}
		}
	}
	return nil
}

func (s *Schema) hasPlacementAfterAnchor(md protoreflect.MessageDescriptor, fieldAnchor, oneofAnchor string) bool {
	for _, plan := range s.placementPlansForMessage(md) {
		if placementPlanMatchesFieldAnchor(md, plan, fieldAnchor) ||
			(plan.anchorOneof != nil && oneofAnchor != "" && string(plan.anchorOneof.Name()) == oneofAnchor) {
			return true
		}
	}
	return false
}

func (s *Schema) encodePlacementAfterAnchorMode(md protoreflect.MessageDescriptor, fieldAnchor, oneofAnchor string, msg protoreflect.Message, ctx *evalContext, e *layoutEncoder, placementSegmentMode bool) error {
	if placementSegmentMode {
		return nil
	}
	return s.encodePlacementAfterLayoutAnchor(md, fieldAnchor, oneofAnchor, msg, ctx, e)
}

func (s *Schema) decodePlacementAfterLayoutAnchorMode(md protoreflect.MessageDescriptor, fieldAnchor, oneofAnchor string, msg protoreflect.Message, d *layoutDecoder, ctx *evalContext, placementSegmentMode bool) error {
	if placementSegmentMode {
		return nil
	}
	return s.decodePlacementAfterLayoutAnchor(md, fieldAnchor, oneofAnchor, msg, d, ctx)
}

func (s *Schema) decodePlacementAfterLayoutAnchor(md protoreflect.MessageDescriptor, fieldAnchor, oneofAnchor string, msg protoreflect.Message, d *layoutDecoder, ctx *evalContext) error {
	for _, plan := range s.placementPlansForMessage(md) {
		matches := placementPlanMatchesFieldAnchor(md, plan, fieldAnchor) ||
			(plan.anchorOneof != nil && oneofAnchor != "" && string(plan.anchorOneof.Name()) == oneofAnchor)
		if matches && plan.anchorOneof != nil && fieldAnchor != "" {
			field := md.Fields().ByName(protoreflect.Name(fieldAnchor))
			matches = field != nil && msg.WhichOneof(plan.anchorOneof) == field
		}
		if !matches {
			continue
		}
		for _, segment := range plan.segments {
			// The enclosing element length delimits a single optional trailer:
			// zero remaining octets means absent; otherwise decode it strictly.
			read := false
			var err error
			read, err = s.placementSegmentPresentForDecode(segment, md, msg, ctx)
			if err != nil {
				return annotate(err, func(e *Error) { e.RuleID = plan.rule.ID; e.MessageTy = string(md.FullName()) })
			}
			if !read {
				continue
			}
			wirePlan, err := s.compilePlacementSegment(segment)
			if err != nil {
				return annotate(err, func(e *Error) { e.RuleID = plan.rule.ID; e.MessageTy = string(md.FullName()) })
			}
			base := d.baseOctet
			d.baseOctet = d.cursor
			err = s.decodeLayoutStepsMode(wirePlan.steps, md, msg, d, ctx, false, true)
			d.baseOctet = base
			if err != nil {
				return annotate(err, func(e *Error) { e.RuleID = plan.rule.ID; e.MessageTy = string(md.FullName()) })
			}
		}
	}
	return nil
}

func (s *Schema) encodePlacementAfterLayoutAnchor(md protoreflect.MessageDescriptor, fieldAnchor, oneofAnchor string, msg protoreflect.Message, ctx *evalContext, e *layoutEncoder) error {
	for _, plan := range s.placementPlansForMessage(md) {
		matches := placementPlanMatchesFieldAnchor(md, plan, fieldAnchor) ||
			(plan.anchorOneof != nil && oneofAnchor != "" && string(plan.anchorOneof.Name()) == oneofAnchor)
		if matches && plan.anchorOneof != nil && fieldAnchor != "" {
			field := md.Fields().ByName(protoreflect.Name(fieldAnchor))
			matches = field != nil && msg.WhichOneof(plan.anchorOneof) == field
		}
		if !matches {
			continue
		}
		for _, segment := range plan.segments {
			emit, err := s.placementSegmentPresentForEncode(segment, md, msg, ctx)
			if err != nil {
				return annotate(err, func(e *Error) { e.RuleID = plan.rule.ID; e.MessageTy = string(md.FullName()) })
			}
			if !emit {
				continue
			}
			wirePlan, err := s.compilePlacementSegment(segment)
			if err != nil {
				return annotate(err, func(e *Error) { e.RuleID = plan.rule.ID; e.MessageTy = string(md.FullName()) })
			}
			base := e.baseOctet
			e.baseOctet = e.cursor
			ended, err := s.encodeLayoutStepsMode(wirePlan.steps, md, msg, e, ctx, false, true)
			e.baseOctet = base
			if err != nil {
				return annotate(err, func(e *Error) { e.RuleID = plan.rule.ID; e.MessageTy = string(md.FullName()) })
			}
			if !ended {
				return &Error{Code: ErrInvalidDescriptor, RuleID: plan.rule.ID, MessageTy: string(md.FullName()), Offset: e.cursor,
					Message: fmt.Sprintf("Placement segment %d layout has no end step", segment.number)}
			}
		}
	}
	return nil
}

func (s *Schema) encodePlacementAfterAnchor(md protoreflect.MessageDescriptor, fieldAnchor, oneofAnchor string, msg protoreflect.Message, ctx *evalContext, e *layoutEncoder) error {
	for _, plan := range s.placementPlansForMessage(md) {
		matches := placementPlanMatchesFieldAnchor(md, plan, fieldAnchor) ||
			(plan.anchorOneof != nil && oneofAnchor != "" && string(plan.anchorOneof.Name()) == oneofAnchor)
		if matches && plan.anchorOneof != nil && fieldAnchor != "" {
			field := md.Fields().ByName(protoreflect.Name(fieldAnchor))
			matches = field != nil && msg.WhichOneof(plan.anchorOneof) == field
		}
		if !matches {
			continue
		}
		for _, segment := range plan.segments {
			emit, err := s.placementSegmentPresentForEncode(segment, md, msg, ctx)
			if err != nil {
				return annotate(err, func(e *Error) { e.RuleID = plan.rule.ID; e.MessageTy = string(md.FullName()) })
			}
			if !emit {
				continue
			}
			wirePlan, err := s.compilePlacementSegment(segment)
			if err != nil {
				return annotate(err, func(e *Error) { e.RuleID = plan.rule.ID; e.MessageTy = string(md.FullName()) })
			}
			if wirePlan.fixed {
				value, err := s.encodePlacementSegment(wirePlan, md, msg, ctx)
				if err != nil {
					return annotate(err, func(e *Error) { e.RuleID = plan.rule.ID; e.MessageTy = string(md.FullName()) })
				}
				e.appendBytes(value)
				continue
			}
			base := e.baseOctet
			e.baseOctet = e.cursor
			ended, err := s.encodeLayoutStepsMode(wirePlan.steps, md, msg, e, ctx, false, true)
			e.baseOctet = base
			if err != nil {
				return annotate(err, func(e *Error) { e.RuleID = plan.rule.ID; e.MessageTy = string(md.FullName()) })
			}
			if !ended {
				return &Error{Code: ErrInvalidDescriptor, RuleID: plan.rule.ID, MessageTy: string(md.FullName()), Offset: e.cursor,
					Message: fmt.Sprintf("Placement segment %d layout has no end step", segment.number)}
			}
		}
	}
	return nil
}

func (s *Schema) placementSegmentPresentForEncode(segment placementSegmentPlan, md protoreflect.MessageDescriptor, msg protoreflect.Message, ctx *evalContext) (bool, error) {
	present := false
	for _, field := range segment.fields {
		required := field.Meta.Presence == presenceMandatory
		if field.Condition != nil && field.Condition.Condition != nil {
			applies, satisfied, err := s.evaluateConditionForOperation(field, msg, ctx, false)
			if err != nil {
				return false, annotate(err, func(e *Error) {
					e.Field = string(field.Desc.Name())
					e.MessageTy = string(md.FullName())
				})
			}
			if !applies || !satisfied {
				continue
			}
			required = true
		}
		if required || fieldIsPresent(msg, field.Desc) {
			present = true
		}
	}
	return present, nil
}

func (s *Schema) decodePlacementAfterAnchor(md protoreflect.MessageDescriptor, fieldAnchor, oneofAnchor string, msg protoreflect.Message, data []byte, dec *valueDecoder, ctx *evalContext) error {
	for _, plan := range s.placementPlansForMessage(md) {
		matches := placementPlanMatchesFieldAnchor(md, plan, fieldAnchor) ||
			(plan.anchorOneof != nil && oneofAnchor != "" && string(plan.anchorOneof.Name()) == oneofAnchor)
		if matches && plan.anchorOneof != nil && fieldAnchor != "" {
			field := md.Fields().ByName(protoreflect.Name(fieldAnchor))
			matches = field != nil && msg.WhichOneof(plan.anchorOneof) == field
		}
		if !matches {
			continue
		}
		for _, segment := range plan.segments {
			read, err := s.placementSegmentPresentForDecode(segment, md, msg, ctx)
			if err != nil {
				return annotate(err, func(e *Error) { e.RuleID = plan.rule.ID; e.MessageTy = string(md.FullName()) })
			}
			if !read {
				continue
			}
			wirePlan, err := s.compilePlacementSegment(segment)
			if err != nil {
				return annotate(err, func(e *Error) { e.RuleID = plan.rule.ID; e.MessageTy = string(md.FullName()) })
			}
			if !wirePlan.fixed {
				return &Error{Code: ErrUnsupportedRule, RuleID: plan.rule.ID, MessageTy: string(md.FullName()), Offset: dec.cursor,
					Message: "sequential Placement segments require the Element Layout parent decoder"}
			}
			consumed, err := s.decodePlacementSegment(wirePlan, md, msg, data[dec.cursor:], ctx)
			if err != nil {
				return annotate(addOffsetBase(err, dec.cursor), func(e *Error) { e.RuleID = plan.rule.ID; e.MessageTy = string(md.FullName()) })
			}
			if consumed < 0 || dec.cursor+consumed > len(data) {
				return &Error{Code: ErrInvalidLength, RuleID: plan.rule.ID, MessageTy: string(md.FullName()), Offset: dec.cursor,
					Message: fmt.Sprintf("Placement segment %d consumed %d octets beyond the available value", segment.number, consumed)}
			}
			dec.cursor += consumed
			dec.noteBitEnd(dec.cursor * 8)
		}
	}
	return nil
}

func (s *Schema) placementSegmentPresentForDecode(segment placementSegmentPlan, md protoreflect.MessageDescriptor, msg protoreflect.Message, ctx *evalContext) (bool, error) {
	present := false
	ambiguous := false
	for _, field := range segment.fields {
		if field.Condition != nil && field.Condition.Condition != nil {
			applies, satisfied, err := s.evaluateConditionForOperation(field, msg, ctx, true)
			if err != nil {
				return false, annotate(err, func(e *Error) {
					e.Field = string(field.Desc.Name())
					e.MessageTy = string(md.FullName())
				})
			}
			if !applies || !satisfied {
				continue
			}
			present = true
			continue
		}
		if field.Meta.Presence == presenceMandatory {
			present = true
		} else {
			ambiguous = true
		}
	}
	if ambiguous {
		return false, &Error{Code: ErrUnsupportedRule, MessageTy: string(md.FullName()), Offset: -1,
			Message: fmt.Sprintf("Placement segment %d has optional fields without machine-readable presence conditions", segment.number)}
	}
	return present, nil
}

// placementTrailerOctetsForDecodeAfterAnchor predicts the fixed-width Placement
// tail that follows an anchor. It evaluates segment presence in order on a
// shadow message, making fields from an earlier present segment visible to
// later segment conditions without mutating the destination message.
func (s *Schema) placementTrailerOctetsForDecodeAfterAnchor(md protoreflect.MessageDescriptor, fieldAnchor, oneofAnchor string, msg protoreflect.Message, ctx *evalContext) (int, error) {
	total := 0
	for _, plan := range s.placementPlansForMessage(md) {
		matches := placementPlanMatchesFieldAnchor(md, plan, fieldAnchor) ||
			(plan.anchorOneof != nil && oneofAnchor != "" && string(plan.anchorOneof.Name()) == oneofAnchor)
		if !matches {
			continue
		}
		shadow := proto.Clone(msg.Interface()).ProtoReflect()
		shadowCtx := ctx
		if ctx != nil {
			copyCtx := *ctx
			copyCtx.scopes = append([]messageScope(nil), ctx.scopes...)
			replaced := false
			for i := len(copyCtx.scopes) - 1; i >= 0; i-- {
				if copyCtx.scopes[i].message != nil && copyCtx.scopes[i].message.Descriptor().FullName() == md.FullName() {
					copyCtx.scopes[i].message = shadow
					replaced = true
					break
				}
			}
			if !replaced {
				copyCtx.pushScope(shadow)
			}
			shadowCtx = &copyCtx
		}
		for segmentIndex, segment := range plan.segments {
			present, err := s.placementSegmentPresentForDecode(segment, md, shadow, shadowCtx)
			if err != nil {
				return 0, annotate(err, func(e *Error) { e.RuleID = plan.rule.ID; e.MessageTy = string(md.FullName()) })
			}
			if !present {
				continue
			}
			wirePlan, err := s.compilePlacementSegment(segment)
			if err != nil {
				return 0, annotate(err, func(e *Error) { e.RuleID = plan.rule.ID; e.MessageTy = string(md.FullName()) })
			}
			if !wirePlan.fixed {
				return 0, &Error{Code: ErrUnsupportedRule, RuleID: plan.rule.ID, MessageTy: string(md.FullName()), Offset: -1,
					Message: fmt.Sprintf("Placement segment %d has no fixed decode boundary before its anchor's container-end child", segment.number)}
			}
			total += wirePlan.octets
			for _, field := range segment.fields {
				needsPresence := false
				for _, later := range plan.segments[segmentIndex+1:] {
					for _, laterField := range later.fields {
						if laterField.Condition == nil || laterField.Condition.Condition == nil {
							continue
						}
						for _, binding := range laterField.Condition.Condition.Bindings {
							expr := binding.Expr
							if placementConditionReferencesField(expr, field.Desc.Name(), md.FullName(), operandKindFieldValue) {
								return 0, &Error{Code: ErrUnsupportedRule, RuleID: plan.rule.ID, Field: string(field.Desc.Name()), MessageTy: string(md.FullName()), Offset: -1,
									Message: "a later Placement segment depends on the value of an earlier field that has not yet been decoded"}
							}
							if placementConditionReferencesField(expr, field.Desc.Name(), md.FullName(), operandKindFieldPresence) {
								needsPresence = true
							}
						}
					}
				}
				if needsPresence {
					value, ok := placementShadowPresenceValue(field.Desc)
					if !ok {
						return 0, &Error{Code: ErrUnsupportedRule, RuleID: plan.rule.ID, Field: string(field.Desc.Name()), MessageTy: string(md.FullName()), Offset: -1,
							Message: "cannot represent the presence of this earlier Placement field before decoding its value"}
					}
					shadow.Set(field.Desc, value)
				}
			}
		}
	}
	return total, nil
}

func placementConditionReferencesField(expr *ConditionExpr, fieldName protoreflect.Name, message protoreflect.FullName, operandKind int32) bool {
	if expr == nil {
		return false
	}
	if expr.Operand != nil {
		op := expr.Operand
		return op.Kind == operandKind && op.Field.Field == string(fieldName) &&
			(op.Field.Message == "" || op.Field.Message == string(message))
	}
	for _, child := range expr.AllOf {
		if placementConditionReferencesField(child, fieldName, message, operandKind) {
			return true
		}
	}
	for _, child := range expr.AnyOf {
		if placementConditionReferencesField(child, fieldName, message, operandKind) {
			return true
		}
	}
	return placementConditionReferencesField(expr.Not, fieldName, message, operandKind)
}

func placementShadowPresenceValue(fd protoreflect.FieldDescriptor) (protoreflect.Value, bool) {
	switch fd.Kind() {
	case protoreflect.BoolKind:
		return protoreflect.ValueOfBool(true), true
	case protoreflect.EnumKind:
		values := fd.Enum().Values()
		for i := 0; i < values.Len(); i++ {
			if values.Get(i).Number() != 0 {
				return protoreflect.ValueOfEnum(values.Get(i).Number()), true
			}
		}
		return protoreflect.Value{}, false
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		return protoreflect.ValueOfInt32(1), true
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		return protoreflect.ValueOfInt64(1), true
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		return protoreflect.ValueOfUint32(1), true
	case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return protoreflect.ValueOfUint64(1), true
	case protoreflect.StringKind:
		return protoreflect.ValueOfString("x"), true
	case protoreflect.BytesKind:
		return protoreflect.ValueOfBytes([]byte{0}), true
	default:
		return protoreflect.Value{}, false
	}
}

func (s *Schema) decodePlacementSegment(plan *placementSegmentWirePlan, md protoreflect.MessageDescriptor, msg protoreflect.Message, data []byte, ctx *evalContext) (int, error) {
	if plan == nil || !plan.fixed || plan.octets == 0 {
		return 0, newError(ErrInvalidDescriptor, "placement segment has no fixed-width wire plan")
	}
	if len(data) < plan.octets {
		return 0, &Error{Code: ErrTruncated, MessageTy: string(md.FullName()), Offset: len(data),
			Message: fmt.Sprintf("Placement segment needs %d octets but only %d are available", plan.octets, len(data))}
	}
	for _, item := range plan.fields {
		field := item.field
		if field.Condition != nil && field.Condition.Condition != nil {
			applies, satisfied, err := s.evaluateConditionForOperation(field, msg, ctx, true)
			if err != nil {
				return 0, annotate(err, func(e *Error) {
					e.Field = string(field.Desc.Name())
					e.MessageTy = string(md.FullName())
				})
			}
			if !applies || !satisfied {
				continue
			}
		}
		if item.bytes {
			start := item.octet - 1
			end := start + item.width/8
			if end > len(data) {
				return 0, &Error{Code: ErrTruncated, Field: string(field.Desc.Name()), MessageTy: string(md.FullName()), Offset: start,
					Message: "Placement segment bytes field exceeds the segment boundary"}
			}
			raw := append([]byte(nil), data[start:end]...)
			if err := validateValueOctets(field, len(raw)); err != nil {
				return 0, annotate(err, func(e *Error) { e.Field = string(field.Desc.Name()); e.MessageTy = string(md.FullName()) })
			}
			msg.Set(field.Desc, protoreflect.ValueOfBytes(raw))
			continue
		}
		value, err := readBits(data, item.octet, item.msb, item.width)
		if err != nil {
			return 0, annotate(err, func(e *Error) {
				e.Field = string(field.Desc.Name())
				e.MessageTy = string(md.FullName())
			})
		}
		if err := s.setScalar(msg, field.Desc, value); err != nil {
			return 0, annotate(err, func(e *Error) {
				e.Field = string(field.Desc.Name())
				e.MessageTy = string(md.FullName())
			})
		}
		if err := validateValueRange(field, value); err != nil {
			return 0, annotate(err, func(e *Error) { e.Field = string(field.Desc.Name()) })
		}
	}
	return plan.octets, nil
}
