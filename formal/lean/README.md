# Formal Placement proof experiment — Phase 0 / Phase 1 / Phase 2-A / Phase 2-B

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

CI builds both Lean modules and checks the axiom audit for the Phase 0 and Phase 1 theorem sets. `sorryAx` remains forbidden.

## Phase 2-A — imperative-style Go bit-loop model

Phase 2-A adds `GoBitLoopProof.lean`. It models the bit-by-bit control flow used by Go `readBitsAt` and `writeBitsAt` over a Boolean MSB-first stream:

- The writer advances a cursor one bit at a time and selects source bits from most-significant to least-significant order.
- The reader visits the same cursor range in the same order.
- Reading the exact in-range field immediately after the writer loop recovers the source bit sequence.
- Every bit outside the writer's half-open destination interval is preserved.
- The in-range read-after-write theorem explicitly requires the destination interval to fit the existing stream.

This is an algorithm-level model of the loop structure and establishes the neighboring-bit preservation invariant. It is not yet a full machine-level refinement of the Go source: the remaining bridge must formalize the Go byte mask / bitwise OR / AND-NOT operations, the mapping between `[]byte` and the Boolean stream, the `uint64` domain and width constraints, and the Go bounds/error behavior. No production Go code is modified.

The formal CI builds all three modules and checks the Phase 0, Phase 1 and Phase 2-A theorem axiom audits; `sorryAx` is forbidden.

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

## Important limitations

- The Go implementation's `readBitsAt` / `writeBitsAt` consumes field values most-significant-bit first, with bit offsets counted from the MSB of the first octet. Phases 2-A to 2-C prove the abstract loop behavior, single-octet mask operations, coordinate quotient/remainder, bounded byte-list stream indexing, and fixed-width uint64 source-mask selection. The concrete Go `[]byte` / `byte` to Lean `ByteArray` / `BitVec 8` refinement and complete loop composition remain open.
- The formal model still does not cover variable-length fields, conditional presence, sequential Element Layout execution, compiler acceptance, or all 24 Placement segments.
- The refinement relation between Lean definitions and actual Go runtime code remains future work.
- Lean standard logical axioms reported by #print axioms are recorded rather than silently treated as custom assumptions; sorryAx is forbidden.

## Run locally

From this directory run: lake build PlacementProof; lake env lean PlacementProof.lean

## Next proof obligations

1. **Phase 1 complete:** prove abstract multi-field composition through one shared fixed-size ByteArray, including selected-field recovery.
2. Prove the in-place Go `writeBitsAt` / `readBitsAt` loops refine the shared-buffer semantics, including neighboring-field preservation.
3. **Phase 2-A complete:** prove the imperative-style MSB-first bit loop's read-after-write property and neighboring-bit preservation in the Boolean stream model.
4. **Phase 2-B complete:** prove the single-octet `|` / `&^` mask operation using fixed-width bitvectors.
5. **Phase 2-C partial:** prove the `i/8`, `i%8` coordinate decomposition, octet-range bound, bounded byte-list stream indexing, and valid uint64 source-bit mask extraction. Still prove the actual Go `byte` / `uint8` and `[]byte` update/read refinement, width restrictions, and error/bounds behavior.
6. Prove layout compiler acceptance implies coverage, disjointness, width, and bounds conditions.
7. Model sequential Element Layout steps (length-delimited, repeated, nested, oneof, conditional blocks) and prove compositional round trips.
8. Extend the verified model across all 24 Placement segments and then to the complete Codec pipeline.
