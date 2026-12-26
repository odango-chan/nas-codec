import ByteFieldListProof

namespace PlacementProof

/-- The byte-aligned field-list encoder emits exactly the declared number of
octets. -/
theorem encodeFieldListBytes_length (fields : List (Nat × Nat)) :
    (encodeFieldListBytes fields).length = totalFieldWidth fields / 8 := by
  simp [encodeFieldListBytes, encodeBigEndianOctets, encode_octets_length]

#print axioms encodeFieldListBytes_length

end PlacementProof
