# Phase 2-C generic wire decode / encode

Status: **Draft PR**, not merged, not ready, no tag and no release.

| Item | Value |
|---|---|
| Repository | `odango-chan/nas-codec` |
| Branch | `feat/phase2c-generic-wire-20261217` |
| Base `main` | `08d5578671a58356eebd241aa53ca568e2ec3b66` (Phase 2-B Loader / Registry v5) |
| Implementation commit | `68a42b65d31063ce2840ce84592b1b4117b829d3` |
| Draft PR | https://github.com/odango-chan/nas-codec/pull/7 |
| Descriptor | schema `2.2.0`, registry `5`, 58 NAS messages, 833 rules, SHA-256 `0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6` |

The complete ca-schemas DescriptorSet remains external to this repository and
unmodified. No ca-schemas content was changed to accommodate the engine.

## 1. Scope and result

The main DescriptorSet -> generic Decode -> ProtoBuf -> generic Encode path was
present in the migrated engine before this phase. Phase 2-C closes the remaining
generic main-chain gaps, adds fail-closed metadata checks, and exercises the
complete path with public-source NAS vectors.

This phase adds:

- type-only (T) optional/conditional IE decode and encode;
- top-level repeated optional/conditional IE occurrences, represented by
  ProtoBuf repeated message fields;
- Loader checks for T value shape and for `repetition` metadata that contradicts
  ProtoBuf list cardinality;
- a synthetic T/repeated-IE fixture, generated descriptor and CI regeneration
  check;
- an explicit public-source vector manifest with accepted and rejected inputs;
- documentation and provenance for the vector data.

It does not add message-specific Go parsers, per-message decode/encode switches,
a security runtime, a second protocol model, a CLI, a service, a plugin system,
or a new configuration layer.

## 2. Decode implementation

The generic decode path uses only descriptor metadata:

1. EPD and message-type selector resolve the message descriptor; no
   message-type switch exists.
2. Header V fields are read from the derived bit/octet layout, including shared
   half-octet fields.
3. Mandatory non-IEI V, LV and LV-E fields are read after the selector.
4. Remaining octets are IEI-framed optional/conditional occurrences. An
   occurrence resolves through 8-bit IEIs, then 4-bit type-1 IEIs, then declared
   alternate IEIs (the alternate path still fails closed).
5. T occurrences consume only their IEI. TV, TLV and TLV-E occurrences consume
   their declared length/value framing. A T field must have an empty value
   message; Load rejects any other shape.
6. Non-repeatable duplicates are `DUPLICATE_IE`. A repeated ProtoBuf field
   accepts multiple occurrences and appends one list element per occurrence;
   list order is wire order.
7. Each value structure is decoded through the declared element layout or the
   field plan (bit coordinates, fixed bits, repeated value lists, oneof,
   delegated bytes).
8. Conditions, value ranges, fixed bits, length/count agreements, trailing
   octets and input boundaries fail closed with structured errors.

## 3. Encode implementation

Encode accepts a ProtoBuf message built from the same DescriptorSet and the same
metadata path:

1. Header, mandatory V/LV/LV-E part and EPD/message-type consistency are
   validated.
2. Optional/conditional IE occurrences are emitted in canonical
   `encoding_order`.
3. A singular IE is emitted when present. A repeated IE emits one framed
   occurrence per list element, preserving list order; its inclusion condition is
   still evaluated against the containing NAS message, not against an element.
4. T emits only the IEI; TV, TLV and TLV-E emit their length indicators and
   value parts. T refuses a non-empty value part.
5. Length fields, nested structures, oneof selection, bit fields, spare/fixed
   bits and repeated nested elements are generated from the same metadata used by
   Decode.
6. Missing records, header mismatches, wrong message descriptors, unresolved
   conditions and invalid value shapes return errors instead of being skipped.

`proto.Marshal` is never used as the NAS encoder.

## 4. Supported wire formats

