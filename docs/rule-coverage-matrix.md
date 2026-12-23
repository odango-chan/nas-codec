# Rule coverage matrix — CA full 5GS NAS schema 2.2.0, registry v5

This is the updated audit of all **833** rules embedded in the CA full 5GMM + 5GSM DescriptorSet. The per-rule rows originate from the round-1 audit; the Phase 2-D.1 changes to LENGTH_WIDTH, cross-message conditions, NEXT_MARKER and REPEATED_REQUIRED, the Phase 2-D.2-A changes to conditional presence and CONSISTENCY, the Phase 2-D.2-B conditional-block encode work, the Phase 2-D.3-A/B/C message/repeated, bytes and length/count work, the Phase 2-D.4 self-referential decode work, the Phase 2-D.5 one-of/discriminator work, the Round 2 sequential count work, the Round 3 fixed value-plan boundaries, the Round 4 value-structure and derived-length work, the Round 5 alternate-IEI acceptance and the Round 6 type 1 shared-discriminator-octet work are recorded below. It is generated from the schema metadata and the engine implementation status, not from a subset.

- Full descriptor SHA-256: `0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6`.
- Schema version: `2.2.0`; registry version: `5`; messages: 58 (57 dispatchable + 1 non-dispatchable wrapper).
- Rule payloads decoded at Load: 833. Rule ids directly referenced by field/message metadata: 819. Rules reachable after following rule-to-rule references: 833. Unreachable: 0.
- Registry acceptance is not rule execution. A rule marked "Partial" or "Unsupported" still fails closed when an operation needs it; an INCOMPLETE rule always fails closed.

## Phase 2-D.1 semantic update

- **LENGTH_WIDTH** rules are executed on both Decode and Encode through one shared resolver: the declared default width, discriminator-selected cases, direction-selected cases, one- and two-octet widths, and structural validation of the rule. A type 1 `NONE` width (value sharing the discriminator octet) is recognized and currently fails with an explicit `UNSUPPORTED_RULE` instead of being guessed.
- **Cross-message condition references** are resolved by the explicitly declared message full name plus field name from the active decode/encode scope stack: the current IE value, enclosing/ancestor messages, or a direct child message instance of an active scope. Multiple live instances are ambiguous and fail closed; a referenced message that is not in the active scope fails with a structured error. No field-name similarity and no global instance registry is used.
- **Sequence operands** remain explicitly unsupported. The formal DescriptorSet contains zero sequence-predecessor/successor operands.
- **REPEATED_REQUIRED** now means at least one element on both Decode and Encode. REPEATED_OPTIONAL still permits zero elements; a condition can gate a required list, and list order is the wire order.
- **NEXT_MARKER** termination is executed for the single formal rule that declares it (`R-EPCO-CONTAINER-LAYOUT`), and an unframed bytes field step is supported when it is the terminal value or is delimited by the preceding LENGTH_FIELD.

## Phase 2-D.2-A semantic update

- **Conditional presence** now validates every field that carries a conditional
  rule, whether the field is present or absent. Decode and Encode share one
  validator: condition true with the field present passes, true with the field
  absent is `MISSING_MANDATORY`, false with the field present is
  `CONDITION_VIOLATION`, and false with the field absent passes. Binding scope
  still decides whether the condition applies to the current operation, missing
  caller context still fails with `MISSING_CONTEXT`, and `REPEATED_REQUIRED`
  keeps its existing at-least-one-element semantics (conditional or not).
- **CONSISTENCY**: the two formal rules are executed by one generic dispatcher,
  field-reference resolver and per-kind validator. `MUTUAL_EXCLUSION` allows at
  most one bound field; zero fields remain governed by the independent
  conditional-presence rules. `SEQUENCE_PAIRING` enforces one-to-one adjacent
  pairing in live list order (First followed by Second, Second without First,
  reversed, non-adjacent and duplicate cases are rejected; unrelated
  discriminator values are ignored). `PRESENCE_PAIRING` and any other
  consistency kind still fail closed.
- **Load validation** now checks consistency payload shape, field references,
  the repeated-message list field, discriminator existence/type, First/Second
  domain and value conflicts. Runtime-only list contents, ordering and
  ambiguity are not rejected at Load.

## Phase 2-D.2-B semantic update

- **CONDITIONAL_BLOCK encode** is implemented by the same recursive element
  layout interpreter that Decode uses. A selected block executes its declared
  steps in order against the shared encoder state (message instance, scope
  stack, bit/octet cursor, derived length inputs and error propagation). Nested
  blocks, consecutive blocks, length/value pairs, repeated elements and
  non-byte-aligned fields therefore keep their existing semantics.
- A false block emits no bytes. If a field that the skipped block would have
  encoded is present in the ProtoBuf message, Encode fails with
  `CONDITION_VIOLATION` rather than silently dropping the value. Fields with
  their own conditional-presence rules are still checked by the shared
  four-state condition walker first.
- Condition evaluation reuses `evaluateRuleForBlock`, binding message/field
  matching, scope filtering, cross-message resolution and the existing
  fail-closed behavior for a missing or inapplicable binding.
- **Phase 2-D.2-B snapshot — audit result for the 35 formal layouts and 64 conditional-block steps:**
  all 64 blocks have a matching binding (84 matching bindings, all scope
  `BOTH`). The child step sequence is encode-capable for 20 of the 64 blocks.
  Three layouts have a complete encode-capable step sequence:
  `R-5GMM-TNAN-INFORMATION-LAYOUT`, `R-IPHC-CONFIGURATION-LAYOUT` and
  `R-SNSSAI-TIME-VALIDITY-RECURRENCE-LAYOUT`. The TNAN layout is verified
  through public wire Encode and Decode for every combination of its two
  blocks. IPHC was wire-verified on Encode; decoding its self-referential
  presence block stopped before the block body (pre-existing Decode ordering,
  not a lost conditional-block capability; resolved in Phase 2-D.4 below). SNSSAI recurrence has no
  public wire path because its parent layouts use unsupported message-typed
  FIELD steps. `R-5GMM-PAYLOAD-CONTAINER-LAYOUT` has a wire-verified
  `payload_content` block but its two message-typed blocks remain blocked.
  `R-NON-3GPP-DELAY-BUDGET-ENTRY-LAYOUT` is one of the three INCOMPLETE rules
  and still fails closed at Load-of-rule execution. The other layouts are
  blocked by the remaining layout-step gaps listed in the Phase 2-D.2-B
  report. Descriptor Load and rule parsing are not counted as Wire Encode
  success.

Rule-level status counts after this update:

| Engine status | Rules | Meaning |
|---|---:|---|
| Supported | 400 | 380 CONDITIONAL + 2 LENGTH_WIDTH + 2 CONSISTENCY + 8 ELEMENT_LAYOUT (TNAN, IPHC, PayloadContainer layout chain and event-indicator layout) + 5 LENGTH_DERIVATION (TNAN ID lengths, event-indicator length and PayloadContainer entry/optional-IE lengths) + 3 COUNT (event, entry and optional-IE counts) rules whose declared paths execute and have Wire evidence. |
| Partially supported | 412 | 196 ELEMENT_LAYOUT + 25 COUNT + 1 LENGTH_WIDTH + 77 LENGTH_DERIVATION + 113 DELEGATED_STRUCTURE. |
| Unsupported | 18 | 10 PLACEMENT + 8 ALTERNATE_IEI. |
| INCOMPLETE | 3 | 1 ELEMENT_LAYOUT + 2 DELEGATED_STRUCTURE; always fail closed. |

## Phase 2-D.3-A semantic update

- A **message-typed layout FIELD step** is executed by the same element-layout
  or value-field interpreter as any other message value. The child boundary is
  taken from, in order: a declared length source, a contract-fixed value size
  (`wire.value_octets` or equal `nas_ie` value min/max), or the child's own
  self-delimiting layout. A child layout that can consume the remaining parent
  octets is accepted only when the FIELD is terminal in its enclosing layout
  sequence; a non-terminal open-ended child fails with `UNSUPPORTED_RULE`.
  Remaining length is never guessed and `proto.Marshal` is never used.
- **Repeated layout FIELD steps** execute repeated message or scalar elements.
  Message elements use their element layout or contract-fixed value structure;
  scalar elements use the declared per-element width or bit coordinates. Counts
  come from the declared count rule or count source, and a count-less repeated
  FIELD is accepted only when terminal. Zero-length elements are delimited only
  by a declared count; count-less zero-consumption loops fail closed. A decoded
  element count is capped at 65,536, and nested layout depth at 128.
- Child conditions keep the existing scope rules: the current instance,
  ancestors and direct child message instances are visible through the live
  scope stack; each repeated instance gets a fresh message and its own scope.
  A child's own count/length boundaries use the same interpreter for Encode and
  Decode.
- **Formal inventory after this update:** 30 of 64 conditional-block child
  sequences are encode-capable (previously 20) and 5 of 35 layouts have a
  complete encode-capable step sequence (previously 3):
  `R-5GMM-TNAN-INFORMATION-LAYOUT`, `R-IPHC-CONFIGURATION-LAYOUT`,
  `R-SNSSAI-TIME-VALIDITY-RECURRENCE-LAYOUT`,
  `R-5GMM-PAGING-RESTRICTION-LAYOUT` and
  `R-5GMM-SOR-LOCATION-VALIDITY-LAYOUT`. The last two are verified by direct
  layout execution; their enclosing formal messages still lack a complete
  public wire path. The event-notification block of
  `R-5GMM-PAYLOAD-CONTAINER-LAYOUT` is wire-verified through the real
  `DlNasTransport` message (Encode fixed bytes, Decode, byte-identical
  re-Encode).
- **Rules promoted to Supported** only where the complete declared path now
  executes and has wire evidence:
  `R-5GMM-PAYLOAD-CONTAINER-EVENT-LAYOUT`,
  `R-5GMM-PAYLOAD-CONTAINER-EVENT-INDICATOR-LAYOUT`,
  `R-5GMM-PAYLOAD-CONTAINER-EVENT-INDICATOR-LENGTH` and
  `R-5GMM-PAYLOAD-CONTAINER-EVENT-COUNT`. No other rule is promoted.

## Phase 2-D.3-B semantic update

- **Byte-typed layout FIELD steps with bit coordinates** now execute for the
  octet-aligned forms declared by the formal schema:
  - an absolute slice with `bit_octet` and `bit_width`;
  - a sequential fixed-width slice with `bit_width` and no `bit_octet`.
  The caller-supplied bytes must have exactly the declared width. The engine
  rejects shorter or longer values instead of truncating, zero-padding or
  extending them. Surrounding scalar values and fixed/spare bit regions keep
  their own bits and octets.
- A non-octet-aligned start (`bit_msb` other than 8) or a width that is not a
  whole number of octets fails with `UNSUPPORTED_RULE`; the contract does not
  define a byte-slice encoding for those forms.
- Bytes FIELD steps work inside conditional blocks and nested message layouts
  through the same interpreter. The new synthetic fixture
  `testdata/schema/phase2d3b.proto` covers absolute/sequential slices, spare
  bits, surrounding fields, conditional and nested contexts, wrong lengths,
  missing/empty values, truncated input and fixed-bit mismatches.
- **Formal inventory after this update:** 36 of 64 conditional-block child
  sequences and 7 of 35 layouts have a complete encode-capable step sequence.
  The newly complete layouts are
  `R-ETHERNET-CONNECTION-INFORMATION-LAYOUT` and
  `R-MBS-SECURITY-KEYS-SET-LAYOUT` (verified by direct layout execution).
  `R-5GMM-EXT-CAG-ADDITIONAL-INFO-ELEMENT` remained blocked at the end of
  Phase 2-D.3-B because its following-octets length rule spans more than the
  directly following value step; that multi-step length semantics is addressed
  in Phase 2-D.3-C below. No new formal rule is promoted to Supported in this
  phase because no new public formal wire path was added.

## Phase 2-D.3-C semantic update

- **Following-octets length derivation** now measures every octet after the
  length field to the end of the element, including multiple following fields,
  conditional-block content and nested message content. Encode reserves the
  length placeholder, encodes the rest of the element, and fills the value
  after the element is complete. Decode records the declared element end and
  rejects a mismatch instead of consuming unrelated parent octets.
- **Constant length measures** are selected by the declared discriminator cases
  and checked against the following content. **Named-field measures** capture
  the encoded size of a bytes, message, repeated-list or scalar field across
  steps and conditional blocks. The new code covers length-derived scalar
  `FIELD` values with bit coordinates (for example identifier lengths), dynamic
  `LENGTH_WIDTH`, `includes_length_field_itself`, and length nesting across
  elements.
- **Count consistency** is checked after an element has been fully decoded, so
  a count field may precede the list it counts. A count rule may resolve its
  list field in another message instance through the live scope stack (current,
  ancestor or direct child); ambiguous or unreachable instances fail closed and
  an absent reachable child contributes an empty list. The formal
  `R-COUNT-QOSRULE-PACKET-FILTERS` count logic is executable, but the containing
  `R-QOSRULE-LAYOUT` still fails closed on placement, discriminator, oneof and
  INCOMPLETE child capabilities.
- **One-of variants** can use a following/constant element boundary when they
  are the terminal value, which removes the previous `LENGTH_FIELD` followed by
  a variant restriction. Variants that need an enclosing boundary without any
  declared length on that element still fail closed.
- **Review remediation included in this phase:** the may-consume analysis now
  recognizes guaranteed length boundaries and repeated element layouts;
  bare conditional message/fixed-bytes FIELD steps fail closed instead of being
  skipped by Encode only; repeated bytes/string elements enforce octet
  alignment and exact width/8 values; 64-bit repeated scalar widths no longer
  overflow the width check; fixed-width bytes Decode validates declared value
  octets; and the depth/count safety guards retain explicit tests.
