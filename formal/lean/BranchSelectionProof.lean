import RegistryValidationProof

namespace PlacementProof

/-- One conditional branch: its guard and the branch tag selected on a true
guard. Unknown guards fail closed and never fall through to a later branch. -/
structure Branch where
  guard : ConditionExpr
  tag : Nat

def selectBranch : List Branch → Option Nat
  | [] => none
  | branch :: rest =>
      match evalCondition branch.guard with
      | some true => some branch.tag
      | some false => selectBranch rest
      | none => none

theorem select_branch_nil :
    selectBranch [] = none := rfl

theorem select_branch_true
    (branch : Branch) (rest : List Branch)
    (h : evalCondition branch.guard = some true) :
    selectBranch (branch :: rest) = some branch.tag := by
  simp [selectBranch, h]

theorem select_branch_false
    (branch : Branch) (rest : List Branch)
    (h : evalCondition branch.guard = some false) :
    selectBranch (branch :: rest) = selectBranch rest := by
  simp [selectBranch, h]

theorem select_branch_unknown
    (branch : Branch) (rest : List Branch)
    (h : evalCondition branch.guard = none) :
    selectBranch (branch :: rest) = none := by
  simp [selectBranch, h]

theorem select_branch_some_mem
    (branches : List Branch) (tag : Nat)
    (h : selectBranch branches = some tag) :
    ∃ branch, branch ∈ branches ∧ branch.tag = tag ∧
      evalCondition branch.guard = some true := by
  induction branches with
  | nil => simp [selectBranch] at h
  | cons head rest ih =>
      cases hguard : evalCondition head.guard with
      | none => simp [selectBranch, hguard] at h
      | some value =>
          cases value with
          | false =>
              simp only [selectBranch, hguard] at h
              rcases ih h with ⟨branch, hmem, htag, htrue⟩
              exact ⟨branch, List.mem_cons_of_mem head hmem, htag, htrue⟩
          | true =>
              simp only [selectBranch, hguard, Option.some.injEq] at h
              subst tag
              exact ⟨head, by simp, rfl, hguard⟩

theorem select_branch_deterministic
    (branches : List Branch) (left right : Nat)
    (hleft : selectBranch branches = some left)
    (hright : selectBranch branches = some right) :
    left = right := by
  rw [hleft] at hright
  exact Option.some.inj hright

theorem select_branch_none_of_all_false
    (branches : List Branch)
    (h : ∀ branch, branch ∈ branches →
      evalCondition branch.guard = some false) :
    selectBranch branches = none := by
  induction branches with
  | nil => rfl
  | cons head rest ih =>
      have hhead : evalCondition head.guard = some false :=
        h head (by simp)
      have hrest : ∀ branch, branch ∈ rest →
          evalCondition branch.guard = some false := by
        intro branch hmem
        exact h branch (List.mem_cons_of_mem head hmem)
      simp [selectBranch, hhead, ih hrest]

#print axioms select_branch_nil
#print axioms select_branch_true
#print axioms select_branch_false
#print axioms select_branch_unknown
#print axioms select_branch_some_mem
#print axioms select_branch_deterministic
#print axioms select_branch_none_of_all_false

end PlacementProof
