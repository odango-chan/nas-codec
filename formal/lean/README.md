# Formal Placement proof experiment — Phase 0 through Phase 8-M (plus 3-D/3-E/3-F/3-G/3-H/3-I/3-J/3-K/3-L/3-M/3-N/3-O/3-P/3-Q, 4-B/4-C/4-D/4-E/4-F/4-G/4-H/4-I, 5-B/5-C/5-D/5-E/5-F/5-G/5-H/5-I/5-J/5-K/5-L, 6-B/6-C/6-D/6-E/6-F/6-G/6-H/6-I, 7-C/7-D/7-E/7-F/7-G/7-I/7-J)

This isolated Lean 4 experiment does not change the Go codec, Descriptor contract, public API, or runtime behavior.

## Kernel-checked properties

- **Unique bit ownership:** coverage plus pairwise disjointness gives exactly one owner for each in-range bit.
- **Bounded field round trip:** an in-range field value is recovered from its finite-width representation.
- **Generic offset field:** for arbitrary natural-number bit offset and width, a field placed at that offset is recovered exactly when its value fits the declared width.
- **Lower-field non-interference:** adding a disjoint lower field whose end is at or before the selected field's offset does not change the selected field's decoded value.
- **Higher-field non-interference:** adding a field at the selected field's end offset does not change the selected field's decoded value.
- **Gapped higher-field non-interference:** a higher field may start after an arbitrary gap; any field whose start is at or beyond the selected field's end cannot change its decoded value.
- **Two-sided field extraction:** any aggregate of lower bits proven to fit below the selected offset and any disjoint higher field (with an arbitrary gap) can coexist without changing the selected field. The lower aggregate bound is an explicit premise; deriving it from an arbitrary field list remains a separate obligation.
- **Inductive packed field-list bound:** for a high-to-low ordered list of non-overlapping fields, where every field fits its declared width and every lower field ends before the preceding field begins, the sum of all field contributions is strictly below the enclosing segment limit. This removes the need to assume the aggregate lower-bit bound for this ordered layout class.
- **Arbitrary packed sides extraction:** for any finite list of valid higher fields whose starts are at or above the selected field's end, and any lower suffix satisfying the packed-layout bound, the selected field is recovered exactly. The higher-field list need not be adjacent, ordered, or fixed in length; the lower suffix is constrained by `PackedBelow`.
- **Selected-field uniqueness across equal encodings:** if two independently composed layouts have the same selected field offset and width, valid packed lower suffixes, valid higher fields, and equal encoded segment values, then their selected field values must be equal—even when all surrounding fields differ.
- **Whole ordered-layout value uniqueness:** for any finite fixed ordered layout (corresponding field offsets and widths agree), if both value lists satisfy the packed non-overlap and width constraints and their encoded segment integers are equal, then every corresponding field value is equal. Arbitrary gaps and any finite number of fields are supported.
- **Width-multiple non-interference:** adding any multiple of the selected field's modulus at its bit offset leaves the decoded field unchanged. This abstracts the combined contribution of fields wholly above it; it is not yet a complete arbitrary multi-field layout proof.
- **Checked field encoding:** for arbitrary natural-number width and value, in-range values are accepted, out-of-range values are rejected, and accepted values decode to the original value. This explicitly models overflow rejection rather than silent modulo truncation.
- **Concrete 8-bit segment:** the 3|2|3 layout round-trips in both directions, fits in one octet, and is injective over its valid field domain.
- **Generic little-endian integer model:** fixed-width octet-list encode/decode round trips in both directions, plus a Lean `ByteArray` bridge. This is an arithmetic representation lemma, not a claim about the Go wire primitive.
- **Go-aligned MSB-first octet model:** added big-endian fixed-width encode/decode round trips in both directions. This matches the byte order of the Go `readBitsAt` / `writeBitsAt` primitive for octet-aligned fields. An additional arbitrary-width field model now pads unused low bits in the final octet and proves round-trip recovery for widths not divisible by eight. The same model is bridged to Lean `ByteArray`, with an explicit `UInt8` conversion round trip. The descriptor coordinate transform `(octet - 1) * 8 + (8 - msb)` is now defined and bounded to its declared octet. A fixed-size MSB-first segment field round trip is also proved for arbitrary bit offsets, provided the field fits the segment. Both this arbitrary-offset theorem and its exact descriptor `(octet, msb)` application are bridged to Lean `ByteArray`. Composition of multiple adjacent/disjoint fields remains to be proved.
- **ByteArray boundary:** a bounded octet is converted to a Lean `ByteArray` and decoded back exactly; empty input is rejected.

CI builds the explicit Lean target, prints axiom dependencies for every listed theorem, and fails if any audited theorem is missing or sorryAx appears.

## Phase 1 — shared-buffer composition

Phase 1 adds `SharedBufferProof.lean` and proves the bridge from the generic packed-field composition model to a concrete fixed-size Lean `ByteArray`:

- A finite list of placed fields is serialized into one shared, fixed-size MSB-first octet buffer.
- The ByteArray / UInt8 conversion preserves the complete packed segment integer.
- A selected field can be recovered while arbitrary finite higher and lower field contributions coexist in that same buffer, provided the packed-layout, disjointness and segment-bound premises hold.
- The proof keeps the coordinate conventions explicit: `PlacedField.offset` is an LSB-relative integer offset; descriptor `(octet, msb)` coordinates are translated to it with `descriptorLsbOffset`.

This closes the mathematical ByteArray composition gap for the abstract packed-field model. It does **not** yet prove that Go's in-place `writeBitsAt` loop preserves neighboring fields, nor that the Go `readBitsAt` loop refines the Lean decoder.

CI builds all Lean proof modules and checks the axiom audit for the registered theorem sets. `sorryAx` remains forbidden.

## Phase 2-A — imperative-style Go bit-loop model

Phase 2-A adds `GoBitLoopProof.lean`. It models the bit-by-bit control flow used by Go `readBitsAt` and `writeBitsAt` over a Boolean MSB-first stream:

- The writer advances a cursor one bit at a time and selects source bits from most-significant to least-significant order.
- The reader visits the same cursor range in the same order.
- Reading the exact in-range field immediately after the writer loop recovers the source bit sequence.
- Every bit outside the writer's half-open destination interval is preserved.
- The in-range read-after-write theorem explicitly requires the destination interval to fit the existing stream.

This is an algorithm-level model of the loop structure and establishes the neighboring-bit preservation invariant. It is not yet a full machine-level refinement of the Go source: the remaining bridge must formalize the Go byte mask / bitwise OR / AND-NOT operations, the mapping between `[]byte` and the Boolean stream, the `uint64` domain and width constraints, and the Go bounds/error behavior. No production Go code is modified.

The formal CI builds all proof modules and checks the Phase 0, Phase 1 and Phase 2-A theorem axiom audits; `sorryAx` is forbidden.

## Phase 2-B — Go byte mask operation

Phase 2-B adds `GoByteMaskProof.lean`, using Lean's fixed-width `BitVec 8` model for the actual single-octet mask operations in Go `writeBitsAt`:

- The MSB-relative mask is `1 << (7 - bitFromMSB)`, with the valid bit index represented by `Fin 8`.
- The set branch models `octet |= mask`.
- The clear branch models `octet &^= mask` as `octet &&& ~~~mask`.
- `go_byte_mask_sets_selected_bit` proves the selected bit equals the source bit.
- `go_byte_mask_preserves_other_bits` proves every other bit in the same octet is unchanged.

These are fixed-width bitvector theorems, audited by Lean CI. They close the single-octet mask-operation proof gap, but do not by themselves prove the full Go source function. Phase 2-C addresses the quotient/remainder coordinate calculation and the 64-bit source mask; the actual `[]byte`-to-stream array refinement, multi-octet loop composition, and caller bounds/error preconditions remain open. No production Go code is modified.

## Phase 2-C — Go byte coordinates and uint64 source mask

Phase 2-C adds `GoByteIndexProof.lean` and proves the arithmetic and fixed-width source-bit facts used by the Go loops:

- `go_byte_coordinate_reconstruct`: every stream bit index is exactly `8 * (i / 8) + (i % 8)`.
- `go_byte_coordinate_in_range`: `i % 8` is always a valid intra-octet coordinate.
- `go_byte_coordinate_octet_in_range`: if the stream index is below `octetCount * 8`, then `i / 8` selects an existing octet.
- `go_byte_array_stream_bit`: the bounded byte-list stream model selects exactly byte `i/8` and bit `7-(i%8)`; `get_stream_bit_map_range` proves the finite stream indexing step.
- `go_uint64_mask_extracts_source_bit`: the fixed-width `BitVec 64` model of Go's `value & (1 << shift) != 0` selects exactly the requested source bit for a valid shift in `0..63`.

These results make the quotient/remainder coordinate transform, bounded byte-list stream view, and uint64 mask semantics explicit. The byte-list theorem is a mathematical model of the Go slice indexing pattern; it is not yet a proof that Go `[]byte` / `byte` values refine Lean `BitVec 8`. The UInt8/ByteArray representation bridge, in-place byte-array update relation, width restrictions at callers, and multi-octet read/write loop composition remain separate obligations.

## Phase 2-D.1 — UInt8 representation bridge

Phase 2-D.1 adds `GoUInt8BridgeProof.lean`:

- `goByteView` views a Lean `UInt8` as a fixed-width `BitVec 8`.
- `go_uint8_view_roundtrip` and `go_uint8_view_reverse` prove both conversion directions are exact.
- `goUInt8SliceView` maps a byte list pointwise, preserves length, and round-trips back to `UInt8`.

This is a representation bridge for the mathematical model, not a proof of Go memory semantics.

## Phase 2-D.2 — indexed octet update

Phase 2-D.2 adds `GoByteUpdateProof.lean` and proves the functional list model of Go's indexed byte update:

- `go_update_octet_length`: updating an octet preserves list length.
- `go_update_octet_selected`: the selected octet is updated.
- `go_update_octet_other`: every other octet is unchanged.
- `go_update_octet_selected_bit`: the selected bit is set to the source bit.
- `go_update_octet_other_bit`: all other bits in the selected octet are preserved.

These results still do not compose the multi-octet read/write loop.

## Phase 2-E — Go byte-list loop composition

Phase 2-E adds `GoByteLoopProof.lean` and closes the byte-list loop-composition
gap for the abstract model:

- `go_byte_array_bits_update_octet`: one indexed octet update corresponds
  exactly to setting the same bit in the flattened MSB-first stream
  `goByteArrayBits`.
- `goWriteBitsOctets` mirrors the Go `writeBitsAt` loop's cursor, quotient/
  remainder coordinates, source-bit selection and byte-mask update. It
  preserves the byte-list length, and `go_write_bits_octets_stream` proves its
  flattened stream is exactly `writeBitsLoop`.
- `goReadBitsOctets` is the direct byte-indexed read loop; it equals
  `readBitsLoop` on the flattened stream under the explicit fit premise
  `start + width ≤ octets.length * 8`.
- `go_read_after_write_bits_octets`: reading the written range through the
  byte-indexed loop recovers `valueBitsMSB width value`.
- `go_write_bits_octets_preserves_outside` and
  `go_read_bit_at_octets_outside_after_write`: every bit outside the written
  interval is preserved, including when observed through the direct
  byte-indexed read.

