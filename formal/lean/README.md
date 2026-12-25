# Formal Placement proof experiment — Phase 0

This isolated Lean 4 experiment does not change the Go codec, Descriptor contract, public API, or runtime behavior.

## Kernel-checked properties

- **Unique bit ownership:** coverage plus pairwise disjointness gives exactly one owner for each in-range bit.
- **Bounded field round trip:** an in-range field value is recovered from its finite-width representation.
- **Checked field encoding:** for arbitrary natural-number width and value, in-range values are accepted, out-of-range values are rejected, and accepted values decode to the original value. This explicitly models overflow rejection rather than silent modulo truncation.
- **Concrete 8-bit segment:** the 3|2|3 layout round-trips, fits in one octet, and is injective over its valid field domain.

CI builds the explicit Lean target, prints axiom dependencies for every listed theorem, and fails if any audited theorem is missing or sorryAx appears.

## Important limitations

- The concrete segment is a natural-number model, not yet a Go byte-array implementation or proof of Go byte/bit order.
- No general multi-field arbitrary-offset layout theorem, variable-length field, conditional-presence, Element Layout, or all-24-Placement theorem is claimed.
- The refinement relation between Lean definitions and actual Go runtime code remains future work.
- Lean standard logical axioms reported by #print axioms are recorded rather than silently treated as custom assumptions; sorryAx is forbidden.

## Run locally

From this directory run: lake build PlacementProof; lake env lean PlacementProof.lean

## Next proof obligations

1. Generalize packing/unpacking to a list of fields with arbitrary widths and offsets.
2. Define a byte-array representation and prove bit/byte order correspondence.
3. Prove layout compiler acceptance implies coverage, disjointness, width, and bounds conditions.
4. Model sequential Element Layout steps (length-delimited, repeated, nested, oneof, conditional blocks) and prove compositional round trips.
5. Establish a refinement relation to Go implementation before claiming implementation-level correctness.
