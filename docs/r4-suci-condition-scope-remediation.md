# R4 SUCI condition-scope remediation

Status: **Draft**. This report records the isolated Codec-layer correction for
the R4 multi-instance scope regression. It does not change the schema and does
not merge, mark ready, tag, or release any PR.

| Item | Value |
|---|---|
| Repository | `odango-chan/nas-codec` |
| Exact base | `fa97ce54524e6791c3e89393e8a8b65c1fbd9bfd` |
| Base branch | `feat/r4-deduplicated-corpus-regression-20261225` |
| Remediation branch | `fix/r4-suci-condition-scope-20261225` |
| Parent PR | PR #22, left OPEN / Draft and unchanged |

The implementing commit and the exact-head CI run are recorded in the body of
the independent Draft PR. The parent PR is not modified by this work.

## Result

The failing reference was not a genuinely ambiguous descriptor reference.
The old resolver pooled instances from every active scope and every active
scope's direct children into one candidate set. That set included both:

- `RegistrationRequest.five_gs_mobile_identity` (the enclosing
  `FiveGsMobileIdentity` of the current `SuciIdentity`), and
- the present sibling `RegistrationRequest.additional_guti` (a different
  `FiveGsMobileIdentity`).

The resolver now walks outward from the evaluating message and stops at the
nearest lexical declaration scope. In this case the nearest hit is the one
enclosing `FiveGsMobileIdentity`; the sibling under the outer
`RegistrationRequest` is shadowed and is not a candidate. The R4 row moves past
the scope error without changing any aggregate status count. It still does not
decode because a later, unrelated conditional-presence rule fails. That new
diagnostic is described below and is not being relaxed or hidden.

## Exact reproduction and trace

External inputs used for the replay (not committed to the repository):

| Input | Identity |
|---|---|
| `samples.csv` | 408 rows, 391 candidate + 17 CHECK, SHA-256 `4463ecfe22174d92178b828a645d101f1d467449f9713db0fdba5c03c867b8cb` |
| `contexts.csv` | 848 historical trials, SHA-256 `0a4aad9eb51b921a16304d626593db8eaf368366d5e4a807a2fd8d2cbddc6f95` |
| Historical pinned descriptor | ca-schemas `f71a0991206a4e002bfc4fb02121ecb387aeb22d`, SHA-256 `9cd48e67cc3eeab6c0049aefefcec541a83a530bce424ea1174ead888c676ff5` |
| PR #52 base-main descriptor | ca-schemas `73b5a7cba27c92217933cec87d414cf408812888`, SHA-256 `858133e3424b15f7c960ac5d61537eb7a8ef481bc780382d722b6cc6ed532cca` |
| PR #52 head descriptor | ca-schemas `be93b0e826e3b5a890b65d1e3ef0a8af444ba605`, SHA-256 `358028e28380f468d3fe24177c68c0d530d4cdd4cb87b4eeab190ac988c52e84` |

The PR #52 head descriptor has the same checksum as the Placement descriptor
pin used by CI. The R4 driver was built from the exact Codec commit under test.

The affected raw input is result row 132:

| Provenance field | Value |
|---|---|
| Source | `OxiRush`, `nas-5gs.tsv` line 3 |
| Label / message | `RegistrationRequest-optional` / `RegistrationRequest` |
| Plain SHA-256 | `7369f55271d7e6ccf99194d192ad7417d85b947cf14e807ce28b75a0da016942` |
| Before | `DECODE / UNSUPPORTED_RULE`, field `suci_imsi`: `condition reference to message ca.protocol.nas.v1.FiveGsMobileIdentity is ambiguous: 2 distinct active instances` |
| After | `DECODE / CONDITION_VIOLATION`, rule `R-REGREQ-REQUESTED-T3512-VALUE`, field `requested_t3512_value` |

The descriptor rule involved before the change is
`R-5GMM-MOBILE-IDENTITY-SUCI-VARIANT`:

