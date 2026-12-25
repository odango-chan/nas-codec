# Formal Placement proof experiment — Phase 0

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
- **Multi-octet segment round trip:** a fixed-width little-endian octet-list encoder emits exactly the requested number of bytes, every emitted octet is below 256, and decoding any value below `256^count` reconstructs it exactly. The model is also materialized as a fixed-length Lean `ByteArray`, and the ByteArray decoder checks the expected segment length. The codec's actual byte-order convention remains a separate refinement obligation. Conversely, every fixed-length list of valid octets is reproduced exactly by decoding and re-encoding it, so the list model is bijective over the fixed-length byte domain.
- **ByteArray boundary:** a bounded octet is converted to a Lean `ByteArray` and decoded back exactly; empty input is rejected.

CI builds the explicit Lean target, prints axiom dependencies for every listed theorem, and fails if any audited theorem is missing or sorryAx appears.

## Important limitations

- The multi-octet theorem proves a little-endian natural-number/list model and its fixed-length Lean `ByteArray` bridge. It does not yet prove that the Go codec uses this byte order, the same bit numbering, or the same Placement offsets.
- The general packed-field theorem covers fixed ordered layouts with arbitrary gaps, but does not yet model variable-length fields, conditional-presence, sequential Element Layout execution, or all 24 Placement segments.
- The refinement relation between Lean definitions and actual Go runtime code remains future work.
- Lean standard logical axioms reported by #print axioms are recorded rather than silently treated as custom assumptions; sorryAx is forbidden.

## Run locally

From this directory run: lake build PlacementProof; lake env lean PlacementProof.lean

## Next proof obligations

1. Prove the reverse canonical round trip directly for Lean `ByteArray` values (the reverse direction is currently established for the octet-list model).
2. Establish the Go codec's byte order and explicit bit numbering, then refine its actual byte-slice implementation to the Lean `ByteArray` model.
3. Prove layout compiler acceptance implies coverage, disjointness, width, and bounds conditions.
4. Model sequential Element Layout steps (length-delimited, repeated, nested, oneof, conditional blocks) and prove compositional round trips.
5. Establish a refinement relation to Go implementation before claiming implementation-level correctness.
