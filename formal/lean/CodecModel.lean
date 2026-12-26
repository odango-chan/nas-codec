import Lean

namespace CodecModel

/-
  v0.43 minimal Lean type model.
  This module intentionally defines contracts and obligation types only.
  It does not claim the codec semantics or runtime refinement are proved.
-/

inductive LengthUnit where
  | octets
  | bits
  | elements
  deriving DecidableEq, Repr

inductive LengthOrigin where
  | enclosingValueStart
  | fieldSelfStart
  | absoluteMessageStart
  deriving DecidableEq, Repr

inductive HeaderInclusion where
  | excludesAllHeaders
  | includesFieldHeader
  | includesContainerHeader
  | includesFieldAndContainerHeaders
  deriving DecidableEq, Repr

inductive BoundaryPolicy where
  | exact
  | allowTrailing
  | boundedPrefix
  deriving DecidableEq, Repr

inductive BitOrder where
  | msb0
  | lsb0
  deriving DecidableEq, Repr

inductive ByteOrder where
  | bigEndian
  | littleEndian
  | networkDefined
  deriving DecidableEq, Repr

inductive BitOwnership where
  | disjoint
  | sharedMasked
  | explicitOverlay
  deriving DecidableEq, Repr

inductive TerminationMode where
  | positiveConsumption
  | boundedCount
  | parentBoundary
  | wellFoundedMeasure
  deriving DecidableEq, Repr

inductive BranchPolicy where
  | disjoint
  | orderedPriority
  | observationallyEquivalent
  deriving DecidableEq, Repr

inductive PresenceSource where
  | explicitTag
  | conditionRule
  | externalContext
  | enclosingLayout
  deriving DecidableEq, Repr

inductive FactState where
  | known
  | explicitlyAbsent
  | notYetAvailable
  | externalInputMissing
  deriving DecidableEq, Repr

inductive Direction where
  | load
  | encode
  | decode
  deriving DecidableEq, Repr

inductive LengthExpr where
  | constant (value : Nat)
  | fieldValue (fieldId : Nat)
  | add (left right : LengthExpr)
  | multiply (left right : LengthExpr)
  deriving DecidableEq, Repr

inductive GuardExpr where
  | always
  | factEquals (factId value : Nat)
  | factPresent (factId : Nat)
  | not (inner : GuardExpr)
  | and (left right : GuardExpr)
  | or (left right : GuardExpr)
  deriving DecidableEq, Repr

structure FieldRef where
  id : Nat
  deriving DecidableEq, Repr

inductive CoreSyntax where
  | sequence (items : List CoreSyntax)
  | boundedContainer
      (unit : LengthUnit)
      (origin : LengthOrigin)
      (headers : HeaderInclusion)
      (length : LengthExpr)
      (boundary : BoundaryPolicy)
      (child : CoreSyntax)
  | bitfieldPlacement
      (field : FieldRef)
      (origin offset width : Nat)
      (bitOrder : BitOrder)
      (byteOrder : ByteOrder)
      (isSigned : Bool)
      (ownership : BitOwnership)
  | variantChoice
      (policy : BranchPolicy)
      (branches : List (GuardExpr × CoreSyntax))
  | optional
      (source : PresenceSource)
      (guard : GuardExpr)
      (child : CoreSyntax)
  | repetition
      (child : CoreSyntax)
      (count : Option LengthExpr)
      (termination : TerminationMode)
      (maxItems : Option Nat)
  | sharedBitmaskRegion
      (regionId : Nat)
      (fields : List (FieldRef × Nat × Nat))
      (ownership : BitOwnership)
  | absolutePlacement
      (field : FieldRef)
      (origin offset width : Nat)
      (ownership : BitOwnership)
  | opaquePreserve
      (length : LengthExpr)
      (boundary : BoundaryPolicy)
  | delegatedBoundary
      (interfaceId : Nat)
      (length : LengthExpr)
      (boundary : BoundaryPolicy)
  deriving Repr

structure Profile where
  profileId : Nat
  version : Nat
  dialectId : Nat
  coreSyntax : CoreSyntax
  deriving Repr

structure CodecContext where
  entries : List (Nat × FactState)
  deriving Repr

def factState (ctx : CodecContext) (id : Nat) : Option FactState :=
  (ctx.entries.find? (fun entry => entry.1 == id)).map Prod.snd

def RequiredFactsAvailable (required : List Nat) (ctx : CodecContext) : Prop :=
  ∀ id, id ∈ required → factState ctx id = some .known ∨
    factState ctx id = some .explicitlyAbsent

def InvocationAdmissible
    (required : List Nat) (ctx : CodecContext) (direction : Direction) : Prop :=
  RequiredFactsAvailable required ctx ∧
  (direction = .load ∨ direction = .encode ∨ direction = .decode)

structure BudgetVec where
  descriptorBytes : Nat
  inputOctets : Nat
  outputOctets : Nat
  nestingDepth : Nat
  repeatItems : Nat
  evalSteps : Nat
  allocBytes : Nat
  deriving DecidableEq, Repr

