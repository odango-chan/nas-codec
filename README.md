# 结绳 Jiesheng

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="brand/assets/jiesheng-lockup-horizontal-reverse.svg">
  <img alt="结绳 Jiesheng — B3-2-open working logo candidate" src="brand/assets/jiesheng-lockup-horizontal.svg" width="480">
</picture>

**Schema-driven Protocol Codec Infrastructure for Go**

`nas-codec` remains the GitHub repository and Go module identifier; the project brand is `结绳 Jiesheng`. The Go import path and package name are unchanged.

A descriptor-driven 5GS NAS codec engine for Go. It is distributed as a Go library; the project does not ship a first-party UI, CLI, or network service.

`nas-codec` decodes plain (unprotected) 5GS NAS wire octets into dynamic
Protocol Buffers messages and encodes such messages back into NAS wire octets.
The only protocol model it uses is a Protocol Buffers `FileDescriptorSet` that
the caller supplies and that carries NAS wire metadata in the typed custom
options declared by this repository's public contract.

The engine is generic: message dispatch, information-element framing, bit
layout, conditional presence, counts and derived lengths are all interpreted
from descriptor metadata. Adding a message or information element that conforms
to the contract does not require message-specific Go code.

- Module: `github.com/odango-chan/nas-codec`
- Brand identity: [结绳 Jiesheng](brand/README.md). B3-2-open remains a working candidate, not a final approved mark. The full mark is recommended from 64px; the horizontal micro adaptation is recommended at 32px and above, limited to inline use with the name at 24px, and not approved at 16px.
- License: [0BSD](LICENSE)
- Public contract: [`contracts/nascodec/v1/nas_options.proto`](contracts/nascodec/v1/nas_options.proto)
- Rule registry: **v7 only** (the engine rejects v1 and unknown generations with `UNSUPPORTED_REGISTRY_VERSION`).
- Phase 2-B Loader report: [phase2b-loader-registry-v5.md](docs/phase2b-loader-registry-v5.md)
- Phase 2-C generic wire report: [phase2c-generic-wire.md](docs/phase2c-generic-wire.md)
- Phase 2-D.1 LENGTH_WIDTH / cross-message report: [phase2d1-length-width-crossref.md](docs/phase2d1-length-width-crossref.md)
- Phase 2-D.2-A conditional presence / consistency report: [phase2d2a-conditional-presence-consistency.md](docs/phase2d2a-conditional-presence-consistency.md)
- Phase 2-D.2-B conditional-block encode report: [phase2d2b-conditional-block-encode.md](docs/phase2d2b-conditional-block-encode.md)
- Phase 2-D.3 cumulative report: [phase2d3-overnight-report.md](docs/phase2d3-overnight-report.md) (includes Round 2, Round 3, Round 4, Round 5 and Round 6)
- Round 3 fixed value-plan report: [phase2d3-round3-fixed-value-plan.md](docs/phase2d3-round3-fixed-value-plan.md)
- Round 4 value-structure report: [phase2d3-round4-value-structure.md](docs/phase2d3-round4-value-structure.md)
- Round 5 alternate-IEI report: [phase2d3-round5-alternate-iei.md](docs/phase2d3-round5-alternate-iei.md)
- Round 6 shared-discriminator-octet report: [phase2d3-round6-shared-discriminator-octet.md](docs/phase2d3-round6-shared-discriminator-octet.md)
- Phase 2-F.1 Parse / Validate report: [phase2f1-parse-validation-report.md](docs/phase2f1-parse-validation-report.md)
- Status: migrated, tested, not released. See [PROVENANCE.md](PROVENANCE.md).
- Round 1 report: [full-schema-round1-report.md](docs/full-schema-round1-report.md)
- Round 1.1 report: [full-schema-round1-1-report.md](docs/full-schema-round1-1-report.md)
- Round 1.2 report: [full-schema-round1-2-report.md](docs/full-schema-round1-2-report.md)

## Design

- The caller provides a `FileDescriptorSet` compiled with `--include_imports`
  from a schema that imports `nascodec/v1/nas_options.proto`.
