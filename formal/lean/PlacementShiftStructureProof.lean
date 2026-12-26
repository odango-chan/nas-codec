import PlacementShiftAlgebraProof

namespace PlacementProof

/-- Shifting distributes over list append. -/
theorem shiftFields_append (offset : Nat) (left right : List FieldRange) :
    shiftFields offset (left ++ right) =
      shiftFields offset left ++ shiftFields offset right := by
  simp [shiftFields]

/-- Shifting preserves the number of fields. -/
theorem shiftFields_length (offset : Nat) (fields : List FieldRange) :
    (shiftFields offset fields).length = fields.length := by
  simp [shiftFields]

#print axioms shiftFields_append
#print axioms shiftFields_length

end PlacementProof
