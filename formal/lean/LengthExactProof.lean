import FuelTraversalProof

namespace PlacementProof

/-- A derived length is exactly the total exactly when the count division has
no remainder. -/
theorem count_exact_iff
    (total header elementBits : Nat)
    (hheader : header ≤ total) (h : elementBits ≠ 0) :
    derivedLength header (countFromBits total header elementBits) elementBits = total ↔
      (total - header) % elementBits = 0 := by
  unfold derivedLength
  rw [count_from_bits_nonzero total header elementBits h]
  have hdiv := Nat.div_add_mod' (total - header) elementBits
  have hmod := Nat.mod_lt (total - header) (Nat.pos_of_ne_zero h)
  constructor
  · intro heq
    omega
  · intro hzero
    omega

theorem count_remainder_eq_zero_iff
    (total header elementBits : Nat)
    (hheader : header ≤ total) (h : elementBits ≠ 0) :
    total - derivedLength header (countFromBits total header elementBits) elementBits = 0 ↔
      (total - header) % elementBits = 0 := by
  have hexact := count_exact_iff total header elementBits hheader h
  have hle := count_derived_le_total total header elementBits hheader h
  constructor
  · intro hzero
    apply hexact.mp
    omega
  · intro hmod
    have heq := hexact.mpr hmod
    omega

#print axioms count_exact_iff
#print axioms count_remainder_eq_zero_iff

end PlacementProof