- `Load` validates the descriptor set and derives an immutable `Schema`.
- `Schema.Decode` resolves the message from the wire extended protocol
  discriminator plus message type, then builds a `dynamicpb.Message` described by
  the same descriptor set.
- Mandatory header fields (through and including the message-type selector) are
  placed from their bit/octet metadata, so two half-octet fields can share one
  octet and the selector offset is derived from the same layout. The mandatory
  imperative part after the selector carries no-IEI `V`, `LV` and `LV-E` fields
  before the optional IEI part; a leading fixed V block can also share half
  octets.
- Field presence, not the presence of an IEI, decides the wire role. Optional
  IEI-bearing fields and conditional IEI-bearing fields are classified
  separately. Mandatory IEI occurrences are not implemented and are rejected at
  Load instead of being indexed as optional IEs.
- A message with no message type (for example a security-protected wrapper) is
  loaded and described but is not dispatchable and receives no invented message
  type.
- `Schema.Encode` walks the same metadata and produces the NAS octets. It never
  uses `proto.Marshal` as the NAS encoder.
- Unsupported or incomplete metadata fails closed with a structured error. The
  engine never guesses a wire boundary, a caller decision, or an unknown IEI.

The library does not perform ciphering, integrity protection, message
authentication, or any security processing. Decoded NAS octets are plain,
unauthenticated bytes; security is the caller's responsibility. The
security-protected wrapper descriptor can be loaded and its fields can be
carried as typed values, but the engine does not compute or verify MACs and the
wrapper is not part of EPD/message-type dispatch. A caller must deliver plain
frames to `Schema.Decode`; automatically distinguishing a protected outer frame
from a plain message is outside the plain-codec contract.

The engine has no dependency on any NAS runtime, 5G core implementation, or
vendor protocol model. Its only third-party dependency is
`google.golang.org/protobuf`.

## Loader / Registry v7

Schema 2.4.0 declares the presence relation on each conditional binding. See [Phase 2-F.3](docs/phase2f3.md).

This implementation delivers the Phase 2-B Loader work. It is **not** a claim that the
whole Phase 2 capability upgrade is complete.

- The engine natively supports **only rule registry v7**. There is no registry
  v1 compatibility interpreter. `LoadOptions.SupportedRegistryVersions` can only
  narrow the native set; a caller cannot enable a version this build does not
  implement.
- Top-level fields of a `(nascodec.v1.nas_message)` must declare an explicit
  `wire_role` (`HEADER`, `SPARE_HALF_OCTET`, `MANDATORY_IE`, `OPTIONAL_IE`).
  `decoder_only` is independent metadata, not a wire role, and an IE value
  field must not declare a role. Missing and `UNSPECIFIED` roles fail closed.
- Header/mandatory fields use the NAS Message first-octet origin; fields inside
  an IE value structure use the IE Value Part origin. The Loader checks range,
  overflow, overlap and selector alignment; it does not add a `coordinate_base`.
- Explicit generic security-envelope metadata (`(nascodec.v1.nas_envelope)`)
  carries an envelope role, a composite selector over real fields/enums, and an
  opaque-payload boundary. The Loader validates the structure. It does not
  decrypt, verify a MAC, run a security state machine, or dispatch the inner
  plain NAS message.
- The complete generated ca-schemas 5GS NAS DescriptorSet loads with the
  untrimmed descriptor. The 670 top-level fields classify as 195 `HEADER`, 46
  `SPARE_HALF_OCTET`, 63 `MANDATORY_IE`, 365 `OPTIONAL_IE`, plus 1 decoder-only
  field. The 365 optional-role fields include 362 optional and 3 conditional
  occurrences; there is no `CONDITIONAL_IE` wire role.
- Valid `INCOMPLETE` rules load; they still fail closed when a runtime operation
  actually needs them. Rule payloads, field references and nested layout
  references are resolved at Load; layout cycles are rejected.

Contract, Schema and Registry are distinct versions: `nascodec.v1` and registry
v5 are unchanged by Phase 2-B; the schema version follows the ca-schemas
package's own rules. See [docs/phase2b-loader-registry-v5.md](docs/phase2b-loader-registry-v5.md).

