import MessageReverseRoundTripProof

namespace PlacementProof

/-- Checked 64-bit addition: return the exact sum only when it fits `UInt64`,
otherwise fail closed instead of wrapping. -/
def checkedUInt64Add (left right : UInt64) : Option UInt64 :=
  if left.toNat + right.toNat < 2 ^ 64 then
    some (UInt64.ofNat (left.toNat + right.toNat))
  else
    none

theorem checked_uint64_add_sound
    (left right result : UInt64)
    (h : checkedUInt64Add left right = some result) :
    result.toNat = left.toNat + right.toNat ∧
      left.toNat + right.toNat < 2 ^ 64 := by
  by_cases hfit : left.toNat + right.toNat < 2 ^ 64
  · simp only [checkedUInt64Add, if_pos hfit, Option.some.injEq] at h
    subst result
    refine ⟨?_, hfit⟩
    rw [UInt64.toNat_ofNat', Nat.mod_eq_of_lt hfit]
  · simp [checkedUInt64Add, hfit] at h

theorem checked_uint64_add_rejects
    (left right : UInt64)
    (hoverflow : 2 ^ 64 ≤ left.toNat + right.toNat) :
    checkedUInt64Add left right = none := by
  have hnot : ¬ left.toNat + right.toNat < 2 ^ 64 := by omega
  simp [checkedUInt64Add, hnot]

theorem checked_uint64_add_zero_left (value : UInt64) :
    checkedUInt64Add 0 value = some value := by
  have hfit : (0 : UInt64).toNat + value.toNat < 2 ^ 64 := by
    rw [show (0 : UInt64).toNat = 0 by rfl]
    have hpow : 2 ^ 64 = 18446744073709551616 := by decide
    rw [hpow]
    simpa using UInt64.toNat_lt value
  simp only [checkedUInt64Add, if_pos hfit]
  simp [UInt64.ofNat_toNat]

/-- Bounded slice read: return `(data.drop offset).take length` only when the
requested range fits the available list, otherwise fail closed. -/
def sliceWithin
    (data : List Nat) (offset length : Nat) : Option (List Nat) :=
  if offset + length ≤ data.length then
    some ((data.drop offset).take length)
  else
    none

theorem slice_within_some
    (data : List Nat) (offset length : Nat)
    (hfit : offset + length ≤ data.length) :
    sliceWithin data offset length = some ((data.drop offset).take length) := by
  simp [sliceWithin, hfit]

theorem slice_within_none
    (data : List Nat) (offset length : Nat)
    (hout : data.length < offset + length) :
    sliceWithin data offset length = none := by
  have hnot : ¬ offset + length ≤ data.length := by omega
  simp [sliceWithin, hnot]

theorem slice_within_bounds
    (data : List Nat) (offset length : Nat) (result : List Nat)
    (h : sliceWithin data offset length = some result) :
    offset + length ≤ data.length := by
  by_cases hfit : offset + length ≤ data.length
  · exact hfit
  · simp [sliceWithin, hfit] at h

theorem slice_within_length
    (data : List Nat) (offset length : Nat) (result : List Nat)
    (h : sliceWithin data offset length = some result) :
    result.length = length := by
  by_cases hfit : offset + length ≤ data.length
  · simp only [sliceWithin, if_pos hfit, Option.some.injEq] at h
    subst result
    rw [List.length_take, List.length_drop]
    omega
  · simp [sliceWithin, hfit] at h

theorem slice_within_zero
    (data : List Nat) (offset : Nat)
    (hfit : offset ≤ data.length) :
    sliceWithin data offset 0 = some [] := by
  simp [sliceWithin, hfit]

theorem slice_within_take
    (data : List Nat) (offset length : Nat)
    (hfit : offset + length ≤ data.length) :
    sliceWithin data offset length = some ((data.drop offset).take length) :=
  slice_within_some data offset length hfit

#print axioms checked_uint64_add_sound
#print axioms checked_uint64_add_rejects
#print axioms checked_uint64_add_zero_left
#print axioms slice_within_some
#print axioms slice_within_none
#print axioms slice_within_bounds
#print axioms slice_within_length
#print axioms slice_within_zero
#print axioms slice_within_take

end PlacementProof