def budgetVecLE (cost budget : BudgetVec) : Prop :=
  cost.descriptorBytes ≤ budget.descriptorBytes ∧
  cost.inputOctets ≤ budget.inputOctets ∧
  cost.outputOctets ≤ budget.outputOctets ∧
  cost.nestingDepth ≤ budget.nestingDepth ∧
  cost.repeatItems ≤ budget.repeatItems ∧
  cost.evalSteps ≤ budget.evalSteps ∧
  cost.allocBytes ≤ budget.allocBytes

instance : LE BudgetVec := ⟨budgetVecLE⟩

structure ResourceBudgets where
  load : BudgetVec
  encode : BudgetVec
  decode : BudgetVec
  deriving Repr

abbrev Message := List (Nat × Nat)
abbrev Wire := List Nat

def WF (_profile : Profile) : Prop := True

def CapabilitySet (_profile : Profile) : Prop := True

def Acquirable (_profile : Profile) (_ctx : CodecContext) : Prop := True

def SelectionWellDefined (_profile : Profile) (_ctx : CodecContext) : Prop := True

def TerminationAdmissible (_profile : Profile) : Prop := True

def ContextSchemaWellTyped (_profile : Profile) (_ctx : CodecContext) : Prop := True

structure Supported (profile : Profile) (ctx : CodecContext) : Prop where
  wf : WF profile
  capability : CapabilitySet profile
  acquirable : Acquirable profile ctx
  selection : SelectionWellDefined profile ctx
  termination : TerminationAdmissible profile
  contextSchema : ContextSchemaWellTyped profile ctx

def ModelClosedProfile (_profile : Profile) : Prop := True

def RefinedProfile (_profile : Profile) : Prop := True

def D0_model (profile : Profile) : Prop := ModelClosedProfile profile

def D0_refined (profile : Profile) : Prop :=
  D0_model profile ∧ RefinedProfile profile

theorem refined_implies_model
    (profile : Profile) (h : D0_refined profile) : D0_model profile :=
  h.1

inductive AbstractError where
  | invalidDescriptor
  | unsupportedProfile
  | missingContext
  | invalidProtocolInput
  | resourceLimit
  | internalInvariantViolation
  deriving DecidableEq, Repr

inductive RejectStage where
  | loadSupport
  | invocationContext
  | protocolInput
  | resourceBudget
  | executionInvariant
  deriving DecidableEq, Repr

structure TraceEvent where
  phase : Direction
  step : Nat
  deriving DecidableEq, Repr

abbrev Trace := List TraceEvent

structure Decoded where
  message : Message
  consumedEnd : Nat
  retainedInfo : List Nat
  deriving Repr

inductive EncodeResult where
  | ok (bytes : Wire) (trace : Trace)
  | reject (error : AbstractError) (stage : RejectStage) (trace : Trace)
  deriving Repr

inductive DecodeResult where
  | ok (decoded : Decoded) (trace : Trace)
  | reject (error : AbstractError) (stage : RejectStage) (trace : Trace)
  deriving Repr

def EncSpec
    (_profile : Profile) (_ctx : CodecContext) (_message : Message) (_wire : Wire) : Prop :=
  True

def DecSpec
    (_profile : Profile) (_ctx : CodecContext) (_wire : Wire)
    (_message : Message) (_consumedEnd : Nat) (_retainedInfo : List Nat) : Prop :=
  True

def TraceSafe (_trace : Trace) : Prop := True

inductive ObligationStatus where
  | created
  | pending
  | discharged
  | cancelled
  | delegated
  deriving DecidableEq, Repr

inductive CancelEvidence where
  | unselectedBranch (branchId : Nat)
  | inapplicablePremise (factId : Nat)
  deriving DecidableEq, Repr

structure DischargeEvidence where
  evidenceId : Nat
  deriving DecidableEq, Repr

structure DelegationReceipt where
  recipientId : Nat
  boundaryStart : Nat
  boundaryLength : Nat
  receiptId : Nat
  deriving DecidableEq, Repr

inductive ObligationEvent where
  | create
  | pend
  | discharge (evidence : DischargeEvidence)
  | cancel (evidence : CancelEvidence)
  | delegate (receipt : DelegationReceipt)
  deriving Repr

def ValidObligationTransition : ObligationStatus → ObligationEvent → ObligationStatus → Prop
  | .created, .pend, .pending => True
  | .pending, .discharge _, .discharged => True
  | .pending, .cancel _, .cancelled => True
  | .pending, .delegate _, .delegated => True
  | _, _, _ => False

structure ObligationRecord where
  obligationId : Nat
  originRule : Nat
  branchId : Option Nat
  ownerId : Nat
  status : ObligationStatus
  deriving Repr

def UniqueObligationIds (records : List ObligationRecord) : Prop :=
  (records.map (fun record => record.obligationId)).Nodup

def NoPendingObligations (records : List ObligationRecord) : Prop :=
  ∀ record, record ∈ records → record.status ≠ .pending

