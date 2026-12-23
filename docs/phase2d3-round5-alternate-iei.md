# Phase 2-D.3 Round 5 — legacy alternate IEI acceptance

## 1. Scope and commit

Round 5 implements the eight formal `ALTERNATE_IEI` rules. The feature commit is
`1b6ab28eb549080bcfeb8dd487f3ee4745f2565d`; the review-fix path is
`3b5a54dc33249ccf4cff00207cf43b5c13e41fd7` followed by
`90fcce9cbeb6ca6f22d3d379d27ae2ef8a86cbf7`, the final implementation HEAD. It
is on top of the Round 4 documentation tip
`310fd19f32bc15ef3036def12966f3fb88b973df`. The branch and Draft PR #12 are
unchanged; no merge, tag or publish was performed.

## 2. Implementation

- The engine now executes the generic `ALTERNATE_IEI` rule path. On Decode, an
  alternate codepoint is accepted only after the resolved rule is checked for
  readiness and its `message_type_code`, `message_name`, `primary_iei`,
  `alternate_iei` and `iei_width_bits` match the current message and field.
  `findIE` resolves an alternate only when it is declared on an IE field of the
  current message.
- An accepted alternate occurrence is decoded through the primary field's
  existing IEI framing, conditional-presence, value-octet-bound, duplicate-IE
  and message-value decoding logic. The primary and alternate forms share the
  same occurrence identity, so a non-repeatable field seen once as primary and
  once as alternate fails as `DUPLICATE_IE`. Unknown or out-of-message
  codepoints remain `UNKNOWN_IEI`.
- Encode remains canonical. It emits only the primary IEI and has no path that
  emits an alternate codepoint. A legacy alternate wire therefore re-encodes to
  the primary wire by design; that is not a byte-identical round trip for
  legacy input.
- Load-time validation resolves each alternate rule and checks the rule payload
  against the field and message, and rejects primary/alternate or
  alternate/alternate IEI collisions across fields in the same message. The
  committed synthetic descriptor fixture was rechecked after the comment-only
  source edit and remains byte-identical.
- `supportedRuleKinds` now includes `ALTERNATE_IEI`; rule readiness still
  fails closed through `checkRuleExecutable` at Decode. No message-name or
  rule-ID special case was introduced, and no `proto.Marshal` NAS encoder was
  added.

## 3. Tests and evidence

The tests cover all eight rules in the five declared messages, plus the synthetic
fixture:

| Rule(s) | Message | Primary wire |
|---|---|---|
| `R-MAPPED-EPS-LEGACY-IEI-7F` | `PduSessionModificationRequest` | `2e0101c975000410000140` |
| `R-MODCMD-MAPPED-EPS-LEGACY-IEI-7F` | `PduSessionModificationCommand` | `2e0000cb75000410000140` |
| `R-REGREJ-FORBIDDEN-TAIS-ROAMING-LEGACY-IEI-3B`, `R-REGREJ-FORBIDDEN-TAIS-REGIONAL-LEGACY-IEI-3C` | `RegistrationReject` | `7e0044005f0100160100780004000102031d07000000000102031e0700000000010203` |
| `R-SERVICEREJ-FORBIDDEN-TAIS-ROAMING-LEGACY-IEI-3B`, `R-SERVICEREJ-FORBIDDEN-TAIS-REGIONAL-LEGACY-IEI-3C` | `ServiceReject` | `7e004d00500200015f0100780004000102031d07000000000102031e0700000000010203` |
| `R-DEREGREQTERM-FORBIDDEN-TAIS-ROAMING-LEGACY-IEI-3B`, `R-DEREGREQTERM-FORBIDDEN-TAIS-REGIONAL-LEGACY-IEI-3C` | `DeregistrationRequestUeTerminated` | `7e0047011d07000000000102031e0700000000010203` |

The alternate forms replace the primary framing octet (0x75 to 0x7F, 0x1D to
0x3B, or 0x1E to 0x3C) and leave the value unchanged. The tests decode the
alternate wire and assert that canonical re-Encode equals the primary wire. The
RegistrationReject and ServiceReject bases are the public message wires with a
single-partial-list TAI list added; the DeregistrationRequest uses the formal
message header, the mandatory `DeRegistrationType` half-octet value and the same
TAI list; the PduSessionModification messages add a one-entry mapped EPS bearer
context. The TAI-list value is `00000000010203` and the mapped EPS context value
is `10000140`. These are schema-derived wires, not externally captured real
vectors.

Negative tests cover:

- primary-plus-alternate duplicate for a non-repeatable field;
- malformed alternate framing/value length;
- an alternate codepoint outside its declared message;
- a load-time alternate/primary IEI collision;
- alternate rule payload mismatches in message code, message name, primary IEI,
  alternate IEI and IEI width.

The synthetic fixture's alternate wire
`7e0601e1270105` decodes to the same `alpha_alt.code` as the primary wire
`7e0601e1260105`, and re-encodes canonically to the primary wire.

## 4. Coverage and counts

Eight rules moved from Unsupported to Supported:

- `R-MAPPED-EPS-LEGACY-IEI-7F`
- `R-MODCMD-MAPPED-EPS-LEGACY-IEI-7F`
- `R-REGREJ-FORBIDDEN-TAIS-ROAMING-LEGACY-IEI-3B`
- `R-REGREJ-FORBIDDEN-TAIS-REGIONAL-LEGACY-IEI-3C`
- `R-DEREGREQTERM-FORBIDDEN-TAIS-ROAMING-LEGACY-IEI-3B`
- `R-DEREGREQTERM-FORBIDDEN-TAIS-REGIONAL-LEGACY-IEI-3C`
- `R-SERVICEREJ-FORBIDDEN-TAIS-ROAMING-LEGACY-IEI-3B`
- `R-SERVICEREJ-FORBIDDEN-TAIS-REGIONAL-LEGACY-IEI-3C`

