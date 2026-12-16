package nascodec

import (
	"sort"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// supportedRuleKinds is the closed set of rule kinds this engine build can
// execute. Every other declared rule kind fails closed when it is actually
// referenced by the requested operation.
var supportedRuleKinds = map[int32]bool{
	ruleKindConditional:        true,
	ruleKindElementLayout:      true,
	ruleKindCount:              true,
	ruleKindLengthDerivation:   true,
	ruleKindDelegatedStructure: true,
}

func (s *Schema) buildMessageType(md protoreflect.MessageDescriptor, mm MessageMeta) (*MessageType, error) {
	mt := &MessageType{
		Desc:        md,
		Meta:        mm,
		FieldByName: map[protoreflect.Name]*Field{},
	}
	if wm, ok := s.wireMeta[md.FullName()]; ok {
		mt.Wire = wm
	}
	if em, ok := s.envMeta[md.FullName()]; ok {
		mt.Envelope = em
	}

	plan, ok := s.fieldsByMessage[md.FullName()]
	if !ok {
		return nil, newError(ErrInvalidDescriptor, "field plan for %s is missing", md.FullName())
	}
	mt.Fields = append(mt.Fields, plan...)
	for name, f := range s.fieldByName[md.FullName()] {
		mt.FieldByName[name] = f
	}

	sort.SliceStable(mt.Fields, func(i, j int) bool {
		a, b := mt.Fields[i].Meta.EncodingOrder, mt.Fields[j].Meta.EncodingOrder
		if a == nil || b == nil {
			if a == nil && b == nil {
				return mt.Fields[i].Desc.Number() < mt.Fields[j].Desc.Number()
			}
			return a != nil
		}
		if *a != *b {
			return *a < *b
		}
		return mt.Fields[i].Desc.Number() < mt.Fields[j].Desc.Number()
	})

	iei8 := map[uint32]bool{}
	iei4 := map[uint32]bool{}
	seenOrders := map[uint32]*Field{}
	var headerRoleFields []*Field
	for _, f := range mt.Fields {
		if f.Meta.DecoderOnly {
			// decoder-only evidence fields never occupy a wire position.
			if f.Meta.WireRole != wireRoleUnspecified {
				return nil, newError(ErrInvalidDescriptor, "decoder-only field %s must not declare a wire_role", f.Desc.FullName())
			}
			continue
		}
		// A top-level wire field must declare an explicit role. There is no
		// heuristic fallback based on presence, IEI, name, format or defaults.
		if f.Meta.WireRole == wireRoleUnspecified {
			return nil, newError(ErrInvalidDescriptor, "top-level field %s declares no wire_role", f.Desc.FullName())
		}
		if f.Meta.EncodingOrder == nil {
			return nil, newError(ErrInvalidDescriptor, "field %s declares no encoding_order; wire order must be deterministic", f.Desc.FullName())
		}
		if previous, exists := seenOrders[*f.Meta.EncodingOrder]; exists {
			return nil, newError(ErrInvalidDescriptor, "fields %s and %s share encoding_order %d", previous.Desc.FullName(), f.Desc.FullName(), *f.Meta.EncodingOrder)
		}
		seenOrders[*f.Meta.EncodingOrder] = f

		switch f.Meta.WireRole {
		case wireRoleHeader:
			if f.Meta.IEI != nil {
				return nil, newError(ErrInvalidDescriptor, "HEADER field %s must not declare an IEI", f.Desc.FullName())
			}
			if f.Meta.Presence != presenceMandatory || f.Meta.Format != ieFormatV {
				return nil, newError(ErrInvalidDescriptor, "HEADER field %s must be mandatory V (presence %d, format %d)",
					f.Desc.FullName(), f.Meta.Presence, f.Meta.Format)
			}
			headerRoleFields = append(headerRoleFields, f)
			mt.Header = append(mt.Header, f)
		case wireRoleSpareHalfOctet:
			if f.Meta.IEI != nil || f.Meta.Presence != presenceMandatory || f.Meta.Format != ieFormatV {
				return nil, newError(ErrInvalidDescriptor, "SPARE_HALF_OCTET field %s must be a mandatory V field without an IEI", f.Desc.FullName())
			}
			if f.Meta.BitOctet == nil || f.Meta.BitWidth == nil || *f.Meta.BitWidth != 4 ||
				f.Meta.ValueBits == nil || *f.Meta.ValueBits != 4 {
				return nil, newError(ErrInvalidDescriptor, "SPARE_HALF_OCTET field %s must declare a four-bit value and bit coordinates", f.Desc.FullName())
			}
			mt.Spare = append(mt.Spare, f)
			mt.Header = append(mt.Header, f)
		case wireRoleMandatoryIE:
			if f.Meta.IEI != nil || f.Meta.Presence != presenceMandatory {
				return nil, newError(ErrInvalidDescriptor, "MANDATORY_IE field %s must be mandatory and have no IEI", f.Desc.FullName())
			}
			switch f.Meta.Format {
			case ieFormatV:
			case ieFormatLV:
				if f.Meta.LengthIndicator != lengthIndicatorOne {
					return nil, newError(ErrInvalidDescriptor, "mandatory LV field %s declares length_indicator %d, want one octet", f.Desc.FullName(), f.Meta.LengthIndicator)
				}
			case ieFormatLVE:
				if f.Meta.LengthIndicator != lengthIndicatorTwo {
					return nil, newError(ErrInvalidDescriptor, "mandatory LV-E field %s declares length_indicator %d, want two octets", f.Desc.FullName(), f.Meta.LengthIndicator)
				}
			default:
				return nil, newError(ErrInvalidDescriptor, "MANDATORY_IE field %s has unsupported format %d", f.Desc.FullName(), f.Meta.Format)
			}
			mt.Mandatory = append(mt.Mandatory, f)
		case wireRoleOptionalIE:
			if f.Meta.Format == ieFormatError || f.Meta.Format == ieFormatUnspecified {
				return nil, newError(ErrInvalidDescriptor, "OPTIONAL_IE field %s declares no IE format", f.Desc.FullName())
			}
			if f.Meta.IEI == nil {
				return nil, newError(ErrInvalidDescriptor, "OPTIONAL_IE field %s declares no IEI", f.Desc.FullName())
			}
			presence := f.Meta.Presence
			if presence != presenceOptional && presence != presenceConditional {
				return nil, newError(ErrInvalidDescriptor, "OPTIONAL_IE field %s must declare optional or conditional presence (declared %d)",
					f.Desc.FullName(), presence)
			}
			if presence == presenceConditional && f.Condition == nil {
				return nil, newError(ErrInvalidDescriptor, "conditional field %s declares no condition rule", f.Desc.FullName())
			}
			width := 8
			if f.Meta.IEIWidthBits != nil {
				width = int(*f.Meta.IEIWidthBits)
			}
			switch width {
			case 8:
				if iei8[*f.Meta.IEI] {
					return nil, newError(ErrInvalidDescriptor, "duplicate 8-bit IEI 0x%02X in %s", *f.Meta.IEI, md.FullName())
				}
				iei8[*f.Meta.IEI] = true
			case 4:
				if iei4[*f.Meta.IEI] {
					return nil, newError(ErrInvalidDescriptor, "duplicate 4-bit IEI 0x%X in %s", *f.Meta.IEI, md.FullName())
				}
				iei4[*f.Meta.IEI] = true
			default:
				return nil, &Error{Code: ErrInvalidIEIWidth, Field: string(f.Desc.Name()), Offset: -1,
					Message: "IEI width must be 4 or 8 bits"}
			}
			mt.Optional = append(mt.Optional, f)
		default:
			return nil, newError(ErrInvalidDescriptor, "field %s declares unknown wire_role %d", f.Desc.FullName(), f.Meta.WireRole)
		}
	}

	if mt.Envelope != nil {
		// An envelope is not dispatched by message_type_code. The selector is
		// the explicit composite selector in (nascodec.v1.nas_envelope).
		if mm.MessageTypeCode != 0 {
			return nil, newError(ErrInvalidDescriptor, "envelope message %s must not declare a message_type_code", md.FullName())
		}
	} else {
		// Determine the message-type selector field: an explicitly HEADER-role
		// field whose enum type enumerates the declared message_type_code.
		for _, f := range headerRoleFields {
			if f.Desc.Kind() != protoreflect.EnumKind {
				continue
			}
			enum := f.Desc.Enum()
			if enum == nil || enum.Values().ByNumber(protoreflect.EnumNumber(mm.MessageTypeCode)) == nil {
				continue
			}
			if mt.Selector != nil {
				return nil, newError(ErrInvalidDescriptor, "message %s has more than one candidate message-type selector field", md.FullName())
			}
			mt.Selector = f
		}
		if mt.Selector == nil {
			return nil, newError(ErrInvalidDescriptor, "message %s is neither an explicit envelope nor has a HEADER-role message-type selector", md.FullName())
		}
		if mt.Selector.Meta.EncodingOrder == nil {
			return nil, newError(ErrInvalidDescriptor, "message-type selector %s declares no encoding_order", mt.Selector.Desc.FullName())
		}
	}

	selectorOrder := uint32(0)
	haveSelectorOrder := mt.Selector != nil
	if haveSelectorOrder {
		selectorOrder = *mt.Selector.Meta.EncodingOrder
	}
	maxHeaderOrder := uint32(0)
	haveHeaderOrder := false
	// Determine the complete header boundary before checking any mandatory
	// occurrence. A later HEADER must not escape validation just because
	// the fields are visited in ascending encoding order.
	for _, f := range mt.Fields {
		if !f.Meta.DecoderOnly && f.Meta.WireRole == wireRoleHeader {
			order := *f.Meta.EncodingOrder
			if !haveHeaderOrder || order > maxHeaderOrder {
				maxHeaderOrder = order
				haveHeaderOrder = true
			}
		}
	}
	for _, f := range mt.Fields {
		if f.Meta.DecoderOnly {
			continue
		}
		order := *f.Meta.EncodingOrder
		switch f.Meta.WireRole {
		case wireRoleMandatoryIE:
			if haveHeaderOrder && order <= maxHeaderOrder {
				return nil, newError(ErrInvalidDescriptor, "MANDATORY_IE field %s does not follow the HEADER fields", f.Desc.FullName())
			}
		case wireRoleOptionalIE:
			if haveSelectorOrder && order <= selectorOrder {
				return nil, newError(ErrInvalidDescriptor, "OPTIONAL_IE field %s does not follow the message-type selector", f.Desc.FullName())
			}
		case wireRoleSpareHalfOctet:
			if haveSelectorOrder && order > selectorOrder {
				// A spare half-octet after the selector is part of the
				// mandatory part, not the optional IE list.
				mt.Mandatory = append(mt.Mandatory, f)
			}
		}
	}
	if haveSelectorOrder {
		header := mt.Header[:0]
		for _, f := range mt.Header {
			if f.Meta.WireRole == wireRoleSpareHalfOctet && *f.Meta.EncodingOrder > selectorOrder {
				continue
			}
			header = append(header, f)
		}
		mt.Header = header
	}
	// Optional/conditional IEI-bearing fields must follow all mandatory wire
	// material. The role is explicit, so this is not inferred from presence.
	if len(mt.Optional) > 0 {
		minOptional := *mt.Optional[0].Meta.EncodingOrder
		maxWire := uint32(0)
		hasWire := false
		for _, f := range mt.Fields {
			if f.Meta.DecoderOnly || f.Meta.WireRole == wireRoleOptionalIE {
				continue
			}
			if f.Meta.EncodingOrder != nil {
				if !hasWire || *f.Meta.EncodingOrder > maxWire {
					maxWire = *f.Meta.EncodingOrder
					hasWire = true
				}
			}
		}
		for _, f := range mt.Optional {
			if f.Meta.EncodingOrder != nil && *f.Meta.EncodingOrder < minOptional {
				minOptional = *f.Meta.EncodingOrder
			}
		}
		if hasWire && minOptional <= maxWire {
			return nil, newError(ErrInvalidDescriptor, "message %s interleaves OPTIONAL_IE fields with mandatory wire fields", md.FullName())
		}
	}

	if mt.Envelope != nil {
		if err := s.validateEnvelope(mt); err != nil {
			return nil, err
		}
	}
	if err := s.validateMessageLayout(mt); err != nil {
		return nil, err
	}

	// Register the EPD group. Messages sharing an EPD must agree on the selector
	// offset: the plain NAS header layout is a family-level fact.
	if mt.Selector != nil {
		epd := mm.ExtendedProtocolDiscriminator
		group, ok := s.epdGroups[epd]
		if !ok {
			group = &epdGroup{epd: epd, selectorOffset: mt.SelectorOffset, selectorWidth: 1, messages: map[uint32]*MessageType{}}
			s.epdGroups[epd] = group
		} else if group.selectorOffset != mt.SelectorOffset {
			return nil, newError(ErrInvalidDescriptor, "EPD 0x%02X groups messages with different message-type selector offsets", epd)
		}
		if _, exists := group.messages[mm.MessageTypeCode]; exists {
			return nil, newError(ErrInvalidDescriptor, "EPD 0x%02X message type 0x%02X is declared by more than one message", epd, mm.MessageTypeCode)
		}
		group.messages[mm.MessageTypeCode] = mt
	}

	return mt, nil
}

// headerFieldWidth returns the fixed octet width of a mandatory header field.
func headerFieldWidth(f *Field) (int, error) {
	if f.Meta.ValueMinOctets == nil {
		return 0, newError(ErrInvalidDescriptor, "mandatory header field %s declares no octet width", f.Desc.FullName())
	}
	w := *f.Meta.ValueMinOctets
	if f.Meta.ValueMaxOctets != nil && *f.Meta.ValueMaxOctets != w {
		return 0, newError(ErrInvalidDescriptor, "mandatory header field %s has a variable octet width", f.Desc.FullName())
	}
	if f.Meta.BitOctet != nil || f.Meta.BitWidth != nil {
		return 0, newError(ErrUnsupportedRule, "mandatory header field %s uses bit coordinates, which this engine does not combine with V framing", f.Desc.FullName())
	}
	if w == 0 || w > 8 {
		return 0, newError(ErrInvalidDescriptor, "mandatory header field %s has unsupported width %d", f.Desc.FullName(), w)
	}
	return int(w), nil
}

// resolveFieldRules resolves and kind-checks every rule reference of a field.
func (s *Schema) resolveFieldRules(f *Field) error {
	var err error
	if f.Condition, err = s.resolveRule(f.Meta.ConditionRuleID, ruleKindConditional); err != nil {
		return err
	}
	if f.ElementLayout, err = s.resolveRule(f.Meta.ElementLayoutRuleID, ruleKindElementLayout); err != nil {
		return err
	}
	if f.Count, err = s.resolveRule(f.Meta.CountRuleID, ruleKindCount); err != nil {
		return err
	}
	if f.LengthDeriv, err = s.resolveRule(f.Meta.LengthDerivationRuleID, ruleKindLengthDerivation); err != nil {
		return err
	}
	if f.Delegation, err = s.resolveRule(f.Meta.DelegationRuleID, ruleKindDelegatedStructure); err != nil {
		return err
	}
	if f.Placement, err = s.resolveRule(f.Meta.PlacementRuleID, ruleKindPlacement); err != nil {
		return err
	}
	if f.Consistency, err = s.resolveRule(f.Meta.ConsistencyRuleID, ruleKindConsistency); err != nil {
		return err
	}
	if f.LengthWidth, err = s.resolveRule(f.Meta.LengthWidthRuleID, ruleKindLengthWidth); err != nil {
		return err
	}
	for _, alt := range f.Meta.AlternateIEIs {
		if _, err := s.resolveRule(alt.ConditionRuleID, ruleKindAlternateIEI); err != nil {
			return err
		}
	}
	return nil
}

func (s *Schema) resolveRule(id string, wantKind int32) (*Rule, error) {
	if id == "" {
		return nil, nil
	}
	r, ok := s.rules[id]
	if !ok {
		return nil, newError(ErrInvalidDescriptor, "rule %q is referenced but not registered", id)
	}
	if r.Kind != wantKind {
		return nil, newError(ErrInvalidDescriptor, "rule %q is registered as %s but referenced as %s", id, describeRuleKind(r.Kind), describeRuleKind(wantKind))
	}
	return r, nil
}

// checkRuleExecutable verifies that the engine may execute a referenced rule.
// INCOMPLETE and unsupported rule kinds/operand kinds fail closed.
func (s *Schema) checkRuleExecutable(r *Rule) error {
	if r == nil {
		return nil
	}
	if r.Readiness == readinessIncomplete {
		return &Error{Code: ErrIncompleteRule, RuleID: r.ID, RuleKind: describeRuleKind(r.Kind), Offset: -1,
			Message: "schema records this rule as INCOMPLETE; the engine must not guess the wire boundary"}
	}
	if !supportedRuleKinds[r.Kind] {
		return &Error{Code: ErrUnsupportedRule, RuleID: r.ID, RuleKind: describeRuleKind(r.Kind), Offset: -1,
			Message: "rule kind is not implemented by this engine build"}
	}
	if r.Kind == ruleKindDelegatedStructure {
		if r.Delegated == nil {
			return &Error{Code: ErrInvalidDescriptor, RuleID: r.ID, Offset: -1, Message: "delegated rule has no payload"}
		}
		if !r.Delegated.BoundaryKnown {
			return &Error{Code: ErrDelegationRequired, RuleID: r.ID, RuleKind: describeRuleKind(r.Kind), Offset: -1,
				Message: "delegated payload has no known NAS boundary; the engine must fail closed"}
		}
		switch r.Delegated.Boundary {
		case delegationBoundaryLengthDelimited, delegationBoundaryEnclosingRemaining, delegationBoundaryFixedOctets, delegationBoundaryVariantOctets:
			// Implemented by preserving the framed payload octets.
		default:
			return &Error{Code: ErrDelegationRequired, RuleID: r.ID, RuleKind: describeRuleKind(r.Kind), Offset: -1,
				Message: "delegated payload boundary kind is not implemented"}
		}
	}
	if r.Kind == ruleKindConditional && r.Condition != nil {
		for _, binding := range r.Condition.Bindings {
			if err := checkConditionExprSupported(binding.Expr); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkConditionExprSupported(expr *ConditionExpr) error {
	if expr == nil {
		return nil
	}
	if expr.Operand != nil {
		switch expr.Operand.Kind {
		case operandKindContextFlag, operandKindFieldValue, operandKindFieldPresence, operandKindMessageDirection:
			return nil
		default:
			return &Error{Code: ErrUnsupportedRule, RuleKind: "conditional", Offset: -1,
				Message: "condition operand kind is not implemented by this engine build"}
		}
	}
	for _, e := range expr.AllOf {
		if err := checkConditionExprSupported(e); err != nil {
			return err
		}
	}
	for _, e := range expr.AnyOf {
		if err := checkConditionExprSupported(e); err != nil {
			return err
		}
	}
	return checkConditionExprSupported(expr.Not)
}

// ieRules collects every rule reachable from an information element value
// structure (including nested element messages). The result is a derived cache.
func (s *Schema) ieRules(md protoreflect.MessageDescriptor) ([]*Rule, error) {
	if cached, ok := s.ieRuleCache[md.FullName()]; ok {
		return cached, nil
	}
	seenRule := map[string]bool{}
	seenMsg := map[protoreflect.FullName]bool{}
	// layoutVisiting tracks the element-layout rules on the active walk path;
	// layoutVisited tracks fully walked rules. A rule is legitimately reusable
	// across layouts, so only re-entering a rule that is still on the active
	// path is a cycle.
	layoutVisiting := map[string]bool{}
	layoutVisited := map[string]bool{}
	var out []*Rule
	addRule := func(r *Rule) {
		if r == nil || seenRule[r.ID] {
			return
		}
		seenRule[r.ID] = true
		out = append(out, r)
	}
	var walkLayout func(rule *Rule) error
	var walkMessage func(desc protoreflect.MessageDescriptor) error
	var walkSteps func(steps []LayoutStep) error
	walkSteps = func(steps []LayoutStep) error {
		for _, step := range steps {
			if step.ConditionRuleID != "" {
				r, err := s.resolveRule(step.ConditionRuleID, ruleKindConditional)
				if err != nil {
					return err
				}
				addRule(r)
			}
			if step.LengthDerivationRuleID != "" {
				r, err := s.resolveRule(step.LengthDerivationRuleID, ruleKindLengthDerivation)
				if err != nil {
					return err
				}
				addRule(r)
			}
			if step.CountRuleID != "" {
				r, err := s.resolveRule(step.CountRuleID, ruleKindCount)
				if err != nil {
					return err
				}
				addRule(r)
			}
			if step.DelegationRuleID != "" {
				r, err := s.resolveRule(step.DelegationRuleID, ruleKindDelegatedStructure)
				if err != nil {
					return err
				}
				addRule(r)
			}
			if step.ElementLayoutRuleID != "" {
				r, err := s.resolveRule(step.ElementLayoutRuleID, ruleKindElementLayout)
				if err != nil {
					return err
				}
				addRule(r)
				if err := walkLayout(r); err != nil {
					return err
				}
			}
			if len(step.Steps) > 0 {
				if err := walkSteps(step.Steps); err != nil {
					return err
				}
			}
		}
		return nil
	}
	walkLayout = func(rule *Rule) error {
		if rule == nil || rule.ElementLayout == nil {
			return nil
		}
		// A fully walked rule is legitimate reuse: its whole reachable rule set
		// was already collected, so walking it again adds nothing. Re-entering a
		// rule that is still on the active path is a reference cycle; recursing
		// would never terminate, so the descriptor set is rejected.
		if layoutVisited[rule.ID] {
			return nil
		}
		if layoutVisiting[rule.ID] {
			return &Error{Code: ErrInvalidDescriptor, RuleID: rule.ID, RuleKind: describeRuleKind(rule.Kind), Offset: -1,
				Message: "element layout rule participates in a reference cycle"}
		}
		layoutVisiting[rule.ID] = true
		// A layout program is executable only when every rule it references
		// resolves. The error must not be dropped: a partial rule set would let
		// checkIEExecutable accept a structure the interpreter cannot execute.
		if err := walkSteps(rule.ElementLayout.Steps); err != nil {
			return err
		}
		delete(layoutVisiting, rule.ID)
		layoutVisited[rule.ID] = true
		return nil
	}
	walkMessage = func(desc protoreflect.MessageDescriptor) error {
		if seenMsg[desc.FullName()] {
			return nil
		}
		seenMsg[desc.FullName()] = true
		if wm, ok := s.wireMeta[desc.FullName()]; ok && wm.LayoutRuleID != "" {
			r, err := s.resolveRule(wm.LayoutRuleID, ruleKindElementLayout)
			if err != nil {
				return err
			}
			addRule(r)
			if err := walkLayout(r); err != nil {
				return err
			}
		}
		if im, ok := s.ieMeta[desc.FullName()]; ok && im.ValueLayoutRuleID != "" {
			r, err := s.resolveRule(im.ValueLayoutRuleID, ruleKindElementLayout)
			if err != nil {
				return err
			}
			addRule(r)
			if err := walkLayout(r); err != nil {
				return err
			}
		}
		fields := desc.Fields()
		for i := 0; i < fields.Len(); i++ {
			fd := fields.Get(i)
			meta, ok, err := decodeOption(fd.Options(), s.exts.field)
			if err != nil {
				return err
			}
			if !ok {
				continue
			}
			fm, err := convertFieldMeta(meta)
			if err != nil {
				return err
			}
			if fm.ConditionRuleID != "" {
				r, err := s.resolveRule(fm.ConditionRuleID, ruleKindConditional)
				if err != nil {
					return err
				}
				addRule(r)
			}
			if fm.CountRuleID != "" {
				r, err := s.resolveRule(fm.CountRuleID, ruleKindCount)
				if err != nil {
					return err
				}
				addRule(r)
			}
			if fm.LengthDerivationRuleID != "" {
				r, err := s.resolveRule(fm.LengthDerivationRuleID, ruleKindLengthDerivation)
				if err != nil {
					return err
				}
				addRule(r)
			}
			if fm.DelegationRuleID != "" {
				r, err := s.resolveRule(fm.DelegationRuleID, ruleKindDelegatedStructure)
				if err != nil {
					return err
				}
				addRule(r)
			}
			if fm.PlacementRuleID != "" {
				r, err := s.resolveRule(fm.PlacementRuleID, ruleKindPlacement)
				if err != nil {
					return err
				}
				addRule(r)
			}
			if fm.ConsistencyRuleID != "" {
				r, err := s.resolveRule(fm.ConsistencyRuleID, ruleKindConsistency)
				if err != nil {
					return err
				}
				addRule(r)
			}
			if fm.LengthWidthRuleID != "" {
				r, err := s.resolveRule(fm.LengthWidthRuleID, ruleKindLengthWidth)
				if err != nil {
					return err
				}
				addRule(r)
			}
			for _, alt := range fm.AlternateIEIs {
				if alt.ConditionRuleID != "" {
					r, err := s.resolveRule(alt.ConditionRuleID, ruleKindAlternateIEI)
					if err != nil {
						return err
					}
					addRule(r)
				}
			}
			if fm.ElementLayoutRuleID != "" {
				r, err := s.resolveRule(fm.ElementLayoutRuleID, ruleKindElementLayout)
				if err != nil {
					return err
				}
				addRule(r)
				if err := walkLayout(r); err != nil {
					return err
				}
				if layout := r.ElementLayout; layout != nil {
					if elementDesc, err := s.resolveMessage(layout.ElementMessage); err == nil && elementDesc != nil {
						if err := walkMessage(elementDesc); err != nil {
							return err
						}
					} else if err != nil {
						return err
					}
				}
			}
			if fd.Kind() == protoreflect.MessageKind {
				if err := walkMessage(fd.Message()); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := walkMessage(md); err != nil {
		return nil, err
	}
	s.ieRuleCache[md.FullName()] = out
	return out, nil
}

// checkIEExecutable fails closed when an IE value structure needs a rule that
// this engine build cannot execute.
func (s *Schema) checkIEExecutable(md protoreflect.MessageDescriptor) error {
	rules, err := s.ieRules(md)
	if err != nil {
		return err
	}
	for _, r := range rules {
		if err := s.checkRuleExecutable(r); err != nil {
			if e, ok := err.(*Error); ok {
				e.MessageTy = string(md.FullName())
			}
			return err
		}
	}
	return nil
}

func (s *Schema) resolveMessage(name string) (protoreflect.MessageDescriptor, error) {
	d, err := s.files.FindDescriptorByName(protoreflect.FullName(name))
	if err != nil {
		return nil, newError(ErrInvalidDescriptor, "cannot resolve message %q: %v", name, err)
	}
	md, ok := d.(protoreflect.MessageDescriptor)
	if !ok {
		return nil, newError(ErrInvalidDescriptor, "%q is not a message descriptor", name)
	}
	return md, nil
}

// messageDirection maps the descriptive direction string declared by the
// message metadata to the closed direction vocabulary. A value the engine does
// not understand stays unknown so that a direction-dependent rule fails closed.
func messageDirection(direction string) int32 {
	switch strings.ToLower(strings.TrimSpace(direction)) {
	case "ue to network", "ms to network", "mobile originated", "uplink":
		return directionMSToNetwork
	case "network to ue", "network to ms", "mobile terminated", "downlink":
		return directionNetworkToMS
	}
	return directionUnspecified
}

// ieFormatError is a marker used while validating field metadata.
const ieFormatError int32 = -1

// buildFieldPlan decodes and caches the (nas) metadata of every field of a
// message. The plan is derived from the DescriptorSet; it is not authored.
func (s *Schema) buildFieldPlan(md protoreflect.MessageDescriptor) error {
	if _, ok := s.fieldsByMessage[md.FullName()]; ok {
		return nil
	}
	fields := md.Fields()
	plan := make([]*Field, 0, fields.Len())
	byName := map[protoreflect.Name]*Field{}
	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
		var fm FieldMeta
		meta, ok, err := decodeOption(fd.Options(), s.exts.field)
		if err != nil {
			return err
		}
		if ok {
			fm, err = convertFieldMeta(meta)
			if err != nil {
				return err
			}
		}
		field := &Field{Desc: fd, Meta: fm}
		if err := s.resolveFieldRules(field); err != nil {
			return err
		}
		plan = append(plan, field)
		byName[fd.Name()] = field
	}
	sort.SliceStable(plan, func(i, j int) bool {
		a, b := plan[i].Meta.EncodingOrder, plan[j].Meta.EncodingOrder
		if a == nil || b == nil {
			if a == nil && b == nil {
				return plan[i].Desc.Number() < plan[j].Desc.Number()
			}
			return a != nil
		}
		if *a != *b {
			return *a < *b
		}
		return plan[i].Desc.Number() < plan[j].Desc.Number()
	})
	s.fieldsByMessage[md.FullName()] = plan
	s.fieldByName[md.FullName()] = byName
	return nil
}

// fieldPlan returns the derived plan for any message in the descriptor set.
func (s *Schema) fieldPlan(md protoreflect.MessageDescriptor) ([]*Field, error) {
	if plan, ok := s.fieldsByMessage[md.FullName()]; ok {
		return plan, nil
	}
	if err := s.buildFieldPlan(md); err != nil {
		return nil, err
	}
	return s.fieldsByMessage[md.FullName()], nil
}

// fieldByNameOf returns one field of a message.
func (s *Schema) fieldByNameOf(md protoreflect.MessageDescriptor, name protoreflect.Name) (*Field, bool) {
	if plan, ok := s.fieldByName[md.FullName()]; ok {
		f, ok := plan[name]
		return f, ok
	}
	if err := s.buildFieldPlan(md); err != nil {
		return nil, false
	}
	f, ok := s.fieldByName[md.FullName()][name]
	return f, ok
}
