package nascodec

import (
	"fmt"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

func (s *Schema) oneofMemberFields(oneof protoreflect.OneofDescriptor, md protoreflect.MessageDescriptor) ([]*Field, error) {
	out := make([]*Field, 0, oneof.Fields().Len())
	for i := 0; i < oneof.Fields().Len(); i++ {
		mfd := oneof.Fields().Get(i)
		f, ok := s.fieldByNameOf(md, mfd.Name())
		if !ok {
			return nil, &Error{Code: ErrInvalidDescriptor, Offset: -1, MessageTy: string(md.FullName()),
				Message: "oneof member has no field metadata: " + string(mfd.Name())}
		}
		out = append(out, f)
	}
	return out, nil
}

// oneofMemberLayoutRule returns the element layout that owns a selected
// message member. A field-level layout is more specific than the message's
// value layout. A nil rule means the member is decoded/encoded by its value
// field plan.
func (s *Schema) oneofMemberLayoutRule(step LayoutStep, f *Field) (*Rule, error) {
	if f == nil || f.Desc.Kind() != protoreflect.MessageKind {
		return nil, nil
	}
	id := step.ElementLayoutRuleID
	if id == "" {
		id = f.Meta.ElementLayoutRuleID
	}
	if id == "" {
		id = s.messageValueLayoutRuleID(f.Desc.Message())
	}
	if id == "" {
		return nil, nil
	}
	rule, ok := s.rules[id]
	if !ok {
		return nil, newError(ErrInvalidDescriptor, "element layout rule %q is referenced but not registered", id)
	}
	if rule.Kind != ruleKindElementLayout || rule.ElementLayout == nil {
		return nil, newError(ErrInvalidDescriptor, "rule %q is referenced as an element layout but is not one", id)
	}
	if err := s.checkRuleExecutable(rule); err != nil {
		return nil, err
	}
	return rule, nil
}

// oneofMessageMemberMayConsume reports whether the selected message member's
// value can consume every remaining octet passed to it. A message with a fixed
// value width or a self-delimiting layout is bounded; a variable value-plan
// message is conservatively treated as consuming.
func (s *Schema) oneofMessageMemberMayConsume(step LayoutStep, f *Field) bool {
	if f == nil || f.Desc.Kind() != protoreflect.MessageKind {
		return false
	}
	rule, err := s.oneofMemberLayoutRule(step, f)
	if err != nil {
		return true
	}
	if rule != nil {
		return s.layoutRuleMayConsumeRemaining(rule, map[string]bool{})
	}
	if _, fixed := s.fixedMessageValueOctets(f.Desc.Message()); fixed {
		return false
	}
	return true
}

// oneofVariantMayConsumeRemaining conservatively reports whether any member
// of the oneof can consume every remaining octet. The analysis is independent
// of which member a condition will select, so a consuming path on any member
// marks the whole variant as potentially consuming.
func (s *Schema) oneofVariantMayConsumeRemaining(step LayoutStep, md protoreflect.MessageDescriptor, visiting map[string]bool) bool {
	oneof := md.Oneofs().ByName(protoreflect.Name(step.Field))
	if oneof == nil {
		return true
	}
	for i := 0; i < oneof.Fields().Len(); i++ {
		f, ok := s.fieldByNameOf(md, oneof.Fields().Get(i).Name())
		if !ok {
			return true
		}
		switch f.Desc.Kind() {
		case protoreflect.MessageKind:
			rule, err := s.oneofMemberLayoutRule(step, f)
			if err != nil {
				return true
			}
			if rule != nil {
				if s.layoutRuleMayConsumeRemaining(rule, visiting) {
					return true
				}
			} else if _, fixed := s.fixedMessageValueOctets(f.Desc.Message()); !fixed {
				return true
			}
		case protoreflect.BytesKind:
			if f.Meta.BitWidth == nil {
				return true
			}
		default:
			if f.Meta.BitOctet == nil || f.Meta.BitWidth == nil {
				return true
			}
		}
	}
	return false
}

func (s *Schema) selectedOneofMemberForEncode(oneof protoreflect.OneofDescriptor, md protoreflect.MessageDescriptor, msg protoreflect.Message, ctx *evalContext, e *layoutEncoder, step LayoutStep) (*Field, error) {
	selected := msg.WhichOneof(oneof)
	if selected == nil {
		return nil, &Error{Code: ErrMissingMandatory, Offset: -1, MessageTy: string(md.FullName()),
			Message: "oneof value has no selected member"}
	}
	f, ok := s.fieldByNameOf(md, selected.Name())
	if !ok {
		return nil, &Error{Code: ErrInvalidDescriptor, Offset: -1, MessageTy: string(md.FullName()),
			Message: "selected oneof member has no field metadata"}
	}
	if err := s.validateOneofDiscriminatorForEncode(f, md, msg, ctx, e, step); err != nil {
		return nil, err
	}
	if f.Condition != nil && f.Condition.Condition != nil {
		applies, satisfied, err := s.evaluateConditionForOperation(f, msg, ctx, false)
		if err != nil {
			return nil, annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
		if applies && !satisfied {
			return nil, &Error{Code: ErrConditionViolation, RuleID: f.Condition.ID, Field: string(f.Desc.Name()), Offset: -1,
				MessageTy: string(md.FullName()), Message: "selected oneof member contradicts its conditional-presence rule"}
		}
	}
	if f.Meta.Discriminator == nil && (f.Condition == nil || f.Condition.Condition == nil) && f.Meta.DelegationRuleID != "" {
		if err := s.checkFallbackSelection(oneof, md, msg, ctx); err != nil {
			return nil, err
		}
	}
	if f.Meta.DelegationRuleID != "" {
		if err := s.checkRuleExecutable(f.Delegation); err != nil {
			return nil, annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
	}
	if f.Meta.Discriminator == nil && (f.Condition == nil || f.Condition.Condition == nil) && f.Meta.DelegationRuleID == "" {
		return nil, &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
			Message: "oneof member has no discriminator, condition or delegated boundary"}
	}
	return f, nil
}

func (s *Schema) checkFallbackSelection(oneof protoreflect.OneofDescriptor, md protoreflect.MessageDescriptor, msg protoreflect.Message, ctx *evalContext) error {
	members, err := s.oneofMemberFields(oneof, md)
	if err != nil {
		return err
	}
	for _, m := range members {
		if m.Meta.Discriminator != nil {
			if m.Meta.DiscriminatorSourceField == "" || m.Meta.DiscriminatorSourceKind == discriminatorSourceWireTypeOctet {
				continue
			}
			_, value, available, err := s.oneofDiscriminatorSource(m, md, msg, ctx)
			if err != nil {
				return err
			}
			if available && int64(*m.Meta.Discriminator) == value {
				return &Error{Code: ErrOneofSelection, Field: string(m.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
					Message: "fallback oneof member selected while a typed member matches the discriminator"}
			}
			continue
		}
		if m.Condition != nil && m.Condition.Condition != nil {
			applies, satisfied, err := s.evaluateConditionForOperation(m, msg, ctx, false)
			if err != nil {
				return err
			}
			if applies && satisfied {
				return &Error{Code: ErrOneofSelection, Field: string(m.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
					Message: "fallback oneof member selected while another member satisfies its condition"}
			}
		}
	}
	return nil
}

func (s *Schema) validateOneofDiscriminatorForEncode(f *Field, md protoreflect.MessageDescriptor, msg protoreflect.Message, ctx *evalContext, e *layoutEncoder, step LayoutStep) error {
	if f == nil || f.Meta.Discriminator == nil {
		return nil
	}
	kind := f.Meta.DiscriminatorSourceKind
	switch kind {
	case discriminatorSourceWireTypeOctet:
		if f.Meta.DiscriminatorSourceField != "" {
			return &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: "wire-type discriminator source declares a field"}
		}
		return s.checkWrittenOneofDiscriminator(f, md, e, step.Field)
	case discriminatorSourceSiblingField, discriminatorSourceEmbeddedIEI, discriminatorSourceAncestorField:
		if f.Meta.DiscriminatorSourceField == "" {
			return &Error{Code: ErrInvalidDescriptor, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: "oneof discriminator source kind declares no source field"}
		}
		_, value, available, err := s.oneofDiscriminatorSource(f, md, msg, ctx)
		if err != nil {
			return err
		}
		if !available || int64(*f.Meta.Discriminator) != value {
			return &Error{Code: ErrOneofSelection, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("selected oneof member %s does not match its discriminator", string(f.Desc.Name()))}
		}
		return nil
	case 0:
		if f.Meta.DiscriminatorSourceField == "" {
			return s.checkWrittenOneofDiscriminator(f, md, e, step.Field)
		}
		_, value, available, err := s.oneofDiscriminatorSource(f, md, msg, ctx)
		if err != nil {
			return err
		}
		if !available || int64(*f.Meta.Discriminator) != value {
			return &Error{Code: ErrOneofSelection, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("selected oneof member %s does not match its discriminator", string(f.Desc.Name()))}
		}
		return nil
	default:
		return &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
			Message: fmt.Sprintf("oneof discriminator source kind %d is not implemented", kind)}
	}
}

func (s *Schema) checkWrittenOneofDiscriminator(f *Field, md protoreflect.MessageDescriptor, e *layoutEncoder, oneofField string) error {
	if e == nil {
		return &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
			Message: "oneof discriminator requires a live layout encoder"}
	}
	value, ok := e.writtenOneofDiscriminators[oneofField]
	if !ok {
		return &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
			Message: "oneof member has a discriminator value but the layout wrote no discriminator octet"}
	}
	if value != uint64(*f.Meta.Discriminator) {
		return &Error{Code: ErrOneofSelection, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
			Message: fmt.Sprintf("selected oneof member %s does not match the written discriminator", string(f.Desc.Name()))}
	}
	return nil
}

