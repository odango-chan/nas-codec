# Phase 2-D.3 overnight progress

## Identity

- Repository: `odango-chan/nas-codec`
- Base: PR #11 head `034b5deb6a8263b6fd5fcf183771c6faf89a39e2`
  (PR #11 is unmerged; this work is stacked on it)
- Branch: `feat/phase2d3-generic-codec-overnight-20261222`
- Worktree:
  `C:\Users\z00587616\Documents\ConnectionAgent\_phase2d3-20261222\nas-codec`
- Cumulative Draft PR: <https://github.com/odango-chan/nas-codec/pull/12>,
  based on PR #11's branch until PR #11 is merged
- Formal schema: `odango-chan/ca-schemas` commit
  `707d8132b5e28478589402410ceaae26f230e263`, schema `2.2.0`, registry v5
- Formal DescriptorSet SHA-256:
  `0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6`
- Local formal descriptor:
  `C:\Users\z00587616\Documents\ConnectionAgent\_phase2d2b-20261222\descriptor\nas_schema.descriptor.pb`
  (size 1,241,029 bytes)

## Current checkpoint

- Latest scope: **Round 6 — type 1 shared discriminator octet**. Implementation
  HEAD `9f60494`; CI run `51172842500` succeeded.
- Rule totals: `SUPPORTED 434 / PARTIAL 386 / UNSUPPORTED 10 /
  SCHEMA_INCOMPLETE 3`.
- Capability model: **25/35** complete conditional-block layouts, **53/64**
  block child sequences, **16/64** formal public-wire-tested conditional blocks
  and **22/58** formal message types with public wire evidence (19 real-vector
  plus 3 formal-only).
- The cumulative Draft PR #12 is up to date; it remains Draft and has not been
  merged, tagged or published.
- Next work is listed in the Round 6 section below and in section 8 of
  `docs/phase2d3-overnight-report.md`.

### Completed

- Phase 2-D.3-A generic message/repeated layout FIELD interpreter
  (`layout_nested.go`, integrated in `encode.go`/`decode.go`):
  - singular message FIELD from its child element layout, contract-fixed value
    size, or declared length source;
  - repeated message FIELD from the element layout or fixed child structure;
  - repeated scalar FIELD using the declared per-element width or bit
    coordinates;
  - self-delimiting child layouts, parent/ancestor scope isolation, per
    repeated-instance child scope, zero-length count-delimited elements,
    no-progress rejection, element-count safety cap and layout-depth guard;
  - open-ended child layouts accepted only as the terminal value; non-terminal
    open-ended children fail with `UNSUPPORTED_RULE`;
  - recursive `LENGTH_FIELD` -> message value framing and named-field length
    rules that measure a message value.
- Phase 2-D.3-B octet-aligned bytes layout FIELD interpreter
  (`layout_bytes.go`, integrated in `encode.go`/`decode.go`):
  - exact absolute (`bit_octet` + `bit_width`) and sequential (`bit_width` only)
    fixed-width slices;
  - no truncation, zero-padding or extension; surrounding bits/bytes preserved;
  - non-octet-aligned start/width fails closed with `UNSUPPORTED_RULE`.
- Synthetic fixtures, regenerated descriptors and CI entries:
  - `testdata/schema/phase2d3a.proto` / `phase2d3a.descriptor.pb` /
    `scripts/gen-phase2d3a-fixture.sh` / `phase2d3a_test.go`;
  - `testdata/schema/phase2d3b.proto` / `phase2d3b.descriptor.pb` /
    `scripts/gen-phase2d3b-fixture.sh` / `phase2d3b_test.go`.
- Formal tests:
  - `phase2d3a_real_test.go`: `TestPhase2D3AFormalMessageFieldLayouts`,
    `TestPhase2D3AFormalPayloadContainerEventNotification`;
  - `phase2d3b_real_test.go`: `TestPhase2D3BFormalBytesLayouts`.
- `phase2d2b_inventory_test.go` capability model updated to 36/64 conditional
  blocks and 7/35 complete layouts.
- `docs/rule-coverage-matrix.md` and stage reports updated:
  - `SUPPORTED 391 / PARTIAL 421 / UNSUPPORTED 18 / SCHEMA_INCOMPLETE 3`;
  - promoted: `R-5GMM-PAYLOAD-CONTAINER-EVENT-LAYOUT`,
    `R-5GMM-PAYLOAD-CONTAINER-EVENT-INDICATOR-LAYOUT`,
    `R-5GMM-PAYLOAD-CONTAINER-EVENT-INDICATOR-LENGTH`,
    `R-5GMM-PAYLOAD-CONTAINER-EVENT-COUNT`.
- Phase 2-D.3-C following-octets/named/constant length derivation and count
  consistency (`length_layout.go`, `length_decode.go`, updated
  `encode.go`/`decode.go`/`layout_nested.go`):
  - following-octets length spans multiple following fields, conditional blocks
    and nested message content, with placeholder/backfill on Encode and an
    exact declared element end on Decode;
  - named-field measures cover bytes, message, repeated-list and scalar octet
    spans; length-derived scalar FIELD values, dynamic length width and
    `includes_length_field_itself` are handled;
  - discriminator-selected constant lengths are enforced;
  - terminal one-of variants can use a following/constant element boundary;
  - count fields are validated after the element is decoded, including
    cross-message list fields resolved through the live scope stack;
  - review fixes: boundary-aware may-consume analysis, bare conditional
    message/fixed-bytes FIELD fail-closed behavior, octet-aligned repeated bytes
    elements, 64-bit repeated scalar width handling, declared value-octet
    validation for fixed bytes, and explicit depth-guard tests.
- Synthetic fixture `phase2d3c.proto` / `.descriptor.pb` /
  `scripts/gen-phase2d3c-fixture.sh` / `phase2d3c_test.go` covers multi-field
  following lengths, conditional length blocks, nested outer/inner lengths,
  named lengths for bytes/repeated lists/scalar spans, constant/discriminator
  measures, length-derived scalar fields, cross-message counts, bare
  conditional FIELD fail-closed cases, repeated bytes alignment and 64-bit
  repeated scalars.
- Formal D.3-C tests: `TestPhase2D3CFormalPayloadContainerMultiplePayloads`
  (public contract wire path), `TestPhase2D3CFormalSnssaiTimeValidityWindow`
  and `TestPhase2D3CFormalExtCagAdditionalInfo` (direct layout execution).
- `phase2d2b_inventory_test.go` capability model reported 49/64
  conditional-block child sequences and 22/35 complete layouts at the end of
  D.3-C; after the D.4/D.5 review corrections it reports 47/64 and 22/35.
- Coverage counts after Phase 2-D.3-C:
  `SUPPORTED 399 / PARTIAL 413 / UNSUPPORTED 18 / SCHEMA_INCOMPLETE 3`.
  Promoted with public wire evidence:
  `R-5GMM-PAYLOAD-CONTAINER-LAYOUT`,
  `R-5GMM-PAYLOAD-CONTAINER-MULTIPLE-LAYOUT`,
  `R-5GMM-PAYLOAD-CONTAINER-ENTRY-LAYOUT`,
  `R-5GMM-PAYLOAD-CONTAINER-OPTIONAL-IE-LAYOUT`,
  `R-5GMM-PAYLOAD-CONTAINER-ENTRY-COUNT`,
  `R-5GMM-PAYLOAD-CONTAINER-OPTIONAL-IE-COUNT`,
  `R-5GMM-PAYLOAD-CONTAINER-ENTRY-LENGTH`,
  `R-5GMM-PAYLOAD-CONTAINER-OPTIONAL-IE-LENGTH`.
- Phase 2-D.4 generic terminal-block Decode ordering
  (`condition.go`/`decode.go`):
  - if a terminal conditional block's rule reads fields inside the block, Decode
    speculatively reads the block body bounded by the element end, then
    re-evaluates the rule and fails closed if it is still false;
  - blocks with no remaining octets are skipped and field-level condition
    validation still enforces required presence;
  - non-terminal self-referential blocks keep the existing fail-closed order;
  - formal IPHC both branches now Decode and re-Encode; the former true-branch
    `TRAILING_OCTETS` blocker is removed.
- Coverage after Phase 2-D.4:
  `SUPPORTED 400 / PARTIAL 412 / UNSUPPORTED 18 / SCHEMA_INCOMPLETE 3`;
  promoted `R-IPHC-CONFIGURATION-LAYOUT`.
- Phase 2-D.4 report: `docs/phase2d3d-iphc-self-reference.md`.
- Phase 2-D.3-C independent review follow-up (commit `960a686`):
  - fixed the zero-valued implicit scalar count-delimiter bug and added the
    zero-optional-IE public wire regression;
  - added the missing fixed-bytes Decode value-octet validation;
  - made `includes_length_field_itself` symmetric for named measures and added
    the inclusive-length fixture/test;
  - made cross-message count validation reject invalid list references even
    when the target message instance is absent; the "not yet decoded" ordering
    residual is documented.
- Phase 2-D.5 generic one-of and discriminator-octet implementation
  (`layout_oneof.go`, `encode.go`, `decode.go`):
  - member selection by discriminator octet, sibling discriminator, condition
    rule or delegated fallback; ambiguous/no-match cases fail closed;
  - message, bytes and scalar bit-coordinate member representation support;
  - terminal one-of variants can use the element value limit without an inner
    length; non-terminal open-ended members still require a named length;
  - `DISCRIMINATOR_OCTET` encode/decode, including fail-closed handling of an
    unconsumed discriminator;
  - `FIELD_VALUE` conditions now read proto3 implicit-presence scalar defaults,
    including zero;
  - layout bytes fields check delegated-rule executability.
- D.5 formal tests added in `phase2d3e_real_test.go`:
  - `TestPhase2D3EFormalPacketFilterComponentDiscriminatorOctet`;
  - `TestPhase2D3EFormalSorContainerConditionalOneofs`;
  - `TestPhase2D3EFormalSuciImsiBytesOneof`;
  - `TestPhase2D3EFormalTaiListPartialOneof`;
  - `TestPhase2D3EFormalZeroValuedSiblingDiscriminator`;
  - `TestPhase2D3EFormalAncestorDiscriminatorSource`.
- D.5 capability model after review corrections: 47/64 conditional-block child
  sequences and 22/35 complete layouts. The earlier 51/64 and 23/35 claims were
  withdrawn after making block capability tail-aware and adding one-of
  consumption to the may-consume analysis; `R-5GMM-CIPHERING-DATA-SET-LAYOUT`
  is not counted as completely encodable.
- D.4/D.5 independent review completed (range `0903457..1d360a1`); findings
  addressed:
  - fixed the HIGH zero-valued sibling-discriminator encode/decode asymmetry
    (implicit-presence scalar zero is now readable as a discriminator source);
  - made discriminator source-kind/source-message handling explicit:
    sibling/embedded sources use the sibling field, ancestor sources resolve
    through the live scope stack, wire-type sources require a written
    discriminator octet, unknown kinds fail closed;
  - corrected the block capability model for enclosing tail context and one-of
    consumption;
  - restored fallback ambiguity checking on Encode, honored one-of
    `ElementLayoutRuleID`, and added Encode `LengthFromField` validation.
- D.4/D.5 review-fix commit: `1c43649d41a651bcfa161e6aabe7f4172b261bca`.
- Coverage after Phase 2-D.5 remains
  `SUPPORTED 400 / PARTIAL 412 / UNSUPPORTED 18 / SCHEMA_INCOMPLETE 3`;
  no D.5 rule was promoted because the new capabilities lack a public NAS wire
  path (they have direct formal layout verification).
- Phase 2-D.5 report: `docs/phase2d3e-oneof-discriminator.md`.
- Real NAS corpus check (available archive `NAS_Corpus_v0.4.zip`, older than the
  named later archives in the task notes; those later archives were not found
  in the workspace or Downloads locations searched):
  - historical `latest.csv` result: 408 records, 106 MATCH / 250 DECODE /
    51 ENCODE / 1 DIFF (299 unique: 64 / 210 / 24 / 1);
  - current pinned descriptor with empty caller context: 408 records,
    46 MATCH / 312 DECODE / 50 ENCODE / 0 DIFF (299 unique: 20 / 237 / 42 / 0);
  - the drop is dominated by newer schema caller-context conditions: 38 old
    matches now fail Decode `MISSING_CONTEXT`, 21 fail Encode
    `MISSING_CONTEXT`, and 1 fails Decode `MISSING_MANDATORY`
    (`PduSessionEstablishmentReject`, required `back_off_timer_value`). No old
    non-match became a match. `MISSING_CONTEXT` decode errors rose from 82 to
    176 while `UNSUPPORTED_RULE` decode errors fell from 71 to 7.
  - The temporary corpus harness was not committed; the methodology and detail
    are recorded in `docs/phase2d3-overnight-report.md`.
- Final report: `docs/phase2d3-overnight-report.md`; implementation HEAD
  `1c43649d41a651bcfa161e6aabe7f4172b261bca`; CI run `51111375978` succeeded.

## Round 2 — sequential derived count fields

- Feature commit `57ef7cc03695f4dbd38637f26019cf5a70789941`; review-fix and
  implementation HEAD `ca76a5505b19615813ea30e272adf5d805b019e7`; CI run
  `51121195273` succeeded.
- Added generic sequential count-derived scalar FIELD support (no `bit_octet`,
  whole-octet width 1..8, octet-aligned MSB). Encode derives the count from the
  repeated list and validates count bounds, scalar range, width capacity and
  that the count rule names this step's field; Decode reads the sequential
  value and validates it after the element.
- Public wire: `PduSessionModificationRequest` non-3GPP device IPv4
  `2e0101c97c000f010d02aabb03c00002010101020304`; Decode and re-Encode verified.
- Capability model: **23/35** complete conditional-block layouts and **51/64**
  child sequences. The new complete layout is
  `R-IPV4-CONNECTION-INFORMATION-LAYOUT`; the IPv4 port-range block and the
  IPv4v6/IPv6 port-range blocks are newly capable. The earlier D.5 overclaims
  for the IPv4v6/IPv6 address-or-prefix and CIPHERING containers remain
  withdrawn.
- Independent review `reviewer-d3c-round2`: no HIGH/MEDIUM; five LOW items
  (width capacity, count-rule field identity, conditional presence of a derived
  field, public undercount failure, conservative ancestor-source inventory)
  were fixed or documented. It confirmed the five promotions.
- Promoted rules: `R-COUNT-NON-3GPP-IPV4-PORT-RANGES`,
  `R-IPV4-CONNECTION-INFORMATION-LAYOUT`, `R-LENGTH-NON-3GPP-DEVICE`,
  `R-LENGTH-NON-3GPP-DEVICE-ID` and
  `R-NON-3GPP-DEVICE-PORT-RANGE-ELEMENT`. Rule totals:
  `SUPPORTED 405 / PARTIAL 407 / UNSUPPORTED 18 / SCHEMA_INCOMPLETE 3`.
- Round-2 report: `docs/phase2d3c-round2-sequential-counts.md`.
- Documentation commit: `430bf03fa76f5d9726eeb09f8689e3abaa6b9f64`; docs CI
  run `51123327103` succeeded.

## Round 3 — fixed value-plan boundaries and IPv6/IPv4v6 connection paths

- Feature commit `6da9c871e31f407baf3c2ac9e76b59153e255d2a`; review-fix and
  implementation HEAD `3c238fcc5b9fdd69f57f5ee32d1d38788ad5f55f`; CI run
  `51133499441` succeeded.
- Added generic fixed-value-plan inference for nested value-plan messages whose
  fields are all explicit wire fields with fixed bit coordinates. The inference
  excludes layouts, metadata fixed sizes, IE/NAS messages, oneofs, conditions,
  counts, lengths, presence, variable fields and fixed regions that begin at
  or beyond the field extent. `fixedMessageValueOctets` and `deriveValueOctets`
  use the inferred size, so `Ipv6AddressAndPrefix` is 17 octets even with a zero
  prefix length.
- Direct layouts cover IPv6 and IPv4v6 connection layouts across address/prefix,
  prefix length 0/64, zero/one/two port ranges and absent IPv4/IPv6 forms.
- Public `PduSessionModificationRequest` wires cover IPv6 address+port, IPv6
  prefix length 0, IPv4v6 address and prefix with both port ranges, Ethernet
  with/without VLAN tag, and a two-device Ethernet `Non3gppDeviceInformation`.
  The Round 2 IPv4 public path completes all non-3GPP branches and the repeated
  device list.
- Capability model: **25/35** complete conditional-block layouts and **53/64**
  child sequences; the newly complete layouts are the IPv4v6/IPv6 connection
  layouts and the new capable blocks are their `ipv6-address-or-prefix`
  blocks. Formal public-wire-tested conditional blocks: **15/64**.
- Independent review `reviewer-round3`: GO, no HIGH; confirmed the 25/35 and
  53/64 counts, 32 qualifying fixed value-plan messages and all eight
  promotions. It raised one latent MEDIUM (fixed regions beyond the field
  extent) and LOW items (synthetic fail-closed child strength, missing IPv6
  port-range block in the wire-tested list, extra boundary cases); all were
  handled in commit `3c238fc`. The synthetic child fixture now carries a
  variable bytes field, and the IPv6 zero-range and IPv4v6 absent-IPv4/
  absent-IPv6/two-range cases were added.
- Promoted rules: `R-IPV6-CONNECTION-INFORMATION-LAYOUT`,
  `R-IPV4V6-CONNECTION-INFORMATION-LAYOUT`,
  `R-ETHERNET-CONNECTION-INFORMATION-LAYOUT`,
  `R-COUNT-NON-3GPP-IPV6-PORT-RANGES`,
  `R-COUNT-NON-3GPP-IPV4V6-IPV4-PORT-RANGES`,
  `R-COUNT-NON-3GPP-IPV4V6-IPV6-PORT-RANGES`,
  `R-NON-3GPP-DEVICE-LAYOUT` and
  `R-NON-3GPP-DEVICE-INFORMATION-LAYOUT`. Rule totals:
  `SUPPORTED 413 / PARTIAL 399 / UNSUPPORTED 18 / SCHEMA_INCOMPLETE 3`.
- Round-3 report: `docs/phase2d3-round3-fixed-value-plan.md`.

## Round 4 — value structures, derived lengths and the Remote UE report path

- Feature commits `dff834d7cabb3d837650275d7618ae9a46a56557` (Round 4A) and
  `e9eb5017d733a9a5c9b2d6a376373b23a8b20c66` (Round 4B); review-fix and
  implementation HEAD `0ed9bc8591883f2de7a1ac83cd71f19e990c2785`; CI run
  `51150938862` succeeded.
- Value-plan messages now execute real one-of groups (message/bytes/scalar
  members), non-repeated message fields, terminal unframed UTF-8 strings and
  bytes, condition-aware decoding and message-value octet validation.
  Conditional one-of member FIELD steps execute in element layouts.
- Value-plan following/constant length-derived scalars execute on explicit
  octet-aligned bit coordinates of at most eight octets. The length field is
  mandatory on decode; empty/truncated values fail. A bytes-cursor advance and
  a named-length-bounded nested-layout encode relaxation complete the Remote UE
  chain. Named/width/non-octet value-plan lengths remain fail-closed.
- Public evidence: OxiRush real samples for `ServiceLevelAuthenticationCommand`
  (`2e0101d80003100131`) and `ServiceLevelAuthenticationComplete`
  (`2e0101d90003100131`, `nas-5gs.tsv:92/93`); formal `RemoteUeReport` wires for
  NAI/HPLMN-absent
  (`2e0101da760010010e0103616263090a00000101020304`) and PRUK/HPLMN-present
  (`2e0101da760018011609080102030405060708090a00000101020304010203`). The
  existing `free5gc-registration-request-range` reject vector changes from
  `VALUE_RANGE` to `TRAILING_OCTETS` and remains rejected.
- Capability/counts: static model remains **25/35** complete layouts and
  **53/64** child sequences; public-wire-tested conditional blocks **16/64**;
  formal message types with public evidence **22/58** (19 real-vector + 3
  formal-only). Corpus: 408 records produce 48 MATCH / 304 DECODE / 56 ENCODE /
  0 DIFF; unique 22 / 230 / 47 / 0. The two OxiRush samples are the new matches;
  no previously matching sample was lost.
- Independent reviews: `reviewer-round4a` reviewed `dff834d` (GO; one MEDIUM
  condition-false bit-field coverage plus LOWs; 21/58 at that commit);
  `reviewer-round4b` reviewed `e9eb501` (GO; one MEDIUM missing length-field
  validation plus LOWs; confirmed 22/58 and recommended 11 promotions).
  Commit `0ed9bc8` closes both MEDIUMs, hardens the mixed encoding-order guard
  and adds the PRUK/HPLMN public case. `reviewer-round4fix` returned GO on
  `0ed9bc8` with no HIGH or MEDIUM findings, confirmed 22/58 and the corpus
  results, and approved the 11 promotions with the Remote UE branch-coverage
  caveat. Remaining LOW items (conditional scalar-bit one-of members,
  no-bit-coordinate conditional fall-through, value-plan named/width/non-octet
  lengths) are documented in the Round 4 report.
- Promoted rules (11): `R-REMOTE-UE-CONTEXT-LIST-LAYOUT`,
  `R-REMOTE-UE-CONTEXT-LAYOUT`, `R-REMOTE-UE-ID-LAYOUT`,
  `R-REMOTE-UE-PROTOCOL-AND-ADDRESS-INFORMATION-LAYOUT`,
  `R-COUNT-REMOTE-UE-CONTEXTS`, `R-LENGTH-REMOTE-UE-CONTEXT`,
  `R-LENGTH-REMOTE-UE-ID`, `R-LENGTH-MBS-TAI-LIST`,
  `R-LENGTH-NR-CGI-LIST-CONTENTS`, `R-LENGTH-ECS-FQDN` and
  `R-LENGTH-ECS-SUPPORTED-PLMN-INFORMATION`. Rule totals:
  `SUPPORTED 424 / PARTIAL 388 / UNSUPPORTED 18 / SCHEMA_INCOMPLETE 3`.
- Round-4 report: `docs/phase2d3-round4-value-structure.md`.

## Round 5 — legacy alternate IEI acceptance

- Feature commit
  `1b6ab28eb549080bcfeb8dd487f3ee4745f2565d`; review-fix commit
  `3b5a54dc33249ccf4cff00207cf43b5c13e41fd7` (CI run `51163774000`); follow-up
  implementation HEAD `90fcce9cbeb6ca6f22d3d379d27ae2ef8a86cbf7` (CI run
  `51165947617`).
- Added generic `ALTERNATE_IEI` execution. Decode validates the resolved rule's
  message type code/name, primary IEI, alternate IEI and width, then decodes
  the occurrence through the primary field's framing, conditional presence,
  value bounds and duplicate identity. Primary+alternate for a non-repeatable
  field fails `DUPLICATE_IE`; unknown/out-of-message codepoints remain
  `UNKNOWN_IEI`. Encode is canonical and emits primary codepoints only.
- Load-time validation rejects primary/alternate and alternate/alternate IEI
  collisions and mismatched alternate-rule payloads. `supportedRuleKinds` now
  includes `ALTERNATE_IEI`; no message-name/rule-ID special cases were added.
- Tests cover the synthetic fixture and all eight rules in
  `PduSessionModificationRequest`, `PduSessionModificationCommand`,
  `RegistrationReject`, `ServiceReject` and
  `DeregistrationRequestUeTerminated`, plus duplicate, malformed, out-of-
  message, load-collision and rule-metadata-mismatch cases. The legacy wires
  are schema-derived variants of public/formal message bases; no external
  vector carries the alternate codepoints.
- Rule totals: `SUPPORTED 432 / PARTIAL 388 / UNSUPPORTED 10 /
  SCHEMA_INCOMPLETE 3`. The remaining unsupported rules are the ten
  `PLACEMENT` rules. The model and public counts are unchanged: 25/35 complete
  layouts, 53/64 child sequences, 16/64 public-wire-tested blocks and 22/58
  messages. Corpus: 48 MATCH / 304 DECODE / 56 ENCODE / 0 DIFF; unique
  22/230/47/0.
- Independent review `reviewer-round5` reviewed `1b6ab28`; see the review
  section below. It returned GO on the code commit with no HIGH/MEDIUM code
  findings, raised a HIGH process finding about preemptive draft docs
  (corrected), and noted LOW test/TAI-header/4-bit-alternate items. The
  review-fix commit `3b5a54d` adds the non-optional alternate metadata load
  check and additional negative tests. Follow-up commit `90fcce9` rejects
  alternate metadata on nested non-NAS fields and adds the decoder-only test.
- Round-5 report: `docs/phase2d3-round5-alternate-iei.md`.

### Round 5 review

`reviewer-round5` returned **GO** on the `1b6ab28` code commit with no HIGH or
MEDIUM code findings, confirmed the eight-rule scoping/canonicalization and the
promotion counts, and raised a HIGH process finding because the then-uncommitted
draft docs claimed a GO before the verdict (corrected before commit). Its LOW
items were test coverage/labels, the one-element TAI-list header code (code 0 is
the schema-consistent one-element value), and residual 4-bit/8-bit alternate
ambiguity. Review-fix commit `3b5a54d` adds non-optional alternate metadata
rejection and the negative tests; CI for `3b5a54d` passed. `reviewer-round5fix`
returned GO on `3b5a54d` with no HIGH/MEDIUM code findings; its LOW findings
about nested-field alternate metadata and the decoder-only test are addressed by
follow-up commit `90fcce9`.

## Round 6 — type 1 shared discriminator octet

- Feature commit
  `1848ab698527744b325454bf9948f3be35d69144`; review-fix and implementation
  HEAD `9f604946c83102f618268ff773fe9159e635552a`; CI run `51172842500`
  succeeded.
- A layout length field whose LENGTH_WIDTH rule selects `NONE` can hand the
  discriminator octet to an immediately following oneof step declaring
  `shares_discriminator_octet`. The length field is skipped; the discriminator
  octet carries the type 1 IEI in its high bits and the selected member's
  declared `value_bits` value in its low bits. Decode normalizes the type field
  for the length-width rule and oneof selection; Encode merges the selected
  member value into the discriminator octet. No separate value bytes are
  emitted.
- Supported shapes require a sibling discriminator in the current message, a
  message-typed type 1 member declaring `value_bits`, and an immediately
  following sharing oneof. Unsupported shapes fail closed, including a
  length-width rule that may select NONE when the sharing metadata is unusable.
- Tests cover `ServiceLevelAuthenticationCommand` type 0x0A true/false pending
  indications, multiple type 1 parameters mixed with type 0x10, malformed bare
  0x0A rejection, length-field presence rejection, and a cleared `value_bits`
  unsupported shape. Promoted rules:
  `R-SERVICE-LEVEL-AA-PARAMETER-LENGTH-WIDTH` and
  `R-LENGTH-SERVICE-LEVEL-AA-PARAMETER`. The ServiceLevel-AA parameter/container
  layouts remain Partial because the unknown fallback member is still
  unselectable.
- Rule totals: `SUPPORTED 434 / PARTIAL 386 / UNSUPPORTED 10 /
  SCHEMA_INCOMPLETE 3`. Static/public counts unchanged: 25/35, 53/64, 16/64,
  22/58. Corpus unchanged: 48/304/56/0; unique 22/230/47/0.
- Round-6 report: `docs/phase2d3-round6-shared-discriminator-octet.md`.

### Round 6 review

`reviewer-round6` returned **GO** on `1848ab6` and `9f60494`, with no HIGH or
MEDIUM code findings after the fix, and confirmed both rule promotions and the
434/386/10/3 totals. Its initial MEDIUM (an unsupported sharing shape could
fall through to raw length-width resolution and be read as an unknown parameter
type) was closed by `9f60494`; the reviewer re-ran a wire-type-source probe and
confirmed all affected wires now return `UNSUPPORTED_RULE`. The official
`value_bits`-cleared and length-presence tests pass. Non-blocking LOW
observations: the guard is conservative and only recognizes the adjacent
sharing oneof shape; non-zero spare low-nibble bits are normalized on re-encode
(0xA2 to 0xA0); and bare 0x0A rejection uses `UNSUPPORTED_RULE` for a malformed
wire. CI for `9f60494` is run `51172842500`.

### Tests executed

Latest full run (including Round 6), `GOWORK=off`:

- `go build ./...` - PASS
- `go vet ./...` - PASS
- `go test -count=1 ./...` (no formal descriptor) - PASS
- `go test -count=1 ./...` (with formal descriptor) - PASS
- `go test -count=1 -race ./...` (no formal descriptor) - PASS
- `go test -count=1 -race ./...` (with formal descriptor) - PASS

### Unresolved / next

1. Continue with the next high-yield formal feature; the Draft PR #12 body is
   up to date with the Round 6 results and report links.
2. The remaining high-impact formal gaps are contract/schema-gated: the
   unknown/untyped one-of fallback (ServiceLevel-AA/QoS/N3QAI), the TAI-list
   `number_of_elements` relation and CAG trailing-octet tolerance have no
   machine-readable metadata. Engine-only work left includes `PLACEMENT`
   (10 rules, no complete layout yet), other `shares_discriminator_octet`
   shapes (for example the CIoT small data container), and the
   65,536-element cap, non-terminal unframed bytes and cross-message count
   ordering residuals. Broadening real public vectors for ServiceLevel-AA,
   Remote UE variants and other messages also remains.

## Recovery

```powershell
Set-Location C:\Users\z00587616\Documents\ConnectionAgent\_phase2d3-20261222\nas-codec
git status --short
git log --oneline -5
$env:GOWORK = "off"
$env:NAS_CODEC_FULL_DESCRIPTOR = "C:\Users\z00587616\Documents\ConnectionAgent\_phase2d2b-20261222\descriptor\nas_schema.descriptor.pb"
$env:CA_NAS_DESCRIPTOR = $env:NAS_CODEC_FULL_DESCRIPTOR
go test -count=1 ./...
```
