import PlacementShiftMembershipProof

namespace PlacementProof

/-- Shifting a segment preserves its fields-within bound, adding the shift to
the bound. -/
theorem shiftFields_fieldsWithin (offset length : Nat) (fields : List FieldRange)
    (h : FieldsWithin fields length) :
    FieldsWithin (shiftFields offset fields) (offset + length) := by
  intro field hmem
  rcases (shiftFields_mem_iff offset fields field).mp hmem with ⟨source, hsrc, rfl⟩
  have hs := h source hsrc
  simpa [FieldRange.start, FieldRange.width, Nat.add_assoc]
    using Nat.add_le_add_left hs offset

#print axioms shiftFields_fieldsWithin

end PlacementProof
