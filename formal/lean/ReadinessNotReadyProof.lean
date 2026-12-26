import ReadinessRelationProof

namespace PlacementProof

/-- A present `necessary-only` field is not ready exactly when the predicate is
false. -/
theorem classify_presence_necessary_only_present_not_ready_iff
    (expr : Bool) :
    classifyPresence PresenceRelation.necessaryOnly (some expr) true =
        PresenceReadiness.notReady ↔
      expr = false := by
  rw [classify_presence_not_ready_iff]
  cases expr <;> simp [checkPresence, relationHolds]

/-- A `sufficient-only` field with a true predicate is not ready exactly when it
is absent. -/
theorem classify_presence_sufficient_only_true_not_ready_iff
    (present : Bool) :
    classifyPresence PresenceRelation.sufficientOnly (some true) present =
        PresenceReadiness.notReady ↔
      present = false := by
  rw [classify_presence_not_ready_iff]
  cases present <;> simp [checkPresence, relationHolds]

/-- A `biconditional` field is not ready exactly when presence and predicate
disagree. -/
theorem classify_presence_biconditional_not_ready_iff
    (expr present : Bool) :
    classifyPresence PresenceRelation.biconditional (some expr) present =
        PresenceReadiness.notReady ↔
      present ≠ expr := by
  rw [classify_presence_not_ready_iff]
  cases expr <;> cases present <;> simp [checkPresence, relationHolds]

#print axioms classify_presence_necessary_only_present_not_ready_iff
#print axioms classify_presence_sufficient_only_true_not_ready_iff
#print axioms classify_presence_biconditional_not_ready_iff

end PlacementProof
