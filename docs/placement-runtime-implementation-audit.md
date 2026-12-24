# Placement Runtime Implementation Audit

Date: 2026-12-24  
Repository: `odango-chan/nas-codec`  
Baseline: `main` at `9ace711c277d88e6280b5d5542d213454d60d0fa`  
Scope: generic execution of the existing NAS Placement contract. This work is separate from PR #26 (R1 Load / Decode / Encode API cleanup).

## 1. Current implementation

The descriptor loader already:

- reads `variable_position` and `placement_rule_id`;
- resolves the referenced Placement rule into `Field.Placement`;
- converts `NasPlacementRule` and its segments;
- validates that Placement field references resolve.

PR #28 enables the Placement rule kind for non-empty rules and now has two runtime paths: fixed-coordinate segments in both ordinary value and Element Layout paths, and sequential/framed segments in the Element Layout path. The sequential path reuses the existing layout interpreter for length fields, nested messages, and repeated elements with explicit count or named-length boundaries. Empty placeholders remain non-executable; unsupported segment shapes remain fail-closed. Placement-owned fields are excluded from the parent field pass. Element Layout segments execute at the declared anchor against the same parent encoder/decoder, using a segment-relative bit offset so named-length dependencies can span segments. Variable-length anchors must establish an explicit boundary; an unframed bytes value or container-end list cannot consume trailer bytes.

## 2. Registry inventory

The current NAS Registry contains ten `TRAILER_AFTER_BLOCK` rules:

| Rule | Anchor | Segment content |
|---|---|---|
| `R-QOSRULE-TRAILER-OCTETS` | `packet_filter_list` | precedence; shared segregation/QFI octet |
| `R-5GMM-CIPHERING-DATA-SET-TRAILER` | `c0` | two spare/length octets, applicability masks, validity time/duration, TAI length/list |
| `R-5GMM-LADN-INFORMATION-TAI-TRAILER` | `dnn_value` | TAI-list length and TAI-list value |
| `R-5GMM-NSSRG-BLOCK-TRAILER` | `snssai` | repeated NSSRG values |
| `R-5GMM-EXT-CAG-ENTRY-TRAILERS` | `cag_ids` | additional-info length and repeated items |
| `R-5GMM-NSAG-ENTRY-TRAILERS` | `snssai_list` | priority octet and optional TAI-list message |
| `R-5GMM-EXT-LADN-ENTRY-TRAILERS` | `dnn_value` | S-NSSAI length/value and TAI-list length/value |
| `R-ON-DEMAND-NSSAI-INFORMATION-TRAILER` | `on_demand_snssai` | optional three-octet timer |
| `R-PDU-ADDRESS-SMF-LINK-LOCAL-PLACEMENT` | `pdu_address_information` | optional 16-octet address after a oneof |
| `R-PROTOCOL-DESCRIPTION-PAYLOAD-INFORMATION-LIST-PLACEMENT` | `rtp_header_extension_information` | optional length-delimited repeated list |

The inventory demonstrates that Placement is not a QoS-only feature. The common interpreter must cover scalar fields, segment-relative bit fields, length fields, bytes, nested messages, repeated lists, optional fields, and oneof anchors.

See [the clause-by-clause review](placement-spec-review.md) for corrected attribution and the separate Registry v8 integration.

## 3. Formal descriptor inventory result (2026-12-24)

The required CI inventory test loads the pinned full NAS descriptor from ca-schemas and resolves all ten Placement plans. All ten anchors now resolve to the message Element Layout where one exists. In particular, R-QOSRULE-TRAILER-OCTETS anchors to the packet_filter_list oneof; the formal QoS layout represents its alternatives as ordinary field steps (packet_filter_identifiers and packet_filters), not a ONE_OF_VARIANT step. The runtime now recognizes the selected oneof member field as the oneof anchor, and a synthetic round-trip test covers selected versus unselected branches.

The same inventory currently finds **24 Placement segments, 0 executable against the current formal Schema metadata, and 24 fail-closed**. This is an explicit capability result, not a passing claim that the ten rules are implemented:

