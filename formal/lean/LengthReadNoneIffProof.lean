import LengthBoundaryProof

namespace PlacementProof

/-- Reading a length prefix fails exactly when the cursor does not have the
requested width available. -/
theorem read_length_at_none_iff
    (data : List Nat) (cursor width : Nat) :
    readLengthAt data cursor width = none ↔
      data.length < cursor + width := by
  unfold readLengthAt
  by_cases h : cursor + width ≤ data.length
  · simp [h]
  · simp [h]
    omega

#print axioms read_length_at_none_iff

end PlacementProof