func (s *Schema) oneofDiscriminatorSource(f *Field, md protoreflect.MessageDescriptor, msg protoreflect.Message, ctx *evalContext) (protoreflect.FieldDescriptor, int64, bool, error) {
	switch f.Meta.DiscriminatorSourceKind {
	case 0, discriminatorSourceSiblingField, discriminatorSourceEmbeddedIEI:
		fd := md.Fields().ByName(protoreflect.Name(f.Meta.DiscriminatorSourceField))
		if fd == nil {
			return nil, 0, false, &Error{Code: ErrInvalidDescriptor, Field: f.Meta.DiscriminatorSourceField, Offset: -1, MessageTy: string(md.FullName()),
				Message: "oneof discriminator source field does not exist"}
		}
		return fd, fieldNumeric(msg, fd), fieldValueAvailable(msg, fd), nil
	case discriminatorSourceAncestorField:
		if f.Meta.DiscriminatorSourceMessage == "" {
			return nil, 0, false, &Error{Code: ErrInvalidDescriptor, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: "ancestor discriminator source message is empty"}
		}
		ancestorMD, err := s.resolveMessage(f.Meta.DiscriminatorSourceMessage)
		if err != nil {
			return nil, 0, false, err
		}
		instance, present, reachable, err := s.resolveMessageInstance(f.Meta.DiscriminatorSourceMessage, msg, ctx)
		if err != nil {
			return nil, 0, false, err
		}
		if !reachable {
			return nil, 0, false, &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: "oneof discriminator ancestor message is not reachable in the active scope"}
		}
		fd := ancestorMD.Fields().ByName(protoreflect.Name(f.Meta.DiscriminatorSourceField))
		if fd == nil {
			return nil, 0, false, &Error{Code: ErrInvalidDescriptor, Field: f.Meta.DiscriminatorSourceField, Offset: -1, MessageTy: string(md.FullName()),
				Message: "oneof discriminator source field does not exist in the ancestor message"}
		}
		if !present {
			return fd, 0, false, nil
		}
		return fd, fieldNumeric(instance, fd), fieldValueAvailable(instance, fd), nil
	case discriminatorSourceWireTypeOctet:
		return nil, 0, false, nil
	default:
		return nil, 0, false, &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
			Message: fmt.Sprintf("oneof discriminator source kind %d is not implemented", f.Meta.DiscriminatorSourceKind)}
	}
}

