import PlacementProof

namespace PlacementProof

/--
Materialize a composed segment as a fixed-size, Go-aligned MSB-first
ByteArray. PlacedField.offset is measured from the least-significant end of
the segment integer; descriptor coordinates are converted to this convention
by descriptorLsbOffset below.
-/
def encodePlacedFieldsByteArray (octetCount : Nat) (fields : List PlacedField) : ByteArray :=
  ByteArray.mk
    ((encodeBigEndianOctets octetCount (encodePlacedFields fields)).toArray.map
      UInt8.ofNat)

/-- Decode a fixed-size composed segment from its concrete ByteArray. -/
def decodePlacedFieldsByteArray (octetCount : Nat) (bytes : ByteArray) : Option Nat :=
  if bytes.data.size = octetCount then
    some (decodeBigEndianOctets (bytes.data.toList.map UInt8.toNat))
  else
    none

/-- Extract one LSB-relative field from a decoded composed segment. -/
def decodePlacedFieldByteArray
    (octetCount offset width : Nat) (bytes : ByteArray) : Option Nat :=
  (decodePlacedFieldsByteArray octetCount bytes).map
    (decodeAtOffset offset width)

/--
UInt8 conversion and ByteArray materialization preserve the complete packed
segment integer, not just an isolated field in a zero-filled buffer.
-/
theorem byte_array_composed_segment_round_trip
    (octetCount : Nat) (fields : List PlacedField)
    (hfit : encodePlacedFields fields < 256 ^ octetCount) :
    decodePlacedFieldsByteArray octetCount
      (encodePlacedFieldsByteArray octetCount fields) =
      some (encodePlacedFields fields) := by
  let wire := encodePlacedFields fields
  have hvalid :
      ∀ octet, octet ∈ encodeBigEndianOctets octetCount wire →
        octet < 256 := by
    intro octet hmem
    apply encode_octets_byte_bounds octetCount wire octet
    simpa [encodeBigEndianOctets] using hmem
  have hmap := uint8_octet_list_round_trip
    (encodeBigEndianOctets octetCount wire) hvalid
  have hlength :
      (encodeBigEndianOctets octetCount wire).length = octetCount := by
    simp [encodeBigEndianOctets, encode_octets_length]
  have hround := decode_encode_big_endian_octets octetCount wire hfit
  simp [decodePlacedFieldsByteArray, encodePlacedFieldsByteArray,
    wire, hlength, hround, hmap, List.map_map, Function.comp_def]

/--
The field-list concatenation is exactly the sum of its higher fields, the
selected field contribution, and its lower fields.
-/
theorem encode_placed_fields_split
    (higher lower : List PlacedField) (offset width value : Nat) :
    encodePlacedFields
      (higher ++ ({ offset := offset, width := width, value := value } :: lower)) =
      encodePlacedFields higher + encodeAtOffset offset value +
        encodePlacedFields lower := by
  induction higher with
  | nil =>
      simp [encodePlacedFields, placedFieldBits, encodeAtOffset]
  | cons field rest ih =>
      simp [encodePlacedFields, placedFieldBits, encodeAtOffset, ih,
        Nat.add_assoc]

/--
A selected field is recovered from a concrete shared ByteArray after any
finite collection of disjoint higher and lower fields has been composed into
the same segment. This is the ByteArray bridge for the packed-sides theorem.
-/
theorem byte_array_composed_field_round_trip
    (octetCount : Nat) (higher lower : List PlacedField)
    (offset width value : Nat)
    (hvalue : value < 2 ^ width)
    (hlower : PackedBelow lower offset)
    (hhigher : FieldsAbove higher (offset + width))
    (hfieldFits : offset + width ≤ octetCount * 8)
    (hwireFits :
      encodePlacedFields higher + encodeAtOffset offset value +
        encodePlacedFields lower < 256 ^ octetCount) :
    decodePlacedFieldByteArray octetCount offset width
      (encodePlacedFieldsByteArray octetCount
        (higher ++ ({ offset := offset, width := width, value := value } :: lower))) =
      some value := by
  have hcompose := encode_placed_fields_split higher lower offset width value
  have hbuffer := byte_array_composed_segment_round_trip octetCount
    (higher ++ ({ offset := offset, width := width, value := value } :: lower))
    (by simpa [hcompose] using hwireFits)
  have hextract := decode_field_from_packed_sides
    higher lower offset width value hvalue hlower hhigher
  have _hfieldFits := hfieldFits
  unfold decodePlacedFieldByteArray
  rw [hbuffer]
  simpa [hcompose] using congrArg (fun decoded => some (decodeAtOffset offset width decoded))
    (show encodePlacedFields
        (higher ++ ({ offset := offset, width := width, value := value } :: lower)) =
        encodePlacedFields higher + encodeAtOffset offset value +
          encodePlacedFields lower by exact hcompose) |>.trans (by
            simp [hextract])

/--
Translate a one-based (octet, MSB) descriptor coordinate into the
least-significant-bit offset used by PlacedField and decodeAtOffset.
-/
def descriptorLsbOffset
    (octetCount octet msb width : Nat) : Nat :=
  octetCount * 8 - (descriptorBitOffset octet msb + width)

/--
The descriptor-to-integer coordinate transform stays within the segment
whenever the declared field ends within the segment.
-/
theorem descriptor_lsb_offset_fits
    (octetCount octet msb width : Nat)
    (hoctet : 1 ≤ octet) (hmsb : 1 ≤ msb) (hmsb8 : msb ≤ 8)
    (hfit : descriptorBitOffset octet msb + width ≤ octetCount * 8) :
    descriptorLsbOffset octetCount octet msb width + width ≤
      octetCount * 8 := by
  unfold descriptorLsbOffset
  omega

#print axioms byte_array_composed_segment_round_trip
#print axioms encode_placed_fields_split
#print axioms byte_array_composed_field_round_trip
#print axioms descriptor_lsb_offset_fits

end PlacementProof