- binding target: `ca.protocol.nas.v1.SuciIdentity.suci_imsi`;
- field-value operand: `ca.protocol.nas.v1.FiveGsMobileIdentity.supi_format`;
- compared enum set: `SUPI_FORMAT_IMSI`;
- the companion `suci_nai` binding uses the same referenced message with the
  NAI format enum set.

`NasFieldReference` carries an explicit message full name and field name, not
a field path or list index. For this rule the current message is
`SuciIdentity`, and the lexical scope path at the failure is:

1. `RegistrationRequest` (root; both identity fields are present);
2. `FiveGsMobileIdentity` at `RegistrationRequest.five_gs_mobile_identity`
   (the active ancestor owning the current `SuciIdentity`);
3. `SuciIdentity` at `five_gs_mobile_identity.suci` (the current message).

During the value parse the `SuciIdentity` condition ran before the later
`additional_guti` field was populated and saw only candidate 1. After the whole
message was built, the shared final condition walk re-evaluated it with both
identity fields present. The old implementation collected active scopes and
all of their direct children:

- candidate 1: the active ancestor `five_gs_mobile_identity`, also reachable as
  a direct child of the root (deduplicated by ProtoBuf instance identity);
- candidate 2: `additional_guti`, also a direct child of the root.

That produced two distinct candidates and the fail-closed ambiguity error.
The second instance is a sibling of candidate 1 at the root, not an enclosing
instance of the current `SuciIdentity`.

## Generic correction

`resolveMessageInstance` now follows the active message path from the
evaluating message outward:

1. The current message is the starting scope. An explicit reference to its own
   message type resolves to that instance.
2. Otherwise the resolver checks whether the scope declares direct child
   fields of the referenced type.
3. A scope whose own instance has the referenced type, or that declares such a
   child field, is the nearest lexical hit. Outer scopes are shadowed and are
   not merged into its candidate set.
4. Within the hit scope, every present matching direct child (including every
   present repeated/list element) is a candidate, deduplicated by actual
   ProtoBuf instance identity. More than one distinct candidate still returns
   `UNSUPPORTED_RULE`; no first/last choice is made.
5. A hit scope that declares the type but has no present instance is
   reachable-but-absent, the existing `PRESENT=false` semantics. It does not
   fall through to a different outer instance.

This rule is descriptor-driven and contains no NAS message name, SUCI field
name, message-type switch, or protocol-specific special case. In the failing
case the nearest hit is the single enclosing `FiveGsMobileIdentity`; no
metadata beyond the already declared message type is needed. A reference with
two present matching instances in the *same* hit scope still has no instance
anchor in `NasFieldReference` and remains fail-closed. Such an intended
reference would require the Schema Owner to add explicit instance/path
metadata (for example a field path plus list index or an instance discriminator);
the Codec must not invent a first/last selection.

Decode and Encode both validate through `walkMessageConditions`, the same
`evaluateExpression` path, and the same resolver. Decode calls the final walk
after the message tree is built; Encode calls it before writing any octet.
Placement planning and execution code was not changed.

## Follow-up: non-empty Scope Stack membership boundary

An independent review of the first remediation (`0047d79`) found a remaining
boundary defect in `resolveMessageInstance`. If `ctx.scopes` was non-empty but
the supplied evaluating `msg` was not one of its frames, `currentIndex` stayed
`-1`. The resolver then searched only `[]protoreflect.Message{current}` and
silently ignored every active ancestor scope. That bypassed the lexical path
and could resolve an unrelated local child or a local instance instead of
failing closed.

The resolver now enforces the following decision table before looking for any
candidate:

| Scope Stack | Evaluating message | Decision |
|---|---|---|
| Empty | Any valid evaluating message | Preserve the direct-evaluation fallback: the evaluating message is the sole scope, so self and direct-child references still work. |
| Non-empty | Present in the stack | Start at the last matching frame and walk outward. A nearest lexical hit shadows outer scopes; same-scope multiple candidates remain fail-closed. |
| Non-empty | Absent from the stack | Return `UNSUPPORTED_RULE` with a scope-invariant diagnostic before inspecting the message or any candidate. Return no instance and `present=false`, `reachable=false`. |

