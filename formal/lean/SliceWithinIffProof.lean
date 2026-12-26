import ErrorBoundaryProof

namespace PlacementProof

/-- A bounded slice succeeds with the exact slice value iff the requested range
is in bounds. -/
theorem slice_within_some_iff
    (data : List Nat) (offset length : Nat) (result : List Nat) :
    sliceWithin data offset length = some result ↔
      offset + length ≤ data.length ∧
        result = (data.drop offset).take length := by
  unfold sliceWithin
  by_cases h : offset + length ≤ data.length
  · simp [h]
    constructor
    · rintro rfl
      exact rfl
    · intro hres
      exact hres.symm
  · simp [h]

/-- A bounded slice fails exactly when the requested range is out of bounds. -/
theorem slice_within_none_iff
    (data : List Nat) (offset length : Nat) :
    sliceWithin data offset length = none ↔
      data.length < offset + length := by
  unfold sliceWithin
  by_cases h : offset + length ≤ data.length
  · simp [h]
  · simp [h]
    omega

#print axioms slice_within_some_iff
#print axioms slice_within_none_iff

end PlacementProof
