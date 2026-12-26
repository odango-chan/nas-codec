import CiotDescriptorInstantiationProof

namespace PlacementProof

theorem ciot_cp_first_octet_range (first : Nat) (h : first < 24) :
    ciotDataType first = 0 ∧ ciotDdx first < 3 := by
  constructor
  · simpa [ciotDataType] using Nat.div_eq_of_lt (by omega : first < 32)
  · unfold ciotDdx
    have hdiv : first / 8 < 3 :=
      (Nat.div_lt_iff_lt_mul (by decide : 0 < 8)).mpr (by omega)
    have hmod : (first / 8) % 4 ≤ first / 8 := Nat.mod_le _ _
    omega

theorem ciot_invalid_data_type_range (first : Nat) (h : 96 ≤ first) :
    3 ≤ ciotDataType first := by
  unfold ciotDataType
  have h96 : (96 : Nat) / 32 = 3 := by decide
  have hle : (96 : Nat) / 32 ≤ first / 32 := Nat.div_le_div_right h
  omega

/-- Model-level range facts mirroring the executable first-octet scan. -/
theorem ciot_first_octet_ranges :
    (∀ first, first < 24 → ciotDataType first = 0 ∧ ciotDdx first < 3) ∧
    (ciotDataType 32 = 1 ∧ ciotSmsSpareBits 32 = 0) ∧
    (∀ first, 96 ≤ first → 3 ≤ ciotDataType first) := by
  refine ⟨?_, ?_, ?_⟩
  · intro first h
    exact ciot_cp_first_octet_range first h
  · exact ciot_sms_header_projection
  · intro first h
    exact ciot_invalid_data_type_range first h

#print axioms ciot_cp_first_octet_range
#print axioms ciot_invalid_data_type_range
#print axioms ciot_first_octet_ranges

end PlacementProof
