package nascodec

import (
	"fmt"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// messageScope is one message instance on the active decode/encode path. The
// scope stack is the only runtime context a rule may read from the ProtoBuf
// message graph: the current IE value, enclosing messages and their direct
// child message instances. No field is selected by name similarity and no
// global state is consulted.
type messageScope struct {
	message protoreflect.Message
}

// evalContext carries everything a rule evaluation may read. The context map is
// caller-supplied: a rule that needs a context key the caller did not provide
// fails with ErrMissingContext instead of defaulting. The scope stack is
// maintained by the interpreter and contains only message instances that are
// actually being decoded or encoded.
type evalContext struct {
	schema      *Schema
	messageType *MessageType
	direction   int32
	context     map[string]bool
	scopes      []messageScope
	layoutDepth int
	// phase2e is nil in the production build. The phase2ediag build installs an
	// observer to record the exact stage at which a MISSING_CONTEXT occurs.
	phase2e phase2eObserver
}

func (c *evalContext) pushScope(msg protoreflect.Message) {
	if c == nil || msg == nil {
		return
	}
	c.scopes = append(c.scopes, messageScope{message: msg})
}

func (c *evalContext) popScope() {
	if c == nil || len(c.scopes) == 0 {
		return
	}
	c.scopes = c.scopes[:len(c.scopes)-1]
}

// withMessage runs fn with msg as the innermost active message scope.
func (c *evalContext) withMessage(msg protoreflect.Message, fn func() error) error {
	if c == nil {
		return fn()
	}
	c.pushScope(msg)
	defer c.popScope()
	return fn()
}

func (c *evalContext) lookupContext(key string) (bool, error) {
	if c.context == nil {
		c.noteMissingContext(key)
		return false, &Error{Code: ErrMissingContext, ContextKey: key, Offset: -1,
			Message: "conditional rule requires caller-supplied context, which was not provided"}
	}
	v, ok := c.context[key]
	if !ok {
		c.noteMissingContext(key)
		return false, &Error{Code: ErrMissingContext, ContextKey: key, Offset: -1,
			Message: "conditional rule requires a context key that the caller did not supply"}
	}
	return v, nil
}

// conditionBindingFor finds the binding that targets fieldName of msg. A
// conditional rule may bind several fields; the binding must match both the
// message and the field, never just the field name.
func (s *Schema) conditionBindingFor(rule *Rule, fieldName protoreflect.Name, msg protoreflect.Message, decode bool) (ConditionBinding, bool) {
	if rule == nil || rule.Condition == nil || msg == nil {
		return ConditionBinding{}, false
	}
	var other ConditionBinding
	for _, binding := range rule.Condition.Bindings {
		if binding.Field.Message != "" && binding.Field.Message != string(msg.Descriptor().FullName()) {
			continue
		}
		if binding.Field.Field != "" && binding.Field.Field != string(fieldName) {
			continue
		}
		if scopeIncludes(binding.Scope, decode) {
			return binding, true
		}
		other = binding
	}
	return other, other.Expr != nil
}

// evaluateConditionForOperation evaluates a field condition when its declared
// scope covers decode or encode. The boolean reports whether the condition
// applies to this operation at all.
func (s *Schema) evaluateConditionForOperation(f *Field, msg protoreflect.Message, ctx *evalContext, decode bool) (bool, bool, error) {
	if f == nil || f.Condition == nil || f.Condition.Condition == nil {
		return false, true, nil
	}
	binding, ok := s.conditionBindingFor(f.Condition, f.Desc.Name(), msg, decode)
	if !ok {
		return false, false, &Error{Code: ErrInvalidDescriptor, RuleID: f.Condition.ID, Field: string(f.Desc.Name()), Offset: -1,
			Message: "conditional rule has no binding for the target field"}
	}
	if !scopeIncludes(binding.Scope, decode) {
		return false, true, nil
	}
	ctx.noteCondition(f.Condition.ID, string(f.Desc.Name()), string(msg.Descriptor().FullName()), decode)
	result, err := s.evaluateExpression(binding.Expr, msg, ctx)
	if err != nil {
		return true, false, err
	}
	return true, result, nil
}

// evaluateRuleForBlock evaluates a conditional rule that gates a layout block.
//
// A conditional block is governed by the rule's bindings whose target message
// and field are both part of the block: the binding's message must be the
// block's element message (an empty message is contextual) and the binding's
// field must be one of the fields that the block lays out. The same target
// match is used whether the rule has one binding or several. A binding only
// applies to the current operation when its scope covers that operation.
//
// The block is selected when at least one applicable binding is true. Bindings
// that do not target the block, and bindings whose scope does not cover the
// current operation, are not evaluated at all. If the block has no matching
// binding, or every matching binding is out of scope for the current operation,
// the engine cannot decide whether the block is present and fails closed; it
// never falls back to another binding, evaluates an inapplicable binding, or
// guesses a block presence.
func (s *Schema) evaluateRuleForBlock(rule *Rule, step LayoutStep, msg protoreflect.Message, ctx *evalContext, decode bool) (bool, error) {
	if rule == nil || rule.Condition == nil {
		return true, nil
	}
	targets := layoutBlockTargetFields(step, msg.Descriptor())
	if len(targets) == 0 {
		return false, &Error{Code: ErrUnsupportedRule, RuleID: rule.ID, Offset: -1,
			Message: "conditional block rule has no target field in the block"}
	}
	ctx.noteCondition(rule.ID, step.Field, string(msg.Descriptor().FullName()), decode)
	targetMatched := false
	applicable := false
	for _, binding := range rule.Condition.Bindings {
		if binding.Field.Message != "" && binding.Field.Message != string(msg.Descriptor().FullName()) {
			continue
		}
		if binding.Field.Field == "" || !targets[binding.Field.Field] {
			continue
		}
		targetMatched = true
		if !scopeIncludes(binding.Scope, decode) {
			continue
		}
		applicable = true
		ok, err := s.evaluateExpression(binding.Expr, msg, ctx)
		if err != nil {
			return false, err
		}
		if ok {
			return true, nil
		}
	}
	if !targetMatched {
		return false, &Error{Code: ErrUnsupportedRule, RuleID: rule.ID, Offset: -1,
			Message: "conditional block rule has no binding for the fields inside the block"}
	}
	if !applicable {
		return false, &Error{Code: ErrUnsupportedRule, RuleID: rule.ID, Offset: -1,
			Message: "conditional block rule has no binding whose scope covers this operation"}
	}
	return false, nil
}

// conditionRuleReferencesBlockTargets reports whether, for the current
// operation, a conditional-block rule has a binding on a field inside the block
// whose expression itself reads a field inside that same block. Such a rule
// cannot be decided before the block body has been decoded: the fields it reads
// are exactly the fields the block would produce.
func conditionRuleReferencesBlockTargets(rule *Rule, step LayoutStep, md protoreflect.MessageDescriptor, decode bool) bool {
	if rule == nil || rule.Condition == nil {
		return false
	}
	targets := layoutBlockTargetFields(step, md)
	if len(targets) == 0 {
		return false
	}
	for _, binding := range rule.Condition.Bindings {
		if binding.Field.Message != "" && binding.Field.Message != string(md.FullName()) {
			continue
		}
		if binding.Field.Field == "" || !targets[binding.Field.Field] {
			continue
		}
		if !scopeIncludes(binding.Scope, decode) {
			continue
		}
		if conditionExprReadsTarget(binding.Expr, targets, md) {
			return true
		}
	}
	return false
}

func conditionExprReadsTarget(expr *ConditionExpr, targets map[string]bool, md protoreflect.MessageDescriptor) bool {
	if expr == nil {
		return false
	}
	switch {
	case expr.Operand != nil:
		op := expr.Operand
		if op.Kind != operandKindFieldValue && op.Kind != operandKindFieldPresence {
			return false
		}
		if op.Field.Field == "" || !targets[op.Field.Field] {
			return false
		}
		return op.Field.Message == "" || op.Field.Message == string(md.FullName())
	case len(expr.AllOf) > 0:
		for _, child := range expr.AllOf {
			if conditionExprReadsTarget(child, targets, md) {
				return true
			}
		}
	case len(expr.AnyOf) > 0:
		for _, child := range expr.AnyOf {
			if conditionExprReadsTarget(child, targets, md) {
				return true
			}
		}
	case expr.Not != nil:
		return conditionExprReadsTarget(expr.Not, targets, md)
	}
	return false
}

// layoutBlockTargetFields collects the field names governed by one conditional
// block: direct field steps, repeated-element fields and the members of a
// one-of-variant step. Nested blocks contribute their own target fields.
func layoutBlockTargetFields(step LayoutStep, md protoreflect.MessageDescriptor) map[string]bool {
	targets := map[string]bool{}
	var walk func(steps []LayoutStep)
	walk = func(steps []LayoutStep) {
		for _, child := range steps {
			switch child.Kind {
			case layoutStepField, layoutStepLengthField, layoutStepRepeatedElement:
				if child.Field != "" {
					targets[child.Field] = true
				}
			case layoutStepOneofVariant:
				if child.Field != "" {
					if oneof := md.Oneofs().ByName(protoreflect.Name(child.Field)); oneof != nil {
						for i := 0; i < oneof.Fields().Len(); i++ {
							targets[string(oneof.Fields().Get(i).Name())] = true
						}
					}
				}
			}
			if len(child.Steps) > 0 {
				walk(child.Steps)
			}
		}
	}
	walk(step.Steps)
	return targets
}

func (s *Schema) evaluateExpression(expr *ConditionExpr, msg protoreflect.Message, ctx *evalContext) (bool, error) {
	if expr == nil {
		return false, &Error{Code: ErrInvalidDescriptor, Offset: -1, Message: "empty condition expression"}
	}
	switch {
	case expr.Operand != nil:
		return s.evaluateOperand(expr.Operand, msg, ctx)
	case expr.AllOf != nil:
		for _, child := range expr.AllOf {
			ok, err := s.evaluateExpression(child, msg, ctx)
			if err != nil {
				return false, err
			}
			if !ok {
				return false, nil
			}
		}
		return true, nil
	case expr.AnyOf != nil:
		for _, child := range expr.AnyOf {
			ok, err := s.evaluateExpression(child, msg, ctx)
			if err != nil {
				return false, err
			}
			if ok {
				return true, nil
			}
		}
		return false, nil
	case expr.Not != nil:
		ok, err := s.evaluateExpression(expr.Not, msg, ctx)
		if err != nil {
			return false, err
		}
		return !ok, nil
	}
	return false, &Error{Code: ErrUnsupportedRule, Offset: -1, Message: "unknown condition expression node"}
}

func (s *Schema) evaluateOperand(op *ConditionOperand, msg protoreflect.Message, ctx *evalContext) (bool, error) {
	switch op.Kind {
	case operandKindContextFlag:
		if op.ContextKey == "" {
			return false, &Error{Code: ErrInvalidDescriptor, Offset: -1, Message: "context-flag operand has no context key"}
		}
		value, err := ctx.lookupContext(op.ContextKey)
		if err != nil {
			return false, err
		}
		switch op.Operator {
		case conditionOpIsTrue:
			return value, nil
		case conditionOpIsFalse:
			return !value, nil
		}
		return false, &Error{Code: ErrUnsupportedRule, ContextKey: op.ContextKey, Offset: -1,
			Message: "context-flag operand uses an unsupported operator"}

	case operandKindFieldValue:
		fd, value, present, err := s.resolveFieldValue(op.Field, msg, ctx)
		if err != nil {
			return false, err
		}
		// A proto3 implicit-presence scalar always carries its value (default
		// zero). Treat that value as readable for a FIELD_VALUE comparison;
		// explicit presence is still required through present.
		valuePresent := present || implicitScalarValueAvailable(fd)
		want, err := s.operandMatchesFieldValue(op, fd, value, valuePresent)
		if err != nil {
			return false, err
		}
		switch op.Operator {
		case conditionOpEquals, conditionOpIn:
			return want, nil
		case conditionOpNotEquals, conditionOpNotIn:
			return !want, nil
		}
		return false, &Error{Code: ErrUnsupportedRule, Field: string(fd.Name()), Offset: -1,
			Message: "field-value operand uses an unsupported operator"}

	case operandKindFieldPresence:
		fd, _, present, err := s.resolveFieldValue(op.Field, msg, ctx)
		if err != nil {
			return false, err
		}
		_ = fd
		switch op.Operator {
		case conditionOpPresent:
			return present, nil
		case conditionOpAbsent:
			return !present, nil
		}
		return false, &Error{Code: ErrUnsupportedRule, Offset: -1, Message: "field-presence operand uses an unsupported operator"}

	case operandKindMessageDirection:
		if ctx.direction == directionUnspecified {
			return false, &Error{Code: ErrConditionViolation, Offset: -1,
				Message: "direction-dependent rule cannot be evaluated: message direction is unknown"}
		}
		match := false
		for _, d := range op.Directions {
			if d == ctx.direction {
				match = true
				break
			}
		}
		switch op.Operator {
		case conditionOpEquals, conditionOpIn:
			return match, nil
		case conditionOpNotEquals, conditionOpNotIn:
			return !match, nil
		}
		return false, &Error{Code: ErrUnsupportedRule, Offset: -1, Message: "message-direction operand uses an unsupported operator"}

	default:
		return false, &Error{Code: ErrUnsupportedRule, Offset: -1,
			Message: "condition operand kind is not implemented by this engine build"}
	}
}

// resolveMessageInstance finds the live instance of a referenced message in
// the active scope stack. Every matching active scope instance and every
// declared direct child message instance of every active scope is collected as
// one candidate set. A referenced message may be the current message, an
// enclosing (ancestor) message, or a direct child message of any active scope.
// The same live message instance can be reachable both as an active scope and
// as a field of its parent; candidates are deduplicated by actual ProtoBuf
// message instance identity before they are counted. The lookup is by the
// explicitly declared full message name only: a message name is never
// approximated by a field name and no global registry of instances is kept.
// More than one distinct present instance is ambiguous and fails closed; an
// active scope instance is never preferred over a direct child instance. A
// message type that is declared as a direct child but currently absent is
// reported as reachable-but-absent, so a field lookup can return PRESENT=false
// rather than guessing.
func (s *Schema) resolveMessageInstance(name string, msg protoreflect.Message, ctx *evalContext) (protoreflect.Message, bool, bool, error) {
	target := protoreflect.FullName(name)
	scopes := make([]protoreflect.Message, 0, len(safeScopes(ctx))+1)
	if ctx != nil {
		for _, scope := range ctx.scopes {
			scopes = append(scopes, scope.message)
		}
	}
	if len(scopes) == 0 && msg != nil {
		scopes = append(scopes, msg)
	}

	candidates := make([]protoreflect.Message, 0, len(scopes))
	seen := make(map[protoreflect.ProtoMessage]struct{}, len(scopes))
	addCandidate := func(candidate protoreflect.Message) {
		if candidate == nil {
			return
		}
		key := candidate.Interface()
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		candidates = append(candidates, candidate)
	}

	// Active scope instances: the current or an enclosing message instance.
	for _, candidate := range scopes {
		if candidate.Descriptor().FullName() == target {
			addCandidate(candidate)
		}
	}

	// Direct child message instances declared by every active scope. An absent
	// optional child makes the type reachable but contributes no candidate.
	declared := false
	for _, candidate := range scopes {
		md := candidate.Descriptor()
		for i := 0; i < md.Fields().Len(); i++ {
			fd := md.Fields().Get(i)
			if fd.Kind() != protoreflect.MessageKind || fd.IsMap() {
				continue
			}
			if fd.Message().FullName() != target {
				continue
			}
			declared = true
			if fd.IsList() {
				list := candidate.Get(fd).List()
				for j := 0; j < list.Len(); j++ {
					addCandidate(list.Get(j).Message())
				}
				continue
			}
			if fieldIsPresent(candidate, fd) {
				addCandidate(candidate.Get(fd).Message())
			}
		}
	}
	if len(candidates) > 1 {
		return nil, false, true, &Error{Code: ErrUnsupportedRule, MessageTy: name, Offset: -1,
			Message: fmt.Sprintf("condition reference to message %s is ambiguous: %d distinct active instances", name, len(candidates))}
	}
	if len(candidates) == 1 {
		return candidates[0], true, true, nil
	}
	return nil, false, declared, nil
}

func safeScopes(ctx *evalContext) []messageScope {
	if ctx == nil {
		return nil
	}
	return ctx.scopes
}

func (s *Schema) resolveFieldValue(ref FieldRef, msg protoreflect.Message, ctx *evalContext) (protoreflect.FieldDescriptor, int64, bool, error) {
	target := msg
	if ref.Message != "" && ref.Message != string(msg.Descriptor().FullName()) {
		md, err := s.resolveMessage(ref.Message)
		if err != nil {
			return nil, 0, false, err
		}
		instance, present, reachable, err := s.resolveMessageInstance(ref.Message, msg, ctx)
		if err != nil {
			return nil, 0, false, err
		}
		if !reachable {
			return nil, 0, false, &Error{Code: ErrUnsupportedRule, Field: ref.Field, MessageTy: ref.Message, Offset: -1,
				Message: fmt.Sprintf("condition operand references another message (%s) that is not present in the active decode/encode scope", ref.Message)}
		}
		fd := md.Fields().ByName(protoreflect.Name(ref.Field))
		if fd == nil {
			return nil, 0, false, &Error{Code: ErrInvalidDescriptor, Field: ref.Field, MessageTy: ref.Message, Offset: -1,
				Message: "condition operand references an unknown field"}
		}
		if !present {
			return fd, 0, false, nil
		}
		target = instance
	}
	if ref.Field == "" {
		return nil, 0, false, &Error{Code: ErrInvalidDescriptor, Offset: -1, Message: "condition operand has no field reference"}
	}
	fd := target.Descriptor().Fields().ByName(protoreflect.Name(ref.Field))
	if fd == nil {
		return nil, 0, false, &Error{Code: ErrInvalidDescriptor, Field: ref.Field, MessageTy: string(target.Descriptor().FullName()), Offset: -1,
			Message: "condition operand references an unknown field"}
	}
	if fd.IsList() || fd.IsMap() {
		return fd, 0, fieldIsPresent(target, fd), nil
	}
	present := fieldIsPresent(target, fd)
	if !present {
		return fd, 0, false, nil
	}
	return fd, fieldNumeric(target, fd), true, nil
}

// operandMatchesFieldValue compares the operand's integer/enum value set with the
// field value. An absent field never matches a value predicate. The referenced
// field must be a scalar numeric/enum/bool field; a message, list, map, bytes
// or string field is a schema error for a value predicate.
func (s *Schema) operandMatchesFieldValue(op *ConditionOperand, fd protoreflect.FieldDescriptor, value int64, present bool) (bool, error) {
	switch fd.Kind() {
	case protoreflect.BoolKind, protoreflect.EnumKind,
		protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
		protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind,
		protoreflect.Uint32Kind, protoreflect.Fixed32Kind, protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
	default:
		return false, &Error{Code: ErrInvalidDescriptor, Field: string(fd.Name()), Offset: -1,
			Message: fmt.Sprintf("field-value operand references a %s field, which is not a comparable scalar", fd.Kind())}
	}
	if fd.IsList() || fd.IsMap() {
		return false, &Error{Code: ErrInvalidDescriptor, Field: string(fd.Name()), Offset: -1,
			Message: "field-value operand references a repeated field"}
	}
	if len(op.EnumValues) != 0 && fd.Kind() != protoreflect.EnumKind {
		return false, &Error{Code: ErrInvalidDescriptor, Field: string(fd.Name()), Offset: -1,
			Message: "condition operand declares enum value names for a non-enum field"}
	}
	if !present {
		return false, nil
	}
	for _, want := range op.Integers {
		if value == want {
			return true, nil
		}
	}
	if fd.Kind() == protoreflect.EnumKind {
		enum := fd.Enum()
		for _, name := range op.EnumValues {
			v := enum.Values().ByName(protoreflect.Name(name))
			if v == nil {
				return false, &Error{Code: ErrInvalidDescriptor, Field: string(fd.Name()), Offset: -1,
					Message: "condition references an enum value that the field's enum does not declare: " + name}
			}
			if int64(v.Number()) == value {
				return true, nil
			}
		}
	}
	return false, nil
}

// fieldIsPresent applies the schema's presence policy: explicit presence uses
// Has, implicit-presence scalars are present when non-default.
func fieldIsPresent(msg protoreflect.Message, fd protoreflect.FieldDescriptor) bool {
	if fd.IsList() {
		return msg.Get(fd).List().Len() > 0
	}
	if fd.IsMap() {
		return msg.Get(fd).Map().Len() > 0
	}
	if fd.HasPresence() || fd.Kind() == protoreflect.MessageKind || fd.Kind() == protoreflect.GroupKind {
		return msg.Has(fd)
	}
	return implicitScalarNonZero(msg.Get(fd), fd)
}

// implicitScalarValueAvailable reports whether a field is a proto3
// implicit-presence scalar whose value can be compared even when it is the
// default zero. Message, group, bytes, string, list and map fields do not
// qualify; explicit-presence fields still use their presence state.
func implicitScalarValueAvailable(fd protoreflect.FieldDescriptor) bool {
	if fd == nil || fd.IsList() || fd.IsMap() {
		return false
	}
	if fd.HasPresence() || fd.Kind() == protoreflect.MessageKind || fd.Kind() == protoreflect.GroupKind {
		return false
	}
	switch fd.Kind() {
	case protoreflect.BytesKind, protoreflect.StringKind:
		return false
	}
	return true
}

// fieldValueAvailable reports whether a field value can be read from the live
// message instance: explicit presence uses Has, while an implicit-presence
// proto3 scalar exposes its default value (including zero).
func fieldValueAvailable(msg protoreflect.Message, fd protoreflect.FieldDescriptor) bool {
	return fieldIsPresent(msg, fd) || implicitScalarValueAvailable(fd)
}

// countSourceFieldAvailable reports whether a count/source field can be read.
// An implicit-presence proto3 scalar always has a value (its default is zero),
// and zero is a valid element count. Requiring proto presence for such a field
// would reject legal zero-count layouts whose count field is written as 0.
func countSourceFieldAvailable(msg protoreflect.Message, fd protoreflect.FieldDescriptor) bool {
	if fd.IsList() || fd.IsMap() {
		return fieldIsPresent(msg, fd)
	}
	if fd.HasPresence() || fd.Kind() == protoreflect.MessageKind || fd.Kind() == protoreflect.GroupKind {
		return msg.Has(fd)
	}
	return true
}

// implicitScalarNonZero reports whether an implicit-presence scalar carries a
// non-default value.
func implicitScalarNonZero(v protoreflect.Value, fd protoreflect.FieldDescriptor) bool {
	switch fd.Kind() {
	case protoreflect.BoolKind:
		return v.Bool()
	case protoreflect.EnumKind:
		return v.Enum() != 0
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
		protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		return v.Int() != 0
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind, protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return v.Uint() != 0
	case protoreflect.BytesKind:
		return len(v.Bytes()) != 0
	case protoreflect.StringKind:
		return v.String() != ""
	}
	return false
}

// fieldNumeric reads a scalar field as a signed integer.
func fieldNumeric(msg protoreflect.Message, fd protoreflect.FieldDescriptor) int64 {
	v := msg.Get(fd)
	switch fd.Kind() {
	case protoreflect.EnumKind:
		return int64(v.Enum())
	case protoreflect.BoolKind:
		if v.Bool() {
			return 1
		}
		return 0
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
		protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		return v.Int()
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind, protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return int64(v.Uint())
	}
	return 0
}

// validateMessageConditions performs the internal message-local constraint
// walk used by Decode and Encode. It preserves the live scope chain, checks
// repeated-required fields and evaluates conditions derivable from the current
// message. Caller-owned procedure/network flags do not become field-presence
// requirements; conditional wire-layout blocks are still evaluated by the
// wire interpreter at the point where their boundaries are needed.
//
// A conditional field is always checked, whether it is present or absent: an
// absent field cannot skip the condition that controls its presence. The
// condition outcome and the field state must agree:
//
//	condition true  + field present -> pass
//	condition true  + field absent  -> MISSING_MANDATORY
//	condition false + field present -> CONDITION_VIOLATION
//	condition false + field absent  -> pass
//
// A binding whose scope does not cover the current operation does not apply;
// the field keeps its unconditional presence semantics (in particular
// REPEATED_REQUIRED still requires at least one element). A missing binding or
// a missing caller-supplied context key fails closed; neither is defaulted.
//
// Fields without a condition are not evaluated here, so unconditional field
// behavior is unchanged.
func (s *Schema) validateMessageConditions(mt *MessageType, msg protoreflect.Message, ctx *evalContext, decode bool) error {
	// The caller has already placed msg on the scope stack. The walker pushes
	// only child message instances, so each live instance appears exactly once.
	return s.walkMessageConditions(msg, ctx, decode)
}

func (s *Schema) walkMessageConditions(msg protoreflect.Message, ctx *evalContext, decode bool) error {
	md := msg.Descriptor()
	// Message-level layout rules are active for this instance. Checking them
	// here, on the live instance, keeps an unsupported rule in an unselected
	// oneof branch or an absent optional field from blocking the operation.
	if wm, ok := s.wireMeta[md.FullName()]; ok && wm.LayoutRuleID != "" {
		rule, err := s.resolveRule(wm.LayoutRuleID, ruleKindElementLayout)
		if err != nil {
			return err
		}
		if err := s.checkRuleExecutable(rule); err != nil {
			return annotate(err, func(e *Error) { e.MessageTy = string(md.FullName()) })
		}
	}
	if im, ok := s.ieMeta[md.FullName()]; ok && im.ValueLayoutRuleID != "" {
		rule, err := s.resolveRule(im.ValueLayoutRuleID, ruleKindElementLayout)
		if err != nil {
			return err
		}
		if err := s.checkRuleExecutable(rule); err != nil {
			return annotate(err, func(e *Error) { e.MessageTy = string(md.FullName()) })
		}
	}
	plan, err := s.fieldPlan(md)
	if err != nil {
		return err
	}
	for _, f := range plan {
		if f.Meta.DecoderOnly {
			continue
		}
		fd := f.Desc
		present := fieldIsPresent(msg, fd)
		conditionPresent := present
		if f.Condition != nil && s.fieldConditionAffectsWireLayout(f) && implicitScalarValueAvailable(fd) {
			// An implicit-presence scalar always contributes a wire value, even
			// when its default is zero. It satisfies a true layout condition but
			// does not count as explicitly set when that condition is false.
			conditionPresent = true
		}
		requiredRepeated := fd.IsList() && f.Meta.Repetition == repetitionRepeatedRequired
		if conditionPresent || requiredRepeated {
			if err := s.checkFieldRulesExecutable(f); err != nil {
				return annotate(err, func(e *Error) {
					e.MessageTy = string(md.FullName())
					e.Field = string(fd.Name())
				})
			}
		}
		if f.Condition != nil {
			// Message-local parts of the condition are checked even when the
			// field is absent. Caller-owned context flags remain unknown here;
			// structural consumers evaluate them only when they affect layout.
			if err := s.checkRuleExecutable(f.Condition); err != nil {
				return annotate(err, func(e *Error) {
					e.MessageTy = string(md.FullName())
					e.Field = string(fd.Name())
				})
			}
			applies, satisfied, err := s.requiredPresence(f, msg, ctx, decode, present)
			if err != nil {
				return annotate(err, func(e *Error) {
					e.MessageTy = string(md.FullName())
					e.Field = string(fd.Name())
				})
			}
			if applies {
				switch {
				case satisfied && !conditionPresent:
					return &Error{Code: ErrMissingMandatory, RuleID: f.Condition.ID, MessageTy: string(md.FullName()),
						Field: string(fd.Name()), Offset: -1,
						Message: "conditional field is absent while its condition requires presence"}
				case !satisfied && present:
					return &Error{Code: ErrConditionViolation, RuleID: f.Condition.ID, MessageTy: string(md.FullName()),
						Field: string(fd.Name()), Offset: -1,
						Message: "field contradicts its conditional-presence rule"}
				}
			} else if requiredRepeated && !present {
				// The binding scope does not cover this operation, so the
				// condition cannot relax REPEATED_REQUIRED.
				return &Error{Code: ErrMissingMandatory, RuleID: f.Condition.ID, MessageTy: string(md.FullName()),
					Field: string(fd.Name()), Offset: -1,
					Message: "REPEATED_REQUIRED field has no element and its condition does not apply to this operation"}
			}
		} else if requiredRepeated && !present {
			return &Error{Code: ErrMissingMandatory, MessageTy: string(md.FullName()), Field: string(fd.Name()), Offset: -1,
				Message: "REPEATED_REQUIRED field has no element"}
		}

		if fd.Kind() != protoreflect.MessageKind || fd.IsMap() {
			continue
		}
		if fd.IsList() {
			list := msg.Get(fd).List()
			for i := 0; i < list.Len(); i++ {
				child := list.Get(i).Message()
				if err := ctx.withMessage(child, func() error {
					return s.walkMessageConditions(child, ctx, decode)
				}); err != nil {
					return err
				}
			}
			continue
		}
		if present {
			child := msg.Get(fd).Message()
			if err := ctx.withMessage(child, func() error {
				return s.walkMessageConditions(child, ctx, decode)
			}); err != nil {
				return err
			}
		}
	}
	// Consistency rules constrain the live message instance as a whole. They
	// are checked once per instance after the field conditions, by the generic
	// dispatcher; unsupported consistency kinds fail closed when they are
	// actually triggered.
	return s.validateMessageConsistency(msg, ctx)
}

// checkFieldRulesExecutable checks every rule a present field references.
// Rules that only constrain presence/values are checked when the field is
// actually present; a rule on an absent optional field is not needed.
func (s *Schema) checkFieldRulesExecutable(f *Field) error {
	if f == nil {
		return nil
	}
	for _, rule := range []*Rule{
		f.Condition, f.ElementLayout, f.Count, f.LengthDeriv, f.Delegation,
		f.Placement, f.Consistency, f.LengthWidth,
	} {
		if err := s.checkRuleExecutable(rule); err != nil {
			return err
		}
	}
	return nil
}

const (
	necessaryOnly  int32 = 1
	sufficientOnly int32 = 2
	biconditional  int32 = 3
	advisory       int32 = 4
)

// evaluatePresenceExpression evaluates the parts of a field-presence
// condition that are derivable from the current message. Caller-supplied
// context flags are unknown rather than false: a known false local clause can
// still reject a contradictory field, while an unresolved external clause
// cannot make presence mandatory or forbidden.
func (s *Schema) evaluatePresenceExpression(expr *ConditionExpr, msg protoreflect.Message, ctx *evalContext) (value, known bool, err error) {
	if expr == nil {
		return false, false, &Error{Code: ErrInvalidDescriptor, Offset: -1, Message: "empty condition expression"}
	}
	switch {
	case expr.Operand != nil:
		if expr.Operand.Kind == operandKindContextFlag {
			return false, false, nil
		}
		value, err := s.evaluateOperand(expr.Operand, msg, ctx)
		return value, true, err
	case expr.AllOf != nil:
		unknown := false
		for _, child := range expr.AllOf {
			value, known, err := s.evaluatePresenceExpression(child, msg, ctx)
			if err != nil {
				return false, false, err
			}
			if known && !value {
				return false, true, nil
			}
			if !known {
				unknown = true
			}
		}
		if unknown {
			return false, false, nil
		}
		return true, true, nil
	case expr.AnyOf != nil:
		unknown := false
		for _, child := range expr.AnyOf {
			value, known, err := s.evaluatePresenceExpression(child, msg, ctx)
			if err != nil {
				return false, false, err
			}
			if known && value {
				return true, true, nil
			}
			if !known {
				unknown = true
			}
		}
		if unknown {
			return false, false, nil
		}
		return false, true, nil
	case expr.Not != nil:
		value, known, err := s.evaluatePresenceExpression(expr.Not, msg, ctx)
		if err != nil || !known {
			return false, known, err
		}
		return !value, true, nil
	default:
		return false, false, &Error{Code: ErrUnsupportedRule, Offset: -1, Message: "unknown condition expression node"}
	}
}

// requiredPresence checks constraints that can be determined from the current
// message. Caller-supplied procedure/network flags are deliberately not
// interpreted as Codec semantics: the actual wire presence is preserved.
// REPEATED_REQUIRED and message-local conditions remain enforced.
// checkLayoutFieldCondition evaluates a field's presence condition only when
// the field is part of an executable wire layout. In that position the
// condition determines whether bytes are consumed or emitted, so external
// context remains mandatory and fail-closed. Ordinary IE presence conditions
// are handled separately by evaluatePresenceExpression and do not require
// caller-owned business state.
func (s *Schema) fieldConditionHandledBySelfReferentialBlock(f *Field, decode bool) bool {
	if f == nil || f.Condition == nil || f.Desc == nil {
		return false
	}
	md := f.Desc.ContainingMessage()
	for _, layoutRule := range s.rules {
		if layoutRule.ElementLayout == nil {
			continue
		}
		if layoutRule.ElementLayout.ElementMessage != "" && layoutRule.ElementLayout.ElementMessage != string(md.FullName()) {
			continue
		}
		var visit func([]LayoutStep) bool
		visit = func(steps []LayoutStep) bool {
			for _, step := range steps {
				if step.Kind == layoutStepConditionalBlock {
					rule := s.rules[step.ConditionRuleID]
					if conditionRuleReferencesBlockTargets(rule, step, md, decode) {
						return true
					}
				}
				if visit(step.Steps) {
					return true
				}
			}
			return false
		}
		if visit(layoutRule.ElementLayout.Steps) {
			return true
		}
	}
	return false
}

func conditionUsesExternalContext(expr *ConditionExpr) bool {
	if expr == nil {
		return false
	}
	if expr.Operand != nil {
		return expr.Operand.Kind == operandKindContextFlag
	}
	for _, child := range expr.AllOf {
		if conditionUsesExternalContext(child) {
			return true
		}
	}
	for _, child := range expr.AnyOf {
		if conditionUsesExternalContext(child) {
			return true
		}
	}
	return expr.Not != nil && conditionUsesExternalContext(expr.Not)
}

func conditionRuleUsesExternalContext(rule *ConditionRule) bool {
	if rule == nil {
		return false
	}
	for _, binding := range rule.Bindings {
		if conditionUsesExternalContext(binding.Expr) {
			return true
		}
	}
	return false
}

func (s *Schema) fieldConditionHasConditionalBlock(f *Field, decode bool) bool {
	if f == nil || f.Condition == nil || f.Desc == nil {
		return false
	}
	md := f.Desc.ContainingMessage()
	fieldName := string(f.Desc.Name())
	for _, layoutRule := range s.rules {
		if layoutRule.ElementLayout == nil {
			continue
		}
		if layoutRule.ElementLayout.ElementMessage != "" && layoutRule.ElementLayout.ElementMessage != string(md.FullName()) {
			continue
		}
		var visit func([]LayoutStep) bool
		visit = func(steps []LayoutStep) bool {
			for _, step := range steps {
				if step.Kind == layoutStepConditionalBlock && step.ConditionRuleID == f.Condition.ID {
					targets := layoutBlockTargetFields(step, md)
					if targets[fieldName] {
						return true
					}
				}
				if visit(step.Steps) {
					return true
				}
			}
			return false
		}
		if visit(layoutRule.ElementLayout.Steps) {
			return true
		}
	}
	return false
}

func (s *Schema) checkLayoutFieldCondition(f *Field, msg protoreflect.Message, ctx *evalContext, decode bool) (bool, error) {
	if f == nil || f.Condition == nil || f.Condition.Condition == nil {
		return false, nil
	}
	// A conditional block may decide its own presence from fields contained
	// in that block (for example, two fields whose presence is paired). Such a
	// condition cannot be evaluated before the block has been decoded. Defer it
	// to the block's two-pass handling, which reads the candidate block and then
	// evaluates the condition against the populated message.
	if s.fieldConditionHandledBySelfReferentialBlock(f, decode) {
		return false, nil
	}
	binding, hasBinding := s.conditionBindingFor(f.Condition, f.Desc.Name(), msg, decode)
	unframedExternalValue := hasBinding && scopeIncludes(binding.Scope, decode) &&
		conditionUsesExternalContext(binding.Expr) &&
		(f.Desc.Kind() == protoreflect.MessageKind || f.Desc.Kind() == protoreflect.BytesKind) &&
		!s.fieldConditionHasConditionalBlock(f, decode) &&
		f.LengthDeriv == nil && f.Meta.LengthDerivationRuleID == "" &&
		f.Meta.CountRuleID == "" && f.Meta.ElementLayoutRuleID == ""
	applies, satisfied, err := s.evaluateConditionForOperation(f, msg, ctx, decode)
	if err != nil {
		return false, err
	}
	if !applies {
		return false, nil
	}
	hasExplicitValue := fieldIsPresent(msg, f.Desc)
	valueAvailable := hasExplicitValue || implicitScalarValueAvailable(f.Desc)
	if unframedExternalValue && !satisfied && !hasExplicitValue {
		return false, &Error{Code: ErrUnsupportedRule, RuleID: f.Condition.ID, Field: string(f.Desc.Name()), Offset: -1,
			MessageTy: string(msg.Descriptor().FullName()),
			Message:   "an unframed message/bytes field cannot be skipped by an external condition outside a conditional layout block"}
	}
	if !satisfied {
		if !decode && hasExplicitValue {
			return false, &Error{Code: ErrConditionViolation, RuleID: f.Condition.ID, Field: string(f.Desc.Name()), Offset: -1,
				MessageTy: string(msg.Descriptor().FullName()), Message: "layout field is present although its wire condition is false"}
		}
		return true, nil
	}
	if !decode && !valueAvailable {
		return false, &Error{Code: ErrMissingMandatory, RuleID: f.Condition.ID, Field: string(f.Desc.Name()), Offset: -1,
			MessageTy: string(msg.Descriptor().FullName()), Message: "layout field is absent although its wire condition is true"}
	}
	return false, nil
}

func layoutStepsContainField(steps []LayoutStep, fieldName string) bool {
	for _, step := range steps {
		if step.Field == fieldName || layoutStepsContainField(step.Steps, fieldName) {
			return true
		}
	}
	return false
}

func layoutStepsBindConditionToField(steps []LayoutStep, ruleID, fieldName string) bool {
	for _, step := range steps {
		if step.ConditionRuleID == ruleID && (step.Field == fieldName || layoutStepsContainField(step.Steps, fieldName)) {
			return true
		}
		if layoutStepsBindConditionToField(step.Steps, ruleID, fieldName) {
			return true
		}
	}
	return false
}

// fieldConditionAffectsWireLayout identifies field conditions that are also
// consumed by a wire-layout program, or whose field has explicit bit/variable
// positioning. These are structural decisions and must remain fail-closed.
func (s *Schema) fieldConditionAffectsWireLayout(f *Field) bool {
	if f == nil || f.Condition == nil {
		return false
	}
	// An IEI-bearing field is self-framed by its IEI and length metadata. Its
	// presence can be read from the packet itself; a 3GPP business precondition
	// must not be promoted into a wire-layout input.
	if f.Meta.IEI != nil {
		return false
	}
	if f.Meta.VariablePosition || f.Meta.BitOctet != nil || f.Meta.BitMSB != nil || f.Meta.BitWidth != nil {
		return true
	}
	// A conditional block explicitly controls a set of wire fields. Its
	// condition is part of the layout and must remain fail-closed.
	if s.fieldConditionHasConditionalBlock(f, true) || s.fieldConditionHasConditionalBlock(f, false) {
		return true
	}
	if f.Desc.Kind() == protoreflect.MessageKind || f.Desc.Kind() == protoreflect.BytesKind {
		// A caller-supplied condition on an unframed variable-length value
		// leaves the decoder unable to determine the next boundary. Do not guess.
		hasBoundary := f.LengthDeriv != nil || f.Meta.LengthDerivationRuleID != "" ||
			f.Meta.CountRuleID != "" || f.Meta.ElementLayoutRuleID != ""
		if !hasBoundary && conditionRuleUsesExternalContext(f.Condition.Condition) {
			return true
		}
	}
	return false
}

func (s *Schema) requiredPresence(f *Field, msg protoreflect.Message, ctx *evalContext, decode, present bool) (bool, bool, error) {
	if f.Condition != nil && f.Condition.Readiness == readinessSemanticOnly {
		return true, present, nil
	}
	b, ok := s.conditionBindingFor(f.Condition, f.Desc.Name(), msg, decode)
	if ok && scopeIncludes(b.Scope, decode) && (b.PresenceRelation == advisory || b.PresenceRelation == necessaryOnly && !present || b.PresenceRelation == sufficientOnly && present) {
		return true, present || f.Desc.IsList() && f.Meta.Repetition == repetitionRepeatedRequired, nil
	}
	if ok && scopeIncludes(b.Scope, decode) {
		if s.fieldConditionAffectsWireLayout(f) {
			applies, satisfied, err := s.evaluateConditionForOperation(f, msg, ctx, decode)
			if err != nil || !applies {
				return applies, satisfied, err
			}
			// A proto3 implicit-presence scalar always has a wire value, including
			// its default zero. That value satisfies a true layout condition, but
			// the default zero alone does not mean the caller explicitly supplied
			// a field when the condition is false.
			if satisfied && implicitScalarValueAvailable(f.Desc) {
				// Proto3 implicit-presence scalars always contribute their wire
				// value, including zero. Reflection presence is not mandatory
				// when the wire value is already defined by the scalar default.
				return true, true, nil
			}
			return true, satisfied, nil
		}
		satisfied, known, err := s.evaluatePresenceExpression(b.Expr, msg, ctx)
		if err != nil {
			return true, false, err
		}
		if !known {
			// Preserve actual presence when only external business context
			// remains unknown. A locally false clause is still enforceable.
			satisfied = present
		}
		if f.Desc.IsList() && f.Meta.Repetition == repetitionRepeatedRequired {
			satisfied = satisfied || present
		}
		return true, satisfied, nil
	}
	return s.evaluateConditionForOperation(f, msg, ctx, decode)
}