Rule totals: **SUPPORTED 432 / PARTIAL 388 / UNSUPPORTED 10 /
SCHEMA_INCOMPLETE 3**. The unsupported rules are now the ten `PLACEMENT` rules.
`ALTERNATE_IEI` has 8 Supported rules. The capability inventory is unchanged:
**25/35** complete conditional-block layouts, **53/64** child sequences,
**16/64** formal public-wire-verified conditional blocks and **22/58** formal
message types with public wire evidence. No new message type or public vector
was added.

The temporary v0.4 corpus harness was rerun; the result is unchanged at
48 MATCH / 304 DECODE / 56 ENCODE / 0 DIFF (408 records) and
22 / 230 / 47 / 0 (299 unique inputs). The available samples do not carry the
legacy alternate codepoints for these messages.

## 5. Independent review

`reviewer-round5` reviewed `1b6ab28` and returned **GO** on the code commit,
with no HIGH or MEDIUM **code** findings. It confirmed the five-message scope
checks, duplicate semantics, all eight rule tests, canonical Encode, load-time
collision and payload checks, the descriptor-fixture check and the unchanged
corpus result. It raised a **HIGH process finding** because the then-uncommitted
working-tree documentation preemptively claimed a GO before the review returned;
that draft wording was corrected to the actual verdict before the documentation
was committed. It also raised these LOW items:

1. The formal "wrong message" check changed a RegistrationReject IEI byte
   (0x5F) to 0x27, which only tested an unknown IEI. The test now uses 0x7F (the
   mapped-EPS alternate, declared only in PduSessionModification messages) in a
   RegistrationReject wire; the synthetic Beta wire separately tests an
   out-of-message alternate from another message.
2. Test gaps: a repeated field allowing primary+alternate has no formal
   instance; alternate/alternate duplicate, an INCOMPLETE alternate rule at
   Decode, and alternate metadata on non-OPTIONAL_IE fields have been added to
   the tests; intra-field repeat/width load rejection and full-Load rule-payload
   mutation remain partially helper-level. The code paths were inspected and no
   formal defect was found.
3. The reviewer read the one-element TAI-list fixture's `number_of_elements=0`
   as inconsistent and suggested 1. The formal field notes say codes 0..15
   encode 1..16 elements, so code 0 is the schema-consistent one-element value;
   setting 1 would declare two elements. The engine's documented TAI count
   relation is not implemented, so the fixture keeps the header code directly.
4. Cross-width 4-bit/8-bit alternate resolution remains field-order dependent
   and load-time collision checks are same-width; the formal schema has no
   4-bit alternate and no overlap for the eight 8-bit rules. This is recorded as
   a residual for future schemas.

The review-fix commit is `3b5a54d` (non-optional alternate metadata rejection
and additional negative tests); CI run `51163774000` passed. `reviewer-round5fix`
returned **GO** on `3b5a54d` with no HIGH or MEDIUM code findings. It confirmed
the TAI-list code-0 fixture is schema-consistent and raised LOW notes: the
alternate metadata guard ran only for `nas_message` fields, so metadata on a
nested field was silently ignored at Load; the decoder-only alternate case
lacked a dedicated test. Follow-up commit `90fcce9` adds the `buildFieldPlan`
rejection for alternate metadata on non-NAS fields and the decoder-only load
test. Final CI run `51165947617` is recorded in the PR body.

## 6. Verification

Local validation with `GOWORK=off`:

- `go build ./...` — PASS.
- `go vet ./...` — PASS.
- `go test -count=1 ./...` without the formal descriptor — PASS.
- `go test -count=1 ./...` with the pinned formal descriptor — PASS.
- `go test -count=1 -race ./...` without the formal descriptor — PASS.
- `go test -count=1 -race ./...` with the pinned formal descriptor — PASS.
- Synthetic fixture regeneration matches
  `testdata/schema/example.descriptor.pb`.
- Corpus rerun: 48/304/56/0 records, 22/230/47/0 unique.

GitHub Actions for final implementation HEAD `90fcce9`:
[run 51165947617](https://github.com/odango-chan/nas-codec/actions/runs/51165947617).
The review-fix commit `3b5a54d` passed
[run 51163774000](https://github.com/odango-chan/nas-codec/actions/runs/51163774000);
the Round 5 feature commit `1b6ab28` passed
[run 51160786043](https://github.com/odango-chan/nas-codec/actions/runs/51160786043).

## 7. Remaining risks

- Legacy alternate input is intentionally canonicalized; callers that require
  byte-identical preservation of legacy wires must retain the original bytes.
- Unknown or out-of-message alternate codepoints are not accepted.
- The remaining broad formal gaps are contract/schema-level rather than missing
  alternate-IEI handling: the unknown/untyped one-of fallback member, the
  TAI-list `number_of_elements` relation and CAG trailing-octet tolerance have
  no machine-readable metadata in this descriptor. `PLACEMENT` and type 1
  `LENGTH_WIDTH NONE` remain implementable formal features with no completed
  layout at stake; value-plan named/dynamic lengths have no current formal
  instances.
