package nascodec

import (
	"fmt"
	"unicode/utf8"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

// valuePlanOneofGroup describes a real ProtoBuf oneof that is part of a
// value-plan message. The members are encoded or decoded as one selected
// variant at the group's position in the field plan.
type valuePlanOneofGroup struct {
	oneof    protoreflect.OneofDescriptor
	members  []*Field
	terminal bool
}

func (s *Schema) valuePlanOneofGroups(md protoreflect.MessageDescriptor, plan []*Field) (map[protoreflect.FullName]*valuePlanOneofGroup, error) {
	groups := make(map[protoreflect.FullName]*valuePlanOneofGroup)
	for i, f := range plan {
		if f.Meta.DecoderOnly {
			continue
		}
		oneof := f.Desc.ContainingOneof()
		if oneof == nil || oneof.IsSynthetic() {
			continue
		}
		if _, ok := groups[oneof.FullName()]; ok {
			continue
		}
		members, err := s.oneofMemberFields(oneof, md)
		if err != nil {
			return nil, err
		}
		order := f.Meta.EncodingOrder
		for _, m := range members {
			memberOrder := m.Meta.EncodingOrder
			if (order == nil) != (memberOrder == nil) || (order != nil && *order != *memberOrder) {
				return nil, &Error{Code: ErrUnsupportedRule, Field: string(oneof.Name()), Offset: -1, MessageTy: string(md.FullName()),
					Message: "value-plan oneof members declare different encoding orders"}
			}
		}
		terminal := true
		for j := i + 1; j < len(plan); j++ {
			next := plan[j]
			if next.Meta.DecoderOnly {
				continue
			}
			if next.Desc.ContainingOneof() == oneof {
				continue
			}
			terminal = false
			break
		}
		groups[oneof.FullName()] = &valuePlanOneofGroup{oneof: oneof, members: members, terminal: terminal}
	}
	return groups, nil
}

func valuePlanFieldTerminal(plan []*Field, index int) bool {
	for j := index + 1; j < len(plan); j++ {
		if plan[j].Meta.DecoderOnly {
			continue
		}
		return false
	}
	return true
}

func valuePlanOneofHasWireType(group *valuePlanOneofGroup) bool {
	for _, m := range group.members {
		if m.Meta.Discriminator == nil {
			continue
		}
		if m.Meta.DiscriminatorSourceKind == discriminatorSourceWireTypeOctet ||
			(m.Meta.DiscriminatorSourceKind == 0 && m.Meta.DiscriminatorSourceField == "") {
			return true
		}
	}
	return false
}

// valueOneofSelectionRequired reports whether the oneof must have a selected
// member when the ProtoBuf message currently has none. Discriminator-selected
// and unqualified members make a selection mandatory. A member with a
// conditional-presence rule makes a selection mandatory only when that rule
// applies and is satisfied. A delegated fallback member may be absent.
func (s *Schema) valueOneofSelectionRequired(group *valuePlanOneofGroup, md protoreflect.MessageDescriptor, msg protoreflect.Message, ctx *evalContext, decode bool) (bool, error) {
	for _, m := range group.members {
		if m.Meta.DecoderOnly {
			continue
		}
		if m.Condition != nil && m.Condition.Condition != nil {
			applies, satisfied, err := s.evaluateConditionForOperation(m, msg, ctx, decode)
			if err != nil {
				return false, err
			}
			if applies && satisfied {
				return true, nil
			}
			continue
		}
		if m.Meta.DelegationRuleID != "" && m.Meta.Discriminator == nil {
			continue
		}
		return true, nil
	}
	return false, nil
}

func (s *Schema) validateMessageValueOctets(md protoreflect.MessageDescriptor, n int) error {
	im, ok := s.ieMeta[md.FullName()]
	if !ok {
		return nil
	}
	if im.ValueMinOctets != nil && n < int(*im.ValueMinOctets) {
		return &Error{Code: ErrInvalidLength, MessageTy: string(md.FullName()), Offset: -1,
			Message: fmt.Sprintf("value part is %d octets, minimum is %d", n, *im.ValueMinOctets)}
	}
	if im.ValueMaxOctets != nil && n > int(*im.ValueMaxOctets) {
		return &Error{Code: ErrInvalidLength, MessageTy: string(md.FullName()), Offset: -1,
			Message: fmt.Sprintf("value part is %d octets, maximum is %d", n, *im.ValueMaxOctets)}
	}
	return nil
}

func (s *Schema) checkSkippedConditionalBits(md protoreflect.MessageDescriptor, msg protoreflect.Message, plan []*Field, data []byte, totalBits int, skipped []*Field) error {
	if totalBits <= 0 {
		return nil
	}
	covered := make([]bool, totalBits)
	cover := func(start, end int) {
		if start < 0 {
			start = 0
		}
		if end > totalBits {
			end = totalBits
		}
		for i := start; i < end; i++ {
			covered[i] = true
		}
	}
	if wm, ok := s.wireMeta[md.FullName()]; ok {
		for _, region := range wm.FixedBitRegions {
			start := bitOffset(int(region.BitOctet), int(region.BitMSB))
			if start >= totalBits {
				continue
			}
			cover(start, start+int(region.BitWidth))
		}
	}
	skippedSet := make(map[*Field]bool, len(skipped))
	for _, f := range skipped {
		skippedSet[f] = true
	}
	for _, f := range plan {
		if f.Meta.DecoderOnly || skippedSet[f] || f.Meta.BitOctet == nil || f.Meta.BitWidth == nil {
			continue
		}
		if oneof := f.Desc.ContainingOneof(); oneof != nil && !oneof.IsSynthetic() {
			selected := msg.WhichOneof(oneof)
			if selected == nil || selected.FullName() != f.Desc.FullName() {
				continue
			}
		}
		msb := 8
		if f.Meta.BitMSB != nil {
			msb = int(*f.Meta.BitMSB)
		}
		start := bitOffset(int(*f.Meta.BitOctet), msb)
		cover(start, start+int(*f.Meta.BitWidth))
	}
	for _, f := range skipped {
		msb := 8
		if f.Meta.BitMSB != nil {
			msb = int(*f.Meta.BitMSB)
		}
		start := bitOffset(int(*f.Meta.BitOctet), msb)
		width := int(*f.Meta.BitWidth)
		for bit := start; bit < start+width && bit < totalBits; bit++ {
			if bit < 0 || covered[bit] {
				continue
			}
			if data[bit/8]&(1<<uint(7-bit%8)) != 0 {
				return &Error{Code: ErrConditionViolation, RuleID: f.Condition.ID, Field: string(f.Desc.Name()), Offset: bit / 8, MessageTy: string(md.FullName()),
					Message: "conditional field carries non-zero bits although its condition is false"}
			}
		}
	}
	return nil
}

type valueLengthCheck struct {
	field        *Field
	ruleID       string
	messageTy    string
	startBit     int
	widthBits    int
	declared     uint64
	includesSelf bool
	measure      int32
	constant     uint32
}

func (s *Schema) newValueLengthCheck(f *Field, md protoreflect.MessageDescriptor, msg protoreflect.Message, declared uint64, startBit, widthBits int) (valueLengthCheck, error) {
	if f.LengthDeriv == nil || f.LengthDeriv.LengthDeriv == nil {
		return valueLengthCheck{}, &Error{Code: ErrInvalidDescriptor, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
			Message: "length-derived field has no derivation rule"}
	}
	if err := s.checkRuleExecutable(f.LengthDeriv); err != nil {
		return valueLengthCheck{}, annotate(err, func(err *Error) { err.Field = string(f.Desc.Name()); err.MessageTy = string(md.FullName()) })
	}
	if f.LengthWidth != nil || f.Meta.LengthWidthRuleID != "" || f.LengthDeriv.LengthDeriv.LengthWidthRuleID != "" {
		return valueLengthCheck{}, &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), RuleID: f.LengthDeriv.ID, Offset: -1, MessageTy: string(md.FullName()),
			Message: "value-plan length-derived scalar with a length-width rule is not supported"}
	}
	measure, err := s.effectiveLengthMeasure(f.LengthDeriv, msg)
	if err != nil {
		return valueLengthCheck{}, annotate(err, func(err *Error) { err.Field = string(f.Desc.Name()); err.MessageTy = string(md.FullName()) })
	}
	if measure.measure != lengthMeasureFollowingOctetsInElement && measure.measure != lengthMeasureConstantOctets {
		return valueLengthCheck{}, &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), RuleID: f.LengthDeriv.ID, Offset: -1, MessageTy: string(md.FullName()),
			Message: "value-plan length derivation only supports following-octets and constant measures"}
	}
	if widthBits <= 0 || widthBits > 64 || startBit%8 != 0 || widthBits%8 != 0 {
		return valueLengthCheck{}, &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), RuleID: f.LengthDeriv.ID, Offset: -1, MessageTy: string(md.FullName()),
			Message: "value-plan length-derived scalar requires an octet-aligned bit range of at most eight octets"}
	}
	return valueLengthCheck{
		field:        f,
		ruleID:       f.LengthDeriv.ID,
		messageTy:    string(md.FullName()),
		startBit:     startBit,
		widthBits:    widthBits,
		declared:     declared,
		includesSelf: measure.includesSelf,
		measure:      measure.measure,
		constant:     measure.constantOctets,
	}, nil
}

