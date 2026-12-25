import ReadinessAggregationProof

namespace PlacementProof

/-- Total bit width of a list of `(value, width)` fields. -/
def totalFieldWidth : List (Nat × Nat) → Nat
  | [] => 0
  | (_, width) :: rest => width + totalFieldWidth rest

/-- Pack fields MSB-first into a natural number. -/
def packFieldList : List (Nat × Nat) → Nat
  | [] => 0
  | (value, _) :: rest => value * 2 ^ totalFieldWidth rest + packFieldList rest

/-- Unpack fields MSB-first from a natural number, using the stored widths. -/
def unpackFieldList : List (Nat × Nat) → Nat → List (Nat × Nat)
  | [], _ => []
  | (_, width) :: rest, wire =>
      let restWidth := totalFieldWidth rest
      (wire / 2 ^ restWidth, width) :: unpackFieldList rest (wire % 2 ^ restWidth)

theorem packFieldList_lt_pow
    (fields : List (Nat × Nat))
    (hfit : ∀ pair ∈ fields, pair.1 < 2 ^ pair.2) :
    packFieldList fields < 2 ^ totalFieldWidth fields := by
  induction fields with
  | nil => simp [packFieldList, totalFieldWidth]
  | cons pair rest ih =>
      rcases pair with ⟨value, width⟩
      have hvalue : value < 2 ^ width := hfit (value, width) (by simp)
      have hrestfit : ∀ p ∈ rest, p.1 < 2 ^ p.2 := by
        intro p hp
        exact hfit p (List.mem_cons_of_mem (value, width) hp)
      have hrest := ih hrestfit
      simp only [packFieldList, totalFieldWidth, Nat.pow_add]
      have hlt : value * 2 ^ totalFieldWidth rest + packFieldList rest <
          (value + 1) * 2 ^ totalFieldWidth rest := by
        have hpos : 0 < 2 ^ totalFieldWidth rest :=
          Nat.pow_pos (by decide : 0 < 2)
        have h := Nat.add_lt_add_left hrest (value * 2 ^ totalFieldWidth rest)
        simpa [Nat.add_mul, Nat.one_mul] using h
      have hle : (value + 1) * 2 ^ totalFieldWidth rest ≤
          2 ^ width * 2 ^ totalFieldWidth rest :=
        Nat.mul_le_mul_right _ (Nat.succ_le_of_lt hvalue)
      exact Nat.lt_of_lt_of_le hlt hle

theorem unpack_pack_field_list
    (fields : List (Nat × Nat))
    (hfit : ∀ pair ∈ fields, pair.1 < 2 ^ pair.2) :
    unpackFieldList fields (packFieldList fields) = fields := by
  induction fields with
  | nil => simp [unpackFieldList]
  | cons pair rest ih =>
      rcases pair with ⟨value, width⟩
      have hrestfit : ∀ p ∈ rest, p.1 < 2 ^ p.2 := by
        intro p hp
        exact hfit p (List.mem_cons_of_mem (value, width) hp)
      have hrest := ih hrestfit
      have hbound : packFieldList rest < 2 ^ totalFieldWidth rest :=
        packFieldList_lt_pow rest hrestfit
      have hpos : 0 < 2 ^ totalFieldWidth rest :=
        Nat.pow_pos (by decide : 0 < 2)
      have hdiv : (value * 2 ^ totalFieldWidth rest + packFieldList rest) /
          2 ^ totalFieldWidth rest = value := by
        rw [Nat.mul_comm value (2 ^ totalFieldWidth rest),
          Nat.mul_add_div hpos value (packFieldList rest)]
        rw [Nat.div_eq_of_lt hbound]
        simp
      have hmod : (value * 2 ^ totalFieldWidth rest + packFieldList rest) %
          2 ^ totalFieldWidth rest = packFieldList rest := by
        rw [Nat.mul_comm value (2 ^ totalFieldWidth rest), Nat.mul_add_mod]
        exact Nat.mod_eq_of_lt hbound
      simp only [unpackFieldList, packFieldList]
      rw [hdiv, hmod, hrest]

theorem totalFieldWidth_unpackFieldList
    (fields : List (Nat × Nat)) (wire : Nat) :
    totalFieldWidth (unpackFieldList fields wire) = totalFieldWidth fields := by
  induction fields generalizing wire with
  | nil => simp [unpackFieldList, totalFieldWidth]
  | cons pair rest ih =>
      rcases pair with ⟨value, width⟩
      simp [unpackFieldList, totalFieldWidth, ih]

theorem pack_unpack_field_list
    (fields : List (Nat × Nat)) (wire : Nat)
    (hwire : wire < 2 ^ totalFieldWidth fields) :
    packFieldList (unpackFieldList fields wire) = wire := by
  induction fields generalizing wire with
  | nil =>
      simp only [totalFieldWidth] at hwire
      have hzero : wire = 0 := by omega
      subst wire
      simp [unpackFieldList, packFieldList]
  | cons pair rest ih =>
      rcases pair with ⟨value, width⟩
      have hrestWidth :
          totalFieldWidth (unpackFieldList rest (wire % 2 ^ totalFieldWidth rest)) =
            totalFieldWidth rest :=
        totalFieldWidth_unpackFieldList rest (wire % 2 ^ totalFieldWidth rest)
      have hmodlt : wire % 2 ^ totalFieldWidth rest < 2 ^ totalFieldWidth rest :=
        Nat.mod_lt _ (Nat.pow_pos (by decide : 0 < 2))
      have hih := ih (wire % 2 ^ totalFieldWidth rest) hmodlt
      simp only [unpackFieldList, packFieldList]
      rw [hrestWidth, hih]
      simpa [Nat.mul_comm] using Nat.div_add_mod wire (2 ^ totalFieldWidth rest)

#print axioms packFieldList_lt_pow
#print axioms unpack_pack_field_list
#print axioms totalFieldWidth_unpackFieldList
#print axioms pack_unpack_field_list

end PlacementProof
