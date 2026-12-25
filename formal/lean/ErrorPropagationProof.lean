import InstanceScopeProof

namespace PlacementProof

/-- A fail-closed step result: either a value or an explicit numeric error. -/
inductive ErrorOutcome (α : Type) where
  | ok (value : α)
  | error (code : Nat)

namespace ErrorOutcome

def bind {α β : Type} (outcome : ErrorOutcome α)
    (next : α → ErrorOutcome β) : ErrorOutcome β :=
  match outcome with
  | ok value => next value
  | error code => error code

def map {α β : Type} (f : α → β) (outcome : ErrorOutcome α) : ErrorOutcome β :=
  match outcome with
  | ok value => ok (f value)
  | error code => error code

/-- Sequence two unit outcomes and keep the first error. -/
def combine (first second : ErrorOutcome Unit) : ErrorOutcome Unit :=
  match first with
  | ok _ => second
  | error code => error code

theorem bind_ok {α β : Type} (value : α) (next : α → ErrorOutcome β) :
    bind (ok value) next = next value := rfl

theorem bind_error {α β : Type} (code : Nat) (next : α → ErrorOutcome β) :
    bind (error code) next = error code := rfl

theorem bind_assoc {α β γ : Type} (outcome : ErrorOutcome α)
    (first : α → ErrorOutcome β) (second : β → ErrorOutcome γ) :
    bind (bind outcome first) second =
      bind outcome (fun value => bind (first value) second) := by
  cases outcome with
  | ok value => rfl
  | error code => rfl

theorem map_ok {α β : Type} (value : α) (f : α → β) :
    map f (ok value) = ok (f value) := rfl

theorem map_error {α β : Type} (code : Nat) (f : α → β) :
    map f (error code) = error code := rfl

theorem combine_ok_ok :
    combine (ok ()) (ok ()) = ok () := rfl

theorem combine_error_left (code : Nat) (second : ErrorOutcome Unit) :
    combine (error code) second = error code := rfl

theorem combine_ok_right (second : ErrorOutcome Unit) :
    combine (ok ()) second = second := rfl

/-- Traverse a list left-to-right, stopping at the first error. -/
def traverse {α β : Type} (step : α → ErrorOutcome β) :
    List α → ErrorOutcome (List β)
  | [] => ok []
  | value :: rest =>
      match step value with
      | error code => error code
      | ok result =>
          match traverse step rest with
          | error code => error code
          | ok results => ok (result :: results)

theorem traverse_nil {α β : Type} (step : α → ErrorOutcome β) :
    traverse step [] = ok [] := rfl

theorem traverse_cons_error {α β : Type} (step : α → ErrorOutcome β)
    (value : α) (rest : List α) (code : Nat)
    (h : step value = error code) :
    traverse step (value :: rest) = error code := by
  simp [traverse, h]

theorem traverse_error_origin {α β : Type} (step : α → ErrorOutcome β)
    (values : List α) (code : Nat)
    (h : traverse step values = error code) :
    ∃ value, value ∈ values ∧ step value = error code := by
  induction values with
  | nil => simp [traverse] at h
  | cons head rest ih =>
      cases hstep : step head with
      | error stepCode =>
          simp only [traverse, hstep, ErrorOutcome.error.injEq] at h
          subst stepCode
          exact ⟨head, by simp, hstep⟩
      | ok result =>
          cases hrest : traverse step rest with
          | error restCode =>
              simp only [traverse, hstep, hrest, ErrorOutcome.error.injEq] at h
              subst restCode
              rcases ih hrest with ⟨value, hmem, hstepValue⟩
              exact ⟨value, List.mem_cons_of_mem head hmem, hstepValue⟩
          | ok results => simp [traverse, hstep, hrest] at h

theorem traverse_ok_length {α β : Type} (step : α → ErrorOutcome β)
    (values : List α) (results : List β)
    (h : traverse step values = ok results) :
    results.length = values.length := by
  induction values generalizing results with
  | nil =>
      simp [traverse] at h
      subst results
      rfl
  | cons head rest ih =>
      cases hstep : step head with
      | error code => simp [traverse, hstep] at h
      | ok result =>
          cases hrest : traverse step rest with
          | error code => simp [traverse, hstep, hrest] at h
          | ok tailResults =>
              simp only [traverse, hstep, hrest, ErrorOutcome.ok.injEq] at h
              subst results
              simp [ih tailResults hrest]

#print axioms bind_ok
#print axioms bind_error
#print axioms bind_assoc
#print axioms map_ok
#print axioms map_error
#print axioms combine_ok_ok
#print axioms combine_error_left
#print axioms combine_ok_right
#print axioms traverse_nil
#print axioms traverse_cons_error
#print axioms traverse_error_origin
#print axioms traverse_ok_length

end ErrorOutcome

end PlacementProof