func (c valueLengthCheck) validate(totalBits int) error {
	base := uint64(c.startBit)
	widthBits := uint64(c.widthBits)
	widthOctets := widthBits / 8
	var expected uint64
	switch c.measure {
	case lengthMeasureFollowingOctetsInElement:
		if c.includesSelf {
			if c.declared < widthOctets {
				return &Error{Code: ErrInvalidLength, Field: string(c.field.Desc.Name()), RuleID: c.ruleID, Offset: -1, MessageTy: c.messageTy,
					Message: "inclusive length is smaller than the length field itself"}
			}
			if c.declared > (^uint64(0)-base)/8 {
				return &Error{Code: ErrInvalidLength, Field: string(c.field.Desc.Name()), RuleID: c.ruleID, Offset: -1, MessageTy: c.messageTy,
					Message: "inclusive length overflows the value position calculation"}
			}
			expected = base + c.declared*8
		} else {
			if c.declared > (^uint64(0)-base-widthBits)/8 {
				return &Error{Code: ErrInvalidLength, Field: string(c.field.Desc.Name()), RuleID: c.ruleID, Offset: -1, MessageTy: c.messageTy,
					Message: "length value overflows the value position calculation"}
			}
			expected = base + widthBits + c.declared*8
		}
	case lengthMeasureConstantOctets:
		if c.declared != uint64(c.constant) {
			return &Error{Code: ErrInvalidLength, Field: string(c.field.Desc.Name()), RuleID: c.ruleID, Offset: -1, MessageTy: c.messageTy,
				Message: fmt.Sprintf("length field carries %d, but the constant length rule requires %d", c.declared, c.constant)}
		}
		if c.includesSelf {
			expected = base + uint64(c.constant)*8
		} else {
			expected = base + widthBits + uint64(c.constant)*8
		}
	default:
		return &Error{Code: ErrUnsupportedRule, Field: string(c.field.Desc.Name()), RuleID: c.ruleID, Offset: -1, MessageTy: c.messageTy,
			Message: "length measure is not implemented by this engine build"}
	}
	if expected != uint64(totalBits) {
		return &Error{Code: ErrInvalidLength, Field: string(c.field.Desc.Name()), RuleID: c.ruleID, Offset: -1, MessageTy: c.messageTy,
			Message: fmt.Sprintf("length field declares %d octets, but the value structure ends at a different offset", c.declared)}
	}
	return nil
}