No top-of-stack guess, first/last candidate selection, fallback to the local
message tree, or compatibility relaxation is used for the third row. The
existing nearest-hit and same-scope ambiguity behavior for the second row is
unchanged.

### Production call-path audit

This invariant was checked against the production call graph, not inferred
from tests:

- `Decode` pushes the root in `beginParse` and keeps it on the stack through
  `parseSession.close`; the final `validateMessageConditions` walk receives
  that same root and context. Child value/element decoders push their current
  message before evaluating field, block or oneof conditions.
- `Encode` pushes the root before both its pre-write
  `validateMessageConditions` walk and its layout pass. Nested value/element
  encoders push each child before evaluating its conditions.
- `walkMessageConditions` requires its caller to have the current message on
  the stack. It pushes every recursively visited child with `withMessage`
  before calling itself on that child.
- `evaluateExpression` and `evaluateOperand` pass the same `msg` and `ctx`
  through to `resolveFieldValue` and `resolveMessageInstance`; they do not
  substitute the stack top or another instance.
- `validateMessageConditions` is the shared final condition check for both
  directions: Decode calls it after the tree is complete, Encode before any
  wire octet is written. The layout-time checks and conditional-block gates
  use the same evaluator and resolver.
- Other resolver consumers (consistency checks, list-length resolution and
  ancestor oneof-discriminator source lookup) execute under those same pushed
  frames. The Placement shadow-context path copies the stack, replaces the
  matching frame with its shadow or pushes the shadow if no frame matched, and
  evaluates with that shadow as the current message.

Consequently a non-empty stack that omits the evaluating message is not a
valid production state. It is now rejected as a scope error instead of being
silently treated as an empty stack.

## Tests added or strengthened

- `TestConditionScopeCurrentAncestorAndDirectChild`: explicit current,
  direct-child, and nearest-ancestor references, including an outer sibling
  that must not compete with the nearest ancestor.
- `TestConditionScopeRepeatedChildrenUseOnlyTheirParent`: two live
  `ScopeTarget` instances, each with a repeated list of `ScopeProbe` children;
  each list element reads only its own enclosing target. The test round-trips
  Decode and Encode and checks re-encoding is byte-identical.
- `TestConditionScopeSiblingCannotSatisfyCondition`: a same-type outer sibling
  with the matching value cannot satisfy a probe whose own ancestor has a
  different value; the failure is `CONDITION_VIOLATION`, not a successful
  lookup by sibling.
- `TestRegistrationRequestSUCIMultipleActiveIdentityInstances`: loads the full
  formal descriptor, dynamically builds an encoded `RegistrationRequest` with
  both a SUCI identity and an additional GUTI (using the committed synthetic
  base vector; no external corpus bytes are added), and requires
  Encode -> Decode -> Encode byte equality plus ProtoBuf semantic equality.
- `TestPhase2D1MessageInstanceCandidates`: adds the nearest-ancestor
  shadowing case and a repeated/list ambiguity case, and updates the old
  candidate that treated a same-type sibling as part of the current lookup.
- `TestPhase2D1MessageInstanceDecodeEncodeSymmetry`: updates the old expected
  failure to assert that a nearer ancestor wins over a same-type sibling and
  that the result survives Decode/Encode/re-Encode; the genuinely ambiguous
  direct-child case still fails in both directions.
- `TestConditionScopeEmptyStackFallback`: an empty stack resolves both the
  evaluating instance itself and its direct child to the actual instances.
- `TestConditionScopeNonEmptyStackBoundary`: a present evaluating message
  resolves the nearest ancestor while an outer same-type sibling exists;
  multiple instances in that one hit scope still return no selection and an
  ambiguity error; a non-empty stack that omits the evaluating message returns
  the scope error without returning its local child.