The fit premise and the MSB-first coordinate convention are explicit. This is
still a mathematical model over `List (BitVec 8)`, not a machine-level
refinement of Go `[]byte` memory operations. Go `int` overflow, negative
offsets, slice bounds checks, error returns, and caller width limits remain
outside this proof.

## Phase 3-A — Length-prefix decoding and consumption boundaries (F02)

Phase 3-A adds `LengthBoundaryProof.lean` and starts the F02 length/boundary
model:

- `decode_octets_lt` and `decode_big_endian_octets_lt`: a valid octet list
  decodes below `256 ^ length`.
- `readLengthAt` reads a big-endian length prefix at a cursor and returns
  `(value, cursorAfter)`. `read_length_at_value_lt` proves the value fits the
  byte width; `read_length_at_truncated` proves an insufficient prefix returns
  `none`; `read_length_at_encoded` proves a prefix produced by
  `encodeBigEndianOctets` reads back exactly for an in-range value.
- `followingOctetsEnd` models the exclusive "following octets" boundary.
  `following_octets_end_sound` proves a successful check returns
  `cursorAfter + declared`, stays within the limit, and consumes exactly
  `declared`; `following_octets_end_rejects` proves an over-limit boundary is
  rejected.
- `inclusiveOctetsEnd` models a length that includes its own width.
  `inclusive_octets_end_sound` proves the exact end, `width ≤ declared`, the
  limit bound, and payload length `declared - width`;
  `inclusive_octets_end_rejects_short` / `..._beyond` prove short and
  over-limit cases are rejected.
- `read_length_at_encoded_following_boundary` and
  `read_length_at_encoded_inclusive_boundary` compose prefix decoding with the
  corresponding boundary checks.

The read function is width-generic in this model; Go's caller restriction to
one/two octets is an explicit precondition still to be connected. This phase
does not model `LENGTH_WIDTH` case selection, length derivations, counts,
named-field lengths, constant-length measures, conditional/overlapping
boundaries, or Go integer/source refinement.

## Phase 3-B — Go width restriction, constant and named-field length measures

Phase 3-B adds `LengthMeasureProof.lean`:

- `readLengthAtGo` wraps `readLengthAt` with Go's one/two-octet width
  restriction. `read_length_at_go_success_width` proves any successful read has
  width one or two; `read_length_at_go_value_lt` proves the value is below
  65536; `read_length_at_go_encoded` and `read_length_at_go_truncated` preserve
  the encoded-prefix and truncation results.
- `constantExclusiveEnd` / `constantInclusiveEnd` model Go's constant-length
  measure. The soundness theorems give the exact boundary, the limit bound and
  the payload span; rejection theorems cover over-limit and inclusive-short
  cases.
- `namedLengthBoundary` requires the declared length to equal the named field's
  expected value and fit the limit; its soundness and rejection theorems cover
  the matching boundary, mismatch and over-limit cases.
- `namedLengthValue` models Go's inclusive named-length subtraction of the
  length-field width (`declared - width`) and the exclusive identity
  (`declared`), with a short inclusive value rejected.

This remains an abstract arithmetic model. It does not prove the actual
descriptor's `LENGTH_WIDTH` case selection, how a named field's runtime value
is obtained, count fields, conditional/overlapping boundaries, `int`/`uint64`
overflow, or Go source refinement.

## Phase 3-C — LENGTH_WIDTH case selection

Phase 3-C adds `LengthWidthProof.lean` and starts the selection model for
`evaluateLengthWidthRule`:

- `LengthWidthCase` records a discriminator value, selected width and optional
  message-direction restriction.
- `lengthWidthHasDirectionError` models Go's `CONDITION_VIOLATION` when a
  matching directional case is evaluated with an unknown caller direction.
- `lengthWidthCandidates` collects widths of value-matching cases whose
  direction is unrestricted or matches the caller direction.
- `selectLengthWidth` uses the default when there are no candidates, returns
  the unique candidate width, and rejects conflicting candidate widths.

The five audited theorems establish:

- `select_length_width_direction_error` — a matching directional case with an
  unknown caller direction rejects;
- `select_length_width_no_candidates` — no candidate returns the default;
- `select_length_width_unique` — a unique candidate returns its width;
- `select_length_width_conflict` — two distinct candidate widths reject;
- `select_length_width_ok_all_candidates` — every successful non-empty result
  equals every candidate width.

This models the selection arithmetic and fail-closed conflict/direction rules,
not the actual descriptor's field lookup, how the discriminator value or
message direction is obtained, or the Go source implementation.

## Phase 3-D — contiguous-layout validator soundness (F03)

Phase 3-D adds `PlacementValidationProof.lean`:

- `checkContiguous` is a simple validator: each field must start at the current
  cursor and advances the cursor by its declared width; acceptance returns the
  total segment length.
- `FieldsOrdered` captures the resulting start/advance invariant.
- `check_contiguous_ordered`, `check_contiguous_length_ge` and
  `fields_ordered_member_start_ge` establish the ordering and lower-bound
  invariants.
- `fields_ordered_disjoint` proves ordered fields are pairwise disjoint.
- `check_contiguous_covers` proves accepted fields cover `[cursor, length)`.
- `check_contiguous_accepts_sound` composes coverage and disjointness;
  `check_contiguous_unique_owner` derives unique bit ownership from the
  existing `segment_has_unique_owner` theorem.
- `check_contiguous_rejects_gap` shows a field not starting at the cursor is
  rejected.

This is a contiguous fixed-width validator model. It does not prove the actual
Placement compiler, variable-length/conditional fields, zero-width overlap
semantics beyond this validator, all 24 Placement segments or the Go source
implementation.

## Phase 3-E — length-derived element count arithmetic (F02)

Phase 3-E adds `LengthCountProof.lean`:

- `countFromBits` derives a repeated-element count from a total bit length, a
  header bit length and an element bit width (zero width is treated as no
  derivable count).
- `count_from_bits_zero_width` and `count_from_bits_nonzero` cover the zero and
  positive-width cases; `count_zero_when_total_lt_header` covers a total
  shorter than the header.
- `count_times_element_le` and `count_derived_le_total` show the derived count
  times element width (and header + that product) fits within the total.
- `count_remainder_lt` shows the leftover length is smaller than one element.

This is abstract arithmetic for a count derivation. It does not prove the
actual Runtime length derivation/count parser, malformed-length policy,
variable element widths, conditional blocks or Go source refinement.

## Phase 3-F — sequential placement composition

Phase 3-F adds `PlacementCompositionProof.lean`:

- `shiftFields` shifts every field of a layout by a fixed bit offset;
  `FieldsWithin` states that a layout's fields lie inside its segment length.
- `shift_fields_pairwiseDisjoint` preserves pairwise disjointness under a
  uniform offset.
- `covers_append_shift` composes coverage of two consecutive segments into
  coverage of the concatenated layout.
- `pairwise_disjoint_append_shift` composes disjointness across the two
  segments, provided the left layout stays within its length.
- `composed_layout_unique_owner` composes the two results into unique bit
  ownership for the combined segment via `segment_has_unique_owner`.

This is fixed-width sequential segment composition. It does not prove the R1
Element Layout interpreter, variable/conditional/repeated/nested blocks, all
24 Placement segments or Go source refinement.

## Phase 3-G — exact length/count remainder equivalence (F02)

Phase 3-G adds `LengthExactProof.lean`:

- `count_exact_iff` proves that the derived length equals the total exactly
  when `(total - header) % elementBits = 0` (with header within total and
  nonzero element width).
- `count_remainder_eq_zero_iff` proves the same exactness condition via the
  remainder `total - derivedLength` being zero.

This is exact-count arithmetic only. It does not prove the actual Runtime
length derivation/count parser, malformed-length policy, variable widths or
Go source refinement.

## Phase 3-H — exact length-width failure characterization

Phase 3-H adds `LengthWidthNoneIffProof.lean`:

- `select_length_width_none_iff` proves length-width selection returns `none`
  exactly when a direction error occurs or two distinct candidate widths exist.

This is a failure characterization for the abstract LENGTH_WIDTH selection
model. It does not prove the actual Runtime length derivation/count parser,
malformed-length policy, variable widths or Go source refinement.

## Phase 3-I — exact length-width success characterization

Phase 3-I adds `LengthWidthSomeIffProof.lean`:

- `select_length_width_some_iff` characterizes `some w` exactly: no direction
  error, every candidate width equals `w`, and `w` is either the default or a
  candidate.

This is a success characterization for the abstract LENGTH_WIDTH selection
model. It does not prove the actual Runtime length derivation/count parser,
malformed-length policy, variable widths or Go source refinement.

## Phase 3-J — placement shift algebra

Phase 3-J adds `PlacementShiftAlgebraProof.lean`:

- `shiftFields_shiftFields` proves shifting by `b` and then `a` is the same as
  shifting by `a + b`.
- `shiftFields_zero` proves shifting by zero leaves a segment unchanged.

This is an algebraic property of the abstract placement-shift helper. It does
not prove the R1 Element Layout interpreter, variable/conditional/repeated/
nested blocks or Go source refinement.

## Phase 3-K — placement shift structure

Phase 3-K adds `PlacementShiftStructureProof.lean`:

- `shiftFields_append` proves shifting distributes over list append.
- `shiftFields_length` proves shifting preserves the number of fields.

These are structural properties of the abstract placement-shift helper. They do
not prove the R1 Element Layout interpreter, variable/conditional/repeated/
nested blocks or Go source refinement.

## Phase 3-L — placement shift membership

Phase 3-L adds `PlacementShiftMembershipProof.lean`:

- `shiftFields_mem_iff` characterizes shifted-field membership: a field belongs
  to a shifted segment exactly when it is the image of some source field under
  the same shift.

This is a membership property of the abstract placement-shift helper. It does
not prove the R1 Element Layout interpreter, variable/conditional/repeated/
nested blocks or Go source refinement.

## Phase 3-M — placement shift fields-within preservation

Phase 3-M adds `PlacementShiftWithinProof.lean`:

- `shiftFields_fieldsWithin` proves a fields-within bound shifts with the
  segment: `FieldsWithin fields length` implies
  `FieldsWithin (shiftFields offset fields) (offset + length)`.

This is a bounds-preservation property of the abstract placement-shift helper.
It does not prove the R1 Element Layout interpreter,
variable/conditional/repeated/nested blocks or Go source refinement.

## Phase 3-N — placement shift fields-within iff

Phase 3-N adds `PlacementShiftWithinIffProof.lean`:

- `shiftFields_fieldsWithin_iff` proves that shifting a segment preserves the
  fields-within bound exactly, with the bound shifted by the same offset:
  `FieldsWithin (shiftFields offset fields) (offset + length) ↔
  FieldsWithin fields length`.

This is a bounds characterization of the abstract placement-shift helper. It
does not prove the R1 Element Layout interpreter,
variable/conditional/repeated/nested blocks or Go source refinement.

## Phase 3-O — placement shift pairwise-disjointness iff

Phase 3-O adds `PlacementShiftDisjointIffProof.lean`:

- `shift_fields_pairwiseDisjoint_iff` proves that shifting every field by a
  fixed offset preserves pairwise disjointness in both directions.

This is a disjointness characterization of the abstract placement-shift helper.
It does not prove the R1 Element Layout interpreter,
variable/conditional/repeated/nested blocks or Go source refinement.

## Phase 3-P — length-prefix read failure iff truncated

Phase 3-P adds `LengthReadNoneIffProof.lean`:

- `read_length_at_none_iff` proves that reading a length prefix returns `none`
  exactly when the cursor lacks the requested width:
  `readLengthAt data cursor width = none ↔ data.length < cursor + width`.

