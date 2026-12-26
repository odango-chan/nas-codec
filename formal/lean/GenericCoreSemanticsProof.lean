import CiotContainerSemanticsProof

namespace PlacementProof

/-- Minimal independent descriptor language: a sequential list of fixed-width
fields and one- or two-octet-length-prefixed byte fields, with an optional
minimum length for one- or two-octet byte fields. This is a first generic core, not the
full Schema language. -/
inductive CoreStep where
  | fixed (width : Nat)
  | bytes1
  | bytes2
  | bytes1Min (minLen : Nat)
  | bytes2Min (minLen : Nat)
  deriving DecidableEq, Repr

abbrev CoreDesc := List CoreStep

def CoreStep.accepts : CoreStep → List Nat → Prop
  | .fixed width, value => value.length = width
  | .bytes1, value => value.length < 256
  | .bytes2, value => value.length < 65536
  | .bytes1Min minLen, value => minLen ≤ value.length ∧ value.length < 256
  | .bytes2Min minLen, value => minLen ≤ value.length ∧ value.length < 65536

def CoreDesc.WellFormed : CoreDesc → Prop
  | [] => True
  | step :: rest =>
      (match step with
       | .fixed width => 0 < width
       | .bytes1 => True
       | .bytes2 => True
       | .bytes1Min minLen => minLen < 256
       | .bytes2Min minLen => minLen < 65536) ∧ WellFormed rest

/-- Independent step decoder. It returns the decoded field value and the
remaining octets. -/
def decodeCoreStep : CoreStep → List Nat → Option (List Nat × List Nat)
  | .fixed width, data =>
      if data.length < width then none
      else some (data.take width, data.drop width)
  | .bytes1, [] => none
  | .bytes1, len :: rest =>
      if len < 256 ∧ len ≤ rest.length then
        some (rest.take len, rest.drop len)
      else none
  | .bytes2, hi :: lo :: rest =>
      let len := hi * 256 + lo
      if hi < 256 ∧ lo < 256 ∧ len ≤ rest.length then
        some (rest.take len, rest.drop len)
      else none
  | .bytes2, _ => none
  | .bytes1Min _, [] => none
  | .bytes1Min minLen, len :: rest =>
      if minLen ≤ len ∧ len < 256 ∧ len ≤ rest.length then
        some (rest.take len, rest.drop len)
      else none
  | .bytes2Min minLen, hi :: lo :: rest =>
      let len := hi * 256 + lo
      if minLen ≤ len ∧ hi < 256 ∧ lo < 256 ∧ len ≤ rest.length then
        some (rest.take len, rest.drop len)
      else none
  | .bytes2Min _, _ => none

/-- Independent sequential decoder: decode every step, returning the list of
field values and any remaining octets. -/
def decodeCoreSteps : CoreDesc → List Nat → Option (List (List Nat) × List Nat)
  | [], data => some ([], data)
  | step :: rest, data =>
      match decodeCoreStep step data with
      | none => none
      | some (value, tail) =>
          match decodeCoreSteps rest tail with
          | none => none
          | some (values, tail2) => some (value :: values, tail2)

/-- Independent total decoder: all steps must consume exactly the input. -/
def decodeCore (desc : CoreDesc) (data : List Nat) : Option (List (List Nat)) :=
  match decodeCoreSteps desc data with
  | some (values, []) => some values
  | _ => none

def encodeCoreStep : CoreStep → List Nat → Option (List Nat)
  | .fixed width, value =>
      if value.length = width then some value else none
  | .bytes1, value =>
      if value.length < 256 then some (value.length :: value) else none
  | .bytes2, value =>
      if value.length < 65536 then
        some (value.length / 256 :: value.length % 256 :: value)
      else none
  | .bytes1Min minLen, value =>
      if minLen ≤ value.length ∧ value.length < 256 then
        some (value.length :: value)
      else none
  | .bytes2Min minLen, value =>
      if minLen ≤ value.length ∧ value.length < 65536 then
        some (value.length / 256 :: value.length % 256 :: value)
      else none

