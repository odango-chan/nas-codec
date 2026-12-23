# Phase 2-D.3 Round 6 — type 1 shared discriminator octet

## 1. Scope and commits

Round 6 implements the generic `LENGTH_WIDTH NONE` / type 1 embedded-IE shared
discriminator octet path. The feature commit is
`1848ab698527744b325454bf9948f3be35d69144`; the review-fix and final
implementation HEAD is `9f604946c83102f618268ff773fe9159e635552a`. It is on top
of the Round 5 documentation tip
`a9a432f33928c81302271e6e77b771f1ae58fef1`. PR #12 remains Draft; no merge,
tag or publish was performed.

## 2. Implementation

- A layout LENGTH_FIELD step whose `LENGTH_WIDTH` rule selects `NONE` now hands
  the discriminator octet to the immediately following oneof step when that
  step declares `shares_discriminator_octet`. The length field is skipped; no
  length octet or separate value octet is emitted.
- The discriminator field holds the type 1 IEI in its high bits and the selected
  member's declared `value_bits` value in its low bits. On Decode the raw
  discriminator octet is split, the discriminator field is normalized to the
  IEI so the length-width rule selects `NONE` and oneof/condition selection see
  the embedded type, and the selected message member is decoded from the low
  value bits without advancing the cursor. On Encode the selected member value
  is encoded, checked against the value width, and merged into the
  discriminator octet, preserving canonical wire bytes.
- The length-width resolver supports discriminator overrides for candidate
  normalization during Decode. The shared state is carried per layout
  encoder/decoder and consumed by the sharing oneof step.
- Supported metadata shape: a sibling discriminator field in the current
  message, a message-typed type 1 member whose child message declares
  `value_bits`, and an immediately following oneof step with
  `shares_discriminator_octet`. Ancestor/embedded/wire discriminator sources,
  non-message members, missing `value_bits`, ambiguous candidates and other
  unresolved shapes fail closed.
- A guard rejects a layout whose preceding length-width rule may select `NONE`
  when the sharing shape is unusable, before raw length-width resolution could
  misinterpret an encoded type 1 octet as an unknown length-prefixed parameter.
  This closes the reviewer's generic fail-closed MEDIUM.

## 3. Tests and evidence

The tests use the formal `ServiceLevelAuthenticationCommand` path:

| Case | Wire |
|---|---|
| Type 0x0A pending indication true plus type 0x10 device ID | `2e0000d80006a11003414243` |
| Type 0x0A pending indication false plus type 0x10 device ID | `2e0000d80006a01003414243` |
| Two type 0x0A pending indications plus type 0x10 device ID | `2e0000d80007a1a11003414243` |
| Malformed bare 0x0A parameter octet | rejected with `UNSUPPORTED_RULE` |
| Type 0x0A parameter carrying a length field | rejected with `CONDITION_VIOLATION` |
| Type 0x0A sharing metadata with its `value_bits` cleared | rejected with `UNSUPPORTED_RULE` |

The valid cases decode, verify the parameter type normalized to 0x0A, verify the
length field is absent for the type 1 parameter, verify the pending indication
boolean and the mixed type 0x10 parameter, and re-encode byte-identically. The
multiple-parameter case exercises repeated element boundaries and confirms
state does not leak between type 1 elements. The malformed/length-presence/
cleared-metadata cases exercise fail-closed paths. The test helper
`p2d2aFormalSLAMessage` now supports type 0x0A and omits the conditional length
field for it.

Existing ServiceLevelAuthenticationCommand type 0x10/0x20 tests and the OxiRush
real vectors remain unchanged and pass.

## 4. Rule promotions and counts

Two rules move from Partial to Supported:

- `R-SERVICE-LEVEL-AA-PARAMETER-LENGTH-WIDTH`: all width cases, including type 1
  `NONE`/shared discriminator, execute.
- `R-LENGTH-SERVICE-LEVEL-AA-PARAMETER`: its following-octets length and
  `LENGTH_WIDTH` dependency execute; type 0x10 (length present) and type 0x0A
  (length absent/shared) are wire-verified.

`R-SERVICE-LEVEL-AA-PARAMETER-LAYOUT` and
`R-SERVICE-LEVEL-AA-CONTAINER-LAYOUT` remain Partial because the unknown
one-of fallback member is still unselectable. Other
`shares_discriminator_octet` shapes without a preceding LENGTH_WIDTH NONE rule
(for example the CIoT small data container) remain outside this mechanism.

Rule totals: **SUPPORTED 434 / PARTIAL 386 / UNSUPPORTED 10 /
SCHEMA_INCOMPLETE 3**. The static conditional-block model is unchanged at
**25/35** complete layouts and **53/64** child sequences; formal
public-wire-tested conditional blocks remain **16/64** and formal message types
with public wire evidence remain **22/58**.

The temporary v0.4 corpus harness rerun is unchanged at 48 MATCH / 304 DECODE /
56 ENCODE / 0 DIFF for 408 records and 22/230/47/0 for 299 unique inputs. The
available samples do not carry a type 0x0A Service-level-AA pending indication.

## 5. Independent review

`reviewer-round6` reviewed `1848ab6` and returned **GO**, confirming both
promotions and the 434/386/10/3 totals. Its MEDIUM finding was a generic
fail-closed gap: an unsupported sharing shape could fall through to raw
length-width resolution and be interpreted as an unknown type with an explicit
length. Follow-up commit `9f60494` adds the guard and tests. The reviewer
verified `9f60494` with **GO** and no new HIGH/MEDIUM, including a synthetic
wire-type-source probe (affected wires now return `UNSUPPORTED_RULE`), the
official guard tests and the corpus result.

Non-blocking LOW observations: the guard only recognizes the adjacent sharing
oneof shape and conservatively rejects all occurrences in such a layout when
its shape is unusable; non-zero spare low-nibble bits are normalized on
re-encode (0xA2 to 0xA0) consistently with spare-bit handling but are not
covered by the new tests; bare 0x0A rejection uses `UNSUPPORTED_RULE` for what
is semantically a malformed wire. The ServiceLevel-AA parameter/container
layouts remain Partial for the unknown fallback member.

## 6. Remaining risks

- Shared-discriminator support is deliberately limited to the type 1
  LENGTH_WIDTH NONE + adjacent oneof shape with a current-message sibling
  discriminator and declared `value_bits`. Other sharing shapes fail closed and
  the CIoT small data container remains Partial.
- The unknown/untyped oneof fallback in ServiceLevel-AA, QoS flow and N3QAI
  parameters still requires a contract decision; the new type 0x0A path does
  not make those layouts complete.
- No new public message type is added; the new evidence is a formal type 0x0A
  branch of ServiceLevelAuthenticationCommand plus the existing OxiRush type
  0x10 vectors.

## 7. Verification

Local validation with `GOWORK=off`:

- `go build ./...` — PASS.
- `go vet ./...` — PASS.
- `go test -count=1 ./...` without the formal descriptor — PASS.
- `go test -count=1 ./...` with the pinned formal descriptor — PASS.
- `go test -count=1 -race ./...` without the formal descriptor — PASS.
- `go test -count=1 -race ./...` with the pinned formal descriptor — PASS.
- Corpus rerun: 48/304/56/0 records, 22/230/47/0 unique.

GitHub Actions for final HEAD `9f60494`:
[run 51172842500](https://github.com/odango-chan/nas-codec/actions/runs/51172842500).
The Round 6 feature run
[51169733461](https://github.com/odango-chan/nas-codec/actions/runs/51169733461)
passed on `1848ab6`.
