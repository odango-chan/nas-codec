import ConditionPresenceProof

namespace PlacementProof

structure Binding where
  name : Nat
  value : Nat

abbrev Scope := List Binding
abbrev ScopeStack := List Scope

/-- Result of resolving a name: absent, a unique value, or an ambiguous
same-scope duplicate. -/
inductive Resolution where
  | missing
  | found (value : Nat)
  | ambiguous

/-- Bindings in one lexical scope whose name matches the lookup key. -/
def scopeMatches (name : Nat) (scope : Scope) : List Binding :=
  scope.filter (fun binding => binding.name == name)

/-- Resolve a name within a single lexical scope. Zero matches are missing,
one match is found, and two or more matches are ambiguous. -/
def lookupInScope (name : Nat) (scope : Scope) : Resolution :=
  match scopeMatches name scope with
  | [] => Resolution.missing
  | [binding] => Resolution.found binding.value
  | _ => Resolution.ambiguous

/-- Walk the active scope stack from the innermost lexical scope outward. The
first scope that declares the name decides; a same-scope ambiguity is never
resolved by looking further outward. -/
def resolveNearest (name : Nat) : ScopeStack → Resolution
  | [] => Resolution.missing
  | scope :: outer =>
      match lookupInScope name scope with
      | Resolution.missing => resolveNearest name outer
      | Resolution.found value => Resolution.found value
      | Resolution.ambiguous => Resolution.ambiguous

theorem lookup_scope_missing
    (name : Nat) (scope : Scope)
    (h : scopeMatches name scope = []) :
    lookupInScope name scope = Resolution.missing := by
  simp [lookupInScope, h]

theorem lookup_scope_unique
    (name : Nat) (scope : Scope) (binding : Binding)
    (h : scopeMatches name scope = [binding]) :
    lookupInScope name scope = Resolution.found binding.value := by
  simp [lookupInScope, h]

theorem lookup_scope_ambiguous
    (name : Nat) (scope : Scope)
    (first second : Binding) (rest : List Binding)
    (h : scopeMatches name scope = first :: second :: rest) :
    lookupInScope name scope = Resolution.ambiguous := by
  simp [lookupInScope, h]

theorem resolve_nearest_empty (name : Nat) :
    resolveNearest name [] = Resolution.missing := rfl

theorem resolve_nearest_first_found
    (name : Nat) (inner : Scope) (outer : ScopeStack) (value : Nat)
    (h : lookupInScope name inner = Resolution.found value) :
    resolveNearest name (inner :: outer) = Resolution.found value := by
  simp [resolveNearest, h]

theorem resolve_nearest_first_ambiguous
    (name : Nat) (inner : Scope) (outer : ScopeStack)
    (h : lookupInScope name inner = Resolution.ambiguous) :
    resolveNearest name (inner :: outer) = Resolution.ambiguous := by
  simp [resolveNearest, h]

theorem resolve_nearest_first_missing
    (name : Nat) (inner : Scope) (outer : ScopeStack)
    (h : lookupInScope name inner = Resolution.missing) :
    resolveNearest name (inner :: outer) = resolveNearest name outer := by
  simp [resolveNearest, h]

/-- An inner unique declaration shadows any outer declaration of the same
name. -/
theorem resolve_nearest_shadows_outer
    (name : Nat) (inner : Scope) (outer : ScopeStack) (value : Nat)
    (h : lookupInScope name inner = Resolution.found value) :
    resolveNearest name (inner :: outer) = Resolution.found value :=
  resolve_nearest_first_found name inner outer value h

/-- A missing inner declaration falls through to the outer stack. -/
theorem resolve_nearest_outer_fallback
    (name : Nat) (inner : Scope) (outer : ScopeStack) (value : Nat)
    (hmissing : lookupInScope name inner = Resolution.missing)
    (houter : resolveNearest name outer = Resolution.found value) :
    resolveNearest name (inner :: outer) = Resolution.found value := by
  rw [resolve_nearest_first_missing name inner outer hmissing]
  exact houter

/-- An inner same-scope ambiguity blocks resolution even when an outer scope
contains a unique declaration. -/
theorem resolve_nearest_ambiguous_blocks_outer
    (name : Nat) (inner : Scope) (outer : ScopeStack) (value : Nat)
    (hambiguous : lookupInScope name inner = Resolution.ambiguous)
    (_houter : resolveNearest name outer = Resolution.found value) :
    resolveNearest name (inner :: outer) = Resolution.ambiguous := by
  rw [resolve_nearest_first_ambiguous name inner outer hambiguous]

theorem resolve_nearest_missing_of_all_missing
    (name : Nat) (stack : ScopeStack)
    (h : ∀ scope, scope ∈ stack → lookupInScope name scope = Resolution.missing) :
    resolveNearest name stack = Resolution.missing := by
  induction stack with
  | nil => rfl
  | cons scope outer ih =>
      have hscope : lookupInScope name scope = Resolution.missing :=
        h scope (by simp)
      have houter : ∀ s, s ∈ outer → lookupInScope name s = Resolution.missing := by
        intro s hs
        exact h s (by simp [hs])
      rw [resolve_nearest_first_missing name scope outer hscope]
      exact ih houter

#print axioms lookup_scope_missing
#print axioms lookup_scope_unique
#print axioms lookup_scope_ambiguous
#print axioms resolve_nearest_empty
#print axioms resolve_nearest_first_found
#print axioms resolve_nearest_first_ambiguous
#print axioms resolve_nearest_first_missing
#print axioms resolve_nearest_shadows_outer
#print axioms resolve_nearest_outer_fallback
#print axioms resolve_nearest_ambiguous_blocks_outer
#print axioms resolve_nearest_missing_of_all_missing

end PlacementProof
