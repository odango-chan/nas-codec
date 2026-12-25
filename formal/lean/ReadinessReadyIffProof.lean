import ReadinessAggregationProof

namespace PlacementProof

/-- Rule-list aggregation is ready exactly when every member rule is ready. -/
theorem classify_rules_ready_iff
    (rules : List PresenceRule) :
    classifyRules rules = PresenceReadiness.ready ↔
      ∀ rule, rule ∈ rules → ruleReadiness rule = PresenceReadiness.ready := by
  induction rules with
  | nil => simp [classifyRules]
  | cons head rest ih =>
      constructor
      · intro h
        have hheadReady : ruleReadiness head = PresenceReadiness.ready := by
          cases hhead : ruleReadiness head with
          | notReady => simp [classifyRules, hhead] at h
          | unknown =>
              cases hrest : classifyRules rest with
              | notReady => simp [classifyRules, hhead, hrest] at h
              | unknown => simp [classifyRules, hhead, hrest] at h
              | ready => simp [classifyRules, hhead, hrest] at h
          | ready => rfl
        intro rule hmem
        rcases List.mem_cons.mp hmem with rfl | hrestMem
        · exact hheadReady
        · have hrestReady : classifyRules rest = PresenceReadiness.ready := by
            simpa [classifyRules, hheadReady] using h
          exact ih.mp hrestReady rule hrestMem
      · intro hall
        have hhead : ruleReadiness head = PresenceReadiness.ready :=
          hall head (by simp)
        have hrest : ∀ rule, rule ∈ rest → ruleReadiness rule = PresenceReadiness.ready := by
          intro rule hmem
          exact hall rule (List.mem_cons_of_mem head hmem)
        simp [classifyRules, hhead, ih.mpr hrest]

#print axioms classify_rules_ready_iff

end PlacementProof