This is a failure characterization of the abstract length-prefix reader. It
does not prove the actual Runtime LENGTH_WIDTH field lookup, runtime length
derivation/count parser, complete Runtime error mapping or Go source refinement.

## Phase 3-Q — length-prefix read success iff in bounds

Phase 3-Q adds `LengthReadSomeIffProof.lean`:

- `read_length_at_some_iff` proves that `readLengthAt data cursor width` returns
  `some (value, after)` iff the requested width is in bounds, the cursor
  advances by that width, and `value` is the decoded slice.

This is a success characterization of the abstract length-prefix reader. It
does not prove the actual Runtime LENGTH_WIDTH field lookup, runtime length
derivation/count parser, complete Runtime error mapping or Go source refinement.

## Phase 4-A — Condition presence, branch and unknown handling (F04)

Phase 4-A adds `ConditionPresenceProof.lean` and starts the F04 model:

- `ConditionExpr` is a small condition AST: constants, unknown, field
  presence/value tests, negation, conjunction and disjunction.
- `evalCondition` returns `Option Bool` with three-valued short-circuit
  semantics. `unknown` is fail-closed unless the other operand already decides
  the result: `false ∧ unknown = false`, `true ∨ unknown = true`, while
  `true ∧ unknown`, `false ∨ unknown` and `¬unknown` are unknown.
- The eval theorems cover determinism, unknown propagation, and the four
  short-circuit boundary cases for conjunction/disjunction.
- `PresenceRelation` models `biconditional`, `necessary-only` and
  `sufficient-only`; `relationHolds` and `checkPresence` implement their truth
  conditions. `checkPresence` maps an unknown expression to `none` and does not
  guess a branch.
- Presence theorems establish the biconditional iff, necessary-only absent
  acceptance, necessary-only present requirement, and sufficient-only
  true/false behavior.

This is an abstract truth-table/AST model. It does not prove the actual
descriptor condition evaluator, cross-message reference resolution, scope
selection, condition-rule readiness classification, Decode/Encode evaluator
equivalence or Go source refinement.

## Phase 4-B — conditional branch selection and unknown guards

Phase 4-B adds `BranchSelectionProof.lean`:

- `Branch` pairs a guard `ConditionExpr` with a branch tag; `selectBranch`
  scans branches left-to-right and returns the tag of the first true guard.
- `select_branch_nil`, `select_branch_true` and `select_branch_false` cover
  empty, matching and fall-through behavior.
- `select_branch_unknown` proves an unknown guard blocks fall-through
  (fail-closed), rather than selecting a later branch.
- `select_branch_some_mem` proves a selected tag comes from a branch whose
  guard evaluated true; `select_branch_deterministic` proves unique selection.
- `select_branch_none_of_all_false` proves no true guard yields no selection.

This is an abstract branch-selection model. It does not prove the actual
Descriptor branch evaluator, readiness classification, Decode/Encode evaluator
equivalence or Go source refinement.

## Phase 4-C — presence-readiness classification

Phase 4-C adds `ReadinessClassificationProof.lean`:

- `PresenceReadiness` is `ready`, `notReady`, or `unknown`;
  `classifyPresence` maps `checkPresence` into that three-valued outcome.
- `classify_presence_unknown_of_check_none` proves a failed presence check
  yields unknown readiness.
- `classify_presence_ready_iff`, `classify_presence_not_ready_iff` and
  `classify_presence_unknown_iff` characterize the three outcomes exactly.
- `classify_presence_unknown_condition` proves an unknown condition is unknown
  readiness; `classify_presence_biconditional_ready_iff` links the
  biconditional readiness outcome to `present = expr`.

This is an abstract readiness classification over the condition model. It does
not prove the actual Descriptor rule readiness walk, complete message
readiness, Decode/Encode evaluator equivalence or Go source refinement.

## Phase 4-D — rule-list readiness aggregation

Phase 4-D adds `ReadinessAggregationProof.lean`:

- `PresenceRule` carries relation/expression/presence; `ruleReadiness` is the
  per-rule classification; `classifyRules` aggregates with precedence
  `notReady > unknown > ready`.
- `classify_rules_nil` covers the empty rule list.
- `classify_rules_not_ready_of_mem` proves a notReady rule makes the aggregate
  notReady; `classify_rules_not_ready_origin` proves a notReady aggregate has a
  notReady member.
- `classify_rules_unknown_of_no_not_ready` proves an unknown rule (with no
  notReady member) makes the aggregate unknown.

This is abstract rule-list readiness aggregation. It does not prove the actual
Descriptor rule readiness walk, complete message readiness, Decode/Encode
evaluator equivalence or Go source refinement.

## Phase 4-E — ready rule-list characterization

Phase 4-E adds `ReadinessReadyIffProof.lean`:

- `classify_rules_ready_iff` proves rule-list aggregation is ready exactly when
  every member rule is ready.

This is a ready-outcome characterization for the abstract rule-list readiness
aggregation. It does not prove the actual Descriptor rule readiness walk,
complete message readiness, Decode/Encode evaluator equivalence or Go source
refinement.

## Phase 4-F — notReady and unknown rule-list characterizations

Phase 4-F adds `ReadinessOutcomeIffProof.lean`:

- `classify_rules_not_ready_iff` proves aggregation is notReady exactly when
  some member rule is notReady.
- `classify_rules_unknown_iff` proves aggregation is unknown exactly when no
  member is notReady and some member is unknown.

These are outcome characterizations for the abstract rule-list readiness
aggregation. They do not prove the actual Descriptor rule readiness walk,
complete message readiness, Decode/Encode evaluator equivalence or Go source
refinement.

## Phase 4-G — ready rule-list without notReady or unknown members

Phase 4-G adds `ReadinessReadyNoUnknownProof.lean`:

- `classify_rules_ready_iff_no_not_ready_no_unknown` proves rule-list
  aggregation is ready exactly when no member rule is notReady or unknown.

This is a ready-outcome characterization for the abstract rule-list readiness
aggregation. It does not prove the actual Descriptor rule readiness walk,
complete message readiness, Decode/Encode evaluator equivalence or Go source
refinement.

## Phase 4-H — relation-specific presence-readiness characterizations

Phase 4-H adds `ReadinessRelationProof.lean`:

- `classify_presence_necessary_only_absent` proves an absent `necessary-only`
  field is ready regardless of the predicate.
- `classify_presence_necessary_only_present_ready_iff` proves a present
  `necessary-only` field is ready iff the predicate is true.
- `classify_presence_sufficient_only_true_ready_iff` proves a `sufficient-only`
  field with a true predicate is ready iff it is present.
- `classify_presence_sufficient_only_false_optional` proves a `sufficient-only`
  field with a false predicate is ready whether present or absent.

These are relation-specific characterizations of the abstract presence model.
They do not prove the actual Descriptor rule readiness walk, complete message
readiness, Decode/Encode evaluator equivalence or Go source refinement.

## Phase 4-I — relation-specific not-ready characterizations

Phase 4-I adds `ReadinessNotReadyProof.lean`:

- `classify_presence_necessary_only_present_not_ready_iff` proves a present
  `necessary-only` field is notReady iff the predicate is false.
- `classify_presence_sufficient_only_true_not_ready_iff` proves a
  `sufficient-only` field with a true predicate is notReady iff it is absent.
- `classify_presence_biconditional_not_ready_iff` proves a `biconditional`
  field is notReady iff presence and predicate disagree.

These are relation-specific notReady characterizations of the abstract presence
model. They do not prove the actual Descriptor rule readiness walk, complete
message readiness, Decode/Encode evaluator equivalence or Go source refinement.

## Phase 5-A — lexical scope resolution and ambiguity (F05)

Phase 5-A adds `ScopeResolutionProof.lean`:

- `Binding`, `Scope`, `ScopeStack` and `Resolution` (`missing`, `found value`,
  `ambiguous`) model a lexical declaration stack (innermost first).
- `scopeMatches` selects same-name bindings in one scope; `lookupInScope`
  returns missing for zero matches, found for one, and ambiguous for two or
  more.
- `resolveNearest` walks the active stack from innermost to outermost: the
  first scope that declares the name decides, a same-scope ambiguity is never
  resolved by looking further outward, and a missing inner scope falls through
  to the outer stack.

The eleven audited theorems cover scope lookup (missing/unique/ambiguous),
empty resolution, first-found and first-ambiguous decisions, fall-through,
inner shadowing, outer fallback, ambiguity blocking an outer unique binding,
and all-missing stacks. Sibling scopes are outside the active stack by
construction in this model.

This is a lexical-name resolution model. It does not prove dynamic ProtoBuf
instance identity, the actual descriptor reference path evaluator, sibling
discovery, repeated/nested message traversal, Decode/Encode evaluator
equivalence, or Go source refinement.

## Phase 5-B — dynamic instance-stack resolution

Phase 5-B adds `InstanceScopeProof.lean`:

- `InstanceFrame` carries a distinct `instanceId` and a lexical `messageType`;
  `InstanceStack` is the active path from current instance to root.
- `resolveInstanceType` returns the nearest active instance whose
  `messageType` matches; a matching inner frame shadows any outer instance of
  the same type.
- The seven audited theorems cover empty resolution, nearest match,
  fallback, outer shadowing, membership in the active path, matched type
  correctness and sibling exclusion (a resolution result cannot lie outside
  the active path).

This is an instance-path model with explicit instance identity. It does not
prove actual ProtoBuf graph construction, repeated/nested traversal, sibling
discovery, the real descriptor reference evaluator or Go source refinement.

## Phase 5-C — instance-tree active paths

Phase 5-C adds `InstanceTreeProof.lean`:

- `InstanceTree` is a dynamic message-instance tree; `treePaths` enumerates all
  root-to-node active paths.
- `tree_paths_root_mem` and `tree_paths_nil_not_mem` cover root inclusion and
  exclusion of the empty path.
- `tree_paths_nonempty` proves every active path is nonempty;
  `tree_paths_head` proves every active path starts at the tree root.
- `tree_paths_child` proves a child's path prefixed by the parent frame is an
  active path of the parent tree.

This is an abstract nested-instance traversal model. It does not prove actual
ProtoBuf graph construction, child ordering/sibling discovery semantics, the
real reference evaluator, Decode/Encode evaluator equivalence or Go source
refinement.

## Phase 5-D — tree-path resolution head/member composition

Phase 5-D adds `InstanceTreeResolutionProof.lean`:

- `tree_paths_resolution_head_and_member` composes tree-path head-root and
  resolution-membership: resolving an active tree path yields a frame on that
  path and the path starts at the tree's root frame.

This is an abstract composition over the tree-path and instance-scope models.
It does not prove actual ProtoBuf graph construction, child ordering/sibling
discovery semantics, the real reference evaluator, Decode/Encode evaluator
equivalence or Go source refinement.

## Phase 5-E — tree-path resolution type/member agreement

Phase 5-E adds `InstanceTreeResolutionTypeProof.lean`:

- `tree_paths_resolution_matches` composes root-head, resolution-membership and
  matched-message-type: resolving an active tree path yields a frame on the
  path, starts at the tree root and matches the requested message type.

This is an abstract composition over the tree-path and instance-scope models.
It does not prove actual ProtoBuf graph construction, child ordering/sibling
discovery semantics, the real reference evaluator, Decode/Encode evaluator
equivalence or Go source refinement.