def encodeCore : CoreDesc → List (List Nat) → Option (List Nat)
  | [], values => if values = [] then some [] else none
  | step :: rest, values =>
      match values with
      | [] => none
      | value :: valuesTail =>
          match encodeCoreStep step value with
          | none => none
          | some pre =>
              match encodeCore rest valuesTail with
              | none => none
              | some suffix => some (pre ++ suffix)

def LegalCoreValues : CoreDesc → List (List Nat) → Prop
  | [], values => values = []
  | step :: rest, values =>
      match values with
      | [] => False
      | value :: valuesTail =>
          step.accepts value ∧ LegalCoreValues rest valuesTail

theorem decodeCore_some_iff
    (desc : CoreDesc) (wire : List Nat) (values : List (List Nat)) :
    decodeCore desc wire = some values ↔
      decodeCoreSteps desc wire = some (values, []) := by
  cases h : decodeCoreSteps desc wire with
  | none => simp [decodeCore, h]
  | some pair =>
      rcases pair with ⟨vals, rest⟩
      cases rest with
      | nil => simp [decodeCore, h]
      | cons _ _ => simp [decodeCore, h]

theorem decodeCoreStep_encodeCoreStep
    (step : CoreStep) (value : List Nat) (h : step.accepts value)
    (tail : List Nat) :
    ∃ pre, encodeCoreStep step value = some pre ∧
      decodeCoreStep step (pre ++ tail) = some (value, tail) := by
  cases step with
  | fixed width =>
      simp only [CoreStep.accepts] at h
      subst h
      refine ⟨value, ?_, ?_⟩
      · simp [encodeCoreStep]
      · simp [decodeCoreStep]
  | bytes1 =>
      simp only [CoreStep.accepts] at h
      refine ⟨value.length :: value, ?_, ?_⟩
      · simp [encodeCoreStep, h]
      · simp [decodeCoreStep, h]
  | bytes2 =>
      simp only [CoreStep.accepts] at h
      refine ⟨value.length / 256 :: value.length % 256 :: value, ?_, ?_⟩
      · simp [encodeCoreStep, h]
      · simp only [decodeCoreStep]
        have hhi : value.length / 256 < 256 := by
          have hlt : value.length < 256 * 256 := by simpa using h
          exact (Nat.div_lt_iff_lt_mul (by decide : 0 < 256)).mpr hlt
        have hlo : value.length % 256 < 256 := Nat.mod_lt _ (by decide : 0 < 256)
        have hsum : value.length / 256 * 256 + value.length % 256 = value.length := by
          simpa [Nat.mul_comm] using Nat.div_add_mod value.length 256
        have hlen : value.length / 256 * 256 + value.length % 256 ≤
            (value ++ tail).length := by
          rw [hsum]
          simp
        simp [hhi, hlo, hsum]
  | bytes1Min minLen =>
      simp only [CoreStep.accepts] at h
      rcases h with ⟨hmin, hlt⟩
      refine ⟨value.length :: value, ?_, ?_⟩
      · simp [encodeCoreStep, hmin, hlt]
      · simp [decodeCoreStep, hmin, hlt]
  | bytes2Min minLen =>
      simp only [CoreStep.accepts] at h
      rcases h with ⟨hmin, h⟩
      refine ⟨value.length / 256 :: value.length % 256 :: value, ?_, ?_⟩
      · simp [encodeCoreStep, hmin, h]
      · simp only [decodeCoreStep]
        have hhi : value.length / 256 < 256 := by
          have hlt : value.length < 256 * 256 := by simpa using h
          exact (Nat.div_lt_iff_lt_mul (by decide : 0 < 256)).mpr hlt
        have hlo : value.length % 256 < 256 := Nat.mod_lt _ (by decide : 0 < 256)
        have hsum : value.length / 256 * 256 + value.length % 256 = value.length := by
          simpa [Nat.mul_comm] using Nat.div_add_mod value.length 256
        have hlen : value.length / 256 * 256 + value.length % 256 ≤
            (value ++ tail).length := by
          rw [hsum]
          simp
        simp [hmin, hhi, hlo, hsum]

