import RegistryConstructionProof

namespace PlacementProof

/-- A message with a one-octet header and an optional one-octet field. -/
structure OptionalFieldMessage where
  header : Nat
  value : Option Nat

def encodeOptional (message : OptionalFieldMessage) : List Nat :=
  encodeBigEndianOctets 1 message.header ++
    match message.value with
    | none => [0]
    | some value => 1 :: encodeBigEndianOctets 1 value

def decodeOptional : List Nat → Option OptionalFieldMessage
  | [] => none
  | header :: rest =>
      match rest with
      | [0] => some { header := header, value := none }
      | [1, value] => some { header := header, value := some value }
      | _ => none

theorem decode_encode_optional
    (message : OptionalFieldMessage)
    (hheader : message.header < 256)
    (hvalue : match message.value with
      | none => True
      | some value => value < 256) :
    decodeOptional (encodeOptional message) = some message := by
  cases message with
  | mk header value =>
      cases value with
      | none =>
          simp [encodeOptional, decodeOptional,
            encode_big_endian_one header hheader]
      | some value =>
          have hv : value < 256 := hvalue
          simp [encodeOptional, decodeOptional,
            encode_big_endian_one header hheader,
            encode_big_endian_one value hv]

theorem encode_decode_optional
    (data : List Nat) (message : OptionalFieldMessage)
    (hbytes : ∀ octet, octet ∈ data → octet < 256)
    (h : decodeOptional data = some message) :
    encodeOptional message = data := by
  cases data with
  | nil => simp [decodeOptional] at h
  | cons header rest =>
      cases rest with
      | nil => simp [decodeOptional] at h
      | cons tag tail =>
          cases tail with
          | nil =>
              by_cases htag : tag = 0
              · subst tag
                simp only [decodeOptional, Option.some.injEq] at h
                subst message
                have hheader : header < 256 := hbytes header (by simp)
                simp [encodeOptional, encode_big_endian_one header hheader]
              · simp [decodeOptional, htag] at h
          | cons value more =>
              by_cases htag : tag = 1
              · subst tag
                cases more with
                | nil =>
                    simp only [decodeOptional, Option.some.injEq] at h
                    subst message
                    have hheader : header < 256 := hbytes header (by simp)
                    have hvalue : value < 256 := hbytes value (by simp)
                    simp [encodeOptional, encode_big_endian_one header hheader,
                      encode_big_endian_one value hvalue]
                | cons extra rest =>
                    simp [decodeOptional] at h
              · simp [decodeOptional, htag] at h

#print axioms decode_encode_optional
#print axioms encode_decode_optional

end PlacementProof