- **Formal inventory after this update:** 49 of 64 conditional-block child
  sequences and 22 of 35 layouts are statically encode-capable. Newly complete
  layouts include
  `R-5GMM-EXT-CAG-ADDITIONAL-INFO-ELEMENT`,
  `R-5GMM-EXT-CAG-ENTRY-ELEMENT`,
  `R-5GMM-EXTENDED-REJECTED-NSSAI-ENTRY-LAYOUT`,
  `R-5GMM-EXTENDED-REJECTED-NSSAI-PARTIAL-LIST-LAYOUT`,
  `R-5GMM-MAPPED-NSSAI-CONTENT-LAYOUT`,
  `R-5GMM-NSAG-SNSSAI-ELEMENT`,
  `R-5GMM-ODACD-SNSSAI-VALUE-LAYOUT`,
  `R-5GMM-PAYLOAD-CONTAINER-LAYOUT`,
  `R-5GMM-REJECTED-NSSAI-ENTRY-LAYOUT`,
  `R-5GMM-SOR-PLMN-LIST-LAYOUT`,
  `R-5GMM-SOR-SNPN-SI-LAYOUT`,
  `R-MBS-TMGI-SESSION-ID-LAYOUT`,
  `R-PROTOCOL-DESCRIPTION-ENTRY-LAYOUT`,
  `R-RECEIVED-MBS-INFORMATION-LAYOUT` and
  `R-SNSSAI-TIME-VALIDITY-WINDOW-LAYOUT`.
  `R-5GMM-PAYLOAD-CONTAINER-LAYOUT` is now wire-verified through the public
  `DlNasTransport` multiple-payloads path; the SNSSAI window and ext-CAG
  additional-info layouts are verified by direct formal layout execution.
  Other complete layouts remain statically capable but have no public wire path
  yet.
- **Rules promoted to Supported in this phase (all with public wire evidence):**
  `R-5GMM-PAYLOAD-CONTAINER-LAYOUT`,
  `R-5GMM-PAYLOAD-CONTAINER-MULTIPLE-LAYOUT`,
  `R-5GMM-PAYLOAD-CONTAINER-ENTRY-LAYOUT`,
  `R-5GMM-PAYLOAD-CONTAINER-OPTIONAL-IE-LAYOUT`,
  `R-5GMM-PAYLOAD-CONTAINER-ENTRY-COUNT`,
  `R-5GMM-PAYLOAD-CONTAINER-OPTIONAL-IE-COUNT`,
  `R-5GMM-PAYLOAD-CONTAINER-ENTRY-LENGTH` and
  `R-5GMM-PAYLOAD-CONTAINER-OPTIONAL-IE-LENGTH`. No other rule is promoted.

## Phase 2-D.4 semantic update

- **Self-referential conditional blocks have a documented Decode ordering.**
  A conditional block whose presence rule reads fields produced by that same
  block cannot be decided before its body. For a terminal block, Decode now:
  1. evaluates the condition using the fields available before the block;
  2. if it is false and the element still has octets, decodes the block body
     bounded by the element end (the same rule as any other block);
  3. re-evaluates the condition with the decoded fields and requires it to
     hold; a still-false condition fails closed with `CONDITION_VIOLATION`.
  If no element octets remain, the block is skipped and the shared field-level
  condition walker still rejects missing or contradictory presence.
- The fallback is limited to terminal blocks whose rule actually references a
  field inside the block. Non-terminal self-referential blocks keep the
  existing fail-closed evaluation order; no speculative body is decoded when
  later layout steps could claim the octets.
- `R-IPHC-CONFIGURATION-LAYOUT` now round-trips both branches through
  `PduSessionModificationCommand`: the additional-parameters-absent wire and
  the block-present wire both Decode and re-Encode. The former
  `TRAILING_OCTETS` decode blocker is removed.
- **Rule promoted to Supported in this phase (public wire evidence):**
  `R-IPHC-CONFIGURATION-LAYOUT`. The enclosing `R-IPHC-ADDITIONAL-PARAMETERS`
  condition rule was already Supported and is now exercised on both Encode and
  Decode.

## Phase 2-D.5 semantic update

- **One-of member selection is generic.** Decode resolves a member by (1) a
  numeric discriminator read by a preceding `DISCRIMINATOR_OCTET` step,
  (2) a numeric discriminator compared with its declared source, (3) a member's
  conditional-presence rule evaluated through live scopes, or (4) a fallback
  member protected by a known delegated boundary. Source kinds are resolved by
  their declaration: sibling field, embedded IEI/sibling field, ancestor field
  through the live scope stack, or wire-type octet. Implicit-presence scalar
  source values, including zero, are readable; unknown source kinds fail closed.
  Ambiguous matches fail with `ONEOF_SELECTION`.
- **One-of member representations** now include message members (layout, fixed
  value size or value-plan members), bytes members (octet-aligned fixed width or
  terminal unframed bytes) and scalar bit-coordinate members (enum, bool and
  integers). Encode and Decode use the same field-level-or-message-level layout
  resolution.
- **Terminal variants no longer require an internal length field.** The element
  value limit frames a terminal member when no named length is present.
  Non-terminal open-ended members still require a named length or a bounded
  member; a following-octets element end is not treated as a per-member
  boundary.
- **`DISCRIMINATOR_OCTET` executes** in both directions. Encode writes the
  selected member's discriminator value in the declared octet width; Decode
  carries the read value to the following one-of variant. A discriminator that
  matches no member/fallback fails with `ONEOF_SELECTION`; a discriminator not
  consumed by the element fails when the element ends.
- **Condition value semantics** now read an implicit-presence proto3 scalar's
  default zero value for `FIELD_VALUE`; explicit presence is still the
  `FIELD_PRESENCE` policy. This is required for zero-valued type selectors such
  as `protection_scheme_id = NULL_SCHEME`.
- **Delegated framing of layout bytes fields** checks the declared delegated
  rule's executability. Known-boundary delegated bytes are preserved; unknown
  or INCOMPLETE boundaries fail closed. The layout-level `DELEGATED_PAYLOAD`
  step kind has no formal instances and remains unsupported.
- **Formal inventory after this update:** 47 of 64 conditional-block child
  sequences and 22 of 35 layouts are statically encode-capable. The corrected
  model evaluates block capability in the true enclosing tail context and treats
  a one-of variant as consuming if any member can consume remaining octets. The
  earlier 51/64 and 23/35 counts, and the CIPHERING/IPv4v6/IPv6 block claims,
  are withdrawn. The direct TAI-list partial one-of test covers a single branch,
  not the full TAI-list container. These are static encode-capability results;
  Decode roundtrip is separately verified only where stated.
- **Direct formal layout tests added:** packet-filter-component discriminator
  octets (match-all, IPv4 address/mask and unknown discriminator),
  condition-selected SOR container one-ofs with scalar bit flags and a message
  payload, SUCI-IMSI condition-selected bytes output, and a TAI-list partial
  condition-selected message one-of with nested PLMN/TAC fields. The review
  follow-up added LP-WUSPS zero-valued sibling discriminator coverage and a
  Non3gppDevice ancestor-source roundtrip.
- **No rule is promoted in this phase.** The new capabilities have direct
  formal layout verification but no new public NAS wire path. Rule totals stay
  `SUPPORTED 400 / PARTIAL 412 / UNSUPPORTED 18 / SCHEMA_INCOMPLETE 3`.

## Round 2 — sequential derived count fields

- Count-derived scalar FIELD steps with no `bit_octet` now execute when their
  declared width is a whole number of octets (1..8) and their MSB is
  octet-aligned. Encode derives the count from the repeated list; Decode reads
  the sequential value and validates it after the element is complete. Other
  widths fail closed.
- The public `PduSessionModificationRequest` wire exercises
  `Non3gppDeviceInformation`, `Non3gppDevice`, `Ipv4ConnectionInformation`, the
  two IPv4 conditional blocks, the derived port-range count and the port-range
  list. Fixed public wire:
  `2e0101c97c000f010d02aabb03c00002010101020304`.
- Promoted rules: `R-COUNT-NON-3GPP-IPV4-PORT-RANGES`,
  `R-IPV4-CONNECTION-INFORMATION-LAYOUT`, `R-LENGTH-NON-3GPP-DEVICE`,
  `R-LENGTH-NON-3GPP-DEVICE-ID` and
  `R-NON-3GPP-DEVICE-PORT-RANGE-ELEMENT`.
- `R-NON-3GPP-DEVICE-INFORMATION-LAYOUT` and `R-NON-3GPP-DEVICE-LAYOUT` remained
  Partial at the end of Round 2: their IPv4 branch was public-wire verified,
  but the IPv6/IPv4v6 connection branches still relied on the non-terminal
  open-ended IPv6 address/prefix one-of. Both were promoted to Supported in
  Round 3 after the fixed value-plan boundary work.
- Rule totals: `SUPPORTED 405 / PARTIAL 407 / UNSUPPORTED 18 /
  SCHEMA_INCOMPLETE 3`.
- Capability inventory: **23/35** complete conditional-block layouts and
  **51/64** conditional-block child sequences. The newly complete layout is
  `R-IPV4-CONNECTION-INFORMATION-LAYOUT`; the IPv4 port-range block and the
  IPv4v6/IPv6 port-range blocks are newly capable. The earlier D.5 overclaims
  for the IPv4v6/IPv6 address-or-prefix blocks and the CIPHERING container
  remain withdrawn.
- Formal public-wire-verified conditional blocks: the D.2-B baseline counted
  four; PayloadContainer event-notification and multiple-payloads were added in
  D.3, and the two IPv4 connection blocks in this round, for **8/64**.

## Round 3 — fixed value-plan boundaries and IPv6/IPv4v6 connection paths

- The non-terminal IPv6 address/prefix one-of member `Ipv6AddressAndPrefix` is
  now bounded by generic fixed-value-plan inference. The message has no layout
  and no fixed-size metadata, but its fields declare a 16-octet address and a
  1-octet prefix length for 17 fixed octets. `fixedValuePlanOctets` only infers
  a size for nested messages whose fields are all explicit wire fields with
  fixed bit coordinates and are free of conditions, counts, lengths, presence
  and variable fields; `deriveValueOctets` materializes that fixed size. This
  unblocks the non-terminal one-of and the port-range blocks after it.
- Direct formal layouts cover the IPv6 connection layout (address/prefix,
  prefix length 0 and 64, zero/one port range) and the IPv4v6 connection layout
  (IPv4 address on/off, IPv6 address/prefix on/off, one/two port ranges).
- Public `PduSessionModificationRequest` wires cover IPv6 address plus port
  range, IPv6 prefix with length 0, IPv4v6 address and prefix plus both port
  ranges, Ethernet with and without VLAN tag, and a two-device Ethernet
  `Non3gppDeviceInformation`. The Round 2 IPv4 public path completes all four
  non-3GPP connection variants and the repeated device list.
- Promoted rules: `R-IPV6-CONNECTION-INFORMATION-LAYOUT`,
  `R-IPV4V6-CONNECTION-INFORMATION-LAYOUT`,
  `R-ETHERNET-CONNECTION-INFORMATION-LAYOUT`,
  `R-COUNT-NON-3GPP-IPV6-PORT-RANGES`,
  `R-COUNT-NON-3GPP-IPV4V6-IPV4-PORT-RANGES`,
  `R-COUNT-NON-3GPP-IPV4V6-IPV6-PORT-RANGES`,
  `R-NON-3GPP-DEVICE-LAYOUT` and
  `R-NON-3GPP-DEVICE-INFORMATION-LAYOUT`.
- Rule totals: `SUPPORTED 413 / PARTIAL 399 / UNSUPPORTED 18 /
  SCHEMA_INCOMPLETE 3`.
- Capability inventory: **25/35** complete conditional-block layouts and
  **53/64** conditional-block child sequences. The newly complete layouts are
  `R-IPV4V6-CONNECTION-INFORMATION-LAYOUT` and
  `R-IPV6-CONNECTION-INFORMATION-LAYOUT`; the new capable blocks are their
  `ipv6-address-or-prefix-block` steps. Formal public-wire-verified conditional
  blocks: **15/64**.
- Independent review (`reviewer-round3`) returned GO with no HIGH findings,
  enumerated 32 qualifying fixed value-plan messages, and confirmed all eight
  promotions and every expected public wire. The review's latent fixed-region
  and synthetic-fixture LOW items were handled in commit `3c238fc`; see
  [phase2d3-round3-fixed-value-plan.md](phase2d3-round3-fixed-value-plan.md).

## Round 4 — value structures, derived lengths and the Remote UE report path

- Value-plan (non-layout) messages now support real one-of groups with
  message/bytes/scalar members, non-repeated message fields, terminal unframed
  UTF-8 strings and bytes, condition-aware decoding, and message-value
  `value_min_octets`/`value_max_octets` validation. Conditional one-of member
  FIELD steps in element layouts execute; the previously blocking value
  structures for the Remote UE chain are covered.
- Value-plan length-derived scalars now support following-octets and constant
  measures on explicit, octet-aligned bit coordinates of at most eight octets.
  Encoding reserves the length field, ignores the caller placeholder, derives
  the value after the complete value is sized, and writes/range-checks it.
  Decode requires the length field to be read and validates the declared end
  against the complete value. Named-field, dynamic-width and non-octet-aligned
  length measures remain fail-closed in value plans.
- Condition-false bit-coordinate value fields are skipped only after checking
  that bits not covered by another decoded field or a declared fixed region are
  zero; uncovered non-zero bits fail with `CONDITION_VIOLATION`. The value-plan
  bytes cursor advances after absolute bit-coordinate bytes, and nested layouts
  with a named length may consume the remaining parent octets in Encode just as
  they do in Decode.