## Phase 5-F — tree-path resolution tail on head mismatch

Phase 5-F adds `InstanceTreeFallbackProof.lean`:

- `tree_paths_resolution_tail_of_head_mismatch` proves that if an active tree
  path's root frame does not match the requested message type, resolution on
  the full path is resolution on the path tail.

This is an abstract composition over the tree-path and instance-scope models.
It does not prove actual ProtoBuf graph construction, child ordering/sibling
discovery semantics, the real reference evaluator, Decode/Encode evaluator
equivalence or Go source refinement.

## Phase 5-G — tree-path resolution root on head match

Phase 5-G adds `InstanceTreeHeadMatchProof.lean`:

- `tree_paths_resolution_root_of_head_match` proves that if an active tree
  path's root frame matches the requested message type, resolution returns that
  root frame immediately.

This is an abstract composition over the tree-path and instance-scope models.
It does not prove actual ProtoBuf graph construction, child ordering/sibling
discovery semantics, the real reference evaluator, Decode/Encode evaluator
equivalence or Go source refinement.

## Phase 5-H — tree-path resolution root/tail case split

Phase 5-H adds `InstanceTreeResolutionCasesProof.lean`:

- `tree_paths_resolution_cases` proves the combined case split: an active tree
  path either resolves immediately to its matching root frame, or its root does
  not match and resolution equals resolution on the path tail.

This is an abstract composition over the tree-path and instance-scope models.
It does not prove actual ProtoBuf graph construction, child ordering/sibling
discovery semantics, the real reference evaluator, Decode/Encode evaluator
equivalence or Go source refinement.

## Phase 5-I — instance-resolution soundness

Phase 5-I adds `InstanceResolutionSoundnessProof.lean`:

- `resolve_instance_member_and_type` composes resolution membership with
  matched message type: a successful resolution returns a member of the stack
  whose `messageType` is the requested type.

This is a soundness property of the abstract instance-stack resolution model.
It does not prove actual ProtoBuf graph construction, child ordering/sibling
discovery semantics, the real reference evaluator, Decode/Encode evaluator
equivalence or Go source refinement.

## Phase 5-J — instance-resolution existence from a matching member

Phase 5-J adds `InstanceResolutionExistenceProof.lean`:

- `resolve_instance_some_of_member` proves a stack containing a frame with the
  requested message type resolves to some frame.

This is an existence property of the abstract instance-stack resolution model.
It does not prove actual ProtoBuf graph construction, child ordering/sibling
discovery semantics, the real reference evaluator, Decode/Encode evaluator
equivalence or Go source refinement.

## Phase 5-K — instance-resolution success iff a matching member exists

Phase 5-K adds `InstanceResolutionIffProof.lean`:

- `resolve_instance_some_iff_exists_member` proves resolution succeeds exactly
  when the stack contains a frame with the requested message type.

This is a success characterization of the abstract instance-stack resolution
model. It does not prove actual ProtoBuf graph construction, child
ordering/sibling discovery semantics, the real reference evaluator,
Decode/Encode evaluator equivalence or Go source refinement.

## Phase 5-L — instance-resolution failure iff no matching member

Phase 5-L adds `InstanceResolutionNoneIffProof.lean`:

- `resolve_instance_none_iff_no_matching_member` proves resolution fails exactly
  when no stack member has the requested message type.

This is a failure characterization of the abstract instance-stack resolution
model. It does not prove actual ProtoBuf graph construction, child
ordering/sibling discovery semantics, the real reference evaluator,
Decode/Encode evaluator equivalence or Go source refinement.

## Phase 6-A — message dispatch key and fail-closed lookup (F06)

Phase 6-A adds `MessageDispatchProof.lean` and starts the F06 dispatch/coverage
model:

- `DispatchEntry` records the EPD, selector offset, one-octet message-type
  selector and target message.
- `entriesForEpd` / `entriesForSelector` filter the EPD group and the selected
  message type.
- `dispatchMessage` returns `unknownEpd` for no group, `unknownMessageType` for
  a known group with no selector entry, `found message` for one entry, and
  `ambiguous` for duplicate selector entries.
- The seven audited theorems cover unknown EPD, unknown selector, unique found
  message, duplicate ambiguity, found-result nonempty group/selector, and the
  ambiguity blocking rule.

This is an abstract dispatch-table model. It does not prove selector-offset
agreement across an EPD group, the actual descriptor registry construction,
message header parsing, full descriptor-to-execution-path coverage, or Go
source refinement.

## Phase 6-B — EPD group selector-offset agreement

Phase 6-B adds `DispatchOffsetProof.lean`:

- `groupSelectorOffset` returns the common selector offset of an EPD group, or
  `none` for an empty group or disagreeing offsets.
- `group_selector_offset_empty` / `_some` cover empty and agreeing groups.
- `group_selector_offset_all_agree` proves every member of a group with a
  returned offset carries that same offset.
- `group_selector_offset_conflict` proves two group members with different
  offsets make the group invalid (`none`).
- `dispatch_found_entry` extracts the unique found dispatch entry;
  `dispatch_found_selector_offset` proves a successful dispatch in a group with
  an agreed offset selects an entry at that offset.

This closes the selector-offset agreement sub-property of F06 in the abstract
model. It still does not prove the actual descriptor registry construction,
header parsing or full descriptor-to-execution-path coverage.

## Phase 6-C — message-header selector extraction

Phase 6-C adds `HeaderSelectorProof.lean`:

- `readSelectorAt` reads the one-octet message-type selector at the agreed EPD
  group offset and returns `none` when the header ended before that offset.
- `read_selector_at_some` / `_none` cover successful and truncated header
  reads; `read_selector_at_byte_bound` proves a read selector is a byte.
- `dispatch_found_selector_matches_wire` composes the agreed group offset, a
  successful dispatch and the wire selector at that offset into one entry with
  matching offset, message type and target message.

This closes the abstract header-selector extraction and dispatch-consistency
sub-property. It still does not prove the actual descriptor registry
construction, selector-offset construction from descriptors or full
descriptor-to-execution-path coverage.

## Phase 6-D — registry well-formedness implies unambiguous dispatch (F06)

Phase 6-D adds `RegistryValidationProof.lean`:

- `RegistryWellFormed` requires every nonempty EPD group to have an agreed
  selector offset and every EPD/selector key to occur at most once.
- `registry_well_formed_empty` shows the empty registry is well formed;
  `registry_well_formed_selector_at_most_one` exposes the uniqueness bound.
- `registry_well_formed_not_ambiguous` proves a well-formed registry never
  returns the ambiguous dispatch result.
- `registry_well_formed_selector_unique` proves any two entries under the same
  EPD/selector key are equal.
- `registry_well_formed_group_offset_exists` extracts an agreed group offset;
  `registry_well_formed_dispatch_offset` gives the selected entry's offset and
  message for a successful dispatch.

This is a registry-level invariant model. It does not prove the actual registry
construction, descriptor-derived offsets, full descriptor-to-execution-path
coverage or Go source refinement.

## Phase 6-E — executable registry checker soundness and completeness (F06)

Phase 6-E adds `RegistryCheckerProof.lean`:

- `hasGroupOffset` and `checkRegistry` are executable Boolean checks for
  agreed group offsets and one-entry-per-key uniqueness.
- `has_group_offset_iff` relates the Boolean group-offset check to
  `groupSelectorOffset ... ≠ none`.
- `check_registry_sound` proves checker acceptance implies
  `RegistryWellFormed`; `check_registry_complete` proves every well-formed
  registry is accepted; `check_registry_iff_well_formed` combines both.
- `check_registry_empty` proves the empty registry is accepted.

This connects a concrete checker to the abstract registry invariant. It does
not prove the actual descriptor registry construction, descriptor-derived
offsets, full descriptor-to-execution-path coverage or Go source refinement.

## Phase 6-F — executable registry constructor contract (F06)

Phase 6-F adds `RegistryConstructionProof.lean`:

- `buildRegistry entries` accepts `entries` only when `checkRegistry entries`
  is true, otherwise returns `none`.
- `build_registry_sound` proves any accepted result is the input list and is
  `RegistryWellFormed`; `build_registry_complete` proves every well-formed
  registry is accepted.
- `build_registry_some_iff` characterizes acceptance; `build_registry_none_iff`
  proves rejection exactly when the registry is not well formed.

This connects the checker to a concrete accept/reject constructor contract. It
does not prove the actual descriptor registry construction, descriptor-derived
offsets, full descriptor-to-execution-path coverage or Go source refinement.

## Phase 6-G — end-to-end registry/dispatch/wire consistency

Phase 6-G adds `RegistryDispatchProof.lean`:

- `registry_dispatch_wire_consistent` composes registry well-formedness,
  successful dispatch and a wire selector present at the agreed EPD offset
  into one entry whose offset, message type and target message all agree.

This is an end-to-end abstract consistency theorem over the registry/dispatch/
header-selector models. It does not prove the actual descriptor registry
construction, descriptor-derived offsets, full descriptor-to-execution-path
coverage or Go source refinement.

## Phase 6-H — registry constructor composed with dispatch consistency

Phase 6-H adds `RegistryBuildDispatchProof.lean`:

- `build_registry_dispatch_wire_consistent` composes the executable registry
  constructor with end-to-end dispatch/wire consistency: any accepted registry
  result supports the same offset/type/message agreement.

This is an abstract composition theorem over the constructor and dispatch
models. It does not prove the actual descriptor registry construction,
descriptor-derived offsets, full descriptor-to-execution-path coverage or Go
source refinement.

## Phase 6-I — dispatch found iff a unique selector entry exists

Phase 6-I adds `DispatchFoundIffProof.lean`:

- `dispatch_found_iff_unique_selector` proves `dispatchMessage` returns
  `found message` iff the EPD/selector group is a singleton entry whose
  message is `message`.

This is a characterization of the abstract dispatch table model. It does not
prove the actual descriptor registry construction, descriptor-derived offsets,
full descriptor-to-execution-path coverage or Go source refinement.

## Phase 7-A — micro-message Decode(Encode(x)) round trip (F07)

Phase 7-A adds `MessageRoundTripProof.lean` and starts the F07 message-level
round-trip model:

- `SimpleMessage` has one fixed header octet and an optional payload encoded
  with a one-octet big-endian length prefix.
- `encodeSimple` emits the header alone when the payload is absent, or the
  header plus the length prefix and payload when present.
- `decodeSimple` reads the optional length prefix, checks the following-octets
  boundary and the exact end of the message, then returns the payload slice.
- `decode_encode_simple` proves `Decode(Encode(x)) = x` for every message whose
  payload length is below 256.
- `encode_big_endian_one` is the supporting one-octet length-prefix lemma.

This is a generic micro-message model, not a NAS message-specific codec. It
does not prove the reverse `Encode(Decode(b)) = b`, uniqueness for all inputs,
actual Descriptor-driven layout, multiple/variable fields, conditions,
Placement, or Go source refinement.

## Phase 7-B — canonical reverse message round trip (F07)

Phase 7-B adds `MessageReverseRoundTripProof.lean` and proves the reverse
direction for canonical simple-message bytes:

- `read_length_at_cursor`: a successful `readLengthAt` advances the cursor by
  exactly the requested width.
- `read_length_at_zero_one_value`: a successful one-octet read at cursor zero
  decodes exactly `data.take 1`.
