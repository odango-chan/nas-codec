package nascodec

import (
	"fmt"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

// maxDecodedRepeatedElements bounds the element count a Decode may allocate
// from a wire count field. A declared count can otherwise request an
// unbounded number of zero-length elements without consuming wire octets.
const maxDecodedRepeatedElements = 1 << 16

// maxLayoutRecursionDepth bounds nested element-layout execution. It is a
// defensive guard against a descriptor whose message/layout graph is deeper
// than any legitimate NAS value structure.
const maxLayoutRecursionDepth = 128

// layoutSequenceEndsAtStep reports whether only END steps follow index i in a
// layout step sequence. The layout interpreter stops a sequence at its first
// END step, so a step followed only by END steps is the terminal content of
// that sequence.
func layoutSequenceEndsAtStep(steps []LayoutStep, i int) bool {
	for j := i + 1; j < len(steps); j++ {
		if steps[j].Kind != layoutStepEnd {
			return false
		}
	}
	return true
}

// messageValueLayoutRuleID returns the value layout rule declared for a
// message by its nas_wire metadata, falling back to its nas_ie value layout
// rule. It returns "" when the message value is described only by field
// coordinates.
func (s *Schema) messageValueLayoutRuleID(md protoreflect.MessageDescriptor) string {
	if md == nil {
		return ""
	}
	if wm, ok := s.wireMeta[md.FullName()]; ok && wm.LayoutRuleID != "" {
		return wm.LayoutRuleID
	}
	if im, ok := s.ieMeta[md.FullName()]; ok {
		return im.ValueLayoutRuleID
	}
	return ""
}

// fixedMessageValueOctets reports a contract-fixed encoded size for a message
// value. A message with a value layout rule is not fixed by this helper: its
// layout program is authoritative for its boundary.
func (s *Schema) fixedMessageValueOctets(md protoreflect.MessageDescriptor) (int, bool) {
	if md == nil || s.messageValueLayoutRuleID(md) != "" {
		return 0, false
	}
	if wm, ok := s.wireMeta[md.FullName()]; ok && wm.ValueOctets != nil {
		return int(*wm.ValueOctets), true
	}
	if im, ok := s.ieMeta[md.FullName()]; ok &&
		im.ValueMinOctets != nil && im.ValueMaxOctets != nil &&
		*im.ValueMinOctets == *im.ValueMaxOctets {
		return int(*im.ValueMinOctets), true
	}
	return s.fixedValuePlanOctets(md)
}

// fixedValuePlanOctets reports a contract-fixed encoded size for a nested
// value-plan message. The inference is deliberately narrow: the message must
// have no element layout, no wire/IE fixed-size metadata, no ProtoBuf presence,
// no oneofs, no repeated/message/string fields, no conditions, counts, length
// derivations or placement positions, and every field must have fixed bit
// coordinates. The declared bit extent is then the contract's fixed value size.
func (s *Schema) fixedValuePlanOctets(md protoreflect.MessageDescriptor) (int, bool) {
	if md == nil || s.messageValueLayoutRuleID(md) != "" {
		return 0, false
	}
	if wm, ok := s.wireMeta[md.FullName()]; ok && wm.ValueOctets != nil {
		return 0, false
	}
	if _, ok := s.ieMeta[md.FullName()]; ok {
		return 0, false
	}
	if _, ok := s.messages[md.FullName()]; ok {
		return 0, false
	}
	if md.Oneofs().Len() > 0 {
		return 0, false
	}
	plan, err := s.fieldPlan(md)
	if err != nil || len(plan) == 0 {
		return 0, false
	}
	maxBits := 0
	for _, f := range plan {
		fd := f.Desc
		if f.Meta.DecoderOnly || fd.IsList() || fd.IsMap() ||
			fd.Kind() == protoreflect.MessageKind || fd.Kind() == protoreflect.GroupKind ||
			fd.Kind() == protoreflect.StringKind || fd.Kind() == protoreflect.FloatKind ||
			fd.Kind() == protoreflect.DoubleKind {
			return 0, false
		}
		if f.Meta.ConditionRuleID != "" || f.Meta.LengthDerivationRuleID != "" ||
			f.Meta.CountRuleID != "" || f.Meta.CountSourceField != "" ||
			f.Meta.PlacementRuleID != "" || f.Meta.VariablePosition ||
			f.Meta.LengthWidthRuleID != "" || f.Meta.WireRole != int32(WireRoleUnspecified) ||
			fd.HasPresence() || f.Meta.ValueSource != "wire" {
			return 0, false
		}
		if f.Meta.Presence == presenceOptional || f.Meta.Presence == presenceConditional {
			return 0, false
		}
		if f.Meta.BitOctet == nil || f.Meta.BitWidth == nil {
			return 0, false
		}
		msb := 8
		if f.Meta.BitMSB != nil {
			msb = int(*f.Meta.BitMSB)
		}
		if fd.Kind() == protoreflect.BytesKind && (msb != 8 || int(*f.Meta.BitWidth)%8 != 0) {
			return 0, false
		}
		if fd.Kind() != protoreflect.BytesKind && int(*f.Meta.BitWidth) > 64 {
			return 0, false
		}
		end := bitOffset(int(*f.Meta.BitOctet), msb) + int(*f.Meta.BitWidth)
		if end > maxBits {
			maxBits = end
		}
	}
	fieldBits := maxBits
	if wm, ok := s.wireMeta[md.FullName()]; ok {
		for _, region := range wm.FixedBitRegions {
			start := bitOffset(int(region.BitOctet), int(region.BitMSB))
			// A fixed region starting at or beyond the field extent is an
			// optional extension octet in the encoder/decoder contract; it
			// must not enlarge an inferred fixed value size.
			if start >= fieldBits {
				continue
			}
			end := start + int(region.BitWidth)
			if end > maxBits {
				maxBits = end
			}
		}
	}
	if maxBits == 0 {
		return 0, false
	}
	return (maxBits + 7) / 8, true
}

// layoutRuleForMessageField resolves the element layout used to encode one
// message-typed FIELD step. A step-level layout is the most specific, then a
// field-level layout, then the message's own value layout.
func (s *Schema) layoutRuleForMessageField(step LayoutStep, f *Field, md protoreflect.MessageDescriptor) (*Rule, error) {
	id := step.ElementLayoutRuleID
	if id == "" {
		id = f.Meta.ElementLayoutRuleID
	}
	if id == "" {
		id = s.messageValueLayoutRuleID(md)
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

// layoutRuleMayConsumeRemaining reports whether executing a layout program may
// consume every remaining octet passed to it. That happens for a terminal
// unframed bytes field, a container-end terminated list, or a nested message
// whose own layout can consume the remaining octets. The analysis is
// conservative: a conditional path that can consume the remainder counts as
// consuming it, because the engine refuses to guess whether the condition will
// be selected.
func (s *Schema) layoutRuleMayConsumeRemaining(rule *Rule, visiting map[string]bool) bool {
	if rule == nil || rule.ElementLayout == nil {
		return false
	}
	if visiting[rule.ID] {
		// Layout reference cycles are rejected at Load. Staying conservative
		// here keeps a malformed descriptor from being treated as bounded.
		return true
	}
	md, err := s.resolveMessage(rule.ElementLayout.ElementMessage)
	if err != nil {
		return true
	}
	visiting[rule.ID] = true
	defer delete(visiting, rule.ID)
	return s.layoutStepsMayConsumeRemaining(rule.ElementLayout.Steps, md, visiting)
}

func (s *Schema) layoutStepsMayConsumeRemaining(steps []LayoutStep, md protoreflect.MessageDescriptor, visiting map[string]bool) bool {
	for i := 0; i < len(steps); i++ {
		step := steps[i]
		switch step.Kind {
		case layoutStepLengthField:
			if step.LengthDerivationRuleID != "" {
				if rule, ok := s.rules[step.LengthDerivationRuleID]; ok && lengthRuleEstablishesBoundary(rule) {
					// A following-octets or constant measure fixes the end of
					// this element, so later content cannot consume the parent's
					// remaining octets.
					return false
				}
			}
		case layoutStepField:
			f, ok := s.fieldByNameOf(md, protoreflect.Name(step.Field))
			if !ok {
				return true
			}
			if f.Desc.IsList() {
				if f.Desc.Kind() == protoreflect.MessageKind {
					rule, err := s.repeatedLayoutElementRule(step, f)
					if err != nil || rule == nil || s.layoutRuleMayConsumeRemaining(rule, visiting) {
						return true
					}
				}
				// A repeated FIELD step without an explicit count consumes to
				// the enclosing container boundary.
				if f.Count == nil && step.CountRuleID == "" && f.Meta.CountSourceField == "" {
					return true
				}
				continue
			}
			if f.Desc.Kind() == protoreflect.BytesKind && f.Meta.BitOctet == nil && f.Meta.BitWidth == nil {
				return true
			}
			if f.Desc.Kind() == protoreflect.MessageKind {
				rule, err := s.layoutRuleForMessageField(step, f, f.Desc.Message())
				if err != nil {
					return true
				}
				if rule != nil && s.layoutRuleMayConsumeRemaining(rule, visiting) {
					return true
				}
			}
		case layoutStepRepeatedElement:
			rule, ok := s.rules[step.ElementLayoutRuleID]
			if !ok || rule.ElementLayout == nil || s.layoutRuleMayConsumeRemaining(rule, visiting) {
				return true
			}
			if step.Termination == layoutTerminationContainerEnd {
				return true
			}
		case layoutStepConditionalBlock:
			if s.layoutStepsMayConsumeRemaining(step.Steps, md, visiting) {
				return true
			}
		case layoutStepOneofVariant:
			if s.oneofVariantMayConsumeRemaining(step, md, visiting) {
				return true
			}
		}
	}
	return false
}

// encodeLayoutMessageField encodes one singular message-typed layout FIELD
// step. The child value is encoded by the very same element-layout or value
// interpreter as any other message value; the result is appended at the current
// cursor unless the field is absent and its declared condition is false.
func (s *Schema) encodeLayoutMessageField(step LayoutStep, f *Field, md protoreflect.MessageDescriptor, msg protoreflect.Message, e *layoutEncoder, ctx *evalContext, terminal bool) error {
	bounded := step.LengthFromField != "" || e.hasNamedPending(step.Field) || (terminal && e.hasEnclosingLengthBoundary())
	value, present, err := s.encodeLayoutMessageFieldBytes(step, f, md, msg, ctx, terminal, bounded)
	if err != nil {
		return err
	}
	if !present {
		return nil
	}
	if err := validateValueOctets(f, len(value)); err != nil {
		return err
	}
	if err := s.validatePlainLengthSource(md, msg, step, len(value)); err != nil {
		return err
	}
	e.appendBytes(value)
	e.captureLayoutField(step.Field, len(value))
	return nil
}

// encodeLayoutMessageFieldBytes encodes the value bytes of one message-typed
// layout field. The boolean reports whether the field contributed any bytes.
func (s *Schema) encodeLayoutMessageFieldBytes(step LayoutStep, f *Field, parentMD protoreflect.MessageDescriptor, msg protoreflect.Message, ctx *evalContext, terminal, bounded bool) ([]byte, bool, error) {
	if !fieldIsPresent(msg, f.Desc) {
		if f.Condition != nil {
			applies, satisfied, err := s.evaluateConditionForOperation(f, msg, ctx, false)
			if err != nil {
				return nil, false, annotate(err, func(e *Error) {
					e.MessageTy = string(parentMD.FullName())
					e.Field = step.Field
				})
			}
			if applies && !satisfied {
				return nil, false, &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(parentMD.FullName()),
					Message: "conditional message layout field is absent but its FIELD step is not gated by a CONDITIONAL_BLOCK"}
			}
		}
		return nil, false, &Error{Code: ErrMissingMandatory, Field: step.Field, Offset: -1, MessageTy: string(parentMD.FullName()),
			Message: "message-typed layout field is absent from the ProtoBuf message"}
	}
	childMD := f.Desc.Message()
	if err := s.checkIEExecutable(childMD); err != nil {
		return nil, false, annotate(err, func(e *Error) {
			e.MessageTy = string(parentMD.FullName())
			e.Field = step.Field
		})
	}
	rule, err := s.layoutRuleForMessageField(step, f, childMD)
	if err != nil {
		return nil, false, annotate(err, func(e *Error) {
			e.MessageTy = string(parentMD.FullName())
			e.Field = step.Field
		})
	}
	hasPlacement := s.hasPlacementAfterAnchor(parentMD, step.Field, "")
	if rule != nil && !terminal && !bounded && !hasPlacement && s.layoutRuleMayConsumeRemaining(rule, map[string]bool{}) {
		return nil, false, &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(parentMD.FullName()),
			Message: "nested message layout may consume the remaining parent octets and is followed by more layout steps"}
	}
	if rule == nil && !bounded {
		if _, fixed := s.fixedMessageValueOctets(childMD); !fixed {
			return nil, false, &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(parentMD.FullName()),
				Message: "message field boundary cannot be determined from its declared length, fixed size or element layout"}
		}
	}
	child := msg.Get(f.Desc).Message()
	var value []byte
	if rule != nil {
		value, err = s.encodeLayout(rule, childMD, child, ctx)
	} else {
		value, err = s.encodeMessageValue(childMD, child, ctx)
	}
	if err != nil {
		return nil, false, annotate(err, func(e *Error) {
			e.MessageTy = string(parentMD.FullName())
			e.Field = step.Field
		})
	}
	return value, true, nil
}

