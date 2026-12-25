import PlacementCompositionProof

namespace PlacementProof

/-- Shifting a segment by `b` and then by `a` is shifting it by `a + b`. -/
theorem shiftFields_shiftFields (a b : Nat) (fields : List FieldRange) :
    shiftFields a (shiftFields b fields) = shiftFields (a + b) fields := by
  induction fields with
  | nil => simp [shiftFields]
  | cons field rest ih =>
      simp [shiftFields, Nat.add_assoc]

/-- Shifting by zero leaves a segment unchanged. -/
theorem shiftFields_zero (fields : List FieldRange) :
    shiftFields 0 fields = fields := by
  induction fields with
  | nil => rfl
  | cons field rest ih => simp [shiftFields]

#print axioms shiftFields_shiftFields
#print axioms shiftFields_zero

end PlacementProof
