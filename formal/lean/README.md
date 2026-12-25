# Formal Placement proof experiment — Phase 0

This is an isolated Lean 4 proof prototype. It does not change the Go codec,
Descriptor contract, public API, or runtime behavior.

## Kernel-checked properties

1. **Unique bit ownership** — assuming declared half-open ranges cover the
   segment and distinct fields are pairwise disjoint, every in-range bit has
   exactly one owner.
2. **Bounded field round trip** — a natural-number field value inside its
   declared bit width is recovered exactly after representation in the
   corresponding finite value range.
3. **Concrete 8-bit segment round trip** — for an MSB-first 3|2|3 layout,
   packing fields as `a * 32 + b * 8 + c` and extracting them with division
   and remainder recovers all three source values under their width bounds.
4. **Octet range** — every valid 3|2|3 packed value is less than 256.
5. **Injectivity** — two valid 3|2|3 field tuples with the same packed value
   must be equal component by component.

CI builds the explicit `PlacementProof` target, prints theorem axiom
dependencies, and fails if `sorryAx` appears.

## Important limitations

- The concrete segment is currently modeled as a natural-number bit layout;
  it is not yet a Go `[]byte` implementation or a proof of Go byte order.
- These are foundational model theorems, not a proof of the Go codec.
- No general arbitrary-width segment theorem, variable-length field,
  conditional-presence, Element Layout, or all-24-Placement theorem is claimed.
- The refinement relation between the Lean model and the Go implementation
  remains future work.
- The field round-trip theorem currently reports Lean's `propext` dependency;
  the ownership and concrete segment theorems are separately audited.
- No `sorry`, custom axioms, or unverified assumptions are accepted in the
  stated proofs.

## Run locally

From this directory, run:

```sh
lake build PlacementProof
lake env lean PlacementProof.lean
```

The build uses the pinned Lean toolchain and Lean core only.

## Next proof obligations

1. Generalize the 3|2|3 proof to arbitrary field widths and offsets.
2. Define a byte-array representation and prove bit-order / byte-order
   correspondence.
3. Prove the layout compiler's acceptance conditions imply coverage,
   disjointness, and width constraints.
4. Model sequential Element Layout steps (length-delimited, repeated, nested,
   oneof, and conditional blocks) and prove compositional round trips.
5. Establish a separately reviewable refinement relation between the Lean
   model and the Go implementation before making any implementation-level
   correctness claim.