// decodeLayoutMessageField decodes one singular message-typed layout FIELD
// step. Its boundary comes from the declared length source, from a
// contract-fixed value size, or from the child's own element-layout program.
func (s *Schema) decodeLayoutMessageField(step LayoutStep, f *Field, md protoreflect.MessageDescriptor, msg protoreflect.Message, d *layoutDecoder, ctx *evalContext, terminal bool) error {
	childMD := f.Desc.Message()
	if err := s.checkIEExecutable(childMD); err != nil {
		return annotate(err, func(e *Error) {
			e.MessageTy = string(md.FullName())
			e.Field = step.Field
		})
	}

	var explicit *int
	if n, ok := d.consumeNamedLength(step.Field); ok {
		explicit = &n
	} else if step.LengthFromField != "" {
		n, ok, err := s.layoutLengthFromField(md, msg, step.LengthFromField)
		if err != nil {
			return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
		}
		if !ok {
			return &Error{Code: ErrMissingMandatory, Field: step.LengthFromField, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "length source field has not been decoded before the message field"}
		}
		explicit = &n
	}

	if explicit != nil {
		n := *explicit
		if n < 0 {
			return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "declared message length is negative"}
		}
		if d.cursor+n > d.limit {
			return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("declared message length %d exceeds the %d available octets", n, d.limit-d.cursor)}
		}
		child := dynamicpb.NewMessage(childMD)
		if err := s.decodeMessageValue(childMD, child, d.data[d.cursor:d.cursor+n], ctx); err != nil {
			return annotate(addOffsetBase(err, d.cursor), func(e *Error) {
				e.MessageTy = string(md.FullName())
				e.Field = step.Field
			})
		}
		if err := validateValueOctets(f, n); err != nil {
			return annotate(err, func(e *Error) {
				e.MessageTy = string(md.FullName())
				e.Field = step.Field
			})
		}
		msg.Set(f.Desc, protoreflect.ValueOfMessage(child))
		d.cursor += n
		if end := d.cursor * 8; end > d.maxEnd*8 {
			d.maxEnd = d.cursor
		}
		return nil
	}

	rule, err := s.layoutRuleForMessageField(step, f, childMD)
	if err != nil {
		return annotate(err, func(e *Error) {
			e.MessageTy = string(md.FullName())
			e.Field = step.Field
		})
	}
	if rule != nil {
		hasPlacement := s.hasPlacementAfterAnchor(md, step.Field, "")
		placementOctets := 0
		if !terminal && s.layoutRuleMayConsumeRemaining(rule, map[string]bool{}) {
			if !hasPlacement {
				return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
					Message: "nested message layout may consume the remaining parent octets and is followed by more layout steps"}
			}
			var err error
			placementOctets, err = s.placementTrailerOctetsForDecodeAfterAnchor(md, step.Field, "", msg, ctx)
			if err != nil {
				return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
			}
			if placementOctets > d.limit-d.cursor {
				return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
					Message: fmt.Sprintf("Placement trailer needs %d octets but only %d remain in the parent element", placementOctets, d.limit-d.cursor)}
			}
		}
		child := dynamicpb.NewMessage(childMD)
		oldLimit := d.limit
		if placementOctets > 0 {
			d.limit -= placementOctets
		}
		consumed, err := s.decodeLayout(rule, childMD, child, d.data[d.cursor:d.limit], ctx)
		d.limit = oldLimit
		if err != nil {
			return annotate(addOffsetBase(err, d.cursor), func(e *Error) {
				e.MessageTy = string(md.FullName())
				e.Field = step.Field
			})
		}
		if consumed < 0 || d.cursor+consumed > d.limit {
			return &Error{Code: ErrTruncated, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "nested message layout consumed outside the available octets"}
		}
		if err := validateValueOctets(f, consumed); err != nil {
			return annotate(err, func(e *Error) {
				e.MessageTy = string(md.FullName())
				e.Field = step.Field
			})
		}
		msg.Set(f.Desc, protoreflect.ValueOfMessage(child))
		d.cursor += consumed
		if end := d.cursor * 8; end > d.maxEnd*8 {
			d.maxEnd = d.cursor
		}
		return nil
	}
	n, fixed := s.fixedMessageValueOctets(childMD)
	if !fixed && terminal && len(d.declaredEnds) > 0 {
		// The enclosing element length is the boundary for a final nested
		// message without a fixed-size child layout.
		child := dynamicpb.NewMessage(childMD)
		if err := s.decodeMessageValue(childMD, child, d.data[d.cursor:d.limit], ctx); err != nil {
			return annotate(addOffsetBase(err, d.cursor), func(e *Error) { e.MessageTy = string(md.FullName()); e.Field = step.Field })
		}
		msg.Set(f.Desc, protoreflect.ValueOfMessage(child))
		d.cursor = d.limit
		if d.cursor > d.maxEnd {
			d.maxEnd = d.cursor
		}
		return nil
	}
	if !fixed {
		return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "message field boundary cannot be determined from its declared length, fixed size or element layout"}
	}
	if d.cursor+n > d.limit {
		return &Error{Code: ErrTruncated, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "fixed-size nested message exceeds the available octets"}
	}
	child := dynamicpb.NewMessage(childMD)
	if err := s.decodeMessageValue(childMD, child, d.data[d.cursor:d.cursor+n], ctx); err != nil {
		return annotate(addOffsetBase(err, d.cursor), func(e *Error) {
			e.MessageTy = string(md.FullName())
			e.Field = step.Field
		})
	}
	if err := validateValueOctets(f, n); err != nil {
		return annotate(err, func(e *Error) {
			e.MessageTy = string(md.FullName())
			e.Field = step.Field
		})
	}
	msg.Set(f.Desc, protoreflect.ValueOfMessage(child))
	d.cursor += n
	if end := d.cursor * 8; end > d.maxEnd*8 {
		d.maxEnd = d.cursor
	}
	return nil
}