- `TestConditionScopeBoundaryDecodeEncodeConsistency`: public Encode and
  Decode reject the same-scope ambiguity with the same error code and no
  result; the shared final walk rejects the missing message scope for both
  operation directions. This test is an internal invariant test, not a claim
  that exported Decode/Encode can create that invalid stack state.

Existing field-conditional presence, repeated-field, consistency, formal
Descriptor, R1 Placement and R2 API tests were run unchanged except for the two
phase2d1 expectations whose old semantics were the defect being corrected.

## R4 before/after

All three descriptors were replayed for both the exact base Codec and the
remediation Codec, with all 848 external context trials. Counts are
`MATCH / DECODE / ENCODE / DIFF`; an omitted `ENCODE` bucket is zero.

| Descriptor snapshot | Raw 408 | Deduplicated 299 | Candidate raw 391 | CHECK 17 | Historical contexts 848 |
|---|---|---|---|---|---|
| Historical pinned (`f71a099`) before | 358 / 47 / 0 / 3 | 253 / 43 / 0 / 3 | 358 / 30 / 0 / 3 | 0 / 17 / 0 / 0 | 778 / 67 / 0 / 3 |
| Historical pinned (`f71a099`) after | 358 / 47 / 0 / 3 | 253 / 43 / 0 / 3 | 358 / 30 / 0 / 3 | 0 / 17 / 0 / 0 | 778 / 67 / 0 / 3 |
| PR #52 base main (`73b5a7c`) before | 339 / 47 / 19 / 3 | 240 / 43 / 13 / 3 | 339 / 30 / 19 / 3 | 0 / 17 / 0 / 0 | 759 / 67 / 19 / 3 |
| PR #52 base main (`73b5a7c`) after | 339 / 47 / 19 / 3 | 240 / 43 / 13 / 3 | 339 / 30 / 19 / 3 | 0 / 17 / 0 / 0 | 759 / 67 / 19 / 3 |
| PR #52 head (`be93b0e`) before | 345 / 41 / 19 / 3 | 244 / 39 / 13 / 3 | 345 / 24 / 19 / 3 | 0 / 17 / 0 / 0 | 771 / 55 / 19 / 3 |
| PR #52 head (`be93b0e`) after | 345 / 41 / 19 / 3 | 244 / 39 / 13 / 3 | 345 / 24 / 19 / 3 | 0 / 17 / 0 / 0 | 771 / 55 / 19 / 3 |

The 408 raw rows, 299 unique byte inputs, 391 candidate rows, 17 CHECK rows and
848 context trials are separate denominators. The context breakdown for
PR #52 head is unchanged before/after: empty-context 408 = 345 / 41 / 19 / 3;
historical candidate-context 440 = 426 / 14 / 0 / 0. Candidate contexts remain
diagnostic hypotheses, not procedure-state evidence.

Per-row comparison across all three descriptors found exactly one changing
input: the same row-132/plain-SHA input described above. In each descriptor it
changes from the scope ambiguity to the later T3512 condition violation. No
ambiguous error remains in any raw or context replay. The three existing
byte-different canonicalization results are unchanged; this fix introduced no
new normalization.

### Scope-boundary follow-up replay

The follow-up resolver change was also replayed with all three descriptors and
the same external inputs. Before means the prior PR #31 head `0047d79`; after
means this follow-up. For every descriptor, all raw-408, unique-299,
candidate-unique-283 and contexts-848 record entries compare semantically
equal before and after: **0 changed entries** out of
`3 × (408 + 299 + 283 + 848) = 5514` checked entries. The aggregate status and
attribution maps are also identical. No `ambiguous` or scope-invariant
diagnostic appears in any replay output.