- Public evidence: the two OxiRush real samples
  `ServiceLevelAuthenticationCommand` and `ServiceLevelAuthenticationComplete`
  (type 0x10 device ID only), and formal public `RemoteUeReport` wires for a NAI
  context with HPLMN absent
  (`2e0101da760010010e0103616263090a00000101020304`) and a 64-bit PRUK context
  with HPLMN present
  (`2e0101da760018011609080102030405060708090a00000101020304010203`).
  No public Service-level-AA context is claimed beyond the known 0x10 parameter.
- Promoted rules (11): `R-REMOTE-UE-CONTEXT-LIST-LAYOUT`,
  `R-REMOTE-UE-CONTEXT-LAYOUT`, `R-REMOTE-UE-ID-LAYOUT`,
  `R-REMOTE-UE-PROTOCOL-AND-ADDRESS-INFORMATION-LAYOUT`,
  `R-COUNT-REMOTE-UE-CONTEXTS`, `R-LENGTH-REMOTE-UE-CONTEXT`,
  `R-LENGTH-REMOTE-UE-ID`, `R-LENGTH-MBS-TAI-LIST`,
  `R-LENGTH-NR-CGI-LIST-CONTENTS`, `R-LENGTH-ECS-FQDN` and
  `R-LENGTH-ECS-SUPPORTED-PLMN-INFORMATION`.
- Kept Partial: `R-LENGTH-ECS-SUPPORTED-PLMNS-LIST`,
  `R-LENGTH-RTP-PAYLOAD-INFORMATION-LIST`, `R-LENGTH-MAPPED-EPS-CONTEXT`
  (generic support, no targeted evidence); Service-level-AA/QoS/N3QAI parameter
  and container layouts with the unselectable `unknown` one-of member; the QoS
  rule layouts with placement/discriminator/delegated-child blockers; value-plan
  named/width/non-octet length measures; TAI-list containers, PLACEMENT,
  ALTERNATE_IEI and the three SCHEMA_INCOMPLETE rules.
- Rule totals: `SUPPORTED 424 / PARTIAL 388 / UNSUPPORTED 18 /
  SCHEMA_INCOMPLETE 3`.
- Capability inventory: the static conditional-block model remains **25/35**
  complete layouts and **53/64** child sequences. The public RemoteUeReport
  wires execute the complete `R-REMOTE-UE-CONTEXT-LAYOUT`, including both states
  of its `hplmn-id` conditional block; formal public-wire-verified conditional
  blocks are **16/64**. Formal message types with public wire evidence are
  **22/58** (19 real-vector types plus formal-only `DlNasTransport`,
  `PduSessionModificationCommand` and `RemoteUeReport`).
- Independent reviews: `reviewer-round4a` returned GO on `dff834d` with one
  MEDIUM (condition-false bit coverage) and LOW items; `reviewer-round4b`
  returned GO on `e9eb501` with one MEDIUM (missing length-field validation) and
  LOW items. Commit `0ed9bc8` closes both MEDIUMs and adds the PRUK/HPLMN public
  case; `reviewer-round4fix` verifies that commit. See
  [phase2d3-round4-value-structure.md](phase2d3-round4-value-structure.md).

## Round 5 — legacy alternate IEI acceptance

- The engine now accepts the eight declared legacy alternate IEI codepoints
  through the generic `ALTERNATE_IEI` rule path. On Decode, the resolved rule's
  message type code/name, primary IEI, alternate IEI and IEI width must match
  the current message and field; an occurrence is decoded through the primary
  field's framing, conditional-presence, value-bound and duplicate-IE logic.
  A primary plus alternate occurrence of a non-repeatable field fails as
  `DUPLICATE_IE`; unknown or out-of-message codepoints remain `UNKNOWN_IEI`.
- Encode remains canonical: it emits only the primary codepoint. A legacy
  alternate wire therefore re-encodes to the primary wire by design; this is
  not a byte-identical round trip for legacy inputs. Load-time validation rejects
  alternate/primary or alternate/alternate IEI collisions and mismatched
  alternate rule payloads.
- Tests cover the synthetic alternate fixture, all eight formal rules in the
  five declared messages (`PduSessionModificationRequest`,
  `PduSessionModificationCommand`, `RegistrationReject`, `ServiceReject`,
  `DeregistrationRequestUeTerminated`), canonical re-encode, duplicate
  primary/alternate use, malformed alternate values, out-of-message codepoints,
  a load-time IEI collision and alternate-rule metadata mismatches. The
  registration/service/deregistration tests use a single-partial-list TAI list
  and the request/command tests use a one-entry mapped EPS context; no external
  vector in the available corpus carries these alternate codepoints.
- Promoted rules (8): `R-MAPPED-EPS-LEGACY-IEI-7F`,
  `R-MODCMD-MAPPED-EPS-LEGACY-IEI-7F`,
  `R-REGREJ-FORBIDDEN-TAIS-ROAMING-LEGACY-IEI-3B`,
  `R-REGREJ-FORBIDDEN-TAIS-REGIONAL-LEGACY-IEI-3C`,
  `R-DEREGREQTERM-FORBIDDEN-TAIS-ROAMING-LEGACY-IEI-3B`,
  `R-DEREGREQTERM-FORBIDDEN-TAIS-REGIONAL-LEGACY-IEI-3C`,
  `R-SERVICEREJ-FORBIDDEN-TAIS-ROAMING-LEGACY-IEI-3B` and
  `R-SERVICEREJ-FORBIDDEN-TAIS-REGIONAL-LEGACY-IEI-3C`.
- Rule totals: `SUPPORTED 432 / PARTIAL 388 / UNSUPPORTED 10 /
  SCHEMA_INCOMPLETE 3`. The unsupported rules are now the ten `PLACEMENT`
  rules. The static conditional-block model remains **25/35** complete layouts
  and **53/64** child sequences; formal public-wire-verified conditional blocks
  remain **16/64** and formal messages with public wire evidence remain
  **22/58**. The corpus result is unchanged at 48 MATCH / 304 DECODE / 56
  ENCODE / 0 DIFF (unique 22 / 230 / 47 / 0).
- Independent review (`reviewer-round5`) returned GO on the `1b6ab28` code
  commit with no HIGH or MEDIUM code findings. It raised a HIGH process finding
  about preemptive GO wording in the then-uncommitted draft documentation
  (corrected before commit) and LOW notes on test coverage, the one-element
  TAI-list header code, and residual 4-bit/8-bit alternate ambiguity; see
  [phase2d3-round5-alternate-iei.md](phase2d3-round5-alternate-iei.md). The
  review-fix commit is `3b5a54d` (non-optional alternate metadata rejection and
  additional negative tests), followed by `90fcce9` (nested non-NAS alternate
  metadata rejection and decoder-only test). `reviewer-round5fix` returned GO on
  `3b5a54d` with no HIGH or MEDIUM code findings; its LOW nested-metadata and
  decoder-only test findings are addressed by `90fcce9`.

## Round 6 — type 1 shared discriminator octet

- The engine now executes the `LENGTH_WIDTH NONE` case on a layout length field
  when the immediately following oneof step declares
  `shares_discriminator_octet`. The length field is skipped, the discriminator
  field carries the embedded type 1 IEI in its high bits and the selected
  member's declared `value_bits` value in its low bits, and the member value is
  not emitted as separate bytes. On Decode the type field is normalized so the
  length-width rule selects NONE and the oneof selection and condition walk see
  the embedded IEI; on Encode the selected member value is merged into the
  discriminator octet. The resolver supports candidate overrides during Decode.
- The supported shape is a sibling discriminator field in the current message,
  a type 1 member whose child message declares `value_bits`, and a length-width
  rule with a NONE case. Unsupported sharing shapes fail closed; a preceding
  length width rule that may select NONE with an unusable sharing shape is
  rejected before raw length-width resolution.
- Tests cover `ServiceLevelAuthenticationCommand` with a type 0x0A pending
  indication (true, false and multiple type 1 parameters mixed with a normal
  type 0x10 length-prefixed parameter), malformed bare 0x0A rejection, a
  type 1 parameter carrying a length field, and a cleared `value_bits` shape that
  must fail closed. Expected wires: true `2e0000d80006a11003414243`, false
  `2e0000d80006a01003414243`, multiple
  `2e0000d80007a1a11003414243`.
- Promoted rules (2): `R-SERVICE-LEVEL-AA-PARAMETER-LENGTH-WIDTH` and
  `R-LENGTH-SERVICE-LEVEL-AA-PARAMETER`. `R-SERVICE-LEVEL-AA-PARAMETER-LAYOUT`
  and `R-SERVICE-LEVEL-AA-CONTAINER-LAYOUT` remain Partial because the unknown
  oneof fallback member is still unselectable. Other
  `shares_discriminator_octet` shapes without a preceding LENGTH_WIDTH NONE
  step (for example the CIoT small data container) remain outside this
  mechanism and keep their prior Partial status.
- Rule totals: `SUPPORTED 434 / PARTIAL 386 / UNSUPPORTED 10 /
  SCHEMA_INCOMPLETE 3`. The static model and public counts are unchanged:
  **25/35** complete layouts, **53/64** child sequences, **16/64**
  public-wire-tested blocks and **22/58** messages. Corpus remains
  48 MATCH / 304 DECODE / 56 ENCODE / 0 DIFF (unique 22/230/47/0).
- Independent review: `reviewer-round6` returned GO on `1848ab6`, confirmed both
  promotions and the 434/386/10/3 totals, and raised a MEDIUM fail-closed gap
  for an unsupported sharing shape. Follow-up commit `9f60494` closes that gap
  and adds the guard tests; `reviewer-round6` verified `9f60494` with GO and no
  new HIGH or MEDIUM findings.

## Coverage readiness by kind

| Rule kind | Rules | Engine status in this round | Next step |
|---|---:|---|---|
| CONDITIONAL | 380 | Supported for CONTEXT_FLAG, FIELD_VALUE, FIELD_PRESENCE, MESSAGE_DIRECTION and all_of/any_of/not; field references resolve in the current, ancestor and direct-child message scopes; context keys remain caller-supplied; sequence operands remain explicitly unsupported. | Add sequence operands only with an explicit sequence context API. |
| ELEMENT_LAYOUT | 205 | 19 Supported (the prior TNAN/IPHC/PayloadContainer/event-indicator set, `R-IPV4-CONNECTION-INFORMATION-LAYOUT`, `R-NON-3GPP-DEVICE-PORT-RANGE-ELEMENT`, the Round 3 `R-IPV6-CONNECTION-INFORMATION-LAYOUT`, `R-IPV4V6-CONNECTION-INFORMATION-LAYOUT`, `R-ETHERNET-CONNECTION-INFORMATION-LAYOUT`, `R-NON-3GPP-DEVICE-LAYOUT` and `R-NON-3GPP-DEVICE-INFORMATION-LAYOUT`, and the Round 4 `R-REMOTE-UE-CONTEXT-LIST-LAYOUT`, `R-REMOTE-UE-CONTEXT-LAYOUT`, `R-REMOTE-UE-ID-LAYOUT` and `R-REMOTE-UE-PROTOCOL-AND-ADDRESS-INFORMATION-LAYOUT`) + 185 Partial + 1 INCOMPLETE. Executed: FIELD (scalar bit coordinates, unframed bytes, octet-aligned fixed bytes, length-derived scalar fields, sequential count-derived scalar fields, singular message and repeated message/scalar elements with contract boundaries), LENGTH_FIELD (following-octets, named-field and discriminator-selected constant measures, dynamic width, oneof/bytes/message/steps after the length field), ONE_OF_VARIANT (message/bytes/scalar members selected by discriminator, condition or delegated fallback; fixed value-plan members are bounded and terminal members may use the element value limit; type 1 shared-discriminator values after a LENGTH_WIDTH NONE step), DISCRIMINATOR_OCTET, REPEATED_ELEMENT (ELEMENT_COUNT, CONTAINER_END and NEXT_MARKER), CONDITIONAL_BLOCK (Decode and Encode, recursive, including terminal self-referential Decode ordering), FIXED_OCTETS, END. Not executed: DELEGATED_PAYLOAD, unknown/untyped one-of fallback members such as the ServiceLevelAA `unknown` member, other `shares_discriminator_octet` shapes without a preceding LENGTH_WIDTH NONE step (for example the CIoT small data container), truly open-ended non-terminal members without a named length, placement-positioned fields, and named-field/dynamic-width/non-octet length measures inside value-plan messages. | Complete TAI-list containers, the residual unknown one-of fallback, other shared-octet shapes, named-field value-plan lengths and placement. |
| PLACEMENT | 10 | Unsupported; referenced operations fail closed. | Round 2: implement PLACEMENT. |
| LENGTH_WIDTH | 3 | 3 Supported (the EPCO protocol-option and container width rules and `R-SERVICE-LEVEL-AA-PARAMETER-LENGTH-WIDTH`, including its type 1 `NONE`/shared-discriminator case) + 0 Partial. | — |
| ALTERNATE_IEI | 8 | 8 Supported (all eight declared legacy alternate codepoints are accepted on Decode only in their declared messages and canonicalized to the primary codepoint on Encode; unknown or out-of-message codepoints remain `UNKNOWN_IEI`). | — |
| COUNT | 28 | 8 Supported (the PayloadContainer event, entry and optional-IE counts, `R-COUNT-NON-3GPP-IPV4-PORT-RANGES`, the Round 3 `R-COUNT-NON-3GPP-IPV6-PORT-RANGES`, `R-COUNT-NON-3GPP-IPV4V6-IPV4-PORT-RANGES` and `R-COUNT-NON-3GPP-IPV4V6-IPV6-PORT-RANGES`, and the Round 4 `R-COUNT-REMOTE-UE-CONTEXTS`, all wire-verified) + 20 Partial. Constant, same-message and live-scope cross-message list-field ENCODED_ELEMENT_COUNT execute; count fields are validated after the element is decoded so a count may precede its list. | Implement other count sources only when a formal rule requires them. |
| LENGTH_DERIVATION | 82 | 14 Supported (TNAN ID lengths, event-indicator length and PayloadContainer entry/optional-IE lengths, `R-LENGTH-NON-3GPP-DEVICE` and `R-LENGTH-NON-3GPP-DEVICE-ID`, the Round 4 `R-LENGTH-REMOTE-UE-CONTEXT`, `R-LENGTH-REMOTE-UE-ID`, `R-LENGTH-MBS-TAI-LIST`, `R-LENGTH-NR-CGI-LIST-CONTENTS`, `R-LENGTH-ECS-FQDN` and `R-LENGTH-ECS-SUPPORTED-PLMN-INFORMATION`, and the Round 6 `R-LENGTH-SERVICE-LEVEL-AA-PARAMETER`, all wire-verified) + 68 Partial. Following-octets, named-field and discriminator-selected constant measures execute; named measurement covers bytes, message, repeated-list and scalar octet spans; length nesting, dynamic LENGTH_WIDTH and includes-length-field-itself are handled. Value-plan following/constant lengths on explicit octet-aligned bit coordinates execute; value-plan named/width/non-octet measures fail closed. Cross-message length references remain unsupported. | Implement cross-message length references and value-plan named/dynamic measures. |
| CONSISTENCY | 2 | Supported: generic MUTUAL_EXCLUSION and SEQUENCE_PAIRING (one-to-one, adjacent) validators; PRESENCE_PAIRING and unknown kinds fail closed. | Implement PRESENCE_PAIRING if a formal rule declares it. |
| DELEGATED_STRUCTURE | 115 | 113 Partial (known-boundary framing is available; unknown boundaries fail closed) + 2 INCOMPLETE (`R-5GMM-SOR-GAD-SHAPE-DESCRIPTION`, `R-DELEGATED-UNKNOWN-PACKET-FILTER-COMPONENT`). | Resolve the two declared schema gaps externally; keep INCOMPLETE rules fail-closed. |