| Format | Current role | Status |
|---|---|---|
| V | HEADER, SPARE_HALF_OCTET, MANDATORY_IE | Supported, including shared half octets and multi-octet coordinates. |
| T | OPTIONAL_IE with 8-bit IEI | Supported as a type-only occurrence with an empty value message and no length octet. |
| TV | OPTIONAL_IE, 8-bit or 4-bit type-1 IEI | Supported. |
| LV | MANDATORY_IE, no IEI | Supported. |
| TLV | OPTIONAL_IE | Supported. |
| LV-E | MANDATORY_IE, no IEI | Supported (two-octet length). |
| TLV-E | OPTIONAL_IE | Supported (two-octet length). |

IEI-bearing LV/LV-E declarations remain invalid: those formats have no type
octet, while the IEI-bearing wire role requires one. Mandatory IEI occurrences
are still rejected at Load by the contract's role model. Repeated occurrences are
supported for optional/conditional IEI-bearing fields.

## 5. Rule support boundary

Rule acceptance is not rule execution. The embedded registry is fully loaded and
validated, but the interpreter still fails closed on declarations it does not
implement.

Registry readiness of the 833 loaded rules:

| Readiness | Count |
|---|---:|
| `EXECUTABLE` | 458 |
| `EXECUTABLE_WITH_CONTEXT` | 258 |
| `DELEGATED` | 114 |
| `INCOMPLETE` | 3 |

Rule kinds:

| Kind | Count | Phase 2-C runtime status |
|---|---:|---|
| `CONDITIONAL` | 380 | Supported for context, field value/presence and direction operands, with `all_of`/`any_of`/`not`; cross-message field references and sequence operands fail closed. |
| `ELEMENT_LAYOUT` | 205 | Partial: supported steps execute; unsupported steps/terminations fail closed. |
| `PLACEMENT` | 10 | Unsupported; explicit `UNSUPPORTED_RULE`. |
| `LENGTH_WIDTH` | 3 | Unsupported; explicit `UNSUPPORTED_RULE`. |
| `ALTERNATE_IEI` | 8 | Unsupported; alternate codepoints are recognized only to reject them explicitly. |
| `COUNT` | 28 | Partial: constant and same-message encoded element counts execute. |
| `LENGTH_DERIVATION` | 82 | Partial: supported measures/cases execute; length-width dependencies remain fail-closed. |
| `CONSISTENCY` | 2 | Unsupported; explicit `UNSUPPORTED_RULE`. |
| `DELEGATED_STRUCTURE` | 115 | Partial: known boundaries are framed and preserved as bytes. |

The three `INCOMPLETE` rules are
`R-5GMM-SOR-GAD-SHAPE-DESCRIPTION`,
`R-DELEGATED-UNKNOWN-PACKET-FILTER-COMPONENT` and
`R-NON-3GPP-DELAY-BUDGET-ENTRY-LAYOUT`.

The existing per-rule audit in
[`rule-coverage-matrix.md`](rule-coverage-matrix.md) remains the detailed
inventory. Unsupported declarations are not skipped; they return a structured
error with code and, where known, rule id, field and message type.

## 6. Tests

Test categories and locations:

| Category | Coverage |
|---|---|
| A. Header | Existing bit/octet layout tests plus full-descriptor and vector header tests; malformed header vectors return `TRUNCATED`, `UNKNOWN_MESSAGE_TYPE` or `UNKNOWN_IEI`. |
| B. IE formats | `TestWireFixtureTypeOnlyIE` for T; existing V/TV/TLV/TLV-E and mandatory LV/LV-E tests; real vectors cover TV/TLV/TLV-E and mandatory LV/LV-E. |
| C. Mandatory / optional | Existing mandatory and optional fixture tests; full-descriptor AuthenticationRequest spot check; accepted and rejected public vectors. |
| D. Repeated IE | `TestWireFixtureRepeatedIE` and `TestWireFixtureOrderAndSemanticRoundTrip`; duplicate non-repeatable vector. |
| E. Nested structures | Existing container, element-layout, oneof, delegated-payload and full-descriptor tests. |
| F. Different NAS messages | `TestPhase2CRealVectors` across 5GMM and 5GSM, both message directions. |
| G. Invalid / truncated | `TestWireFixtureMalformedIE`, the rejected UERANSIM/free5GC vectors, and existing negative tests. |
| H. Round-trip | `TestPhase2CRealVectors` strict round trips, `TestWireFixtureOrderAndSemanticRoundTrip`, and the full-descriptor AuthenticationRequest spot check. |