// resolveLayoutCountRule resolves the count rule that governs a repeated layout
// FIELD step, from the step or from the repeated field's own metadata.
func (s *Schema) resolveLayoutCountRule(step LayoutStep, f *Field) (*Rule, error) {
	id := step.CountRuleID
	if id == "" && f.Count != nil {
		id = f.Count.ID
	}
	if id == "" {
		return nil, nil
	}
	rule, ok := s.rules[id]
	if !ok {
		return nil, newError(ErrInvalidDescriptor, "count rule %q is referenced but not registered", id)
	}
	if rule.Kind != ruleKindCount || rule.Count == nil {
		return nil, newError(ErrInvalidDescriptor, "rule %q is referenced as a count rule but is not one", id)
	}
	if err := s.checkRuleExecutable(rule); err != nil {
		return nil, err
	}
	return rule, nil
}

// sequentialCountFieldOctets returns the octet width of a count-derived scalar
// FIELD step that declares bit_width without an absolute bit_octet. Formal
// derived count fields are whole-octet values placed at the current cursor.
// A non-octet width or a non-octet-aligned MSB stays fail-closed.
func sequentialCountFieldOctets(f *Field) (int, bool) {
	if f == nil || f.Meta.BitOctet != nil || f.Meta.BitWidth == nil {
		return 0, false
	}
	if f.Meta.BitMSB != nil && *f.Meta.BitMSB != 8 {
		return 0, false
	}
	width := int(*f.Meta.BitWidth)
	if width <= 0 || width%8 != 0 || width/8 > 8 {
		return 0, false
	}
	return width / 8, true
}