Audit counts from the same metadata:

- Layout rules containing a CONDITIONAL_BLOCK step: 35 (64 block steps, 56 distinct conditional rules). Conditional-block encode is implemented. The D.5 review corrected the model to 47 block child sequences and 22 complete layouts; Round 2 raised it to 51 and 23; Round 3 raises it to 53 block child sequences and 25 complete layouts. The newly complete layouts are `R-IPV4-CONNECTION-INFORMATION-LAYOUT` (Round 2), `R-IPV4V6-CONNECTION-INFORMATION-LAYOUT` and `R-IPV6-CONNECTION-INFORMATION-LAYOUT` (Round 3); the new capable blocks are the two `ipv6-address-or-prefix-block` steps. The earlier D.5 claims for the IPv4v6/IPv6 address-or-prefix blocks and the CIPHERING container were withdrawn when the model was corrected; Round 3 re-establishes the two IPv6 address-or-prefix blocks through fixed value-plan boundaries and public-wire evidence, while the CIPHERING container claim remains withdrawn. Round 4 leaves the static model at 53 block child sequences and 25 complete layouts; the public RemoteUeReport wires execute the complete `R-REMOTE-UE-CONTEXT-LAYOUT` including both states of its `hplmn-id` block, and formal public-wire-verified conditional blocks are **16/64**. The static model remains conservative about named-length-bounded nested layouts. See the per-layout and per-block inventory in [phase2d2b-conditional-block-encode.md](phase2d2b-conditional-block-encode.md) for the Phase 2-D.2-B baseline, [phase2d3a-message-repeated-fields.md](phase2d3a-message-repeated-fields.md) for Phase 2-D.3-A, [phase2d3b-bytes-bit-coordinates.md](phase2d3b-bytes-bit-coordinates.md) for Phase 2-D.3-B, [phase2d3c-length-count-derivation.md](phase2d3c-length-count-derivation.md) for Phase 2-D.3-C, [phase2d3d-iphc-self-reference.md](phase2d3d-iphc-self-reference.md) for Phase 2-D.4, [phase2d3e-oneof-discriminator.md](phase2d3e-oneof-discriminator.md) for Phase 2-D.5, [phase2d3c-round2-sequential-counts.md](phase2d3c-round2-sequential-counts.md) for Round 2, [phase2d3-round3-fixed-value-plan.md](phase2d3-round3-fixed-value-plan.md) for Round 3 and [phase2d3-round4-value-structure.md](phase2d3-round4-value-structure.md) for Round 4.
- Layout rules containing a DISCRIMINATOR_OCTET step: 1 (executed in both directions after Phase 2-D.5); containing NEXT_MARKER termination: 1 (executed); containing DELEGATED_PAYLOAD: 0.
- Length-derivation rules with a LENGTH_WIDTH dependency: 3.
- Fields declaring length_width_rule_id: 3.
- Count rules with a cross-message list field: 1; its list-field resolution now executes through the live scope stack, while the containing QosRule layout remains blocked by other layout capabilities.
- Delegated rules with boundary_known=false: 2; INCOMPLETE delegated/element-layout rules: 3.
- Alternate-IEI rules: 8 executable; five messages declare legacy alternate codepoints (0x3B, 0x3C and 0x7F); no primary/alternate or alternate/alternate IEI collision exists in the formal schema.
- Type 1 shared discriminator octets: 1 `LENGTH_WIDTH` NONE case and 1 layout oneof step governed by the preceding length-width rule; the pending-indication child declares `value_bits` 4. The second formal `shares_discriminator_octet` step (CIoT small data container) has no preceding LENGTH_WIDTH NONE case and remains outside this mechanism.
- Condition operand occurrences in the full registry: NAS_CONDITION_OPERAND_KIND_CONTEXT_FLAG ×258, NAS_CONDITION_OPERAND_KIND_FIELD_VALUE ×242, NAS_CONDITION_OPERAND_KIND_FIELD_PRESENCE ×27, NAS_CONDITION_OPERAND_KIND_MESSAGE_DIRECTION ×2.
- Number of layout rules containing each step kind: NAS_LAYOUT_STEP_KIND_FIELD ×162, NAS_LAYOUT_STEP_KIND_LENGTH_FIELD ×71, NAS_LAYOUT_STEP_KIND_DISCRIMINATOR_OCTET ×1, NAS_LAYOUT_STEP_KIND_ONE_OF_VARIANT ×25, NAS_LAYOUT_STEP_KIND_REPEATED_ELEMENT ×76, NAS_LAYOUT_STEP_KIND_CONDITIONAL_BLOCK ×35, NAS_LAYOUT_STEP_KIND_END ×205.
- Number of layout rules containing each termination kind: NAS_LAYOUT_TERMINATION_CONTAINER_END ×52, NAS_LAYOUT_TERMINATION_ELEMENT_COUNT ×24, NAS_LAYOUT_TERMINATION_NEXT_MARKER ×1.

## Per-rule matrix

