import Lean.Elab.Tactic.Omega

namespace PlacementProof

/-- A field occupies a half-open interval of segment-relative bits. -/
structure FieldRange where
  start : Nat
  width : Nat
  deriving DecidableEq, Repr

def owns (field : FieldRange) (bit : Nat) : Prop :=
  field.start ≤ bit ∧ bit < field.start + field.width

/-- Every bit below the segment length is covered by some declared field. -/
def Covers (fields : List FieldRange) (length : Nat) : Prop :=
  ∀ bit, bit < length → ∃ field, field ∈ fields ∧ owns field bit

/-- Distinct declared fields may not claim the same bit. -/
def PairwiseDisjoint (fields : List FieldRange) : Prop :=
  ∀ left, left ∈ fields →
    ∀ right, right ∈ fields →
      left ≠ right →
        ∀ bit, owns left bit → owns right bit → False

/--
If the declared ranges cover the segment and are pairwise disjoint,
every in-range bit has exactly one owner.
-/
theorem segment_has_unique_owner
    (fields : List FieldRange) (length : Nat)
    (hcover : Covers fields length)
    (hdisjoint : PairwiseDisjoint fields) :
    ∀ bit, bit < length →
      ∃ field, field ∈ fields ∧ owns field bit ∧
        ∀ other, other ∈ fields → owns other bit → other = field := by
  intro bit hbit
  obtain ⟨field, hmem, howns⟩ := hcover bit hbit
  refine ⟨field, hmem, howns, ?_⟩
  intro other hotherMem hotherOwns
  by_cases hEq : other = field
  · exact hEq
  · have hNe : field ≠ other := fun h => hEq h.symm
    exact False.elim (hdisjoint field hmem other hotherMem hNe bit howns hotherOwns)

/-- A field value is represented modulo the range of its declared bit width. -/
def encodeField (width value : Nat) : Fin (2 ^ width) :=
  ⟨value % (2 ^ width), Nat.mod_lt _ (Nat.pow_pos (by decide : 0 < 2))⟩

/-- Decoding a field returns its represented natural-number value. -/
def decodeField {width : Nat} (value : Fin (2 ^ width)) : Nat :=
  value.val

/--
Field-level round trip: a value inside the declared width is recovered exactly.
This is a kernel-checked theorem; it does not yet prove whole-segment execution.
-/
theorem decode_encode_field
    (width value : Nat) (hvalue : value < 2 ^ width) :
    decodeField (encodeField width value) = value := by
  unfold decodeField encodeField
  exact Nat.mod_eq_of_lt hvalue

#print axioms segment_has_unique_owner
#print axioms decode_encode_field

end PlacementProof