| Blocking metadata / shape | Segments | Meaning |
|---|---:|---|
| Optional/conditional presence is not machine-readable | 16 | Encode/Decode cannot determine whether the field is present without guessing. |
| Missing wire width, framing, or executable nested layout | 5 | The field has no explicit width/boundary, or its nested value has no executable layout. |
| Incomplete length/delegation metadata | 2 | A length field has no declared width, or a field depends on an unsupported delegated codec. |
| Undeclared bit gap | 1 | The QoS segregation/QFI octet leaves a bit not represented by a field or declared fixed region. |

For QoS specifically:
- Segment 1 (qos_rule_precedence) has no segment-relative bit coordinates. Its numeric range is not a substitute for a declared wire width.
- Segment 2 (segregation + qos_flow_identifier) has declared bit positions but leaves the remaining high bit undeclared. The codec must not silently treat that bit as spare or force it to zero without a schema declaration.

No ca-schemas files were changed. Do not infer widths, spare bits, list boundaries, or optional presence from notes, comments, field names, or numeric ranges. The current code therefore validates the generic anchor integration and fails closed on all 24 formal segments. The runtime now has a schema-driven sequential segment interpreter alongside the fixed-coordinate codec. It reuses the existing Element Layout interpreter for length fields, nested messages, repeated elements with explicit counts or named lengths, and structured conditions. All segments in one Placement rule execute against the same parent encoder/decoder, with a segment-relative bit offset, so named-length dependencies can span segment boundaries. Synthetic round trips cover a counted repeated segment and a named length in one segment measuring a scalar in the next. Unframed bytes, unbounded repeated lists, missing widths, missing conditions, and undeclared gaps remain fail-closed. The remaining 24 formal segments are blocked by current Registry metadata, not by a missing generic interpreter; resolve those metadata gaps with the Schema owner rather than patching protocol heuristics into the codec.

## 4. Runtime design constraints

1. Build one immutable Placement execution plan during schema loading. Do not interpret free-form notes.
2. Validate the rule kind, anchor, ordered segment indices, field references, duplicate references, field-to-rule ownership, and segment-relative coordinates. Keep intentionally empty unsupported placeholder rules loadable; reject them when an operation attempts to execute them.
3. Treat each segment as a relative coordinate scope. Fields sharing a segment must be composed into the same segment buffer; they must not overwrite each other. Fixed-coordinate fields use the same layout interpreter as sequential/framed fields in Element Layout execution; the ordinary value path remains limited to fixed-coordinate segments. Element Layout hooks run after FIELD, REPEATED_ELEMENT, and ONE_OF_VARIANT anchors, including nested CONDITIONAL_BLOCK sequences. LENGTH_FIELD is deliberately not an anchor: it emits only a prefix, not the completed block. Placement-owned fields are skipped by the ordinary layout field pass. A declared anchor must exist in the selected Element Layout. When a Placement trailer follows a potentially unbounded anchor, terminal consumption is disabled; explicit lengths, named lengths, fixed child layouts, and known counts may establish the boundary. Unframed bytes fields and container-end lists before another block are rejected symmetrically by Encode and Decode. Overlapping ranges, undeclared bit gaps, optional fields without machine-readable presence conditions, and cross-segment shared-octet composition remain fail-closed.
4. Encode the anchor first, then encode applicable segments in declared segment order using the same field codecs and length/count derivation already used by ordinary value fields.
5. Decode must use the same plan and preserve the parent element boundary. A variable-length anchor/container must be bounded so it cannot consume bytes assigned to Placement segments.
6. A count rule validates element count; it is not a substitute for a declared wire boundary.
7. Unknown Placement kinds, unknown field layouts, ambiguous segment sizes, and unresolved presence must fail closed with the Placement Rule ID and affected field. An intentionally empty unsupported placeholder must remain loadable for registry-level compatibility, but must fail closed if an operation references it.
8. Keep the public API unchanged. Do not add Parse, Validate, Validator, or Serialize APIs. Do not add message-name or field-name special cases.

## 5. Known Schema gaps

### QoS Rule minimal reproduction