func (s *Schema) encodeLayoutDiscriminator(step LayoutStep, md protoreflect.MessageDescriptor, msg protoreflect.Message, e *layoutEncoder, ctx *evalContext) error {
	oneof := md.Oneofs().ByName(protoreflect.Name(step.Field))
	if oneof == nil {
		return &Error{Code: ErrInvalidDescriptor, Offset: -1, MessageTy: string(md.FullName()),
			Message: "discriminator-octet step references an unknown oneof " + step.Field}
	}
	selected := msg.WhichOneof(oneof)
	if selected == nil {
		return &Error{Code: ErrMissingMandatory, Offset: -1, MessageTy: string(md.FullName()),
			Message: "discriminator octet requires a selected oneof member"}
	}
	f, ok := s.fieldByNameOf(md, selected.Name())
	if !ok || f.Meta.Discriminator == nil {
		return &Error{Code: ErrUnsupportedRule, Field: string(selected.Name()), Offset: -1, MessageTy: string(md.FullName()),
			Message: "selected oneof member has no discriminator value for a discriminator octet"}
	}
	n := int(step.Octets)
	if n <= 0 {
		return &Error{Code: ErrInvalidDescriptor, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
			Message: "discriminator octet width must be positive"}
	}
	value := uint64(*f.Meta.Discriminator)
	if n < 8 && value >= uint64(1)<<uint(8*n) {
		return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
			Message: fmt.Sprintf("discriminator value %d does not fit the %d-octet step", value, n)}
	}
	e.writeUintCursor(value, n)
	if e.writtenOneofDiscriminators == nil {
		e.writtenOneofDiscriminators = map[string]uint64{}
	}
	e.writtenOneofDiscriminators[step.Field] = value
	return nil
}