| Rule ID | Kind | Readiness | Current implementation | Referenced by full schema | Next step |
|---|---|---|---|---|---|
| `R-5GMM-CAG-ENTRY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-CAG-ENTRY-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-CAG-ID-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-CAG-INFORMATION-LIST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-CIOT-ADDITIONAL-INFORMATION-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-CIOT-CONTAINER-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-CIOT-CONTROL-PLANE-USER-DATA-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-CIOT-DATA-TYPE-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-CIOT-LOCATION-SERVICES-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-CIOT-SMS-DATA-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-CIPHERING-DATA-SET-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: the TAI-list child partial one-of is directly tested, but the container's repeated open-ended partial-list elements are not counted as completely encodable; no public wire path yet | yes | Reach a public wire path and resolve repeated-container boundaries. |
| `R-5GMM-CIPHERING-DATA-SET-TAIS-LIST-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-CIPHERING-DATA-SET-TAIS-LIST-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-CIPHERING-DATA-SET-TRAILER` | PLACEMENT | EXECUTABLE | Unsupported | yes | Round 2: implement PLACEMENT. |
| `R-5GMM-CIPHERING-DATA-SET-VALIDITY-START-TIME` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-CIPHERING-KEY-DATA-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-DISASTER-PLMN-LIST-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-EXT-CAG-ADDITIONAL-INFO-CONTENTS-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-EXT-CAG-ADDITIONAL-INFO-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: complete step sequence executes (direct formal layout test); no public wire path yet | yes | Reach a public wire path. |
| `R-5GMM-EXT-CAG-ADDITIONAL-INFO-LIST-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-EXT-CAG-ADDITIONAL-INFO-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-EXT-CAG-CAG-ID-DELEGATED` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-EXT-CAG-CAG-ID-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-EXT-CAG-COUNT-TIME-PERIODS` | COUNT | EXECUTABLE | Partial: same-message count | yes | — |
| `R-5GMM-EXT-CAG-ENTRY-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: complete step sequence executable per the capability model; no public wire path yet | yes | Reach a public wire path. |
| `R-5GMM-EXT-CAG-ENTRY-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-EXT-CAG-ENTRY-TRAILERS` | PLACEMENT | EXECUTABLE | Unsupported | yes | Round 2: implement PLACEMENT. |
| `R-5GMM-EXT-CAG-LCI-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-EXT-CAG-LCI-LENGTH-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-EXT-CAG-TIME-PERIOD-DELEGATED` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-EXT-CAG-TIME-PERIOD-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-EXT-CAG-TIME-VALIDITY-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-EXT-CAG-TIME-VALIDITY-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-EXT-LADN-DNN-VALUE-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-EXT-LADN-ENTRY-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-EXT-LADN-ENTRY-TRAILERS` | PLACEMENT | EXECUTABLE | Unsupported | yes | Round 2: implement PLACEMENT. |
| `R-5GMM-EXT-LADN-SNSSAI-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-EXT-LADN-TAI-LIST-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-EXTENDED-REJECTED-NSSAI-BACK-OFF-TIMER-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-EXTENDED-REJECTED-NSSAI-ENTRY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: complete step sequence executable per the capability model; no public wire path yet | yes | Reach a public wire path. |
| `R-5GMM-EXTENDED-REJECTED-NSSAI-ENTRY-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-EXTENDED-REJECTED-NSSAI-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-EXTENDED-REJECTED-NSSAI-MAPPED-SD-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-EXTENDED-REJECTED-NSSAI-MAPPED-SST-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-EXTENDED-REJECTED-NSSAI-PARTIAL-LIST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: complete step sequence executable per the capability model; no public wire path yet | yes | Reach a public wire path. |
| `R-5GMM-EXTENDED-REJECTED-NSSAI-SD-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-LADN-DNN-VALUE-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-LADN-DNN-VALUE-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-LADN-INDICATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-LADN-INFORMATION-DNN-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-LADN-INFORMATION-ENTRY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-LADN-INFORMATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-LADN-INFORMATION-TAI-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-LADN-INFORMATION-TAI-TRAILER` | PLACEMENT | EXECUTABLE | Unsupported | yes | Round 2: implement PLACEMENT. |
| `R-5GMM-MAPPED-NSSAI-CONTENT-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: complete step sequence executable per the capability model; no public wire path yet | yes | Reach a public wire path. |
| `R-5GMM-MAPPED-NSSAI-CONTENT-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-MAPPED-NSSAI-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-MAPPED-NSSAI-SD-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-MOBILE-IDENTITY-OCTET1-BITS` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-MOBILE-IDENTITY-SCHEME-OUTPUT-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-MOBILE-IDENTITY-SUCI-IMSI-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: full layout executes with the condition-selected msin_digits bytes branch (direct formal test); no public wire path yet | yes | Reach a public wire path. |
| `R-5GMM-MOBILE-IDENTITY-SUCI-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-MOBILE-IDENTITY-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-N3IWF-FQDN-DELEGATED` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-N3IWF-IDENTIFIER-ENTRY-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-N3IWF-IDENTIFIER-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-N3IWF-IPV4V6-ADDRESS-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-NSAG-ENTRY-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-NSAG-ENTRY-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-NSAG-ENTRY-TRAILERS` | PLACEMENT | EXECUTABLE | Unsupported | yes | Round 2: implement PLACEMENT. |
| `R-5GMM-NSAG-SNSSAI-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: complete step sequence executable per the capability model; no public wire path yet | yes | Reach a public wire path. |
| `R-5GMM-NSAG-SNSSAI-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-NSAG-SNSSAI-LIST-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-NSAG-SNSSAI-LIST-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-NSAG-SNSSAI-SD-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-NSAG-TAI-LIST-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-NSAG-TAI-LIST-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-NSSAI-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-NSSAI-VALUE-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-NSSAI-VALUE-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-NSSRG-BLOCK-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-NSSRG-BLOCK-TRAILER` | PLACEMENT | EXECUTABLE | Unsupported | yes | Round 2: implement PLACEMENT. |
| `R-5GMM-NSSRG-SNSSAI-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-NSSRG-VALUE-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-NSSRG-VALUES-FOR-SNSSAI-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-ODACD-APP-ID-COUNT` | COUNT | EXECUTABLE | Partial: same-message count | yes | — |
| `R-5GMM-ODACD-CRITERIA-COMPONENT-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-ODACD-CRITERIA-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-ODACD-CRITERIA-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-ODACD-CRITERIA-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-ODACD-DEFINITION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: conditional-block encode implemented; remaining layout steps are listed in the Phase 2-D.2-B report | yes | Complete the remaining layout interpreter steps. |
| `R-5GMM-ODACD-DEFINITION-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-ODACD-DNN-CRITERIA-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-ODACD-DNN-PAIR-COUNT` | COUNT | EXECUTABLE | Partial: same-message count | yes | — |
| `R-5GMM-ODACD-DNN-VALUE-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-ODACD-DNN-VALUE-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-ODACD-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-ODACD-OS-APP-CRITERIA-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-ODACD-OS-APP-ID-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-ODACD-OS-APP-ID-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-ODACD-OS-APP-ID-VALUE` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-ODACD-OS-ID-VALUE` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-ODACD-SNSSAI-CRITERIA-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-ODACD-SNSSAI-PAIR-COUNT` | COUNT | EXECUTABLE | Partial: same-message count | yes | — |
| `R-5GMM-ODACD-SNSSAI-SD-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-ODACD-SNSSAI-VALUE-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: complete step sequence executable per the capability model; no public wire path yet | yes | Reach a public wire path. |
| `R-5GMM-ODACD-SNSSAI-VALUE-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-ODACD-STANDARDIZED-ACCESS-CATEGORY-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-ODACD-STANDARDIZED-CATEGORY-OCTET-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-PAGING-RESTRICTION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: complete step sequence executes (internal formal layout test); no public wire path yet because the enclosing messages still need other capabilities | yes | Reach a public wire path. |
| `R-5GMM-PAGING-RESTRICTION-MASK-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-PAGING-RESTRICTION-MASK-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-PAYLOAD-CONTAINER-CONTENT-EXCLUSIVITY` | CONSISTENCY | EXECUTABLE | Supported | yes | — |
| `R-5GMM-PAYLOAD-CONTAINER-CONTENT-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-PAYLOAD-CONTAINER-DELEGATED-CONTENT` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-PAYLOAD-CONTAINER-ENTRY-CONTENTS` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-PAYLOAD-CONTAINER-ENTRY-COUNT` | COUNT | EXECUTABLE | Supported: same-message count, wire-verified inside the PayloadContainer multiple-payloads path | yes | — |
| `R-5GMM-PAYLOAD-CONTAINER-ENTRY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Supported: all steps execute and are wire-verified | yes | — |
| `R-5GMM-PAYLOAD-CONTAINER-ENTRY-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Supported: following-octets length is wire-verified | yes | — |
| `R-5GMM-PAYLOAD-CONTAINER-EVENT-COUNT` | COUNT | EXECUTABLE | Supported: same-message count, wire-verified inside the PayloadContainer event-notification path | yes | — |
| `R-5GMM-PAYLOAD-CONTAINER-EVENT-INDICATOR-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Supported: all steps execute and are wire-verified | yes | — |
| `R-5GMM-PAYLOAD-CONTAINER-EVENT-INDICATOR-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Supported: derived length is wire-verified | yes | — |
| `R-5GMM-PAYLOAD-CONTAINER-EVENT-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Supported: all steps execute and are wire-verified | yes | — |
| `R-5GMM-PAYLOAD-CONTAINER-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Supported: event-notification, multiple-payloads and payload-content blocks are all wire-verified | yes | — |
| `R-5GMM-PAYLOAD-CONTAINER-MULTIPLE-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Supported: all steps execute and are wire-verified | yes | — |
| `R-5GMM-PAYLOAD-CONTAINER-OPTIONAL-IE-COUNT` | COUNT | EXECUTABLE | Supported: same-message count, wire-verified inside the PayloadContainer multiple-payloads path | yes | — |
| `R-5GMM-PAYLOAD-CONTAINER-OPTIONAL-IE-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Supported: all steps execute and are wire-verified | yes | — |
| `R-5GMM-PAYLOAD-CONTAINER-OPTIONAL-IE-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Supported: following-octets length is wire-verified | yes | — |
| `R-5GMM-PAYLOAD-CONTAINER-OPTIONAL-IE-VALUE` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-PEIPS-PARAMETER-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-PEIPS-TYPE-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-PEIPS-VALUE-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-REACTIVATION-ERROR-CAUSE-ENTRY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-REACTIVATION-ERROR-CAUSE-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-REJECTED-NSSAI-ENTRY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: complete step sequence executable per the capability model; no public wire path yet | yes | Reach a public wire path. |
| `R-5GMM-REJECTED-NSSAI-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-REJECTED-NSSAI-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-REJECTED-NSSAI-SD-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-RELAYKEY-REQUEST-CP-PRUK-ID-DELEGATED` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-RELAYKEY-REQUEST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-RELAYKEY-REQUEST-NONCE-1-DELEGATED` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-RELAYKEY-REQUEST-RELAY-SERVICE-CODE-DELEGATED` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-RELAYKEY-REQUEST-SUCI-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-RELAYKEY-REQUEST-SUCI-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-RELAYKEY-REQUEST-UE-ID-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-RELAYKEY-RESPONSE-CP-PRUK-ID-DELEGATED` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-RELAYKEY-RESPONSE-KEY-DELEGATED` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-RELAYKEY-RESPONSE-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-RELAYKEY-RESPONSE-NONCE-2-DELEGATED` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-SERVICE-AREA-LIST-ALL-TAIS-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SERVICE-AREA-LIST-CONSECUTIVE-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SERVICE-AREA-LIST-DIFFERENT-PLMNS-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SERVICE-AREA-LIST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SERVICE-AREA-LIST-NON-CONSECUTIVE-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SERVICE-AREA-LIST-PARTIAL-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SERVICE-AREA-LIST-PLMN-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SERVICE-AREA-LIST-TAC-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SERVICE-AREA-LIST-TAI-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SERVICE-AREA-LIST-TYPE-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SNPN-LIST-IDENTITY-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SNPN-LIST-NID-DELEGATED` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-SOR-ACCESS-TECH-ID` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-SOR-ACK-DATA-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SOR-ADDITIONAL-PARAMETERS-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: conditional-block encode implemented; remaining layout steps are listed in the Phase 2-D.2-B report | yes | Complete the remaining layout interpreter steps. |
| `R-5GMM-SOR-ADDITIONAL-PARAMETERS-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-AP-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-CMCI-CRITERION-VALUE-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-CMCI-DNN-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SOR-CMCI-DNN-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-SOR-CMCI-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SOR-CMCI-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-SOR-CMCI-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-CMCI-RULE-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SOR-CMCI-RULE-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-SOR-CMCI-TIMER-VALUE` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-SOR-CONTAINER-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: condition-selected one-ofs, scalar bit flags and the ACK message branch execute (direct formal test); the update_data branch still contains an INCOMPLETE child; no public wire path | yes | Complete the update_data chain and reach a public wire path. |
| `R-5GMM-SOR-COUNTER` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-SOR-GAD-COUNT` | COUNT | EXECUTABLE | Partial: same-message count | yes | — |
| `R-5GMM-SOR-GAD-ENTRY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SOR-GAD-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SOR-GAD-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-GAD-SHAPE-DESCRIPTION` | DELEGATED_STRUCTURE | INCOMPLETE | Fail-closed (INCOMPLETE) | yes | Resolve the schema gap; keep fail-closed. |
| `R-5GMM-SOR-GIN-INFO-LIST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SOR-GIN-INFO-LIST-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-SOR-GIN-LIST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SOR-GIN-LIST-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-SOR-GIN-LIST-LS-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-GIN-LIST-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-HEADER-BIT2-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-HEADER-BIT3-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-HEADER-BIT4-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-LOCATION-ASSISTANCE-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: conditional-block encode implemented; remaining layout steps are listed in the Phase 2-D.2-B report | yes | Complete the remaining layout interpreter steps. |
| `R-5GMM-SOR-LOCATION-ASSISTANCE-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-LOCATION-VALIDITY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: complete step sequence executes (internal formal layout test); no public wire path yet | yes | Reach a public wire path. |
| `R-5GMM-SOR-LOCATION-VALIDITY-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-LOCATION-VALIDITY-TAC-LIST-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-MAC-IAUSF` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-SOR-MAC-IUE` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-SOR-NID-VALUE` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-SOR-PAYLOAD-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-PLMN-ACCESS-TECH-ENTRY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SOR-PLMN-ID` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-SOR-PLMN-LIST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: complete step sequence executable per the capability model; no public wire path yet | yes | Reach a public wire path. |
| `R-5GMM-SOR-PLMN-LIST-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-SOR-PLMN-LIST-LENGTH-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-PLMN-LIST-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-SECURED-PACKET` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-SOR-SECURED-PACKET-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-SNPN-IDENTITY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SOR-SNPN-INFO-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: conditional-block encode implemented; remaining layout steps are listed in the Phase 2-D.2-B report | yes | Complete the remaining layout interpreter steps. |
| `R-5GMM-SOR-SNPN-INFO-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-SOR-SNPN-INFO-LIST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SOR-SNPN-INFO-LIST-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-SOR-SNPN-LIST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SOR-SNPN-LIST-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-SOR-SNPN-LIST-LS-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-SNPN-LIST-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-SNPN-SI-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: complete step sequence executable per the capability model; no public wire path yet | yes | Reach a public wire path. |
| `R-5GMM-SOR-SNPN-SI-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-SOR-SNPN-SI-LS-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: conditional-block encode implemented; remaining layout steps are listed in the Phase 2-D.2-B report | yes | Complete the remaining layout interpreter steps. |
| `R-5GMM-SOR-SNPN-SI-LS-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-SOR-SNPN-SI-LS-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-SNPN-SI-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-TAC-COUNT` | COUNT | EXECUTABLE | Partial: same-message count | yes | — |
| `R-5GMM-SOR-TAC-LIST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: complete step sequence executes as a nested value; no public wire path yet | yes | Reach a public wire path. |
| `R-5GMM-SOR-TAI-OF-PLMN-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SOR-TAI-OF-SNPN-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SOR-TAI-PLMN-COUNT` | COUNT | EXECUTABLE | Partial: same-message count | yes | — |
| `R-5GMM-SOR-TAI-PLMN-LIST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SOR-TAI-PLMN-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-TAI-SNPN-COUNT` | COUNT | EXECUTABLE | Partial: same-message count | yes | — |
| `R-5GMM-SOR-TAI-SNPN-LIST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SOR-TAI-SNPN-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-TIME-PERIOD` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-SOR-TIME-PERIOD-COUNT` | COUNT | EXECUTABLE | Partial: same-message count | yes | — |
| `R-5GMM-SOR-TIME-PERIOD-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SOR-TIME-VALIDITY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-SOR-TIME-VALIDITY-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-SOR-UPDATE-DATA-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: conditional-block encode implemented; remaining layout steps are listed in the Phase 2-D.2-B report | yes | Complete the remaining layout interpreter steps. |
| `R-5GMM-TAI-LIST-CONSECUTIVE-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-TAI-LIST-DIFFERENT-PLMN-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-TAI-LIST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-TAI-LIST-NON-CONSECUTIVE-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-TAI-LIST-PARTIAL-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: the condition-selected terminal one-of executes (direct formal test with the consecutive TAC member); no public wire path yet | yes | Reach a public wire path. |
| `R-5GMM-TAI-LIST-TAC-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-TAI-LIST-TAI-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-TAI-LIST-TYPE-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-TNAN-INFORMATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Supported | yes | — |
| `R-5GMM-TNAN-SSID-DELEGATED` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-TNAN-SSID-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Supported (wire-verified in the TNAN information layout) | yes | — |
| `R-5GMM-TNAN-SSID-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-TNAN-TNGF-ID-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Supported (wire-verified in the TNAN information layout) | yes | — |
| `R-5GMM-TNAN-TNGF-ID-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-UPU-ACK-DATA-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-UPU-CONTAINER-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-UPU-COUNTER` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-UPU-DATA-SET-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-UPU-DATA-SET-LENGTH` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-5GMM-UPU-DATA-SET-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-UPU-HEADER-BIT2-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-UPU-LIST-DATA-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-5GMM-UPU-MAC-IAUSF` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-UPU-MAC-IUE` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-5GMM-UPU-PAYLOAD-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-UPU-REG-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-5GMM-UPU-SECURED-PACKET` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-ALTERNATIVE-NSSAI-ENTRY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-ALTERNATIVE-NSSAI-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-AUN3-DEVICE-SECURITY-KEY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-AUTHFAIL-AUTHENTICATION-FAILURE-PARAMETER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-AUTHREJ-EAP-MESSAGE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-AUTHREQ-AUTHENTICATION-PARAMETER-AUTN` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-AUTHREQ-AUTHENTICATION-PARAMETER-RAND` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-AUTHREQ-EAP-MESSAGE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-AUTHRES-ABBA` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-AUTHRES-AUN3-DEVICE-SECURITY-KEY` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-AUTHRESP-AUTHENTICATION-RESPONSE-PARAMETER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-AUTHRESP-EAP-MESSAGE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CFGUPDCMD-ADDITIONAL-CONFIGURATION-INDICATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CFGUPDCMD-ALLOWED-NSSAI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CFGUPDCMD-CONFIGURATION-UPDATE-INDICATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CFGUPDCMD-CONFIGURED-NSSAI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CFGUPDCMD-EXTENDED-CAG-INFORMATION-LIST` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CFGUPDCMD-EXTENDED-REJECTED-NSSAI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CFGUPDCMD-FIVE-GS-REGISTRATION-RESULT` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CFGUPDCMD-NETWORK-SLICING-INDICATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CFGUPDCMD-NSAG-INFORMATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CFGUPDCMD-PRIORITY-INDICATOR` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CFGUPDCMD-RAN-TIMING-SYNCHRONIZATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CFGUPDCMD-SERVICE-LEVEL-AA-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CFGUPDCMD-TRUNCATED-FIVE-G-S-TMSI-CONFIGURATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CFGUPDCMD-UE-RADIO-CAPABILITY-ID` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CFGUPDCMD-UE-RADIO-CAPABILITY-ID-DELETION-INDICATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CFGUPDCMD-UPDATED-LP-WUSPS-ASSISTANCE-INFORMATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CFGUPDCMD-UPDATED-PEIPS-ASSISTANCE-INFORMATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-COUNT-DELAY-BUDGET-QFIS` | COUNT | EXECUTABLE | Partial: same-message count | yes | — |
| `R-COUNT-MAPPED-EPS-PARAMETERS` | COUNT | EXECUTABLE | Partial: same-message count | yes | — |
| `R-COUNT-MBS-SECURITY-KEYS-SETS` | COUNT | EXECUTABLE | Partial: same-message count | yes | — |
| `R-COUNT-N3QAI-PARAMETERS` | COUNT | EXECUTABLE | Partial: same-message count | yes | — |
| `R-COUNT-N3QAI-QFIS` | COUNT | EXECUTABLE | Partial: same-message count | yes | — |
| `R-COUNT-NON-3GPP-IPV4-PORT-RANGES` | COUNT | EXECUTABLE | Supported: public non-3GPP IPv4 wire derives the port-range count and validates it after Decode; direct layout cases cover 0, 1 and 2 ranges | yes | — |
| `R-COUNT-NON-3GPP-IPV4V6-IPV4-PORT-RANGES` | COUNT | EXECUTABLE | Supported: public IPv4v6 wire derives the IPv4 port-range count and validates it after Decode; direct layout cases cover one and two ranges. | yes | — |
| `R-COUNT-NON-3GPP-IPV4V6-IPV6-PORT-RANGES` | COUNT | EXECUTABLE | Supported: public IPv4v6 wire derives the IPv6 port-range count and validates it after Decode; generic sequential count tests cover zero and two ranges. | yes | — |
| `R-COUNT-NON-3GPP-IPV6-PORT-RANGES` | COUNT | EXECUTABLE | Supported: public IPv6 address+port wire derives the IPv6 port-range count and validates it after Decode; direct layout cases cover zero and one range. | yes | — |
| `R-COUNT-QOS-FLOW-PARAMETERS` | COUNT | EXECUTABLE | Partial: same-message count | yes | — |
| `R-COUNT-QOSRULE-PACKET-FILTERS` | COUNT | EXECUTABLE | Partial: discriminator cases (constant and live-scope cross-message list field) execute, but the containing QosRule layout still fails closed | yes | QosRule placement, discriminator and oneof capabilities. |
| `R-COUNT-REMOTE-UE-CONTEXTS` | COUNT | EXECUTABLE | Supported: public RemoteUeReport wires derive the one-context count and validate it after Decode. | yes | — |
| `R-COUNT-RTP-MMII-ENTRIES` | COUNT | EXECUTABLE | Partial: same-message count | yes | — |
| `R-COUNT-RTP-PAYLOAD-TYPES` | COUNT | EXECUTABLE | Partial: same-message count | yes | — |
| `R-COUNT-SNSSAI-LOCATION-VALIDITY-NR-CGIS` | COUNT | EXECUTABLE | Partial: same-message count | yes | — |
| `R-COUNT-URSP-CC-IDS` | COUNT | EXECUTABLE | Partial: same-message count | yes | — |
| `R-CPSERVICEREQ-ADDITIONAL-INFORMATION` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-CPSERVICEREQ-ALLOWED-PDU-SESSION-STATUS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CPSERVICEREQ-CIOT-SMALL-DATA-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CPSERVICEREQ-NAS-MESSAGE-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CPSERVICEREQ-PAGING-RESTRICTION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CPSERVICEREQ-PAYLOAD-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CPSERVICEREQ-PAYLOAD-CONTAINER-TYPE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-CPSERVICEREQ-PDU-SESSION-ID` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-CPSERVICEREQ-PDU-SESSION-STATUS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CPSERVICEREQ-UE-REQUEST-TYPE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-CPSERVICEREQ-UPLINK-DATA-STATUS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-DELEGATED-ABBA` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-ACCESS_TECHNOLOGY_UTILIZATION_CONTROL` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-ADDITIONAL-INFORMATION` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-ATSSS-CONTAINER` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-AUN3-DEVICE-SECURITY-KEY-CONTENT` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-AUTHENTICATION_FAILURE_PARAMETER` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-AUTHENTICATION_PARAMETER_AUTN` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-AUTHENTICATION_PARAMETER_RAND` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-AUTHENTICATION_RESPONSE_PARAMETER` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-DAYLIGHT_SAVING_TIME` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-DNN` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-EAP-MESSAGE` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-ECS-FQDN` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-ECS-GEOGRAPHICAL-SERVICE-AREA` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-ECS-UPPER-LAYER-INFORMATION` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-EMERGENCY_NUMBER_LIST` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-EPS-NAS-MESSAGE-CONTAINER` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-EPS-PARAMETER-CONTENTS` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-EPS_BEARER_CONTEXT_STATUS` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-EPS_NAS_SECURITY_ALGORITHMS` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-EXTENDED_DRX_PARAMETERS` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-EXTENDED_EMERGENCY_NUMBER_LIST` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-FQDN` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-GPRS_TIMER` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-GPRS_TIMER2` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-GPRS_TIMER3` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-IMEISV_REQUEST` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-IPHC-CONTAINER` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-IPHC-MAX-CID` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-MBS-BACK-OFF-TIMER` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-MBS-ENCRYPTED-MTK` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-MBS-KEY-DOMAIN-ID` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-MBS-MSK` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-MBS-MSK-ID` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-MBS-MTK-ID` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-MBS-START-TIME` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-MBS-TAI-LIST` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-MOBILE_STATION_CLASSMARK2` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-N3QAI-TS24502-PARAMETER-CONTENTS` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-NAS-MESSAGE-CONTAINER` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-NETWORK_NAME` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-NID` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-NON-3GPP-DEVICE-ID` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-NON3GPP_NW_PROVIDED_POLICIES` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-NR-CELL-ID` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-NR-CGI-MCC-MNC` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-PCO-UNIT-CONTENTS` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-PDU-SESSION-IDENTITY-2` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-PLMN-IDENTITY` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-PLMN_LIST` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-PORT-MGMT-CONTAINER` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-REGISTRATION-WAIT-RANGE` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-RELEASE_ASSISTANCE_INDICATION` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-REMOTE-UE-HPLMN-ID` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-REMOTE-UE-ID-MOBILE-IDENTITY` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-REMOTE-UE-ID-NAI` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-REMOTE-UE-ID-PRUK` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-S1_UE_NETWORK_CAPABILITY` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-S1_UE_SECURITY_CAPABILITY` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-SERVICE-LEVEL-AA-PAYLOAD` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-SERVING_PLMN_RATE_CONTROL` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-SLICE-DEREGISTRATION-INACTIVITY-TIMER` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-SM-PDU-DN-REQUEST-CONTAINER` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-SNSSAI-SD` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-SNSSAI-SST` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-SUPPORTED_CODEC_LIST` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-TIME_DURATION` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-TIME_ZONE` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-TIME_ZONE_AND_TIME` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-TMGI` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-TMGI-MCC-MNC` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-UE-DS-TT-RESIDENCE-TIME` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-UE-RADIO-CAPABILITY-ID` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-UE_REQUEST_TYPE` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-UNAVAILABILITY_CONFIGURATION` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-UNAVAILABILITY_INFORMATION` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-UNKNOWN-EPCO-CONTAINER` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-UNKNOWN-PACKET-FILTER-COMPONENT` | DELEGATED_STRUCTURE | INCOMPLETE | Fail-closed (INCOMPLETE) | yes | Resolve the schema gap; keep fail-closed. |
| `R-DELEGATED-UNKNOWN-QOS-FLOW-PARAM` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-UNKNOWN-SERVICE-LEVEL-AA-PARAM` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-UNKNOWN-TYPE-6-IE` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-URSP-CC-ID-VALUE` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-VLAN-TAG-ID` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DELEGATED-WUS_ASSISTANCE_INFORMATION` | DELEGATED_STRUCTURE | DELEGATED | Partial: known-boundary framing | yes | — |
| `R-DEREGREQTERM-FORBIDDEN-TAIS-REGIONAL-LEGACY-IEI-3C` | ALTERNATE_IEI | EXECUTABLE | Supported: 0x3C is accepted as the legacy alias for primary 0x1E in DeregistrationRequestUeTerminated on Decode only; Encode emits 0x1E. | yes | — |
| `R-DEREGREQTERM-FORBIDDEN-TAIS-ROAMING-LEGACY-IEI-3B` | ALTERNATE_IEI | EXECUTABLE | Supported: 0x3B is accepted as the legacy alias for primary 0x1D in DeregistrationRequestUeTerminated on Decode only; Encode emits 0x1D. | yes | — |
| `R-DEREGREQUEORIG-NAS-MESSAGE-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-DEREGREQUEORIG-UNAVAILABILITY-INFORMATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-DEREGREQUETERM-EXTENDED-CAG-INFORMATION-LIST` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-DEREGREQUETERM-EXTENDED-REJECTED-NSSAI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-DEREGREQUETERM-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-REGIONAL-PROVISION-OF-SERVICE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-DEREGREQUETERM-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-ROAMING` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-DEREGREQUETERM-LOWER-BOUND-TIMER-VALUE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-DEREGREQUETERM-T3346-VALUE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-DLNASTRANSPORT-ADDITIONAL-INFORMATION` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-DLNASTRANSPORT-BACK-OFF-TIMER-VALUE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-DLNASTRANSPORT-FIVE-GMM-CAUSE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-DLNASTRANSPORT-LOWER-BOUND-TIMER-VALUE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-DLNASTRANSPORT-PDU-SESSION-ID` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-ECN-MARKING-L4S-ENTRY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-ECN-MARKING-L4S-INDICATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-ECS-ADDRESS-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: conditional-block encode implemented; remaining layout steps are listed in the Phase 2-D.2-B report | yes | Complete the remaining layout interpreter steps. |
| `R-ECS-ADDRESS-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-ECS-AUTHENTICATION-METHODS-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-ECS-COUNTRY-WIDE-VALIDITY-CONTENTS-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-ECS-ECSP-INFORMATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-ECS-GEOGRAPHICAL-VALIDITY-CONTENTS-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-ECS-INFORMATION-INDICATORS-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-ECS-MCC-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-ECS-OPTIONAL-INFORMATION-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-ECS-SPATIAL-VALIDITY-CONTENTS-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-ECS-SUPPORTED-PLMN-INFORMATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-ECS-SUPPORTED-PLMNS-LIST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-ECS-TAI-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-ECS-TRACKING-AREA-VALIDITY-CONTENTS-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-EMBEDDED-SNSSAI-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-EPCO-ADDITIONAL-PARAMETER-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-EPCO-CONTAINER-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps including NEXT_MARKER | yes | — |
| `R-EPCO-CONTAINER-LENGTH-WIDTH` | LENGTH_WIDTH | EXECUTABLE | Supported: default and one/two-octet discriminator/direction cases | yes | — |
| `R-EPCO-PROTOCOL-OPTION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-EPCO-PROTOCOL-OPTION-LENGTH-WIDTH` | LENGTH_WIDTH | EXECUTABLE | Supported: default one-octet width | yes | — |
| `R-ETHERNET-CONNECTION-INFORMATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Supported: public non-3GPP Ethernet wires cover both VLAN-tag states; the fixed six-octet MAC and optional VLAN tag execute. | yes | — |
| `R-FEATURE-AUTHORIZATION-INDICATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-IPHC-ADDITIONAL-PARAMETERS` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-IPHC-CONFIGURATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Supported: both branches and the terminal self-referential block are wire round-tripped | yes | — |
| `R-IPV4-CONNECTION-INFORMATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Supported: public wire with address and port-range count/list; direct layout cases cover address-only, port-range-only, zero and two ranges | yes | — |
| `R-IPV4V6-CONNECTION-INFORMATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Supported: public IPv4v6 wires cover IPv4/IPv6 address and IPv6 prefix branches, including both port range blocks; direct layout covers IPv4 absent, IPv6 absent, and prefix lengths 0 and 64. | yes | — |
| `R-IPV6-CONNECTION-INFORMATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Supported: public IPv6 wires cover address and prefix branches and the port range block; direct layout covers prefix lengths 0 and 64 and zero/one port ranges. | yes | — |
| `R-LENGTH-AUN3-KEY-CONTENT` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-ECS-COUNTRY-WIDE-VALIDITY` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-ECS-ECSP-IDENTIFIER` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-ECS-FQDN` | LENGTH_DERIVATION | EXECUTABLE | Supported: formal value-plan round-trip derives the following-octets FQDN length before the bytes field. | yes | — |
| `R-LENGTH-ECS-GEOGRAPHICAL-VALIDITY` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-ECS-SUPPORTED-PLMN-INFORMATION` | LENGTH_DERIVATION | EXECUTABLE | Supported: formal value-plan round-trips derive and validate the 24-bit following-octets length; mismatched lengths are rejected. | yes | — |
| `R-LENGTH-ECS-SUPPORTED-PLMNS-LIST` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-ECS-TRACKING-AREA-VALIDITY` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-EMBEDDED-SNSSAI` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-EPCO-ADDITIONAL-CONTENTS` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures; LENGTH_WIDTH dependency executes | yes | — |
| `R-LENGTH-EPS-PARAMETER-CONTENTS` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-MAPPED-EPS-CONTEXT` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-MBS-TAI-LIST` | LENGTH_DERIVATION | EXECUTABLE | Supported: formal value-plan round-trips derive the following-octets length before the bytes field; empty and wrong-length fields are rejected. | yes | — |
| `R-LENGTH-N3QAI-PARAMETER-CONTENTS` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-NON-3GPP-DEVICE` | LENGTH_DERIVATION | EXECUTABLE | Supported: following-octets entry length is derived and re-encoded in the public non-3GPP device IPv4 wire | yes | — |
| `R-LENGTH-NON-3GPP-DEVICE-ID` | LENGTH_DERIVATION | EXECUTABLE | Supported: named identifier length is derived and re-encoded in the public non-3GPP device IPv4 wire | yes | — |
| `R-LENGTH-NR-CGI-LIST-CONTENTS` | LENGTH_DERIVATION | EXECUTABLE | Supported: formal value-plan round-trip derives the following-octets length before a repeated NR CGI list. | yes | — |
| `R-LENGTH-ON-DEMAND-NSSAI-INFORMATION` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-PACKET-FILTER-CONTENTS` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-PARTIAL-NSSAI-TAI-LIST` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-PCO-OPTION-CONTENTS` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures; LENGTH_WIDTH dependency executes | yes | — |
| `R-LENGTH-PROTOCOL-DESCRIPTION` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-QOS-FLOW-PARAMETER-CONTENTS` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-QOSRULE` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-REMOTE-UE-CONTEXT` | LENGTH_DERIVATION | EXECUTABLE | Supported: public RemoteUeReport wires derive the following-octets context length and validate it on Decode. | yes | — |
| `R-LENGTH-REMOTE-UE-ID` | LENGTH_DERIVATION | EXECUTABLE | Supported: public RemoteUeReport wires derive the named-field remote UE ID length and validate it on Decode. | yes | — |
| `R-LENGTH-RTP-MMII-ENTRY` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-RTP-MMII-MID-TAG` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-RTP-PAYLOAD-INFORMATION-LIST` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-SERVICE-LEVEL-AA-PARAMETER` | LENGTH_DERIVATION | EXECUTABLE | Supported: following-octets length and its LENGTH_WIDTH dependency execute, including the type 1 NONE shared-octet path; type 0x10 and type 0x0A wires round-trip. | yes | — |
| `R-LENGTH-SNSSAI-LOCATION-VALIDITY-ENTRY` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-SNSSAI-TIME-VALIDITY-BLOCK` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-SNSSAI-TIME-VALIDITY-ENTRY` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-SNSSAI-TIME-VALIDITY-WINDOW` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-TMGI-CONTENTS` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LENGTH-TYPE-6-IE-CONTAINER-ENTRY` | LENGTH_DERIVATION | EXECUTABLE | Partial: supported measures | yes | — |
| `R-LP-WUSPS-ASSISTANCE-INFORMATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-LP-WUSPS-ASSISTANCE-INFORMATION-TYPE-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-LP-WUSPS-ASSISTANCE-INFORMATION-VALUE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-MAPPED-EPS-CONTEXT-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-MAPPED-EPS-LEGACY-IEI-7F` | ALTERNATE_IEI | EXECUTABLE | Supported: 0x7F is accepted as the legacy alias for primary 0x75 in PduSessionModificationRequest on Decode only; Encode emits 0x75. | yes | — |
| `R-MAPPED-EPS-PARAMETER-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-MBS-IP-ADDRESS-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-MBS-NR-CGI-LIST-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-MBS-SECURITY-CONTAINER-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-MBS-SECURITY-CONTAINER-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-MBS-SECURITY-KEYS-SET-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: complete step sequence executes, including all fixed byte slices; no public wire path yet | yes | Reach a public wire path. |
| `R-MBS-SECURITY-KEYS-SET-MTK-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-MBS-SESSION-INFORMATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-MBS-TAI-LIST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-MBS-TAI-LIST-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-MBS-TIMERS-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-MBS-TMGI-SESSION-ID-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: complete step sequence executable per the capability model; no public wire path yet | yes | Reach a public wire path. |
| `R-MODCMD-MAPPED-EPS-LEGACY-IEI-7F` | ALTERNATE_IEI | EXECUTABLE | Supported: 0x7F is accepted as the legacy alias for primary 0x75 in PduSessionModificationCommand on Decode only; Encode emits 0x75. | yes | — |
| `R-MODREQ-5GSM-CAPABILITY` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-MODREQ-ALWAYS-ON-REQUESTED` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-MODREQ-EPCO` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-MODREQ-ETHERNET-HEADER-COMPRESSION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-MODREQ-INTEGRITY-MAX-DATA-RATE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-MODREQ-IP-HEADER-COMPRESSION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-MODREQ-MAPPED-EPS-BEARER-CONTEXTS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-MODREQ-MAX-PACKET-FILTERS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-MODREQ-NON-3GPP-DELAY-BUDGET` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-MODREQ-NON-3GPP-DEVICE-INFO` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-MODREQ-PORT-MGMT-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-MODREQ-REQUESTED-MBS-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-MODREQ-REQUESTED-QOS-FLOW-DESCRIPTIONS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-MODREQ-REQUESTED-QOS-RULES` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-MODREQ-SERVICE-LEVEL-AA` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-MODREQ-URSP-REPORTS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-N3QAI-ENTRY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-N3QAI-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-N3QAI-PARAMETER-CONTENTS-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-N3QAI-PARAMETER-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-N3QAI-QFI-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-NON-3GPP-DELAY-BUDGET-ENTRY-LAYOUT` | ELEMENT_LAYOUT | INCOMPLETE | Fail-closed (INCOMPLETE); its conditional-block steps are not executable while the layout rule is INCOMPLETE | yes | Resolve the schema gap; keep fail-closed. |
| `R-NON-3GPP-DELAY-BUDGET-PACKET-FILTERS` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-NON-3GPP-DELAY-BUDGET-QFI-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-NON-3GPP-DELAY-BUDGET-QFI-LIST` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-NON-3GPP-DEVICE-ETHERNET-CONNECTION` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-NON-3GPP-DEVICE-INFORMATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Supported: public one-device wires cover IPv4, IPv6, IPv4v6 and Ethernet, and a two-device Ethernet wire verifies the repeated device list and container-end framing. | yes | — |
| `R-NON-3GPP-DEVICE-IPV4-CONNECTION` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-NON-3GPP-DEVICE-IPV4V6-CONNECTION` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-NON-3GPP-DEVICE-IPV6-CONNECTION` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-NON-3GPP-DEVICE-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Supported: public non-3GPP wires cover all four connection branches and both Ethernet VLAN states, including the identifier length/content and entry length. | yes | — |
| `R-NON-3GPP-DEVICE-PORT-RANGE-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Supported: 2-octet low and high limits are verified in the public non-3GPP IPv4 port-range list | yes | — |
| `R-NOTIFICATIONRESP-PDU-SESSION-STATUS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-NR-CGI-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-NR-CGI-LIST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-ON-DEMAND-NSSAI-INFORMATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-ON-DEMAND-NSSAI-INFORMATION-TRAILER` | PLACEMENT | EXECUTABLE | Unsupported | yes | Round 2: implement PLACEMENT. |
| `R-ON-DEMAND-NSSAI-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-PACKET-FILTER-COMPONENT-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: discriminator-octet and terminal one-of steps execute (direct formal test with match-all and IPv4 address/mask); unknown discriminators fail closed; no public wire path yet | yes | Reach a public wire path and evaluate the INCOMPLETE unknown component. |
| `R-PACKET-FILTER-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-PACKET-FILTER-EXTENDED-VLAN-PCP-DEI` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-PACKET-FILTER-IDENTIFIER-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-PACKET-FILTER-IDENTIFIERS-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-PACKET-FILTER-LIST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-PARTIAL-NSSAI-ENTRY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-PARTIAL-NSSAI-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-PARTIAL-NSSAI-TAI-LIST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-PDU-ADDRESS-INFORMATION-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-PDU-ADDRESS-SMF-LINK-LOCAL-PLACEMENT` | PLACEMENT | EXECUTABLE | Unsupported | yes | Round 2: implement PLACEMENT. |
| `R-PDU-ADDRESS-SMF-LINK-LOCAL-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-PDUSESSAUTHCMD-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSAUTHCOMP-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSAUTHRES-EAP-MESSAGE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSAUTHRES-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-ALWAYS-ON-PDU-SESSION-INDICATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-ATSSS-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-AUTHORIZED-QOS-FLOW-DESCRIPTIONS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-CONTROL-PLANE-ONLY-INDICATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-DNN` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-EAP-MESSAGE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-ECN-MARKING-FOR-L4S-INDICATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-ETHERNET-HEADER-COMPRESSION-CONFIGURATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-FIVE-GSM-CAUSE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-FIVE-GSM-NETWORK-FEATURE-SUPPORT` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-IP-HEADER-COMPRESSION-CONFIGURATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-MAPPED-EPS-BEARER-CONTEXTS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-N3QAI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-PDU-ADDRESS` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-PDUSESSESTACC-PROTOCOL-DESCRIPTION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-RECEIVED-MBS-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-RQ-TIMER-VALUE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-S-NSSAI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-SERVICE-LEVEL-AA-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTACC-SERVING-PLMN-RATE-CONTROL` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREJ-ALLOWED-SSC-MODE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-PDUSESSESTREJ-ATSSS-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREJ-BACK-OFF-TIMER-VALUE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-PDUSESSESTREJ-EAP-MESSAGE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREJ-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREJ-FIVE-GSM-CONGESTION-RE-ATTEMPT-INDICATOR` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-PDUSESSESTREJ-RE-ATTEMPT-INDICATOR` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-PDUSESSESTREJ-SERVICE-LEVEL-AA-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREQ-ALWAYS-ON-PDU-SESSION-REQUESTED` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREQ-DS-TT-ETHERNET-PORT-MAC-ADDRESS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREQ-ETHERNET-HEADER-COMPRESSION-CONFIGURATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREQ-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREQ-FIVE-GSM-CAPABILITY` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREQ-IP-HEADER-COMPRESSION-CONFIGURATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREQ-MAXIMUM-NUMBER-OF-SUPPORTED-PACKET-FILTERS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREQ-PDU-SESSION-PAIR-ID` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREQ-PDU-SESSION-TYPE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREQ-PORT-MANAGEMENT-INFORMATION-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREQ-REQUESTED-MBS-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREQ-RSN` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREQ-SERVICE-LEVEL-AA-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREQ-SM-PDU-DN-REQUEST-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREQ-SSC-MODE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREQ-SUGGESTED-INTERFACE-IDENTIFIER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREQ-UE-DS-TT-RESIDENCE-TIME` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSESTREQ-URSP-RULE-ENFORCEMENT-REPORTS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMD-ALTERNATIVE-S-NSSAI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMD-ALWAYS-ON-PDU-SESSION-INDICATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMD-ATSSS-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMD-AUTHORIZED-QOS-FLOW-DESCRIPTIONS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMD-AUTHORIZED-QOS-RULES` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMD-ECN-MARKING-FOR-L4S-INDICATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMD-ETHERNET-HEADER-COMPRESSION-CONFIGURATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMD-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMD-FIVE-GSM-CAUSE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMD-IP-HEADER-COMPRESSION-CONFIGURATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMD-MAPPED-EPS-BEARER-CONTEXTS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMD-N3QAI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMD-PORT-MANAGEMENT-INFORMATION-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMD-PROTOCOL-DESCRIPTION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMD-RECEIVED-MBS-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMD-RQ-TIMER-VALUE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMD-SERVICE-LEVEL-AA-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMD-SERVING-PLMN-RATE-CONTROL` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMD-SESSION-AMBR` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCMDREJ-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCOMP-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODCOMP-PORT-MANAGEMENT-INFORMATION-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODREJ-BACK-OFF-TIMER-VALUE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-PDUSESSMODREJ-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSMODREJ-FIVE-GSM-CONGESTION-RE-ATTEMPT-INDICATOR` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-PDUSESSMODREJ-RE-ATTEMPT-INDICATOR` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-PDUSESSRELCMD-ACCESS-TYPE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSRELCMD-ALTERNATIVE-S-NSSAI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSRELCMD-EAP-MESSAGE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSRELCMD-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSRELCMD-FIVE-GSM-CONGESTION-RE-ATTEMPT-INDICATOR` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-PDUSESSRELCMD-SERVICE-LEVEL-AA-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSRELCOMP-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSRELCOMP-FIVE-GSM-CAUSE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSRELREJ-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PDUSESSRELREQ-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-PROTOCOL-DESCRIPTION-ENTRY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: complete step sequence executable per the capability model; no public wire path yet | yes | Reach a public wire path. |
| `R-PROTOCOL-DESCRIPTION-FLAGS-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-PROTOCOL-DESCRIPTION-FLAGS-OCTET` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-PROTOCOL-DESCRIPTION-HEADER-EXTENSION-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-PROTOCOL-DESCRIPTION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-PROTOCOL-DESCRIPTION-PAYLOAD-INFORMATION-LIST-PLACEMENT` | PLACEMENT | EXECUTABLE | Unsupported | yes | Round 2: implement PLACEMENT. |
| `R-PROTOCOL-DESCRIPTION-PAYLOAD-INFORMATION-LIST-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-QFD-EPS-BEARER-IDENTITY-MO` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-QOS-FLOW-DESCRIPTION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-QOS-FLOW-PARAMETER-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-QOSRULE-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: length/count steps now execute, but the layout still needs PLACEMENT, DISCRIMINATOR_OCTET, an unbounded one-of child and an INCOMPLETE delegated child | yes | Complete the remaining QosRule wire capabilities. |
| `R-QOSRULE-PACKET-FILTER-LIST-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-QOSRULE-PRECEDENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-QOSRULE-QFI-OCTET` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-QOSRULE-TRAILER-OCTETS` | PLACEMENT | EXECUTABLE | Unsupported | yes | Round 2: implement PLACEMENT. |
| `R-RECEIVED-MBS-CONTAINER-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-RECEIVED-MBS-INFORMATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: complete step sequence executable per the capability model; no public wire path yet | yes | Reach a public wire path. |
| `R-REGACC-ALLOWED-NSSAI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-CIPHERING-KEY-DATA` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-CONFIGURED-NSSAI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-EAP-MESSAGE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-EPS-BEARER-CONTEXT-STATUS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-EXTENDED-CAG-INFORMATION-LIST` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-EXTENDED-REJECTED-NSSAI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-REGIONAL-PROVISION-OF-SERVICE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-ROAMING` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-LADN-INFORMATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-MICO-INDICATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-NEGOTIATED-DRX-PARAMETERS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-NEGOTIATED-EXTENDED-DRX-PARAMETERS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-NEGOTIATED-LP-WUSPS-ASSISTANCE-INFORMATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-NEGOTIATED-NB-N1-MODE-DRX-PARAMETERS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-NEGOTIATED-PEIPS-ASSISTANCE-INFORMATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-NEGOTIATED-WUS-ASSISTANCE-INFORMATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-NETWORK-SLICING-INDICATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-NID` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-NON-3GPP-DE-REGISTRATION-TIMER-VALUE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-NON-3GPP-NW-POLICIES` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-NSAG-INFORMATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-NSSAI-INCLUSION-MODE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-PDU-SESSION-REACTIVATION-RESULT` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-PDU-SESSION-REACTIVATION-RESULT-ERROR-CAUSE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-PDU-SESSION-STATUS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-RAN-TIMING-SYNCHRONIZATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-REGISTRATION-ACCEPT-TYPE-6-IE-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-S-NSSAI-TIME-VALIDITY-INFORMATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-SERVICE-LEVEL-AA-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-T3324-VALUE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-T3447-VALUE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-T3448-VALUE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-T3512-VALUE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-TRUNCATED-FIVE-G-S-TMSI-CONFIGURATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-UE-RADIO-CAPABILITY-ID` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-UE-RADIO-CAPABILITY-ID-DELETION-INDICATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGACC-UNAVAILABILITY-CONFIGURATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREJ-EAP-MESSAGE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREJ-EXTENDED-CAG-INFORMATION-LIST` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREJ-EXTENDED-FIVE-GMM-CAUSE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-REGREJ-EXTENDED-REJECTED-NSSAI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREJ-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-REGIONAL-PROVISION-OF-SERVICE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREJ-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-ROAMING` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREJ-FORBIDDEN-TAIS-REGIONAL-LEGACY-IEI-3C` | ALTERNATE_IEI | EXECUTABLE | Supported: 0x3C is accepted as the legacy alias for primary 0x1E in RegistrationReject on Decode only; Encode emits 0x1E. | yes | — |
| `R-REGREJ-FORBIDDEN-TAIS-ROAMING-LEGACY-IEI-3B` | ALTERNATE_IEI | EXECUTABLE | Supported: 0x3B is accepted as the legacy alias for primary 0x1D in RegistrationReject on Decode only; Encode emits 0x1D. | yes | — |
| `R-REGREJ-LOWER-BOUND-TIMER-VALUE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-REGREJ-N3IWF-IDENTIFIER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREJ-T3346-VALUE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREJ-TNAN-INFORMATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-ADDITIONAL-GUTI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-ADDITIONAL-INFORMATION-REQUESTED` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-ALLOWED-PDU-SESSION-STATUS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-AUN3-INDICATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-EPS-BEARER-CONTEXT-STATUS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-EPS-NAS-MESSAGE-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-FIVE-GMM-CAPABILITY` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-REGREQ-FIVE-GS-UPDATE-TYPE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-LADN-INDICATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-LAST-VISITED-REGISTERED-TAI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-MOBILE-STATION-CLASSMARK-2` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-N5GC-INDICATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-NAS-MESSAGE-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-NETWORK-SLICING-INDICATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-NID` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-NON-3GPP-PATH-SWITCHING-INFORMATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-NON-CURRENT-NATIVE-NAS-KEY-SET-IDENTIFIER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-PAGING-RESTRICTION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-PAYLOAD-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-PAYLOAD-CONTAINER-TYPE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-REGREQ-PDU-SESSION-STATUS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-REQUESTED-DRX-PARAMETERS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-REQUESTED-EXTENDED-DRX-PARAMETERS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-REQUESTED-LP-WUSPS-ASSISTANCE-INFORMATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-REQUESTED-MAPPED-NSSAI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-REQUESTED-NB-N1-MODE-DRX-PARAMETERS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-REQUESTED-NSSAI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-REQUESTED-PEIPS-ASSISTANCE-INFORMATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-REQUESTED-T3512-VALUE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-REGREQ-REQUESTED-WUS-ASSISTANCE-INFORMATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-S1-UE-NETWORK-CAPABILITY` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-SERVICE-LEVEL-AA-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-SUPPORTED-CODECS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-T3324-VALUE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-UE-DETERMINED-PLMN-WITH-DISASTER-CONDITION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-UE-RADIO-CAPABILITY-ID` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-UE-REQUEST-TYPE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-UE-SECURITY-CAPABILITY` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-REGREQ-UE-STATUS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-UE-USAGE-SETTING` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-UNAVAILABILITY-INFORMATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REGREQ-UPLINK-DATA-STATUS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-RELAYKEYACC-EAP-MESSAGE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-RELAYKEYREJ-EAP-MESSAGE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REMOTE-UE-ADDRESS-INFORMATION-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-REMOTE-UE-CONTEXT-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Supported: public NAI and PRUK/HPLMN RemoteUeReport wires cover the following context length, named ID length, HPLMN-absent and HPLMN-present block states and nested ID/protocol layouts. | yes | — |
| `R-REMOTE-UE-CONTEXT-LIST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Supported: public RemoteUeReport wires derive the context count and round-trip a one-context list; named-length context elements execute. | yes | — |
| `R-REMOTE-UE-HPLMN-ID-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-REMOTE-UE-ID-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Supported: public wires select the NAI and 64-bit PRUK variants; the one-of selection and terminal NAI member execute through the generic layout interpreter. | yes | — |
| `R-REMOTE-UE-ID-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-REMOTE-UE-PROTOCOL-AND-ADDRESS-INFORMATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Supported: public RemoteUeReport wires cover the IPv4/TCP port-range branch; conditional one-of member FIELD steps execute. | yes | — |
| `R-REMOTEUEREPORT-REMOTE-UE-CONTEXT-CONNECTED` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-REMOTEUEREPORT-REMOTE-UE-CONTEXT-DISCONNECTED` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-RTP-HEADER-EXTENSION-INFORMATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-RTP-MMII-ENTRY-FIELD-ORDER` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-RTP-MMII-ENTRY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-RTP-MMII-MID-TAG-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-RTP-PAYLOAD-INFORMATION-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-RTP-PAYLOAD-INFORMATION-LIST-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-RTP-PAYLOAD-TYPE-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-SECMODECMD-ABBA` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SECMODECMD-ADDITIONAL-FIVE-G-SECURITY-INFORMATION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SECMODECMD-AUN3-DEVICE-SECURITY-KEY` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SECMODECMD-EAP-MESSAGE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SECMODECMD-REPLAYED-S1-UE-SECURITY-CAPABILITIES` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-SECMODECMD-SELECTED-EPS-NAS-SECURITY-ALGORITHMS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SECMODECOMP-IMEISV` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SECMODECOMP-NAS-MESSAGE-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SECMODECOMP-NON-IMEISV-PEI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICE-LEVEL-AA-CONTAINER-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: container repetition executes for known parameters including type 1; the embedded parameter layout retains the unknown one-of fallback blocker. | yes | Resolve the unknown/untyped one-of fallback contract. |
| `R-SERVICE-LEVEL-AA-PARAMETER-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: known parameter types including type 1 NONE shared octet execute; the unknown one-of member remains unselectable. | yes | Resolve the unknown/untyped one-of fallback contract. |
| `R-SERVICE-LEVEL-AA-PARAMETER-LENGTH-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-SERVICE-LEVEL-AA-PARAMETER-LENGTH-WIDTH` | LENGTH_WIDTH | EXECUTABLE | Supported: default, one/two-octet and type 1 NONE/shared-discriminator cases execute; type 1 normalizes the parameter type and shares the value in the discriminator octet. | yes | — |
| `R-SERVICE-LEVEL-AA-PAYLOAD-PAIRING` | CONSISTENCY | EXECUTABLE | Supported | yes | — |
| `R-SERVICEACC-EAP-MESSAGE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICEACC-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-REGIONAL-PROVISION-OF-SERVICE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICEACC-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-ROAMING` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICEACC-PDU-SESSION-REACTIVATION-RESULT` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICEACC-PDU-SESSION-REACTIVATION-RESULT-ERROR-CAUSE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICEACC-PDU-SESSION-STATUS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICEACC-T3448-VALUE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICEREJ-EAP-MESSAGE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICEREJ-EXTENDED-CAG-INFORMATION-LIST` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICEREJ-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-REGIONAL-PROVISION-OF-SERVICE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICEREJ-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-ROAMING` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICEREJ-FORBIDDEN-TAIS-REGIONAL-LEGACY-IEI-3C` | ALTERNATE_IEI | EXECUTABLE | Supported: 0x3C is accepted as the legacy alias for primary 0x1E in ServiceReject on Decode only; Encode emits 0x1E. | yes | — |
| `R-SERVICEREJ-FORBIDDEN-TAIS-ROAMING-LEGACY-IEI-3B` | ALTERNATE_IEI | EXECUTABLE | Supported: 0x3B is accepted as the legacy alias for primary 0x1D in ServiceReject on Decode only; Encode emits 0x1D. | yes | — |
| `R-SERVICEREJ-LOWER-BOUND-TIMER-VALUE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-SERVICEREJ-PDU-SESSION-STATUS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICEREJ-T3346-VALUE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICEREJ-T3448-VALUE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICEREQ-ALLOWED-PDU-SESSION-STATUS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICEREQ-NAS-MESSAGE-CONTAINER` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICEREQ-PAGING-RESTRICTION` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICEREQ-PDU-SESSION-STATUS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICEREQ-UE-REQUEST-TYPE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SERVICEREQ-UPLINK-DATA-STATUS` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-SLICE-DEREGISTRATION-INACTIVITY-TIMER-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-SNSSAI-LOCATION-VALIDITY-ENTRY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-SNSSAI-LOCATION-VALIDITY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-SNSSAI-LOCATION-VALIDITY-NR-CGI-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-SNSSAI-LOCATION-VALIDITY-NS-AOS-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-SNSSAI-TIME-VALIDITY-BLOCK-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-SNSSAI-TIME-VALIDITY-ENTRY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-SNSSAI-TIME-VALIDITY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-SNSSAI-TIME-VALIDITY-RECURRENCE-FIELDS` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-SNSSAI-TIME-VALIDITY-RECURRENCE-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: complete step sequence executes as a nested value (exercised by the direct formal window test); no public wire path yet | yes | Reach a public wire path. |
| `R-SNSSAI-TIME-VALIDITY-WINDOW-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: complete step sequence executes (direct formal layout test, including recurrence); no public wire path yet | yes | Reach a public wire path. |
| `R-TMGI-MCC-MNC-PRESENCE` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-TYPE-6-IE-CONTAINER-ENTRY-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-TYPE-6-IE-CONTAINER-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-TYPE-6-IE-CONTAINER-VARIANT` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-ULNASTRANSPORT-ADDITIONAL-INFORMATION` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-ULNASTRANSPORT-ALTERNATIVE-S-NSSAI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-ULNASTRANSPORT-DNN` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-ULNASTRANSPORT-MA-PDU-SESSION-INFORMATION` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-ULNASTRANSPORT-NON-3GPP-ACCESS-PATH-SWITCHING-INDICATION` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-ULNASTRANSPORT-OLD-PDU-SESSION-ID` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-ULNASTRANSPORT-PAYLOAD-CONTAINER-INFORMATION` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-ULNASTRANSPORT-PDU-SESSION-ID` | CONDITIONAL | EXECUTABLE | Supported | yes | — |
| `R-ULNASTRANSPORT-REQUEST-TYPE` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-ULNASTRANSPORT-S-NSSAI` | CONDITIONAL | EXECUTABLE_WITH_CONTEXT | Supported | yes | — |
| `R-UNKNOWN-ADDITIONAL-PARAMETER-LAYOUT` | ELEMENT_LAYOUT | DELEGATED | Partial: supported layout steps | yes | — |
| `R-URSP-CONNECTION-CAPABILITY-IDENTIFIER-ELEMENT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |
| `R-URSP-RULE-ENFORCEMENT-REPORT-LAYOUT` | ELEMENT_LAYOUT | EXECUTABLE | Partial: supported layout steps | yes | — |

## Notes

- "Referenced by full schema" means the rule id is reachable from field/message metadata, including through rule-to-rule references. An unreachable rule would still be decoded and validated at Load; it is not deleted from the formal registry.
- A "Next step" of "—" means no rule-specific missing feature was identified beyond the kind-level caveat in the readiness table. It is not a claim that the whole kind is fully executable.
- The engine never silently skips a rule. A rule that is not executable is reported through `UNSUPPORTED_RULE`, `INCOMPLETE_RULE`, `DELEGATION_REQUIRED` or another typed error when an operation reaches it.
- This matrix is an implementation-readiness audit. It is not a claim that the whole NAS schema decodes or encodes; full NAS Decode, Encode and round-trip were not exercised in round 1.
