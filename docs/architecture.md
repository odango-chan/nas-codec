# Architecture

## Component map

| Component | Files | Responsibility |
|---|---|---|
| Descriptor loader | `schema.go`, `metadata.go` | Parse the `FileDescriptorSet`, optionally verify a digest, resolve the option extension descriptors from the set itself, decode typed options dynamically (no generated Go types), build the rule registry and message index. |
| Message registry | `message.go` | Index NAS messages by EPD + message type, derive the message-type selector field and the field plan, resolve and kind-check rule references. Explicit envelopes are indexed separately from message-type dispatch. |
| Loader validation | `layout_validation.go`, `references.go` | Validate explicit wire roles, dual-origin coordinates, selector alignment, security-envelope structure, field references and rule payload/kind consistency. |
| Wire primitives | `wire.go` | Bounded octet reader/writer, TS 24.007 bit coordinates, length indicators, IEI framing. |
| IE interpreter | `decode.go`, `encode.go` | V/TV/TLV/TLV-E framing, value structures, duplicate/unknown IEI handling, trailing-octet detection. |
| Rule interpreter | `decode.go`, `encode.go`, `condition.go` | Conditional, element-layout, count, length-derivation and delegated-with-known-boundary execution; explicit fail-closed for everything else. |
| ProtoBuf message builder | `decode.go` | Populate a `dynamicpb.Message` through descriptor reflection; preserve presence, oneof selection, repeated order and enum numeric values. |
| Validator | `decode.go`, `encode.go` | Mandatory header, value ranges, length/count consistency, fixed/spare bit regions, trailing octets, conditional presence, discriminator pairing, descriptor compatibility on encode. |

There are no generated NAS Go structs. The only protocol model is the caller's
`FileDescriptorSet`; the Go structs in `metadata.go` are an execution cache
derived from it at load time.

## Load

```text
descriptor bytes
  -> optional SHA-256 check (only when LoadOptions.ExpectedSHA256 is set)
  -> proto.Unmarshal into descriptorpb.FileDescriptorSet
  -> protodesc.NewFiles: descriptor graph in a protoregistry.Files
  -> resolve the six nascodec.v1 extension descriptors from that graph
  -> per-file (nas_file) metadata: schema version, registry version, identity
  -> decode the embedded rule registry into typed Rule values
  -> scan every message/field: (nas_ie), (nas_wire), (nas_envelope), (nas),
     kind-check rules and validate wire_role only on nas_message fields
  -> validate dual-origin coordinates, selector alignment and header layout
  -> decode the generic security-envelope role/selector/opaque-payload structure
  -> index NAS messages by (EPD, message type); index envelopes separately
  -> resolve every NasFieldReference and nested layout rule; reject cycles
  -> prewarm derived rule caches
```

Any structural inconsistency (missing contract, missing option, unknown rule id,
kind mismatch, duplicate message/IEI, inconsistent versions, missing wire role,
role/metadata contradiction, coordinate overlap/overflow, unaligned selector,
invalid envelope selector/payload) is
`INVALID_DESCRIPTOR`. Optional caller gates are
`DESCRIPTOR_DIGEST_MISMATCH`, `UNSUPPORTED_SCHEMA_VERSION` and
`UNSUPPORTED_REGISTRY_VERSION`. The engine implements only registry v5;
`LoadOptions.SupportedRegistryVersions` can only narrow that native set.

## Decode

```text
NAS octets
  -> EPD = octet 0
  -> message type = octet at the EPD group's selector offset
  -> index lookup (no switch on message type)
  -> read fixed-width mandatory header fields in encoding order
  -> loop over remaining octets:
       resolve IEI -> field (8-bit first, then 4-bit type 1, then alternate IEIs)
       validate presence/condition/duplicate
       read IEI/LI framing -> value octets
       decode the value structure:
           (nas_wire).layout_rule_id -> element layout program
           else -> field plan (bit coordinates, fixed regions, repeated lists)
       populate the dynamic message
  -> Decoded{Schema, MessageType, Message, Wire, provenance}
```

Every step is bounded and position-aware; failures carry an octet `Offset` and,
where known, the responsible `RuleID`, `Field` or `ContextKey`.

## Encode

`Encode` accepts only a `proto.Message` whose descriptor is the NAS message
descriptor from the loaded set (the field-by-field compatibility is checked).
It then:

1. writes the mandatory header fields, validating EPD/message-type against the
   descriptor metadata;
2. for each present IE, evaluates its inclusion condition (missing caller
   context is an error), encodes the value structure, then writes the IEI/LI
   framing;
3. returns the canonical NAS octets.

`proto.Marshal` is never used as the NAS encoder.

## Context decisions

Rules marked `EXECUTABLE_WITH_CONTEXT` are predicates over caller-supplied
booleans. The engine never defaults them: a rule that needs a key absent from
`DecodeOptions.Context`/`EncodeOptions.Context` fails with `MISSING_CONTEXT`.
Condition scope (`ENCODE`, `DECODE`, `BOTH`) decides when the predicate applies.

## Fail-closed policy

A strict codec is more useful than a permissive one for protocol work. The engine
refuses to:

- skip an unknown IEI with a length heuristic;
- accept an alternative codepoint it cannot frame;
- interpret a rule marked `INCOMPLETE`;
- execute a rule kind or layout step it does not implement;
- accept spare bits that do not carry the declared value;
- accept a second occurrence of a non-repeatable IE;
- guess a length, count or oneof member.

Each refusal is a structured error, never a silent default.

## Concurrency

`Load` is the only writer. `Decode`, `Encode` and the schema accessors are
read-only, so a loaded `Schema` can be shared by goroutines. The regression suite
covers this under `go test -race`.

## Dependencies

Standard library plus `google.golang.org/protobuf` (runtime and descriptor
reflection). No NAS runtime, no 5G core implementation, no generated protocol
model, no C dependency.
