import OptionalFieldProof

namespace PlacementProof

/-- One condition rule with its presence relation, evaluated expression and
actual presence. -/
structure PresenceRule where
  relation : PresenceRelation
  expr : Option Bool
  present : Bool

def ruleReadiness (rule : PresenceRule) : PresenceReadiness :=
  classifyPresence rule.relation rule.expr rule.present

/-- Aggregate rule readiness with precedence notReady > unknown > ready. -/
def classifyRules : List PresenceRule → PresenceReadiness
  | [] => PresenceReadiness.ready
  | rule :: rest =>
      match ruleReadiness rule with
      | PresenceReadiness.notReady => PresenceReadiness.notReady
      | PresenceReadiness.unknown =>
          match classifyRules rest with
          | PresenceReadiness.notReady => PresenceReadiness.notReady
          | _ => PresenceReadiness.unknown
      | PresenceReadiness.ready => classifyRules rest

theorem classify_rules_nil :
    classifyRules [] = PresenceReadiness.ready := rfl

theorem classify_rules_not_ready_of_mem
    (rules : List PresenceRule) (rule : PresenceRule)
    (hmem : rule ∈ rules)
    (hstatus : ruleReadiness rule = PresenceReadiness.notReady) :
    classifyRules rules = PresenceReadiness.notReady := by
  induction rules with
  | nil => simp at hmem
  | cons head rest ih =>
      rcases List.mem_cons.mp hmem with rfl | hrest
      · simp [classifyRules, hstatus]
      · have hih : classifyRules rest = PresenceReadiness.notReady := ih hrest
        simp only [classifyRules]
        cases hhead : ruleReadiness head with
        | notReady => simp
        | unknown => simp [hih]
        | ready => simpa [hhead] using hih

theorem classify_rules_not_ready_origin
    (rules : List PresenceRule)
    (h : classifyRules rules = PresenceReadiness.notReady) :
    ∃ rule, rule ∈ rules ∧ ruleReadiness rule = PresenceReadiness.notReady := by
  induction rules with
  | nil => simp [classifyRules] at h
  | cons head rest ih =>
      simp only [classifyRules] at h
      cases hhead : ruleReadiness head with
      | notReady => exact ⟨head, by simp, hhead⟩
      | unknown =>
          cases hrest : classifyRules rest with
          | notReady =>
              rcases ih hrest with ⟨rule, hmem, hstatus⟩
              exact ⟨rule, List.mem_cons_of_mem head hmem, hstatus⟩
          | unknown => simp [hhead, hrest] at h
          | ready => simp [hhead, hrest] at h
      | ready =>
          simp [hhead] at h
          rcases ih h with ⟨rule, hmem, hstatus⟩
          exact ⟨rule, List.mem_cons_of_mem head hmem, hstatus⟩

theorem classify_rules_unknown_of_no_not_ready
    (rules : List PresenceRule)
    (hnonot : ∀ rule, rule ∈ rules → ruleReadiness rule ≠ PresenceReadiness.notReady)
    (hunknown : ∃ rule, rule ∈ rules ∧ ruleReadiness rule = PresenceReadiness.unknown) :
    classifyRules rules = PresenceReadiness.unknown := by
  induction rules with
  | nil => rcases hunknown with ⟨rule, hmem, _⟩; simp at hmem
  | cons head rest ih =>
      have hheadNot : ruleReadiness head ≠ PresenceReadiness.notReady :=
        hnonot head (by simp)
      have hheadCase : ruleReadiness head = PresenceReadiness.unknown ∨
          ruleReadiness head = PresenceReadiness.ready := by
        cases h : ruleReadiness head <;> simp_all
      rcases hheadCase with hheadUnknown | hheadReady
      · simp only [classifyRules, hheadUnknown]
        cases hrestStatus : classifyRules rest with
        | notReady =>
            rcases classify_rules_not_ready_origin rest hrestStatus with
              ⟨rule, hmem, hstatus⟩
            exact False.elim (hnonot rule (List.mem_cons_of_mem head hmem) hstatus)
        | unknown => simp
        | ready => simp
      · simp only [classifyRules, hheadReady]
        apply ih
        · intro rule hmem
          exact hnonot rule (List.mem_cons_of_mem head hmem)
        · rcases hunknown with ⟨rule, hmem, hstatus⟩
          rcases List.mem_cons.mp hmem with rfl | hrestMem
          · simp [hheadReady] at hstatus
          · exact ⟨rule, hrestMem, hstatus⟩

#print axioms classify_rules_nil
#print axioms classify_rules_not_ready_of_mem
#print axioms classify_rules_not_ready_origin
#print axioms classify_rules_unknown_of_no_not_ready

end PlacementProof
