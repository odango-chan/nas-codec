# Formal Placement proof experiment — Phase 0

This is an isolated Lean 4 proof prototype. It does not change the Go codec,
Descriptor contract, public API, or runtime behavior.

## Scope

The first kernel-checked results are deliberately small:

1. **Unique bit ownership** — assuming declared half-open ranges cover the
   segment and distinct fields are pairwise disjoint, every in-range bit has
   exactly one owner.
2. **Field round trip** — a natural-number field value within its declared
   bit-width is recovered exactly after representation in the corresponding
   finite range.

The second theorem uses Lean Fin over the range 2 to the power of width as
the bounded wire-value domain. It proves a field-level property, not byte
ordering, whole-segment packing, conditional presence, or correspondence with
the Go implementation.

## Non-goals

- No changes to NAS schemas or generated protobuf APIs.
- No changes to Go Encode/Decode implementation.
- No sorry, custom axioms, or unverified assumptions in the stated theorems.
- No claim that 24/24 Placement execution paths are formally verified.
- No claim of end-to-end Codec correctness.

## Run locally

From this directory, run: lake build

The build uses the pinned Lean toolchain in this package directory and Lean core only. CI installs that toolchain explicitly before running `lake build`.

## Next proof obligations

1. Define a concrete segment layout and prove packing/unpacking preserves all
   field values under non-overlap, coverage, and width constraints.
2. Prove the layout compiler's acceptance conditions imply those constraints.
3. Model sequential Element Layout steps (length-delimited, repeated, nested,
   oneof, and conditional blocks) and prove compositional round trips.
4. Establish a separately reviewable refinement relation between the Lean
   model and the Go implementation before making any implementation-level
   correctness claim.