// sequentialCountFitsWidth reports whether a non-negative count fits in n
// octets. A field that declares more than eight octets can carry any int count
// the engine can produce.
func sequentialCountFitsWidth(n int, v int) bool {
	if v < 0 {
		return false
	}
	if n >= 8 {
		return true
	}
	return uint64(v) < uint64(1)<<uint(8*n)
}

// validateSequentialCountRuleField ensures that a sequential scalar count
// field is actually the count field named by its count rule. A rule that names
// a different field or another message must not be used to derive this step.
func validateSequentialCountRuleField(rule *Rule, step LayoutStep, md protoreflect.MessageDescriptor) error {
	if rule == nil || rule.Count == nil {
		return nil
	}
	ref := rule.Count.CountField
	if ref.Field == "" {
		return &Error{Code: ErrInvalidDescriptor, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
			Message: "sequential count rule has no count field"}
	}
	if ref.Message != "" && ref.Message != string(md.FullName()) {
		return &Error{Code: ErrInvalidDescriptor, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
			Message: "sequential count rule count field belongs to another message"}
	}
	if ref.Field != step.Field {
		return &Error{Code: ErrInvalidDescriptor, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
			Message: "sequential count rule count field does not match the layout step field"}
	}
	return nil
}

// repeatedLayoutCountForEncode derives the element count a repeated FIELD step
// must emit. A declared count rule is derived from the list; a declared count
// source field supplies the count explicitly.
func (s *Schema) repeatedLayoutCountForEncode(step LayoutStep, f *Field, md protoreflect.MessageDescriptor, msg protoreflect.Message, ctx *evalContext) (int, bool, *Rule, error) {
	rule, err := s.resolveLayoutCountRule(step, f)
	if err != nil {
		return 0, false, nil, err
	}
	if rule != nil {
		derived, err := s.deriveCount(rule, msg, ctx)
		if err != nil {
			return 0, false, nil, err
		}
		if err := validateCountBounds(rule, derived); err != nil {
			return 0, false, nil, err
		}
		return derived, true, rule, nil
	}
	if f.Meta.CountSourceField != "" {
		cfd := md.Fields().ByName(protoreflect.Name(f.Meta.CountSourceField))
		if cfd == nil {
			return 0, false, nil, newError(ErrInvalidDescriptor, "count source field %q does not exist in %s", f.Meta.CountSourceField, md.FullName())
		}
		if !countSourceFieldAvailable(msg, cfd) {
			return 0, false, nil, &Error{Code: ErrMissingMandatory, Field: string(cfd.Name()), Offset: -1,
				MessageTy: string(md.FullName()), Message: "repeated field count source field is absent"}
		}
		return int(fieldNumeric(msg, cfd)), true, nil, nil
	}
	return 0, false, nil, nil
}