The pinned Registry metadata does resolve both QoS conditional rules correctly:

- `R-QOSRULE-PRECEDENCE` controls `qos_rule_precedence`.
- `R-QOSRULE-QFI-OCTET` controls both `segregation` and `qos_flow_identifier`.
- The Placement anchor resolves to the `packet_filter_list` oneof.

The two remaining blockers are metadata, not condition evaluation:

1. `qos_rule_precedence` is a conditional `uint32` with value range 0..255, but the field declares no segment-relative octet/bit width. The codec deliberately does not infer an 8-bit wire width from the numeric range.
2. `segregation` occupies bit 7 and `qos_flow_identifier` occupies bits 6..1 of the trailer octet. Bit 8 remains undeclared. The codec does not silently treat it as a spare bit or synthesize a zero.

`TestPlacementQoSRuleMinimalReproduction` locks these facts against the pinned formal descriptor: conditions and the oneof anchor must resolve, while segment 1 fails for missing wire width and segment 2 fails for the undeclared bit gap.

### On-demand NSSAI

`R-ON-DEMAND-NSSAI-INFORMATION-TRAILER` references `slice_deregistration_inactivity_timer`, which is optional and variable-position but has no machine-readable presence condition. Its notes describe the “three octets remaining” condition. Runtime must not parse notes or infer this condition. Until the Schema supplies a machine-readable boundary/presence expression or marks the rule incomplete, this case must fail closed.

## 6. Implementation sequence

- **P0 — Plan construction and validation: IMPLEMENTED in PR #28.** Build immutable message-local plans during schema loading; resolve field and oneof anchors; verify that every segment field belongs to the same message, is marked `variable_position`, references the same Placement rule, and is listed exactly once. Keep intentionally empty unsupported placeholders loadable without producing a plan. Executable fixed-width Placement plans are now invoked by both value and Element Layout paths.
- **P1 — Fixed-coordinate segments and anchor integration: IMPLEMENTED.** `placement_segment.go` compiles segment-relative scalar/bytes bit ranges, rejects overlaps and undeclared bit gaps, composes multiple fields in one octet, and provides symmetric Encode/Decode helpers. The ordinary value path supports fixed-coordinate segments; Element Layout uses the common step interpreter for both fixed and sequential segments. Synthetic tests cover shared-octet scalar fields, fixed bytes, overlap/gap rejection, ordinary value field-anchor round trips, and Element Layout field-anchor round trips. Cross-segment shared-octet composition remains fail-closed.
- **P1b — Anchor integration:** emit/decode compiled fixed-width segments immediately after their field or oneof anchor, and reserve their bytes from the parent value boundary.
- **P2 — Length-delimited segments:** reuse existing length derivation, nested-message and delegated-value codecs.
- **P3 — Repeated/list segments and anchor bounding:** implement parent-end-aware trailer reservation so container-end lists cannot consume trailer bytes.
- **P4 — Optional/conditional segments and oneof anchors:** use existing message-local condition evaluation; block unresolved external/semantic-only conditions.
- **P5 — Formal regression:** all ten registry rules, full descriptor tests, full suite, race, and the original 408-sample replay with before/after per-sample comparison.

## 7. Required regression coverage

- zero, one, and multiple list elements;
- fixed and variable-length anchors;
- segment-relative fields and multiple fields sharing one octet;
- optional fields absent, present with zero, and present with non-zero values;
- conditional branches and oneof anchors;
- length/count mismatch, truncation, extra trailing octets, invalid segment ordering, duplicate field references, unknown Placement kind, and missing placement metadata;
- QoS full/delete/modify branches, including the expected `INCOMPLETE_RULE` for the genuinely unknown packet-filter component. Placement support must not turn that sample into success or mask the delegated-rule error.

## 8. Explicit non-goals

- No change to PR #26 or its R1 API work.
- No schema/protocol reinterpretation to accommodate the current runtime.
- No weakening of length, boundary, or fail-closed checks.
- No SHA-256 / LoadOptions cleanup and no unrelated NAS/NGAP/PFCP work.
