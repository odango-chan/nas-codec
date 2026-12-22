# Phase 2-D.3 Overnight Report

## 1. Identity and state

- Repository: `odango-chan/nas-codec`
- Stacked base: PR #11 head `034b5deb6a8263b6fd5fcf183771c6faf89a39e2`
  (PR #11 is unmerged; this work is stacked on its branch)
- Branch: `feat/phase2d3-generic-codec-overnight-20261222`
- Cumulative Draft PR: <https://github.com/odango-chan/nas-codec/pull/12>,
  based on `feat/phase2d2b-conditional-block-encode-20261222`
- Implementation HEAD (code and CI): `1c43649d41a651bcfa161e6aabe7f4172b261bca`
- CI for that HEAD: [run 51111375978](https://github.com/odango-chan/nas-codec/actions/runs/51111375978)
  — success (Go test job).
- Formal schema: `odango-chan/ca-schemas` commit
  `707d8132b5e28478589402410ceaae26f230e263`, schema `2.2.0`, registry v5
- Formal DescriptorSet SHA-256:
  `0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6`
  (1,241,029 bytes)
- PR state: Draft, open. It has not been merged, tagged or published.

The later documentation commits that add this report and update the PR body are
not part of the implementation HEAD above; the implementation SHA is the code
that was included in the passing CI run.

## 2. Commits

| Commit | Purpose |
|---|---|
| `3220242` | Phase 2-D.3-A message / repeated layout FIELD |
| `9970e56` | Phase 2-D.3-B octet-aligned bytes layout FIELD |
| `f861dc8` | D.3-A/B reports, progress and coverage matrix |
| `9e02772` | Phase 2-D.3-C length / count derivation |
| `0903457` | D.3-C report, progress and coverage matrix |
| `cfc0f36` | Phase 2-D.4 self-referential conditional Decode ordering |
| `cb6c00f` | D.4 report, progress and coverage matrix |
| `960a686` | D.3-C independent-review fixes |
| `7c16b13` | Phase 2-D.5 generic one-of members and discriminator octets |
| `1d360a1` | D.5 report, progress and coverage matrix |
| `1c43649` | D.4/D.5 review fixes: zero-valued discriminator source, source-kind handling, capability corrections and one-of symmetry |

Documentation commits after the implementation HEAD record this report and the
updated capability counts.

Diff against the PR #11 head at the implementation HEAD: 38 files changed,
9,661 insertions, 592 deletions (production code, tests, synthetic fixtures and
the pre-report documentation).

## 3. Implementation summary

### 3.1 Phase 2-D.3-A — message / repeated layout FIELD

- Singular message layout FIELD steps, repeated message FIELD steps and repeated
  scalar FIELD steps execute through the descriptor-driven layout interpreter.
- Child boundaries come from a declared length source, a fixed value size or the
  child's self-delimiting layout. Open-ended children are accepted only as
  terminal values; non-terminal open-ended children fail closed.
- Conditions keep the live message scope chain; repeated instances get isolated
  scopes. Zero-length elements are allowed only with a count; no-progress loops
  fail. Decoded repeated counts are capped at 65,536 and layout depth at 128.
- Synthetic `phase2d3a.proto` fixture and formal tests were added.

### 3.2 Phase 2-D.3-B — octet-aligned bytes layout FIELD

- Fixed-width bytes slices at absolute or sequential bit coordinates.
- Exact declared width: no truncation, zero padding or extension.
- Non-octet-aligned starts/widths fail with `UNSUPPORTED_RULE`.
- Synthetic `phase2d3b.proto` fixture and formal tests were added.

### 3.3 Phase 2-D.3-C — following/named/constant lengths and counts

- A following-octets length now covers all following fields, conditional blocks
  and nested message content. Encode reserves and backfills; Decode enforces the
  declared element end.
- Named measures cover bytes, message, repeated-list and scalar octet spans.
  Constant measures may be discriminator-selected. Length-derived scalar FIELD
  values, dynamic LENGTH_WIDTH and `includes_length_field_itself` are handled.
- Count fields are validated after the element is decoded. Cross-message list
  fields resolve through the live scope stack; ambiguous or invalid references
  fail closed.
- Independent review found a zero-valued implicit scalar count-delimiter bug and
  several latent asymmetries. Commit `960a686` fixed:
  - zero count source values on implicit-presence scalar fields, with a
    zero-optional-IE public wire regression;
  - missing fixed-bytes Decode value-octet validation;
  - named `includes_length_field_itself` symmetry;
  - validation of cross-message list references even when the child instance is
    absent.
- Synthetic `phase2d3c.proto` fixture; public `DlNasTransport`
  multiple-payloads path (including zero optional IEs) is wire-verified.

### 3.4 Phase 2-D.4 — self-referential conditional Decode ordering

- Terminal conditional blocks whose condition reads fields inside the block are
  decoded speculatively within the element limit; the rule is re-evaluated and
  must hold. Otherwise Decode returns `CONDITION_VIOLATION`.
- Non-terminal self-referential blocks keep fail-closed evaluation.
- Both IPHC additional-parameter branches now round-trip through
  `PduSessionModificationCommand`; the former true-branch `TRAILING_OCTETS`
  blocker was removed.

### 3.5 Phase 2-D.5 — one-of members and discriminator octets

- Member selection by preceding `DISCRIMINATOR_OCTET`, a declared discriminator
  source (sibling field, embedded IEI/sibling field, or ancestor message),
  conditional presence, or delegated fallback. Discriminator source kinds and
  source messages are honored; unknown kinds fail closed. Implicit-presence
  scalar source values, including zero, are readable. Ambiguity and no-match
  fail closed.
- Member representations: message (layout, fixed value size or value plan),
  bytes (fixed width or terminal unframed), and scalar bit coordinates.
- Terminal one-of variants use the element value limit without an inner length.
  Non-terminal open-ended members still require a named length or bounded
  member.
- `DISCRIMINATOR_OCTET` executes in both directions; wire-type sources require a
  discriminator octet written by a preceding step; unknown and unconsumed
  discriminators fail closed.
- `FIELD_VALUE` conditions now read implicit-presence proto3 scalar defaults,
  including zero. Presence conditions still use the presence policy.
- Layout bytes fields check delegated-rule executability; known-boundary
  delegated bytes are preserved, unknown/INCOMPLETE boundaries fail closed.

## 4. Coverage and formal capability changes

Final rule counts:

| Status | Count | Notes |
|---|---:|---|
| SUPPORTED | 400 | Baseline PR #11 head: 387 |
| PARTIAL | 412 | Baseline PR #11 head: 425 |
| UNSUPPORTED | 18 | unchanged |
| SCHEMA_INCOMPLETE | 3 | unchanged |
| TOTAL | 833 | |

Static encode-capability model for the 35 conditional-block layouts and 64
conditional blocks:

| Metric | PR #11 head | End of D.3-C | End of D.5 (review-corrected) |
|---|---:|---:|---:|
| Conditional block child sequences encodable | 20/64 | 49/64 | 47/64 |
| Complete conditional-block layouts encodable | 3/35 | 22/35 | 22/35 |

Promoted rules:

- D.3-A/B: `R-5GMM-PAYLOAD-CONTAINER-EVENT-LAYOUT`,
  `R-5GMM-PAYLOAD-CONTAINER-EVENT-INDICATOR-LAYOUT`,
  `R-5GMM-PAYLOAD-CONTAINER-EVENT-INDICATOR-LENGTH`,
  `R-5GMM-PAYLOAD-CONTAINER-EVENT-COUNT`.
- D.3-C: `R-5GMM-PAYLOAD-CONTAINER-LAYOUT`,
  `R-5GMM-PAYLOAD-CONTAINER-MULTIPLE-LAYOUT`,
  `R-5GMM-PAYLOAD-CONTAINER-ENTRY-LAYOUT`,
  `R-5GMM-PAYLOAD-CONTAINER-OPTIONAL-IE-LAYOUT`,
  `R-5GMM-PAYLOAD-CONTAINER-ENTRY-COUNT`,
  `R-5GMM-PAYLOAD-CONTAINER-OPTIONAL-IE-COUNT`,
  `R-5GMM-PAYLOAD-CONTAINER-ENTRY-LENGTH`,
  `R-5GMM-PAYLOAD-CONTAINER-OPTIONAL-IE-LENGTH`.
- D.4: `R-IPHC-CONFIGURATION-LAYOUT`.
- D.5: no promotions; the new capabilities have direct formal layout
  verification but no new public NAS wire path.

The corrected D.5 model withdraws the earlier 51/64 and 23/35 counts and the
CIPHERING/IPv4v6/IPv6 capability claims. Block capability is now evaluated in
the enclosing tail context, and a one-of variant is treated as consuming when
any member can consume remaining octets. The direct TAI-list partial one-of test
still covers a single branch, not the full container.

## 5. Formal verification surface

Public wire evidence added in this work:

- PayloadContainer event notification (D.3-A).
- PayloadContainer multiple payloads, including the zero-optional-IE case
  (D.3-C).
- IPHC both branches via `PduSessionModificationCommand` (D.4).

Direct formal layout evidence added in this work:

- PagingRestriction, SOR location validity, Ethernet connection information and
  MBS security key sets (D.3-A/B context).
- SNSSAI time-validity window and ext-CAG additional information (D.3-C).
- Packet-filter-component discriminator octets (match-all, IPv4 address/mask,
  unknown fail-closed), SOR container conditional one-ofs, SUCI-IMSI
  condition-selected bytes, and TAI-list partial one-of (D.5). Review follow-up
  added the LP-WUSPS zero-valued sibling discriminator and a Non3gppDevice
  ancestor-source discriminator roundtrip.

The formal inventory and per-rule evidence are in
[rule-coverage-matrix.md](rule-coverage-matrix.md).

## 6. Real NAS corpus regression

The named archives from the task notes (`NAS_Corpus_Archive_20261217.zip`,
`NAS_Phase2B_Replay_v0.10.zip`, `NAS_Corpus_v0.9.xlsx` and
`NAS_Replay_v0.9.zip`) were not found in the workspace or Downloads locations
searched on this machine. The available corpus was `NAS_Corpus_v0.4.zip` from
Downloads; its `latest.csv` is the source of the task's 408-record /
299-unique and 106 / 250 / 51 / 1 baseline. A temporary harness (not committed)
decoded each sample's `plain_hex` with empty caller context using the pinned
formal descriptor, re-encoded each successful decode and compared bytes.

Historical v0.4 result (older descriptor / nas-codec revision):

| Slice | Records | MATCH | DECODE | ENCODE | DIFF |
|---|---:|---:|---:|---:|---:|
| All records | 408 | 106 | 250 | 51 | 1 |
| Unique inputs | 299 | 64 | 210 | 24 | 1 |
| Non-CHECK records | 391 | 106 | 233 | 51 | 1 |
| Non-CHECK unique | 283 | 64 | 194 | 24 | 1 |

Current result with the pinned formal descriptor and empty context:

| Slice | Records | MATCH | DECODE | ENCODE | DIFF |
|---|---:|---:|---:|---:|---:|
| All records | 408 | 46 | 312 | 50 | 0 |
| Unique inputs | 299 | 20 | 237 | 42 | 0 |
| Non-CHECK records | 391 | 46 | 295 | 50 | 0 |
| Non-CHECK unique | 283 | 20 | 221 | 42 | 0 |

Interpretation:

- All 46 current matches were already matches. The lost old matches are 38
  Decode `MISSING_CONTEXT`, 21 Encode `MISSING_CONTEXT`, and 1 Decode
  `MISSING_MANDATORY` (`PduSessionEstablishmentReject`, where the current schema
  requires `back_off_timer_value`).
- No old non-match became a match.
- `MISSING_CONTEXT` decode errors rose from 82 to 176, while
  `UNSUPPORTED_RULE` decode errors fell from 71 to 7. The newer schema requires
  caller-supplied context flags that the v0.4 samples do not carry; context is
  intentionally never inferred. The affected samples fail before the new
  one-of/discriminator and wire features can be exercised.
- The v0.4 result is therefore not a byte-for-byte conformance baseline for the
  newer schema. The context-complete replay needs either a corpus that carries
  its caller contexts or a documented context source mapping; neither is
  available in the archive used here.

## 7. Independent review

### D.3-A/B review

The earlier reviewer checked the D.3-A/B work: no message-name/rule-ID special
cases and no `proto.Marshal` NAS encoder. Its findings led to the D.3-C review
remediation items, including the boundary-aware may-consume analysis,
fail-closed bare conditional FIELD behavior, repeated bytes alignment and
64-bit scalar handling.

### D.3-C review

`reviewer-d3c` reviewed `9e02772` and `0903457`. It found a HIGH zero-count defect
(implicit scalar count value 0 rejected by Decode), a missed fixed-bytes Decode
validation, named `includes_length_field_itself` asymmetry, and several
documented latent gaps. The HIGH and implemented MEDIUM items were fixed in
`960a686`. The remaining latent gaps are listed in section 8.

### D.4/D.5 review

`reviewer-d45` independently reviewed `0903457..1d360a1` and ran the baseline
tests with and without the formal descriptor. It found no message-name/rule-ID
special-casing and no defect in the D.4 self-referential fallback or the
`960a686` D.3-C fixes. Findings and fixes:

- **HIGH — zero-valued sibling discriminator.** Encode required proto presence
  for a discriminator source, so an implicit-presence enum/bool value 0 could
  not encode a discriminator-0 member while Decode selected it. The fix uses the
  same implicit-zero readability as `FIELD_VALUE` conditions for both Encode and
  Decode. `TestPhase2D3EFormalZeroValuedSiblingDiscriminator` round-trips both
  LP-WUSPS branches.
- **MEDIUM — discriminator source kinds.** `discriminator_source_kind` and
  `discriminator_source_message` were parsed but ignored. The follow-up honors
  them: sibling, embedded IEI/sibling and unspecified-with-field use the current
  message field; ancestor sources resolve the named message through the live
  scope stack; wire-type sources require a discriminator octet written by a
  preceding step; unknown kinds fail closed.
  `TestPhase2D3EFormalAncestorDiscriminatorSource` exercises an ancestor source
  through a length-delimited `Non3gppDevice` round-trip.
- **MEDIUM — block capability overclaim.** The capability model evaluated block
  child sequences with a standalone tail and could overcount non-terminal
  one-of blocks. It now uses the enclosing tail context, and the may-consume
  analysis handles one-of variants. The corrected counts are 47/64 blocks and
  22/35 layouts; the CIPHERING/IPv4v6/IPv6 capability claims are removed.
- **LOW latent items.** The may-consume analysis now handles one-of variants
  (which removes the CIPHERING container from the complete-layout count); the
  encode fallback path again rejects typed or condition-selected matches;
  one-of variant steps honor `ElementLayoutRuleID`; and Encode validates
  `LengthFromField` on the same terms as Decode.

The reviewer's baseline runs passed both without and with the formal descriptor.
The follow-up code and tests were committed after that review and are included
in the implementation HEAD recorded above.

## 8. Remaining work and residual risks

1. Type 1 `LENGTH_WIDTH` `NONE` / shared discriminator octet semantics
   (Service-level-AA embedded type 1 IE). The engine fails closed at the
   length-width check rather than guessing the shared octet.
2. Layout-level `DELEGATED_PAYLOAD` steps. The formal schema has no instance of
   this step kind; field-level known-boundary delegation is executable.
3. Value-structure messages without an element layout that contain one-ofs,
   non-repeated message fields, string fields or length-derived scalars. These
   block some enclosing public message paths for the new D.5 one-of features.
4. CAG superfluous-trailing-octet tolerance is not implemented; the generic
   following-length check requires an exact end.
5. Cross-message count validation can run before an ancestor list is decoded
   when the count field is in a child decoded first. Tracked as a latent
   ordering gap.
6. No over-limit fixture for the 65,536-element cap has been added.
7. Non-terminal unframed bytes FIELD steps remain encodable but not decodable;
   this is a pre-existing asymmetry and the inventory labels the affected
   layouts as encode-capable, not round-trip verified.
8. The named later corpus archives were unavailable. A context-complete real
   replay remains future work.
9. PR #12 remains Draft and stacked on unmerged PR #11; no merge, tag or publish
   was performed.
10. TAI-list containers with multiple open-ended partial-list elements are not
    counted as completely encodable. The direct TAI-list partial one-of test
    covers a single branch.

## 9. Verification commands

Local, `GOWORK=off`:

- `go build ./...` — PASS
- `go vet ./...` — PASS
- `go test -count=1 ./...` (without formal descriptor) — PASS
- `go test -count=1 ./...` (with pinned formal descriptor) — PASS
- `go test -count=1 -race ./...` (without formal descriptor) — PASS
- `go test -count=1 -race ./...` (with pinned formal descriptor) — PASS

GitHub Actions: [run 51111375978](https://github.com/odango-chan/nas-codec/actions/runs/51111375978)
— success on `1c43649` (fixture regeneration, required formal tests without
skips, full tests and race tests).

Phase reports:

- [Phase 2-D.3-A](phase2d3a-message-repeated-fields.md)
- [Phase 2-D.3-B](phase2d3b-bytes-bit-coordinates.md)
- [Phase 2-D.3-C](phase2d3c-length-count-derivation.md)
- [Phase 2-D.4](phase2d3d-iphc-self-reference.md)
- [Phase 2-D.5](phase2d3e-oneof-discriminator.md)
- [Overnight progress](phase2d3-overnight-progress.md)
