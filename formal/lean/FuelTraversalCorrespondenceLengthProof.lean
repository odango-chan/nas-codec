import FuelTraversalCorrespondenceProof

namespace PlacementProof

/-- Pointwise step correspondence implies equal input/result lengths. -/
theorem stepCorrespondence_length_eq
    {α β : Type} (step : α → Option β)
    (values : List α) (results : List β)
    (h : StepCorrespondence step values results) :
    results.length = values.length := by
  induction h with
  | nil => rfl
  | cons _ _ ih => simp [ih]

#print axioms stepCorrespondence_length_eq

end PlacementProof