// repeatedLayoutCountForDecode reads the element count from the encoded count
// source field. The list is empty at this point, so the count cannot be derived
// from it.
func (s *Schema) repeatedLayoutCountForDecode(step LayoutStep, f *Field, md protoreflect.MessageDescriptor, msg protoreflect.Message) (int, bool, *Rule, error) {
	rule, err := s.resolveLayoutCountRule(step, f)
	if err != nil {
		return 0, false, nil, err
	}
	var cf FieldRef
	if rule != nil {
		cf = rule.Count.CountField
	} else if f.Meta.CountSourceField != "" {
		cf = FieldRef{Message: string(md.FullName()), Field: f.Meta.CountSourceField}
	} else {
		return 0, false, nil, nil
	}
	if rule != nil {
		if err := checkCrossMessageFieldRef(rule, "count field", cf, md.FullName()); err != nil {
			return 0, false, nil, err
		}
	}
	if cf.Message != "" && cf.Message != string(md.FullName()) {
		return 0, false, nil, &Error{Code: ErrUnsupportedRule, Field: cf.Field, Offset: -1,
			Message: fmt.Sprintf("count source field references message %s; cross-message field resolution is not implemented", cf.Message)}
	}
	cfd := md.Fields().ByName(protoreflect.Name(cf.Field))
	if cfd == nil {
		return 0, false, nil, &Error{Code: ErrInvalidDescriptor, Field: cf.Field, Offset: -1,
			Message: "count source field does not exist"}
	}
	if !countSourceFieldAvailable(msg, cfd) {
		return 0, false, nil, &Error{Code: ErrMissingMandatory, Field: string(cfd.Name()), Offset: -1,
			MessageTy: string(md.FullName()), Message: "repeated field count field is missing before the repeated list"}
	}
	count := int(fieldNumeric(msg, cfd))
	if count < 0 {
		return 0, false, nil, &Error{Code: ErrInvalidLength, Field: string(cfd.Name()), Offset: -1,
			MessageTy: string(md.FullName()), Message: "count field carries a negative element count"}
	}
	if count > maxDecodedRepeatedElements {
		return 0, false, nil, &Error{Code: ErrInvalidLength, Field: string(cfd.Name()), Offset: -1,
			MessageTy: string(md.FullName()), Message: fmt.Sprintf("count field carries %d elements, above the %d element safety limit", count, maxDecodedRepeatedElements)}
	}
	if rule != nil {
		if err := validateCountBounds(rule, count); err != nil {
			return 0, false, nil, err
		}
	}
	return count, true, rule, nil
}