// A terminal message variant can start in the low bits of the octet
// containing its sibling discriminator. Length-selected type 1 IEs use
// sharedOneofs instead and must not consume this octet a second time.
func (s *Schema) variantSuffixMask(step LayoutStep, md protoreflect.MessageDescriptor, f *Field, rule *Rule, cursor int) (byte, error) {
	if !step.SharesDiscriminatorOctet {
		return 0, nil
	}
	source, ok := s.fieldByNameOf(md, protoreflect.Name(f.Meta.DiscriminatorSourceField))
	if !ok || f.Meta.DiscriminatorSourceKind != discriminatorSourceSiblingField ||
		source.Meta.BitOctet == nil || int(*source.Meta.BitOctet) != cursor || cursor < 1 ||
		source.Meta.BitMSB == nil || *source.Meta.BitMSB != 8 ||
		source.Meta.BitWidth == nil || *source.Meta.BitWidth == 0 || *source.Meta.BitWidth >= 8 ||
		rule == nil || len(rule.ElementLayout.Steps) == 0 {
		return 0, newError(ErrUnsupportedRule, "cannot locate shared discriminator for %s", f.Desc.FullName())
	}
	bits := 8 - *source.Meta.BitWidth
	first := rule.ElementLayout.Steps[0]
	start, ok := s.fieldByNameOf(f.Desc.Message(), protoreflect.Name(first.Field))
	if !ok || first.Kind != layoutStepField || start.Meta.BitOctet == nil || *start.Meta.BitOctet != 1 ||
		start.Meta.BitMSB == nil || *start.Meta.BitMSB != bits {
		return 0, newError(ErrInvalidDescriptor, "variant %s does not continue the discriminator octet", f.Desc.FullName())
	}
	return byte(1<<bits - 1), nil
}

