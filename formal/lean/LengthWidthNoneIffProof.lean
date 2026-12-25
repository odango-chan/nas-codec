import LengthWidthProof

namespace PlacementProof

/-- Length-width selection fails exactly on a direction error or on two
distinct candidate widths. -/
theorem select_length_width_none_iff
    (defaultWidth : Nat) (cases : List LengthWidthCase)
    (value : Nat) (direction : Option Nat) :
    selectLengthWidth defaultWidth cases value direction = none ↔
      lengthWidthHasDirectionError cases value direction = true ∨
        ∃ w₁ w₂, w₁ ∈ lengthWidthCandidates cases value direction ∧
          w₂ ∈ lengthWidthCandidates cases value direction ∧ w₁ ≠ w₂ := by
  constructor
  · intro h
    by_cases herr : lengthWidthHasDirectionError cases value direction = true
    · exact Or.inl herr
    · have herrfalse : lengthWidthHasDirectionError cases value direction = false := by
        cases hb : lengthWidthHasDirectionError cases value direction <;> simp_all
      unfold selectLengthWidth at h
      simp only [herrfalse, Bool.false_eq_true, if_false] at h
      generalize hcands : lengthWidthCandidates cases value direction = cands at h
      cases cands with
      | nil => simp at h
      | cons c rest =>
          by_cases hall : rest.all (fun x => x = c) = true
          · simp [hall] at h
          · have hex : ∃ x, x ∈ rest ∧ x ≠ c := by
              by_cases hex : ∃ x, x ∈ rest ∧ x ≠ c
              · exact hex
              · exfalso
                apply hall
                apply List.all_eq_true.mpr
                intro x hx
                by_cases hxeq : x = c
                · simp [hxeq]
                · exact False.elim (hex ⟨x, hx, hxeq⟩)
            rcases hex with ⟨x, hx, hne⟩
            exact Or.inr ⟨c, x, by simp,
              by simp [hx], hne.symm⟩
  · intro h
    rcases h with herr | ⟨w₁, w₂, h₁, h₂, hne⟩
    · simp [selectLengthWidth, herr]
    · by_cases herr : lengthWidthHasDirectionError cases value direction = true
      · simp [selectLengthWidth, herr]
      · have herrfalse : lengthWidthHasDirectionError cases value direction = false := by
          cases hb : lengthWidthHasDirectionError cases value direction <;> simp_all
        exact select_length_width_conflict defaultWidth cases value direction w₁ w₂
          herrfalse h₁ h₂ hne

#print axioms select_length_width_none_iff

end PlacementProof
