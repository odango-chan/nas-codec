import PlacementCompositionProof

namespace PlacementProof

/-- A two-field fixed-width message: one header octet and two one-octet
fields. -/
structure TwoFieldMessage where
  header : Nat
  first : Nat
  second : Nat

def encodeTwoField (message : TwoFieldMessage) : List Nat :=
  encodeBigEndianOctets 1 message.header ++
    encodeBigEndianOctets 1 message.first ++
      encodeBigEndianOctets 1 message.second

def decodeTwoField : List Nat → Option TwoFieldMessage
  | [header, first, second] => some ⟨header, first, second⟩
  | _ => none

theorem decode_encode_two_field
    (message : TwoFieldMessage)
    (hheader : message.header < 256)
    (hfirst : message.first < 256)
    (hsecond : message.second < 256) :
    decodeTwoField (encodeTwoField message) = some message := by
  simp [encodeTwoField, encode_big_endian_one message.header hheader,
    encode_big_endian_one message.first hfirst,
    encode_big_endian_one message.second hsecond]
  rfl

theorem encode_decode_two_field
    (data : List Nat) (message : TwoFieldMessage)
    (hbytes : ∀ octet, octet ∈ data → octet < 256)
    (h : decodeTwoField data = some message) :
    encodeTwoField message = data := by
  cases data with
  | nil => simp [decodeTwoField] at h
  | cons a rest =>
      cases rest with
      | nil => simp [decodeTwoField] at h
      | cons b rest2 =>
          cases rest2 with
          | nil => simp [decodeTwoField] at h
          | cons c rest3 =>
              cases rest3 with
              | nil =>
                  simp only [decodeTwoField, Option.some.injEq] at h
                  subst message
                  have ha : a < 256 := hbytes a (by simp)
                  have hb : b < 256 := hbytes b (by simp)
                  have hc : c < 256 := hbytes c (by simp)
                  simp [encodeTwoField, encode_big_endian_one a ha,
                    encode_big_endian_one b hb, encode_big_endian_one c hc]
              | cons d rest4 => simp [decodeTwoField] at h

theorem encode_two_field_length
    (message : TwoFieldMessage)
    (hheader : message.header < 256)
    (hfirst : message.first < 256)
    (hsecond : message.second < 256) :
    (encodeTwoField message).length = 3 := by
  simp [encodeTwoField, encode_big_endian_one message.header hheader,
    encode_big_endian_one message.first hfirst,
    encode_big_endian_one message.second hsecond]

#print axioms decode_encode_two_field
#print axioms encode_decode_two_field
#print axioms encode_two_field_length

end PlacementProof