- `encode_decode_simple`: for valid octet bytes and a message decoded by
  `decodeSimple`, `encodeSimple m = data`. The proof derives the unique
  one-octet length prefix, the exact boundary, the payload slice and the
  take/drop split of the original bytes.

Together with Phase 7-A, the simple micro-message satisfies both
`Decode(Encode(x)) = x` (payload length below 256) and canonical
`Encode(Decode(b)) = b` for valid bytes. This remains a generic micro-message,
not the actual Descriptor-driven NAS codec.

## Phase 7-C — two-field fixed-width message round trip

Phase 7-C adds `TwoFieldRoundTripProof.lean`:

- `TwoFieldMessage` has a header octet and two one-octet fields;
  `encodeTwoField` uses one-octet big-endian field encoding and
  `decodeTwoField` accepts exactly three octets.
- `decode_encode_two_field` proves `Decode(Encode(x)) = x` for in-range field
  values.
- `encode_decode_two_field` proves canonical `Encode(Decode(b)) = b` for valid
  octet bytes.
- `encode_two_field_length` proves the encoded message has three octets.

This extends the round-trip model from one header plus optional payload to
three fixed one-octet fields. It still does not prove Descriptor-driven
layouts, variable/conditional/repeated fields, Placement or Go source
refinement.

## Phase 7-D — arbitrary-length one-octet field-list round trip

Phase 7-D adds `OctetFieldListProof.lean`:

- `OctetFieldMessage` has a one-octet header plus any number of one-octet
  fields; `encodeOctetList`/`encodeOctetFields` encode each field with
  one-octet big-endian encoding, and `decodeOctetFields` returns the header
  and remaining fields.
- `encode_octet_list_eq_self` proves the flatMap encoding is the identity on
  valid octet lists.
- `decode_encode_octet_fields` proves `Decode(Encode(x)) = x` for in-range
  header and fields.
- `encode_decode_octet_fields` proves canonical `Encode(Decode(b)) = b` for
  valid octet bytes.

This extends the fixed two-field model to an arbitrary number of fixed
one-octet fields. It still does not prove Descriptor-driven variable-width
layouts, conditional/repeated nested fields, Placement or Go source
refinement.

## Phase 7-E — optional one-octet field presence round trip

Phase 7-E adds `OptionalFieldProof.lean`:

- `OptionalFieldMessage` has a one-octet header and an optional one-octet
  value; `encodeOptional` writes the presence tag and value, and
  `decodeOptional` accepts only canonical one-value/two-value shapes.
- `decode_encode_optional` proves `Decode(Encode(x)) = x` for in-range header
  and optional value.
- `encode_decode_optional` proves canonical `Encode(Decode(b)) = b` for valid
  octet bytes and well-formed optional presence.

This adds optional presence to the octet-field round-trip model. It does not
prove Descriptor-driven condition evaluation, variable-width/repeated nested
fields, Placement, semantic normalization or Go source refinement.

## Phase 7-F — arbitrary-width field-list packing round trip

Phase 7-F adds `FieldListPackingProof.lean`:

- `totalFieldWidth`, `packFieldList`, `unpackFieldList` pack and unpack a list
  of `(value, width)` fields MSB-first into a natural number.
- `packFieldList_lt_pow` proves valid fields pack below `2 ^ totalFieldWidth`.
- `unpack_pack_field_list` proves `Unpack(Pack(fields)) = fields` for every
  in-range field list.
- `pack_unpack_field_list` proves `Pack(Unpack(fields, wire)) = wire` for
  every wire value below the declared total width; `totalFieldWidth_unpackFieldList`
  proves unpacking preserves the width list.

This is an abstract variable-width field-list bit-packing model. It does not
prove Descriptor-driven layouts, conditional/repeated nested fields,
Placement, semantic normalization, byte-level encoding or Go source refinement.

## Phase 7-G — byte-aligned variable-width field-list round trip

Phase 7-G adds `ByteFieldListProof.lean`:

- `encodeFieldListBytes` packs a byte-aligned field list into big-endian
  octets; `decodeFieldListBytes` decodes those octets using stored widths.
- `fieldList_pow_eq_byte_pow` relates the declared bit width to the octet
  count when the total width is byte-aligned.
- `decode_encode_field_list_bytes` proves `Decode(Encode(fields)) = fields`
  for in-range fields with byte-aligned total width.
- `encode_decode_field_list_bytes` proves canonical
  `Encode(Decode(octets)) = octets` for valid octets whose length equals the
  declared byte count.

This adds a byte-level round trip for variable-width fields with a
byte-aligned total width. It does not prove Descriptor-driven layouts,
conditional/repeated nested fields, Placement, semantic normalization or Go
source refinement.

## Phase 7-I — byte-aligned field-list encoded length

Phase 7-I adds `ByteFieldListLengthProof.lean`:

- `encodeFieldListBytes_length` proves the byte-aligned field-list encoder
  emits exactly `totalFieldWidth fields / 8` octets.

This complements the Phase 7-G round trip with an encoded-length property. It
does not prove Descriptor-driven layouts, conditional/repeated nested fields,
Placement, semantic normalization or Go source refinement.

## Phase 7-J — byte-aligned field-list zero-length iff

Phase 7-J adds `ByteFieldListLengthIffProof.lean`:

- `encodeFieldListBytes_length_zero_iff` proves that, for byte-aligned fields,
  the encoder emits zero octets iff the total field width is zero.

This characterizes the encoded length of the abstract byte-aligned field-list
model. It does not prove Descriptor-driven layouts, conditional/repeated nested
fields, Placement, semantic normalization or Go source refinement.

## Phase 8-A — checked overflow and bounded slice errors (F08)

Phase 8-A adds `ErrorBoundaryProof.lean` and starts the F08 error/boundary
model:

- `checkedUInt64Add` returns the exact `UInt64` sum only when
  `left.toNat + right.toNat < 2^64`; otherwise it returns `none` instead of
  wrapping. `checked_uint64_add_sound` gives the exact sum and no-overflow
  premise, `checked_uint64_add_rejects` covers overflow, and
  `checked_uint64_add_zero_left` covers the identity case.
- `sliceWithin` returns `(data.drop offset).take length` only when
  `offset + length ≤ data.length`, otherwise `none`.
  `slice_within_some`/`_take` give successful slices, `slice_within_none`
  rejects truncated requests, `slice_within_bounds` and `_length` state the
  success postconditions, and `slice_within_zero` covers a zero-length read.

This is a generic abstract error model. It does not prove the Go `int`
arithmetic implementation, all Runtime error propagation paths, resource
termination/complexity, or Go source refinement.

## Phase 8-B — invalid simple-message rejection

Phase 8-B adds `MessageRejectionProof.lean` and proves the error boundary of
the F07 micro-message:

- `decode_simple_nil` — an empty message is rejected.
- `decode_simple_header_only` — a header with no payload returns the
  no-payload message.
- `decode_simple_truncated_payload` — a positive declared length with no
  payload bytes is rejected.
- `decode_simple_trailing_bytes` — payload bytes beyond the declared length
  are rejected.
- `decode_simple_excess_length` — a declared length larger than the remaining
  payload is rejected.
- `decode_simple_exact_payload` — an exact-length payload decodes to the
  expected message (with the byte-width precondition).

These are abstract model rejection properties. The model treats octets as
naturals; the byte-bound precondition is not yet enforced inside the generic
`readLengthAt` helper. This phase does not prove the full Runtime error
propagation or Go source refinement.

## Phase 8-C — fail-closed error propagation and first-error origin

Phase 8-C adds `ErrorPropagationProof.lean`:

- `ErrorOutcome` is either `ok value` or `error code`; `bind`, `map` and
  `combine` propagate the first error without continuing.
- `bind_ok`, `bind_error`, `bind_assoc`, `map_ok`, `map_error`,
  `combine_ok_ok`, `combine_error_left` and `combine_ok_right` establish
  short-circuit error propagation and monad associativity.
- `traverse` processes a list left-to-right and stops at the first error.
  `traverse_nil`, `traverse_cons_error`, `traverse_error_origin` and
  `traverse_ok_length` establish nil success, first-error short circuit,
  provenance of any error in an element, and success-length preservation.

This is a generic abstract error-propagation model. It does not map each
Runtime error path/code to this algebra, prove resource termination or prove
Go source refinement.

## Phase 8-D — fuel-bounded traversal resource model

Phase 8-D adds `FuelTraversalProof.lean`:

- `traverseBounded fuel step values` consumes one unit of fuel per element and
  fails closed when fuel is exhausted.
- `traverse_bounded_nil` and `traverse_bounded_zero_cons` cover empty and
  zero-fuel cases.
- `traverse_bounded_some_length_le_fuel` proves a successful result length is
  at most the available fuel; `traverse_bounded_some_length_eq` proves it
  equals the input length.
- `traverse_bounded_enough` proves enough fuel plus success of every element
  step yields a result; `traverse_bounded_insufficient` proves too little fuel
  yields `none`.

This is an abstract fuel/resource model for list traversal. It does not prove
the Go `int` loop implementation, whole-Codec termination/complexity, concrete
Runtime error-code paths or Go source refinement.

## Phase 8-E — successful traversal implies all steps succeed

Phase 8-E adds `FuelTraversalSuccessProof.lean`:

- `traverse_bounded_step_some_of_mem` proves that if a fuel-bounded traversal
  returns `some results`, then every input element's step returned `some`
  (no element was silently skipped or rejected).

This complements the Phase 8-D resource/length results. It does not prove the
Go `int` loop implementation, whole-Codec termination/complexity, concrete
Runtime error-code paths or Go source refinement.

## Phase 8-F — failing element step makes traversal fail

Phase 8-F adds `FuelTraversalFailureProof.lean`:

- `traverse_bounded_none_of_step_none` proves that if any element's step
  returns `none`, the fuel-bounded traversal returns `none`.

This complements Phase 8-E (success implies every step succeeded). It does not
prove the Go `int` loop implementation, whole-Codec termination/complexity,
concrete Runtime error-code paths or Go source refinement.

## Phase 8-G — exact characterization of traversal failure

Phase 8-G adds `FuelTraversalNoneIffProof.lean`:

- `traverse_bounded_none_iff` proves fuel-bounded traversal returns `none`
  exactly when the list is longer than the fuel or some element step fails.

This combines the Phase 8-D insufficient-fuel result with Phase 8-F failure
propagation. It does not prove the Go `int` loop implementation, whole-Codec
termination/complexity, concrete Runtime error-code paths or Go source
refinement.

## Phase 8-H — exact characterization of traversal success

Phase 8-H adds `FuelTraversalSomeIffProof.lean`:

- `traverse_bounded_some_iff` proves fuel-bounded traversal succeeds exactly
  when the list fits in the fuel and every element step succeeds.

This combines the Phase 8-D enough-fuel result with Phase 8-E success
implication. It does not prove the Go `int` loop implementation, whole-Codec
termination/complexity, concrete Runtime error-code paths or Go source
refinement.

## Phase 8-I — pointwise traversal/result correspondence

Phase 8-I adds `FuelTraversalCorrespondenceProof.lean`:

- `StepCorrespondence` is an inductive pointwise relation between input
  elements and traversal results.
- `traverse_bounded_some_correspondence` proves a successful fuel-bounded
  traversal returns results aligned pointwise with the input elements'
  successful steps.

This strengthens the Phase 8-E success property from all steps succeeding to
pointwise result alignment. It does not prove the Go `int` loop implementation,
whole-Codec termination/complexity, concrete Runtime error-code paths or Go
source refinement.