The engine has no dependency on any NAS runtime, 5G core implementation, or
vendor protocol model. Its only third-party dependency is
`google.golang.org/protobuf`.


## Install

```sh
go get github.com/odango-chan/nas-codec
```

The repository is not tagged or released yet, so `go get` resolves a
pseudo-version from a commit until a release is authorized.

## Quick start

```go
package main

import (
	"encoding/hex"
	"fmt"
	"log"
	"os"

	nascodec "github.com/odango-chan/nas-codec"
)

func main() {
	// Compiled from a schema that imports nascodec/v1/nas_options.proto with
	// protoc --include_imports. The committed file below is the synthetic
	// example schema that ships with this repository.
	descriptorSet, err := os.ReadFile("testdata/schema/example.descriptor.pb")
	if err != nil {
		log.Fatal(err)
	}
	schema, err := nascodec.Load(descriptorSet, nascodec.LoadOptions{
		// Optional: pin the exact descriptor bytes. The engine has no default
		// digest binding; when the field is empty the digest is not checked.
		ExpectedSHA256: "",
	})
	if err != nil {
		log.Fatal(err)
	}

	// One synthetic message: EPD 0x7E, session identity 6, PTI 1, message type
	// 0xE1, one TLV information element.
	wire, err := hex.DecodeString("7e0601e12102ac2a")
	if err != nil {
		log.Fatal(err)
	}
	// The synthetic schema has context-gated fields. The caller declares the
	// external preconditions explicitly; a missing key is never defaulted.
	context := map[string]bool{
		"sample_feature_requested": false,
		"sample_feature_forced":    true,
	}
	decoded, err := schema.Decode(wire, nascodec.DecodeOptions{Context: context})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(decoded.MessageType.Meta.Name)

	// The decoded message is an ordinary proto.Message built from the
	// descriptor set, so it can be exchanged as Protocol Buffers binary data.
	// Encode it back to NAS only through the engine.
	encoded, err := schema.Encode(decoded.Message, nascodec.EncodeOptions{
		// Context carries the caller decisions required by
		// EXECUTABLE_WITH_CONTEXT rules. Missing keys are an error.
		Context: context,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%x\n", encoded)
}
```

A runnable example exists in [`example_test.go`](example_test.go) against the
synthetic schema in [`testdata/schema`](testdata/schema/example.proto).

A source-fixture example exists in [`examples/newnas`](examples/newnas/README.md).
It preserves a project-owned, vendor-specific NewNAS Draft extension; it is not
a 3GPP standard and is never loaded automatically by the library. Its extracted
eight-rule registry comes from source Registry generation 6 and is intentionally
rejected by this v7-only engine with `UNSUPPORTED_REGISTRY_VERSION`. The example
is retained for schema study and future cross-validation; NewNAS Decode/Encode
is `NOT_RUN`.

## Public API