// repeatedLayoutElementRule resolves the element layout of a repeated message
// FIELD step. It mirrors message-typed FIELD resolution but with the repeated
// field's element metadata as the fallback.
func (s *Schema) repeatedLayoutElementRule(step LayoutStep, f *Field) (*Rule, error) {
	id := step.ElementLayoutRuleID
	if id == "" {
		id = f.Meta.ElementLayoutRuleID
	}
	if id == "" && f.Desc.Kind() == protoreflect.MessageKind {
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

// encodeLayoutRepeatedField encodes a repeated layout FIELD step. Message
// elements use their element layout (or fixed value structure); scalar and
// bytes elements are encoded as independent values using the repeated field's
// own bit coordinates or fixed width.
func (s *Schema) encodeLayoutRepeatedField(step LayoutStep, f *Field, md protoreflect.MessageDescriptor, msg protoreflect.Message, e *layoutEncoder, ctx *evalContext, terminal bool) error {
	if step.LengthFromField != "" {
		return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
			Message: "length_from_field on a repeated layout field is not implemented"}
	}
	list := msg.Get(f.Desc).List()
	count, known, rule, err := s.repeatedLayoutCountForEncode(step, f, md, msg, ctx)
	if err != nil {
		return annotate(err, func(e *Error) {
			e.MessageTy = string(md.FullName())
			e.Field = step.Field
		})
	}
	if known && count != list.Len() {
		return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
			Message: fmt.Sprintf("count source derives %d but the list carries %d elements", count, list.Len())}
	}
	if !known && !terminal {
		return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
			Message: "repeated layout field without a declared count may consume the remaining parent octets and is followed by more layout steps"}
	}
	_ = rule
	elementRule, err := s.repeatedLayoutElementRule(step, f)
	if err != nil {
		return annotate(err, func(e *Error) {
			e.MessageTy = string(md.FullName())
			e.Field = step.Field
		})
	}
	if f.Desc.Kind() != protoreflect.MessageKind && elementRule != nil {
		return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
			Message: "element_layout_rule_id for a non-message repeated field is not implemented"}
	}
	if elementRule != nil && s.layoutRuleMayConsumeRemaining(elementRule, map[string]bool{}) {
		if !terminal {
			return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
				Message: "repeated message element layout may consume the remaining parent octets and is followed by more layout steps"}
		}
		if (known && count > 1) || (!known && list.Len() > 1) {
			return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
				Message: "repeated message element layout may consume the remaining parent octets; more than one element cannot be delimited"}
		}
	}
	total := 0
	for i := 0; i < list.Len(); i++ {
		var value []byte
		if f.Desc.Kind() == protoreflect.MessageKind {
			child := list.Get(i).Message()
			childMD := f.Desc.Message()
			if elementRule != nil {
				value, err = s.encodeLayout(elementRule, childMD, child, ctx)
			} else if _, fixed := s.fixedMessageValueOctets(childMD); fixed {
				value, err = s.encodeMessageValue(childMD, child, ctx)
			} else {
				err = &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
					Message: "repeated message field element has no element layout or fixed value structure"}
			}
		} else {
			value, err = s.encodeRepeatedScalarElement(f, list.Get(i))
		}
		if err != nil {
			return annotate(err, func(e *Error) {
				e.MessageTy = string(md.FullName())
				e.Field = step.Field
			})
		}
		if elementRule != nil && f.Desc.Kind() == protoreflect.MessageKind && len(value) == 0 && !known {
			return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: -1, MessageTy: string(md.FullName()),
				Message: "repeated message element layout encoded to zero octets; Decode could not delimit the next element"}
		}
		e.appendBytes(value)
		total += len(value)
	}
	e.captureLayoutField(step.Field, total)
	return nil
}