## Phase 8-J — correspondence length preservation

Phase 8-J adds `FuelTraversalCorrespondenceLengthProof.lean`:

- `stepCorrespondence_length_eq` proves pointwise step correspondence implies
  equal input/result lengths.

This connects the Phase 8-I inductive correspondence with length preservation.
It does not prove the Go `int` loop implementation, whole-Codec termination/
complexity, concrete Runtime error-code paths or Go source refinement.

## Phase 8-K — bounded slice success and failure iff

Phase 8-K adds `SliceWithinIffProof.lean`:

- `slice_within_some_iff` proves a bounded slice succeeds with `result` iff the
  range is in bounds and `result` is the exact dropped/taken slice.
- `slice_within_none_iff` proves a bounded slice fails exactly when the range
  is out of bounds.

These are exact characterizations of the abstract bounded-slice helper. They do
not prove the Go `int` arithmetic implementation, whole-Codec termination or
complexity, concrete Runtime error-code paths or Go source refinement.

## Phase 8-L — checked UInt64 addition fails iff overflow

Phase 8-L adds `CheckedUInt64NoneIffProof.lean`:

- `checked_uint64_add_none_iff` proves checked 64-bit addition returns `none`
  exactly when the mathematical sum would overflow `UInt64`.

This is a failure characterization of the abstract checked-add helper. It does
not prove the Go `int` arithmetic implementation, whole-Codec termination or
complexity, concrete Runtime error-code paths or Go source refinement.

## Phase 8-M — checked UInt64 addition succeeds iff exact and in range

Phase 8-M adds `CheckedUInt64SomeIffProof.lean`:

- `checked_uint64_add_some_iff` proves checked 64-bit addition succeeds with
  `result` iff the mathematical sum is in range and `result` has exactly that
  value.

This is a success characterization of the abstract checked-add helper. It does
not prove the Go `int` arithmetic implementation, whole-Codec termination or
complexity, concrete Runtime error-code paths or Go source refinement.

## CiotSmallDataContainer semantics instance — first real-description model

`CiotContainerSemanticsProof.lean` instantiates the proof-design core on the
real `CiotSmallDataContainer` IE (TS 24.501 9.11.3.18B), not a new numbered
standalone lemma. It defines:

- `CiotMessage` with control-plane, SMS and location-services variants;
- `LegalCiot` for the per-message length and shared-octet value domain;
- `encodeCiot` / `decodeCiot` for the shared discriminator octet and the three
  variable-length branch layouts;
- `decode_encode_ciot`: every legal message encodes then decodes back to the
  same message;
- `encode_decode_ciot`: every wire accepted by `decodeCiot` re-encodes
  byte-identically (the accepted wire is canonical for this instance).

This is a model-level instance serving the `decode_encode_roundtrip` and
`encode_decode_canonical` obligations of the design document. It does not yet
connect to the Go Runtime, Descriptor loading fidelity, full generic layouts,
error mapping or termination.

`CiotContainerValidityProof.lean` strengthens the same instance:

- `decodeCiot_some_legal`: a successful abstract decode returns a `LegalCiot`
  value;
- `encodeCiot_octets_valid`: a legal, byte-valid Ciot message encodes only to
  values `< 256`.

These serve the instance-level `decode_sound` and `encode_sound` byte-range
obligations. They do not close the generic model or Go correspondence.

`CiotContainerCharacterizationProof.lean` gives exact acceptance/failure
characterizations for the same instance:

- `decodeCiot_some_iff`: `decodeCiot w = some m` iff `m` is legal and
  `encodeCiot m = w`;
- `decodeCiot_none_iff`: `decodeCiot w = none` iff no legal message encodes to
  `w`.

These serve the instance-level `decode_complete` and error-completeness
obligations. They do not close the generic model or Go correspondence.

`CiotDescriptorInstantiationProof.lean` instantiates the fixed loaded Ciot
metadata as a Lean snapshot and proves independent field projections:

- `ciot_descriptor_snapshot_coordinates`: the Lean snapshot records data type
  bits 8–6, DDX bits 5–4, PDU session identity bits 3–1, SMS spare bits 5–1,
  location spare bits 3–1 and the location additional-information length at
  octet 2 bits 8–1;
- `ciot_cp_header_projection`, `ciot_sms_header_projection`,
  `ciot_location_header_projection`: encoded shared-octet field projections
  equal the typed branch fields;
- `ciot_encoded_payload_projection`: payload placement and the location
  additional-information length octet are at the expected positions.

This is a Lean descriptor snapshot and field-level evidence, not a proof that
Go `Load` produces that snapshot. `load_wf_sound` / `load_metadata_faithful`
remain open.

`CiotDescriptorRulesProof.lean` extends the same snapshot to the loaded rule
content:

- `ciot_layout_snapshots`: container/CP/SMS/location step counts, the shared
  discriminator octet oneof step, the one-octet length derivation step and the
  location `additional_information` length-from-field relation;
- `ciot_condition_bindings_snapshot`: the three data-type biconditional
  both-direction bindings with their enum values;
- `ciot_length_derivation_snapshot`: the loaded additional-information length
  field/measured field/default measure snapshot.

This is a Lean rules snapshot, not a Go `Load`-fidelity theorem.

`CiotFirstOctetProof.lean` adds model-level first-octet range facts:

- `ciot_cp_first_octet_range`: every first octet below 24 has data type 0 and
  DDX below 3;
- `ciot_invalid_data_type_range`: every first octet at least 96 has data type
  at least 3;
- `ciot_first_octet_ranges`: combines those with the SMS first-octet
  projection.

These are model range facts, not a proof of the Go first-octet scan or a
generic branch theorem. Reserved DDX=3 remains nas-codec #127 / ca-schemas #57.

`CiotOccurrenceSnapshotProof.lean` adds `ciot_occurrence_snapshot`: the Lean
occurrence snapshot for `ControlPlaneServiceRequest.ciot_small_data_container`
(field number 7, IEI 111, width 8, format 5, category 4, presence 2, length
indicator 1, encoding order 7, value 2..255, condition rule
`R-CPSERVICEREQ-CIOT-SMALL-DATA-CONTAINER`). It is a snapshot, not a Go
`Load`-fidelity theorem.

`CiotInstanceSummaryProof.lean` packages the model-level instance results:

- `ciot_model_correct`: combines the Ciot model soundness, completeness,
  round-trip, canonical-wire and byte-range results;
- `ciot_descriptor_snapshot_complete`: combines the fixed field-coordinate,
  layout, condition, length and occurrence snapshot facts.

These are model-level bundles, not a generic Codec theorem or Go refinement.

`GenericCoreSemanticsProof.lean` starts the independent generic core:
`CoreDesc` (a list of fixed-width and one- or two-octet length-prefixed fields,
plus `bytes1Min` / `bytes2Min` with minimum-length bounds),
`CoreDesc.WellFormed`, `decodeCore`, `encodeCore` and `LegalCoreValues`. It
proves `decodeCore_encodeCore` and `encodeCore_decodeCore` for that core.
This is not the full Schema language and is not connected to Go or to the
Ciot instance yet.
The same module proves
`encodeCoreStep_bytes1_eq_encodeBigEndianOctets`,
`encodeCoreStep_bytes2_eq_encodeBigEndianOctets`,
`encodeCoreStep_bytes1Min_eq_encodeBigEndianOctets`,
`encodeCoreStep_bytes2Min_eq_encodeBigEndianOctets`,
`readLengthAt_encodeBigEndianOctets_one` and
`readLengthAt_encodeBigEndianOctets_two`, connecting the core length prefixes
to the existing F02 `encodeBigEndianOctets` / `readLengthAt` primitives.
`decodeCoreStep_bytes1_readLengthAt` and
`decodeCoreStep_bytes2_readLengthAt` connect successful core decode steps to
the same `readLengthAt` primitive and its remaining-octet slice;
`decodeCoreStep_bytes1Min_readLengthAt` and
`decodeCoreStep_bytes2Min_readLengthAt` extend this to the min-bound
constructors.
`decodeCoreSteps_append`, `decodeCoreStep_append_tail`,
`decodeCoreSteps_append_wire_of_some`, `decodeCore_append` and
`encodeCore_append` prove sequential descriptor composition: appending two
descriptor wires (or values) appends their decoded (or encoded) results.

`GenericVariantSemanticsProof.lean` adds a simple generic tagged variant:
`VariantBranch` / `VariantDesc` (first wire octet is the tag, then a selected
`CoreDesc` body), `VariantDesc.WellFormed`, `decodeVariant` and `encodeVariant`.
It proves `decodeVariant_encodeVariant` (for a branch found by tag and legal
body values) and `encodeVariant_decodeVariant` (for accepted wires). It is not
the full oneof/condition/shared-octet Schema semantics.
The same module proves `findVariantBranch_some_of_mem_nodup`,
`findVariantBranch_some_of_mem_wellFormed` and
`decodeVariant_encodeVariant_of_wellFormed`, so a well-formed descriptor's
listed branch is found by tag and its legal values round-trip.
`decodeVariant_eq_some_iff` characterizes a successful decode as a tag,
found branch, core-body decode success and the corresponding `(tag, values)`.
`decodeVariant_eq_none_iff` characterizes failure by empty wire, missing tag
branch, or a failing core-body decode.

## Important limitations

- The Go implementation's `readBitsAt` / `writeBitsAt` consumes field values most-significant-bit first, with bit offsets counted from the MSB of the first octet. Phases 2-A to 2-E prove the abstract Boolean-loop behavior, single-octet mask operations, coordinate quotient/remainder, bounded byte-list stream indexing, fixed-width uint64 source-mask selection, the UInt8 representation bridge, indexed octet update isolation, and byte-list write/read loop composition. A machine-level refinement of the actual Go source and its bounds/error behavior remains open.
- Phase 3-A proves length-prefix decoding and following/inclusive boundary arithmetic for the abstract model, but not length-width selection, derivations, counts, named-field/constant measures, or conditional/overlapping boundaries.
- Phase 3-B adds Go width restriction, constant-length and named-field measure arithmetic; it still does not prove the actual descriptor's LENGTH_WIDTH selection, runtime named-field lookup, counts, conditional/overlapping boundaries or Go source refinement.
- Phase 3-C models LENGTH_WIDTH default/case width selection, unknown-direction
  rejection and conflicting-width rejection, but not runtime descriptor field
  lookup, direction/value extraction, or Go source refinement.
- Phase 3-D proves soundness of a simple contiguous fixed-width field validator
  (acceptance implies coverage, disjointness and unique ownership); it is not
  the full Placement compiler or variable/conditional layout interpreter.
- Phase 3-E proves arithmetic soundness of a count derived from total/header/
  element bit widths, including remainder < element width; it is not the
  Runtime length derivation or a malformed-length policy.
- Phase 3-F proves fixed-width sequential segment coverage/disjointness
  composition and unique ownership; it is not the R1 Element Layout
  interpreter or variable/conditional/repeated/nested blocks.
- Phase 3-G proves exact derived-length iff the count division has zero
  remainder; it is not the Runtime length derivation/count parser.
- Phase 3-H characterizes length-width selection failure exactly (direction
  error or conflicting candidates); it is not the Runtime length derivation or
  Go source refinement.
- Phase 3-I characterizes length-width selection success exactly; it is not the
  Runtime length derivation or Go source refinement.
- Phase 3-J proves placement shift composition and zero-shift identities; it
  is not the R1 Element Layout interpreter or Go source refinement.
