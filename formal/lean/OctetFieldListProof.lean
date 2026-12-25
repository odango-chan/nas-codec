import LengthExactProof

namespace PlacementProof

/-- A message with a one-octet header followed by any number of one-octet
fields. -/
structure OctetFieldMessage where
  header : Nat
  fields : List Nat

def encodeOctetList (values : List Nat) : List Nat :=
  values.flatMap (fun value => encodeBigEndianOctets 1 value)

def encodeOctetFields (message : OctetFieldMessage) : List Nat :=
  encodeBigEndianOctets 1 message.header ++ encodeOctetList message.fields

def decodeOctetFields : List Nat → Option OctetFieldMessage
  | [] => none
  | header :: rest => some { header := header, fields := rest }

theorem encode_octet_list_eq_self
    (values : List Nat) (hbytes : ∀ value, value ∈ values → value < 256) :
    encodeOctetList values = values := by
  induction values with
  | nil => simp [encodeOctetList]
  | cons value rest ih =>
      have hvalue : value < 256 := hbytes value (by simp)
      have hrest : ∀ item, item ∈ rest → item < 256 := by
        intro item hmem
        exact hbytes item (List.mem_cons_of_mem value hmem)
      have hflatRest :
          List.flatMap (fun value => encodeBigEndianOctets 1 value) rest = rest := by
        simpa [encodeOctetList] using ih hrest
      simp [encodeOctetList, encode_big_endian_one value hvalue, hflatRest]

theorem decode_encode_octet_fields
    (message : OctetFieldMessage)
    (hheader : message.header < 256)
    (hfields : ∀ value, value ∈ message.fields → value < 256) :
    decodeOctetFields (encodeOctetFields message) = some message := by
  simp [encodeOctetFields, decodeOctetFields,
    encode_big_endian_one message.header hheader,
    encode_octet_list_eq_self message.fields hfields]

theorem encode_decode_octet_fields
    (data : List Nat) (message : OctetFieldMessage)
    (hbytes : ∀ octet, octet ∈ data → octet < 256)
    (h : decodeOctetFields data = some message) :
    encodeOctetFields message = data := by
  cases data with
  | nil => simp [decodeOctetFields] at h
  | cons header rest =>
      simp only [decodeOctetFields, Option.some.injEq] at h
      subst message
      have hheader : header < 256 := hbytes header (by simp)
      have hrest : ∀ value, value ∈ rest → value < 256 := by
        intro value hmem
        exact hbytes value (List.mem_cons_of_mem header hmem)
      simp [encodeOctetFields, encode_big_endian_one header hheader,
        encode_octet_list_eq_self rest hrest]

#print axioms encode_octet_list_eq_self
#print axioms decode_encode_octet_fields
#print axioms encode_decode_octet_fields

end PlacementProof
