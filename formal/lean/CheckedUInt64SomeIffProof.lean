import CheckedUInt64NoneIffProof

namespace PlacementProof

/-- Checked 64-bit addition succeeds with `result` iff the mathematical sum is
in range and `result` has exactly that value. -/
theorem checked_uint64_add_some_iff
    (left right result : UInt64) :
    checkedUInt64Add left right = some result ↔
      left.toNat + right.toNat < 2 ^ 64 ∧
        result.toNat = left.toNat + right.toNat := by
  unfold checkedUInt64Add
  by_cases h : left.toNat + right.toNat < 2 ^ 64
  · simp [h]
    constructor
    · intro hres
      rw [← hres, UInt64.toNat_add, Nat.mod_eq_of_lt h]
    · intro hres
      apply UInt64.toNat_inj.mp
      rw [UInt64.toNat_add, hres, Nat.mod_eq_of_lt h]
  · simp [h]

#print axioms checked_uint64_add_some_iff

end PlacementProof
