// Package nascodec implements Jiesheng (结绳), a descriptor-driven 5GS NAS codec engine.
//
// The engine is not a message-specific NAS parser. It loads a Protocol Buffers
// FileDescriptorSet supplied by the caller. That set must carry NAS wire metadata
// in the typed custom options declared by the public contract in
// contracts/nascodec/v1/nas_options.proto. The engine then interprets that
// metadata with reusable wire primitives:
//
//   - Load parses and validates a FileDescriptorSet and derives an immutable
//     Schema;
//   - Schema.Decode turns plain (unprotected) NAS wire octets into a dynamic
//     Protocol Buffers message described by the same descriptor set;
//   - Schema.Encode turns such a message back into NAS wire octets.
//
// Schema.Parse and Schema.Validate expose the two Decode stages separately.
// Parse consumes the complete wire structure and keeps a private snapshot of
// the message, input octets and context; it does not run the post-parse
// presence walk. Validate runs that existing walk against the snapshot and may
// add caller context that was not supplied during Parse. A successful Parse is
// therefore not a claim that the protocol semantics of the message hold.
//
// No generated Go NAS message structs and no third-party NAS runtime are used.
// Message dispatch is derived from descriptor metadata (extended protocol
// discriminator plus message type), so adding a message that conforms to the
// same contract does not require message-specific Go code.
//
// The engine supports the IE formats V, TV (full octet and type 1 half octet),
// TLV and TLV-E, plus the rule kinds that the contract marks executable. It
// rejects unsupported or incomplete metadata with an explicit error instead of
// skipping it. It does not implement ciphering, integrity protection, or any
// security processing: decoded bytes are plain NAS octets and carry no
// authenticity guarantee.
//
// Loader/registry v7 support is native. Descriptor loading requires an explicit
// NasWireRole on every top-level field of a NAS message (except decoder_only
// fields), validates the two coordinate origins and selector alignment, and
// validates explicit generic security-envelope metadata. Loading an envelope is
// structural only: no ciphering, MAC/SQN verification, security state machine
// or inner plain-NAS dispatch is implemented.
//
// The library bundles no 3GPP specification text, no restricted schema, and no
// captured traffic. Callers provide a schema and test vectors they are entitled
// to use.
package nascodec