| Symbol | Purpose |
|---|---|
| `Load(descriptorSet []byte, opts LoadOptions) (*Schema, error)` | Parse and validate a `FileDescriptorSet`, derive the immutable schema. |
| `LoadOptions.ExpectedSHA256` | Optional expected descriptor SHA-256. Empty means "do not pin"; a supplied value is verified strictly and case-insensitively. |
| `LoadOptions.SupportedSchemaVersions` | Optional caller restriction on the `schema_version` declared by the schema files. Empty accepts the declared version. |
| `LoadOptions.SupportedRegistryVersions` | Optional caller restriction on the embedded rule registry version. Empty accepts the engine's closed set `{5}`. A caller list can only narrow that set; it cannot enable an unimplemented version. |
| `(*Schema).Decode(nas []byte, opts DecodeOptions) (*Decoded, error)` | Decode one plain NAS message. |
| `(*Schema).Parse(nas []byte, opts DecodeOptions) (*Parsed, error)` | Consume the complete NAS wire structure and return the dynamic message snapshot. Post-parse presence semantics are not run yet. A context that affects structural decisions is still required during Parse. |
| `(*Schema).Validate(p *Parsed, opts DecodeOptions) error` | Run the independent post-parse presence/consistency walk on a Parsed snapshot. `opts.Context` may add keys; a value that conflicts with the parse-time snapshot returns `CONTEXT_CONFLICT` and requires re-parsing. Missing keys return `MISSING_CONTEXT`. |
| `DecodeOptions.Context` | Caller decisions for conditional rules (`map[string]bool`). A conditional field is evaluated even when absent; missing keys fail closed. |
| `Decoded.MessageType` | Resolved message descriptor metadata (EPD, message type, direction, ...). |
| `Decoded.Message` | `proto.Message` (dynamic message) described by the supplied descriptor set. |
| `Decoded.DescriptorSHA256`, `SchemaVersion`, `RulesRegistryVersion` | Provenance of the loaded schema. |
| `Parsed.Message()`, `Parsed.Wire()`, `Parsed.Context()` | Independent copies of the parsed dynamic message, the exact input octets and the context recorded by Parse. Mutating them cannot change the stored snapshot or a later Validate result. |
| `Parsed.MessageType()`, `Parsed.Schema()`, `Parsed.DescriptorSHA256()`, `SchemaVersion()`, `RulesRegistryVersion()` | Parse provenance and the resolved message type. |
| `(*Schema).Encode(message proto.Message, opts EncodeOptions) ([]byte, error)` | Encode a message built from the same descriptor set. |
| `EncodeOptions.Context` | Caller decisions for conditional rules. |
| `(*Schema).DescriptorSHA256`, `SchemaVersion`, `RulesRegistryVersion`, `Specification`, `Messages`, `MessageByFullName`, `Rule`, `Rules` | Schema inspection. `MessageType.Dispatchable` separates normal EPD/message-type dispatch from a non-dispatchable outer message; `MessageType.Mandatory` exposes the mandatory imperative part after the selector; `MessageType.Optional` and `MessageType.Conditional` expose the two IEI-bearing presence classes. |
| `*Error`, `ErrorCode`, `IsCode`, `CodeOf` | Structured errors: `Code`, octet `Offset`, `RuleID`, `Field`, `ContextKey`, `MessageTy`. |

Error codes are stable strings (for example `MISSING_CONTEXT`, `UNKNOWN_IEI`,
`INCOMPLETE_RULE`, `UNSUPPORTED_RULE`, `DESCRIPTOR_DIGEST_MISMATCH`). Branch on
`Code`, not on the message text.

## Parse and Validate

`Decode` is the strict one-step entry point: it parses the wire and then runs
the post-parse presence walk with the supplied context. The same two stages are
also available separately:

```go
parsed, err := schema.Parse(wire, nascodec.DecodeOptions{})
if err != nil {
	// The wire structure is incomplete or a structural rule could not be
	// decided. No partial parsed result is returned.
}
err = schema.Validate(parsed, nascodec.DecodeOptions{
	Context: map[string]bool{"sample_feature_requested": true},
})
switch {
case err == nil:
	// Complete post-parse validation passed for this snapshot and context.
case nascodec.IsCode(err, nascodec.ErrMissingContext):
	// Validation is incomplete: a caller decision is still missing.
case nascodec.IsCode(err, nascodec.ErrContextConflict):
	// The supplied value conflicts with the context recorded by Parse.
	// Parse the wire again with the desired context.
default:
	// A condition, consistency or required-presence rule was violated.
}
```

`Parsed` is deliberately not `Decoded`. A successful `Parse` proves only that
the wire structure was consumed under the recorded context; it is not a claim
that the message passes protocol semantics. `Validate` may be called repeatedly
on the same snapshot with additional context. It never modifies the snapshot:
`Parsed.Message()`, `Wire()` and `Context()` return copies, and the validation
walk uses an independent message clone with a fresh root scope. A `Parsed`
snapshot is bound to the `Schema` instance and message type that produced it;
validating it with another `Schema` fails with `INVALID_PARSED`.

Context that is needed for a structural decision (for example a conditional
block, oneof discriminator, count or derived length) is evaluated during
`Parse` and fails there when missing. Only the post-parse presence and
consistency walk is deferred to `Validate`. `Encode` remains strict and never
returns bytes after a failed validation.

## The codec flow

