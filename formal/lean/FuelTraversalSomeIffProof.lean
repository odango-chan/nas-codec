import FuelTraversalSuccessProof
import FuelTraversalNoneIffProof

namespace PlacementProof

/-- Fuel-bounded traversal succeeds exactly when the list fits in the fuel and
every element step succeeds. -/
theorem traverse_bounded_some_iff
    {α β : Type} (fuel : Nat) (step : α → Option β) (values : List α) :
    (∃ results, traverseBounded fuel step values = some results) ↔
      values.length ≤ fuel ∧
        ∀ value, value ∈ values → ∃ result, step value = some result := by
  constructor
  · intro h
    rcases h with ⟨results, hresults⟩
    have hle : results.length ≤ fuel :=
      traverse_bounded_some_length_le_fuel fuel step values results hresults
    have heq : results.length = values.length :=
      traverse_bounded_some_length_eq fuel step values results hresults
    have hlen : values.length ≤ fuel := by omega
    have hsteps : ∀ value, value ∈ values → ∃ result, step value = some result := by
      intro value hmem
      exact traverse_bounded_step_some_of_mem fuel step values results hresults value hmem
    exact ⟨hlen, hsteps⟩
  · intro h
    rcases h with ⟨hlen, hsteps⟩
    exact traverse_bounded_enough fuel step values hlen hsteps

#print axioms traverse_bounded_some_iff

end PlacementProof
