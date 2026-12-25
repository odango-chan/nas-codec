import ErrorBoundaryProof

namespace PlacementProof

theorem decode_simple_nil :
    decodeSimple [] = none := rfl

theorem decode_simple_header_only (header : Nat) :
    decodeSimple [header] = some { header := header, payload := none } := rfl

theorem decode_simple_truncated_payload
    (header length : Nat) (hpositive : 0 < length) :
    decodeSimple [header, length] = none := by
  have hread : readLengthAt [length] 0 1 = some (length, 1) := by
    simp [readLengthAt, decodeBigEndianOctets, decodeOctets]
  have hstop : followingOctetsEnd 1 length 1 = none := by
    apply following_octets_end_rejects
    omega
  simp [decodeSimple, hread, hstop]

theorem decode_simple_trailing_bytes
    (header length : Nat) (payload : List Nat)
    (hshort : length < payload.length) :
    decodeSimple (header :: length :: payload) = none := by
  have hread : readLengthAt (length :: payload) 0 1 = some (length, 1) := by
    simp [readLengthAt, decodeBigEndianOctets, decodeOctets]
  have hstop : followingOctetsEnd 1 length (payload.length + 1) =
      some (1 + length) := by
    unfold followingOctetsEnd
    have hfit : 1 + length ≤ payload.length + 1 := by omega
    simp [hfit]
  have hne : 1 + length ≠ payload.length + 1 := by omega
  simp [decodeSimple, hread, hstop, hne]

theorem decode_simple_excess_length
    (header length : Nat) (payload : List Nat)
    (hover : payload.length < length) :
    decodeSimple (header :: length :: payload) = none := by
  have hread : readLengthAt (length :: payload) 0 1 = some (length, 1) := by
    simp [readLengthAt, decodeBigEndianOctets, decodeOctets]
  have hstop : followingOctetsEnd 1 length (payload.length + 1) = none := by
    apply following_octets_end_rejects
    omega
  simp [decodeSimple, hread, hstop]

theorem decode_simple_exact_payload
    (header length : Nat) (payload : List Nat)
    (_hbyte : length < 256) (hfit : payload.length = length) :
    decodeSimple (header :: length :: payload) =
      some { header := header, payload := some payload } := by
  have hread : readLengthAt (length :: payload) 0 1 = some (length, 1) := by
    simp [readLengthAt, decodeBigEndianOctets, decodeOctets]
  have hstop : followingOctetsEnd 1 length (length + 1) =
      some (1 + length) := by
    unfold followingOctetsEnd
    have hle : 1 + length ≤ length + 1 := by omega
    simp [hle]
  have htake : List.take length payload = payload := by
    rw [← hfit]
    exact List.take_length
  simp [decodeSimple, hread, hstop, hfit, htake]
  omega

#print axioms decode_simple_nil
#print axioms decode_simple_header_only
#print axioms decode_simple_truncated_payload
#print axioms decode_simple_trailing_bytes
#print axioms decode_simple_excess_length
#print axioms decode_simple_exact_payload

end PlacementProof
