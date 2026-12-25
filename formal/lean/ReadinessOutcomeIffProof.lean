import ReadinessReadyIffProof

namespace PlacementProof

/-- Aggregation is notReady exactly when some member rule is notReady. -/
theorem classify_rules_not_ready_iff (rules : List PresenceRule) :
    classifyRules rules = PresenceReadiness.notReady ↔
      ∃ rule, rule ∈ rules ∧ ruleReadiness rule = PresenceReadiness.notReady := by
  constructor
  · exact classify_rules_not_ready_origin rules
  · intro h
    rcases h with ⟨rule, hmem, hstatus⟩
    exact classify_rules_not_ready_of_mem rules rule hmem hstatus

/-- Aggregation is unknown exactly when no member is notReady and some member
is unknown. -/
theorem classify_rules_unknown_iff (rules : List PresenceRule) :
    classifyRules rules = PresenceReadiness.unknown ↔
      (∀ rule, rule ∈ rules → ruleReadiness rule ≠ PresenceReadiness.notReady) ∧
        ∃ rule, rule ∈ rules ∧ ruleReadiness rule = PresenceReadiness.unknown := by
  constructor
  · intro h
    have hnonot : ∀ rule, rule ∈ rules →
        ruleReadiness rule ≠ PresenceReadiness.notReady := by
      intro rule hmem hstatus
      have hnot := classify_rules_not_ready_of_mem rules rule hmem hstatus
      rw [h] at hnot
      simp at hnot
    refine ⟨hnonot, ?_⟩
    by_cases hex : ∃ rule, rule ∈ rules ∧ ruleReadiness rule = PresenceReadiness.unknown
    · exact hex
    · exfalso
      have hall : ∀ rule, rule ∈ rules → ruleReadiness rule = PresenceReadiness.ready := by
        intro rule hmem
        have hnr := hnonot rule hmem
        cases hstatus : ruleReadiness rule with
        | notReady => exact False.elim (hnr hstatus)
        | unknown => exact False.elim (hex ⟨rule, hmem, hstatus⟩)
        | ready => rfl
      have hready := (classify_rules_ready_iff rules).mpr hall
      rw [h] at hready
      simp at hready
  · intro h
    exact classify_rules_unknown_of_no_not_ready rules h.1 h.2

#print axioms classify_rules_not_ready_iff
#print axioms classify_rules_unknown_iff

end PlacementProof
