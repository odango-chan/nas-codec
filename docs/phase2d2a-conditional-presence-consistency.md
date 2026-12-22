# Phase 2-D.2-A — conditional presence and consistency runtime

This report records the Phase 2-D.2-A implementation in `odango-chan/nas-codec`.
The work was developed on branch
`feat/phase2d2a-conditional-presence-consistency-20261217` from PR #8 head
`bc08729dbc4eaf6f53fe02c7502aaf334c904c2a`. The baseline schema is ca-schemas
2.2.0 with rule registry v5 and 833 rules. The public contract and the formal
ca-schemas schema were not modified.

## 1. Conditional presence

### Defect

The previous walker evaluated a field condition only when the field was
present, or for a `REPEATED_REQUIRED` list that needed a presence decision.
An absent conditional field could therefore evade its condition: a true
condition with a missing field was accepted. A Phase 2-D.1 acceptance probe
recorded this as a known gap.

### Implemented semantics

`validateMessageConditions` (`condition.go`) is the single walk used by both
Decode and Encode. Every field carrying a conditional rule is checked whether
the field is present or absent:

| Condition | Field | Result |
|---|---|---|
| true | present | pass |
| true | absent | `MISSING_MANDATORY` (rule id and field are reported) |
| false | present | `CONDITION_VIOLATION` |
| false | absent | pass |

- The binding is selected by matching the binding's message full name and field
  name against the live message instance and the field carrying the rule.
  Conditions are never guessed from a field name alone.
- `NAS_CONDITION_SCOPE_DECODE` / `ENCODE` / `BOTH` is honored. A binding whose
  scope does not cover the current operation is not applied; it neither
  requires nor forbids the field for that operation.
- A condition that needs caller context and does not receive the key fails
  closed with `MISSING_CONTEXT`. This applies to absent fields too; the engine
  does not default the decision.
- Ordinary fields and repeated fields use the same validation. Presence of a
  repeated field means at least one element.
- `REPEATED_REQUIRED` keeps its previous semantics: an unconditional required
  list needs at least one element, and a conditionally gated required list is
  required only when an applicable condition is true. A false condition with
  zero elements still passes.
- Fields without a conditional rule are untouched by this walk; unconditional
  field behavior is unchanged.
- For a conditional block in an element layout, single-binding and
  multi-binding rules use the same target matching: a binding applies to the
  block only when its message is the block's element message (or is
  contextual) and its field occurs in the block, and it applies to the current
  operation only when its scope covers that operation. A binding that does not
  meet both conditions is not evaluated. The block is selected when at least
  one applicable binding is true. A block with no matching binding, or no
  matching binding in scope for the current operation, fails closed with
  `UNSUPPORTED_RULE`; the engine never evaluates an inapplicable binding,
  falls back to an unrelated binding, or guesses the block presence.

The change is generic. There is no switch on a NAS message type, IE name or
field name.

## 2. Generic consistency interpreter

`consistency.go` implements one generic dispatcher for the consistency rule
kind, one field-reference resolver, and one validator for each implemented
consistency kind.

### Dispatcher

`validateMessageConsistency` discovers consistency rules from the live
message's field plan. A rule runs when a participating field instance is
present; an implemented rule with all fields absent is vacuously satisfied
(zero-field `MUTUAL_EXCLUSION` and an empty pairing list). An unsupported rule
kind on an unselected branch is not triggered and does not block the
operation; once triggered, it fails closed. Decode and Encode call the same
dispatcher.

Field references use the explicitly declared message full name and field name.
Current-message and contextual references resolve directly; explicit references
to another message use the same active-scope instance resolution as condition
operands (unique live instance, reachable-but-absent, or structured failure).

### MUTUAL_EXCLUSION

`validateMutualExclusion` counts the present bound fields on the live message
and rejects two or more with `CONDITION_VIOLATION`. The error carries the rule
id and the present field names in its message, and exposes the last present
field in the structured error's `Field`. Zero fields are allowed here; the
independent conditional-presence rules decide whether zero is legal in a given
message. The formal rule
`R-5GMM-PAYLOAD-CONTAINER-CONTENT-EXCLUSIVITY` (`ca.protocol.nas.v1.PayloadContainer`)
is handled by this validator.

### SEQUENCE_PAIRING

`validateSequencePairing` resolves the repeated message list field, its
element descriptor and the discriminator field, then walks the live list in
instance order. For the implemented one-to-one adjacent mode:

- First must be immediately followed by Second; a missing, non-adjacent or
  reversed partner is rejected;
