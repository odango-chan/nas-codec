import TwoFieldRoundTripProof

namespace PlacementProof

/-- Abstract readiness outcome for one condition rule. -/
inductive PresenceReadiness where
  | ready
  | notReady
  | unknown
  deriving DecidableEq, Repr

/-- Classify one condition rule from the three-valued presence check. -/
def classifyPresence
    (relation : PresenceRelation) (expr : Option Bool) (present : Bool) :
    PresenceReadiness :=
  match checkPresence relation expr present with
  | some true => PresenceReadiness.ready
  | some false => PresenceReadiness.notReady
  | none => PresenceReadiness.unknown

theorem classify_presence_unknown_of_check_none
    (relation : PresenceRelation) (expr : Option Bool) (present : Bool)
    (h : checkPresence relation expr present = none) :
    classifyPresence relation expr present = PresenceReadiness.unknown := by
  simp [classifyPresence, h]

theorem classify_presence_ready_iff
    (relation : PresenceRelation) (expr : Option Bool) (present : Bool) :
    classifyPresence relation expr present = PresenceReadiness.ready ↔
      checkPresence relation expr present = some true := by
  unfold classifyPresence
  cases checkPresence relation expr present with
  | none => simp
  | some value => cases value <;> simp

theorem classify_presence_not_ready_iff
    (relation : PresenceRelation) (expr : Option Bool) (present : Bool) :
    classifyPresence relation expr present = PresenceReadiness.notReady ↔
      checkPresence relation expr present = some false := by
  unfold classifyPresence
  cases checkPresence relation expr present with
  | none => simp
  | some value => cases value <;> simp

theorem classify_presence_unknown_iff
    (relation : PresenceRelation) (expr : Option Bool) (present : Bool) :
    classifyPresence relation expr present = PresenceReadiness.unknown ↔
      checkPresence relation expr present = none := by
  unfold classifyPresence
  cases checkPresence relation expr present with
  | none => simp
  | some value => cases value <;> simp

theorem classify_presence_unknown_condition
    (relation : PresenceRelation) (present : Bool) :
    classifyPresence relation none present = PresenceReadiness.unknown := by
  simp [classifyPresence, checkPresence]

theorem classify_presence_biconditional_ready_iff
    (expr present : Bool) :
    classifyPresence PresenceRelation.biconditional (some expr) present =
        PresenceReadiness.ready ↔
      present = expr := by
  rw [classify_presence_ready_iff, check_presence_biconditional_iff]

#print axioms classify_presence_unknown_of_check_none
#print axioms classify_presence_ready_iff
#print axioms classify_presence_not_ready_iff
#print axioms classify_presence_unknown_iff
#print axioms classify_presence_unknown_condition
#print axioms classify_presence_biconditional_ready_iff

end PlacementProof