// decodeLayoutRepeatedField decodes a repeated layout FIELD step.
func (s *Schema) decodeLayoutRepeatedField(step LayoutStep, f *Field, md protoreflect.MessageDescriptor, msg protoreflect.Message, d *layoutDecoder, ctx *evalContext, terminal bool) error {
	declaredLength, haveLength := d.consumeNamedLength(step.Field)
	if !haveLength && step.LengthFromField != "" {
		sourceLength, ok, err := s.layoutLengthFromField(md, msg, step.LengthFromField)
		if err != nil {
			return annotate(err, func(e *Error) { e.Field = step.Field; e.MessageTy = string(md.FullName()) })
		}
		if !ok {
			return &Error{Code: ErrMissingMandatory, Field: step.LengthFromField, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "repeated field length source has not been decoded"}
		}
		declaredLength, haveLength = sourceLength, true
	}
	if haveLength {
		if declaredLength < 0 || d.cursor+declaredLength > d.limit {
			return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("declared repeated field length %d exceeds the available %d octets", declaredLength, d.limit-d.cursor)}
		}
	}
	count, known, countRule, err := s.repeatedLayoutCountForDecode(step, f, md, msg)
	if err != nil {
		return annotate(err, func(e *Error) {
			e.MessageTy = string(md.FullName())
			e.Field = step.Field
		})
	}
	if !known && !terminal && !haveLength {
		return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "repeated layout field without a declared count may consume the remaining parent octets and is followed by more layout steps"}
	}
	elementRule, err := s.repeatedLayoutElementRule(step, f)
	if err != nil {
		return annotate(err, func(e *Error) {
			e.MessageTy = string(md.FullName())
			e.Field = step.Field
		})
	}
	if f.Desc.Kind() != protoreflect.MessageKind && elementRule != nil {
		return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
			Message: "element_layout_rule_id for a non-message repeated field is not implemented"}
	}
	if elementRule != nil && s.layoutRuleMayConsumeRemaining(elementRule, map[string]bool{}) {
		if !terminal {
			return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "repeated message element layout may consume the remaining parent octets and is followed by more layout steps"}
		}
		if known && count > 1 {
			return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "repeated message element layout may consume the remaining parent octets; more than one element cannot be delimited"}
		}
	}
	list := msg.Mutable(f.Desc).List()
	oldLimit := d.limit
	declaredEnd := d.cursor
	if haveLength {
		declaredEnd = d.cursor + declaredLength
		d.limit = declaredEnd
	}
	for {
		if known && list.Len() >= count {
			break
		}
		if d.cursor >= d.limit && !known {
			break
		}
		if f.Desc.Kind() == protoreflect.MessageKind {
			childMD := f.Desc.Message()
			child := dynamicpb.NewMessage(childMD)
			var consumed int
			if elementRule != nil {
				if !terminal && s.layoutRuleMayConsumeRemaining(elementRule, map[string]bool{}) {
					return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
						Message: "repeated message element layout may consume the remaining parent octets and is followed by more layout steps"}
				}
				consumed, err = s.decodeLayout(elementRule, childMD, child, d.data[d.cursor:d.limit], ctx)
			} else if _, fixed := s.fixedMessageValueOctets(childMD); fixed {
				n, _ := s.fixedMessageValueOctets(childMD)
				if d.cursor+n > d.limit {
					return &Error{Code: ErrTruncated, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
						Message: "fixed-size repeated message element exceeds the available octets"}
				}
				err = s.decodeMessageValue(childMD, child, d.data[d.cursor:d.cursor+n], ctx)
				consumed = n
			} else {
				return &Error{Code: ErrUnsupportedRule, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
					Message: "repeated message field element has no element layout or fixed value structure"}
			}
			if err != nil {
				err = addOffsetBase(err, d.cursor)
				err = addOffsetBase(err, d.cursor)
				return annotate(err, func(e *Error) {
					e.MessageTy = string(md.FullName())
					e.Field = step.Field
				})
			}
			if consumed < 0 || (consumed == 0 && !known) {
				return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
					Message: "repeated message element layout consumed no octets"}
			}
			d.cursor += consumed
			list.Append(protoreflect.ValueOfMessage(child))
			continue
		}
		value, n, err := s.decodeRepeatedScalarElement(f, d.data[d.cursor:d.limit])
		if err != nil {
			return annotate(err, func(e *Error) {
				e.MessageTy = string(md.FullName())
				e.Field = step.Field
			})
		}
		if n <= 0 {
			return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "repeated scalar element layout consumed no octets"}
		}
		d.cursor += n
		list.Append(value)
	}
	if haveLength {
		if d.cursor != declaredEnd {
			return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: fmt.Sprintf("declared repeated field length %d does not match the %d octets consumed by its elements", declaredLength, d.cursor-(declaredEnd-declaredLength))}
		}
		d.limit = oldLimit
	}
	if known {
		if list.Len() != count {
			return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()),
				Message: "decoded element count differs from the encoded count field"}
		}
		if countRule != nil {
			derived, err := s.deriveCount(countRule, msg, ctx)
			if err != nil {
				return annotate(err, func(e *Error) {
					e.MessageTy = string(md.FullName())
					e.Field = step.Field
				})
			}
			if derived != count {
				return &Error{Code: ErrInvalidLength, Field: step.Field, Offset: d.cursor, MessageTy: string(md.FullName()), RuleID: countRule.ID,
					Message: fmt.Sprintf("count rule derives %d but the count field encodes %d", derived, count)}
			}
		}
	}
	if end := d.cursor * 8; end > d.maxEnd*8 {
		d.maxEnd = d.cursor
	}
	return nil
}

// scalarLayoutValue converts a protoreflect scalar value into its unsigned wire
// integer.
func scalarLayoutValue(v protoreflect.Value, fd protoreflect.FieldDescriptor) uint64 {
	switch fd.Kind() {
	case protoreflect.BoolKind:
		if v.Bool() {
			return 1
		}
		return 0
	case protoreflect.EnumKind:
		return uint64(v.Enum())
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind, protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return v.Uint()
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
		protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		return uint64(v.Int())
	}
	return 0
}

// scalarLayoutReflectValue builds the ProtoBuf value of a wire integer for the
// given scalar field kind.
func scalarLayoutReflectValue(fd protoreflect.FieldDescriptor, v uint64) (protoreflect.Value, error) {
	switch fd.Kind() {
	case protoreflect.BoolKind:
		return protoreflect.ValueOfBool(v != 0), nil
	case protoreflect.EnumKind:
		return protoreflect.ValueOfEnum(protoreflect.EnumNumber(v)), nil
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		return protoreflect.ValueOfUint32(uint32(v)), nil
	case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return protoreflect.ValueOfUint64(v), nil
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		return protoreflect.ValueOfInt32(int32(v)), nil
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		return protoreflect.ValueOfInt64(int64(v)), nil
	}
	return protoreflect.Value{}, &Error{Code: ErrUnsupportedFormat, Field: string(fd.Name()), Offset: -1,
		Message: fmt.Sprintf("scalar kind %s is not implemented", fd.Kind())}
}

// repeatedScalarElementWidth returns the octet width of one standalone scalar
// or fixed-width bytes element. A bit coordinate is interpreted relative to the
// start of each element value.
func repeatedScalarElementWidth(f *Field) (int, int, int, error) {
	if f.Meta.BitOctet != nil && f.Meta.BitWidth != nil {
		octet := int(*f.Meta.BitOctet)
		msb := 8
		if f.Meta.BitMSB != nil {
			msb = int(*f.Meta.BitMSB)
		}
		width := int(*f.Meta.BitWidth)
		if octet < 1 || msb < 1 || msb > 8 || width < 1 {
			return 0, 0, 0, &Error{Code: ErrInvalidDescriptor, Field: string(f.Desc.Name()), Offset: -1,
				Message: "repeated scalar element declares invalid bit coordinates"}
		}
		start := bitOffset(octet, msb)
		return start, width, (start + width + 7) / 8, nil
	}
	if f.Meta.ValueMinOctets != nil && f.Meta.ValueMaxOctets != nil && *f.Meta.ValueMinOctets == *f.Meta.ValueMaxOctets {
		n := int(*f.Meta.ValueMinOctets)
		if n <= 0 {
			return 0, 0, 0, &Error{Code: ErrInvalidDescriptor, Field: string(f.Desc.Name()), Offset: -1,
				Message: "repeated scalar element declares a non-positive octet width"}
		}
		return 0, n * 8, n, nil
	}
	return 0, 0, 0, &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: -1,
		Message: "repeated scalar element has no fixed width or bit coordinates"}
}