- Second cannot appear without a preceding First;
- duplicate First or Second elements without their partner are rejected;
- valid multiple pairs in one list are accepted;
- a discriminator value matching neither First nor Second is an unrelated
  element and is ignored unless it breaks a pair's adjacency.

The formal rule `R-SERVICE-LEVEL-AA-PAYLOAD-PAIRING`
(`ca.protocol.nas.v1.ServiceLevelAaContainer.parameters`, discriminator
`parameter_type`, First `0x0040`, Second `0x0070`) is handled by this
validator. Failure is `CONDITION_VIOLATION` with the rule id, list field and
discriminator information.

### Unsupported consistency kinds

`PRESENCE_PAIRING` and unknown consistency kinds remain fail-closed with
`UNSUPPORTED_RULE` when triggered. A `SEQUENCE_PAIRING` whose declared
`one_to_one` or `adjacent` flag is false also fails closed rather than
partially enforcing the rule.

## 3. Load-time validation

The Loader validates consistency rules without evaluating live instances:

- the consistency kind and payload shape must agree (for example a
  `MUTUAL_EXCLUSION` rule must not carry `sequence_pairing`);
- every `FieldReference` resolves (the existing registry-wide reference pass);
- a `SEQUENCE_PAIRING` list field resolves to a repeated message field;
- the discriminator exists in the element message and is a comparable scalar
  (integer, enum or bool), not repeated or a map;
- First/Second value sets are non-empty, distinct within each set,
  non-overlapping, inside the discriminator's declared enum/numeric domain and,
  when present, inside the field's declared value bounds. The bound comparison
  follows the discriminator's protobuf scalar kind: signed kinds use signed
  comparison without converting negative values to `uint64`, unsigned kinds
  use unsigned comparison, and unsupported kinds fail closed;
- MUTUAL_EXCLUSION/PRESENCE_PAIRING bind at least two distinct field
  references, and SEQUENCE_PAIRING's bound fields do not conflict with its
  list field.

List contents, instance presence, ordering and multiple live instances are
runtime facts and are not rejected at Load.

## 4. Tests and formal schema evidence

New synthetic fixture: `testdata/schema/phase2d2a.proto` (original,
non-normative) with descriptor
`testdata/schema/phase2d2a.descriptor.pb`, generated by
`scripts/gen-phase2d2a-fixture.sh`.

`phase2d2a_test.go` covers, for both Decode and Encode:

- the four-state conditional-presence matrix for an ordinary field and a
  repeated field;
- missing caller context, an Encode-only binding scope skipped on Decode, and
  unconditional field behavior;
- unconditional and conditional `REPEATED_REQUIRED` regression;
- `MUTUAL_EXCLUSION` with zero, one, two and three present fields;
- `SEQUENCE_PAIRING` with a valid single pair, valid multiple pairs, missing
  First, missing Second, reversed order, non-adjacent elements, duplicate
  First/Second, and unknown discriminator values;
- Load rejection of malformed consistency payloads, references, list fields,
  discriminators and value sets.

`phase2d2a_blocks_test.go` and the original synthetic fixture
`testdata/schema/phase2d2a_blocks.proto` cover conditional-block binding
selection in element layouts:

- a single Decode-only binding, single Encode-only binding and single BOTH
  binding;
- a multi-binding rule whose bindings have different scopes, proving that
  only the binding in scope for the current operation is evaluated;
- a binding whose field is not inside the block and a binding whose message is
  not the block's element message, both failing closed before the expression
  is evaluated;
- the correct fail-closed behavior when no matching binding is in scope for the
  current operation.

`phase2d2a_ranges_test.go` mutates the synthetic discriminator's protobuf type
and declared bounds to cover signed negative values with only `value_max`,
signed negative values with `value_min`, signed positive bounds, int32, uint32
and uint64 domains, and unsupported kinds. For every accepted descriptor it
also runs the runtime sequence-pairing dispatcher with the same negative or
unsigned discriminator values, so Load acceptance and runtime matching are
checked in the same signed/unsigned domain.

`phase2d2a_real_test.go` uses the real ca-schemas DescriptorSet:

- it checks that both formal rules decode with the expected kind, fields,
  list field, discriminator and First/Second values;
- it runs the formal `MUTUAL_EXCLUSION` rule on live `PayloadContainer`
  instances built from the real ca-schemas descriptor for zero, single, double
  and triple presence;
- it runs the formal `SEQUENCE_PAIRING` rule through the public Decode and
  Encode APIs on real `ServiceLevelAuthenticationCommand` messages carrying
  `ServiceLevelAaContainer` parameter lists, covering valid single/multiple
  pairs and all rejected pairing shapes. Invalid-wire inputs for Decode are
  obtained by encoding the formal header and mandatory part without the tree
  validator, so the public decoder receives a real wire message and reports
  the pairing violation itself.
