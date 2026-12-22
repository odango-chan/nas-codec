# Phase 2-D.3 Overnight Report

## 1. Identity and state

- Repository: `odango-chan/nas-codec`
- Stacked base: PR #11 head `034b5deb6a8263b6fd5fcf183771c6faf89a39e2`
  (PR #11 is unmerged; this work is stacked on its branch)
- Branch: `feat/phase2d3-generic-codec-overnight-20261222`
- Cumulative Draft PR: <https://github.com/odango-chan/nas-codec/pull/12>,
  based on `feat/phase2d2b-conditional-block-encode-20261222`
- Implementation HEAD (code and CI): `9f604946c83102f618268ff773fe9159e635552a`
- CI for that HEAD: [run 51172842500](https://github.com/odango-chan/nas-codec/actions/runs/51172842500)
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
| `57ef7cc` | Round 2: sequential derived count fields and non-3GPP IPv4 public wire path |
| `ca76a55` | Round 2 review fixes: width capacity, count-rule field identity and negative tests |
| `6da9c87` | Round 3: fixed value-plan message boundaries and IPv6/IPv4v6 connection paths |
| `3c238fc` | Round 3 review fixes: fixed-region guard, stronger synthetic fail-closed child, extra IPv6/IPv4v6 edge coverage |
| `dff834d` | Round 4A: value-plan one-ofs, non-repeated message fields, strings/bytes and conditional element-layout one-of fields |
| `e9eb501` | Round 4B: value-plan following/constant length derivation, cursor advance, named-length-bounded nested layouts and public RemoteUeReport |
| `0ed9bc8` | Round 4 review fixes: condition-false bit coverage, mandatory length-field presence, mixed encoding-order guard and PRUK/HPLMN public RemoteUeReport |
| `1b6ab28` | Round 5: generic legacy alternate-IEI acceptance, canonical Encode and load-time rule/collision checks |
| `3b5a54d` | Round 5 review fixes: non-optional alternate metadata rejection and additional alternate-IEI negative tests |
| `90fcce9` | Round 5 follow-up fix: reject alternate_iei on nested non-NAS fields and add the decoder-only case |
| `1848ab6` | Round 6: generic type 1 shared discriminator octet support |
| `9f60494` | Round 6 review fix: fail closed for unsupported shared-octet shapes |

Documentation commits after the implementation HEAD record this report and the
updated capability counts.

Diff against the PR #11 head at the implementation HEAD: 58 files changed,
16,594 insertions, 668 deletions (production code, tests, synthetic fixtures and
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

### 3.6 Round 2 — sequential derived count fields

- Count-derived scalar FIELD steps with no `bit_octet` now execute when the
  declared width is a whole number of octets (1..8) and the MSB is
  octet-aligned. Other widths or non-aligned MSBs fail closed.
- Encode resolves the count rule from the step or field metadata, derives the
  count from the repeated list, enforces count bounds, scalar range, octet
  capacity and that the count rule names this step's field, writes the value at
  the current cursor and captures the field length. Decode reads the sequential
  value, sets the scalar, registers a post-element count check and advances the
  cursor and `maxEnd`.
- The public `PduSessionModificationRequest` non-3GPP device IPv4 wire is
  verified at `2e0101c97c000f010d02aabb03c00002010101020304`, including the
  non-3GPP device entry and identifier lengths, the IPv4 indicator/address, the
  derived port-range count and the port-range element.
- Tests include address plus one range, address-only, port-range-only, two
  ranges, a zero-range port block, over-count `TRUNCATED`, count-rule mismatch,
  public under-count `TRUNCATED`, public omitted-derived-field
  `MISSING_MANDATORY`, and a width-capacity unit test.
- The capability model now reports **23/35** complete conditional-block layouts
  and **51/64** child sequences. The newly complete layout is
  `R-IPV4-CONNECTION-INFORMATION-LAYOUT`; the IPv4 port-range block and the
  IPv4v6/IPv6 port-range blocks are newly capable. The IPv4v6/IPv6 complete
  layouts remain blocked by the non-terminal open-ended IPv6 address/prefix
  one-of.
- The public wire and direct tests confirm five rule promotions:
  `R-COUNT-NON-3GPP-IPV4-PORT-RANGES`,
  `R-IPV4-CONNECTION-INFORMATION-LAYOUT`, `R-LENGTH-NON-3GPP-DEVICE`,
  `R-LENGTH-NON-3GPP-DEVICE-ID` and
  `R-NON-3GPP-DEVICE-PORT-RANGE-ELEMENT`.
- At the end of Round 2 the IPv4v6/IPv6 complete layouts remained blocked by the
  open-ended IPv6 address/prefix one-of; section 3.7 records their resolution in
  Round 3.

### 3.7 Round 3 — fixed value-plan boundaries and IPv6/IPv4v6 connection paths

- The non-terminal IPv6 address/prefix one-of member `Ipv6AddressAndPrefix` is
  a fixed 17-octet value-plan message: its fields declare a 16-octet address
  and a 1-octet prefix length, but it has no element layout or message-level
  fixed-size metadata. `fixedValuePlanOctets` now infers a fixed size for
  nested value-plan messages whose fields are all explicit wire fields with
  fixed bit coordinates and are free of conditions, counts, lengths, presence,
  strings, message fields and variable fields. `fixedMessageValueOctets` uses
  the inference and `deriveValueOctets` materializes the fixed size, including
  a zero-valued trailing prefix length.
- The inference excludes wire fixed regions that start at or beyond the field
  extent (optional extension octets) and messages without an explicit wire
  source declaration. The synthetic fail-closed child fixture now carries a
  variable bytes field, so the existing fail-closed test still exercises a
  genuinely unbounded child.
- Direct layouts cover the IPv6 and IPv4v6 connection layouts across address,
  prefix, zero/64 prefix length, port-range and absent-IPv4/IPv6 cases.
- Public `PduSessionModificationRequest` wires cover the IPv6 address and
  prefix branches, IPv4v6 address/prefix with both port ranges, Ethernet with
  and without VLAN tag, and a two-device Ethernet `Non3gppDeviceInformation`.
  The Round 2 IPv4 public path plus these wires covers all four non-3GPP
  connection variants and the repeated device list.
- The capability model now reports **25/35** complete conditional-block layouts
  and **53/64** child sequences, with **15/64** formal wire-tested conditional
  blocks. The newly complete layouts are
  `R-IPV4V6-CONNECTION-INFORMATION-LAYOUT` and
  `R-IPV6-CONNECTION-INFORMATION-LAYOUT`; the new capable blocks are their
  `ipv6-address-or-prefix-block` steps.
- Eight rules are promoted:
  `R-IPV6-CONNECTION-INFORMATION-LAYOUT`,
  `R-IPV4V6-CONNECTION-INFORMATION-LAYOUT`,
  `R-ETHERNET-CONNECTION-INFORMATION-LAYOUT`,
  `R-COUNT-NON-3GPP-IPV6-PORT-RANGES`,
  `R-COUNT-NON-3GPP-IPV4V6-IPV4-PORT-RANGES`,
  `R-COUNT-NON-3GPP-IPV4V6-IPV6-PORT-RANGES`,
  `R-NON-3GPP-DEVICE-LAYOUT` and
  `R-NON-3GPP-DEVICE-INFORMATION-LAYOUT`.

### 3.8 Round 4 — value structures, derived lengths and the Remote UE path

- Value-plan (non-layout) messages now execute real one-of groups (message,
  bytes and scalar members) selected by `WhichOneof`, declared discriminators
  and conditions. Non-repeated message fields, terminal unframed UTF-8 strings
  and bytes, child IE octet bounds and message-value octet validation are
  covered. Conditional one-of member FIELD steps execute in element layouts,
  which unblocked `R-REMOTE-UE-PROTOCOL-AND-ADDRESS-INFORMATION-LAYOUT`.
- Value-plan decoding is condition-aware for bit-coordinate fields. A skipped
  condition-false field is accepted only when bits not covered by another
  decoded field or a fixed region are zero; the Round 4 review fix returns
  `CONDITION_VIOLATION` for orphaned non-zero bits. Conditional fields without
  bit coordinates are not silently skipped.
- Value-plan length-derived scalars execute for following-octets and constant
  measures on explicit octet-aligned bit coordinates of at most eight octets.
  Encode reserves the length field, sizes the value, derives and range-checks
  the length. Decode requires the length field to be read and validates the
  declared end. Value-plan named-field/length-width/non-octet measures remain
  fail-closed. A value-plan bytes-cursor advance and a named-length-bounded
  nested-layout encode relaxation complete the Remote UE chain.
- The two OxiRush real samples
  (`2e0101d80003100131`/`2e0101d90003100131`, `nas-5gs.tsv:92/93`) are now
  strict-round-trip vectors. The existing
  `free5gc-registration-request-range` reject vector changes from `VALUE_RANGE`
  to `TRAILING_OCTETS` because the condition-aware decoder now skips the
  unselected identity bits; it remains a rejected input.
- Formal public `RemoteUeReport` wires cover one NAI context with HPLMN absent
  (`2e0101da760010010e0103616263090a00000101020304`) and one 64-bit PRUK context
  with HPLMN present
  (`2e0101da760018011609080102030405060708090a00000101020304010203`). They
  exercise the context-list count, context length, named remote UE ID length,
  NAI/PRUK variants and both states of the HPLMN conditional block.
- Direct tests cover the value-plan one-of/message/string paths, the protocol
  layout, the four following-length value structures (MbsTaiList, NrCgiList,
  EcsFqdnAddress, EcsSupportedPlmnInformation), empty/truncated length-field
  rejection and condition-false bit-field rejection.

### 3.9 Round 5 — legacy alternate IEI acceptance

- The engine now executes the eight formal `ALTERNATE_IEI` rules. On Decode, an
  alternate codepoint is accepted only when the resolved rule's message type
  code/name, primary IEI, alternate IEI and IEI width match the current
  message and field. Alternate occurrences use the primary field's framing,
  conditional presence, value bounds and duplicate-IE identity. A primary plus
  alternate occurrence of a non-repeatable field fails as `DUPLICATE_IE`;
  unknown or out-of-message codepoints remain `UNKNOWN_IEI`.
- Encode remains canonical: alternate codepoints are never emitted, so a legacy
  alternate wire re-encodes to the primary wire by design. Load-time validation
  rejects alternate/primary and alternate/alternate IEI collisions and
  mismatched alternate rule payloads. `supportedRuleKinds` includes
  `ALTERNATE_IEI`; readiness is checked at Decode.
- Tests cover the synthetic fixture and all eight rules in five messages
  (`PduSessionModificationRequest`, `PduSessionModificationCommand`,
  `RegistrationReject`, `ServiceReject`, `DeregistrationRequestUeTerminated`),
  plus duplicate, malformed-value, out-of-message, load-collision and
  rule-metadata-mismatch cases. The legacy alternate wires are synthetic:
  0x75/0x7F in the mapped-EPS messages and 0x1D/0x1E to 0x3B/0x3C in the
  forbidden-TAI messages. No available external vector carries these codepoints.
- Rule totals become **SUPPORTED 432 / PARTIAL 388 / UNSUPPORTED 10 /
  SCHEMA_INCOMPLETE 3**; the unsupported rules are now the ten `PLACEMENT`
  rules. The capability inventory, public message count and corpus result are
  unchanged (25/35, 53/64, 16/64, 22/58; 48/304/56/0 and 22/230/47/0).

### 3.10 Round 6 — type 1 shared discriminator octet

- A layout length field whose LENGTH_WIDTH rule selects `NONE` can now hand
  the discriminator octet to the immediately following oneof step when the
  layout declares `shares_discriminator_octet`. The length field is skipped;
  the discriminator field carries the type 1 IEI in its high bits and the
  selected member's declared `value_bits` value in its low bits.
- On Decode the raw discriminator octet is normalized to the IEI so the
  length-width rule selects `NONE` and oneof selection and condition evaluation
  see the embedded type. The low value bits decode the selected message member;
  no separate value bytes or cursor advance are used. On Encode the selected
  member value is encoded and merged into the discriminator octet, preserving
  canonical wire bytes.
- The supported shape is a sibling discriminator field in the current message,
  a message-typed type 1 member whose child declares `value_bits`, and an
  immediately following sharing oneof. Other sharing shapes (ancestor/embedded/
  wire sources, non-message members, missing `value_bits`) fail closed,
  including the case where a preceding length width rule may select `NONE` but
  the sharing shape is unusable.
- Tests cover `ServiceLevelAuthenticationCommand` type 0x0A pending indication
  true/false, multiple type 1 parameters mixed with a normal type 0x10
  length-prefixed parameter, malformed bare 0x0A rejection, a type 1 parameter
  carrying a length field, and a cleared `value_bits` shape that must fail
  closed. Expected wires: `2e0000d80006a11003414243` (true),
  `2e0000d80006a01003414243` (false) and
  `2e0000d80007a1a11003414243` (multiple).
- Rule totals become **SUPPORTED 434 / PARTIAL 386 / UNSUPPORTED 10 /
  SCHEMA_INCOMPLETE 3**. Both Service-level-AA length rules are Supported; the
  parameter and container layout rules remain Partial because the unknown
  oneof fallback member is still not selectable. The static model, public
  counts and corpus are unchanged.

## 4. Coverage and formal capability changes

### Phase completion status

| Phase | Status | Implemented capability | Actual verification | Remaining issues |
|---|---|---|---|---|
| 2-D.3-A | PASS | Message/repeated layout FIELD, nested boundaries, conditions, count/depth guards | Formal tests; PayloadContainer event-notification public wire; direct layouts | Open-ended non-terminal children fail closed |
| 2-D.3-B | PASS | Octet-aligned fixed bytes at absolute/sequential coordinates | Synthetic and formal tests; Ethernet direct layout | Non-octet-aligned bytes fail closed |
| 2-D.3-C | PARTIAL | Multi-step following/named/constant/dynamic lengths; count derivation and validation; sequential count fields under Round 2 | PayloadContainer multiple-payloads public wire; Round 2 non-3GPP IPv4 public wire; formal direct tests | Cross-message length references; other count sources; CAG tolerance; cross-message count ordering; cap fixture; non-terminal unframed bytes |
| 2-D.4 | PASS | Terminal self-referential conditional Decode ordering | IPHC both branches public Encode/Decode/re-Encode | Non-terminal self-referential blocks fail closed |
| 2-D.5 | PARTIAL | Generic one-of members, discriminator octets, source kinds and ancestor resolution | Direct formal one-of tests; IPv4 non-3GPP public path exercises ancestor-source resolution; Round 3 adds the IPv6 address/prefix path | Other `shares_discriminator_octet` shapes without a LENGTH_WIDTH NONE rule (for example the CIoT small data container); other truly open-ended non-terminal members; TAI-list containers; layout-level `DELEGATED_PAYLOAD` |
| Round 2 | PASS | Sequential count-derived scalar fields; public non-3GPP IPv4 path | Fixed public wire plus direct cases; 23/35 and 51/64 model at the end of Round 2 | The IPv4v6/IPv6 address branches were blocked at the end of Round 2 and were resolved in Round 3; original D.3-C residuals remain |
| Round 3 | PASS | Fixed value-plan message boundaries; IPv6/IPv4v6/Ethernet connection paths; all non-3GPP branches and repeated device list public-wire verified | Direct IPv6/IPv4v6 layouts plus public IPv6/IPv4v6/Ethernet/two-device wires; 25/35 and 53/64 model | Other fixed value-plan messages still lack targeted public-wire evidence; original residuals remain |
| Round 4 | PASS | Value-plan one-ofs, message fields, terminal strings/bytes, condition-aware decode, conditional one-of FIELD steps, value-plan following/constant lengths and named-length-bounded nested layouts; Remote UE chain public-wire path | Two OxiRush real vectors; two public RemoteUeReport wires (NAI/HPLMN-absent and PRUK/HPLMN-present); direct value-plan, protocol and length tests; 25/35 and 53/64 static model, 16/64 public blocks, 22/58 messages | Unknown/untyped one-of fallback, value-plan named/width/non-octet lengths, IMEI remote UE variant and other address branches, TAI-list containers, placement and original D.3-C residuals remain |
| Round 5 | PASS | Eight formal legacy alternate-IEI rules; Decode-only acceptance with message/field/rule validation, canonical primary Encode, duplicate semantics and load-time collision checks | Synthetic fixture plus all eight rules across the five declared messages; duplicate, malformed, out-of-message, collision and metadata-mismatch cases; rule totals 432/388/10/3 | No new public message type; the remaining broad formal gaps are contract/schema-gated (unknown fallback, TAI-list count relation, CAG tolerance); PLACEMENT and type 1 NONE remain lower-yield engine items |
| Round 6 | PASS | Type 1 `LENGTH_WIDTH NONE`/shared discriminator octet; Service-level-AA parameter type 0x0A; two rule promotions | Type 0x0A true/false/multiple, length-presence, malformed and unsupported-shape tests; type 0x10 path retained; 434/386/10/3; 22/58 messages, 16/64 blocks, 25/35 and 53/64 static model | Other `shares_discriminator_octet` shapes (CIoT small data container) and unknown oneof fallback remain; TAI-list containers, placement and contract-gated gaps |

Rule coverage changes:

| Status | PR #11 head | Final | Delta |
|---|---:|---:|---:|
| SUPPORTED | 387 | 434 | +47 |
| PARTIAL | 425 | 386 | -39 |
| UNSUPPORTED | 18 | 10 | -8 |
| SCHEMA_INCOMPLETE | 3 | 3 | 0 |
| TOTAL | 833 | 833 | 0 |

The 47 supported additions are the 13 rules promoted in D.3-A/B, D.3-C and
D.4, the five Round 2 promotions, the eight Round 3 promotions, the eleven
Round 4 promotions, the eight Round 5 promotions and the two Round 6
promotions. The two Round 6 promotions are the ServiceLevel-AA type 1
length-width and length-derivation rules; the remaining ten unsupported rules
are `PLACEMENT`.

Static encode-capability model for the 35 conditional-block layouts and 64
conditional blocks:

| Metric | PR #11 head | End of D.3-C | End of D.5 (review-corrected) | Round 2 final | Round 3 final | Round 4 final | Round 5 final | Round 6 final |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Conditional block child sequences encodable | 20/64 | 49/64 | 47/64 | 51/64 | 53/64 | 53/64 | 53/64 | 53/64 |
| Complete conditional-block layouts encodable | 3/35 | 22/35 | 22/35 | 23/35 | 25/35 | 25/35 | 25/35 | 25/35 |
| Formal wire-tested conditional blocks (D.2-B metric) | 4/64 | 6/64 | 6/64 | 8/64 | 15/64 | 16/64 | 16/64 | 16/64 |
| Formal message types with public wire evidence | 20/58 | 20/58 | 20/58 | 20/58 | 20/58 | 22/58 | 22/58 | 22/58 |

The message-count row is measured from the repository's public wire vectors and
formal tests. Round 4 has **19 real-vector message types** (16 free5GC/UERANSIM
types in `phase2c.json`, `PduSessionModificationRequest` in `phase2d1.json`, and
the two OxiRush Service-level-AA types) plus formal-only `DlNasTransport`,
`PduSessionModificationCommand` and `RemoteUeReport`, for **22/58**.
`ServiceLevelAuthenticationCommand` moved from formal-only to real-vector in
Round 4. The formal wire-tested block count starts at the D.2-B baseline 4/64
and adds the PayloadContainer event-notification and multiple-payloads blocks
(D.3), the two IPv4 connection blocks (Round 2), the IPv6, IPv4v6 and Ethernet
blocks (Round 3), and `R-REMOTE-UE-CONTEXT-LAYOUT#hplmn-id` (Round 4, both
HPLMN-present and HPLMN-absent public states), for 16/64. The static model remains
at 25/35 complete layouts and 53/64 child sequences; it does not credit the
publicly exercised `R-REMOTE-UE-CONTEXT-LAYOUT` because its nested Remote UE ID
layout is named-length-bounded rather than statically fixed.
Round 5 adds no new message type: its eight alternate-IEI rules are Decode-side
legacy aliases tested on formal message wires with patched codepoints, so the
message count remains 22/58 and the static model is unchanged.
Round 6 adds no new message type: its type 0x0A tests exercise an additional
parameter branch of the already-counted `ServiceLevelAuthenticationCommand`
message, so the public counts and static model remain unchanged.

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
- Round 2: `R-COUNT-NON-3GPP-IPV4-PORT-RANGES`,
  `R-IPV4-CONNECTION-INFORMATION-LAYOUT`, `R-LENGTH-NON-3GPP-DEVICE`,
  `R-LENGTH-NON-3GPP-DEVICE-ID` and
  `R-NON-3GPP-DEVICE-PORT-RANGE-ELEMENT`.
- Round 3: `R-IPV6-CONNECTION-INFORMATION-LAYOUT`,
  `R-IPV4V6-CONNECTION-INFORMATION-LAYOUT`,
  `R-ETHERNET-CONNECTION-INFORMATION-LAYOUT`,
  `R-COUNT-NON-3GPP-IPV6-PORT-RANGES`,
  `R-COUNT-NON-3GPP-IPV4V6-IPV4-PORT-RANGES`,
  `R-COUNT-NON-3GPP-IPV4V6-IPV6-PORT-RANGES`,
  `R-NON-3GPP-DEVICE-LAYOUT` and
  `R-NON-3GPP-DEVICE-INFORMATION-LAYOUT`.
- Round 4: `R-REMOTE-UE-CONTEXT-LIST-LAYOUT`,
  `R-REMOTE-UE-CONTEXT-LAYOUT`, `R-REMOTE-UE-ID-LAYOUT`,
  `R-REMOTE-UE-PROTOCOL-AND-ADDRESS-INFORMATION-LAYOUT`,
  `R-COUNT-REMOTE-UE-CONTEXTS`, `R-LENGTH-REMOTE-UE-CONTEXT`,
  `R-LENGTH-REMOTE-UE-ID`, `R-LENGTH-MBS-TAI-LIST`,
  `R-LENGTH-NR-CGI-LIST-CONTENTS`, `R-LENGTH-ECS-FQDN` and
  `R-LENGTH-ECS-SUPPORTED-PLMN-INFORMATION`.
- Round 5: `R-MAPPED-EPS-LEGACY-IEI-7F`,
  `R-MODCMD-MAPPED-EPS-LEGACY-IEI-7F`,
  `R-REGREJ-FORBIDDEN-TAIS-ROAMING-LEGACY-IEI-3B`,
  `R-REGREJ-FORBIDDEN-TAIS-REGIONAL-LEGACY-IEI-3C`,
  `R-DEREGREQTERM-FORBIDDEN-TAIS-ROAMING-LEGACY-IEI-3B`,
  `R-DEREGREQTERM-FORBIDDEN-TAIS-REGIONAL-LEGACY-IEI-3C`,
  `R-SERVICEREJ-FORBIDDEN-TAIS-ROAMING-LEGACY-IEI-3B` and
  `R-SERVICEREJ-FORBIDDEN-TAIS-REGIONAL-LEGACY-IEI-3C`.
- Round 6: `R-SERVICE-LEVEL-AA-PARAMETER-LENGTH-WIDTH` and
  `R-LENGTH-SERVICE-LEVEL-AA-PARAMETER`.

The D.5 review corrected its earlier 51/64 and 23/35 counts to 47/64 and 22/35
because block capability is evaluated in the enclosing tail context and a
one-of variant is treated as consuming when any member can. The earlier D.5
claims for the IPv4v6/IPv6 address-or-prefix blocks and the CIPHERING container
were withdrawn when the model was corrected. Round 2 reached 51/64 and 23/35
through sequential count fields with a different block set: the newly complete
layout was `R-IPV4-CONNECTION-INFORMATION-LAYOUT`, and the newly capable blocks
were its IPv4 port-range block and the IPv4v6/IPv6 port-range blocks. Round 3
reaches 53/64 and 25/35 through fixed value-plan boundaries: the newly complete
layouts are `R-IPV4V6-CONNECTION-INFORMATION-LAYOUT` and
`R-IPV6-CONNECTION-INFORMATION-LAYOUT`, and the new capable blocks are their
`ipv6-address-or-prefix-block` steps. Round 3 re-establishes those two
address-or-prefix blocks with actual fixed-boundary support and public-wire
evidence, while the CIPHERING container claim remains withdrawn. The direct
TAI-list partial one-of test still covers a single branch, not the full
container. Round 4 leaves the static model at 53/64 and 25/35; the public
RemoteUeReport wires execute the complete `R-REMOTE-UE-CONTEXT-LAYOUT`,
including both states of its `hplmn-id` block, but the model keeps its
conservative count because the nested Remote UE ID layout is named-length-bounded.
Formal public-wire-verified conditional blocks are now 16/64.
Round 5 does not change the static model, the public-wire block count or the
public message count.
Round 6 does not change them either; its type 0x0A tests add no public message
type and exercise a branch of an already-counted message.

## 5. Formal verification surface

Public wire evidence added in this work:

- PayloadContainer event notification (D.3-A).
- PayloadContainer multiple payloads, including the zero-optional-IE case
  (D.3-C).
- IPHC both branches via `PduSessionModificationCommand` (D.4).
- `PduSessionModificationRequest` non-3GPP device IPv4 (Round 2):
  `2e0101c97c000f010d02aabb03c00002010101020304`.
- `PduSessionModificationRequest` non-3GPP IPv6 address plus port range, and
  IPv6 prefix with length 0 (Round 3).
- `PduSessionModificationRequest` non-3GPP IPv4v6 with IPv4/IPv6 address and
  IPv4/IPv6 prefix plus both port ranges (Round 3).
- `PduSessionModificationRequest` non-3GPP Ethernet with and without VLAN tag,
  plus a two-device Ethernet `Non3gppDeviceInformation` (Round 3).
- OxiRush real samples for `ServiceLevelAuthenticationCommand`
  (`2e0101d80003100131`) and `ServiceLevelAuthenticationComplete`
  (`2e0101d90003100131`) (Round 4).
- Public formal `RemoteUeReport` wires with NAI/HPLMN-absent
  (`2e0101da760010010e0103616263090a00000101020304`) and PRUK/HPLMN-present
  (`2e0101da760018011609080102030405060708090a00000101020304010203`) contexts
  (Round 4).

Round 5 adds no new external public wire or message type. Its evidence is
Decode-only acceptance of legacy alternate codepoints in the five declared
messages, backed by synthetic legacy variants of the public/formal message
bases and canonical primary re-encoding.
Round 6 also adds no new external public message type. Its type 0x0A pending
indication is an additional formal parameter branch of the already-counted
`ServiceLevelAuthenticationCommand` message.

The Round 3 public wires are recorded byte-for-byte in
[phase2d3-round3-fixed-value-plan.md](phase2d3-round3-fixed-value-plan.md); the
Round 4 wires and tests are recorded in
[phase2d3-round4-value-structure.md](phase2d3-round4-value-structure.md).

Direct formal layout evidence added in this work:

- PagingRestriction, SOR location validity, Ethernet connection information and
  MBS security key sets (D.3-A/B context).
- SNSSAI time-validity window and ext-CAG additional information (D.3-C).
- Packet-filter-component discriminator octets (match-all, IPv4 address/mask,
  unknown fail-closed), SOR container conditional one-ofs, SUCI-IMSI
  condition-selected bytes, and TAI-list partial one-of (D.5). Review follow-up
  added the LP-WUSPS zero-valued sibling discriminator and a Non3gppDevice
  ancestor-source discriminator roundtrip.
- Round 2 adds the IPv4 connection layout with address-only, port-range-only,
  zero, one and two ranges, sequential count mismatch and rule-field identity
  cases.
- Round 3 adds IPv6 and IPv4v6 connection layouts with address/prefix,
  prefix length 0 and 64, zero/one/two port ranges, absent IPv4 address and
  absent IPv6 form. The synthetic fail-closed child fixture now carries a
  variable bytes field.
- Round 4 adds value-plan one-of/message/string/derived-length tests, the direct
  `RemoteUeProtocolAndAddressInformation` layout, following-length value-plan
  tests for MbsTaiList, NrCgiList, EcsFqdnAddress and EcsSupportedPlmnInformation,
  condition-false bit coverage and empty length-field rejection tests.
- Round 5 adds legacy alternate-IEI tests for all eight rules in the five
  declared messages, with canonical primary re-encode, duplicate primary/alternate
  rejection, malformed values, out-of-message codepoints, load-time collision
  and rule-metadata mismatch cases. The alternate wires are synthetic legacy
  codepoint variants of the formal/public message bases, not external captures.
- Round 6 adds type 1 shared discriminator-octet tests on
  `ServiceLevelAuthenticationCommand` type 0x0A: true/false/multiple pending
  indications mixed with a type 0x10 length-prefixed parameter, malformed bare
  0x0A rejection, length-field presence rejection and an unsupported-shape
  fail-closed test.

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
| All records | 408 | 48 | 304 | 56 | 0 |
| Unique inputs | 299 | 22 | 230 | 47 | 0 |
| Non-CHECK records | 391 | 48 | 287 | 56 | 0 |
| Non-CHECK unique | 283 | 22 | 214 | 47 | 0 |

Interpretation:

- The 48 current matches are the 46 prior matches plus the two OxiRush
  Service-level-AA samples. No previously matching sample was lost. The matches
  lost relative to the historical v0.4 baseline remain 38 Decode
  `MISSING_CONTEXT`, 21 Encode `MISSING_CONTEXT`, and 1 Decode
  `MISSING_MANDATORY` (`PduSessionEstablishmentReject`, where the current schema
  requires `back_off_timer_value`).
- The two OxiRush samples are the only old non-matches that became matches in
  Round 4.
- The corpus was rerun after the Round 2 changes with the same descriptor and
  empty context. The 408-record counts are unchanged; the v0.4
  `PduSessionModificationRequest` samples do not contain the non-3GPP device
  information IE (`0x7C`), so the new path is not exercised by this corpus.
  Round 2 introduced no new corpus success or failure.
- The corpus was rerun after the Round 3 changes with the same descriptor and
  empty context. The 408 records still produce 46 MATCH / 312 DECODE / 50
  ENCODE / 0 DIFF and the 299 unique inputs still produce 20 / 237 / 42 / 0.
  The v0.4 samples still do not contain IE `0x7C`, so the Round 3 public
  branches are not exercised by this corpus. Round 3 introduced no new corpus
  success or failure.
- The corpus was rerun after Round 4A, Round 4B and the Round 4 review fixes.
  Every run produces 48 MATCH / 304 DECODE / 56 ENCODE / 0 DIFF for the 408
  records and 22 / 230 / 47 / 0 for the 299 unique inputs. Sixty-eight records
  changed error classification: most moved from `VALUE_RANGE` to
  `MISSING_CONTEXT` or `MISSING_MANDATORY` as condition-false identity fields
  are now correctly skipped; six became `ENCODE:MISSING_CONTEXT`, two became
  `DECODE:FIXED_BITS`, one became `DECODE:TRUNCATED`, and the two OxiRush
  samples became matches. No previously matching sample was lost and DIFF
  remains 0. The formal `RemoteUeReport` wires are not v0.4 samples.
- The corpus was rerun after Round 5 with the same descriptor and context. The
  counts remain 48 MATCH / 304 DECODE / 56 ENCODE / 0 DIFF and
  22 / 230 / 47 / 0. The available samples do not carry the legacy 0x3B, 0x3C
  or 0x7F alternate codepoints for these messages, so the new Decode-only
  acceptance does not change the corpus result.
- The corpus was rerun after Round 6 with the same descriptor and context. The
  counts remain 48 MATCH / 304 DECODE / 56 ENCODE / 0 DIFF and
  22 / 230 / 47 / 0. The available samples do not exercise a type 0x0A
  Service-level-AA pending indication.
- At the end of the earlier context-complete transition, `MISSING_CONTEXT`
  decode errors had risen from 82 to 176 and `UNSUPPORTED_RULE` decode errors
  had fallen from 71 to 7. Those are historical counts; Round 4 moves further
  records from `VALUE_RANGE` to `MISSING_CONTEXT`/`MISSING_MANDATORY`. The newer
  schema requires caller-supplied context flags that the v0.4 samples do not
  carry; context is intentionally never inferred.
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
The follow-up code and tests were committed in `1c43649` and are included in the
final implementation HEAD recorded above.

### Round 2 review

`reviewer-d3c-round2` reviewed `138a8c2..57ef7cc`, independently verified the
fixed public wire bytes and context map, and ran the targeted formal tests. It
found no HIGH or MEDIUM issue and confirmed the 23/35 and 51/64 model delta and
the five proposed promotions. It raised five LOW items:

- Sequential count width capacity is now checked by `sequentialCountFitsWidth`
  and covered by `TestSequentialCountFieldWidthOverflow`.
- The count rule must name the step's own count field; this is enforced by
  `validateSequentialCountRuleField` and a formal negative subtest.
- A derived count field still obeys its conditional-presence rule: Encode with
  the field omitted fails with `MISSING_MANDATORY`. The public test now asserts
  this behavior.
- A public wire with an understated count fails with `TRUNCATED`; the public
  test now asserts it. A raw element decode may return a shorter consumed length
  under the element-boundary contract.
- The static inventory does not resolve ancestor-source one-of discriminators
  and still under-reports `R-NON-3GPP-DEVICE-LAYOUT`; runtime resolves the
  ancestor and the public IPv4 path passes. This is documented as a model
  limitation.

The review-fix commit is `ca76a55`; the full local suite and CI run
51121195273 pass. The five rule promotions are included in the final coverage
counts.

### Round 3 review

`reviewer-round3` reviewed `198730a..6da9c87` against the pinned descriptor and
returned GO with no HIGH findings. It independently confirmed the 25/35 and
53/64 counts, the two new complete layouts and two new
`ipv6-address-or-prefix-block` keys, and enumerated **32** qualifying nested
value-plan messages. It verified every expected public wire, the indicator
bits, the 17-octet IPv6 address/prefix value with a zero prefix length, the
IPv4v6 indicator values, Ethernet VLAN octets, the two-device outer value and
the context map. All eight proposed promotions were approved; it recommended
no other promotion from the commit alone because the other newly fixed
messages lack targeted public-wire evidence.

The review raised one latent MEDIUM and several LOW items, all handled in
commit `3c238fc`:

- the fixed-region inference now ignores regions that begin at or beyond the
  field extent, because those are optional extension octets;
- the synthetic `P2D2BUnsupportedChild` got a variable bytes field and the
  synthetic descriptor was regenerated, so the fail-closed test again exercises
  a genuinely unbounded child;
- the missing IPv6 port-range block was added to the inventory's
  wire-tested-block list;
- IPv6 zero-range and IPv4v6 absent-IPv4/absent-IPv6/two-range cases were
  added;
- the final report and matrix now record the review's count of 32 qualifying
  messages.

The review-fix commit is `3c238fc`; the full local suite and CI run
51133499441 pass. The eight promotions are included in the final coverage
counts.

### Round 4 review

`reviewer-round4a` reviewed `dff834d` and returned **GO** with no HIGH finding.
It raised one MEDIUM: a condition-false bit-coordinate value field was skipped
without checking for non-zero bits, allowing a malformed
`ExtendedVlanPcpDeiComponent` value (`1f`) to decode. It also raised LOW items
for conditional no-bit-coordinate fields, the encode-side condition skip and
the mixed nil/non-nil one-of encoding-order guard. It independently verified the
two OxiRush vectors, the `free5gc-registration-request-range` expectation change,
and the 21/58 message count at `dff834d`. It recommended no promotion from
`dff834d` alone because the RemoteUe protocol layout lacked a public wire path.

`reviewer-round4b` reviewed `e9eb501` and returned **GO** with no HIGH finding.
It raised one MEDIUM: a value-plan length-derived field with unspecified
presence could be skipped when it started beyond the available data, so an
empty MbsTaiList value decoded without a length check. It confirmed the
`RemoteUeReport` wire and the 22/58 message count, and recommended the 11
promotions with the caveat that public coverage is NAI/TCP/IPv4/HPLMN-absent
only at that commit. Its LOW items covered the fail-closed value-plan
named/length-width/non-octet measures and limited value-plan length test
coverage.

`reviewer-round4fix` reviewed `0ed9bc8` and returned **GO** with no HIGH or
MEDIUM findings. It confirmed the condition-false bit coverage fix, the
mandatory length-field fix, the valid FiveGsMobileIdentity overlap cases, the
ExtendedVlan valid/invalid wires, the MbsTaiList empty and partial-length
behaviour, the all-36 formal one-of encoding-order scan, and the PRUK/HPLMN wire
layout. It also confirmed 22/58 and independently reran the v0.4 corpus to
48 MATCH / 304 DECODE / 56 ENCODE / 0 DIFF (unique 22 / 230 / 47 / 0). The 11
promotions were approved with the caveat that public RemoteUeReport coverage is
NAI/PRUK and TCP/IPv4 with HPLMN present/absent, not every declared Remote UE
identity or address variant.

The remaining Round 4 LOW items are documented in section 8:
`checkSkippedConditionalBits` does not include conditional scalar-bit one-of
members (all such formal members are layout-driven), condition-false fields
without bit coordinates fall through to normal decoding (public Decode/Encode
still runs the condition walk), and value-plan named/dynamic/non-octet length
measures remain fail-closed. The review-fix commit is `0ed9bc8`; CI run
51150938862 passes. The eleven Round 4 promotions are included in the final
coverage counts.

### Round 5 review

`reviewer-round5` reviewed `1b6ab28` and returned **GO** on the code commit with
no HIGH or MEDIUM code findings. It verified the eight-rule message scoping,
primary/alternate duplicate semantics, canonical Encode, value/framing
behaviour, load-time collision and payload checks, descriptor regeneration,
and the promotion/count arithmetic. It raised a **HIGH process finding**
because the working-tree draft documentation asserted a GO before the review
returned; that wording was corrected before the documentation commit. LOW
findings were:

- The formal wrong-message test was mislabelled (it changed an IEI to 0x27).
  It was corrected to place the mapped-EPS alternate 0x7F in a RegistrationReject
  wire; the synthetic Beta test also tests an out-of-message alternate.
- Test gaps: alternate/alternate duplicate, an INCOMPLETE alternate rule at
  Decode, and alternate metadata on non-OPTIONAL_IE fields were added. A repeated
  field allowing primary+alternate has no formal instance; intra-field/width
  load checks and full-Load rule-payload mutation remain partly helper-level.
- The reviewer suggested setting the TAI-list `number_of_elements` to 1 for a
  one-element list. The schema's field notes define codes 0..15 as 1..16
  elements, so code 0 is the schema-consistent one-element value; the fixture
  keeps code 0. The engine's TAI count relation remains a documented residual.
- Cross-width 4-bit/8-bit alternate resolution remains field-order dependent
  and collision checks are same-width; the formal schema has no 4-bit alternate
  and no overlap for the eight 8-bit rules. This remains a future-schema
  residual.

The review-fix commit is
`3b5a54dc33249ccf4cff00207cf43b5c13e41fd7`; it adds the non-optional alternate
metadata load check, the alternate/alternate duplicate and INCOMPLETE-rule
tests, the mapped-EPS 0x7F wrong-message check and the non-optional-field load
test. CI run `51163774000` is recorded in the PR body. The eight Round 5
promotions are included in the final coverage counts.

`reviewer-round5fix` reviewed `3b5a54d` and returned **GO** with no HIGH or
MEDIUM code findings. It verified the new load guard and tests and confirmed
that TAI-list header code 0 is schema-consistent (codes 0..15 encode 1..16
elements; the reviewer's earlier suggestion of 1 would have declared two
elements). It raised one LOW: the alternate-IEI load guard ran only for
`nas_message` fields, so alternate metadata on a nested field was silently
ignored. It also noted the decoder-only alternate case had no dedicated test.
Follow-up commit `90fcce9` adds the `buildFieldPlan` rejection for
`alternate_iei` on non-NAS fields and the decoder-only load test. The
reviewer-round5 process finding about preemptive draft wording was addressed
by committing only the corrected documentation. CI for the final head is run
`51165947617`.

### Round 6 review

`reviewer-round6` reviewed `1848ab6` and returned **GO**, confirming both
`R-SERVICE-LEVEL-AA-PARAMETER-LENGTH-WIDTH` and
`R-LENGTH-SERVICE-LEVEL-AA-PARAMETER` should move to Supported (434/386/10/3).
It raised one MEDIUM: an unsupported `shares_discriminator_octet` metadata
shape could fall through to raw length-width resolution on Decode and be read
as an unknown parameter type. Follow-up commit `9f60494` adds the fail-closed
guard for a preceding length-width rule that may select NONE when the sharing
shape is unusable, plus tests for a cleared `value_bits` shape and for a
type 1 parameter carrying a length field. The reviewer verified `9f60494` with
**GO**, no new HIGH/MEDIUM, including a synthetic wire-type-source probe
(before the guard the probes returned ONEOF_SELECTION/INVALID_LENGTH/
UNSUPPORTED_RULE; after the guard all return UNSUPPORTED_RULE), the official
guard tests and corpus 48/304/56/0. Its non-blocking LOW observations were:
the guard only recognizes the supported adjacent sharing-oneof shape and
conservatively rejects every occurrence in such a layout even when the current
discriminator selects a non-NONE width; non-zero spare low-nibble bits are
accepted and normalized on re-encode (0xA2 to 0xA0) consistent with spare-bit
handling but not covered by the new tests; bare 0x0A rejection uses
UNSUPPORTED_RULE for what is semantically a malformed wire. CI for the final
head is run `51172842500`.

## 8. Remaining work and residual risks

1. Shared-discriminator octet support is limited to a sibling discriminator in
   the current message, an immediately following oneof step, and a message-typed
   type 1 member declaring `value_bits`; other `shares_discriminator_octet`
   shapes (for example the CIoT small data container, which has no preceding
   LENGTH_WIDTH NONE rule) fail closed or remain Partial. The Service-level-AA
   parameter and container layouts still have the unselectable unknown oneof
   fallback member.
2. Layout-level `DELEGATED_PAYLOAD` steps. The formal schema has no instance of
   this step kind; field-level known-boundary delegation is executable.
3. Value-plan named-field, length-width and non-octet-aligned length measures
   remain fail-closed. Conditional non-repeated message fields without bit
   coordinates and the encode-side condition skip for non-terminal unframed
   bytes remain asymmetries; no formal public path was found for these LOW
   items. Value-plan length evidence covers MbsTaiList, NrCgiList,
   EcsFqdnAddress and EcsSupportedPlmnInformation; EcsSupportedPlmnsList,
   RtpPayloadInformationList and MappedEpsBearerContext remain Partial for lack
   of targeted evidence.
4. CAG superfluous-trailing-octet tolerance is not implemented; the generic
   following-length check requires an exact end. The formal schema has no
   tolerance metadata, so accepting extra bytes only for CAG would require a
   schema/contract extension.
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
    counted as completely encodable. The `number_of_elements` relation is stated
    only in prose; the body lists have no count metadata, and the schema notes
    that the closed count vocabulary cannot express encoded-count-minus-one
    with saturation at 16. A generic engine cannot derive that boundary without
    a schema/contract extension.
11. Truly open-ended non-terminal one-of members without a named length still
    fail closed. The IPv6 address/prefix member is now bounded by fixed
    value-plan inference (Round 3), so the IPv4v6/IPv6 connection layouts are
    no longer blocked by it.
12. Sequential count widths that are not a whole number of octets, or that use
    a non-octet-aligned MSB, fail closed. No formal rule currently uses such a
    shape.
13. The static inventory does not resolve ancestor-source one-of
   discriminators and does not credit named-length-bounded nested layouts, so
   it can under-report such layouts. Runtime execution resolves the ancestor
   through the live scope stack and executes the RemoteUeReport context layout;
   this is verified by the public `Non3gppDevice` and `RemoteUeReport` paths.
14. Fixed value-plan inference now covers 32 qualifying nested value-plan
   messages; only the IPv6/IPv4v6/Ethernet non-3GPP public paths have targeted
   public-wire evidence. Round 4 adds direct value-plan message and length
   tests, but not public wires for those 32 messages. A broader audit of the
   other fixed messages and any newly executable rules or public paths remains.
   Regions that begin at or beyond the field extent are conservatively treated
   as optional extension octets; no current formal message has such a region.
15. The unselectable `unknown` one-of fallback member in the ServiceLevel-AA,
   QoS flow and N3QAI parameter layouts remains Partial; the OxiRush vectors
   cover only known parameter type 0x10. A contract decision is required before
   accepting unknown or untyped parameter bytes.
16. A legacy alternate IEI wire is accepted on Decode but re-encodes to the
   primary IEI; byte-identical preservation of legacy wires is intentionally
   not provided. Alternate resolution for 4-bit versus 8-bit IEIs follows the
   existing `findIE` precedence and load-time collision checks are same-width;
   all formal alternates are 8-bit and no formal overlap exists.

Derived count fields still require the ProtoBuf field to be present when its
conditional-presence rule applies; the wire value is derived regardless of the
caller's placeholder. The Round 2 tests cover both a conflicting value and an
omitted field.

Next development priorities, in estimated impact order:

After Round 6, the high-impact remaining formal gaps are gated by missing
machine-readable contract metadata, not by a missing alternate-IEI, value-
structure or type 1 shared-octet interpreter:

1. Obtain a schema/contract decision for the unknown/untyped one-of fallback
   (ServiceLevel-AA/QoS/N3QAI), the TAI-list `number_of_elements` relation and
   CAG trailing-octet tolerance. These block the largest remaining formal
   layouts; accepting them by message-name or prose heuristics would violate
   the no-special-case/no-guess contract.
2. If formal rule-kind completeness is the goal, implement `PLACEMENT` (10
   rules) as a structural engine feature. It currently completes no layout and
   adds no public-message evidence; QosRule and the Ciphering/LADN paths have
   other blockers.
3. Broaden real public vectors for the ServiceLevel-AA parameter types, the
   remaining Remote UE identity/address variants and other messages lacking
   external captures; add a context-complete corpus replay when a suitable
   corpus or context mapping is available.
4. Close engine-only D.3-C residuals: the 65,536-element cap fixture,
   non-terminal unframed bytes and cross-message count ordering where it has a
   standalone effect.
5. Extend shared-discriminator-octet support to additional
   `shares_discriminator_octet` shapes (for example the CIoT small data
   container) only where the contract can express the value boundary.

## 9. Verification commands

Local, `GOWORK=off`:

- `go build ./...` — PASS
- `go vet ./...` — PASS
- `go test -count=1 ./...` (without formal descriptor) — PASS
- `go test -count=1 ./...` (with pinned formal descriptor) — PASS
- `go test -count=1 -race ./...` (without formal descriptor) — PASS
- `go test -count=1 -race ./...` (with pinned formal descriptor) — PASS

GitHub Actions: [run 51172842500](https://github.com/odango-chan/nas-codec/actions/runs/51172842500)
— success on `9f60494` (fixture regeneration, required formal tests, full
tests and race tests). The Round 6 feature run
[51169733461](https://github.com/odango-chan/nas-codec/actions/runs/51169733461)
passed on `1848ab6`; the Round 5 final run
[51165947617](https://github.com/odango-chan/nas-codec/actions/runs/51165947617)
passed on `90fcce9`; the Round 5 review-fix run
[51163774000](https://github.com/odango-chan/nas-codec/actions/runs/51163774000)
passed on `3b5a54d`; the feature run
[51160786043](https://github.com/odango-chan/nas-codec/actions/runs/51160786043)
passed on `1b6ab28`; the Round 4 run
[51150938862](https://github.com/odango-chan/nas-codec/actions/runs/51150938862)
passed on `0ed9bc8`; the earlier Round 3 run
[51133499441](https://github.com/odango-chan/nas-codec/actions/runs/51133499441)
passed on `3c238fc`, and the Round 2 run
[51121195273](https://github.com/odango-chan/nas-codec/actions/runs/51121195273)
passed on `ca76a55`.

Phase reports:

- [Phase 2-D.3-A](phase2d3a-message-repeated-fields.md)
- [Phase 2-D.3-B](phase2d3b-bytes-bit-coordinates.md)
- [Phase 2-D.3-C](phase2d3c-length-count-derivation.md)
- [Phase 2-D.4](phase2d3d-iphc-self-reference.md)
- [Phase 2-D.5](phase2d3e-oneof-discriminator.md)
- [Round 2](phase2d3c-round2-sequential-counts.md)
- [Round 3](phase2d3-round3-fixed-value-plan.md)
- [Round 4](phase2d3-round4-value-structure.md)
- [Round 5](phase2d3-round5-alternate-iei.md)
- [Round 6](phase2d3-round6-shared-discriminator-octet.md)
- [Overnight progress](phase2d3-overnight-progress.md)