func (s *Schema) registerValueLengthField(f *Field, md protoreflect.MessageDescriptor, msg protoreflect.Message, ctx *evalContext, e *layoutEncoder) error {
	fd := f.Desc
	if f.Meta.BitOctet == nil || f.Meta.BitWidth == nil {
		return &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), RuleID: f.LengthDeriv.ID, Offset: -1, MessageTy: string(md.FullName()),
			Message: "value-plan length-derived scalar requires explicit bit coordinates"}
	}
	if f.Condition != nil && f.Condition.Condition != nil {
		return &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), RuleID: f.LengthDeriv.ID, Offset: -1, MessageTy: string(md.FullName()),
			Message: "conditional length-derived value field is not supported"}
	}
	if f.LengthWidth != nil || f.Meta.LengthWidthRuleID != "" ||
		(f.LengthDeriv != nil && f.LengthDeriv.LengthDeriv != nil && f.LengthDeriv.LengthDeriv.LengthWidthRuleID != "") {
		return &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), RuleID: f.LengthDeriv.ID, Offset: -1, MessageTy: string(md.FullName()),
			Message: "value-plan length-derived scalar with a length-width rule is not supported"}
	}
	if err := s.checkRuleExecutable(f.LengthDeriv); err != nil {
		return annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
	}
	measure, err := s.effectiveLengthMeasure(f.LengthDeriv, msg)
	if err != nil {
		return annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
	}
	if measure.measure != lengthMeasureFollowingOctetsInElement && measure.measure != lengthMeasureConstantOctets {
		return &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), RuleID: f.LengthDeriv.ID, Offset: -1, MessageTy: string(md.FullName()),
			Message: "value-plan length derivation only supports following-octets and constant measures"}
	}
	octet := int(*f.Meta.BitOctet)
	msb := 8
	if f.Meta.BitMSB != nil {
		msb = int(*f.Meta.BitMSB)
	}
	width := int(*f.Meta.BitWidth)
	startBit := bitOffset(octet, msb)
	if width <= 0 || width > 64 || startBit%8 != 0 || width%8 != 0 {
		return &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), RuleID: f.LengthDeriv.ID, Offset: -1, MessageTy: string(md.FullName()),
			Message: "value-plan length-derived scalar requires an octet-aligned bit range of at most eight octets"}
	}
	e.reserveBitRange(octet, msb, width)
	pending := pendingLayoutLength{
		field:        f,
		atBits:       true,
		bitStart:     startBit,
		bitWidth:     width,
		includesSelf: measure.includesSelf,
	}
	switch measure.measure {
	case lengthMeasureFollowingOctetsInElement:
		pending.kind = pendingLengthFollowing
	case lengthMeasureConstantOctets:
		pending.kind = pendingLengthConstant
		pending.constantOctets = measure.constantOctets
	}
	e.registerLayoutPendingLength(pending)
	return nil
}