// encodeRepeatedScalarElement encodes one scalar or fixed-width bytes element
// using the repeated field's own declared element shape.
func (s *Schema) encodeRepeatedScalarElement(f *Field, v protoreflect.Value) ([]byte, error) {
	start, width, n, err := repeatedScalarElementWidth(f)
	if err != nil {
		return nil, err
	}
	if f.Desc.Kind() == protoreflect.BytesKind {
		if start%8 != 0 || width%8 != 0 {
			return nil, &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: -1,
				Message: "repeated bytes element must be octet-aligned"}
		}
		valueLen := width / 8
		raw := v.Bytes()
		if len(raw) != valueLen {
			return nil, &Error{Code: ErrInvalidLength, Field: string(f.Desc.Name()), Offset: -1,
				Message: fmt.Sprintf("repeated bytes element is %d octets, schema declares %d", len(raw), valueLen)}
		}
		data := make([]byte, n)
		copy(data[start/8:], raw)
		return data, nil
	}
	if f.Desc.Kind() == protoreflect.StringKind {
		if start%8 != 0 || width%8 != 0 {
			return nil, &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: -1,
				Message: "repeated string element must be octet-aligned"}
		}
		valueLen := width / 8
		raw := []byte(v.String())
		if len(raw) != valueLen {
			return nil, &Error{Code: ErrInvalidLength, Field: string(f.Desc.Name()), Offset: -1,
				Message: fmt.Sprintf("repeated string element is %d octets, schema declares %d", len(raw), valueLen)}
		}
		data := make([]byte, n)
		copy(data[start/8:], raw)
		return data, nil
	}
	if width > 64 {
		return nil, &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: -1,
			Message: fmt.Sprintf("repeated scalar element width %d exceeds the 64-bit engine limit", width)}
	}
	value := scalarLayoutValue(v, f.Desc)
	if err := validateScalarRange(f, value); err != nil {
		return nil, err
	}
	if f.Meta.BitOctet == nil || f.Meta.BitWidth == nil {
		return writeUint(nil, value, n), nil
	}
	if width < 1 || (width < 64 && value >= uint64(1)<<uint(width)) {
		return nil, &Error{Code: ErrInvalidMessage, Field: string(f.Desc.Name()), Offset: -1,
			Message: "repeated scalar element value does not fit its declared bit width"}
	}
	data := make([]byte, n)
	writeBitsAt(data, start, width, value)
	return data, nil
}

// decodeRepeatedScalarElement decodes one standalone scalar or fixed-width
// bytes element and returns its value and consumed octet count.
func (s *Schema) decodeRepeatedScalarElement(f *Field, data []byte) (protoreflect.Value, int, error) {
	start, width, n, err := repeatedScalarElementWidth(f)
	if err != nil {
		return protoreflect.Value{}, 0, err
	}
	if n > len(data) {
		return protoreflect.Value{}, 0, &Error{Code: ErrTruncated, Field: string(f.Desc.Name()), Offset: 0,
			Message: "repeated scalar element exceeds the available octets"}
	}
	switch f.Desc.Kind() {
	case protoreflect.BytesKind:
		if start%8 != 0 || width%8 != 0 {
			return protoreflect.Value{}, 0, &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: 0,
				Message: "repeated bytes element must be octet-aligned"}
		}
		raw := append([]byte(nil), data[start/8:start/8+width/8]...)
		return protoreflect.ValueOfBytes(raw), n, nil
	case protoreflect.StringKind:
		if start%8 != 0 || width%8 != 0 {
			return protoreflect.Value{}, 0, &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: 0,
				Message: "repeated string element must be octet-aligned"}
		}
		return protoreflect.ValueOfString(string(data[start/8 : start/8+width/8])), n, nil
	}
	if width > 64 {
		return protoreflect.Value{}, 0, &Error{Code: ErrUnsupportedRule, Field: string(f.Desc.Name()), Offset: 0,
			Message: fmt.Sprintf("repeated scalar element width %d exceeds the 64-bit engine limit", width)}
	}
	var v uint64
	if f.Meta.BitOctet != nil && f.Meta.BitWidth != nil {
		v, err = readBits(data[:n], int(*f.Meta.BitOctet), func() int {
			if f.Meta.BitMSB != nil {
				return int(*f.Meta.BitMSB)
			}
			return 8
		}(), width)
		if err != nil {
			return protoreflect.Value{}, 0, err
		}
	} else {
		for _, b := range data[:n] {
			v = v<<8 | uint64(b)
		}
	}
	if err := validateScalarRange(f, v); err != nil {
		return protoreflect.Value{}, 0, err
	}
	value, err := scalarLayoutReflectValue(f.Desc, v)
	if err != nil {
		return protoreflect.Value{}, 0, err
	}
	_ = start
	return value, n, nil
}