| Descriptor snapshot | Raw 408 | Deduplicated 299 | Candidate raw 391 | CHECK 17 | Historical contexts 848 |
|---|---|---|---|---|---|
| Historical pinned (`f71a099`) | 358 / 47 / 0 / 3 | 253 / 43 / 0 / 3 | 358 / 30 / 0 / 3 | 0 / 17 / 0 / 0 | 778 / 67 / 0 / 3 |
| PR #52 base main (`73b5a7c`) | 339 / 47 / 19 / 3 | 240 / 43 / 13 / 3 | 339 / 30 / 19 / 3 | 0 / 17 / 0 / 0 | 759 / 67 / 19 / 3 |
| PR #52 head (`be93b0e`) | 345 / 41 / 19 / 3 | 244 / 39 / 13 / 3 | 345 / 24 / 19 / 3 | 0 / 17 / 0 / 0 | 771 / 55 / 19 / 3 |

Row 132 and its empty-context trial (context row 328) still fail at the
unrelated `R-REGREQ-REQUESTED-T3512-VALUE` condition with status `DECODE`.
They are not counted as successes. The follow-up therefore adds no Decode,
Encode or byte-normalization regression relative to `0047d79`.

## Affected corpus sample after the fix

| Question | Result for the actual R4 row 132 |
|---|---|
| Decode succeeds? | **No.** It now reaches `CONDITION_VIOLATION / R-REGREQ-REQUESTED-T3512-VALUE` at `RegistrationRequest.requested_t3512_value`. |
| Encode succeeds? | **NOT_RUN** by R4: the replay driver does not call Encode after a Decode failure. |
| Can the encoded result be Decoded again? | **NOT_RUN** for the same reason. |
| ProtoBuf semantic equality? | **NOT_REACHED** for the corpus row. |
| Original-byte equality? | **NOT_REACHED** for the corpus row. |
| Allowed normalization difference? | **NONE_OBSERVED** for this row; it does not reach the byte-comparison stage. |

The post-fix failure is independent of scope resolution. The parsed root has
`requested_t3512_value` present and `t3324_value` present, while
`mico_indication` is absent. The descriptor's necessary-only rule says:

`requested_t3512_value present -> (mico_indication present AND t3324_value present)`.

Thus the exposed failure is a condition/source question, not another
same-type-instance lookup. This PR does not weaken the rule. Schema/source
owners need to confirm whether `R-REGREQ-REQUESTED-T3512-VALUE` is intended to
require both fields for this source case, or whether the OxiRush sample should be
classified as invalid. No new scope metadata is required to make that decision.

The separate constructed formal-descriptor test with two valid identities
**does** complete Encode -> Decode -> re-Encode with byte equality and
ProtoBuf semantic equality under both the historical and PR #52 head
descriptor. It is a focused engine regression test, not a claim that the
actual corpus row now MATCHes.

## Verification

Local verification used Windows Go `1.26.6` and, for the R4 Linux replay driver,
WSL Go `1.26.8`; `GOWORK=off`, the external descriptors above, and the pinned
`protoc 37.0` NewNAS fixture generated by the repository script. Results:

- `gofmt -l .`: clean.
- `go test -count=1 ./...` with all formal descriptor environment variables:
  PASS, 0 skips.
- `go vet ./...`: PASS.
- `go test -count=1 -race ./...` with the formal descriptor environment:
  PASS.
- CI required formal-descriptor pattern: PASS, all 71 required test names have
  a `--- PASS` line (including the new SUCI and scope tests); NewNAS and R2
  API-focused tests also PASS.
- `TestPlacement` with the pinned PR #52 descriptor: PASS, including the five
  R1 Placement cases named by CI.
- R4: all six baseline/candidate replay runs (three descriptors each) and all
  five reported denominators completed with the counts above. The follow-up
  repeated all three descriptors with the external corpus and 848 context
  trials; 5514 result entries compare equal to `0047d79`.

The exact-head CI run is linked from the independent Draft PR body. No merge,
Ready conversion, tag, release, or modification of PR #22, PR #21, or
ca-schemas PR #52 is part of this change.