func (s *Schema) valueMessageFieldLayoutRule(f *Field) (*Rule, error) {
	if f == nil || f.Desc.Kind() != protoreflect.MessageKind {
		return nil, nil
	}
	if f.ElementLayout != nil {
		if f.ElementLayout.Kind != ruleKindElementLayout || f.ElementLayout.ElementLayout == nil {
			return nil, &Error{Code: ErrInvalidDescriptor, Field: string(f.Desc.Name()), Offset: -1,
				Message: "field declares a layout rule that is not an element layout"}
		}
		if err := s.checkRuleExecutable(f.ElementLayout); err != nil {
			return nil, err
		}
		return f.ElementLayout, nil
	}
	id := s.messageValueLayoutRuleID(f.Desc.Message())
	if id == "" {
		return nil, nil
	}
	rule, ok := s.rules[id]
	if !ok {
		return nil, newError(ErrInvalidDescriptor, "layout rule %q is referenced but not registered", id)
	}
	if rule.Kind != ruleKindElementLayout || rule.ElementLayout == nil {
		return nil, newError(ErrInvalidDescriptor, "rule %q is referenced as an element layout but is not one", id)
	}
	if err := s.checkRuleExecutable(rule); err != nil {
		return nil, err
	}
	return rule, nil
}

func (s *Schema) encodeValueOneof(group *valuePlanOneofGroup, md protoreflect.MessageDescriptor, msg protoreflect.Message, ctx *evalContext, e *layoutEncoder) (bool, error) {
	if valuePlanOneofHasWireType(group) {
		return false, &Error{Code: ErrUnsupportedRule, Field: string(group.oneof.Name()), Offset: -1, MessageTy: string(md.FullName()),
			Message: "value-plan oneof with a wire-type discriminator octet is not supported"}
	}
	selectedFD := msg.WhichOneof(group.oneof)
	if selectedFD == nil {
		required, err := s.valueOneofSelectionRequired(group, md, msg, ctx, false)
		if err != nil {
			return false, err
		}
		if required {
			return false, &Error{Code: ErrMissingMandatory, Field: string(group.oneof.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: "oneof value has no selected member"}
		}
		return false, nil
	}
	selected, ok := s.fieldByNameOf(md, selectedFD.Name())
	if !ok {
		return false, &Error{Code: ErrInvalidDescriptor, Field: string(selectedFD.Name()), Offset: -1, MessageTy: string(md.FullName()),
			Message: "selected oneof member has no field metadata"}
	}
	if selected.Meta.DecoderOnly {
		return false, &Error{Code: ErrUnsupportedRule, Field: string(selected.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
			Message: "decoder-only oneof member cannot be encoded"}
	}
	step := LayoutStep{Field: string(group.oneof.Name())}
	selected, err := s.selectedOneofMemberForEncode(group.oneof, md, msg, ctx, e, step)
	if err != nil {
		return false, err
	}
	if selected == nil {
		return false, &Error{Code: ErrOneofSelection, Field: string(group.oneof.Name()), Offset: -1, MessageTy: string(md.FullName()),
			Message: "no oneof member is selected"}
	}
	return s.encodeValueOneofMember(group, md, selected, msg, ctx, e)
}

func (s *Schema) encodeValueOneofMember(group *valuePlanOneofGroup, md protoreflect.MessageDescriptor, selected *Field, msg protoreflect.Message, ctx *evalContext, e *layoutEncoder) (bool, error) {
	if selected.Delegation != nil {
		if err := s.checkRuleExecutable(selected.Delegation); err != nil {
			return false, annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
	}
	step := LayoutStep{Field: string(group.oneof.Name())}
	fd := selected.Desc
	switch fd.Kind() {
	case protoreflect.MessageKind:
		rule, err := s.oneofMemberLayoutRule(step, selected)
		if err != nil {
			return false, annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
		member := msg.Get(fd).Message()
		var value []byte
		if rule != nil {
			value, err = s.encodeLayout(rule, fd.Message(), member, ctx)
		} else {
			value, err = s.encodeMessageValue(fd.Message(), member, ctx)
		}
		if err != nil {
			return false, annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
		if err := validateValueOctets(selected, len(value)); err != nil {
			return false, annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
		if err := s.validateMessageValueOctets(fd.Message(), len(value)); err != nil {
			return false, annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
		if !group.terminal {
			if rule != nil {
				if s.layoutRuleMayConsumeRemaining(rule, map[string]bool{}) {
					return false, &Error{Code: ErrUnsupportedRule, Field: string(selected.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
						Message: "value-plan oneof message member can consume remaining octets and the oneof is not terminal"}
				}
			} else if _, fixed := s.fixedMessageValueOctets(fd.Message()); !fixed {
				return false, &Error{Code: ErrUnsupportedRule, Field: string(selected.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
					Message: "value-plan oneof message member has no fixed size and the oneof is not terminal"}
			}
		}
		e.appendBytes(value)
		return group.terminal, nil
	case protoreflect.BytesKind:
		raw := msg.Get(fd).Bytes()
		if selected.Meta.BitWidth != nil {
			width, start, hasStart, err := fixedBytesLayoutShape(selected)
			if err != nil {
				return false, annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
			}
			if err := validateValueOctets(selected, width); err != nil {
				return false, annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
			}
			if len(raw) != width {
				return false, &Error{Code: ErrInvalidLength, Field: string(selected.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
					Message: fmt.Sprintf("oneof bytes member carries %d octets, contract declares %d", len(raw), width)}
			}
			if hasStart {
				e.writeBytesAt(start, raw)
			} else {
				e.appendBytes(raw)
			}
			return group.terminal, nil
		}
		if selected.Meta.BitOctet != nil {
			return false, &Error{Code: ErrInvalidDescriptor, Field: string(selected.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: "oneof bytes member declares bit_octet without bit_width"}
		}
		if !group.terminal {
			return false, &Error{Code: ErrUnsupportedRule, Field: string(group.oneof.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: "value-plan oneof bytes member is not fixed-size and the oneof is not terminal"}
		}
		if err := validateValueOctets(selected, len(raw)); err != nil {
			return false, annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
		e.appendBytes(raw)
		return true, nil
	case protoreflect.EnumKind, protoreflect.BoolKind,
		protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
		protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind,
		protoreflect.Uint32Kind, protoreflect.Fixed32Kind, protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		if selected.Meta.BitOctet == nil || selected.Meta.BitWidth == nil {
			return false, &Error{Code: ErrUnsupportedRule, Field: string(selected.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: "oneof scalar member has no bit coordinates"}
		}
		if selected.LengthDeriv != nil {
			return false, &Error{Code: ErrUnsupportedRule, Field: string(selected.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: "length-derived oneof scalar members are not implemented"}
		}
		v, err := s.valueFieldEncodeValue(selected, msg, ctx)
		if err != nil {
			return false, annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
		if err := validateScalarRange(selected, v); err != nil {
			return false, annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
		octet := int(*selected.Meta.BitOctet)
		msb := 8
		if selected.Meta.BitMSB != nil {
			msb = int(*selected.Meta.BitMSB)
		}
		e.writeBits(octet, msb, int(*selected.Meta.BitWidth), v)
		return false, nil
	default:
		return false, &Error{Code: ErrUnsupportedRule, Field: string(selected.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
			Message: "value-plan oneof member kind is not supported"}
	}
}

func (s *Schema) encodeValueMessageField(f *Field, plan []*Field, planIndex int, md protoreflect.MessageDescriptor, msg protoreflect.Message, ctx *evalContext, e *layoutEncoder) (bool, error) {
	fd := f.Desc
	if !fieldIsPresent(msg, fd) {
		if f.Meta.Presence == presenceMandatory {
			return false, &Error{Code: ErrMissingMandatory, Field: string(fd.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: "mandatory message-typed value field is absent from the ProtoBuf message"}
		}
		return false, nil
	}
	child := msg.Get(fd).Message()
	rule, err := s.valueMessageFieldLayoutRule(f)
	if err != nil {
		return false, annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
	}
	var value []byte
	if rule != nil {
		value, err = s.encodeLayout(rule, fd.Message(), child, ctx)
	} else {
		value, err = s.encodeMessageValue(fd.Message(), child, ctx)
	}
	if err != nil {
		return false, annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
	}
	if err := validateValueOctets(f, len(value)); err != nil {
		return false, annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
	}
	if err := s.validateMessageValueOctets(fd.Message(), len(value)); err != nil {
		return false, annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
	}
	if f.Meta.BitWidth != nil {
		width := int(*f.Meta.BitWidth)
		if width%8 != 0 {
			return false, &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: "message-typed value field has a non-octet-aligned bit width"}
		}
		if len(value)*8 != width {
			return false, &Error{Code: ErrInvalidLength, Field: string(fd.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("message-typed value field encodes to %d octets, contract declares %d bits", len(value), width)}
		}
		if f.Meta.BitOctet == nil {
			return false, &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: "message-typed value field declares bit_width without bit_octet"}
		}
		msb := 8
		if f.Meta.BitMSB != nil {
			msb = int(*f.Meta.BitMSB)
		}
		if msb != 8 {
			return false, &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: "message-typed value field has a non-octet-aligned start coordinate"}
		}
		e.writeBytesAt(int(*f.Meta.BitOctet), value)
		return false, nil
	}
	if f.Meta.BitOctet != nil {
		return false, &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), Offset: -1, MessageTy: string(md.FullName()),
			Message: "message-typed value field declares bit_octet without bit_width"}
	}
	terminal := valuePlanFieldTerminal(plan, planIndex)
	if !terminal {
		if rule != nil {
			if s.layoutRuleMayConsumeRemaining(rule, map[string]bool{}) {
				return false, &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), Offset: -1, MessageTy: string(md.FullName()),
					Message: "non-repeated message-typed value field can consume remaining octets and is not terminal"}
			}
		} else if _, fixed := s.fixedMessageValueOctets(fd.Message()); !fixed {
			return false, &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: "non-repeated message-typed value field has no determinable boundary"}
		}
	}
	e.appendBytes(value)
	return terminal, nil
}

func (s *Schema) decodeValueOneof(group *valuePlanOneofGroup, md protoreflect.MessageDescriptor, msg protoreflect.Message, data []byte, dec *valueDecoder, ctx *evalContext) error {
	if valuePlanOneofHasWireType(group) {
		return &Error{Code: ErrUnsupportedRule, Field: string(group.oneof.Name()), Offset: dec.cursor, MessageTy: string(md.FullName()),
			Message: "value-plan oneof with a wire-type discriminator octet is not supported"}
	}
	d := &layoutDecoder{data: data, limit: len(data), cursor: dec.cursor}
	step := LayoutStep{Field: string(group.oneof.Name())}
	selected, fallback, err := s.selectOneofMemberForDecode(step, group.oneof, md, msg, d, ctx)
	if err != nil {
		return err
	}
	if selected == nil {
		required, err := s.valueOneofSelectionRequired(group, md, msg, ctx, true)
		if err != nil {
			return err
		}
		if required {
			return &Error{Code: ErrOneofSelection, Field: string(group.oneof.Name()), Offset: dec.cursor, MessageTy: string(md.FullName()),
				Message: "no declared oneof member matches the discriminator or condition on the wire"}
		}
		return nil
	}
	if selected.Meta.DelegationRuleID != "" {
		if err := s.checkRuleExecutable(selected.Delegation); err != nil {
			return annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
	} else if fallback {
		return &Error{Code: ErrUnsupportedRule, Field: string(selected.Desc.Name()), Offset: dec.cursor, MessageTy: string(md.FullName()),
			Message: "fallback oneof member has no delegated boundary"}
	}
	fd := selected.Desc
	switch fd.Kind() {
	case protoreflect.MessageKind:
		return s.decodeValueOneofMessageMember(group, md, selected, msg, data, dec, ctx)
	case protoreflect.BytesKind:
		return s.decodeValueOneofBytesMember(group, md, selected, msg, data, dec, ctx)
	case protoreflect.EnumKind, protoreflect.BoolKind,
		protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
		protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind,
		protoreflect.Uint32Kind, protoreflect.Fixed32Kind, protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		if selected.Meta.BitOctet == nil || selected.Meta.BitWidth == nil {
			return &Error{Code: ErrUnsupportedRule, Field: string(selected.Desc.Name()), Offset: dec.cursor, MessageTy: string(md.FullName()),
				Message: "oneof scalar member has no bit coordinates"}
		}
		if selected.LengthDeriv != nil {
			return &Error{Code: ErrUnsupportedRule, Field: string(selected.Desc.Name()), Offset: dec.cursor, MessageTy: string(md.FullName()),
				Message: "length-derived oneof scalar members are not implemented"}
		}
		octet := int(*selected.Meta.BitOctet)
		msb := 8
		if selected.Meta.BitMSB != nil {
			msb = int(*selected.Meta.BitMSB)
		}
		width := int(*selected.Meta.BitWidth)
		v, err := readBits(data, octet, msb, width)
		if err != nil {
			return annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
		if err := s.setScalar(msg, selected.Desc, v); err != nil {
			return err
		}
		if err := validateValueRange(selected, v); err != nil {
			return annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
		startBit := bitOffset(octet, msb)
		dec.noteBitEnd(startBit + width)
		if tag := (startBit + width + 7) / 8; tag > dec.cursor {
			dec.cursor = tag
		}
		return nil
	default:
		return &Error{Code: ErrUnsupportedRule, Field: string(selected.Desc.Name()), Offset: dec.cursor, MessageTy: string(md.FullName()),
			Message: "value-plan oneof member kind is not supported"}
	}
}

func (s *Schema) decodeValueOneofMessageMember(group *valuePlanOneofGroup, md protoreflect.MessageDescriptor, selected *Field, msg protoreflect.Message, data []byte, dec *valueDecoder, ctx *evalContext) error {
	step := LayoutStep{Field: string(group.oneof.Name())}
	fd := selected.Desc
	rule, err := s.oneofMemberLayoutRule(step, selected)
	if err != nil {
		return annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
	}
	start := dec.cursor
	if rule != nil {
		if !group.terminal && s.layoutRuleMayConsumeRemaining(rule, map[string]bool{}) {
			return &Error{Code: ErrUnsupportedRule, Field: string(selected.Desc.Name()), Offset: start, MessageTy: string(md.FullName()),
				Message: "value-plan oneof message member can consume remaining octets and the oneof is not terminal"}
		}
		child := dynamicpb.NewMessage(fd.Message())
		consumed, err := s.decodeLayout(rule, fd.Message(), child, data[start:], ctx)
		if err != nil {
			return annotate(addOffsetBase(err, start), func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
		if err := validateValueOctets(selected, consumed); err != nil {
			return annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
		if err := s.validateMessageValueOctets(fd.Message(), consumed); err != nil {
			return annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
		msg.Set(fd, protoreflect.ValueOfMessage(child))
		dec.cursor = start + consumed
		dec.noteBitEnd(dec.cursor * 8)
		return nil
	}
	if n, fixed := s.fixedMessageValueOctets(fd.Message()); fixed {
		if start+n > len(data) {
			return &Error{Code: ErrTruncated, Field: string(selected.Desc.Name()), Offset: start, MessageTy: string(md.FullName()),
				Message: "oneof message member is shorter than its fixed value size"}
		}
		child := dynamicpb.NewMessage(fd.Message())
		if err := s.decodeMessageValue(fd.Message(), child, data[start:start+n], ctx); err != nil {
			return annotate(addOffsetBase(err, start), func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
		if err := validateValueOctets(selected, n); err != nil {
			return annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
		if err := s.validateMessageValueOctets(fd.Message(), n); err != nil {
			return annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
		msg.Set(fd, protoreflect.ValueOfMessage(child))
		dec.cursor = start + n
		dec.noteBitEnd(dec.cursor * 8)
		return nil
	}
	if !group.terminal {
		return &Error{Code: ErrUnsupportedRule, Field: string(selected.Desc.Name()), Offset: start, MessageTy: string(md.FullName()),
			Message: "value-plan oneof message member has no fixed size and the oneof is not terminal"}
	}
	child := dynamicpb.NewMessage(fd.Message())
	if err := s.decodeMessageValue(fd.Message(), child, data[start:], ctx); err != nil {
		return annotate(addOffsetBase(err, start), func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
	}
	n := len(data) - start
	if err := validateValueOctets(selected, n); err != nil {
		return annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
	}
	if err := s.validateMessageValueOctets(fd.Message(), n); err != nil {
		return annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
	}
	msg.Set(fd, protoreflect.ValueOfMessage(child))
	dec.cursor = len(data)
	dec.noteBitEnd(dec.cursor * 8)
	return nil
}

func (s *Schema) decodeValueOneofBytesMember(group *valuePlanOneofGroup, md protoreflect.MessageDescriptor, selected *Field, msg protoreflect.Message, data []byte, dec *valueDecoder, ctx *evalContext) error {
	fd := selected.Desc
	if selected.Delegation != nil {
		if err := s.checkRuleExecutable(selected.Delegation); err != nil {
			return annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
	}
	if selected.Meta.BitWidth != nil {
		width, start, hasStart, err := fixedBytesLayoutShape(selected)
		if err != nil {
			return annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
		if hasStart {
			if start < 0 || start+width > len(data) {
				return &Error{Code: ErrTruncated, Field: string(selected.Desc.Name()), Offset: dec.cursor, MessageTy: string(md.FullName()),
					Message: "oneof bytes member is shorter than its declared width"}
			}
			raw := append([]byte(nil), data[start:start+width]...)
			if err := validateValueOctets(selected, width); err != nil {
				return annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
			}
			msg.Set(fd, protoreflect.ValueOfBytes(raw))
			dec.noteBitEnd((start + width) * 8)
			if start+width > dec.cursor {
				dec.cursor = start + width
			}
			return nil
		}
		if dec.cursor+width > len(data) {
			return &Error{Code: ErrTruncated, Field: string(selected.Desc.Name()), Offset: dec.cursor, MessageTy: string(md.FullName()),
				Message: "oneof bytes member is shorter than its declared width"}
		}
		raw := append([]byte(nil), data[dec.cursor:dec.cursor+width]...)
		if err := validateValueOctets(selected, width); err != nil {
			return annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
		}
		msg.Set(fd, protoreflect.ValueOfBytes(raw))
		dec.cursor += width
		dec.noteBitEnd(dec.cursor * 8)
		return nil
	}
	if selected.Meta.BitOctet != nil {
		return &Error{Code: ErrInvalidDescriptor, Field: string(selected.Desc.Name()), Offset: dec.cursor, MessageTy: string(md.FullName()),
			Message: "oneof bytes member declares bit_octet without bit_width"}
	}
	if !group.terminal {
		return &Error{Code: ErrUnsupportedRule, Field: string(group.oneof.Name()), Offset: dec.cursor, MessageTy: string(md.FullName()),
			Message: "value-plan oneof bytes member is not fixed-size and the oneof is not terminal"}
	}
	raw := append([]byte(nil), data[dec.cursor:]...)
	if err := validateValueOctets(selected, len(raw)); err != nil {
		return annotate(err, func(err *Error) { err.Field = string(selected.Desc.Name()); err.MessageTy = string(md.FullName()) })
	}
	msg.Set(fd, protoreflect.ValueOfBytes(raw))
	dec.cursor = len(data)
	dec.noteBitEnd(len(data) * 8)
	return nil
}

func (s *Schema) decodeValueMessageField(f *Field, plan []*Field, planIndex int, md protoreflect.MessageDescriptor, msg protoreflect.Message, data []byte, dec *valueDecoder, ctx *evalContext) error {
	fd := f.Desc
	if f.Meta.BitWidth != nil {
		width := int(*f.Meta.BitWidth)
		if width%8 != 0 {
			return &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), Offset: dec.cursor, MessageTy: string(md.FullName()),
				Message: "message-typed value field has a non-octet-aligned bit width"}
		}
		n := width / 8
		start := dec.cursor
		if f.Meta.BitOctet != nil {
			msb := 8
			if f.Meta.BitMSB != nil {
				msb = int(*f.Meta.BitMSB)
			}
			if msb != 8 {
				return &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), Offset: dec.cursor, MessageTy: string(md.FullName()),
					Message: "message-typed value field has a non-octet-aligned start coordinate"}
			}
			start = bitOffset(int(*f.Meta.BitOctet), msb) / 8
		}
		if start < 0 || start+n > len(data) {
			return &Error{Code: ErrTruncated, Field: string(fd.Name()), Offset: dec.cursor, MessageTy: string(md.FullName()),
				Message: "message-typed value field is shorter than its declared width"}
		}
		child := dynamicpb.NewMessage(fd.Message())
		if err := s.decodeMessageValue(fd.Message(), child, data[start:start+n], ctx); err != nil {
			return annotate(addOffsetBase(err, start), func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
		}
		if err := validateValueOctets(f, n); err != nil {
			return annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
		}
		if err := s.validateMessageValueOctets(fd.Message(), n); err != nil {
			return annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
		}
		msg.Set(fd, protoreflect.ValueOfMessage(child))
		dec.noteBitEnd((start + n) * 8)
		if start+n > dec.cursor {
			dec.cursor = start + n
		}
		return nil
	}
	if f.Meta.BitOctet != nil {
		return &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), Offset: dec.cursor, MessageTy: string(md.FullName()),
			Message: "message-typed value field declares bit_octet without bit_width"}
	}
	if f.Condition != nil && f.Condition.Condition != nil {
		return &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), Offset: dec.cursor, MessageTy: string(md.FullName()),
			Message: "conditional message-typed value field without bit coordinates is not supported"}
	}
	rule, err := s.valueMessageFieldLayoutRule(f)
	if err != nil {
		return annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
	}
	start := dec.cursor
	terminal := valuePlanFieldTerminal(plan, planIndex)
	if rule != nil {
		if !terminal && s.layoutRuleMayConsumeRemaining(rule, map[string]bool{}) {
			return &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), Offset: start, MessageTy: string(md.FullName()),
				Message: "non-repeated message-typed value field can consume remaining octets and is not terminal"}
		}
		child := dynamicpb.NewMessage(fd.Message())
		consumed, err := s.decodeLayout(rule, fd.Message(), child, data[start:], ctx)
		if err != nil {
			return annotate(addOffsetBase(err, start), func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
		}
		if err := validateValueOctets(f, consumed); err != nil {
			return annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
		}
		if err := s.validateMessageValueOctets(fd.Message(), consumed); err != nil {
			return annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
		}
		msg.Set(fd, protoreflect.ValueOfMessage(child))
		dec.cursor = start + consumed
		dec.noteBitEnd(dec.cursor * 8)
		return nil
	}
	if n, fixed := s.fixedMessageValueOctets(fd.Message()); fixed {
		if start+n > len(data) {
			return &Error{Code: ErrTruncated, Field: string(fd.Name()), Offset: start, MessageTy: string(md.FullName()),
				Message: "message-typed value field is shorter than its fixed value size"}
		}
		child := dynamicpb.NewMessage(fd.Message())
		if err := s.decodeMessageValue(fd.Message(), child, data[start:start+n], ctx); err != nil {
			return annotate(addOffsetBase(err, start), func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
		}
		if err := validateValueOctets(f, n); err != nil {
			return annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
		}
		if err := s.validateMessageValueOctets(fd.Message(), n); err != nil {
			return annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
		}
		msg.Set(fd, protoreflect.ValueOfMessage(child))
		dec.cursor = start + n
		dec.noteBitEnd(dec.cursor * 8)
		return nil
	}
	if !terminal {
		return &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), Offset: start, MessageTy: string(md.FullName()),
			Message: "non-repeated message-typed value field has no determinable boundary"}
	}
	child := dynamicpb.NewMessage(fd.Message())
	if err := s.decodeMessageValue(fd.Message(), child, data[start:], ctx); err != nil {
		return annotate(addOffsetBase(err, start), func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
	}
	n := len(data) - start
	if err := validateValueOctets(f, n); err != nil {
		return annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
	}
	if err := s.validateMessageValueOctets(fd.Message(), n); err != nil {
		return annotate(err, func(err *Error) { err.Field = string(fd.Name()); err.MessageTy = string(md.FullName()) })
	}
	msg.Set(fd, protoreflect.ValueOfMessage(child))
	dec.cursor = len(data)
	dec.noteBitEnd(dec.cursor * 8)
	return nil
}

func stringFieldBytes(fd protoreflect.FieldDescriptor, msg protoreflect.Message) ([]byte, error) {
	raw := []byte(msg.Get(fd).String())
	if !utf8.Valid(raw) {
		return nil, &Error{Code: ErrInvalidMessage, Field: string(fd.Name()), Offset: -1,
			Message: "string value is not valid UTF-8"}
	}
	return raw, nil
}
