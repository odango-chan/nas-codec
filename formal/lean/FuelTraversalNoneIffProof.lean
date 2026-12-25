import FuelTraversalFailureProof

namespace PlacementProof

/-- Fuel-bounded traversal fails exactly when the list is longer than the fuel
or some element step fails. -/
theorem traverse_bounded_none_iff
    {α β : Type} (fuel : Nat) (step : α → Option β) (values : List α) :
    traverseBounded fuel step values = none ↔
      fuel < values.length ∨ ∃ value, value ∈ values ∧ step value = none := by
  constructor
  · intro hnone
    by_cases hshort : fuel < values.length
    · exact Or.inl hshort
    · have hlen : values.length ≤ fuel := Nat.le_of_not_gt hshort
      by_cases hsteps : ∀ value, value ∈ values → ∃ result, step value = some result
      · rcases traverse_bounded_enough fuel step values hlen hsteps with
          ⟨results, hsuccess⟩
        rw [hnone] at hsuccess
        simp at hsuccess
      · have hbad : ∃ value, value ∈ values ∧ step value = none := by
          by_cases hbad : ∃ value, value ∈ values ∧ step value = none
          · exact hbad
          · exfalso
            apply hsteps
            intro value hmem
            cases hvalue : step value with
            | none => exact False.elim (hbad ⟨value, hmem, hvalue⟩)
            | some result => exact ⟨result, rfl⟩
        exact Or.inr hbad
  · intro h
    rcases h with hshort | ⟨value, hmem, hvalue⟩
    · exact traverse_bounded_insufficient fuel step values hshort
    · exact traverse_bounded_none_of_step_none fuel step values value hmem hvalue

#print axioms traverse_bounded_none_iff

end PlacementProof