1. Author a schema that imports [`nascodec/v1/nas_options.proto`](contracts/nascodec/v1/nas_options.proto),
   declares the NAS messages, information elements and rules, and compiles it:

   ```sh
   protoc -I path/to/nas-codec/contracts -I path/to/your/schema \
     --include_imports --descriptor_set_out=schema.descriptor.pb schema.proto
   ```

   `--include_imports` is required: the engine resolves the option extension
   descriptors and `google/protobuf/descriptor.proto` from the descriptor set
   itself, so no generated Go code for the schema is needed.

2. Load the descriptor set, optionally pinning its SHA-256.
3. Decode NAS octets into a dynamic ProtoBuf message.
4. Exchange the message as ProtoBuf binary data if required
   (`proto.Marshal`/`proto.Unmarshal` on the dynamic message).
5. Encode the message back to NAS octets with the same schema and the
   caller-supplied context.

Canonical encoding follows the schema's `encoding_order`; decoding accepts any
order the schema permits and rejects unknown, duplicate or direction-forbidden
occurrences.

## Custom options contract

[`contracts/nascodec/v1/nas_options.proto`](contracts/nascodec/v1/nas_options.proto)
is the public, neutral protocol-extension contract:

- package `nascodec.v1` with the extensions `nas_file`, `nas_message`, `nas_ie`,
  `nas_wire` and `nas`;
- the wire-format vocabulary: IE formats, IE categories, presence, repetition,
  length indicators, discriminators, condition trees, element layouts, counts,
  length derivations, delegated boundaries and the rule registry payloads;
- the rule registry itself is **data supplied by the schema author** in the
  schema file's `(nas_file)` option. The contract file contains no rules and no
  NAS message schema.

See [docs/contract.md](docs/contract.md) for the vocabulary, the executable
subset, known unsupported declarations, and authoring notes.

## Scope and known limitations

The engine implements the framing primitives and rule kinds below. Anything else
is rejected explicitly.

Supported:

- Plain, unprotected NAS messages only.
- Mandatory header fields with fixed octet width or bit coordinates (V framing),
  through the selector, including shared half-octet fields and derived selector
  offsets.
- Mandatory imperative-part fields with no IEI after the selector: a fixed V
  block (scalar, bytes or message-typed values, including shared half octets)
  followed by LV or LV-E fields.
- IE occurrences in V, TV (8-bit IEI and 4-bit type 1 IEI), TLV and TLV-E
  framing, plus type-only (T) optional/conditional occurrences and repeated
  optional/conditional IEI occurrences represented by ProtoBuf list fields.
- Value structures driven by bit coordinates, including fields spanning several
  octets, fixed/spare bit-region validation and value ranges.
- Non-layout value structures: real one-of groups (message, bytes and scalar
  members), non-repeated message fields, terminal unframed UTF-8 strings and
  bytes, and value-plan following/constant length-derived scalar fields on
  explicit octet-aligned bit coordinates. Decode is condition-aware for
  bit-coordinate fields; condition-false bits must be zero unless covered by
  another decoded field or a fixed region.
- Repeated lists with an element layout rule and an optional encoded count field
  (`ENCODED_ELEMENT_COUNT`).
- Top-level repeated optional/conditional IE occurrences: each list element is
  one IEI-framed occurrence, list order is wire order, and Decode/Encode
  preserve it.
- Element layouts with field steps, a length field followed by a oneof variant or
  an unframed bytes value, repeated element steps (`ELEMENT_COUNT` /
  `CONTAINER_END` / `NEXT_MARKER` termination), fixed octets, conditional blocks
  on Decode and Encode (recursive, including nested blocks), and an explicit end
  step. A conditional block that is false emits no bytes; a present field that
  the skipped block would have encoded fails closed instead of being dropped.
  Conditional one-of member FIELD steps and named-length-bounded nested message
  layouts execute. Type 1 `LENGTH_WIDTH NONE` values share the discriminator
  octet when the following oneof declares `shares_discriminator_octet`; the IEI
  occupies the high bits, the member's `value_bits` value the low bits, and
  Encode/Decode preserve the canonical octet.
