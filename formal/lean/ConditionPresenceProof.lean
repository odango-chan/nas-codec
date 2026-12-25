import LengthWidthProof

namespace PlacementProof

/-- Abstract condition AST for F04 presence/branch semantics. This is a
three-valued model: `unknown` propagates fail-closed except when short-circuit
semantics already determines the result. -/
inductive ConditionExpr where
  | constant (value : Bool)
  | unknown
  | fieldPresent (present : Bool)
  | fieldEquals (value expected : Nat)
  | neg (expr : ConditionExpr)
  | conj (left right : ConditionExpr)
  | disj (left right : ConditionExpr)

def evalCondition : ConditionExpr → Option Bool
  | ConditionExpr.constant value => some value
  | ConditionExpr.unknown => none
  | ConditionExpr.fieldPresent present => some present
  | ConditionExpr.fieldEquals value expected => some (value == expected)
  | ConditionExpr.neg expr => (evalCondition expr).map not
  | ConditionExpr.conj left right =>
      match evalCondition left with
      | some false => some false
      | some true => evalCondition right
      | none =>
          match evalCondition right with
          | some false => some false
          | _ => none
  | ConditionExpr.disj left right =>
      match evalCondition left with
      | some true => some true
      | some false => evalCondition right
      | none =>
          match evalCondition right with
          | some true => some true
          | _ => none

theorem eval_condition_unknown :
    evalCondition ConditionExpr.unknown = none := rfl

theorem eval_condition_deterministic
    (expr : ConditionExpr) (left right : Bool)
    (hleft : evalCondition expr = some left)
    (hright : evalCondition expr = some right) :
    left = right := by
  rw [hleft] at hright
  exact Option.some.inj hright

theorem eval_condition_neg_unknown :
    evalCondition (ConditionExpr.neg ConditionExpr.unknown) = none := by
  simp [evalCondition]

theorem eval_condition_conj_false_unknown :
    evalCondition
        (ConditionExpr.conj (ConditionExpr.constant false) ConditionExpr.unknown) =
      some false := by
  simp [evalCondition]

theorem eval_condition_conj_true_unknown :
    evalCondition
        (ConditionExpr.conj (ConditionExpr.constant true) ConditionExpr.unknown) =
      none := by
  simp [evalCondition]

theorem eval_condition_conj_unknown_true :
    evalCondition
        (ConditionExpr.conj ConditionExpr.unknown (ConditionExpr.constant true)) =
      none := by
  simp [evalCondition]

theorem eval_condition_conj_unknown_false :
    evalCondition
        (ConditionExpr.conj ConditionExpr.unknown (ConditionExpr.constant false)) =
      some false := by
  simp [evalCondition]

theorem eval_condition_disj_true_unknown :
    evalCondition
        (ConditionExpr.disj (ConditionExpr.constant true) ConditionExpr.unknown) =
      some true := by
  simp [evalCondition]

theorem eval_condition_disj_false_unknown :
    evalCondition
        (ConditionExpr.disj (ConditionExpr.constant false) ConditionExpr.unknown) =
      none := by
  simp [evalCondition]

theorem eval_condition_disj_unknown_true :
    evalCondition
        (ConditionExpr.disj ConditionExpr.unknown (ConditionExpr.constant true)) =
      some true := by
  simp [evalCondition]

theorem eval_condition_disj_unknown_false :
    evalCondition
        (ConditionExpr.disj ConditionExpr.unknown (ConditionExpr.constant false)) =
      none := by
  simp [evalCondition]

inductive PresenceRelation where
  | biconditional
  | necessaryOnly
  | sufficientOnly

def relationHolds
    (relation : PresenceRelation) (expr : Bool) (present : Bool) : Bool :=
  match relation with
  | PresenceRelation.biconditional => present == expr
  | PresenceRelation.necessaryOnly => (!present) || expr
  | PresenceRelation.sufficientOnly => (!expr) || present

/-- Presence checking fails closed when the condition expression is unknown. -/
def checkPresence
    (relation : PresenceRelation) (expr : Option Bool) (present : Bool) : Option Bool :=
  expr.map (fun value => relationHolds relation value present)

theorem check_presence_unknown
    (relation : PresenceRelation) (present : Bool) :
    checkPresence relation none present = none := rfl

theorem check_presence_biconditional_iff
    (expr present : Bool) :
    checkPresence PresenceRelation.biconditional (some expr) present = some true ↔
      present = expr := by
  cases expr <;> cases present <;> simp [checkPresence, relationHolds]

theorem check_presence_necessary_only_absent
    (expr : Bool) :
    checkPresence PresenceRelation.necessaryOnly (some expr) false = some true := by
  cases expr <;> simp [checkPresence, relationHolds]

theorem check_presence_necessary_only_present_iff
    (expr : Bool) :
    checkPresence PresenceRelation.necessaryOnly (some expr) true = some true ↔
      expr = true := by
  cases expr <;> simp [checkPresence, relationHolds]

theorem check_presence_sufficient_only_true_iff
    (present : Bool) :
    checkPresence PresenceRelation.sufficientOnly (some true) present = some true ↔
      present = true := by
  cases present <;> simp [checkPresence, relationHolds]

theorem check_presence_sufficient_only_false_optional
    (present : Bool) :
    checkPresence PresenceRelation.sufficientOnly (some false) present = some true := by
  cases present <;> simp [checkPresence, relationHolds]

#print axioms eval_condition_unknown
#print axioms eval_condition_deterministic
#print axioms eval_condition_neg_unknown
#print axioms eval_condition_conj_false_unknown
#print axioms eval_condition_conj_true_unknown
#print axioms eval_condition_conj_unknown_true
#print axioms eval_condition_conj_unknown_false
#print axioms eval_condition_disj_true_unknown
#print axioms eval_condition_disj_false_unknown
#print axioms eval_condition_disj_unknown_true
#print axioms eval_condition_disj_unknown_false
#print axioms check_presence_unknown
#print axioms check_presence_biconditional_iff
#print axioms check_presence_necessary_only_absent
#print axioms check_presence_necessary_only_present_iff
#print axioms check_presence_sufficient_only_true_iff
#print axioms check_presence_sufficient_only_false_optional

end PlacementProof
