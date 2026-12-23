//go:build phase2ediag

package nascodec

import (
	"errors"
	"fmt"
	"runtime"
	"sort"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// This file is compiled only with -tags phase2ediag. It installs an internal
// observer on the production interpreter and adds read-only experiment entry
// points. The default build, its public API and its Decode/Encode semantics are
// untouched.

const (
	Phase2EStageWireDecode         = "WIRE_STRUCTURE_DECODE"
	Phase2EStageWireEncode         = "WIRE_STRUCTURE_ENCODE"
	Phase2EStageLengthCount        = "LENGTH_COUNT"
	Phase2EStageOneofDiscriminator = "ONEOF_DISCRIMINATOR"
	Phase2EStageConditionalBlock   = "CONDITIONAL_BLOCK"
	Phase2EStagePostParsePresence  = "POST_PARSE_PRESENCE"
	Phase2EStageEncodePrecheck     = "ENCODE_PRECHECK"
)

// Phase2EEvent is one observed MISSING_CONTEXT occurrence. Stage is the call
// path that needed the key; the remaining flags describe how the dependency is
// consumed by the current schema metadata.
type Phase2EEvent struct {
	ContextKey       string   `json:"context_key"`
	Operation        string   `json:"operation"`
	Stage            string   `json:"stage"`
	Decode           bool     `json:"decode"`
	RuleID           string   `json:"rule_id,omitempty"`
	Field            string   `json:"field,omitempty"`
	MessageType      string   `json:"message_type,omitempty"`
	CallSite         string   `json:"call_site,omitempty"`
	CallStack        []string `json:"call_stack,omitempty"`
	WireStructure    bool     `json:"wire_structure"`
	LengthCount      bool     `json:"length_count"`
	Oneof            bool     `json:"oneof_discriminator"`
	ConditionalBlock bool     `json:"conditional_block"`
	SemanticOnly     bool     `json:"post_parse_semantic_only"`
	EncodePrecheck   bool     `json:"encode_precheck"`
	ExternalState    bool     `json:"external_business_state"`
}

// Phase2ETrace is the diagnostic result of one production Decode or Encode
// call executed with instrumentation.
type Phase2ETrace struct {
	Operation string         `json:"operation"`
	Events    []Phase2EEvent `json:"events"`
}

type phase2eFrame struct {
	Function string
	File     string
	Line     int
}

type phase2eObserverState struct {
	schema    *Schema
	operation string

	ruleID      string
	field       string
	messageType string
	decode      bool

	events []Phase2EEvent
}

func (o *phase2eObserverState) noteCondition(ruleID, field, messageType string, decode bool) {
	if o == nil {
		return
	}
	o.ruleID = ruleID
	o.field = field
	o.messageType = messageType
	o.decode = decode
}

func capturePhase2EFrames(skip int) []phase2eFrame {
	pcs := make([]uintptr, 48)
	n := runtime.Callers(skip, pcs)
	if n == 0 {
		return nil
	}
	it := runtime.CallersFrames(pcs[:n])
	frames := make([]phase2eFrame, 0, n)
	for {
		f, more := it.Next()
		frames = append(frames, phase2eFrame{Function: f.Function, File: f.File, Line: f.Line})
		if !more {
			break
		}
	}
	return frames
}

func containsAny(s string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(s, needle) {
			return true
		}
	}
	return false
}