- Phase 3-K proves placement shift append distribution and length preservation;
  it is not the R1 Element Layout interpreter or Go source refinement.
- Phase 3-L characterizes placement-shift membership as the image of a source
  field; it is not the R1 Element Layout interpreter or Go source refinement.
- Phase 3-M proves shifted fields-within bounds shift by the same offset; it is
  not the R1 Element Layout interpreter or Go source refinement.
- Phase 3-N characterizes the shifted fields-within bound exactly; it is not
  the R1 Element Layout interpreter or Go source refinement.
- Phase 3-O characterizes shift preservation of pairwise disjointness; it is
  not the R1 Element Layout interpreter or Go source refinement.
- Phase 3-P characterizes length-prefix read failure as truncation; it is not
  the actual Runtime LENGTH_WIDTH lookup, length derivation/count parser or Go
  source refinement.
- Phase 3-Q characterizes length-prefix read success by bounds, cursor advance
  and the decoded slice; it is not the actual Runtime LENGTH_WIDTH lookup,
  length derivation/count parser or Go source refinement.
- Phase 4-A models condition AST presence/unknown truth tables and the three
  presence relations, but not the real descriptor evaluator, reference/scope
  resolution, readiness classification, Decode/Encode evaluator equivalence or
  Go source refinement.
- Phase 4-B adds first-true branch selection and fail-closed unknown guards;
  the actual Descriptor branch evaluator and readiness classification remain
  outside the model.
- Phase 4-C classifies abstract presence outcomes into ready/notReady/unknown;
  the actual Descriptor readiness walk and complete message readiness remain
  outside the model.
- Phase 4-D aggregates abstract per-rule readiness with precedence
  notReady > unknown > ready; the actual Descriptor readiness walk and
  complete message readiness remain outside the model.
- Phase 4-E characterizes ready rule-list aggregation exactly (every member
  rule is ready); the actual Descriptor readiness walk and complete message
  readiness remain outside the model.
- Phase 4-F characterizes notReady and unknown rule-list aggregation exactly;
  the actual Descriptor readiness walk and complete message readiness remain
  outside the model.
- Phase 4-G characterizes ready aggregation as no notReady and no unknown
  member; the actual Descriptor readiness walk and complete message readiness
  remain outside the model.
- Phase 4-H characterizes necessary-only and sufficient-only readiness in the
  abstract presence model; the actual Descriptor readiness walk and complete
  message readiness remain outside the model.
- Phase 4-I characterizes necessary-only, sufficient-only and biconditional
  notReady outcomes in the abstract presence model; the actual Descriptor
  readiness walk and complete message readiness remain outside the model.
- Phase 5-A models lexical scope lookup, nearest-hit resolution, outer
  fallback and same-scope ambiguity, but not dynamic ProtoBuf instance
  identity, the real descriptor reference evaluator, sibling discovery,
  repeated/nested message traversal or Go source refinement.
- Phase 5-B adds active instance-stack lookup with explicit instance ids,
  nearest-type shadowing, path membership and sibling exclusion; actual
  ProtoBuf graph construction and repeated/nested traversal remain outside
  the model.
- Phase 5-C adds a root-to-node instance-tree path model (nonempty paths,
  root head, parent-prefix child paths); actual ProtoBuf graph construction
  and the real reference evaluator remain outside the model.
- Phase 5-D composes tree-path head/root with resolution membership; actual
  ProtoBuf graph construction and the real reference evaluator remain outside
  the model.
- Phase 5-E composes tree-path resolution with matched message type; actual
  ProtoBuf graph construction and the real reference evaluator remain outside
  the model.
- Phase 5-F proves head-mismatch tree-path resolution reduces to the tail;
  actual ProtoBuf graph construction and the real reference evaluator remain
  outside the model.
- Phase 5-G proves a matching tree root resolves immediately to that root;
  actual ProtoBuf graph construction and the real reference evaluator remain
  outside the model.
- Phase 5-H combines the root-match and head-mismatch fallback cases;
  actual ProtoBuf graph construction and the real reference evaluator remain
  outside the model.
- Phase 5-I composes resolution membership with matched message type; actual
  ProtoBuf graph construction and the real reference evaluator remain outside
  the model.
- Phase 5-J proves resolution succeeds when a matching member exists; actual
  ProtoBuf graph construction and the real reference evaluator remain outside
  the model.
- Phase 5-K characterizes resolution success iff a matching member exists;
  actual ProtoBuf graph construction and the real reference evaluator remain
  outside the model.
- Phase 5-L characterizes resolution failure iff no matching member exists;
  actual ProtoBuf graph construction and the real reference evaluator remain
  outside the model.
- Phase 6-A models EPD/message-type dispatch lookup and duplicate/unknown
  fail-closed behavior, but not selector-offset agreement, descriptor registry
  construction, header parsing or full descriptor-to-execution-path coverage.
- Phase 6-B adds selector-offset agreement across an EPD group and the selected
  entry offset for a successful dispatch; registry construction/header parsing
  remain outside the model.
- Phase 6-C models bounded wire-selector extraction and its consistency with a
  successful dispatch; registry construction and full execution-path coverage
  remain outside the model.
- Phase 6-D proves a well-formed registry (agreed offsets, at most one entry
  per key) implies unambiguous dispatch and selector uniqueness; actual
  registry construction remains outside the model.
- Phase 6-E proves an executable Boolean registry checker is sound and
  complete for the `RegistryWellFormed` invariant; the actual registry
  construction remains outside the model.
- Phase 6-F proves an executable registry constructor accepts exactly the
  well-formed registries; the actual descriptor registry construction remains
  outside the model.
- Phase 6-G composes registry well-formedness, dispatch and wire-selector
  consistency into one entry; actual descriptor registry construction remains
  outside the model.
- Phase 6-H composes the accepted registry constructor result with end-to-end
  dispatch/wire consistency; actual descriptor registry construction remains
  outside the model.
- Phase 6-I characterizes a found dispatch result iff the EPD/selector group is
  a singleton entry with that message; actual descriptor registry construction
  remains outside the model.
- Phase 7-A proves `Decode(Encode(x)) = x` for a generic micro-message with one
  header octet and an optional one-octet length-delimited payload; it does not
  prove the reverse direction, full message layouts, Descriptor-driven
  execution or Go source refinement.
- Phase 7-B adds the reverse `Encode(Decode(b)) = b` for canonical valid bytes
  of the same micro-message; it still does not prove full message layouts,
  conditions/Placement, semantic normalization or Go source refinement.
- Phase 7-C adds a two-field fixed-width message round trip; it is still not a
  Descriptor-driven layout or variable/conditional/repeated field model.
- Phase 7-D extends fixed one-octet fields to arbitrary field counts; it is
  still not a Descriptor-driven variable-width layout or Go source refinement.
- Phase 7-E adds canonical optional one-octet presence round trip; it is still
  not Descriptor-driven condition evaluation or variable-width nested layout.
- Phase 7-F models arbitrary-width field-list packing/unpacking over natural
  numbers; it is not byte-level encoding, Descriptor-driven layout or Go source
  refinement.
- Phase 7-G adds byte-level round trip for variable-width fields whose total
  width is byte-aligned; it is not Descriptor-driven layout or Go source
  refinement.
- Phase 7-I proves the encoded length of a byte-aligned field list; it is not
  Descriptor-driven layout or Go source refinement.
- Phase 7-J characterizes zero encoded length for a byte-aligned field list; it
  is not Descriptor-driven layout or Go source refinement.
- Phase 8-A models checked UInt64 overflow rejection and bounded slice
  success/rejection, but not the Go `int` implementation, complete Runtime
  error propagation, termination/resource bounds or Go source refinement.
- Phase 8-B adds truncated/trailing/excess-length rejection for the simple
  micro-message; it does not cover the full Descriptor-driven Codec, all
  Runtime error propagation or Go source refinement.
- Phase 8-C models fail-closed first-error propagation and list traversal
  error provenance, but not the concrete Runtime error-code mapping,
  termination/resource bounds or Go source refinement.
- Phase 8-D models fuel-bounded traversal success/failure and result-length
  resource bounds; it is not a termination proof for the whole Codec or Go
  source refinement.
- Phase 8-E proves successful bounded traversal implies every element step
  succeeded; it is not a Go loop implementation or whole-Codec termination
  proof.
- Phase 8-F proves a failing element step makes bounded traversal fail; it is
  not a Go loop implementation or whole-Codec termination proof.
- Phase 8-G characterizes bounded traversal failure exactly (insufficient fuel
  or a failing element step); it is not a Go loop implementation or whole-Codec
  termination proof.
- Phase 8-H characterizes bounded traversal success exactly (enough fuel and
  all element steps succeed); it is not a Go loop implementation or whole-Codec
  termination proof.
- Phase 8-I proves pointwise alignment between successful traversal results
  and input element steps; it is not a Go loop implementation or whole-Codec
  termination proof.
- Phase 8-J proves step correspondence preserves list lengths; it is not a Go
  loop implementation or whole-Codec termination proof.
- Phase 8-K characterizes bounded-slice success and failure exactly; it is not
  a Go implementation, whole-Codec termination/complexity or error-code proof.
- Phase 8-L characterizes checked UInt64 addition failure by overflow exactly;
  it is not a Go implementation, whole-Codec termination/complexity or
  error-code proof.
- Phase 8-M characterizes checked UInt64 addition success by in-range sum and
  exact result; it is not a Go implementation, whole-Codec termination/complexity
  or error-code proof.
- `CiotSmallDataContainer` is the first real-description model instance: shared
  discriminator octet and three variable-length branches, with both model-level
  round-trip directions proved; Go correspondence remains open.
- The Ciot instance now has decoder legality and encoder octet-range
  strengthening; generic Descriptor-load fidelity and Go correspondence remain
  open.
- The Ciot instance now has exact decoder acceptance/failure characterizations;
  generic Descriptor-load fidelity and Go correspondence remain open.
- The Ciot instance now has a Lean descriptor-coordinate snapshot and
  field-projection proofs; they are not a `Load`-fidelity theorem.
- The Ciot rule/condition/length-derivation snapshot is now also in Lean; it is
  still a snapshot, not a `Load`-fidelity theorem.
- Ciot first-octet range facts are now proved in Lean; the exhaustive Go scan
  and Go refinement remain test/source-trace evidence only.
- Ciot occurrence metadata now has a Lean snapshot; it is still not a Go
  `Load`-fidelity theorem.
- Ciot model/snapshot results now have combined Lean bundle theorems; they
  remain instance-level, not generic or Go-refinement proofs.
- `GenericCoreSemanticsProof` defines a first independent generic core
  (sequential fixed, one-/two-octet length-prefixed fields, and one-/two-octet
  minimum-length-bounded fields) with two
  round-trip theorems; it does not cover shared octets, conditionals, oneof, repeated
  fields, placement, delegated payload or Go refinement.
- `GenericVariantSemanticsProof` adds a simple tag-octet variant over core
  bodies; it is not a shared-discriminator-octet, condition, repeated or
  nested-scope oneof proof.
- The formal model still does not cover full variable-length fields, full
  conditional presence evaluation, sequential Element Layout execution,
  compiler acceptance, or all 24 Placement segments.
- The refinement relation between Lean definitions and actual Go runtime code remains future work.
- Lean standard logical axioms reported by #print axioms are recorded rather than silently treated as custom assumptions; sorryAx is forbidden.

## Run locally

From this directory run:

