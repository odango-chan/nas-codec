import LengthWidthProof

namespace PlacementProof

/-- Length-width selection returns `some w` exactly when there is no direction
error, every candidate width equals `w`, and either there were no candidates
(so `w` is the default) or `w` is one of the candidates. -/
theorem select_length_width_some_iff
    (defaultWidth : Nat) (cases : List LengthWidthCase)
    (value : Nat) (direction : Option Nat) (w : Nat) :
    selectLengthWidth defaultWidth cases value direction = some w ↔
      lengthWidthHasDirectionError cases value direction = false ∧
        (∀ x, x ∈ lengthWidthCandidates cases value direction → x = w) ∧
        (w = defaultWidth ∨ w ∈ lengthWidthCandidates cases value direction) := by
  constructor
  · intro h
    have hok := select_length_width_ok_all_candidates defaultWidth cases value direction w h
    refine ⟨hok.1, hok.2, ?_⟩
    unfold selectLengthWidth at h
    simp only [hok.1, Bool.false_eq_true, if_false] at h
    generalize hcands : lengthWidthCandidates cases value direction = cands at h
    cases cands with
    | nil =>
        simp at h
        exact Or.inl h.symm
    | cons c rest =>
        by_cases hall : rest.all (fun x => x = c) = true
        · simp only [hall, if_true, Option.some.injEq] at h
          subst w
          exact Or.inr (by simp [hcands])
        · simp [hall] at h
  · intro h
    rcases h with ⟨herr, hall, hw⟩
    have herrfalse : lengthWidthHasDirectionError cases value direction = false := herr
    unfold selectLengthWidth
    simp only [herrfalse, Bool.false_eq_true, if_false]
    generalize hcands : lengthWidthCandidates cases value direction = cands
    cases cands with
    | nil =>
        have hw' : w = defaultWidth := by
          rcases hw with heq | hmem
          · exact heq
          · simp [hcands] at hmem
        subst w
        simp
    | cons c rest =>
        have hc : c = w := by
          apply hall c
          simp [hcands]
        have hrestc : rest.all (fun x => x = c) = true := by
          apply List.all_eq_true.mpr
          intro x hx
          have hxw : x = w := hall x (by simp [hcands, hx])
          simp [hxw, hc]
        have hrestw : rest.all (fun x => x = w) = true := by
          simpa [hc] using hrestc
        simp [hrestw]
        constructor
        · intro x hx
          have hxw : x = w := hall x (by simp [hcands, hx])
          exact hxw.trans hc.symm
        · exact hc

#print axioms select_length_width_some_iff

end PlacementProof