func classifyPhase2EStage(frames []phase2eFrame, operation string) (string, string) {
	for _, f := range frames {
		fn := f.Function
		switch {
		case containsAny(fn, "validateMessageConditions", "walkMessageConditions"):
			if operation == "ENCODE" {
				return Phase2EStageEncodePrecheck, fmt.Sprintf("%s (%s:%d)", fn, f.File, f.Line)
			}
			return Phase2EStagePostParsePresence, fmt.Sprintf("%s (%s:%d)", fn, f.File, f.Line)
		case containsAny(fn, "evaluateRuleForBlock"):
			return Phase2EStageConditionalBlock, fmt.Sprintf("%s (%s:%d)", fn, f.File, f.Line)
		case containsAny(fn, "valueOneofSelectionRequired", "selectedOneofMemberForEncode",
			"checkFallbackSelection", "validateOneofDiscriminatorForEncode", "layoutOneof"):
			return Phase2EStageOneofDiscriminator, fmt.Sprintf("%s (%s:%d)", fn, f.File, f.Line)
		case containsAny(fn, "deriveCount", "resolveListLength"):
			return Phase2EStageLengthCount, fmt.Sprintf("%s (%s:%d)", fn, f.File, f.Line)
		case containsAny(fn, "decodeValueFields", "decodeLayoutSteps", "decodeLayout",
			"decodeMessageValue", "decodeRepeatedElement", "decodeLayoutSteps",
			"checkOneofDecode", "decodeOneof", "valuePlan", "layoutBytes"):
			return Phase2EStageWireDecode, fmt.Sprintf("%s (%s:%d)", fn, f.File, f.Line)
		case containsAny(fn, "encodeLayoutSteps", "encodeLayout", "encodeValueFields",
			"encodeMessageValue", "encodeRepeatedElement", "writeValuePlan", "layoutEncode"):
			return Phase2EStageWireEncode, fmt.Sprintf("%s (%s:%d)", fn, f.File, f.Line)
		}
	}
	if operation == "ENCODE" {
		return Phase2EStageWireEncode, ""
	}
	return Phase2EStageWireDecode, ""
}

func (o *phase2eObserverState) missingContext(key string) {
	if o == nil {
		return
	}
	frames := capturePhase2EFrames(3)
	stage, site := classifyPhase2EStage(frames, o.operation)
	ev := Phase2EEvent{
		ContextKey:  key,
		Operation:   o.operation,
		Stage:       stage,
		Decode:      o.decode,
		RuleID:      o.ruleID,
		Field:       o.field,
		MessageType: o.messageType,
		CallSite:    site,
		WireStructure: stage == Phase2EStageWireDecode || stage == Phase2EStageWireEncode ||
			stage == Phase2EStageConditionalBlock || stage == Phase2EStageOneofDiscriminator ||
			stage == Phase2EStageLengthCount,
		LengthCount:      stage == Phase2EStageLengthCount,
		Oneof:            stage == Phase2EStageOneofDiscriminator,
		ConditionalBlock: stage == Phase2EStageConditionalBlock,
		SemanticOnly:     stage == Phase2EStagePostParsePresence,
		EncodePrecheck:   stage == Phase2EStageEncodePrecheck,
		ExternalState:    true,
	}
	if o.schema != nil && o.field != "" && o.messageType != "" {
		if byName, ok := o.schema.fieldByName[protoreflect.FullName(o.messageType)]; ok {
			if f, ok := byName[protoreflect.Name(o.field)]; ok {
				if f.Meta.CountRuleID != "" || f.Meta.LengthDerivationRuleID != "" ||
					f.Meta.LengthWidthRuleID != "" || f.Meta.CountSourceField != "" {
					ev.LengthCount = true
					ev.WireStructure = true
				}
				if f.Desc != nil && f.Desc.ContainingOneof() != nil && !f.Desc.ContainingOneof().IsSynthetic() {
					ev.Oneof = true
					ev.WireStructure = true
				}
			}
		}
	}
	for i := 0; i < len(frames) && i < 24; i++ {
		ev.CallStack = append(ev.CallStack, frames[i].Function)
	}
	o.events = append(o.events, ev)
}

// DecodePhase2E runs the production Decode path with an observer. The return
// value and error are exactly what Schema.Decode would return.
func DecodePhase2E(s *Schema, nas []byte, opts DecodeOptions) (*Decoded, error, *Phase2ETrace) {
	obs := &phase2eObserverState{schema: s, operation: "DECODE"}
	d, err := s.decode(nas, opts, decodeHooks{observer: obs})
	return d, err, &Phase2ETrace{Operation: "DECODE", Events: obs.events}
}

// EncodePhase2E runs the production Encode path with an observer. The return
// value and error are exactly what Schema.Encode would return.
func EncodePhase2E(s *Schema, msg proto.Message, opts EncodeOptions) ([]byte, error, *Phase2ETrace) {
	obs := &phase2eObserverState{schema: s, operation: "ENCODE"}
	out, err := s.encode(msg, opts, obs)
	return out, err, &Phase2ETrace{Operation: "ENCODE", Events: obs.events}
}