theorem decodeCoreStep_some_eq
    (step : CoreStep) (data value tail : List Nat)
    (h : decodeCoreStep step data = some (value, tail)) :
    ∃ pre, encodeCoreStep step value = some pre ∧ data = pre ++ tail := by
  cases step with
  | fixed width =>
      simp only [decodeCoreStep] at h
      split at h
      · simp at h
      · simp only [Option.some.injEq, Prod.mk.injEq] at h
        rcases h with ⟨hvalue, htail⟩
        subst hvalue
        subst htail
        refine ⟨data.take width, ?_, ?_⟩
        · have hlen : (data.take width).length = width := by
            rw [List.length_take]
            have hle : width ≤ data.length := by omega
            exact Nat.min_eq_left hle
          simp [encodeCoreStep, hlen]
        · exact (List.take_append_drop width data).symm
  | bytes1 =>
      cases data with
      | nil => simp [decodeCoreStep] at h
      | cons len rest =>
          simp only [decodeCoreStep] at h
          split at h
          · rename_i hcond
            rcases hcond with ⟨hlen, hle⟩
            simp only [Option.some.injEq, Prod.mk.injEq] at h
            rcases h with ⟨hvalue, htail⟩
            subst hvalue
            subst htail
            refine ⟨len :: rest.take len, ?_, ?_⟩
            · simp [encodeCoreStep, List.length_take, Nat.min_eq_left hle, hlen]
            · simp [List.take_append_drop]
          · simp at h
  | bytes2 =>
      cases data with
      | nil => simp [decodeCoreStep] at h
      | cons hi restData =>
          cases restData with
          | nil => simp [decodeCoreStep] at h
          | cons lo rest =>
              simp only [decodeCoreStep] at h
              split at h
              · rename_i hcond
                rcases hcond with ⟨hhi, hlo, hle⟩
                simp only [Option.some.injEq, Prod.mk.injEq] at h
                rcases h with ⟨hvalue, htail⟩
                subst hvalue
                subst htail
                have hvalueLen : (rest.take (hi * 256 + lo)).length =
                    hi * 256 + lo := by
                  rw [List.length_take]
                  exact Nat.min_eq_left hle
                have hdiv : (hi * 256 + lo) / 256 = hi := by omega
                have hmod : (hi * 256 + lo) % 256 = lo := by omega
                have hlt : (rest.take (hi * 256 + lo)).length < 65536 := by
                  rw [hvalueLen]
                  omega
                have hlt' : hi * 256 + lo < 65536 := by omega
                refine ⟨hi :: lo :: rest.take (hi * 256 + lo), ?_, ?_⟩
                · simp [encodeCoreStep, hlt', hvalueLen, hdiv, hmod]
                · simp [List.take_append_drop]
              · simp at h
  | bytes1Min minLen =>
      cases data with
      | nil => simp [decodeCoreStep] at h
      | cons len rest =>
          simp only [decodeCoreStep] at h
          split at h
          · rename_i hcond
            rcases hcond with ⟨hmin, hlen, hle⟩
            simp only [Option.some.injEq, Prod.mk.injEq] at h
            rcases h with ⟨hvalue, htail⟩
            subst hvalue
            subst htail
            refine ⟨len :: rest.take len, ?_, ?_⟩
            · simp [encodeCoreStep, List.length_take, Nat.min_eq_left hle, hlen, hmin]
            · simp [List.take_append_drop]
          · simp at h
  | bytes2Min minLen =>
      cases data with
      | nil => simp [decodeCoreStep] at h
      | cons hi restData =>
          cases restData with
          | nil => simp [decodeCoreStep] at h
          | cons lo rest =>
              simp only [decodeCoreStep] at h
              split at h
              · rename_i hcond
                rcases hcond with ⟨hmin, hhi, hlo, hle⟩
                simp only [Option.some.injEq, Prod.mk.injEq] at h
                rcases h with ⟨hvalue, htail⟩
                subst hvalue
                subst htail
                have hvalueLen : (rest.take (hi * 256 + lo)).length =
                    hi * 256 + lo := by
                  rw [List.length_take]
                  exact Nat.min_eq_left hle
                have hdiv : (hi * 256 + lo) / 256 = hi := by omega
                have hmod : (hi * 256 + lo) % 256 = lo := by omega
                have hlt' : hi * 256 + lo < 65536 := by omega
                refine ⟨hi :: lo :: rest.take (hi * 256 + lo), ?_, ?_⟩
                · simp [encodeCoreStep, hmin, hlt', hvalueLen, hdiv, hmod]
                · simp [List.take_append_drop]
              · simp at h

theorem decodeCore_encodeCore
    (desc : CoreDesc) (values : List (List Nat))
    (h : LegalCoreValues desc values) :
    ∃ wire, encodeCore desc values = some wire ∧ decodeCore desc wire = some values := by
  induction desc generalizing values with
  | nil =>
      simp only [LegalCoreValues] at h
      subst h
      refine ⟨[], ?_, ?_⟩
      · simp [encodeCore]
      · rw [decodeCore_some_iff]
        simp [decodeCoreSteps]
  | cons step rest ih =>
      cases values with
      | nil => simp [LegalCoreValues] at h
      | cons value valuesTail =>
          simp only [LegalCoreValues] at h
          rcases h with ⟨hvalue, htail⟩
          rcases ih valuesTail htail with ⟨suffix, hencodeRest, hdecodeRest⟩
          rcases decodeCoreStep_encodeCoreStep step value hvalue suffix with
            ⟨pre, hencodeStep, hdecodeStep⟩
          have hdecodeSteps : decodeCoreSteps rest suffix = some (valuesTail, []) :=
            (decodeCore_some_iff rest suffix valuesTail).mp hdecodeRest
          refine ⟨pre ++ suffix, ?_, ?_⟩
          · simp [encodeCore, hencodeStep, hencodeRest]
          · rw [decodeCore_some_iff]
            simp only [decodeCoreSteps, hdecodeStep, hdecodeSteps]

theorem encodeCore_decodeCore
    (desc : CoreDesc) (wire : List Nat) (values : List (List Nat))
    (h : decodeCore desc wire = some values) :
    encodeCore desc values = some wire := by
  induction desc generalizing wire values with
  | nil =>
      have hsteps : decodeCoreSteps [] wire = some (values, []) :=
        (decodeCore_some_iff [] wire values).mp h
      simp only [decodeCoreSteps, Option.some.injEq, Prod.mk.injEq] at hsteps
      rcases hsteps with ⟨hvalues, hwire⟩
      subst hvalues
      subst hwire
      simp [encodeCore]
  | cons step rest ih =>
      have hsteps : decodeCoreSteps (step :: rest) wire = some (values, []) :=
        (decodeCore_some_iff (step :: rest) wire values).mp h
      simp only [decodeCoreSteps] at hsteps
      cases hstep : decodeCoreStep step wire with
      | none => simp [hstep] at hsteps
      | some pair =>
          rcases pair with ⟨value, tail⟩
          simp only [hstep] at hsteps
          cases hrest : decodeCoreSteps rest tail with
          | none => simp [hrest] at hsteps
          | some restPair =>
              rcases restPair with ⟨valuesTail, tail2⟩
              simp only [hrest] at hsteps
              simp only [Option.some.injEq, Prod.mk.injEq] at hsteps
              rcases hsteps with ⟨hvalues, htail2⟩
              subst hvalues
              subst htail2
              rcases decodeCoreStep_some_eq step wire value tail hstep with
                ⟨pre, hencodeStep, hwire⟩
              have hrestDec : decodeCore rest tail = some valuesTail :=
                (decodeCore_some_iff rest tail valuesTail).mpr hrest
              have hrestEnc := ih tail valuesTail hrestDec
              rw [encodeCore]
              simp [hencodeStep, hrestEnc, hwire]

theorem encodeCoreStep_bytes1_eq_encodeBigEndianOctets
    (value : List Nat) (h : value.length < 256) :
    encodeCoreStep .bytes1 value =
      some (encodeBigEndianOctets 1 value.length ++ value) := by
  have hlen : encodeBigEndianOctets 1 value.length = [value.length] := by
    simp [encodeBigEndianOctets, encodeOctets, Nat.mod_eq_of_lt h]
  simp [encodeCoreStep, h, hlen]

theorem encodeCoreStep_bytes2_eq_encodeBigEndianOctets
    (value : List Nat) (h : value.length < 65536) :
    encodeCoreStep .bytes2 value =
      some (encodeBigEndianOctets 2 value.length ++ value) := by
  have hdiv : value.length / 256 < 256 := by
    have hlt : value.length < 256 * 256 := by simpa using h
    exact (Nat.div_lt_iff_lt_mul (by decide : 0 < 256)).mpr hlt
  have hlen : encodeBigEndianOctets 2 value.length =
      [value.length / 256, value.length % 256] := by
    simp [encodeBigEndianOctets, encodeOctets, Nat.mod_eq_of_lt hdiv]
  simp [encodeCoreStep, h, hlen]

theorem encodeCoreStep_bytes1Min_eq_encodeBigEndianOctets
    (minLen : Nat) (value : List Nat)
    (h : minLen ≤ value.length ∧ value.length < 256) :
    encodeCoreStep (.bytes1Min minLen) value =
      some (encodeBigEndianOctets 1 value.length ++ value) := by
  have hlen : encodeBigEndianOctets 1 value.length = [value.length] := by
    simp [encodeBigEndianOctets, encodeOctets, Nat.mod_eq_of_lt h.2]
  simp [encodeCoreStep, h, hlen]

theorem encodeCoreStep_bytes2Min_eq_encodeBigEndianOctets
    (minLen : Nat) (value : List Nat)
    (h : minLen ≤ value.length ∧ value.length < 65536) :
    encodeCoreStep (.bytes2Min minLen) value =
      some (encodeBigEndianOctets 2 value.length ++ value) := by
  have hdiv : value.length / 256 < 256 := by
    have hlt : value.length < 256 * 256 := by simpa using h.2
    exact (Nat.div_lt_iff_lt_mul (by decide : 0 < 256)).mpr hlt
  have hlen : encodeBigEndianOctets 2 value.length =
      [value.length / 256, value.length % 256] := by
    simp [encodeBigEndianOctets, encodeOctets, Nat.mod_eq_of_lt hdiv]
  simp [encodeCoreStep, h, hlen]

theorem readLengthAt_encodeBigEndianOctets_one
    (value : List Nat) (tail : List Nat) (h : value.length < 256) :
    readLengthAt (encodeBigEndianOctets 1 value.length ++ tail) 0 1 =
      some (value.length, 1) := by
  have hlen := read_length_at_encoded [] tail 1 value.length (by simpa using h)
  simpa using hlen

theorem readLengthAt_encodeBigEndianOctets_two
    (value : List Nat) (tail : List Nat) (h : value.length < 65536) :
    readLengthAt (encodeBigEndianOctets 2 value.length ++ tail) 0 2 =
      some (value.length, 2) := by
  have hlen := read_length_at_encoded [] tail 2 value.length (by simpa using h)
  simpa using hlen

theorem decodeCoreStep_bytes1_readLengthAt
    (data value tail : List Nat)
    (h : decodeCoreStep .bytes1 data = some (value, tail)) :
    ∃ len, readLengthAt data 0 1 = some (len, 1) ∧
      len < 256 ∧ value = (data.drop 1).take len ∧
      tail = (data.drop 1).drop len := by
  cases data with
  | nil => simp [decodeCoreStep] at h
  | cons len rest =>
      simp only [decodeCoreStep] at h
      split at h
      · rename_i hcond
        rcases hcond with ⟨hlen, hle⟩
        simp only [Option.some.injEq, Prod.mk.injEq] at h
        rcases h with ⟨hvalue, htail⟩
        subst hvalue
        subst htail
        refine ⟨len, ?_, hlen, rfl, rfl⟩
        simp [readLengthAt, decodeBigEndianOctets, decodeOctets]
      · simp at h

theorem decodeCoreStep_bytes2_readLengthAt
    (data value tail : List Nat)
    (h : decodeCoreStep .bytes2 data = some (value, tail)) :
    ∃ len, readLengthAt data 0 2 = some (len, 2) ∧
      len < 65536 ∧ value = (data.drop 2).take len ∧
      tail = (data.drop 2).drop len := by
  cases data with
  | nil => simp [decodeCoreStep] at h
  | cons hi restData =>
      cases restData with
      | nil => simp [decodeCoreStep] at h
      | cons lo rest =>
          simp only [decodeCoreStep] at h
          split at h
          · rename_i hcond
            rcases hcond with ⟨hhi, hlo, hle⟩
            simp only [Option.some.injEq, Prod.mk.injEq] at h
            rcases h with ⟨hvalue, htail⟩
            subst hvalue
            subst htail
            have hlen : hi * 256 + lo < 65536 := by omega
            refine ⟨hi * 256 + lo, ?_, hlen, rfl, rfl⟩
            simp [readLengthAt, decodeBigEndianOctets, decodeOctets]
            omega
          · simp at h

theorem decodeCoreStep_bytes1Min_readLengthAt
    (minLen : Nat) (data value tail : List Nat)
    (h : decodeCoreStep (.bytes1Min minLen) data = some (value, tail)) :
    ∃ len, readLengthAt data 0 1 = some (len, 1) ∧
      minLen ≤ len ∧ len < 256 ∧ value = (data.drop 1).take len ∧
      tail = (data.drop 1).drop len := by
  cases data with
  | nil => simp [decodeCoreStep] at h
  | cons len rest =>
      simp only [decodeCoreStep] at h
      split at h
      · rename_i hcond
        rcases hcond with ⟨hmin, hlen, hle⟩
        simp only [Option.some.injEq, Prod.mk.injEq] at h
        rcases h with ⟨hvalue, htail⟩
        subst hvalue
        subst htail
        refine ⟨len, ?_, hmin, hlen, rfl, rfl⟩
        simp [readLengthAt, decodeBigEndianOctets, decodeOctets]
      · simp at h

theorem decodeCoreStep_bytes2Min_readLengthAt
    (minLen : Nat) (data value tail : List Nat)
    (h : decodeCoreStep (.bytes2Min minLen) data = some (value, tail)) :
    ∃ len, readLengthAt data 0 2 = some (len, 2) ∧
      minLen ≤ len ∧ len < 65536 ∧ value = (data.drop 2).take len ∧
      tail = (data.drop 2).drop len := by
  cases data with
  | nil => simp [decodeCoreStep] at h
  | cons hi restData =>
      cases restData with
      | nil => simp [decodeCoreStep] at h
      | cons lo rest =>
          simp only [decodeCoreStep] at h
          split at h
          · rename_i hcond
            rcases hcond with ⟨hmin, hhi, hlo, hle⟩
            simp only [Option.some.injEq, Prod.mk.injEq] at h
            rcases h with ⟨hvalue, htail⟩
            subst hvalue
            subst htail
            have hlen : hi * 256 + lo < 65536 := by omega
            refine ⟨hi * 256 + lo, ?_, hmin, hlen, rfl, rfl⟩
            simp [readLengthAt, decodeBigEndianOctets, decodeOctets]
            omega
          · simp at h

theorem decodeCoreSteps_append
    (d1 d2 : CoreDesc) (wire : List Nat) :
    decodeCoreSteps (d1 ++ d2) wire =
      match decodeCoreSteps d1 wire with
      | none => none
      | some (values, rest) =>
          match decodeCoreSteps d2 rest with
          | none => none
          | some (values2, rest2) => some (values ++ values2, rest2) := by
  induction d1 generalizing wire with
  | nil =>
      simp only [List.nil_append, decodeCoreSteps]
      cases h : decodeCoreSteps d2 wire with
      | none => simp
      | some pair =>
          rcases pair with ⟨values2, rest2⟩
          simp
  | cons step rest ih =>
      simp only [List.cons_append, decodeCoreSteps]
      cases hstep : decodeCoreStep step wire with
      | none => simp
      | some pair =>
          rcases pair with ⟨value, tail⟩
          simp only [hstep]
          rw [ih tail]
          cases hrest : decodeCoreSteps rest tail with
          | none => simp
          | some restPair =>
              rcases restPair with ⟨values, rest2⟩
              cases hd2 : decodeCoreSteps d2 rest2 with
              | none => simp [hd2]
              | some final =>
                  rcases final with ⟨values2, rest2'⟩
                  simp [hd2]

theorem decodeCoreStep_append_tail
    (step : CoreStep) (wire tail value rest : List Nat)
    (h : decodeCoreStep step wire = some (value, rest)) :
    decodeCoreStep step (wire ++ tail) = some (value, rest ++ tail) := by
  cases step with
  | fixed width =>
      simp only [decodeCoreStep] at h ⊢
      split at h
      · simp at h
      · rename_i hle
        simp only [Option.some.injEq, Prod.mk.injEq] at h
        rcases h with ⟨hvalue, hrest⟩
        subst hvalue
        subst hrest
        have hle' : ¬ (wire ++ tail).length < width := by
          simp only [List.length_append]
          omega
        have hsub : width - wire.length = 0 := by omega
        simp only [if_neg hle']
        simp [List.take_append, List.drop_append, hsub]
  | bytes1 =>
      cases wire with
      | nil => simp [decodeCoreStep] at h
      | cons len restWire =>
          simp only [List.cons_append, decodeCoreStep] at h ⊢
          split at h
          · rename_i hcond
            rcases hcond with ⟨hlen, hle⟩
            simp only [Option.some.injEq, Prod.mk.injEq] at h
            rcases h with ⟨hvalue, htail⟩
            subst hvalue
            subst htail
            have hcond' : len < 256 ∧ len ≤ (restWire ++ tail).length := by
              simp only [List.length_append]
              omega
            simp only [if_pos hcond']
            simp [List.take_append, List.drop_append, hle]
          · simp at h
  | bytes2 =>
      cases wire with
      | nil => simp [decodeCoreStep] at h
      | cons hi restData =>
          cases restData with
          | nil => simp [decodeCoreStep] at h
          | cons lo restWire =>
              simp only [List.cons_append, decodeCoreStep] at h ⊢
              split at h
              · rename_i hcond
                rcases hcond with ⟨hhi, hlo, hle⟩
                simp only [Option.some.injEq, Prod.mk.injEq] at h
                rcases h with ⟨hvalue, htail⟩
                subst hvalue
                subst htail
                have hcond' : hi < 256 ∧ lo < 256 ∧
                    hi * 256 + lo ≤ (restWire ++ tail).length := by
                  simp only [List.length_append]
                  omega
                simp only [if_pos hcond']
                simp [List.take_append, List.drop_append, hle]
              · simp at h
  | bytes1Min minLen =>
      cases wire with
      | nil => simp [decodeCoreStep] at h
      | cons len restWire =>
          simp only [List.cons_append, decodeCoreStep] at h ⊢
          split at h
          · rename_i hcond
            rcases hcond with ⟨hmin, hlen, hle⟩
            simp only [Option.some.injEq, Prod.mk.injEq] at h
            rcases h with ⟨hvalue, htail⟩
            subst hvalue
            subst htail
            have hcond' : minLen ≤ len ∧ len < 256 ∧
                len ≤ (restWire ++ tail).length := by
              simp only [List.length_append]
              omega
            simp only [if_pos hcond']
            simp [List.take_append, List.drop_append, hle]
          · simp at h
  | bytes2Min minLen =>
      cases wire with
      | nil => simp [decodeCoreStep] at h
      | cons hi restData =>
          cases restData with
          | nil => simp [decodeCoreStep] at h
          | cons lo restWire =>
              simp only [List.cons_append, decodeCoreStep] at h ⊢
              split at h
              · rename_i hcond
                rcases hcond with ⟨hmin, hhi, hlo, hle⟩
                simp only [Option.some.injEq, Prod.mk.injEq] at h
                rcases h with ⟨hvalue, htail⟩
                subst hvalue
                subst htail
                have hcond' : minLen ≤ hi * 256 + lo ∧ hi < 256 ∧ lo < 256 ∧
                    hi * 256 + lo ≤ (restWire ++ tail).length := by
                  simp only [List.length_append]
                  omega
                simp only [if_pos hcond']
                simp [List.take_append, List.drop_append, hle]
              · simp at h

theorem decodeCoreSteps_append_wire_of_some
    (desc : CoreDesc) (wire tail : List Nat) (values : List (List Nat)) (rest : List Nat) :
    decodeCoreSteps desc wire = some (values, rest) ->
    decodeCoreSteps desc (wire ++ tail) = some (values, rest ++ tail) := by
  induction desc generalizing wire values rest with
  | nil =>
      intro h
      simp only [decodeCoreSteps, Option.some.injEq, Prod.mk.injEq] at h
      rcases h with ⟨hvalues, hrest⟩
      subst hvalues
      subst hrest
      simp [decodeCoreSteps]
  | cons step restDesc ih =>
      intro h
      simp only [decodeCoreSteps] at h ⊢
      cases hstep : decodeCoreStep step wire with
      | none => simp [hstep] at h
      | some pair =>
          rcases pair with ⟨value, restWire⟩
          simp only [hstep] at h
          cases hrest : decodeCoreSteps restDesc restWire with
          | none => simp [hrest] at h
          | some restPair =>
              rcases restPair with ⟨valuesTail, rest2⟩
              simp only [hrest, Option.some.injEq, Prod.mk.injEq] at h
              rcases h with ⟨hvalues, htail⟩
              subst hvalues
              subst htail
              have hstep' := decodeCoreStep_append_tail step wire tail value restWire hstep
              have hrest' := ih restWire valuesTail rest2 hrest
              simp [hstep', hrest']

theorem decodeCore_append
    (d1 d2 : CoreDesc) (w1 w2 : List Nat)
    (values1 values2 : List (List Nat))
    (h1 : decodeCore d1 w1 = some values1)
    (h2 : decodeCore d2 w2 = some values2) :
    decodeCore (d1 ++ d2) (w1 ++ w2) = some (values1 ++ values2) := by
  have hs1 : decodeCoreSteps d1 w1 = some (values1, []) :=
    (decodeCore_some_iff d1 w1 values1).mp h1
  have hs2 : decodeCoreSteps d2 w2 = some (values2, []) :=
    (decodeCore_some_iff d2 w2 values2).mp h2
  rw [decodeCore_some_iff]
  rw [decodeCoreSteps_append]
  have hw1 : decodeCoreSteps d1 (w1 ++ w2) = some (values1, w2) := by
    have := decodeCoreSteps_append_wire_of_some d1 w1 w2 values1 [] hs1
    simpa using this
  simp only [hw1, hs2]

theorem encodeCore_append
    (d1 d2 : CoreDesc) (values1 values2 : List (List Nat))
    (w1 w2 : List Nat)
    (h1 : encodeCore d1 values1 = some w1)
    (h2 : encodeCore d2 values2 = some w2) :
    encodeCore (d1 ++ d2) (values1 ++ values2) = some (w1 ++ w2) := by
  induction d1 generalizing values1 w1 with
  | nil =>
      simp only [encodeCore] at h1
      split at h1
      · rename_i hvalues
        simp only [hvalues, List.nil_append]
        simp only [Option.some.injEq] at h1
        subst w1
        simpa using h2
      · simp at h1
  | cons step rest ih =>
      cases values1 with
      | nil => simp [encodeCore] at h1
      | cons value valuesTail =>
          simp only [encodeCore] at h1
          cases hstep : encodeCoreStep step value with
          | none => simp [hstep] at h1
          | some pre =>
              cases hrest : encodeCore rest valuesTail with
              | none => simp [hstep, hrest] at h1
              | some suffix =>
                  simp only [hstep, hrest, Option.some.injEq] at h1
                  subst w1
                  have hrestAppend := ih valuesTail suffix hrest
                  simp [encodeCore, hstep, hrestAppend]

#print axioms decodeCore_some_iff
#print axioms decodeCoreStep_encodeCoreStep
#print axioms decodeCoreStep_some_eq
#print axioms decodeCore_encodeCore
#print axioms encodeCore_decodeCore
#print axioms encodeCoreStep_bytes1_eq_encodeBigEndianOctets
#print axioms encodeCoreStep_bytes2_eq_encodeBigEndianOctets
#print axioms encodeCoreStep_bytes1Min_eq_encodeBigEndianOctets
#print axioms encodeCoreStep_bytes2Min_eq_encodeBigEndianOctets
#print axioms readLengthAt_encodeBigEndianOctets_one
#print axioms readLengthAt_encodeBigEndianOctets_two
#print axioms decodeCoreStep_bytes1_readLengthAt
#print axioms decodeCoreStep_bytes2_readLengthAt
#print axioms decodeCoreStep_bytes1Min_readLengthAt
#print axioms decodeCoreStep_bytes2Min_readLengthAt
#print axioms decodeCoreSteps_append
#print axioms decodeCoreStep_append_tail
#print axioms decodeCoreSteps_append_wire_of_some
#print axioms decodeCore_append
#print axioms encodeCore_append

end PlacementProof
