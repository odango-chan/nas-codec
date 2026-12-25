import FuelTraversalSomeIffProof

namespace PlacementProof

/-- Pointwise correspondence between input elements and traversal results. -/
inductive StepCorrespondence {α β : Type} (step : α → Option β) :
    List α → List β → Prop
  | nil : StepCorrespondence step [] []
  | cons {value result restValues restResults} :
      step value = some result →
      StepCorrespondence step restValues restResults →
      StepCorrespondence step (value :: restValues) (result :: restResults)

/-- A successful fuel-bounded traversal returns results aligned pointwise with
the input elements' successful steps. -/
theorem traverse_bounded_some_correspondence
    {α β : Type} (fuel : Nat) (step : α → Option β)
    (values : List α) (results : List β)
    (h : traverseBounded fuel step values = some results) :
    StepCorrespondence step values results := by
  induction fuel generalizing values results with
  | zero =>
      cases values with
      | nil =>
          simp [traverseBounded] at h
          subst results
          exact StepCorrespondence.nil
      | cons head rest => simp [traverseBounded] at h
  | succ fuel ih =>
      cases values with
      | nil =>
          simp [traverseBounded] at h
          subst results
          exact StepCorrespondence.nil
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
                  exact StepCorrespondence.cons hstep (ih rest restResults hrest)

#print axioms traverse_bounded_some_correspondence

end PlacementProof
