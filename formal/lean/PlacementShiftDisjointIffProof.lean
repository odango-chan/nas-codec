import PlacementShiftWithinIffProof

namespace PlacementProof

/-- Shifting every field by a fixed offset preserves pairwise disjointness in
both directions. -/
theorem shift_fields_pairwiseDisjoint_iff
    (offset : Nat) (fields : List FieldRange) :
    PairwiseDisjoint (shiftFields offset fields) ↔
      PairwiseDisjoint fields := by
  constructor
  · intro h left hleft right hright hne bit hownLeft hownRight
    have hleft' : (⟨offset + left.start, left.width⟩ : FieldRange) ∈
        shiftFields offset fields :=
      List.mem_map.mpr ⟨left, hleft, rfl⟩
    have hright' : (⟨offset + right.start, right.width⟩ : FieldRange) ∈
        shiftFields offset fields :=
      List.mem_map.mpr ⟨right, hright, rfl⟩
    have hne' : (⟨offset + left.start, left.width⟩ : FieldRange) ≠
        ⟨offset + right.start, right.width⟩ := by
      intro hEq
      apply hne
      have hstart : offset + left.start = offset + right.start := by
        simpa using congrArg FieldRange.start hEq
      have hwidth : left.width = right.width := by
        simpa using congrArg FieldRange.width hEq
      have hs : left.start = right.start := by omega
      cases left
      cases right
      dsimp at hs hwidth
      simp [hs, hwidth]
    have hownLeft' : owns ⟨offset + left.start, left.width⟩ (offset + bit) := by
      rcases hownLeft with ⟨hstart, hend⟩
      unfold owns
      change offset + left.start ≤ offset + bit ∧
        offset + bit < offset + left.start + left.width
      omega
    have hownRight' : owns ⟨offset + right.start, right.width⟩ (offset + bit) := by
      rcases hownRight with ⟨hstart, hend⟩
      unfold owns
      change offset + right.start ≤ offset + bit ∧
        offset + bit < offset + right.start + right.width
      omega
    exact h _ hleft' _ hright' hne' (offset + bit) hownLeft' hownRight'
  · exact shift_fields_pairwiseDisjoint offset fields

#print axioms shift_fields_pairwiseDisjoint_iff

end PlacementProof
