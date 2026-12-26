import MessageDispatchProof

namespace PlacementProof

/-- A generic micro-message for F07: one fixed header octet and an optional
payload encoded with a one-octet big-endian length prefix. -/
structure SimpleMessage where
  header : Nat
  payload : Option (List Nat)

def encodeSimple (m : SimpleMessage) : List Nat :=
  match m.payload with
  | none => [m.header]
  | some payload => m.header :: (encodeBigEndianOctets 1 payload.length ++ payload)

def decodeSimple (data : List Nat) : Option SimpleMessage :=
  match data with
  | [] => none
  | header :: rest =>
      match rest with
      | [] => some { header := header, payload := none }
      | _ =>
          match readLengthAt rest 0 1 with
          | none => none
          | some (length, cursorAfter) =>
              match followingOctetsEnd cursorAfter length rest.length with
              | none => none
              | some stop =>
                  if stop = rest.length then
                    some { header := header,
                           payload := some ((rest.drop cursorAfter).take length) }
                  else
                    none

theorem encode_big_endian_one
    (value : Nat) (hvalue : value < 256) :
    encodeBigEndianOctets 1 value = [value] := by
  simp [encodeBigEndianOctets, encodeOctets, Nat.mod_eq_of_lt hvalue]

theorem decode_encode_simple
    (m : SimpleMessage)
    (hpayload : match m.payload with
      | none => True
      | some payload => payload.length < 256) :
    decodeSimple (encodeSimple m) = some m := by
  cases m with
  | mk header payload =>
      cases hp : payload with
      | none =>
          simp [encodeSimple, decodeSimple]
      | some p =>
          have hlen : p.length < 256 := by simpa [hp] using hpayload
          have hlenOne := encode_big_endian_one p.length hlen
          have hread : readLengthAt (p.length :: p) 0 1 =
              some (p.length, 1) := by
            have h := read_length_at_encoded (pre := []) (suf := p)
              (width := 1) (value := p.length) (by simpa using hlen)
            simpa [hlenOne] using h
          have hrestLen : (p.length :: p).length = p.length + 1 := by
            simp
          have hstop : followingOctetsEnd 1 p.length (p.length + 1) =
              some (1 + p.length) := by
            unfold followingOctetsEnd
            have hle : 1 + p.length ≤ p.length + 1 := by omega
            simp [hle]
          simp [encodeSimple, decodeSimple, hlenOne, hread, hstop]
          omega

#print axioms encode_big_endian_one
#print axioms decode_encode_simple

end PlacementProof