- Rule kinds: `CONDITIONAL`, `ELEMENT_LAYOUT`, `COUNT`, `LENGTH_DERIVATION`,
  `LENGTH_WIDTH` (default width, discriminator cases and direction cases),
  `CONSISTENCY` (`MUTUAL_EXCLUSION` and one-to-one adjacent `SEQUENCE_PAIRING`)
  and `DELEGATED_STRUCTURE` whose boundary is known (length-delimited,
  enclosing-remaining, fixed octets, variant octets).
- Condition operands: caller context flag, field value, field presence, message
  direction; boolean `all_of` / `any_of` / `not` composition. Field-value and
  field-presence operands can reference the current message, an enclosing
  message, or an explicitly named direct-child message; multiple live instances
  are ambiguous and fail closed.
- Conditional presence uses the same four-state validation on Decode and
  Encode: condition true with the field present passes, true with the field
  absent is `MISSING_MANDATORY`, false with the field present is
  `CONDITION_VIOLATION`, and false with the field absent passes. This covers
  ordinary and repeated fields; an inapplicable binding scope is skipped.
- `REPEATED_REQUIRED` means at least one element on both Decode and Encode;
  `REPEATED_OPTIONAL` permits zero elements and list order is wire order. A
  conditionally gated required list is required only when its applicable
  condition is true.
- `MUTUAL_EXCLUSION` rejects two or more present bound fields (zero remains
  governed by conditional presence). `SEQUENCE_PAIRING` validates one-to-one
  adjacent First/Second pairing in live list order.
- Opaque delegated payloads framed by a known boundary, carried as `bytes`.
- Legacy alternate IEI codepoints declared by `alternate_iei` rules are accepted
  on Decode only in their declared message, with the primary field's framing,
  value bounds and duplicate semantics. Encode emits only the primary codepoint,
  so a legacy alternate wire canonically re-encodes to the primary wire; unknown
  or out-of-message codepoints remain `UNKNOWN_IEI`.

Not supported (fails closed with an explicit error):

- Ciphering, integrity protection, NAS security processing, message
  authentication.
- Message-specific or IE-specific Go parsers: none exist by design.
- Unknown IEIs, duplicate non-repeatable IEs, spare bits with a non-declared
  value, trailing octets, out-of-range values: always errors.
- `INCOMPLETE` rules.
- Rule kinds `PLACEMENT`, consistency kinds other than
  `MUTUAL_EXCLUSION` and `SEQUENCE_PAIRING` (including `PRESENCE_PAIRING`),
  `SEQUENCE_PAIRING` with a false `one_to_one`/`adjacent` flag, and unknown
  kinds.
- Layout step `DELEGATED_PAYLOAD`. Octet-aligned layout `bytes` fields with bit
  coordinates execute; non-octet-aligned forms fail explicitly.
- Other `shares_discriminator_octet` shapes without a preceding
  `LENGTH_WIDTH NONE` rule (for example the CIoT small data container) remain
  outside this mechanism.
- Condition operands `SEQUENCE_PREDECESSOR` / `SEQUENCE_SUCCESSOR`.
- Mandatory IEI occurrences (rejected at Load) and optional/conditional
  non-IEI occurrences. Cross-message COUNT and LENGTH_DERIVATION references
  remain explicitly unsupported.
- IEI-bearing LV/LV-E occurrences (LV/LV-E remain supported for the mandatory
  no-IEI imperative part); string-typed value fields other than terminal
  unframed UTF-8 strings.
- Dispatch of a non-dispatchable message (for example the security-protected
  wrapper) or any message-type inference for it.
- A default descriptor digest, a default schema version, or any built-in NAS
  schema. Nothing is inferred from field names or free-form `notes`/`summary`
  text.

NAS message coverage is exactly the coverage of the schema the caller supplies.
The library ships no built-in schema. The repository includes one optional,
vendor-specific NewNAS Draft source fixture under `examples/newnas`; it is not a
3GPP standard schema, is not a supported engine schema, and does not imply
standard protocol conformance.

## Testing

```sh
# Requires pinned protoc 37.0 for the NewNAS example descriptor.
bash scripts/gen-newnas-fixture.sh
go test ./...
go vet ./...
go test -race ./...
```

