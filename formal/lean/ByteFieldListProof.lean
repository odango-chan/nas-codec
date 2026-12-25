import FieldListPackingProof

namespace PlacementProof

/-- Encode a byte-aligned field list into big-endian octets. -/
def encodeFieldListBytes (fields : List (Nat × Nat)) : List Nat :=
  encodeBigEndianOctets (totalFieldWidth fields / 8) (packFieldList fields)

/-- Decode big-endian octets using the stored field widths. -/
def decodeFieldListBytes
    (fields : List (Nat × Nat)) (octets : List Nat) : List (Nat × Nat) :=
  unpackFieldList fields (decodeBigEndianOctets octets)

theorem fieldList_pow_eq_byte_pow
    (fields : List (Nat × Nat))
    (hdiv : 8 * (totalFieldWidth fields / 8) = totalFieldWidth fields) :
    2 ^ totalFieldWidth fields = 256 ^ (totalFieldWidth fields / 8) := by
  calc
    2 ^ totalFieldWidth fields
        = 2 ^ (8 * (totalFieldWidth fields / 8)) := by rw [hdiv]
    _ = (2 ^ 8) ^ (totalFieldWidth fields / 8) :=
        Nat.pow_mul 2 8 (totalFieldWidth fields / 8)
    _ = 256 ^ (totalFieldWidth fields / 8) := rfl

theorem decode_encode_field_list_bytes
    (fields : List (Nat × Nat))
    (hfit : ∀ pair ∈ fields, pair.1 < 2 ^ pair.2)
    (hdiv : 8 * (totalFieldWidth fields / 8) = totalFieldWidth fields) :
    decodeFieldListBytes fields (encodeFieldListBytes fields) = fields := by
  have hpow := fieldList_pow_eq_byte_pow fields hdiv
  have hboundNat : packFieldList fields < 2 ^ totalFieldWidth fields :=
    packFieldList_lt_pow fields hfit
  have hbound : packFieldList fields < 256 ^ (totalFieldWidth fields / 8) := by
    rw [← hpow]
    exact hboundNat
  unfold decodeFieldListBytes encodeFieldListBytes
  rw [decode_encode_big_endian_octets _ _ hbound]
  exact unpack_pack_field_list fields hfit

theorem encode_decode_field_list_bytes
    (fields : List (Nat × Nat)) (octets : List Nat)
    (hvalid : ∀ octet, octet ∈ octets → octet < 256)
    (hdiv : 8 * (totalFieldWidth fields / 8) = totalFieldWidth fields)
    (hlen : octets.length = totalFieldWidth fields / 8) :
    encodeFieldListBytes (decodeFieldListBytes fields octets) = octets := by
  have hpow := fieldList_pow_eq_byte_pow fields hdiv
  have hdecoded : decodeBigEndianOctets octets < 2 ^ totalFieldWidth fields := by
    rw [hpow, ← hlen]
    exact decode_big_endian_octets_lt octets hvalid
  unfold encodeFieldListBytes decodeFieldListBytes
  rw [pack_unpack_field_list fields (decodeBigEndianOctets octets) hdecoded]
  rw [totalFieldWidth_unpackFieldList fields (decodeBigEndianOctets octets)]
  rw [← hlen]
  exact encode_decode_big_endian_octets octets hvalid

#print axioms fieldList_pow_eq_byte_pow
#print axioms decode_encode_field_list_bytes
#print axioms encode_decode_field_list_bytes

end PlacementProof
