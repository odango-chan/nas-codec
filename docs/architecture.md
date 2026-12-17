# Architecture

## Component map

| Component | Files | Responsibility |
|---|---|---|
| Descriptor loader | `schema.go`, `metadata.go` | Parse the `FileDescriptorSet`, optionally verify a digest, resolve the option extension descriptors from the set itself, decode typed options dynamically (no generated Go types), build the rule registry and message index. |
| Message registry | `message.go` | Validate explicit wire roles, derive the fixed header bit layout and selector, split mandatory V/LV/LV-E occurrences, classify optional/conditional IEI fields, index dispatchable messages and non-dispatchable wrappers, and resolve rule references. |
| Loader validation | `layout_validation.go`, `references.go` | Validate explicit wire roles, dual-origin coordinates, selector alignment, security-envelope structure, field references and rule payload/kind consistency. |
| Wire primitives | `wire.go` | Bounded octet reader/writer, TS 24.007 bit coordinates, length indicators, IEI framing. |
| IE interpreter | `decode.go`, `encode.go` | V/T/TV/TLV/TLV-E framing, repeated IE occurrences, value structures, duplicate/unknown IEI handling, trailing-octet detection. |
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
  -> per-file (nas_file) metadata: schema version, registry version (native v5 only), identity
  -> decode the embedded rule registry into typed Rule values and validate rule-kind references
  -> scan every message/field: (nas_ie), (nas_wire), (nas_envelope), (nas)
  -> build field plans; validate explicit wire_role, decoder_only exclusion and unique encoding_order
  -> validate dual-origin coordinates, bit ranges, overlaps, capacities and selector alignment
  -> validate explicit envelope role, composite selector fields/values and opaque-payload boundary
  -> resolve NasFieldReference values and nested rule references; reject missing/wrong-kind references and layout cycles
  -> locate message-type selectors and partition fields into HEADER, mandatory imperative and optional/conditional IE parts
  -> derive fixed header and mandatory V layouts, shared-octet positions and selector offsets
  -> index dispatchable NAS messages by (EPD, message type); index non-dispatchable envelopes separately
  -> prewarm derived rule caches
```

Any structural inconsistency (missing contract, missing option, unknown rule id,
kind mismatch, duplicate message/IEI, inconsistent versions, missing or
contradictory wire role, invalid coordinate range/overlap, unaligned selector,
malformed envelope, unresolved field reference or layout cycle) is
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
  -> read the fixed V header through the derived bit layout (half-octet fields
     can share an octet; the selector is located from the same layout)
  -> read the mandatory imperative part: leading fixed V fields through their
     derived bit layout, then LV/LV-E fields in encoding order
  -> loop over remaining octets:
       resolve IEI -> field (8-bit first, then 4-bit type 1, then alternate IEIs)
        validate condition and duplicate (non-repeatable only); repeated fields
        append one ProtoBuf list element per occurrence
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
   descriptor metadata, through the same derived bit layout used by Decode;
2. writes the mandatory imperative part (its fixed V block, then LV/LV-E);
3. for each present IE, evaluates its inclusion condition against the containing
   message (missing caller context is an error), encodes the value structure,
   then writes the IEI/LI framing; a repeated IE writes one framed occurrence
   per list element in list order;
4. returns the canonical NAS octets.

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
- invent a message type for a message that declares none;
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
