import PlacementShiftStructureProof

namespace PlacementProof

/-- A field belongs to a shifted segment exactly when it is the image of some
source field under the same shift. -/
theorem shiftFields_mem_iff (offset : Nat) (fields : List FieldRange)
    (field : FieldRange) :
    field ∈ shiftFields offset fields ↔
      ∃ source, source ∈ fields ∧
        field = ⟨offset + source.start, source.width⟩ := by
  simp [shiftFields, eq_comm]

#print axioms shiftFields_mem_iff

end PlacementProof
