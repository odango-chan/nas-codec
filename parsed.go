package nascodec

import (
	"fmt"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// Parsed is the structural result of Schema.Parse. It is deliberately distinct
// from Decoded: Parse consumes the complete NAS wire structure and returns the
// dynamic ProtoBuf message, but it has not yet run the post-parse presence and
// consistency validation. Use Schema.Validate to turn a Parsed snapshot into a
// validation result; a successful Parse is not a claim that the protocol
// semantics of the message hold.
//
// A Parsed value stores its own message snapshot, wire octets and the
// caller-supplied context recorded at Parse time. Its read methods return
// independent copies, and the stored snapshot is never exposed: changing a
// returned message, wire slice or context map cannot change what Validate
// examines. A Parsed value is safe for concurrent Validate and read calls.
type Parsed struct {
	schema  *Schema
	mt      *MessageType
	msg     protoreflect.Message
	wire    []byte
	context map[string]bool
}

// Parse performs the structural part of a NAS decode. It resolves the message
// from the wire EPD and message type, consumes the complete header, mandatory
// imperative part and IEI-bearing part, and returns the complete dynamic
// ProtoBuf message. It retains the existing structural, length, boundary, IEI,
// layout and necessary value-range checks; it does not ignore an error to make
// a message parse.
//
// Parse stops before the post-parse presence and consistency walk. A condition
// that is needed to make a structural decision (a conditional block, a oneof
// discriminator, a count or a derived length) is still evaluated while parsing,
// so a missing or contradictory caller context at that stage fails Parse with
// the original error. A purely semantic condition may therefore be left for
// Validate.
//
// The returned snapshot is independent of later changes to nas or opts.Context.
func (s *Schema) Parse(nas []byte, opts DecodeOptions) (*Parsed, error) {
	sess, err := s.beginParse(nas, opts.Context, nil)
	if err != nil {
		return nil, err
	}
	defer sess.close()

	// The session owns freshly allocated message, wire and context values, and
	// no other caller has a reference to them. Transfer them to the snapshot;
	// Parsed's accessors clone on every read.
	return &Parsed{
		schema:  s,
		mt:      sess.mt,
		msg:     sess.msg,
		wire:    sess.wire,
		context: sess.context,
	}, nil
}

// Validate runs the post-parse presence, consistency and repeated-required walk
// against the snapshot of p. It uses a fresh root scope and rebuilds the message
// direction from the parsed message type. The walk itself is the existing
// Decode-direction interpreter, not a second rule engine.
//
// opts.Context may supply additional caller decisions that were not recorded by
// Parse. The parse-time context snapshot is kept as the base. A supplied key
// whose value differs from a key recorded by Parse fails with ErrContextConflict
// and requires Parse to be run again; adding a new key is allowed. The supplied
// map is copied and is not retained by p.
//
// Validate never mutates the stored snapshot: it validates an independent clone
// of the parsed message. A nil, zero, or schema-inconsistent Parsed fails with
// ErrInvalidParsed. Missing caller context returns ErrMissingContext, a
// contradictory condition returns the corresponding condition/mandatory error,
// and a completed check returns nil. Only a nil result means the complete
// post-parse walk passed for this snapshot and this context.
func (s *Schema) Validate(p *Parsed, opts DecodeOptions) error {
	if p == nil {
		return &Error{Code: ErrInvalidParsed, Offset: -1, Message: "nil Parsed snapshot"}
	}
	if p.schema == nil || p.mt == nil || p.msg == nil {
		return &Error{Code: ErrInvalidParsed, Offset: -1, Message: "Parsed has no completed parse snapshot"}
	}
	if p.schema != s {
		return &Error{Code: ErrInvalidParsed, Offset: -1, Message: "Parsed was produced by a different Schema instance; it cannot be validated with this schema"}
	}
	if p.mt.Desc == nil {
		return &Error{Code: ErrInvalidParsed, Offset: -1, Message: "Parsed message type has no descriptor"}
	}
	name := p.mt.Desc.FullName()
	if s.messages[name] != p.mt {
		return &Error{Code: ErrInvalidParsed, Offset: -1, MessageTy: string(name),
			Message: "Parsed message type is not the message type indexed by this Schema"}
	}
	if p.msg.Descriptor().FullName() != name {
		return &Error{Code: ErrInvalidParsed, Offset: -1, MessageTy: string(name),
			Message: fmt.Sprintf("Parsed message descriptor %s differs from the parsed message type %s",
				p.msg.Descriptor().FullName(), name)}
	}
	if err := checkDescriptorCompatibility(p.mt.Desc, p.msg.Descriptor()); err != nil {
		return &Error{Code: ErrInvalidParsed, Offset: -1, MessageTy: string(name),
			Message: "Parsed message snapshot is inconsistent with the schema", Err: err}
	}

	context, err := mergeValidateContext(p.context, opts.Context)
	if err != nil {
		return err
	}
	working := cloneMessage(p.msg)
	ctx := &evalContext{
		schema:      s,
		messageType: p.mt,
		direction:   messageDirection(p.mt.Meta.Direction),
		context:     context,
	}
	ctx.pushScope(working)
	defer ctx.popScope()
	return s.validateMessageConditions(p.mt, working, ctx, true)
}

// mergeValidateContext keeps the parse-time snapshot as the base and adds
// caller-supplied keys for this validation. A conflicting value for a recorded
// key is an explicit error rather than a silent override.
func mergeValidateContext(parsed, supplied map[string]bool) (map[string]bool, error) {
	if parsed == nil && supplied == nil {
		return nil, nil
	}
	merged := make(map[string]bool, len(parsed)+len(supplied))
	for key, value := range parsed {
		merged[key] = value
	}
	for key, value := range supplied {
		if old, ok := merged[key]; ok && old != value {
			return nil, &Error{Code: ErrContextConflict, ContextKey: key, Offset: -1,
				Message: "Validate context value conflicts with the context recorded by Parse; re-parse the wire with the required context"}
		}
		merged[key] = value
	}
	return merged, nil
}

func cloneMessage(msg protoreflect.Message) protoreflect.Message {
	return proto.Clone(msg.Interface()).ProtoReflect()
}

// Schema returns the immutable Schema that produced this snapshot.
func (p *Parsed) Schema() *Schema {
	if p == nil {
		return nil
	}
	return p.schema
}

// MessageType returns the immutable message type metadata resolved by Parse.
func (p *Parsed) MessageType() *MessageType {
	if p == nil {
		return nil
	}
	return p.mt
}

// Message returns an independent clone of the parsed dynamic ProtoBuf message.
// The caller may modify the returned message; the snapshot used by Validate is
// not affected.
func (p *Parsed) Message() proto.Message {
	if p == nil || p.msg == nil {
		return nil
	}
	return proto.Clone(p.msg.Interface())
}

// Wire returns a copy of the exact NAS input octets parsed by Parse.
func (p *Parsed) Wire() []byte {
	if p == nil {
		return nil
	}
	return append([]byte(nil), p.wire...)
}

// Context returns a copy of the caller-supplied context recorded by Parse.
func (p *Parsed) Context() map[string]bool {
	if p == nil {
		return nil
	}
	return cloneDecodeContext(p.context)
}

// DescriptorSHA256 returns the SHA-256 of the descriptor set that produced the
// snapshot.
func (p *Parsed) DescriptorSHA256() string {
	if p == nil || p.schema == nil {
		return ""
	}
	return p.schema.sha256
}

// SchemaVersion returns the schema version of the descriptor set that produced
// the snapshot.
func (p *Parsed) SchemaVersion() string {
	if p == nil || p.schema == nil {
		return ""
	}
	return p.schema.schemaVersion
}

// RulesRegistryVersion returns the embedded rule registry version of the
// descriptor set that produced the snapshot.
func (p *Parsed) RulesRegistryVersion() uint32 {
	if p == nil || p.schema == nil {
		return 0
	}
	return p.schema.registryVersion
}
