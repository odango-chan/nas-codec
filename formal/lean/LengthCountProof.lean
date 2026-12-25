import BranchSelectionProof

namespace PlacementProof

/-- Derive a repeated-element count from a total bit length, a header bit
length and one element's bit width. A zero-width element has no derivable
count and is treated as zero here. -/
def countFromBits (total header elementBits : Nat) : Nat :=
  if elementBits = 0 then 0 else (total - header) / elementBits

def derivedLength (header count elementBits : Nat) : Nat :=
  header + count * elementBits

theorem count_from_bits_zero_width (total header : Nat) :
    countFromBits total header 0 = 0 := rfl

theorem count_from_bits_nonzero
    (total header elementBits : Nat) (h : elementBits ≠ 0) :
    countFromBits total header elementBits = (total - header) / elementBits := by
  simp [countFromBits, h]

theorem count_times_element_le
    (total header elementBits : Nat) (h : elementBits ≠ 0) :
    countFromBits total header elementBits * elementBits ≤ total - header := by
  rw [count_from_bits_nonzero total header elementBits h]
  exact Nat.div_mul_le_self (total - header) elementBits

theorem count_derived_le_total
    (total header elementBits : Nat) (hheader : header ≤ total)
    (h : elementBits ≠ 0) :
    derivedLength header (countFromBits total header elementBits) elementBits ≤ total := by
  unfold derivedLength
  have hle := count_times_element_le total header elementBits h
  omega

theorem count_remainder_lt
    (total header elementBits : Nat) (hheader : header ≤ total)
    (h : elementBits ≠ 0) :
    total - derivedLength header (countFromBits total header elementBits) elementBits <
      elementBits := by
  unfold derivedLength
  rw [count_from_bits_nonzero total header elementBits h]
  have hdiv := Nat.div_add_mod' (total - header) elementBits
  have hmod := Nat.mod_lt (total - header) (Nat.pos_of_ne_zero h)
  have hsub : total - (header + (total - header) / elementBits * elementBits)
      = (total - header) % elementBits := by
    omega
  rw [hsub]
  exact hmod

theorem count_zero_when_total_lt_header
    (total header elementBits : Nat) (h : total < header) :
    countFromBits total header elementBits = 0 := by
  have hsub : total - header = 0 := Nat.sub_eq_zero_of_le (Nat.le_of_lt h)
  simp [countFromBits, hsub]

#print axioms count_from_bits_zero_width
#print axioms count_from_bits_nonzero
#print axioms count_times_element_le
#print axioms count_derived_le_total
#print axioms count_remainder_lt
#print axioms count_zero_when_total_lt_header

end PlacementProof
