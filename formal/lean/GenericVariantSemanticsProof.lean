import GenericCoreSemanticsProof

namespace PlacementProof

/-- A simple generic tagged variant: the first wire octet is the tag and the
remaining wire is decoded by the selected core body descriptor. -/
structure VariantBranch where
  tag : Nat
  body : CoreDesc
  deriving DecidableEq, Repr

abbrev VariantDesc := List VariantBranch

def VariantDesc.WellFormed (desc : VariantDesc) : Prop :=
  (∀ branch ∈ desc, branch.tag < 256) ∧
  (∀ branch ∈ desc, branch.body.WellFormed) ∧
  (desc.map (fun branch => branch.tag)).Nodup

def findVariantBranch : VariantDesc → Nat → Option VariantBranch
  | [], _ => none
  | branch :: rest, tag =>
      if branch.tag = tag then some branch else findVariantBranch rest tag

def decodeVariant (desc : VariantDesc) (wire : List Nat) :
    Option (Nat × List (List Nat)) :=
  match wire with
  | [] => none
  | tag :: rest =>
      match findVariantBranch desc tag with
      | none => none
      | some branch =>
          match decodeCore branch.body rest with
          | none => none
          | some values => some (tag, values)

def encodeVariant (desc : VariantDesc) (value : Nat × List (List Nat)) :
    Option (List Nat) :=
  match value with
  | (tag, values) =>
      match findVariantBranch desc tag with
      | none => none
      | some branch =>
          match encodeCore branch.body values with
          | none => none
          | some body => some (tag :: body)

theorem decodeVariant_encodeVariant
    (desc : VariantDesc) (tag : Nat) (values : List (List Nat))
    (branch : VariantBranch)
    (hfind : findVariantBranch desc tag = some branch)
    (hlegal : LegalCoreValues branch.body values) :
    ∃ wire, encodeVariant desc (tag, values) = some wire ∧
      decodeVariant desc wire = some (tag, values) := by
  rcases decodeCore_encodeCore branch.body values hlegal with
    ⟨bodyWire, hencode, hdecode⟩
  refine ⟨tag :: bodyWire, ?_, ?_⟩
  · simp [encodeVariant, hfind, hencode]
  · simp [decodeVariant, hfind, hdecode]

theorem encodeVariant_decodeVariant
    (desc : VariantDesc) (wire : List Nat) (value : Nat × List (List Nat))
    (h : decodeVariant desc wire = some value) :
    encodeVariant desc value = some wire := by
  cases wire with
  | nil => simp [decodeVariant] at h
  | cons tag rest =>
      simp only [decodeVariant] at h
      cases hfind : findVariantBranch desc tag with
      | none => simp [hfind] at h
      | some branch =>
          simp only [hfind] at h
          cases hdecode : decodeCore branch.body rest with
          | none => simp [hdecode] at h
          | some values =>
              simp only [hdecode] at h
              simp only [Option.some.injEq] at h
              subst value
              have hencode := encodeCore_decodeCore branch.body rest values hdecode
              simp [encodeVariant, hfind, hencode]

#print axioms decodeVariant_encodeVariant
#print axioms encodeVariant_decodeVariant

end PlacementProof
