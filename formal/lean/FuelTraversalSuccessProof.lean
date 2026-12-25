import ReadinessAggregationProof

namespace PlacementProof

/-- A successful fuel-bounded traversal implies every element step succeeded. -/
theorem traverse_bounded_step_some_of_mem
    {α β : Type} (fuel : Nat) (step : α → Option β)
    (values : List α) (results : List β)
    (h : traverseBounded fuel step values = some results)
    (value : α) (hmem : value ∈ values) :
    ∃ result, step value = some result := by
  induction fuel generalizing values results with
  | zero =>
      cases values with
      | nil => simp at hmem
      | cons head rest => simp [traverseBounded] at h
  | succ fuel ih =>
      cases values with
      | nil => simp at hmem
      | cons head rest =>
          simp only [traverseBounded] at h
          cases hstep : step head with
          | none => simp [hstep] at h
          | some result =>
              cases hrest : traverseBounded fuel step rest with
              | none => simp [hstep, hrest] at h
              | some restResults =>
                  simp only [hstep, hrest, Option.some.injEq] at h
                  subst results
                  rcases List.mem_cons.mp hmem with rfl | hrestMem
                  · exact ⟨result, hstep⟩
                  · exact ih rest restResults hrest hrestMem

#print axioms traverse_bounded_step_some_of_mem

end PlacementProof