- it checks the conditional-block binding facts of the formal descriptor: 35
  element-layout rules contain 64 `CONDITIONAL_BLOCK` steps referencing 56
  distinct conditional rules (41 single-binding, 15 multi-binding). Every
  block step has at least one binding whose message and field target that
  block, and every matching formal binding has scope `BOTH` (84 matching
  bindings). No formal conditional-block rule is affected by the scope filter.

Full wire round-trip of `PayloadContainer` remains gated by pre-existing
layout limitations (conditional-block encoding and message-typed layout field
steps are not implemented in this phase). The formal MUTUAL_EXCLUSION rule is
therefore exercised on live instances from the real descriptor rather than
through a full PayloadContainer wire round trip; the synthetic fixture covers
the complete Decode/Encode matrix for the same generic validator.

The Phase 2-D.1 vector for `PduSessionModificationReject` was affected by the
corrected conditional semantics: with a present back-off timer and a 5GSM cause
outside the exclusion list, the schema's `R-PDUSESSMODREJ-RE-ATTEMPT-INDICATOR`
condition is true, and the seed omits `re_attempt_indicator`. The manifest now
records the expected rejection (`MISSING_MANDATORY`) instead of silently
accepting the missing field. Context maps in the Phase 2-C and Phase 2-D.1
manifests were expanded with the caller decisions now required for absent
conditional fields; no descriptor bytes or schema identities changed.

## 5. Coverage

With the two formal consistency rules now executable, the full 833-rule v5
registry is classified as:

| Status | Rules |
|---|---:|
| Supported | 384 (380 CONDITIONAL + 2 LENGTH_WIDTH + 2 CONSISTENCY) |
| Partially supported | 428 |
| Unsupported | 18 (10 PLACEMENT + 8 ALTERNATE_IEI) |
| INCOMPLETE | 3 |

## 6. Known limits in this phase

- `PRESENCE_PAIRING` is not implemented because the formal registry does not
  use it; it fails closed when triggered.
- `SEQUENCE_PAIRING` supports the declared one-to-one adjacent mode used by
  the formal registry. Other flag combinations fail closed.
- Conditional-block encoding and message-typed layout field steps were outside
  this phase. Conditional-block encoding is completed in Phase 2-D.2-B
  ([phase2d2b-conditional-block-encode.md](phase2d2b-conditional-block-encode.md));
  message-typed layout field steps remain a later capability.
- The conditional-presence correction is intentionally a behavioral change for
  callers of schemas with absent conditional fields: Encode/Decode now require
  the caller context decision and report `MISSING_MANDATORY` when a true
  condition has no field.

## 7. Conditional-block binding-scope follow-up

The formal ca-schemas DescriptorSet used for these checks is the external
descriptor with SHA-256
`0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6`
(1,241,029 bytes). It was not modified. All commands were run locally from the
PR branch with `GOWORK=off` and
`NAS_CODEC_FULL_DESCRIPTOR` pointing at that descriptor; the repository CI
workflow does not provision the external descriptor and therefore does not
report a full-descriptor Load as executed.

| Command | Result |
|---|---|
| `go test -count=1 -run '^TestFullDescriptor' -v .` | PASS (`TestFullDescriptorLoadFromEnvironment`, `TestFullDescriptorAuthenticationRequestSpotCheck`) |
| `go test -count=1 -run '^TestPhase2C' -v .` | PASS |
| `go test -count=1 -run '^TestPhase2D1' -v .` | PASS |
| `go test -count=1 -run '^TestPhase2D2AFormal' -v .` | PASS |
| `go test -count=1 -run '^TestPhase2D2AConditionalBlockBindingScope$' -v .` | PASS |
| `go test -count=1 ./...` (with descriptor) | PASS |
| `go test -count=1 -race ./...` (with descriptor) | PASS |
| `go test -count=1 ./...` and `go test -count=1 -race ./...` (without descriptor) | PASS |
| `go vet ./...` | PASS |

`TestPhase2D2AFormalConditionalBlockBindings` records the formal facts: 35
element-layout rules contain 64 `CONDITIONAL_BLOCK` steps referencing 56
distinct conditional rules (41 single-binding and 15 multi-binding); every
block step has at least one binding whose message and field target the block;
all 84 matching bindings have scope `BOTH`. No formal conditional-block rule is
affected by the scope filter. The new synthetic fixture and tests cover the
latent cases that the formal descriptor does not contain.
