import ByteFieldListLengthProof

namespace PlacementProof

/-- A byte-aligned field-list encoding has zero octets exactly when the total
field width is zero. -/
theorem encodeFieldListBytes_length_zero_iff
    (fields : List (Nat × Nat))
    (hdiv : 8 * (totalFieldWidth fields / 8) = totalFieldWidth fields) :
    (encodeFieldListBytes fields).length = 0 ↔
      totalFieldWidth fields = 0 := by
  rw [encodeFieldListBytes_length]
  constructor <;> intro h <;> omega

#print axioms encodeFieldListBytes_length_zero_iff

end PlacementProof