// Phase2EResearchDecode is the controlled-experiment result. It never marks a
// result as verified: ValidationComplete is true only when the complete
// validation walk, including consistency rules, produced no diagnostic.
type Phase2EResearchDecode struct {
	Decoded            *Decoded      `json:"-"`
	Trace              *Phase2ETrace `json:"trace"`
	WireComplete       bool          `json:"wire_complete"`
	ValidationComplete bool          `json:"validation_complete"`
	Recoverable        bool          `json:"recoverable"`
	OtherError         string        `json:"other_error,omitempty"`
}

// DecodePhase2EResearch parses the wire with the production parser and then
// runs a tolerant post-parse validation. It is intentionally a separate
// entry point and exists only in the phase2ediag build. Missing context keys
// are reported as indetermined validation, never as a successful verification.
func DecodePhase2EResearch(s *Schema, nas []byte, opts DecodeOptions) (*Phase2EResearchDecode, error) {
	obs := &phase2eObserverState{schema: s, operation: "DECODE"}
	var other string
	validate := func(mt *MessageType, msg protoreflect.Message, ctx *evalContext) error {
		if err := s.walkMessageConditionsLenient(msg, ctx, true); err != nil {
			other = err.Error()
		}
		return nil
	}
	d, err := s.decode(nas, opts, decodeHooks{observer: obs, validate: validate})
	if err != nil {
		return nil, err
	}
	res := &Phase2EResearchDecode{
		Decoded:      d,
		Trace:        &Phase2ETrace{Operation: "DECODE", Events: obs.events},
		WireComplete: true,
		OtherError:   other,
	}
	res.ValidationComplete = len(obs.events) == 0 && other == ""
	res.Recoverable = len(obs.events) > 0 && other == ""
	return res, nil
}

// walkMessageConditionsLenient mirrors walkMessageConditions, but treats a
// MISSING_CONTEXT as an indetermined condition instead of aborting the walk.
// Every other validation remains fatal and is returned unchanged. The caller
// records the missing events through the observer.
func (s *Schema) walkMessageConditionsLenient(msg protoreflect.Message, ctx *evalContext, decode bool) error {
	md := msg.Descriptor()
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
		requiredRepeated := fd.IsList() && f.Meta.Repetition == repetitionRepeatedRequired
		if present || requiredRepeated {
			if err := s.checkFieldRulesExecutable(f); err != nil {
				return annotate(err, func(e *Error) {
					e.MessageTy = string(md.FullName())
					e.Field = string(fd.Name())
				})
			}
		}
		if f.Condition != nil {
			if err := s.checkRuleExecutable(f.Condition); err != nil {
				return annotate(err, func(e *Error) {
					e.MessageTy = string(md.FullName())
					e.Field = string(fd.Name())
				})
			}
			applies, satisfied, err := s.evaluateConditionForOperation(f, msg, ctx, decode)
			if err != nil {
				if !errors.Is(err, &Error{Code: ErrMissingContext}) {
					return annotate(err, func(e *Error) {
						e.MessageTy = string(md.FullName())
						e.Field = string(fd.Name())
					})
				}
			} else if applies {
				switch {
				case satisfied && !present:
					return &Error{Code: ErrMissingMandatory, RuleID: f.Condition.ID, MessageTy: string(md.FullName()),
						Field: string(fd.Name()), Offset: -1,
						Message: "conditional field is absent while its condition requires presence"}
				case !satisfied && present:
					return &Error{Code: ErrConditionViolation, RuleID: f.Condition.ID, MessageTy: string(md.FullName()),
						Field: string(fd.Name()), Offset: -1,
						Message: "field contradicts its conditional-presence rule"}
				}
			} else if requiredRepeated && !present {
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
					return s.walkMessageConditionsLenient(child, ctx, decode)
				}); err != nil {
					return err
				}
			}
			continue
		}
		if present {
			child := msg.Get(fd).Message()
			if err := ctx.withMessage(child, func() error {
				return s.walkMessageConditionsLenient(child, ctx, decode)
			}); err != nil {
				return err
			}
		}
	}
	return s.validateMessageConsistency(msg, ctx)
}

