import PlacementShiftWithinProof

namespace PlacementProof

/-- Shifting a segment preserves the fields-within bound exactly, with the
bound shifted by the same offset. -/
theorem shiftFields_fieldsWithin_iff (offset length : Nat)
    (fields : List FieldRange) :
    FieldsWithin (shiftFields offset fields) (offset + length) ↔
      FieldsWithin fields length := by
  constructor
  · intro h field hmem
    have hmem' : (⟨offset + field.start, field.width⟩ : FieldRange) ∈
        shiftFields offset fields := by
      exact List.mem_map.mpr ⟨field, hmem, rfl⟩
    have hh := h ⟨offset + field.start, field.width⟩ hmem'
    change offset + field.start + field.width ≤ offset + length at hh
    omega
  · exact shiftFields_fieldsWithin offset length fields

#print axioms shiftFields_fieldsWithin_iff

end PlacementProof
