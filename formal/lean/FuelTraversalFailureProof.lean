import ByteFieldListProof

namespace PlacementProof

/-- A failing element step makes a fuel-bounded traversal fail. -/
theorem traverse_bounded_none_of_step_none
    {α β : Type} (fuel : Nat) (step : α → Option β)
    (values : List α) (value : α)
    (hmem : value ∈ values) (hstep : step value = none) :
    traverseBounded fuel step values = none := by
  induction fuel generalizing values with
  | zero =>
      cases values with
      | nil => simp at hmem
      | cons head rest => simp [traverseBounded]
  | succ fuel ih =>
      cases values with
      | nil => simp at hmem
      | cons head rest =>
          simp only [traverseBounded]
          rcases List.mem_cons.mp hmem with rfl | hrest
          · simp [hstep]
          · cases hhead : step head with
            | none => simp
            | some result =>
                rw [ih rest hrest]

#print axioms traverse_bounded_none_of_step_none

end PlacementProof
