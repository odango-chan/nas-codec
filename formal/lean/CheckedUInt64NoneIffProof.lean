import ErrorBoundaryProof

namespace PlacementProof

/-- Checked 64-bit addition fails exactly when the mathematical sum would
overflow `UInt64`. -/
theorem checked_uint64_add_none_iff (left right : UInt64) :
    checkedUInt64Add left right = none ↔
      2 ^ 64 ≤ left.toNat + right.toNat := by
  unfold checkedUInt64Add
  by_cases h : left.toNat + right.toNat < 2 ^ 64
  · simp [h]
  · simp [h]
    omega

#print axioms checked_uint64_add_none_iff

end PlacementProof