```sh
lake build PlacementProof SharedBufferProof GoBitLoopProof GoByteMaskProof GoByteIndexProof GoUInt8BridgeProof GoByteUpdateProof GoByteLoopProof LengthBoundaryProof LengthMeasureProof LengthWidthProof LengthWidthNoneIffProof LengthWidthSomeIffProof LengthCountProof LengthExactProof PlacementValidationProof PlacementCompositionProof PlacementShiftAlgebraProof PlacementShiftStructureProof PlacementShiftMembershipProof PlacementShiftWithinProof ConditionPresenceProof BranchSelectionProof ReadinessClassificationProof ReadinessAggregationProof ReadinessReadyIffProof ReadinessOutcomeIffProof ReadinessReadyNoUnknownProof ScopeResolutionProof InstanceScopeProof InstanceResolutionSoundnessProof InstanceResolutionExistenceProof InstanceResolutionIffProof InstanceResolutionNoneIffProof InstanceTreeProof InstanceTreeResolutionProof InstanceTreeResolutionTypeProof InstanceTreeFallbackProof InstanceTreeHeadMatchProof InstanceTreeResolutionCasesProof MessageDispatchProof MessageRoundTripProof MessageReverseRoundTripProof TwoFieldRoundTripProof OctetFieldListProof FieldListPackingProof ByteFieldListProof ByteFieldListLengthProof OptionalFieldProof ErrorBoundaryProof ErrorPropagationProof FuelTraversalProof FuelTraversalSuccessProof FuelTraversalFailureProof FuelTraversalNoneIffProof FuelTraversalSomeIffProof FuelTraversalCorrespondenceProof FuelTraversalCorrespondenceLengthProof DispatchOffsetProof HeaderSelectorProof MessageRejectionProof RegistryValidationProof RegistryCheckerProof RegistryConstructionProof RegistryDispatchProof RegistryBuildDispatchProof
lake env lean GoByteLoopProof.lean
lake env lean LengthBoundaryProof.lean
lake env lean LengthReadNoneIffProof.lean
lake env lean LengthReadSomeIffProof.lean
lake env lean LengthMeasureProof.lean
lake env lean LengthWidthProof.lean
lake env lean LengthWidthNoneIffProof.lean
lake env lean LengthWidthSomeIffProof.lean
lake env lean LengthCountProof.lean
lake env lean LengthExactProof.lean
lake env lean ConditionPresenceProof.lean
lake env lean BranchSelectionProof.lean
lake env lean ReadinessClassificationProof.lean
lake env lean ReadinessRelationProof.lean
lake env lean ReadinessNotReadyProof.lean
lake env lean ReadinessAggregationProof.lean
lake env lean ReadinessReadyIffProof.lean
lake env lean ReadinessOutcomeIffProof.lean
lake env lean ReadinessReadyNoUnknownProof.lean
lake env lean ScopeResolutionProof.lean
lake env lean InstanceScopeProof.lean
lake env lean InstanceResolutionSoundnessProof.lean
lake env lean InstanceResolutionExistenceProof.lean
lake env lean InstanceResolutionIffProof.lean
lake env lean InstanceResolutionNoneIffProof.lean
lake env lean InstanceTreeProof.lean
lake env lean InstanceTreeResolutionProof.lean
lake env lean InstanceTreeResolutionTypeProof.lean
lake env lean InstanceTreeFallbackProof.lean
lake env lean InstanceTreeHeadMatchProof.lean
lake env lean InstanceTreeResolutionCasesProof.lean
lake env lean MessageDispatchProof.lean
lake env lean DispatchFoundIffProof.lean
lake env lean MessageRoundTripProof.lean
lake env lean MessageReverseRoundTripProof.lean
lake env lean TwoFieldRoundTripProof.lean
lake env lean OctetFieldListProof.lean
lake env lean FieldListPackingProof.lean
lake env lean ByteFieldListProof.lean
lake env lean ByteFieldListLengthProof.lean
lake env lean ByteFieldListLengthIffProof.lean
lake env lean OptionalFieldProof.lean
lake env lean ErrorBoundaryProof.lean
lake env lean SliceWithinIffProof.lean
lake env lean CheckedUInt64NoneIffProof.lean
lake env lean CheckedUInt64SomeIffProof.lean
lake env lean ErrorPropagationProof.lean
lake env lean FuelTraversalProof.lean
lake env lean FuelTraversalSuccessProof.lean
lake env lean FuelTraversalFailureProof.lean
lake env lean FuelTraversalNoneIffProof.lean
lake env lean FuelTraversalSomeIffProof.lean
lake env lean FuelTraversalCorrespondenceProof.lean
lake env lean FuelTraversalCorrespondenceLengthProof.lean
lake env lean DispatchOffsetProof.lean
lake env lean HeaderSelectorProof.lean
lake env lean MessageRejectionProof.lean
lake env lean PlacementValidationProof.lean
lake env lean PlacementCompositionProof.lean
lake env lean PlacementShiftAlgebraProof.lean
lake env lean PlacementShiftStructureProof.lean
lake env lean PlacementShiftMembershipProof.lean
lake env lean PlacementShiftWithinProof.lean
lake env lean PlacementShiftWithinIffProof.lean
lake env lean PlacementShiftDisjointIffProof.lean
lake env lean RegistryValidationProof.lean
lake env lean RegistryCheckerProof.lean
lake env lean RegistryConstructionProof.lean
lake env lean RegistryDispatchProof.lean
lake env lean RegistryBuildDispatchProof.lean
lake env lean CiotContainerSemanticsProof.lean
lake env lean CiotContainerValidityProof.lean
lake env lean CiotContainerCharacterizationProof.lean
lake env lean CiotDescriptorInstantiationProof.lean
lake env lean CiotDescriptorRulesProof.lean
lake env lean CiotFirstOctetProof.lean
lake env lean CiotOccurrenceSnapshotProof.lean
lake env lean CiotInstanceSummaryProof.lean
lake env lean GenericCoreSemanticsProof.lean
lake env lean GenericVariantSemanticsProof.lean
```

## Next proof obligations

1. **Abstract primitive model (Phases 0–8-M + 3-D/3-E/3-F/3-G/3-H/3-I/3-J/3-K/3-L/3-M/3-N/3-O/3-P/3-Q/4-B/4-C/4-D/4-E/4-F/4-G/4-H/4-I/5-B/5-C/5-D/5-E/5-F/5-G/5-H/5-I/5-J/5-K/5-L/6-B/6-C/6-D/6-E/6-F/6-G/6-H/6-I/7-C/7-D/7-E/7-F/7-G/7-I/7-J) is established:** fixed-width
   composition, Boolean-stream loops, single-octet masks, coordinates,
   `uint64` source masks, UInt8 representation, indexed octet update, and
   byte-list write/read loop composition, length-prefix decoding and
   following/inclusive boundary arithmetic, Go width restriction, constant and
   named-field length measures, LENGTH_WIDTH default/case selection
   arithmetic, condition-presence/unknown truth tables, lexical scope
   nearest-hit/ambiguity resolution, EPD/message-type dispatch lookup, and a
   micro-message `Decode(Encode(x)) = x` and canonical reverse round trip are
   kernel-checked, together with checked UInt64 overflow, bounded-slice
   rejection, selector-offset/header-selector extraction, simple-message
   invalid-input rejection, contiguous-layout validator soundness, and
   dynamic instance-stack resolution, fail-closed error propagation, and
   registry well-formedness/unambiguous dispatch, and conditional branch
   selection/unknown-guard handling, length-derived count arithmetic, and
   sequential placement composition, a two-field fixed-width round trip, and
   abstract presence-readiness classification, a sound/complete registry
   checker, root-to-node instance-tree active paths, and fuel-bounded
   traversal resource behavior, exact length/count remainder equivalence, and
   an arbitrary-length one-octet field-list round trip, and an executable
   registry constructor accept/reject contract, and optional one-octet field
   presence round trip, rule-list readiness aggregation, and successful
   traversal implying every element step succeeds, and end-to-end
   registry/dispatch/wire consistency, and arbitrary-width field-list packing
   round trip, and byte-aligned variable-width field-list round trip.
2. Complete F02: connect runtime `LENGTH_WIDTH` field lookup and
   discriminator/direction extraction, actual Runtime length derivation/count
   parser, conditional/overlapping boundaries, overflow and Go source
   refinement (the abstract selection failure/success characterizations are now
   Phases 3-H and 3-I).
3. Connect F04/F05 to the actual descriptor condition/branch evaluator,
   actual Descriptor rule-list readiness walk, dynamic ProtoBuf graph
   construction, concrete repeated/nested traversal semantics, tree-path
   resolution composition and Decode/Encode evaluator equivalence.
4. Complete F06: actual descriptor registry construction and full
   descriptor-to-execution-path coverage (selector-offset agreement, bounded
   header-selector extraction, registry well-formedness, a sound/complete
   checker, accept/reject constructor contract, end-to-end consistency and
   constructor-composed consistency are now modelled by Phases
   6-B/6-C/6-D/6-E/6-F/6-G/6-H/6-I).
5. Complete F07: lift the micro-message, two-field, arbitrary octet-field list,
   optional-presence, arbitrary-width field-list packing and byte-aligned
   field-list round trips and encoded length to full Descriptor-driven layouts,
   variable-width/repeated/conditional fields, semantic normalization, byte-level
   encoding and the actual Runtime implementation.
6. Complete F08: connect checked UInt64/bounded-slice, simple-message
   rejection, error-propagation and fuel-bounded traversal models (including
   success-implies-all-steps-succeed, failing-step-implies-failure, the exact
   success/failure characterizations, pointwise result correspondence and
   correspondence length preservation) to Go `int` arithmetic, concrete
   Runtime error-code paths, whole-Codec termination and resource bounds.
7. Prove the actual Go source refinement: `[]byte` memory updates, `int`
   arithmetic/overflow, negative offsets, slice bounds checks, error returns,
   caller width limits, and the source-to-model relation.
8. Complete F03: connect the contiguous validator soundness and sequential
   composition results to the actual Placement compiler, variable/conditional
   fields and all 24 segments.
9. Model sequential Element Layout steps (length-delimited, repeated, nested,
   oneof, conditional blocks) and prove compositional round trips.
10. Extend the verified model across all 24 Placement segments and then to the
   complete Codec pipeline, including termination and exhaustive invalid-input
   rejection.

## v0.43 generic Codec model contract skeleton — not yet a proof

The consolidation also includes `CodecModel.lean`, introduced by PR #151. It records candidate protocol-neutral syntax, context, budgets, abstract outcomes, and model/program obligation shapes. This is a **type/contract skeleton only**.

The following are intentionally still placeholders and must not be treated as established semantics: `WF`, `CapabilitySet`, `Acquirable`, `SelectionWellDefined`, `TerminationAdmissible`, `ContextSchemaWellTyped`, `ModelClosedProfile`, `RefinedProfile`, `EncSpec`, `DecSpec`, `TraceSafe`, protocol-domain predicates, cost functions, `RefineLoad/Encode/Decode`, error/resource safety predicates, and model execution (which currently rejects as unsupported). Consequently the model soundness/completeness and Go refinement obligations are **not discharged**. The module is compiled in CI and checked for `sorryAx`, but it is excluded from the count of completed semantic theorems.

The next substantive work is to replace these placeholders with independently stated semantics and connect them to the already audited generic-core and Go-loop results; no per-NAS-message proof obligation is implied.