The new synthetic fixture is
[`testdata/schema/wire.proto`](../testdata/schema/wire.proto); its committed
descriptor is generated by
[`scripts/gen-wire-fixture.sh`](../scripts/gen-wire-fixture.sh). It covers T,
conditional T, repeated TLV, non-repeatable TLV, IE order, duplicate, truncated,
unknown-IEI, unknown-message-type and Loader-cardinality failures.

## 7. Public-source vectors

The manifest is [`testdata/vectors/phase2c.json`](../testdata/vectors/phase2c.json)
with source and license detail in
[`testdata/vectors/README.md`](../testdata/vectors/README.md).

Sources:

- `free5gc/nas`, revision `ff5ea67383b7b5841247aab712889890b4c67d55`,
  Apache-2.0. Named `FuzzGmmMessageDecode` and `FuzzGsmMessageDecode` corpus
  seeds.
- `aligungr/UERANSIM`, revision `e22e057c6c460ccc5df0d8604b53f1e2dc0890c2`,
  AGPL-3.0-only. Raw plain-NAS expectations and malformed cases from
  `test/lib/nas/encode.cpp`.

Only raw NAS octets and provenance metadata are retained; no implementation
source is copied. The manifest contains 29 entries:

- **16 accepted** and byte-identically round-tripped:
  Authentication Reject/Request/Response, Configuration Update Complete,
  Deregistration Accept (UE originating and UE terminated), Identity Request,
  Notification, Notification Response, Registration Reject, Security Mode
  Command/Reject, Service Reject, 5GMM Status, 5GSM Status and UERANSIM
  Registration Accept.
- **13 rejected** with pinned expected errors: the schema's declared value
  ranges, `UNSUPPORTED_RULE` for cross-message conditions and `LENGTH_WIDTH`,
  `INCOMPLETE_RULE`, truncated headers and mandatory parts, unknown message
  types, unknown IEIs and duplicate IEs.

The rejected entries are intentional evidence of the support boundary, not
omitted failures. The full descriptor is external; the vector test skips when
`NAS_CODEC_FULL_DESCRIPTOR` is absent and does not report that skip as a pass.

## 8. Commands and results

Local Windows Go `1.26.6`, module workspace disabled with `GOWORK=off`, complete
external descriptor at the path recorded in the evidence:

```sh
NAS_CODEC_FULL_DESCRIPTOR=/path/to/nas_schema.descriptor.pb \
CA_NAS_DESCRIPTOR=/path/to/nas_schema.descriptor.pb \
go test -count=1 ./...
go vet ./...
go test -count=1 -race ./...
NAS_CODEC_FULL_DESCRIPTOR=/path/to/nas_schema.descriptor.pb \
CA_NAS_DESCRIPTOR=/path/to/nas_schema.descriptor.pb \
go test -count=1 \
  -run 'TestWireFixture|TestPhase2CRealVectors|TestPhase2BFullDescriptorLoad|TestFullDescriptorLoadFromEnvironment' \
  -v .
```

Results:

- `go test -count=1 ./...`: **PASS**, including the provisioned full descriptor.
- `go vet ./...`: **PASS**.
- `go test -count=1 -race ./...`: **PASS**.
- Regenerated `example`, `framing`, `container` and `wire` descriptors are
  byte-identical to the committed files with pinned protoc 37.0.
