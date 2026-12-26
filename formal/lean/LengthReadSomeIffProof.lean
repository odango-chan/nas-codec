import LengthReadNoneIffProof

namespace PlacementProof

/-- A successful length-prefix read has the exact width, cursor advance and
decoded value determined by the slice. -/
theorem read_length_at_some_iff
    (data : List Nat) (cursor width value after : Nat) :
    readLengthAt data cursor width = some (value, after) ↔
      cursor + width ≤ data.length ∧
        after = cursor + width ∧
        value = decodeBigEndianOctets ((data.drop cursor).take width) := by
  unfold readLengthAt
  by_cases h : cursor + width ≤ data.length
  · simp [h]
    constructor
    · rintro ⟨h1, h2⟩
      exact ⟨h2.symm, h1.symm⟩
    · rintro ⟨h1, h2⟩
      exact ⟨h2.symm, h1.symm⟩
  · simp [h]

#print axioms read_length_at_some_iff

end PlacementProof
