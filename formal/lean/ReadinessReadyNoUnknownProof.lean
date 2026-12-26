import ReadinessOutcomeIffProof

namespace PlacementProof

/-- Aggregation is ready exactly when no member rule is notReady or unknown. -/
theorem classify_rules_ready_iff_no_not_ready_no_unknown
    (rules : List PresenceRule) :
    classifyRules rules = PresenceReadiness.ready ↔
      (∀ rule, rule ∈ rules → ruleReadiness rule ≠ PresenceReadiness.notReady) ∧
        (∀ rule, rule ∈ rules → ruleReadiness rule ≠ PresenceReadiness.unknown) := by
  rw [classify_rules_ready_iff]
  constructor
  · intro hall
    constructor
    · intro rule hmem hstatus
      have h := hall rule hmem
      rw [hstatus] at h
      simp at h
    · intro rule hmem hstatus
      have h := hall rule hmem
      rw [hstatus] at h
      simp at h
  · intro h rule hmem
    have hnr := h.1 rule hmem
    have hnu := h.2 rule hmem
    cases hstatus : ruleReadiness rule with
    | notReady => exact False.elim (hnr hstatus)
    | unknown => exact False.elim (hnu hstatus)
    | ready => rfl

#print axioms classify_rules_ready_iff_no_not_ready_no_unknown

end PlacementProof
