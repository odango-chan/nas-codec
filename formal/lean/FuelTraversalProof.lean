import InstanceTreeProof

namespace PlacementProof

/-- A fuel-bounded list traversal: each consumed element costs one unit. -/
def traverseBounded {α β : Type} :
    Nat → (α → Option β) → List α → Option (List β)
  | _, _, [] => some []
  | 0, _, _ :: _ => none
  | fuel + 1, step, value :: rest =>
      match step value with
      | none => none
      | some result =>
          match traverseBounded fuel step rest with
          | none => none
          | some results => some (result :: results)

theorem traverse_bounded_nil {α β : Type} (fuel : Nat)
    (step : α → Option β) :
    traverseBounded fuel step [] = some [] := by
  cases fuel <;> rfl

theorem traverse_bounded_zero_cons {α β : Type} (step : α → Option β)
    (value : α) (rest : List α) :
    traverseBounded 0 step (value :: rest) = none := rfl

theorem traverse_bounded_some_length_le_fuel
    {α β : Type} (fuel : Nat) (step : α → Option β)
    (values : List α) (results : List β)
    (h : traverseBounded fuel step values = some results) :
    results.length ≤ fuel := by
  induction fuel generalizing values results with
  | zero =>
      cases values with
      | nil =>
          simp [traverseBounded] at h
          subst results
          simp
      | cons value rest => simp [traverseBounded] at h
  | succ fuel ih =>
      cases values with
      | nil =>
          simp [traverseBounded] at h
          subst results
          simp
      | cons value rest =>
          simp only [traverseBounded] at h
          cases hstep : step value with
          | none => simp [hstep] at h
          | some result =>
              cases hrest : traverseBounded fuel step rest with
              | none => simp [hstep, hrest] at h
              | some restResults =>
                  simp only [hstep, hrest, Option.some.injEq] at h
                  subst results
                  have hle := ih rest restResults hrest
                  simp
                  omega

theorem traverse_bounded_some_length_eq
    {α β : Type} (fuel : Nat) (step : α → Option β)
    (values : List α) (results : List β)
    (h : traverseBounded fuel step values = some results) :
    results.length = values.length := by
  induction fuel generalizing values results with
  | zero =>
      cases values with
      | nil =>
          simp [traverseBounded] at h
          subst results
          simp
      | cons value rest => simp [traverseBounded] at h
  | succ fuel ih =>
      cases values with
      | nil =>
          simp [traverseBounded] at h
          subst results
          simp
      | cons value rest =>
          simp only [traverseBounded] at h
          cases hstep : step value with
          | none => simp [hstep] at h
          | some result =>
              cases hrest : traverseBounded fuel step rest with
              | none => simp [hstep, hrest] at h
              | some restResults =>
                  simp only [hstep, hrest, Option.some.injEq] at h
                  subst results
                  have hlen := ih rest restResults hrest
                  simp
                  omega

theorem traverse_bounded_enough
    {α β : Type} (fuel : Nat) (step : α → Option β)
    (values : List α)
    (hlen : values.length ≤ fuel)
    (hsteps : ∀ value, value ∈ values → ∃ result, step value = some result) :
    ∃ results, traverseBounded fuel step values = some results := by
  induction values generalizing fuel with
  | nil => exact ⟨[], traverse_bounded_nil fuel step⟩
  | cons value rest ih =>
      cases fuel with
      | zero => simp at hlen
      | succ fuel =>
          have hlen' : rest.length ≤ fuel := by simp at hlen; omega
          rcases hsteps value (by simp) with ⟨result, hstep⟩
          have hrestSteps : ∀ item, item ∈ rest → ∃ result, step item = some result := by
            intro item hmem
            exact hsteps item (List.mem_cons_of_mem value hmem)
          rcases ih fuel hlen' hrestSteps with ⟨results, hres⟩
          refine ⟨result :: results, ?_⟩
          simp [traverseBounded, hstep, hres]

theorem traverse_bounded_insufficient
    {α β : Type} (fuel : Nat) (step : α → Option β)
    (values : List α)
    (hshort : fuel < values.length) :
    traverseBounded fuel step values = none := by
  cases hres : traverseBounded fuel step values with
  | none => rfl
  | some results =>
      have hle := traverse_bounded_some_length_le_fuel fuel step values results hres
      have heq := traverse_bounded_some_length_eq fuel step values results hres
      omega

#print axioms traverse_bounded_nil
#print axioms traverse_bounded_zero_cons
#print axioms traverse_bounded_some_length_le_fuel
#print axioms traverse_bounded_some_length_eq
#print axioms traverse_bounded_enough
#print axioms traverse_bounded_insufficient

end PlacementProof