def CommitGuard (records : List ObligationRecord) (outputWithinBoundary : Prop)
    (evidenceComplete : Prop) : Prop :=
  NoPendingObligations records ∧ outputWithinBoundary ∧ evidenceComplete

def M_proto (_profile : Profile) (_ctx : CodecContext) (_message : Message) : Prop := True
def M_cap (_profile : Profile) (_ctx : CodecContext) (_message : Message) : Prop := True
def W_proto (_profile : Profile) (_ctx : CodecContext) (_wire : Wire) : Prop := True
def W_cap (_profile : Profile) (_ctx : CodecContext) (_wire : Wire) : Prop := True

def CostEnc (_profile : Profile) (_ctx : CodecContext) (_message : Message) : BudgetVec :=
  ⟨0, 0, 0, 0, 0, 0, 0⟩

def CostDec (_profile : Profile) (_ctx : CodecContext) (_wire : Wire) : BudgetVec :=
  ⟨0, 0, 0, 0, 0, 0, 0⟩

def M_sup (profile : Profile) (ctx : CodecContext) (budget : BudgetVec) (message : Message) : Prop :=
  M_proto profile ctx message ∧ M_cap profile ctx message ∧ CostEnc profile ctx message ≤ budget

def W_sup (profile : Profile) (ctx : CodecContext) (budget : BudgetVec) (wire : Wire) : Prop :=
  W_proto profile ctx wire ∧ W_cap profile ctx wire ∧ CostDec profile ctx wire ≤ budget

def ModelEncode (_profile : Profile) (_ctx : CodecContext) (_budget : BudgetVec)
    (_message : Message) : EncodeResult :=
  .reject .unsupportedProfile .loadSupport []

def ModelDecode (_profile : Profile) (_ctx : CodecContext) (_budget : BudgetVec)
    (_wire : Wire) : DecodeResult :=
  .reject .unsupportedProfile .loadSupport []

structure ModelTheoremContract
    (profile : Profile) (ctx : CodecContext) (budgets : ResourceBudgets) : Prop where
  encodeSound :
    ∀ message bytes trace,
      ModelEncode profile ctx budgets.encode message = .ok bytes trace →
      EncSpec profile ctx message bytes ∧ TraceSafe trace
  encodeComplete :
    ∀ message,
      M_sup profile ctx budgets.encode message →
      ∃ bytes trace, ModelEncode profile ctx budgets.encode message = .ok bytes trace
  decodeSound :
    ∀ wire decoded trace,
      ModelDecode profile ctx budgets.decode wire = .ok decoded trace →
      DecSpec profile ctx wire decoded.message decoded.consumedEnd decoded.retainedInfo ∧
      TraceSafe trace
  decodeComplete :
    ∀ wire,
      W_sup profile ctx budgets.decode wire →
      ∃ decoded trace, ModelDecode profile ctx budgets.decode wire = .ok decoded trace

def RefineLoad (_profile : Profile) (_ctx : CodecContext) (_budget : BudgetVec) : Prop := True
def RefineEncode (_profile : Profile) (_ctx : CodecContext) (_budget : BudgetVec) : Prop := True
def RefineDecode (_profile : Profile) (_ctx : CodecContext) (_budget : BudgetVec) : Prop := True
def ErrorMappingSound (_profile : Profile) : Prop := True
def ResourceRejectSafe (_profile : Profile) : Prop := True
def NoOutOfBoundsOrPartialCommit (_profile : Profile) : Prop := True

structure ProgramTheoremContract
    (profile : Profile) (ctx : CodecContext) (budgets : ResourceBudgets) : Prop where
  loadRefinement : RefineLoad profile ctx budgets.load
  encodeRefinement : RefineEncode profile ctx budgets.encode
  decodeRefinement : RefineDecode profile ctx budgets.decode
  errorMappingSound : ErrorMappingSound profile
  resourceRejectSafe : ResourceRejectSafe profile
  noOutOfBoundsOrPartialCommit : NoOutOfBoundsOrPartialCommit profile

theorem budgetVec_refl (budget : BudgetVec) : budget ≤ budget := by
  exact ⟨Nat.le_refl _, Nat.le_refl _, Nat.le_refl _, Nat.le_refl _,
    Nat.le_refl _, Nat.le_refl _, Nat.le_refl _⟩

theorem budgetVec_trans
    (a b c : BudgetVec) (hab : a ≤ b) (hbc : b ≤ c) : a ≤ c := by
  exact ⟨Nat.le_trans hab.1 hbc.1, Nat.le_trans hab.2.1 hbc.2.1,
    Nat.le_trans hab.2.2.1 hbc.2.2.1, Nat.le_trans hab.2.2.2.1 hbc.2.2.2.1,
    Nat.le_trans hab.2.2.2.2.1 hbc.2.2.2.2.1,
    Nat.le_trans hab.2.2.2.2.2.1 hbc.2.2.2.2.2.1,
    Nat.le_trans hab.2.2.2.2.2.2 hbc.2.2.2.2.2.2⟩

end CodecModel
