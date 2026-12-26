import LengthMeasureProof

namespace PlacementProof

/-- A declared LENGTH_WIDTH case: discriminator value, selected width and an
optional message-direction restriction. -/
structure LengthWidthCase where
  whenValue : Nat
  width : Nat
  direction : Option Nat

/-- A matching case with a direction restriction is an error when the caller's
direction is unknown; Go returns CONDITION_VIOLATION instead of guessing. -/
def lengthWidthCaseDirectionError
    (c : LengthWidthCase) (value : Nat) (direction : Option Nat) : Bool :=
  (c.whenValue == value) && c.direction.isSome && direction.isNone

/-- A case is a candidate when its value matches and either it has no
direction restriction or the caller direction matches it. -/
def lengthWidthCaseIsCandidate
    (c : LengthWidthCase) (value : Nat) (direction : Option Nat) : Bool :=
  (c.whenValue == value) &&
    (match c.direction with
     | none => true
     | some d => direction == some d)

def lengthWidthHasDirectionError
    (cases : List LengthWidthCase) (value : Nat) (direction : Option Nat) : Bool :=
  cases.any (fun c => lengthWidthCaseDirectionError c value direction)

def lengthWidthCandidates
    (cases : List LengthWidthCase) (value : Nat) (direction : Option Nat) : List Nat :=
  (cases.filter (fun c => lengthWidthCaseIsCandidate c value direction)).map
    (fun c => c.width)

/-- Abstract model of Go's `evaluateLengthWidthRule` selection: reject an
unknown direction for a matching directional case; otherwise use the default
when there is no candidate, or the unique candidate width; conflicting widths
are rejected. -/
def selectLengthWidth
    (defaultWidth : Nat) (cases : List LengthWidthCase)
    (value : Nat) (direction : Option Nat) : Option Nat :=
  if lengthWidthHasDirectionError cases value direction then
    none
  else
    match lengthWidthCandidates cases value direction with
    | [] => some defaultWidth
    | w :: rest =>
        if rest.all (fun x => x = w) then some w else none

theorem select_length_width_direction_error
    (defaultWidth : Nat) (cases : List LengthWidthCase) (value : Nat)
    (h : lengthWidthHasDirectionError cases value none = true) :
    selectLengthWidth defaultWidth cases value none = none := by
  simp [selectLengthWidth, h]

theorem select_length_width_no_candidates
    (defaultWidth : Nat) (cases : List LengthWidthCase) (value : Nat)
    (direction : Option Nat)
    (herr : lengthWidthHasDirectionError cases value direction = false)
    (hempty : lengthWidthCandidates cases value direction = []) :
    selectLengthWidth defaultWidth cases value direction = some defaultWidth := by
  simp [selectLengthWidth, herr, hempty]

theorem select_length_width_unique
    (defaultWidth : Nat) (cases : List LengthWidthCase) (value : Nat)
    (direction : Option Nat) (w : Nat) (rest : List Nat)
    (herr : lengthWidthHasDirectionError cases value direction = false)
    (hcands : lengthWidthCandidates cases value direction = w :: rest)
    (hall : rest.all (fun x => x = w) = true) :
    selectLengthWidth defaultWidth cases value direction = some w := by
  simp [selectLengthWidth, herr, hcands, hall]

theorem select_length_width_conflict
    (defaultWidth : Nat) (cases : List LengthWidthCase) (value : Nat)
    (direction : Option Nat) (w₁ w₂ : Nat)
    (herr : lengthWidthHasDirectionError cases value direction = false)
    (h₁ : w₁ ∈ lengthWidthCandidates cases value direction)
    (h₂ : w₂ ∈ lengthWidthCandidates cases value direction)
    (hne : w₁ ≠ w₂) :
    selectLengthWidth defaultWidth cases value direction = none := by
  have herr' : lengthWidthHasDirectionError cases value direction ≠ true := by
    simp [herr]
  unfold selectLengthWidth
  rw [if_neg herr']
  generalize hcands : lengthWidthCandidates cases value direction = cands
  have h₁c : w₁ ∈ cands := by simpa [hcands] using h₁
  have h₂c : w₂ ∈ cands := by simpa [hcands] using h₂
  cases cands with
  | nil => simp at h₁c
  | cons c rest =>
      have hnotall : rest.all (fun x => x = c) ≠ true := by
        intro hall
        have h₁' : w₁ = c := by
          have hmem : w₁ ∈ c :: rest := h₁c
          rcases List.mem_cons.mp hmem with heq | hrest
          · exact heq
          · simpa using (List.all_eq_true.mp hall) w₁ hrest
        have h₂' : w₂ = c := by
          have hmem : w₂ ∈ c :: rest := h₂c
          rcases List.mem_cons.mp hmem with heq | hrest
          · exact heq
          · simpa using (List.all_eq_true.mp hall) w₂ hrest
        exact hne (h₁'.trans h₂'.symm)
      simp [hnotall]

theorem select_length_width_ok_all_candidates
    (defaultWidth : Nat) (cases : List LengthWidthCase) (value : Nat)
    (direction : Option Nat) (w : Nat)
    (h : selectLengthWidth defaultWidth cases value direction = some w) :
    lengthWidthHasDirectionError cases value direction = false ∧
      ∀ x, x ∈ lengthWidthCandidates cases value direction → x = w := by
  by_cases herr : lengthWidthHasDirectionError cases value direction = true
  · simp [selectLengthWidth, herr] at h
  · have herrfalse : lengthWidthHasDirectionError cases value direction = false := by
      cases hb : lengthWidthHasDirectionError cases value direction <;> simp_all
    refine ⟨herrfalse, ?_⟩
    have hsel := h
    unfold selectLengthWidth at hsel
    simp only [herrfalse, Bool.false_eq_true, if_false] at hsel
    generalize hcands : lengthWidthCandidates cases value direction = cands at hsel ⊢
    cases cands with
    | nil => intro x hx; simp at hx
    | cons c rest =>
        by_cases hall : rest.all (fun x => x = c) = true
        · simp only [hall, if_true, Option.some.injEq] at hsel
          subst w
          intro x hx
          have hmem : x ∈ c :: rest := by simpa [hcands] using hx
          rcases List.mem_cons.mp hmem with heq | hrest
          · exact heq
          · simpa using (List.all_eq_true.mp hall) x hrest
        · simp [hall] at hsel

#print axioms select_length_width_direction_error
#print axioms select_length_width_no_candidates
#print axioms select_length_width_unique
#print axioms select_length_width_conflict
#print axioms select_length_width_ok_all_candidates

end PlacementProof