func (s *Schema) encodeOneofVariant(step LayoutStep, md protoreflect.MessageDescriptor, msg protoreflect.Message, e *layoutEncoder, ctx *evalContext, terminal bool) error {
	oneof := md.Oneofs().ByName(protoreflect.Name(step.Field))
	if oneof == nil {
		return &Error{Code: ErrInvalidDescriptor, Offset: -1, MessageTy: string(md.FullName()),
			Message: "one-of-variant step references an unknown oneof " + step.Field}
	}
	f, err := s.selectedOneofMemberForEncode(oneof, md, msg, ctx, e, step)
	if err != nil {
		return err
	}
	if state, ok := e.sharedOneofs[step.Field]; ok {
		delete(e.sharedOneofs, step.Field)
		return s.encodeSharedOneofVariant(step, md, msg, f, e, ctx, state)
	}
	namedBounded := e.hasNamedPending(step.Field) || step.LengthFromField != ""
	captureLen := 0
	switch f.Desc.Kind() {
	case protoreflect.MessageKind:
		if err := s.checkIEExecutable(f.Desc.Message()); err != nil {
			return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
		memberRule, err := s.oneofMemberLayoutRule(step, f)
		if err != nil {
			return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
		if s.oneofMessageMemberMayConsume(step, f) && !terminal && !namedBounded {
			return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
				Message: "oneof message member may consume remaining octets and the step is not terminal or named-length bounded"}
		}
		member := msg.Get(f.Desc).Message()
		var value []byte
		if memberRule != nil {
			value, err = s.encodeLayout(memberRule, f.Desc.Message(), member, ctx)
		} else {
			value, err = s.encodeMessageValue(f.Desc.Message(), member, ctx)
		}
		if err != nil {
			return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
		if err := validateValueOctets(f, len(value)); err != nil {
			return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
		captureLen = len(value)
		if terminal && !namedBounded && step.SharesDiscriminatorOctet {
			mask, err := s.variantSuffixMask(step, md, f, memberRule, e.cursor)
			if err != nil {
				return err
			}
			if len(value) == 0 || value[0]&^mask != 0 {
				return newError(ErrInvalidMessage, "variant %s cannot share its first octet", f.Desc.FullName())
			}
			e.data[e.cursor-1] = e.data[e.cursor-1]&^mask | value[0]
			value = value[1:]
		}
		e.appendBytes(value)
	case protoreflect.BytesKind:
		if f.Meta.BitWidth != nil {
			width, start, hasStart, err := fixedBytesLayoutShape(f)
			if err != nil {
				return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
			}
			if err := validateValueOctets(f, width); err != nil {
				return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
			}
			raw := msg.Get(f.Desc).Bytes()
			if len(raw) != width {
				return &Error{Code: ErrInvalidLength, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
					Message: fmt.Sprintf("oneof bytes member carries %d octets, contract declares %d", len(raw), width)}
			}
			if hasStart {
				e.writeBytesAt(start, raw)
			} else {
				e.appendBytes(raw)
			}
			captureLen = width
			break
		}
		if f.Meta.BitOctet != nil {
			return &Error{Code: ErrInvalidDescriptor, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: "oneof bytes member declares bit_octet without bit_width"}
		}
		if !terminal && !namedBounded {
			return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
				Message: "unframed oneof bytes member is not terminal or length-delimited"}
		}
		raw := msg.Get(f.Desc).Bytes()
		if err := validateValueOctets(f, len(raw)); err != nil {
			return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
		e.appendBytes(raw)
		captureLen = len(raw)
	case protoreflect.EnumKind, protoreflect.BoolKind,
		protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
		protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind,
		protoreflect.Uint32Kind, protoreflect.Fixed32Kind, protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		if f.Meta.BitOctet == nil || f.Meta.BitWidth == nil {
			return &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: "oneof scalar member has no bit coordinates"}
		}
		if f.LengthDeriv != nil {
			return &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: "length-derived oneof scalar members are not implemented"}
		}
		v, err := s.valueFieldEncodeValue(f, msg, ctx)
		if err != nil {
			return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
		if err := validateScalarRange(f, v); err != nil {
			return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
		octet := int(*f.Meta.BitOctet)
		msb := 8
		if f.Meta.BitMSB != nil {
			msb = int(*f.Meta.BitMSB)
		}
		e.writeBits(octet, msb, int(*f.Meta.BitWidth), v)
		span, err := layoutScalarEncodedOctets(f)
		if err != nil {
			return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
		captureLen = span
	default:
		return &Error{Code: ErrUnsupportedFormat, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
			Message: "oneof member kind is not implemented"}
	}
	if err := s.validatePlainLengthSource(md, msg, step, captureLen); err != nil {
		return err
	}
	e.captureLayoutField(step.Field, captureLen)
	if e.writtenOneofDiscriminators != nil {
		delete(e.writtenOneofDiscriminators, step.Field)
	}
	return nil
}

func (s *Schema) decodeLayoutDiscriminator(step LayoutStep, md protoreflect.MessageDescriptor, d *layoutDecoder) error {
	n := int(step.Octets)
	if n <= 0 {
		return &Error{Code: ErrInvalidDescriptor, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "discriminator octet width must be positive"}
	}
	if d.cursor+n > d.limit {
		return &Error{Code: ErrTruncated, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "discriminator octet exceeds the available element octets"}
	}
	var value uint64
	for i := 0; i < n; i++ {
		value = value<<8 | uint64(d.data[d.cursor+i])
	}
	if d.pendingOneofDiscriminators == nil {
		d.pendingOneofDiscriminators = map[string]uint64{}
	}
	d.pendingOneofDiscriminators[step.Field] = value
	d.cursor += n
	if d.cursor > d.maxEnd {
		d.maxEnd = d.cursor
	}
	return nil
}

func (s *Schema) selectOneofMemberForDecode(step LayoutStep, oneof protoreflect.OneofDescriptor, md protoreflect.MessageDescriptor, msg protoreflect.Message, d *layoutDecoder, ctx *evalContext) (*Field, bool, error) {
	members, err := s.oneofMemberFields(oneof, md)
	if err != nil {
		return nil, false, err
	}
	if d != nil && d.pendingOneofDiscriminators != nil {
		if value, ok := d.pendingOneofDiscriminators[step.Field]; ok {
			delete(d.pendingOneofDiscriminators, step.Field)
			var found *Field
			count := 0
			for _, f := range members {
				if f.Meta.Discriminator != nil && uint64(*f.Meta.Discriminator) == value {
					found = f
					count++
				}
			}
			if count == 1 {
				return found, false, nil
			}
			if count > 1 {
				return nil, false, &Error{Code: ErrOneofSelection, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
					Message: fmt.Sprintf("discriminator octet %d matches multiple oneof members", value)}
			}
			fallback, fallbackCount := fallbackOneofMember(members)
			if fallbackCount == 1 {
				return fallback, true, nil
			}
			if fallbackCount > 1 {
				return nil, false, &Error{Code: ErrOneofSelection, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
					Message: fmt.Sprintf("discriminator octet %d matches no declared member and multiple fallback members are declared", value)}
			}
			return nil, false, &Error{Code: ErrOneofSelection, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("discriminator octet %d matches no declared or fallback oneof member", value)}
		}
	}

	var candidate *Field
	count := 0
	for _, f := range members {
		if f.Meta.Discriminator == nil {
			continue
		}
		kind := f.Meta.DiscriminatorSourceKind
		if f.Meta.DiscriminatorSourceField == "" {
			if kind == 0 || kind == discriminatorSourceWireTypeOctet {
				continue
			}
			return nil, false, &Error{Code: ErrInvalidDescriptor, Field: string(f.Desc.Name()), Offset: -1, MessageTy: string(md.FullName()),
				Message: "oneof discriminator source kind declares no source field"}
		}
		_, value, available, err := s.oneofDiscriminatorSource(f, md, msg, ctx)
		if err != nil {
			return nil, false, err
		}
		if available && int64(*f.Meta.Discriminator) == value {
			candidate = f
			count++
		}
	}
	if count == 1 {
		return candidate, false, nil
	}
	if count > 1 {
		return nil, false, &Error{Code: ErrOneofSelection, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
			Message: "oneof discriminator matches multiple members"}
	}

	candidate = nil
	count = 0
	for _, f := range members {
		if f.Condition == nil || f.Condition.Condition == nil {
			continue
		}
		applies, satisfied, err := s.evaluateConditionForOperation(f, msg, ctx, true)
		if err != nil {
			return nil, false, annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
		if applies && satisfied {
			candidate = f
			count++
		}
	}
	if count == 1 {
		return candidate, false, nil
	}
	if count > 1 {
		return nil, false, &Error{Code: ErrOneofSelection, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
			Message: "multiple oneof members satisfy their conditional-presence rules"}
	}

	candidate, count = fallbackOneofMember(members)
	if count == 1 {
		return candidate, true, nil
	}
	if count > 1 {
		return nil, false, &Error{Code: ErrOneofSelection, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
			Message: "multiple fallback oneof members are declared"}
	}
	return nil, false, nil
}

func fallbackOneofMember(members []*Field) (*Field, int) {
	var candidate *Field
	count := 0
	for _, f := range members {
		if f.Meta.Discriminator != nil {
			continue
		}
		if f.Condition != nil && f.Condition.Condition != nil {
			continue
		}
		if f.Meta.DelegationRuleID != "" {
			candidate = f
			count++
		}
	}
	return candidate, count
}

func (s *Schema) decodeOneofVariant(step LayoutStep, md protoreflect.MessageDescriptor, msg protoreflect.Message, d *layoutDecoder, ctx *evalContext, terminal bool) error {
	oneof := md.Oneofs().ByName(protoreflect.Name(step.Field))
	if oneof == nil {
		return &Error{Code: ErrInvalidDescriptor, Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "one-of-variant step references an unknown oneof " + step.Field}
	}
	selected, fallback, err := s.selectOneofMemberForDecode(step, oneof, md, msg, d, ctx)
	if err != nil {
		return err
	}
	if selected == nil {
		return &Error{Code: ErrOneofSelection, Offset: d.cursor, MessageTy: string(md.FullName()), Field: step.Field,
			Message: "no declared oneof member matches the discriminator or condition on the wire"}
	}
	if selected.Meta.DelegationRuleID != "" {
		if err := s.checkRuleExecutable(selected.Delegation); err != nil {
			return annotate(err, func(e *Error) { e.Field = string(selected.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
	} else if fallback {
		return &Error{Code: ErrUnsupportedRule, Field: string(selected.Desc.Name()), Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "fallback oneof member has no delegated boundary"}
	}
	if state, ok := d.sharedOneofs[step.Field]; ok {
		delete(d.sharedOneofs, step.Field)
		return s.decodeSharedOneofVariant(step, md, msg, selected, d, ctx, state)
	}
	switch selected.Desc.Kind() {
	case protoreflect.MessageKind:
		if err := s.checkIEExecutable(selected.Desc.Message()); err != nil {
			return annotate(err, func(e *Error) { e.Field = string(selected.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
		return s.decodeOneofMessageMember(step, md, selected, msg, d, ctx, terminal)
	case protoreflect.BytesKind:
		return s.decodeOneofBytesMember(step, md, selected, msg, d, terminal)
	default:
		return s.decodeOneofScalarMember(step, md, selected, msg, d)
	}
}

func (s *Schema) decodeOneofMessageMember(step LayoutStep, md protoreflect.MessageDescriptor, f *Field, msg protoreflect.Message, d *layoutDecoder, ctx *evalContext, terminal bool) error {
	n, haveLength := d.consumeNamedLength(step.Field)
	if !haveLength && step.LengthFromField != "" {
		length, ok, err := s.layoutLengthFromField(md, msg, step.LengthFromField)
		if err != nil {
			return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
		if !ok {
			return &Error{Code: ErrMissingMandatory, Field: step.LengthFromField, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "oneof member length source has not been decoded"}
		}
		n, haveLength = length, true
	}
	rule, err := s.oneofMemberLayoutRule(step, f)
	if err != nil {
		return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
	}
	mayConsume := s.oneofMessageMemberMayConsume(step, f)
	if haveLength {
		if n < 0 || d.cursor+n > d.limit {
			return &Error{Code: ErrInvalidLength, Field: string(f.Desc.Name()), Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("oneof member length %d exceeds the available %d octets", n, d.limit-d.cursor)}
		}
		return s.decodeOneofMessageSub(step, md, f, msg, d, ctx, rule, d.cursor, n)
	}
	// Resolve a contract-fixed child boundary before treating a terminal
	// oneof variant as consuming the rest of its enclosing container. A
	// terminal variant can still be followed by sibling elements in an outer
	// repeated-element layout; "terminal" is local to this layout program.
	if !step.SharesDiscriminatorOctet {
		if rule == nil {
			width, fixed := s.fixedMessageValueOctets(f.Desc.Message())
			if fixed {
				if d.cursor+width > d.limit {
					return &Error{Code: ErrTruncated, Field: string(f.Desc.Name()), Offset: d.cursor, MessageTy: string(md.FullName()),
						Message: "fixed oneof message member exceeds the available octets"}
				}
				return s.decodeOneofMessageSub(step, md, f, msg, d, ctx, nil, d.cursor, width)
			}
		} else if !mayConsume {
			member := dynamicpb.NewMessage(f.Desc.Message())
			consumed, err := s.decodeLayout(rule, f.Desc.Message(), member, d.data[d.cursor:d.limit], ctx)
			if err != nil {
				return err
			}
			if err := validateValueOctets(f, consumed); err != nil {
				return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
			}
			msg.Set(f.Desc, protoreflect.ValueOfMessage(member))
			d.cursor += consumed
			if d.cursor > d.maxEnd {
				d.maxEnd = d.cursor
			}
			return nil
		}
	}
	if terminal {
		start := d.cursor
		if step.SharesDiscriminatorOctet {
			if _, err := s.variantSuffixMask(step, md, f, rule, start); err != nil {
				return err
			}
			start--
		}
		return s.decodeOneofMessageSub(step, md, f, msg, d, ctx, rule, start, d.limit-start)
	}
	if mayConsume {
		return &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "oneof message member may consume remaining octets and the step is not terminal or length-delimited"}
	}
	if rule != nil {
		member := dynamicpb.NewMessage(f.Desc.Message())
		consumed, err := s.decodeLayout(rule, f.Desc.Message(), member, d.data[d.cursor:d.limit], ctx)
		if err != nil {
			return err
		}
		if err := validateValueOctets(f, consumed); err != nil {
			return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
		msg.Set(f.Desc, protoreflect.ValueOfMessage(member))
		d.cursor += consumed
		if d.cursor > d.maxEnd {
			d.maxEnd = d.cursor
		}
		return nil
	}
	return &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: d.cursor, MessageTy: string(md.FullName()),
		Message: "variable oneof message member has no length boundary"}
}

func (s *Schema) decodeOneofMessageSub(step LayoutStep, md protoreflect.MessageDescriptor, f *Field, msg protoreflect.Message, d *layoutDecoder, ctx *evalContext, rule *Rule, offset, n int) error {
	if n < 0 || offset+n > d.limit {
		return &Error{Code: ErrInvalidLength, Field: string(f.Desc.Name()), Offset: offset, MessageTy: string(md.FullName()),
			Message: "oneof message member length exceeds the available octets"}
	}
	sub := d.data[offset : offset+n]
	member := dynamicpb.NewMessage(f.Desc.Message())
	if rule != nil {
		consumed, err := s.decodeLayout(rule, f.Desc.Message(), member, sub, ctx)
		if err != nil {
			return err
		}
		if consumed != n {
			return &Error{Code: ErrInvalidLength, Field: string(f.Desc.Name()), Offset: offset, MessageTy: string(md.FullName()),
				Message: "oneof member value does not fill its declared boundary"}
		}
	} else {
		if err := s.decodeMessageValue(f.Desc.Message(), member, sub, ctx); err != nil {
			return err
		}
	}
	if err := validateValueOctets(f, n); err != nil {
		return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
	}
	msg.Set(f.Desc, protoreflect.ValueOfMessage(member))
	d.cursor = offset + n
	if d.cursor > d.maxEnd {
		d.maxEnd = d.cursor
	}
	return nil
}

func (s *Schema) decodeOneofBytesMember(step LayoutStep, md protoreflect.MessageDescriptor, f *Field, msg protoreflect.Message, d *layoutDecoder, terminal bool) error {
	n, haveLength := d.consumeNamedLength(step.Field)
	if !haveLength && step.LengthFromField != "" {
		length, ok, err := s.layoutLengthFromField(md, msg, step.LengthFromField)
		if err != nil {
			return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
		if !ok {
			return &Error{Code: ErrMissingMandatory, Field: step.LengthFromField, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "oneof bytes length source has not been decoded"}
		}
		n, haveLength = length, true
	}
	if f.Meta.BitWidth != nil {
		width, start, hasStart, err := fixedBytesLayoutShape(f)
		if err != nil {
			return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
		if err := validateValueOctets(f, width); err != nil {
			return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
		if haveLength && n != width {
			return &Error{Code: ErrInvalidLength, Field: string(f.Desc.Name()), Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("declared oneof bytes length %d differs from the fixed width %d", n, width)}
		}
		var startOctet int
		if hasStart {
			startOctet = start
			if start-1+width > d.limit {
				return &Error{Code: ErrTruncated, Field: string(f.Desc.Name()), Offset: start - 1, MessageTy: string(md.FullName()),
					Message: "oneof fixed bytes member exceeds the available octets"}
			}
		} else {
			startOctet = d.cursor + 1
			if d.cursor+width > d.limit {
				return &Error{Code: ErrTruncated, Field: string(f.Desc.Name()), Offset: d.cursor, MessageTy: string(md.FullName()),
					Message: "oneof fixed bytes member exceeds the available octets"}
			}
		}
		raw := append([]byte(nil), d.data[startOctet-1:startOctet-1+width]...)
		msg.Set(f.Desc, protoreflect.ValueOfBytes(raw))
		end := startOctet - 1 + width
		if end > d.cursor {
			d.cursor = end
		}
		if end > d.maxEnd {
			d.maxEnd = end
		}
		return nil
	}
	if f.Meta.BitOctet != nil {
		return &Error{Code: ErrInvalidDescriptor, Field: string(f.Desc.Name()), Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "oneof bytes member declares bit_octet without bit_width"}
	}
	if !haveLength {
		if !terminal {
			return &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "unframed oneof bytes member is not terminal or length-delimited"}
		}
		n = d.limit - d.cursor
	}
	if n < 0 || d.cursor+n > d.limit {
		return &Error{Code: ErrInvalidLength, Field: string(f.Desc.Name()), Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "oneof bytes length exceeds the available octets"}
	}
	if err := validateValueOctets(f, n); err != nil {
		return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
	}
	raw := append([]byte(nil), d.data[d.cursor:d.cursor+n]...)
	msg.Set(f.Desc, protoreflect.ValueOfBytes(raw))
	d.cursor += n
	if d.cursor > d.maxEnd {
		d.maxEnd = d.cursor
	}
	return nil
}

func (s *Schema) decodeOneofScalarMember(step LayoutStep, md protoreflect.MessageDescriptor, f *Field, msg protoreflect.Message, d *layoutDecoder) error {
	if f.Meta.BitOctet == nil || f.Meta.BitWidth == nil {
		return &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "oneof scalar member has no bit coordinates"}
	}
	if f.LengthDeriv != nil {
		return &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "length-derived oneof scalar members are not implemented"}
	}
	n, haveLength := d.consumeNamedLength(step.Field)
	if !haveLength && step.LengthFromField != "" {
		length, ok, err := s.layoutLengthFromField(md, msg, step.LengthFromField)
		if err != nil {
			return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
		if !ok {
			return &Error{Code: ErrMissingMandatory, Field: step.LengthFromField, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "oneof scalar length source has not been decoded"}
		}
		n, haveLength = length, true
	}
	if haveLength {
		span, err := layoutScalarEncodedOctets(f)
		if err != nil {
			return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
		}
		if n != span {
			return &Error{Code: ErrInvalidLength, Field: string(f.Desc.Name()), Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("declared oneof scalar length %d differs from the %d-octet span", n, span)}
		}
	}
	octet := int(*f.Meta.BitOctet)
	msb := 8
	if f.Meta.BitMSB != nil {
		msb = int(*f.Meta.BitMSB)
	}
	width := int(*f.Meta.BitWidth)
	start := bitOffset(octet, msb)
	if start+width > bitCapacity(d.limit) {
		return &Error{Code: ErrTruncated, Field: string(f.Desc.Name()), Offset: start / 8, MessageTy: string(md.FullName()),
			Message: "oneof scalar member exceeds the available octets"}
	}
	value, err := readBits(d.data, octet, msb, width)
	if err != nil {
		return err
	}
	if err := s.setScalar(msg, f.Desc, value); err != nil {
		return err
	}
	if err := validateValueRange(f, value); err != nil {
		return annotate(err, func(e *Error) { e.Field = string(f.Desc.Name()); e.MessageTy = string(md.FullName()) })
	}
	end := (start + width + 7) / 8
	if end > d.cursor {
		d.cursor = end
	}
	if end > d.maxEnd {
		d.maxEnd = end
	}
	return nil
}
