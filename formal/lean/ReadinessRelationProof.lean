import ReadinessClassificationProof

namespace PlacementProof

/-- A `necessary-only` field may be absent regardless of the predicate. -/
theorem classify_presence_necessary_only_absent
    (expr : Bool) :
    classifyPresence PresenceRelation.necessaryOnly (some expr) false =
      PresenceReadiness.ready := by
  rw [classify_presence_ready_iff, check_presence_necessary_only_absent]

/-- A present `necessary-only` field is ready exactly when the predicate is
true. -/
theorem classify_presence_necessary_only_present_ready_iff
    (expr : Bool) :
    classifyPresence PresenceRelation.necessaryOnly (some expr) true =
        PresenceReadiness.ready ↔
      expr = true := by
  rw [classify_presence_ready_iff, check_presence_necessary_only_present_iff]

/-- A `sufficient-only` field with a true predicate is ready exactly when it is
present. -/
theorem classify_presence_sufficient_only_true_ready_iff
    (present : Bool) :
    classifyPresence PresenceRelation.sufficientOnly (some true) present =
        PresenceReadiness.ready ↔
      present = true := by
  rw [classify_presence_ready_iff, check_presence_sufficient_only_true_iff]

/-- A `sufficient-only` field with a false predicate is ready whether it is
present or absent. -/
theorem classify_presence_sufficient_only_false_optional
    (present : Bool) :
    classifyPresence PresenceRelation.sufficientOnly (some false) present =
      PresenceReadiness.ready := by
  rw [classify_presence_ready_iff, check_presence_sufficient_only_false_optional]

#print axioms classify_presence_necessary_only_absent
#print axioms classify_presence_necessary_only_present_ready_iff
#print axioms classify_presence_sufficient_only_true_ready_iff
#print axioms classify_presence_sufficient_only_false_optional

end PlacementProof
