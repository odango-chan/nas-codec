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

theorem findVariantBranch_some_of_mem_nodup
    (desc : VariantDesc) (tag : Nat) (branch : VariantBranch)
    (hnd : (desc.map (fun b => b.tag)).Nodup)
    (hmem : branch ∈ desc) (htag : branch.tag = tag) :
    findVariantBranch desc tag = some branch := by
  induction desc with
  | nil => simp at hmem
  | cons head rest ih =>
      simp only [List.map_cons, List.nodup_cons] at hnd
      rcases hnd with ⟨hnotmem, hndRest⟩
      by_cases hhead : head.tag = tag
      · have hmemCases : branch = head ∨ branch ∈ rest := List.mem_cons.mp hmem
        rcases hmemCases with hb | hb
        · simp [findVariantBranch, hhead, hb]
        · exfalso
          have hbranchTag : branch.tag ∈ rest.map (fun b => b.tag) :=
            List.mem_map.mpr ⟨branch, hb, rfl⟩
          rw [htag] at hbranchTag
          have hnot : tag ∉ rest.map (fun b => b.tag) := by
            simpa [hhead] using hnotmem
          exact hnot hbranchTag
      · have hmemCases : branch = head ∨ branch ∈ rest := List.mem_cons.mp hmem
        rcases hmemCases with hb | hb
        · subst hb
          exact False.elim (hhead htag)
        · simp only [findVariantBranch, if_neg hhead]
          exact ih hndRest hb

theorem findVariantBranch_some_of_mem_wellFormed
    (desc : VariantDesc) (tag : Nat) (branch : VariantBranch)
    (hwf : desc.WellFormed) (hmem : branch ∈ desc) (htag : branch.tag = tag) :
    findVariantBranch desc tag = some branch :=
  findVariantBranch_some_of_mem_nodup desc tag branch hwf.2.2 hmem htag

theorem decodeVariant_encodeVariant_of_wellFormed
    (desc : VariantDesc) (tag : Nat) (values : List (List Nat))
    (branch : VariantBranch) (hwf : desc.WellFormed)
    (hmem : branch ∈ desc) (htag : branch.tag = tag)
    (hlegal : LegalCoreValues branch.body values) :
    ∃ wire, encodeVariant desc (tag, values) = some wire ∧
      decodeVariant desc wire = some (tag, values) :=
  decodeVariant_encodeVariant desc tag values branch
    (findVariantBranch_some_of_mem_wellFormed desc tag branch hwf hmem htag)
    hlegal

theorem decodeVariant_eq_some_iff
    (desc : VariantDesc) (wire : List Nat) (value : Nat × List (List Nat)) :
    decodeVariant desc wire = some value ↔
      ∃ tag rest branch values,
        wire = tag :: rest ∧
        findVariantBranch desc tag = some branch ∧
        decodeCore branch.body rest = some values ∧
        value = (tag, values) := by
  constructor
  · intro h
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
                exact ⟨tag, rest, branch, values, rfl, hfind, hdecode, rfl⟩
  · rintro ⟨tag, rest, branch, values, rfl, hfind, hdecode, rfl⟩
    simp [decodeVariant, hfind, hdecode]

theorem decodeVariant_eq_none_iff
    (desc : VariantDesc) (wire : List Nat) :
    decodeVariant desc wire = none ↔
      match wire with
      | [] => True
      | tag :: rest =>
          findVariantBranch desc tag = none ∨
            ∃ branch, findVariantBranch desc tag = some branch ∧
              decodeCore branch.body rest = none := by
  cases wire with
  | nil => simp [decodeVariant]
  | cons tag rest =>
      simp only [decodeVariant]
      cases hfind : findVariantBranch desc tag with
      | none => simp
      | some branch =>
          cases hdecode : decodeCore branch.body rest with
          | none => simp [hdecode]
          | some values => simp [hdecode]

#print axioms decodeVariant_encodeVariant
#print axioms encodeVariant_decodeVariant
#print axioms findVariantBranch_some_of_mem_nodup
#print axioms findVariantBranch_some_of_mem_wellFormed
#print axioms decodeVariant_encodeVariant_of_wellFormed
#print axioms decodeVariant_eq_some_iff
#print axioms decodeVariant_eq_none_iff

end PlacementProof