The generic regression suite runs against an **original synthetic schema** in
[`testdata/schema`](testdata/schema/example.proto) with two invented messages,
ten invented IEs and an invented rule registry. It exercises the generic engine
paths listed above, plus fail-closed behavior, context decisions and the
"add a message without Go changes" property.

[`testdata/schema/framing.proto`](testdata/schema/framing.proto) is a second
original synthetic schema with a v7 registry. It exercises shared half-octet
headers, mandatory V and LV/LV-E parts, message-typed half-octet mandatory
fields, metadata-declared spare ranges and a non-dispatchable wrapper.

The full CA DescriptorSet is **not** committed here. Its acceptance test is
environment-gated and can be run against the external descriptor:

```sh
NAS_CODEC_FULL_DESCRIPTOR=/path/to/nas_schema.descriptor.pb \
  go test -count=1 -run '^TestFullDescriptor|^TestPhase2B|^TestPhase2CRealVectors|^TestPhase2D1|^TestPhase2D2A|^TestPhase2D2B' -v .
```

Phase 2-C adds a fourth **original synthetic** fixture,
[`testdata/schema/wire.proto`](testdata/schema/wire.proto), for the wire paths
that the full ca-schemas descriptor does not currently exercise: a type-only (T)
IE, a conditional type-only IE, a repeated TLV IE represented by a ProtoBuf
list, a non-repeatable TLV IE, and the corresponding duplicate/truncation/order
cases. `testdata/schema/wire.descriptor.pb` is generated by
[`scripts/gen-wire-fixture.sh`](scripts/gen-wire-fixture.sh).

Phase 2-D.1 adds a fifth original synthetic fixture,
[`testdata/schema/phase2d1.proto`](testdata/schema/phase2d1.proto), for
LENGTH_WIDTH default/case/direction derivation, LENGTH_FIELD with an unframed
bytes value, NEXT_MARKER termination, cross-message conditions, sequence
operands, REPEATED_REQUIRED and conditional required lists. Its committed
descriptor is generated by
[`scripts/gen-phase2d1-fixture.sh`](scripts/gen-phase2d1-fixture.sh).

Phase 2-D.2-A adds a sixth original synthetic fixture,
[`testdata/schema/phase2d2a.proto`](testdata/schema/phase2d2a.proto), for the
four-state conditional-presence matrix, condition binding scopes, missing
context, `REPEATED_REQUIRED` regression, `MUTUAL_EXCLUSION` (zero, single,
double and triple fields) and `SEQUENCE_PAIRING` (single/multiple pairs,
missing/reversed/non-adjacent/duplicate partners and unknown discriminators).
Its committed descriptor is generated by
[`scripts/gen-phase2d2a-fixture.sh`](scripts/gen-phase2d2a-fixture.sh). The same
rules are also tested against the real ca-schemas DescriptorSet.

A seventh original synthetic fixture,
[`testdata/schema/phase2d2a_blocks.proto`](testdata/schema/phase2d2a_blocks.proto),
covers conditional-block binding selection: Decode-only, Encode-only and BOTH
binding scopes, mixed scopes in one multi-binding rule, binding/element-message
and binding/block-field mismatches, and fail-closed behavior when no binding
applies to the current operation. Its committed descriptor is generated by
[`scripts/gen-phase2d2a-blocks-fixture.sh`](scripts/gen-phase2d2a-blocks-fixture.sh).

An eighth original synthetic fixture,
[`testdata/schema/phase2d2b.proto`](testdata/schema/phase2d2b.proto), covers
recursive conditional-block encoding: selected one-field and multi-field blocks,
unselected blocks, forbidden present fields, missing conditionally required
fields, consecutive and nested blocks, ordinary fields before and after,
non-byte-aligned fields, length/value pairs inside blocks, cross-message and
per-repeated-instance conditions, and an unsupported child step that fails
closed. Its committed descriptor is generated by
[`scripts/gen-phase2d2b-fixture.sh`](scripts/gen-phase2d2b-fixture.sh).

