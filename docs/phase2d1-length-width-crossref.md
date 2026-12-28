# Phase 2-D.1 LENGTH_WIDTH and cross-message condition references

Status: **Draft PR**, not merged, not ready, no tag and no release.

| Item | Value |
|---|---|
| Repository | `odango-chan/nas-codec` |
| Branch | `feat/phase2d1-length-width-crossref-20261217` |
| Base branch | `feat/phase2c-generic-wire-20261217` (Phase 2-C PR #7, Draft) |
| Base SHA | `1268be5fbfbae42afe3b40565dbee526902e3ca9` |
| Implementation commit / head SHA at test time | `5fac0a564ab01e4736889bfdfa55bc21a15ce3c9` |
| Documentation commit | the commit that adds this report; it is the final PR head |
| Draft PR | https://github.com/odango-chan/nas-codec/pull/8 |
| Descriptor | schema `2.2.0`, registry `5`, 58 NAS messages, 833 rules, SHA-256 `0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6` |

The complete ca-schemas DescriptorSet remains external to this repository and
unmodified. No ca-schemas content was changed to accommodate the engine.

## 1. Scope and result

This phase adds:

- execution of the `LENGTH_WIDTH` rule kind on both Decode and Encode, with one
  shared width resolver;
- a scope-aware rule evaluation context that resolves cross-message condition
  field references by explicit message and field names;
- Decode/Encode enforcement of `REPEATED_REQUIRED` meaning at least one element;
- symmetric decode/encode validation of field conditions on the complete message
  tree;
- a synthetic Phase 2-D.1 fixture and a new public-source vector manifest;
- formal ca-schemas DescriptorSet checks for LENGTH_WIDTH, cross-message
  conditions and the absence of sequence operands.

It does not add message-specific Go branches, per-IEI or per-message-type
switches, a copied rule registry, `proto.Marshal`-based NAS encoding, a second
protocol model, a security runtime, or any of the Phase 2-D.2 features listed
below.

## 2. Task A — LENGTH_WIDTH

### Parsing and validation

The engine decodes the formal `NasLengthWidthRule` payload (default width and
discriminator/direction cases) from the embedded registry. Load now rejects:

- an invalid default or case width (only `NONE`, one octet and two octets are
  accepted);
- an invalid case direction;
- a case with no discriminator field;
- duplicate discriminator/when/direction cases;
- a case discriminator field that is absent from the message containing the
  length field, or that is not a scalar numeric/enum/bool field;
- a field `length_indicator` that disagrees with the rule default;
- a field `length_width_rule_id` that disagrees with the rule named by its
  LENGTH_DERIVATION rule, or that resolves to a different rule kind;
- a LENGTH_FIELD layout step whose derivation rule names another length field or
  another element message.

The registry-wide payload check and the per-field usage check both run at Load.

### Decode and Encode

Both directions call `lengthWidthForLayoutField` and
`evaluateLengthWidthRule` in `length_width.go`. The resolution order is:

1. the LENGTH_WIDTH rule named by the field's LENGTH_DERIVATION rule, when
   present (the contract says the derivation rule is authoritative);
2. the rule named directly by the length field's `length_width_rule_id`;
3. an explicit layout-step width;
4. the field's declared one/two-octet bit width.

The default width is used when no case matches, exactly as the contract's
`NasLengthWidthRule` comment declares. A missing discriminator value fails with
`MISSING_MANDATORY`; a discriminator value that matches a direction-dependent
case while the message direction is unknown fails with `CONDITION_VIOLATION`.
An unmatched discriminator value is not an error: the rule explicitly declares
the default for that path. This distinction was checked against the schema
payload and is covered by tests.

A LENGTH_FIELD step followed by a one-of-variant or an unframed bytes field is
now executed for both directions. The declared length is checked against the
remaining element octets, the derived length rule is validated, and an encoded
length that does not fit a one/two-octet width is rejected. Decode and Encode
share the width and derived-length logic.

The type 1 `NONE` width is recognized. The formal schema uses it for the
Service-level-AA embedded type 1 IE, where the value shares the discriminator
octet (`shares_discriminator_octet`). That value-sharing semantics are not
implemented in this phase; the engine returns an explicit `UNSUPPORTED_RULE`
instead of writing or reading a guessed length. This is the only remaining
LENGTH_WIDTH limitation.

### Other ePCO layout support needed to reach the rule

Executing LENGTH_WIDTH on the formal ePCO rules also required:

- honoring the IE message's `value_layout_rule_id` when no
  `nas_wire.layout_rule_id` is present (the formal ePCO value layout is declared
  this way);
- `NEXT_MARKER` termination on Decode and Encode, including an encode-side check
  that an element does not start with a declared marker;
- an unframed bytes FIELD step as a terminal element value or after a
  LENGTH_FIELD;
- an explicitly empty value message (`value_octets: 0`) staying zero octets on
  Encode.

These are generic interpreter paths, not ePCO-specific branches.

## 3. Task B — Cross-message condition / field references

> **2026-12-25 scope correction:** The current resolver follows the nearest
> lexical declaration scope outward from the evaluating message instead of
> pooling matching instances from every active scope and every ancestor child.
> The R4 SUCI regression and the precise candidate/scope trace are recorded in
> [r4-suci-condition-scope-remediation.md](r4-suci-condition-scope-remediation.md).
> The paragraphs below describe the earlier Phase 2-D.1 implementation and are
> retained as history.

### Reference resolution

A `NasFieldReference` with an explicit message is resolved to a live message
instance in the active decode/encode scope stack. The stack contains the current
NAS message, each enclosing message value and each selected one-of/repeated
element value. A reference may resolve to:

- the current message;
- an enclosing (ancestor) message instance;
- a direct child message instance of an active scope, including a sibling of the
  current IE.

The lookup uses the explicitly declared full message name and then the declared
field name. A field is never resolved by same-named field guessing, message-name
similarity, or a global instance registry. A message type with more than one
live instance is ambiguous and fails closed. Matching active scope instances and
declared direct child message instances are collected into one candidate set and
deduplicated by live ProtoBuf instance identity before counting; an active
scope instance is never preferred over a distinct direct child instance, and the
same instance reached through both paths counts once. A message type that is not
present in any active scope fails with a structured `UNSUPPORTED_RULE` naming
the referenced message; an absent optional child message makes the field
predicate false.

The same mechanism is used by Decode and Encode. Conditions are validated on the
complete message tree: on Decode after the value is built, on Encode before the
first output octet is written. This allows a condition to read a sibling or
ancestor field whose wire position comes later than the field being validated,
and prevents Decode/Encode from interpreting the same rule differently.

Load validates the closed operand vocabulary and shape: required context key,
operator/kind pairing, compared values, enum names, direction values, explicit
message/field existence, and scalar type compatibility. Contextual references
have their field type checked at evaluation time, when the current message is
known. An unknown field, unknown message, unknown enum value, non-scalar
field-value reference, or invalid binding scope is an `INVALID_DESCRIPTOR`.

### Sequence operands

The formal ca-schemas DescriptorSet contains **zero** sequence-predecessor and
sequence-successor operands. No reliable sequence context API exists in this
engine, so sequence operands remain explicitly `UNSUPPORTED_RULE`. No implicit
global or previous-message state was added. The synthetic fixture contains one
sequence operand and both Decode and Encode tests assert the explicit error.

### Scope of this implementation

Cross-message resolution applies to condition field references (value, presence
and predicate values). Cross-message COUNT and LENGTH_DERIVATION references
remain explicitly unsupported and keep their existing fail-closed errors. This
round did not expand their runtime contract.

## 4. Task C — REPEATED_REQUIRED semantics

The formal `NasIeRepetition` vocabulary distinguishes `REPEATED_OPTIONAL` from
`REPEATED_REQUIRED`. The engine now enforces the following on both Decode and
Encode:

- `REPEATED_REQUIRED` requires at least one element;
- `REPEATED_OPTIONAL` permits zero elements;
- a conditional `REPEATED_REQUIRED` list requires at least one element only
  when its condition holds; when the condition is false, zero elements are
  allowed and a present non-empty list is a `CONDITION_VIOLATION`;
- the condition is evaluated for a required list even when the list is empty, so
  a caller that does not provide a required context key gets
  `MISSING_CONTEXT`, never a default;
- list order is the wire order and is preserved across Decode/Encode;
- the rule applies to both top-level repeated IE fields and repeated fields
  inside IE value structures.

The existing container synthetic test now expects `MISSING_MANDATORY` for the
empty required list on Encode (before this phase it failed later with
`INVALID_LENGTH`). The formal container decode path still rejects the empty
container through its declared minimum-length guard.

## 5. Decode / Encode symmetry and rule executability

Field conditions, required repetitions, cross-message references and condition
operand validation all use the same scope-aware walker for Decode and Encode.
The walker checks the referenced rules on the live instance and checks
`CONSISTENCY` on fields that are actually present. `CONSISTENCY` rules were
removed from the type-level preflight over every reachable one-of branch because
an unselected branch cannot require a consistency rule; when a bound field is
present, the instance walker still returns `UNSUPPORTED_RULE`. Other unsupported
and `INCOMPLETE` rules keep the existing type-level fail-closed preflight.

No public DecodeOptions/EncodeOptions shape changed. The existing boolean
context map remains the caller-supplied context API.

## 6. Rule coverage

The updated matrix is [`rule-coverage-matrix.md`](rule-coverage-matrix.md).
Rule-level status counts after this phase:

| Engine status | Rules |
|---|---:|
| Supported | 382 |
| Partially supported | 428 |
| Unsupported | 20 |
| INCOMPLETE | 3 |

The supported subset changed in this phase:

- `CONDITIONAL`: context flag, field value, field presence, message direction,
  same-message and cross-message field references in the current/ancestor/
  direct-child scopes, and all_of/any_of/not; sequence operands remain
  unsupported.
- `LENGTH_WIDTH`: default, discriminator cases, direction cases and 1/2-octet
  widths; `NONE` (type 1 shared-discriminator) explicitly unsupported.
- `ELEMENT_LAYOUT`: additionally `NEXT_MARKER`, unframed terminal bytes and
  LENGTH_FIELD followed by an unframed bytes value.
- `LENGTH_DERIVATION`: the three formal rules whose length width depends on
  LENGTH_WIDTH now execute that dependency.
- `REPEATED_REQUIRED` is enforced on both directions; it is not treated as an
  ordinary repeated field.

## 7. Test evidence

All full-descriptor and public-vector tests are environment-gated on the
external ca-schemas DescriptorSet. They are skipped without
`NAS_CODEC_FULL_DESCRIPTOR` and are not reported as passes in that case.

### Synthetic fixture

`testdata/schema/phase2d1.proto` and its committed descriptor cover:

- LENGTH_WIDTH default, discriminator and direction cases, one- and two-octet
  widths, unknown direction, missing discriminator, invalid width, missing
  discriminator field, wrong rule kind, and the explicit NONE failure;
- cross-message value/presence conditions, absent and ambiguous instances,
  unreachable messages, direction conditions, a white-box ancestor/current scope
  check, and the unified candidate cases: unique ancestor, unique direct child,
  two distinct children, ancestor plus direct child ambiguity, and the same
  instance reached both through the scope chain and its parent field;
- `REPEATED_REQUIRED`, `REPEATED_OPTIONAL`, conditional required lists,
  missing context, and a value-level required list;
- sequence predecessor as explicit `UNSUPPORTED_RULE`;
- per-instance `CONSISTENCY` fail-closed behavior;
- invalid condition operand shape/type and explicit-reference validation at Load.

### Real Descriptor and public samples

`TestPhase2D1FormalDescriptorFacts` checks the full DescriptorSet:

- `R-EPCO-PROTOCOL-OPTION-LENGTH-WIDTH`: default one octet, 0 cases;
- `R-EPCO-CONTAINER-LENGTH-WIDTH`: 16 cases;
- `R-SERVICE-LEVEL-AA-PARAMETER-LENGTH-WIDTH`: 7 cases including NONE;
- formal sequence operands: 0;
- `R-PDUSESSMODREJ-BACK-OFF-TIMER-VALUE` explicitly references
  `ca.protocol.nas.v1.FiveGsmCause.cause`.

`testdata/vectors/phase2d1.json` records four public-source vectors from
`free5gc/nas` revision `ff5ea67383b7b5841247aab712889890b4c67d55`, Apache-2.0:

| Vector | Outcome |
|---|---|
| `free5gc-pdu-session-modification-request-epco` | accept, byte-identical round trip |
| `free5gc-pdu-session-modification-reject-cross-message` | accept, byte-identical round trip |
| `free5gc-authentication-failure-cross-message-condition` | expected rejection, `CONDITION_VIOLATION` |
| `free5gc-pdu-session-authentication-command-epco-fixed-bits` | expected rejection, `FIXED_BITS` |

Round-trip classification for the Phase 2-D.1 manifest: **2 byte-identical**,
**0 semantic-only**, **2 expected rejections**. The Phase 2-C manifest remains
16 accepted byte-identical messages and 13 expected rejections. Two Phase 2-C
rejection expectations were updated because Phase 2-D.1 implemented the blocker:

- the Authentication Failure seed is still rejected, now by the cross-message
  condition itself (`CONDITION_VIOLATION`, cause 0 instead of the required 21);
- the PDU Session Authentication Command seed now executes LENGTH_WIDTH and is
  rejected at the invalid ePCO extension bit (`FIXED_BITS`).

### Commands and results

Local Windows Go `1.26.6`, module workspace disabled with `GOWORK=off`, complete
external descriptor at the path recorded above:

```sh
NAS_CODEC_FULL_DESCRIPTOR=/path/to/nas_schema.descriptor.pb \
CA_NAS_DESCRIPTOR=/path/to/nas_schema.descriptor.pb \
go test -count=1 ./...
GOWORK=off go vet ./...
NAS_CODEC_FULL_DESCRIPTOR=/path/to/nas_schema.descriptor.pb \
CA_NAS_DESCRIPTOR=/path/to/nas_schema.descriptor.pb \
GOWORK=off go test -count=1 -race ./...
GOWORK=off go test -run '^$' -fuzz 'FuzzLoadDescriptor' -fuzztime=5s .
```

Results:

- `go test -count=1 ./...` with the complete descriptor: **PASS**.
- `go vet ./...`: **PASS**.
- `go test -count=1 -race ./...` with the complete descriptor: **PASS**.
- `FuzzLoadDescriptor` for 5 s: **PASS**, 110,320 executions, 0 crashes, 18 new
  interesting inputs during the run.
- Regenerating the Phase 2-D.1 descriptor with pinned `libprotoc 37.0` produces
  SHA-256 `b1a89d4366cb80d5526a3bfe778f65e1902d710f97a5ccc39387b09515b8a82e`,
  byte-identical to the committed fixture after the P2D1-F01 corrective fixture
  additions.
- Phase 2-D.1 synthetic tests: **PASS**.
- Phase 2-D.1 real vectors: 4/4 expected outcomes **PASS**.
- Phase 2-C vectors: 29/29 expected outcomes **PASS** after the two documented
  capability-transition expectations above.
- Phase 2-B Loader / Registry v5, full-descriptor Loader and the Phase 2-C
  regression suite: **PASS**.
- P2D1-F01 corrective verification: `go test -count=1 ./...`, `go vet ./...`
  and `go test -count=1 -race ./...`, run with the complete external
  DescriptorSet, and the Phase 2-D.1 focused suite: **PASS**.

CI status: see the checks on the Draft PR. The ordinary CI workflow
does not provision the external full descriptor, so its full-descriptor and
public-vector tests are skipped; this report does not represent those skips as
CI passes.

CI link: https://github.com/odango-chan/nas-codec/pull/8/checks

## 8. Known limitations

- LENGTH_WIDTH type 1 `NONE` with a value sharing the discriminator octet is
  explicitly `UNSUPPORTED_RULE` (the formal Service-level-AA type 1 case).
- Sequence predecessor/successor condition operands remain explicitly
  unsupported. The formal descriptor currently contains none.
- Cross-message COUNT and LENGTH_DERIVATION field references remain explicitly
  unsupported; cross-message condition references are implemented.
- `CONSISTENCY`, `PLACEMENT` and `ALTERNATE_IEI` rule kinds remain unsupported
  and fail closed when a live field requires them.
- Layout steps `DISCRIMINATOR_OCTET` and `DELEGATED_PAYLOAD`, and conditional
  block Encode, remain unsupported.
- Unknown optional IE preservation, security-protected NAS unwrapping, MAC/SQN,
  ciphering and integrity protection remain out of scope.
- Public-source vectors are project test inputs, not live network captures or a
  conformance oracle. Full-descriptor evidence requires the external
  ca-schemas DescriptorSet and is environment-gated in CI.

[![](https://img.shields.io/badge/powered_by-dsh-4D6BFE?style=flat-square&logo=deepseek&logoColor=white)](https://github.com/deepseek-ai/deepseek-harness)