// Phase2EStaticContext is the schema-wide static classification of one
// context key. It is independent of the corpus and records where the schema
// actually consumes the key.
type Phase2EStaticContext struct {
	ContextKey       string   `json:"context_key"`
	RuleIDs          []string `json:"rule_ids"`
	TopLevelSemantic bool     `json:"top_level_semantic"`
	ValueStructure   bool     `json:"value_structure"`
	ConditionalBlock bool     `json:"conditional_block"`
	Oneof            bool     `json:"oneof_discriminator"`
	LengthCount      bool     `json:"length_count"`
	WireStructure    bool     `json:"wire_structure"`
}

// Phase2EStaticContextKeys scans the loaded descriptor for every conditional
// context-key operand even when the corpus never exercises it.
func Phase2EStaticContextKeys(s *Schema) []Phase2EStaticContext {
	entries := map[string]*Phase2EStaticContext{}
	ensure := func(key string) *Phase2EStaticContext {
		e := entries[key]
		if e == nil {
			e = &Phase2EStaticContext{ContextKey: key}
			entries[key] = e
		}
		return e
	}
	var collect func(*ConditionExpr, func(string))
	collect = func(expr *ConditionExpr, fn func(string)) {
		if expr == nil {
			return
		}
		if expr.Operand != nil && expr.Operand.ContextKey != "" {
			fn(expr.Operand.ContextKey)
		}
		for _, child := range expr.AllOf {
			collect(child, fn)
		}
		for _, child := range expr.AnyOf {
			collect(child, fn)
		}
		collect(expr.Not, fn)
	}
	for id, rule := range s.rules {
		if rule.Condition != nil {
			for _, binding := range rule.Condition.Bindings {
				collect(binding.Expr, func(key string) {
					e := ensure(key)
					e.RuleIDs = appendUniqueString(e.RuleIDs, id)
				})
			}
		}
		if rule.ElementLayout != nil {
			var walk func([]LayoutStep)
			walk = func(steps []LayoutStep) {
				for _, step := range steps {
					if step.ConditionRuleID != "" {
						if blockRule := s.rules[step.ConditionRuleID]; blockRule != nil && blockRule.Condition != nil {
							for _, binding := range blockRule.Condition.Bindings {
								collect(binding.Expr, func(key string) {
									e := ensure(key)
									e.ConditionalBlock = true
									e.WireStructure = true
									e.RuleIDs = appendUniqueString(e.RuleIDs, step.ConditionRuleID)
								})
							}
						}
					}
					walk(step.Steps)
				}
			}
			walk(rule.ElementLayout.Steps)
		}
	}
	for messageName, fields := range s.fieldsByMessage {
		mt := s.messages[messageName]
		dispatchable := mt != nil && mt.Dispatchable
		for _, field := range fields {
			if field.Condition == nil || field.Condition.Condition == nil {
				continue
			}
			structuralValue := !dispatchable
			oneof := field.Desc.ContainingOneof() != nil && !field.Desc.ContainingOneof().IsSynthetic()
			lengthCount := field.Meta.CountRuleID != "" || field.Meta.LengthDerivationRuleID != "" ||
				field.Meta.LengthWidthRuleID != "" || field.Meta.CountSourceField != ""
			for _, binding := range field.Condition.Condition.Bindings {
				collect(binding.Expr, func(key string) {
					e := ensure(key)
					e.RuleIDs = appendUniqueString(e.RuleIDs, field.Condition.ID)
					if structuralValue {
						e.ValueStructure = true
						e.WireStructure = true
					}
					if oneof {
						e.Oneof = true
						e.WireStructure = true
					}
					if lengthCount {
						e.LengthCount = true
						e.WireStructure = true
					}
					if dispatchable && !oneof && !lengthCount {
						e.TopLevelSemantic = true
					}
				})
			}
		}
	}
	out := make([]Phase2EStaticContext, 0, len(entries))
	for _, e := range entries {
		sort.Strings(e.RuleIDs)
		out = append(out, *e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ContextKey < out[j].ContextKey })
	return out
}

func appendUniqueString(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}