- `FuzzLoadDescriptor` for 5 s: **PASS**, 201,016 executions, 0 crashes, with the
  new wire descriptor as an additional seed.
- `TestPhase2CRealVectors`: 29/29 expected outcomes pass; 16 accepted strict
  round trips and 13 deliberate rejections.
- New wire tests: type, conditional type, repeated, non-canonical order,
  malformed and Loader consistency cases pass.
- Full-descriptor Loader and AuthenticationRequest spot check: **PASS**.

The ordinary CI workflows do not provision the external full descriptor, so
their full-descriptor and vector tests are skipped. CI results, if any, are
reported separately; local PASS is not represented as CI PASS.

## 9. Round-trip classification

The test suite distinguishes two outcomes:

- **Byte-identical**: the input already follows the schema's canonical IE order
  and preservation rules. All 16 accepted public vectors are in this class.
- **Semantically round-tripped**: the decoder accepts a schema-permitted order,
  the encoder emits canonical order, and re-decoding yields an equal ProtoBuf
  value while the bytes differ. The synthetic fixture explicitly covers this;
  the tests do not call it byte-identical.

The accepted public vectors preserve field values, IE order, length fields,
repeated occurrences and optional-field presence. No accepted vector required
coercion or silently dropped fields.

## 10. Known limitations

- No ciphering, integrity protection, MAC/SQN handling, authentication,
  security state or inner protected-NAS dispatch.
- Unknown optional IEIs still fail closed (`UNKNOWN_IEI`); the engine does not
  yet populate the decoder-only unknown-IE collection. This is stricter than a
  permissive general NAS decoder and is intentionally visible in the rejected
  vectors.
- Rule interpreter completeness remains Phase 2-D: `LENGTH_WIDTH`, `PLACEMENT`,
  `ALTERNATE_IEI`, `CONSISTENCY`, descriptor components of other kinds,
  conditional-block encoding, `NEXT_MARKER`, cross-message field references,
  sequence operands and `INCOMPLETE`-branch execution are not implemented.
- Full-descriptor and public-vector evidence requires the external ca-schemas
  DescriptorSet and is environment-gated in this repository.
- The vector set is test-corpus/expectation material, not a capture corpus and
  not a conformance oracle. No pcap, subscriber identity, key material or secured
  NAS frame is bundled.

## 11. Phase 2-D recommendations

1. Execute `LENGTH_WIDTH` first: three rules block ePCO families and several
   public 5GSM messages. The rule payload already carries default and
   discriminator/direction cases.
2. Add cross-message condition and field-reference resolution. It blocks
   `AuthenticationFailure` and several back-off-timer conditions in the current
   vector set, and must remain explicit rather than guessed.
3. Implement alternate-IEI acceptance using the existing structured primary /
   alternate mapping, while keeping the primary codepoint canonical on encode.
4. Close `PLACEMENT` and `CONSISTENCY`, then finish conditional-block encoding
   and delegated layout steps.
5. Decide and implement forward-compatible unknown-IE decoding explicitly: use
   the existing decoder-only `UnknownInformationElement` field if the caller
   opts in, and never re-encode unknown IEs without a schema decision.
6. Resolve the three `INCOMPLETE` schema rules in ca-schemas before enabling
   their messages, rather than weakening the engine's fail-closed behavior.
7. Expand the public-source test set with more real, licensed NAS captures or
   integration-test outputs from multiple implementations, preserving source,
   revision, license and expected outcome.

Security processing, ciphering, MAC/SQN and inner NAS dispatch remain separate,
explicitly scoped work. They are not implied by this wire phase.

[![](https://img.shields.io/badge/powered_by_dsh-4D6BFE?style=flat-square&logo=deepseek&logoColor=white)](https://github.com/deepseek-ai/deepseek-harness)