The public-source vector manifest is
[`testdata/vectors/phase2c.json`](testdata/vectors/phase2c.json). It records the
source project, repository revision, source path and license for each vector,
including the vectors the engine deliberately rejects and the exact error code
and rule id where applicable. See
[`testdata/vectors/README.md`](testdata/vectors/README.md).

The Phase 2-D.1 public-source manifest is
[`testdata/vectors/phase2d1.json`](testdata/vectors/phase2d1.json); it records the
source project, revision, source path and license for the ePCO LENGTH_WIDTH and
cross-message condition vectors.

The NewNAS source fixture is generated from its actual `.proto` schema with
pinned `protoc 37.0`. Its tests verify descriptor structure, source registry
version 6, and the eight rule payloads against pinned source digests. They also
verify that `Load` returns `UNSUPPORTED_REGISTRY_VERSION` under the default
options and with caller requests `{5}`, `{6}` and `{5, 6}`. NewNAS
Decode/Encode is `NOT_RUN`; the retained UERANSIM vector and documented DL
example are future cross-validation materials, not current codec acceptance
results.

An independent synthetic Registry-v7 container fixture in
[`testdata/schema/container.proto`](testdata/schema/container.proto) preserves
the generic engine coverage that the unsupported NewNAS example can no longer
execute: a count-less container-end element list, nested Entry layouts with a
length field and oneof variant, a declared IE minimum length, and a present
zero-length opaque payload. It is original synthetic test material, not a copy
of the eight NewNAS rules.

The synthetic descriptor set is committed and generated by
[`scripts/gen-test-fixture.sh`](scripts/gen-test-fixture.sh); the framing
fixture is generated by
[`scripts/gen-framing-fixture.sh`](scripts/gen-framing-fixture.sh); the
container fixture is generated by
[`scripts/gen-container-fixture.sh`](scripts/gen-container-fixture.sh); the
Phase 2-C wire fixture is generated by
[`scripts/gen-wire-fixture.sh`](scripts/gen-wire-fixture.sh). The Phase 2-D.2-A
fixture is generated by
[`scripts/gen-phase2d2a-fixture.sh`](scripts/gen-phase2d2a-fixture.sh); the
Phase 2-D.2-B conditional-block fixture is generated by
[`scripts/gen-phase2d2b-fixture.sh`](scripts/gen-phase2d2b-fixture.sh). The NewNAS
example descriptor is generated at test time by
[`scripts/gen-newnas-fixture.sh`](scripts/gen-newnas-fixture.sh) with pinned
`protoc 37.0`; it is ignored by Git. CI installs the pinned compiler and
generates the descriptor before running tests. Toolchain and schema provenance
are recorded in [`docs/contract.md`](docs/contract.md) and
[`examples/newnas/README.md`](examples/newnas/README.md).

## Licensing and provenance

Repository code and the public options contract are released under the
[BSD Zero Clause License (0BSD)](LICENSE). The migration source, the retained
material, the excluded material and the rights basis are documented in
[PROVENANCE.md](PROVENANCE.md); third-party notices (Protocol Buffers) are in
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

The 0BSD license of this repository does not relicense external
specifications or third-party materials. The NewNAS example is an original
project-owned vendor-specific Draft extension included under the explicit
owner authorization recorded in [PROVENANCE.md](PROVENANCE.md). It contains no
3GPP specification text. Its vector manifest contains one plain NAS-PDU
emitted by the UERANSIM 3.2.6 NAS-library self-test with the dummy payload
"hello". A separate test uses the documented DL example from Appendix B.2 of
the implementation handoff; it is not a capture or implementation output. No
raw pcap, subscriber identity, key material or secured NAS frame is bundled.

## Non-goals

No HTTP/gRPC service, no CLI, no Python runtime, no protoc plugin, no second
schema language or intermediate representation, no plugin framework, no
compatibility layer for the engine's former project-specific namespace, and no
built-in NAS message-type switch or protocol-specific runtime branch.

## Brand assets

The repository includes light/dark outlined wordmarks and SVG mark variants. Use the full B3-2-open mark from 64px; use the horizontal two-crossing micro weave at 32px and above. At 24px it must appear with the brand name; 16px is not approved for production. See [brand usage](brand/README.md).
