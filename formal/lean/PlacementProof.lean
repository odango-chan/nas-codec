import Lean.Elab.Tactic.Omega

namespace PlacementProof

/-- A field occupies a half-open interval of segment-relative bits. -/
structure FieldRange where
  start : Nat
  width : Nat
  deriving DecidableEq, Repr

def owns (field : FieldRange) (bit : Nat) : Prop :=
  field.start ≤ bit ∧ bit < field.start + field.width

/-- Every bit below the segment length is covered by some declared field. -/
def Covers (fields : List FieldRange) (length : Nat) : Prop :=
  ∀ bit, bit < length → ∃ field, field ∈ fields ∧ owns field bit

/-- Distinct declared fields may not claim the same bit. -/
def PairwiseDisjoint (fields : List FieldRange) : Prop :=
  ∀ left, left ∈ fields →
    ∀ right, right ∈ fields →
      left ≠ right →
        ∀ bit, owns left bit → owns right bit → False

/--
If the declared ranges cover the segment and are pairwise disjoint,
every in-range bit has exactly one owner.
-/
theorem segment_has_unique_owner
    (fields : List FieldRange) (length : Nat)
    (hcover : Covers fields length)
    (hdisjoint : PairwiseDisjoint fields) :
    ∀ bit, bit < length →
      ∃ field, field ∈ fields ∧ owns field bit ∧
        ∀ other, other ∈ fields → owns other bit → other = field := by
  intro bit hbit
  obtain ⟨field, hmem, howns⟩ := hcover bit hbit
  refine ⟨field, hmem, howns, ?_⟩
  intro other hotherMem hotherOwns
  by_cases hEq : other = field
  · exact hEq
  · have hNe : field ≠ other := fun h => hEq h.symm
    exact False.elim (hdisjoint field hmem other hotherMem hNe bit howns hotherOwns)

/-- A field value is represented modulo the range of its declared bit width. -/
def encodeField (width value : Nat) : Fin (2 ^ width) :=
  ⟨value % (2 ^ width), Nat.mod_lt _ (Nat.pow_pos (by decide : 0 < 2))⟩

/-- Decoding a field returns its represented natural-number value. -/
def decodeField {width : Nat} (value : Fin (2 ^ width)) : Nat :=
  value.val

/--
Field-level round trip: a value inside the declared width is recovered exactly.
This is a kernel-checked theorem; it does not yet prove whole-segment execution.
-/
theorem decode_encode_field
    (width value : Nat) (hvalue : value < 2 ^ width) :
    decodeField (encodeField width value) = value := by
  unfold decodeField encodeField
  exact Nat.mod_eq_of_lt hvalue


/-- Concrete 8-bit segment layout: 3 high bits, 2 middle bits, 3 low bits. -/
def packSegment (a b c : Nat) : Nat :=
  a * 32 + b * 8 + c

def unpackA (wire : Nat) : Nat := wire / 32
def unpackB (wire : Nat) : Nat := wire / 8 % 4
def unpackC (wire : Nat) : Nat := wire % 8

/--
Packing and unpacking the 3|2|3 layout recovers every field exactly.
The lower fields are bounded to their declared widths; the high field is
recovered exactly for every natural-number value.
-/
theorem segment_3_2_3_round_trip
    (a b c : Nat)
    (hb : b < 4) (hc : c < 8) :
    unpackA (packSegment a b c) = a ∧
    unpackB (packSegment a b c) = b ∧
    unpackC (packSegment a b c) = c := by
  unfold unpackA unpackB unpackC packSegment
  omega

/-- Every valid 3|2|3 segment is representable in one octet. -/
theorem segment_3_2_3_fits_octet
    (a b c : Nat)
    (ha : a < 8) (hb : b < 4) (hc : c < 8) :
    packSegment a b c < 256 := by
  unfold packSegment
  omega


/-- Checked field encoding rejects values that do not fit the declared width. -/
def encodeFieldChecked (width value : Nat) : Option (Fin (2 ^ width)) :=
  if h : value < 2 ^ width then
    some ⟨value, h⟩
  else
    none

/-- Every in-range value is accepted by checked field encoding. -/
theorem checked_field_encode_accepts_valid
    (width value : Nat) (hvalue : value < 2 ^ width) :
    encodeFieldChecked width value = some ⟨value, hvalue⟩ := by
  simp [encodeFieldChecked, hvalue]

/-- Every out-of-range value is rejected rather than silently truncated. -/
theorem checked_field_encode_rejects_invalid
    (width value : Nat) (hvalue : ¬ value < 2 ^ width) :
    encodeFieldChecked width value = none := by
  simp [encodeFieldChecked, hvalue]

/-- Decoding an accepted checked field returns the original value. -/
theorem checked_field_round_trip
    (width value : Nat) (hvalue : value < 2 ^ width) :
    (encodeFieldChecked width value).map Fin.val = some value := by
  simp [encodeFieldChecked, hvalue]


/-- Encode a natural-number segment as a fixed number of little-endian octets. -/
def encodeOctets : Nat → Nat → List Nat
  | 0, _ => []
  | count + 1, value =>
      value % 256 :: encodeOctets count (value / 256)

/-- Decode little-endian octets into their natural-number segment value. -/
def decodeOctets : List Nat → Nat
  | [] => 0
  | octet :: rest => octet + 256 * decodeOctets rest

/-- Every octet emitted by the fixed-width encoder is in the byte domain. -/
theorem encode_octets_byte_bounds (count value : Nat) :
    ∀ octet, octet ∈ encodeOctets count value → octet < 256 := by
  induction count generalizing value with
  | zero =>
      simp [encodeOctets]
  | succ count ih =>
      intro octet hmem
      simp only [encodeOctets, List.mem_cons] at hmem
      rcases hmem with hhead | htail
      · subst octet
        exact Nat.mod_lt _ (by decide)
      · exact ih (value / 256) octet htail

/-- The little-endian octet sequence has exactly the requested byte length. -/
theorem encode_octets_length (count value : Nat) :
    (encodeOctets count value).length = count := by
  induction count generalizing value with
  | zero => rfl
  | succ count ih => simp [encodeOctets, ih]

/--
For any segment value fitting in the requested number of octets,
decoding its little-endian representation reconstructs it exactly.
This is the first multi-byte whole-segment round-trip theorem.
-/
theorem decode_encode_octets
    (count value : Nat) (hvalue : value < 256 ^ count) :
    decodeOctets (encodeOctets count value) = value := by
  induction count generalizing value with
  | zero =>
      have hzero : value = 0 := by simpa using hvalue
      simp [encodeOctets, decodeOctets, hzero]
  | succ count ih =>
      have hquotient : value / 256 < 256 ^ count := by
        apply (Nat.div_lt_iff_lt_mul (by decide : 0 < 256)).2
        simpa [Nat.pow_succ, Nat.mul_comm] using hvalue
      have htail := ih (value / 256) hquotient
      simp only [encodeOctets, decodeOctets]
      rw [htail]
      have hsplit := Nat.mod_add_div value 256
      omega

/--
Every fixed-length list of valid octets is the canonical little-endian
representation of its decoded value. This is the reverse direction of the
multi-octet list round trip.
-/
theorem encode_decode_octets
    (octets : List Nat)
    (hvalid : ∀ octet, octet ∈ octets → octet < 256) :
    encodeOctets octets.length (decodeOctets octets) = octets := by
  induction octets with
  | nil =>
      simp [encodeOctets, decodeOctets]
  | cons octet rest ih =>
      have hoctet := hvalid octet (by simp)
      have hrest : ∀ item, item ∈ rest → item < 256 := by
        intro item hmem
        exact hvalid item (by simp [hmem])
      have htail := ih hrest
      have hmod : (octet + 256 * decodeOctets rest) % 256 = octet := by
        rw [Nat.add_mod]
        simp [Nat.mod_eq_of_lt hoctet]
      have hdiv :
          (octet + 256 * decodeOctets rest) / 256 =
            decodeOctets rest := by
        apply Nat.div_eq_of_lt_le <;> omega
      simp only [List.length_cons, decodeOctets, encodeOctets]
      rw [hmod, hdiv, htail]

/-- Materialize a fixed-width little-endian octet list as a Lean ByteArray. -/
def encodeOctetsByteArray (count value : Nat) : ByteArray :=
  ByteArray.mk ((encodeOctets count value).toArray.map UInt8.ofNat)

/-- Decode a ByteArray only when it has the expected fixed segment length. -/
def decodeOctetsByteArray (count : Nat) (bytes : ByteArray) : Option Nat :=
  if bytes.data.size = count then
    some (decodeOctets (bytes.data.toList.map UInt8.toNat))
  else
    none

/--
The concrete ByteArray representation preserves every segment value that
fits the requested fixed number of little-endian octets.
-/
theorem byte_array_multi_octet_round_trip
    (count value : Nat) (hvalue : value < 256 ^ count) :
    decodeOctetsByteArray count (encodeOctetsByteArray count value) =
      some value := by
  have hbytes := decode_encode_octets count value hvalue
  have hmap :
      List.map UInt8.toNat (List.map UInt8.ofNat (encodeOctets count value)) =
        encodeOctets count value := by
    induction count generalizing value with
    | zero => rfl
    | succ count ih =>
        have hquotient : value / 256 < 256 ^ count := by
          apply (Nat.div_lt_iff_lt_mul (by decide : 0 < 256)).2
          simpa [Nat.pow_succ, Nat.mul_comm] using hvalue
        have htail := decode_encode_octets count (value / 256) hquotient
        have htailMap := ih (value / 256) hquotient htail
        simp [encodeOctets, htailMap, Nat.mod_mod]
  simp [decodeOctetsByteArray, encodeOctetsByteArray,
    encode_octets_length, hbytes, hmap, List.map_map, Function.comp_def]

/--
The Go wire primitive reads and writes field values most-significant-bit first
across octets. For octet-aligned segments, this is the corresponding
big-endian natural-number representation.
-/
def encodeBigEndianOctets (count value : Nat) : List Nat :=
  (encodeOctets count value).reverse

/-- Decode a big-endian octet sequence into its natural-number value. -/
def decodeBigEndianOctets (octets : List Nat) : Nat :=
  decodeOctets octets.reverse

/-- Big-endian octet encoding decodes to the original in-range value. -/
theorem decode_encode_big_endian_octets
    (count value : Nat) (hvalue : value < 256 ^ count) :
    decodeBigEndianOctets (encodeBigEndianOctets count value) = value := by
  simp [decodeBigEndianOctets, encodeBigEndianOctets,
    List.reverse_reverse, decode_encode_octets count value hvalue]

/-- Every valid fixed-length octet sequence is preserved by big-endian re-encoding. -/
theorem encode_decode_big_endian_octets
    (octets : List Nat)
    (hvalid : ∀ octet, octet ∈ octets → octet < 256) :
    encodeBigEndianOctets octets.length (decodeBigEndianOctets octets) =
      octets := by
  have hvalidRev : ∀ octet, octet ∈ octets.reverse → octet < 256 := by
    intro octet hmem
    exact hvalid octet (by simpa using hmem)
  have h := encode_decode_octets octets.reverse hvalidRev
  simpa [encodeBigEndianOctets, decodeBigEndianOctets,
    List.reverse_reverse] using congrArg List.reverse h

/-- Number of octets needed to hold a field of the requested bit width. -/
def bitFieldOctetCount (width : Nat) : Nat :=
  (width + 7) / 8

/-- Low-order zero padding needed to align a field to the final octet boundary. -/
def bitFieldPadding (width : Nat) : Nat :=
  bitFieldOctetCount width * 8 - width

/--
Encode a field exactly as the Go writeBitsAt primitive does when the field
starts at bit offset zero: field bits are most-significant-bit first and any
unused low bits in the final octet remain zero.
-/
def encodeMSBFieldOctets (width value : Nat) : List Nat :=
  encodeBigEndianOctets (bitFieldOctetCount width)
    (value * 2 ^ bitFieldPadding width)

/-- Read the first width MSB-first bits from an octet sequence. -/
def decodeMSBFieldOctets (width : Nat) (octets : List Nat) : Option Nat :=
  if octets.length = bitFieldOctetCount width then
    some (decodeBigEndianOctets octets / 2 ^ bitFieldPadding width)
  else
    none

/--
The MSB-first byte representation round-trips every value that fits the
declared bit width, including widths that are not multiples of eight.
-/
theorem decode_encode_msb_field_octets
    (width value : Nat) (hvalue : value < 2 ^ width) :
    decodeMSBFieldOctets width (encodeMSBFieldOctets width value) =
      some value := by
  let count := bitFieldOctetCount width
  let padding := bitFieldPadding width
  have hpad : width + padding = 8 * count := by
    dsimp [padding, count, bitFieldPadding, bitFieldOctetCount]
    omega
  have hpower :
      2 ^ width * 2 ^ padding = 256 ^ count := by
    calc
      2 ^ width * 2 ^ padding = 2 ^ (width + padding) := by
        rw [Nat.pow_add]
      _ = 2 ^ (8 * count) := by rw [hpad]
      _ = (2 ^ 8) ^ count := by rw [Nat.pow_mul]
      _ = 256 ^ count := by
        rw [show 2 ^ 8 = 256 by decide]
  have hscaled : value * 2 ^ padding < 256 ^ count := by
    calc
      value * 2 ^ padding < 2 ^ width * 2 ^ padding :=
        Nat.mul_lt_mul_of_pos_right hvalue (Nat.pow_pos (by decide))
      _ = 256 ^ count := hpower
  have hround := decode_encode_big_endian_octets count
    (value * 2 ^ padding) hscaled
  have hlength :
      (encodeMSBFieldOctets width value).length = count := by
    simp [encodeMSBFieldOctets, encodeBigEndianOctets, count,
      bitFieldOctetCount, encode_octets_length]
  let scale := 2 ^ padding
  have hscale : 0 < scale := by
    dsimp [scale]
    exact Nat.pow_pos (by decide)
  have hdivide : value * scale / scale = value := by
    apply Nat.div_eq_of_lt_le
    · omega
    · exact Nat.mul_lt_mul_of_pos_right (Nat.lt_succ_self value) hscale
  have hencoded :
      decodeBigEndianOctets (encodeMSBFieldOctets width value) =
        value * 2 ^ padding := by
    simpa [encodeMSBFieldOctets, count, padding] using hround
  have hlength' :
      (encodeMSBFieldOctets width value).length =
        bitFieldOctetCount width := by
    simpa [count] using hlength
  simp [decodeMSBFieldOctets, hlength', hencoded, padding, scale, hdivide]

/--
UInt8 conversion preserves a list of natural-number octets when every entry
is in the byte domain.
-/
theorem uint8_octet_list_round_trip
    (octets : List Nat)
    (hvalid : ∀ octet, octet ∈ octets → octet < 256) :
    List.map UInt8.toNat (List.map UInt8.ofNat octets) = octets := by
  induction octets with
  | nil => rfl
  | cons octet rest ih =>
      have hoctet := hvalid octet (by simp)
      have hrest : ∀ item, item ∈ rest → item < 256 := by
        intro item hmem
        exact hvalid item (by simp [hmem])
      simp [ih hrest, Nat.mod_eq_of_lt hoctet]

/-- Materialize the Go-aligned MSB-first field encoding as a Lean ByteArray. -/
def encodeMSBFieldByteArray (width value : Nat) : ByteArray :=
  ByteArray.mk ((encodeMSBFieldOctets width value).toArray.map UInt8.ofNat)

/-- Decode a Lean ByteArray using the Go-aligned MSB-first field model. -/
def decodeMSBFieldByteArray (width : Nat) (bytes : ByteArray) : Option Nat :=
  decodeMSBFieldOctets width (bytes.data.toList.map UInt8.toNat)

/--
The arbitrary-width MSB-first field round trip also holds through the
concrete Lean ByteArray representation.
-/
theorem byte_array_msb_field_round_trip
    (width value : Nat) (hvalue : value < 2 ^ width) :
    decodeMSBFieldByteArray width (encodeMSBFieldByteArray width value) =
      some value := by
  have hvalid :
      ∀ octet, octet ∈ encodeMSBFieldOctets width value → octet < 256 := by
    intro octet hmem
    apply encode_octets_byte_bounds (bitFieldOctetCount width)
      (value * 2 ^ bitFieldPadding width) octet
    simpa [encodeMSBFieldOctets, encodeBigEndianOctets] using hmem
  have hmap := uint8_octet_list_round_trip
    (encodeMSBFieldOctets width value) hvalid
  simp [decodeMSBFieldByteArray, encodeMSBFieldByteArray,
    decode_encode_msb_field_octets width value hvalue, hmap]

/-- Translate the Go descriptor coordinate pair to a zero-based MSB bit offset. -/
def descriptorBitOffset (octet msb : Nat) : Nat :=
  (octet - 1) * 8 + (8 - msb)

/-- A valid descriptor coordinate starts inside its declared octet. -/
theorem descriptor_bit_offset_inside_octet
    (octet msb : Nat) (hoctet : 1 ≤ octet)
    (hmsb : 1 ≤ msb) (hmsb8 : msb ≤ 8) :
    descriptorBitOffset octet msb < octet * 8 := by
  unfold descriptorBitOffset
  omega

/-- Number of low-order zero bits after a field in a fixed-size segment. -/
def fieldTailPadding (octetCount start width : Nat) : Nat :=
  octetCount * 8 - (start + width)

/-- Encode one field at an arbitrary zero-based MSB-first segment offset. -/
def encodeMSBFieldAtOffsetOctets
    (octetCount start width value : Nat) : List Nat :=
  encodeBigEndianOctets octetCount
    (value * 2 ^ fieldTailPadding octetCount start width)

/-- Decode one field at an arbitrary zero-based MSB-first segment offset. -/
def decodeMSBFieldAtOffsetOctets
    (octetCount start width : Nat) (octets : List Nat) : Option Nat :=
  if octets.length = octetCount then
    some (decodeBigEndianOctets octets /
      2 ^ fieldTailPadding octetCount start width)
  else
    none

/--
An in-range field at any bit offset round-trips through a fixed-size
MSB-first segment buffer, provided the field fits in that buffer.
-/
theorem decode_encode_msb_field_at_offset
    (octetCount start width value : Nat)
    (hfit : start + width ≤ octetCount * 8)
    (hvalue : value < 2 ^ width) :
    decodeMSBFieldAtOffsetOctets octetCount start width
      (encodeMSBFieldAtOffsetOctets octetCount start width value) =
      some value := by
  let padding := fieldTailPadding octetCount start width
  have hpad : width + padding ≤ 8 * octetCount := by
    dsimp [padding, fieldTailPadding]
    omega
  have hpower :
      2 ^ width * 2 ^ padding ≤ 256 ^ octetCount := by
    calc
      2 ^ width * 2 ^ padding = 2 ^ (width + padding) := by
        rw [Nat.pow_add]
      _ ≤ 2 ^ (8 * octetCount) :=
        Nat.pow_le_pow_right (by decide) hpad
      _ = 256 ^ octetCount := by
        rw [Nat.pow_mul]
  have hscaled :
      value * 2 ^ padding < 256 ^ octetCount := by
    calc
      value * 2 ^ padding < 2 ^ width * 2 ^ padding :=
        Nat.mul_lt_mul_of_pos_right hvalue (Nat.pow_pos (by decide))
      _ ≤ 256 ^ octetCount := hpower
  have hround := decode_encode_big_endian_octets octetCount
    (value * 2 ^ padding) hscaled
  let scale := 2 ^ padding
  have hscale : 0 < scale := by
    dsimp [scale]
    exact Nat.pow_pos (by decide)
  have hdivide : value * scale / scale = value := by
    apply Nat.div_eq_of_lt_le
    · omega
    · exact Nat.mul_lt_mul_of_pos_right (Nat.lt_succ_self value) hscale
  have hlength :
      (encodeMSBFieldAtOffsetOctets octetCount start width value).length =
        octetCount := by
    simp [encodeMSBFieldAtOffsetOctets, encodeBigEndianOctets,
      encode_octets_length]
  have hencoded :
      decodeBigEndianOctets
        (encodeMSBFieldAtOffsetOctets octetCount start width value) =
        value * 2 ^ padding := by
    simpa [encodeMSBFieldAtOffsetOctets, padding, fieldTailPadding] using hround
  have hencoded' :
      decodeBigEndianOctets
        (encodeMSBFieldAtOffsetOctets octetCount start width value) =
        value * 2 ^ fieldTailPadding octetCount start width := by
    simpa [padding, fieldTailPadding] using hencoded
  have hdivide' :
      value * 2 ^ fieldTailPadding octetCount start width /
        2 ^ fieldTailPadding octetCount start width = value := by
    simpa [scale, padding, fieldTailPadding] using hdivide
  simp only [decodeMSBFieldAtOffsetOctets, if_pos hlength]
  rw [hencoded', hdivide']

/-- Materialize an arbitrary-offset MSB-first field as a Lean ByteArray. -/
def encodeMSBFieldAtOffsetByteArray
    (octetCount start width value : Nat) : ByteArray :=
  ByteArray.mk
    ((encodeMSBFieldAtOffsetOctets octetCount start width value).toArray.map
      UInt8.ofNat)

/-- Decode an arbitrary-offset MSB-first field from a Lean ByteArray. -/
def decodeMSBFieldAtOffsetByteArray
    (octetCount start width : Nat) (bytes : ByteArray) : Option Nat :=
  decodeMSBFieldAtOffsetOctets octetCount start width
    (bytes.data.toList.map UInt8.toNat)

/--
The arbitrary-offset field theorem also holds over a concrete Lean ByteArray,
including UInt8 conversion and the fixed segment length.
-/
theorem byte_array_msb_field_at_offset_round_trip
    (octetCount start width value : Nat)
    (hfit : start + width ≤ octetCount * 8)
    (hvalue : value < 2 ^ width) :
    decodeMSBFieldAtOffsetByteArray octetCount start width
      (encodeMSBFieldAtOffsetByteArray octetCount start width value) =
      some value := by
  have hvalid :
      ∀ octet,
        octet ∈ encodeMSBFieldAtOffsetOctets octetCount start width value →
          octet < 256 := by
    intro octet hmem
    apply encode_octets_byte_bounds octetCount
      (value * 2 ^ fieldTailPadding octetCount start width) octet
    simpa [encodeMSBFieldAtOffsetOctets, encodeBigEndianOctets] using hmem
  have hmap := uint8_octet_list_round_trip
    (encodeMSBFieldAtOffsetOctets octetCount start width value) hvalid
  simp [decodeMSBFieldAtOffsetByteArray, encodeMSBFieldAtOffsetByteArray,
    decode_encode_msb_field_at_offset octetCount start width value hfit hvalue,
    hmap]

/-- Apply the segment theorem at the exact descriptor octet/MSB coordinate. -/
theorem descriptor_coordinate_field_round_trip
    (octetCount octet msb width value : Nat)
    (hoctet : 1 ≤ octet) (hmsb : 1 ≤ msb) (hmsb8 : msb ≤ 8)
    (hfit :
      descriptorBitOffset octet msb + width ≤ octetCount * 8)
    (hvalue : value < 2 ^ width) :
    decodeMSBFieldAtOffsetOctets octetCount
      (descriptorBitOffset octet msb) width
      (encodeMSBFieldAtOffsetOctets octetCount
        (descriptorBitOffset octet msb) width value) = some value := by
  exact decode_encode_msb_field_at_offset octetCount
    (descriptorBitOffset octet msb) width value hfit hvalue

/-- Convert one bounded octet into an actual Lean ByteArray value. -/
def encodeOctetByteArray (wire : Fin 256) : ByteArray :=
  ByteArray.mk #[UInt8.ofNat wire.val]

/-- Decode exactly one byte; byte arrays of other lengths are rejected. -/
def decodeOctetByteArray (bytes : ByteArray) : Option Nat :=
  if bytes.data.size == 1 then
    (bytes.data[0]?).map UInt8.toNat
  else
    none

/-- A one-octet ByteArray round trip preserves every 8-bit value. -/
theorem byte_array_octet_round_trip (wire : Fin 256) :
    decodeOctetByteArray (encodeOctetByteArray wire) = some wire.val := by
  simp [decodeOctetByteArray, encodeOctetByteArray]

/-- ByteArray decoding rejects empty input. -/
theorem byte_array_rejects_empty :
    decodeOctetByteArray (ByteArray.mk #[]) = none := by
  simp [decodeOctetByteArray]


/-- Place a field value at an arbitrary bit offset in a natural-number segment. -/
def encodeAtOffset (offset value : Nat) : Nat :=
  value * 2 ^ offset

/-- Extract a field at an arbitrary bit offset and declared width. -/
def decodeAtOffset (offset width wire : Nat) : Nat :=
  wire / 2 ^ offset % 2 ^ width

/--
Generic single-field round trip for every offset and width.
The value must fit the declared width; lower bits are reserved for earlier
fields and are not part of this isolated field model.
-/
theorem decode_encode_at_offset
    (offset width value : Nat)
    (hvalue : value < 2 ^ width) :
    decodeAtOffset offset width (encodeAtOffset offset value) = value := by
  unfold decodeAtOffset encodeAtOffset
  have hscale : 0 < 2 ^ offset := Nat.pow_pos (by decide : 0 < 2)
  have hdiv : value * 2 ^ offset / 2 ^ offset = value := by
    simpa [Nat.mul_comm] using
      (Nat.mul_div_cancel_left value hscale : 2 ^ offset * value / 2 ^ offset = value)
  rw [hdiv, Nat.mod_eq_of_lt hvalue]

/--
A lower field whose bit range ends at or before the selected field's offset
does not change the selected field's decoded value.
-/
theorem decode_at_offset_ignores_lower_field
    (offset width lowerOffset lowerWidth value lowerValue : Nat)
    (hvalue : value < 2 ^ width)
    (hlower : lowerValue < 2 ^ lowerWidth)
    (hdisjoint : lowerOffset + lowerWidth <= offset) :
    decodeAtOffset offset width
      (encodeAtOffset offset value +
        encodeAtOffset lowerOffset lowerValue) = value := by
  unfold decodeAtOffset encodeAtOffset
  let scale := 2 ^ offset
  have hscale : 0 < scale := Nat.pow_pos (by decide : 0 < 2)
  have hlower_product :
      lowerValue * 2 ^ lowerOffset <
        2 ^ lowerWidth * 2 ^ lowerOffset :=
    Nat.mul_lt_mul_of_pos_right hlower (Nat.pow_pos (by decide : 0 < 2))
  have hpow :
      2 ^ lowerWidth * 2 ^ lowerOffset =
        2 ^ (lowerOffset + lowerWidth) := by
    rw [Nat.pow_add, Nat.mul_comm]
  have hpow_le :
      2 ^ (lowerOffset + lowerWidth) <= 2 ^ offset :=
    Nat.pow_le_pow_right (by decide : 1 <= 2) hdisjoint
  have hlower_small : lowerValue * 2 ^ lowerOffset < scale := by
    calc
      lowerValue * 2 ^ lowerOffset <
          2 ^ lowerWidth * 2 ^ lowerOffset := hlower_product
      _ = 2 ^ (lowerOffset + lowerWidth) := hpow
      _ <= 2 ^ offset := hpow_le
  have hdiv :
      (value * scale + lowerValue * 2 ^ lowerOffset) / scale = value := by
    apply (Nat.div_eq_iff hscale).2
    constructor <;> omega
  rw [show (value * 2 ^ offset + lowerValue * 2 ^ lowerOffset) /
      2 ^ offset = value by simpa [scale] using hdiv]
  exact Nat.mod_eq_of_lt hvalue

/--
Adding any multiple of the selected field's modulus at the same bit offset
does not change the selected field's decoded value. This abstracts the
contribution of one or more fields placed entirely above the selected field.
-/
theorem decode_at_offset_ignores_width_multiple
    (offset width value multiple : Nat)
    (hvalue : value < 2 ^ width) :
    decodeAtOffset offset width
      (encodeAtOffset offset value +
        encodeAtOffset offset (multiple * 2 ^ width)) = value := by
  unfold decodeAtOffset encodeAtOffset
  have hscale : 0 < 2 ^ offset := Nat.pow_pos (by decide : 0 < 2)
  have hfactor :
      value * 2 ^ offset + (multiple * 2 ^ width) * 2 ^ offset =
        2 ^ offset * (value + multiple * 2 ^ width) := by
    calc
      value * 2 ^ offset + (multiple * 2 ^ width) * 2 ^ offset =
          (value + multiple * 2 ^ width) * 2 ^ offset := by
            rw [← Nat.add_mul]
      _ = 2 ^ offset * (value + multiple * 2 ^ width) := by
            rw [Nat.mul_comm]
  rw [hfactor]
  rw [Nat.mul_div_cancel_left (value + multiple * 2 ^ width) hscale]
  rw [Nat.add_mod]
  have hmultiple : 2 ^ width ∣ multiple * 2 ^ width := by
    exact ⟨multiple, by rw [Nat.mul_comm]⟩
  have hmod : multiple * 2 ^ width % 2 ^ width = 0 :=
    Nat.mod_eq_zero_of_dvd hmultiple
  simp [hmod, Nat.mod_eq_of_lt hvalue]

/--
A higher field whose start is exactly at the end of the selected field
does not change the selected field's decoded value. This is the first
compositional non-interference lemma for disjoint adjacent placements.
-/
theorem decode_at_offset_ignores_higher_field
    (offset width value higher : Nat)
    (hvalue : value < 2 ^ width) :
    decodeAtOffset offset width
      (encodeAtOffset offset value +
        encodeAtOffset (offset + width) higher) = value := by
  unfold decodeAtOffset encodeAtOffset
  have hscale : 0 < 2 ^ offset := Nat.pow_pos (by decide : 0 < 2)
  have hfactor :
      value * 2 ^ offset + higher * 2 ^ (offset + width) =
        2 ^ offset * (value + higher * 2 ^ width) := by
    rw [Nat.pow_add]
    calc
      value * 2 ^ offset + higher * (2 ^ offset * 2 ^ width) =
          value * 2 ^ offset + (higher * 2 ^ width) * 2 ^ offset := by
            congr 1
            rw [Nat.mul_comm (2 ^ offset) (2 ^ width), ← Nat.mul_assoc]
      _ = (value + higher * 2 ^ width) * 2 ^ offset := by
            rw [← Nat.add_mul]
      _ = 2 ^ offset * (value + higher * 2 ^ width) := by
            rw [Nat.mul_comm]
  rw [hfactor]
  rw [Nat.mul_div_cancel_left (value + higher * 2 ^ width) hscale]
  rw [Nat.add_mod]
  simp [Nat.mod_eq_of_lt hvalue]

/--
A higher field may begin after an arbitrary gap. If its occupied range
starts at or above the end of the selected field, its contribution is a
multiple of the selected field's modulus and cannot affect decoding.
-/
theorem decode_at_offset_ignores_higher_field_after_gap
    (offset width value higherOffset higherValue : Nat)
    (hvalue : value < 2 ^ width)
    (hdisjoint : offset + width <= higherOffset) :
    decodeAtOffset offset width
      (encodeAtOffset offset value +
        encodeAtOffset higherOffset higherValue) = value := by
  let delta := higherOffset - (offset + width)
  have hsplit : offset + width + delta = higherOffset := by
    dsimp [delta]
    omega
  have hfactor :
      higherValue * 2 ^ higherOffset =
        2 ^ offset * ((higherValue * 2 ^ delta) * 2 ^ width) := by
    rw [← hsplit, Nat.pow_add, Nat.pow_add]
    ac_rfl
  have hbase :=
    decode_at_offset_ignores_width_multiple
      offset width value (higherValue * 2 ^ delta) hvalue
  simpa [decodeAtOffset, encodeAtOffset, hfactor,
    Nat.mul_assoc, Nat.mul_comm, Nat.mul_left_comm] using hbase

/-- A concrete field value placed at an arbitrary bit offset. -/
structure PlacedField where
  offset : Nat
  width : Nat
  value : Nat
  deriving DecidableEq, Repr

/-- The numeric contribution of one placed field to its containing segment. -/
def placedFieldBits (field : PlacedField) : Nat :=
  field.value * 2 ^ field.offset

/-- Sum the contributions of a list of placed fields. -/
def encodePlacedFields : List PlacedField → Nat
  | [] => 0
  | field :: rest => placedFieldBits field + encodePlacedFields rest

/--
A high-to-low ordered field list. Each field fits its declared width, ends
within the enclosing limit, and every remaining field lies entirely below it.
This is a compositional layout discipline, not an assumption about arbitrary
unordered input lists.
-/
def PackedBelow : List PlacedField → Nat → Prop
  | [], _ => True
  | field :: rest, limit =>
      field.value < 2 ^ field.width ∧
      field.offset + field.width ≤ limit ∧
      PackedBelow rest field.offset

/--
Any packed field list contributes a value strictly below the enclosing
segment limit. The proof is by induction over the high-to-low field order.
-/
theorem packed_fields_fit_limit
    (fields : List PlacedField) (limit : Nat)
    (hpacked : PackedBelow fields limit) :
    encodePlacedFields fields < 2 ^ limit := by
  induction fields generalizing limit with
  | nil =>
      simpa [encodePlacedFields] using
        (Nat.pow_pos (by decide : 0 < 2) : 0 < 2 ^ limit)
  | cons field rest ih =>
      rcases hpacked with ⟨hvalue, hend, hrest⟩
      have hrestBound := ih field.offset hrest
      have hscale : 0 < 2 ^ field.offset :=
        Nat.pow_pos (by decide : 0 < 2)
      have hvalueStep :
          (field.value + 1) * 2 ^ field.offset ≤
            2 ^ field.width * 2 ^ field.offset := by
        apply Nat.mul_le_mul_right
        omega
      have hpow :
          2 ^ field.width * 2 ^ field.offset =
            2 ^ (field.offset + field.width) := by
        rw [Nat.pow_add, Nat.mul_comm]
      have hsegment :
          encodePlacedFields (field :: rest) <
            2 ^ (field.offset + field.width) := by
        unfold encodePlacedFields placedFieldBits
        calc
          field.value * 2 ^ field.offset +
              encodePlacedFields rest <
              field.value * 2 ^ field.offset + 2 ^ field.offset :=
                Nat.add_lt_add_left hrestBound _
          _ = (field.value + 1) * 2 ^ field.offset := by
                rw [Nat.add_mul, Nat.one_mul]
          _ ≤ 2 ^ field.width * 2 ^ field.offset := hvalueStep
          _ = 2 ^ (field.offset + field.width) := hpow
      exact Nat.lt_of_lt_of_le hsegment
        (Nat.pow_le_pow_right (by decide : 1 ≤ 2) hend)

/--
A bounded aggregate of lower bits and an aligned aggregate of higher bits
may coexist: neither changes the selected field after division and modulus.
The lower aggregate is represented by its exact numeric bound; the higher
aggregate is represented as a multiple of the selected field's modulus.
-/
theorem decode_at_offset_ignores_bounded_lower_and_width_multiple
    (offset width value lowerWire multiple : Nat)
    (hvalue : value < 2 ^ width)
    (hlower : lowerWire < 2 ^ offset) :
    decodeAtOffset offset width
      (encodeAtOffset offset value + lowerWire +
        encodeAtOffset offset (multiple * 2 ^ width)) = value := by
  unfold decodeAtOffset encodeAtOffset
  let scale := 2 ^ offset
  let modulus := 2 ^ width
  have hdiv :
      (value * scale + lowerWire + (multiple * modulus) * scale) /
        scale = value + multiple * modulus := by
    apply Nat.div_eq_of_lt_le
    · calc
        (value + multiple * modulus) * scale =
            value * scale + (multiple * modulus) * scale := by
              rw [Nat.add_mul]
        _ ≤ value * scale + lowerWire + (multiple * modulus) * scale := by
              omega
    · calc
        value * scale + lowerWire + (multiple * modulus) * scale =
            (value * scale + (multiple * modulus) * scale) + lowerWire := by
              omega
        _ < (value * scale + (multiple * modulus) * scale) + scale :=
              Nat.add_lt_add_left hlower _
        _ = (value + multiple * modulus + 1) * scale := by
              rw [Nat.add_mul, Nat.add_mul, Nat.one_mul]
  rw [show (value * scale + lowerWire + (multiple * modulus) * scale) /
      scale = value + multiple * modulus by simpa [scale, modulus] using hdiv]
  rw [Nat.add_mod]
  have hmultiple : modulus ∣ multiple * modulus := by
    exact ⟨multiple, by rw [Nat.mul_comm]⟩
  have hmod : multiple * modulus % modulus = 0 :=
    Nat.mod_eq_zero_of_dvd hmultiple
  simp [scale, modulus, hmod, Nat.mod_eq_of_lt hvalue]

/--
Two-sided compositional extraction: any lower contribution that fits below
the selected offset, together with any disjoint higher field (including a
gap), leaves the selected field unchanged.
-/
theorem decode_at_offset_ignores_bounded_lower_and_higher_field
    (offset width value lowerWire higherOffset higherValue : Nat)
    (hvalue : value < 2 ^ width)
    (hlower : lowerWire < 2 ^ offset)
    (hdisjoint : offset + width <= higherOffset) :
    decodeAtOffset offset width
      (encodeAtOffset offset value + lowerWire +
        encodeAtOffset higherOffset higherValue) = value := by
  let delta := higherOffset - (offset + width)
  have hsplit : offset + width + delta = higherOffset := by
    dsimp [delta]
    omega
  have hfactor :
      higherValue * 2 ^ higherOffset =
        2 ^ offset * ((higherValue * 2 ^ delta) * 2 ^ width) := by
    rw [← hsplit, Nat.pow_add, Nat.pow_add]
    ac_rfl
  have hbase :=
    decode_at_offset_ignores_bounded_lower_and_width_multiple
      offset width value lowerWire (higherValue * 2 ^ delta) hvalue hlower
  simpa [decodeAtOffset, encodeAtOffset, hfactor,
    Nat.mul_assoc, Nat.mul_comm, Nat.mul_left_comm] using hbase

/--
Every field in this list is valid and starts at or above the supplied
boundary. The predicate is intentionally independent of list ordering.
-/
def FieldsAbove (fields : List PlacedField) (boundary : Nat) : Prop :=
  ∀ field, field ∈ fields →
    boundary ≤ field.offset ∧ field.value < 2 ^ field.width

/--
The sum of any finite collection of valid fields wholly at or above a bit
boundary is an exact multiple of that boundary's power of two.
-/
theorem fields_above_are_boundary_multiple
    (fields : List PlacedField) (boundary : Nat)
    (habove : FieldsAbove fields boundary) :
    ∃ multiple, encodePlacedFields fields = multiple * 2 ^ boundary := by
  induction fields with
  | nil =>
      exact ⟨0, by simp [encodePlacedFields]⟩
  | cons field rest ih =>
      have hfield := habove field (by simp)
      have hrest : FieldsAbove rest boundary := by
        intro other hmem
        exact habove other (by simp [hmem])
      obtain ⟨multiple, hmultiple⟩ := ih hrest
      obtain ⟨hoffset, hwidth⟩ := hfield
      let delta := field.offset - boundary
      have hsplit : boundary + delta = field.offset := by
        dsimp [delta]
        omega
      have hfactor :
          field.value * 2 ^ field.offset =
            (field.value * 2 ^ delta) * 2 ^ boundary := by
        rw [← hsplit, Nat.pow_add]
        ac_rfl
      refine ⟨field.value * 2 ^ delta + multiple, ?_⟩
      simp only [encodePlacedFields, placedFieldBits]
      rw [hfactor, hmultiple, Nat.add_mul]

/--
A selected field can be recovered from an arbitrary finite list of valid
higher fields and an arbitrary packed lower suffix. No adjacency or fixed
number of fields is required.
-/
theorem decode_field_from_packed_sides
    (higher lower : List PlacedField)
    (offset width value : Nat)
    (hvalue : value < 2 ^ width)
    (hlower : PackedBelow lower offset)
    (hhigher : FieldsAbove higher (offset + width)) :
    decodeAtOffset offset width
      (encodePlacedFields higher +
        encodeAtOffset offset value +
        encodePlacedFields lower) = value := by
  obtain ⟨multiple, hmultiple⟩ :=
    fields_above_are_boundary_multiple higher (offset + width) hhigher
  have hlowerBound := packed_fields_fit_limit lower offset hlower
  have hpow :
      2 ^ (offset + width) = 2 ^ offset * 2 ^ width := by
    rw [Nat.pow_add]
  have hhigherFactor :
      encodePlacedFields higher =
        encodeAtOffset offset (multiple * 2 ^ width) := by
    calc
      encodePlacedFields higher = multiple * 2 ^ (offset + width) := hmultiple
      _ = (multiple * 2 ^ width) * 2 ^ offset := by
        rw [hpow]
        ac_rfl
      _ = encodeAtOffset offset (multiple * 2 ^ width) := rfl
  have hcore :=
    decode_at_offset_ignores_bounded_lower_and_width_multiple
      offset width value (encodePlacedFields lower) multiple
      hvalue hlowerBound
  unfold decodeAtOffset at hcore ⊢
  rw [hhigherFactor]
  simpa [encodeAtOffset, Nat.add_assoc, Nat.add_comm, Nat.add_left_comm]
    using hcore


/--
For a fixed selected field offset and width, two independently composed
valid layouts that encode to the same segment must assign the same value to
that field. Higher and lower fields may differ between the layouts.
-/
theorem selected_field_value_unique_of_equal_wire
    (higherA higherB lowerA lowerB : List PlacedField)
    (offset width valueA valueB : Nat)
    (hvalueA : valueA < 2 ^ width)
    (hvalueB : valueB < 2 ^ width)
    (hlowerA : PackedBelow lowerA offset)
    (hlowerB : PackedBelow lowerB offset)
    (hhigherA : FieldsAbove higherA (offset + width))
    (hhigherB : FieldsAbove higherB (offset + width))
    (hwire :
      encodePlacedFields higherA +
        encodeAtOffset offset valueA +
        encodePlacedFields lowerA =
      encodePlacedFields higherB +
        encodeAtOffset offset valueB +
        encodePlacedFields lowerB) :
    valueA = valueB := by
  have hdecodeA :=
    decode_field_from_packed_sides higherA lowerA offset width valueA
      hvalueA hlowerA hhigherA
  have hdecodeB :=
    decode_field_from_packed_sides higherB lowerB offset width valueB
      hvalueB hlowerB hhigherB
  have hdecodeWire := congrArg (decodeAtOffset offset width) hwire
  exact hdecodeA.symm.trans (hdecodeWire.trans hdecodeB)

/-- Two lists have the same field layout when corresponding offsets and widths agree. -/
def SameFieldLayout : List PlacedField → List PlacedField → Prop
  | [], [] => True
  | left :: leftRest, right :: rightRest =>
      left.offset = right.offset ∧
      left.width = right.width ∧
      SameFieldLayout leftRest rightRest
  | _, _ => False

/--
For a fixed ordered field layout, equal packed segment values imply equal
values at every corresponding field. The layout may contain any finite
number of fields and arbitrary gaps between fields.
-/
theorem packed_layout_values_unique
    (left right : List PlacedField) (limit : Nat)
    (hlayout : SameFieldLayout left right)
    (hleft : PackedBelow left limit)
    (hright : PackedBelow right limit)
    (hwire : encodePlacedFields left = encodePlacedFields right) :
    left.map PlacedField.value = right.map PlacedField.value := by
  induction left generalizing right limit with
  | nil =>
      cases right with
      | nil => rfl
      | cons field rest => cases hlayout
  | cons field leftRest ih =>
      cases right with
      | nil => cases hlayout
      | cons other rightRest =>
          rcases hlayout with ⟨hoffset, hwidth, htailLayout⟩
          rcases hleft with ⟨hvalue, hend, htailPacked⟩
          rcases hright with ⟨hotherValue, hotherEnd, hotherPacked⟩
          have hotherValue' : other.value < 2 ^ field.width := by
            simpa [hwidth] using hotherValue
          have hotherPacked' : PackedBelow rightRest field.offset := by
            simpa [hoffset] using hotherPacked
          have hwire' :
              encodeAtOffset field.offset field.value +
                  encodePlacedFields leftRest =
                encodeAtOffset field.offset other.value +
                  encodePlacedFields rightRest := by
            simpa [encodePlacedFields, placedFieldBits, encodeAtOffset,
              hoffset] using hwire
          have hselected :=
            selected_field_value_unique_of_equal_wire
              [] [] leftRest rightRest
              field.offset field.width field.value other.value
              hvalue hotherValue' htailPacked hotherPacked'
              (by simp [FieldsAbove]) (by simp [FieldsAbove])
              (by simpa [encodePlacedFields] using hwire')
          have hwire'' :
              field.value * 2 ^ field.offset +
                  encodePlacedFields leftRest =
                field.value * 2 ^ field.offset +
                  encodePlacedFields rightRest := by
            simpa [encodeAtOffset, hselected] using hwire'
          have htailWire : encodePlacedFields leftRest =
              encodePlacedFields rightRest :=
            Nat.add_left_cancel hwire''
          have htailValues :=
            ih rightRest field.offset htailLayout htailPacked
              hotherPacked' htailWire
          simp [hselected, htailValues]


#print axioms packed_fields_fit_limit
#print axioms fields_above_are_boundary_multiple
#print axioms decode_field_from_packed_sides
#print axioms selected_field_value_unique_of_equal_wire
#print axioms packed_layout_values_unique
#print axioms encode_octets_byte_bounds
#print axioms encode_octets_length
#print axioms decode_encode_octets
#print axioms encode_decode_octets
#print axioms decode_encode_big_endian_octets
#print axioms encode_decode_big_endian_octets
#print axioms decode_encode_msb_field_octets
#print axioms byte_array_msb_field_round_trip
#print axioms descriptor_bit_offset_inside_octet
#print axioms decode_encode_msb_field_at_offset
#print axioms byte_array_msb_field_at_offset_round_trip
#print axioms descriptor_coordinate_field_round_trip
#print axioms byte_array_multi_octet_round_trip
#print axioms segment_has_unique_owner
#print axioms decode_encode_field
#print axioms decode_encode_at_offset
#print axioms decode_at_offset_ignores_lower_field
#print axioms decode_at_offset_ignores_width_multiple
#print axioms decode_at_offset_ignores_higher_field
#print axioms decode_at_offset_ignores_higher_field_after_gap
#print axioms decode_at_offset_ignores_bounded_lower_and_width_multiple
#print axioms decode_at_offset_ignores_bounded_lower_and_higher_field
#print axioms checked_field_encode_accepts_valid
#print axioms checked_field_encode_rejects_invalid
#print axioms checked_field_round_trip

/-- The concrete segment encoding is injective over its valid field domain. -/
theorem segment_3_2_3_injective
    (a₁ b₁ c₁ a₂ b₂ c₂ : Nat)
    (hb₁ : b₁ < 4) (hc₁ : c₁ < 8)
    (hb₂ : b₂ < 4) (hc₂ : c₂ < 8)
    (heq : packSegment a₁ b₁ c₁ = packSegment a₂ b₂ c₂) :
    a₁ = a₂ ∧ b₁ = b₂ ∧ c₁ = c₂ := by
  have h₁ := segment_3_2_3_round_trip a₁ b₁ c₁ hb₁ hc₁
  have h₂ := segment_3_2_3_round_trip a₂ b₂ c₂ hb₂ hc₂
  have hA : unpackA (packSegment a₁ b₁ c₁) =
      unpackA (packSegment a₂ b₂ c₂) := congrArg unpackA heq
  have hB : unpackB (packSegment a₁ b₁ c₁) =
      unpackB (packSegment a₂ b₂ c₂) := congrArg unpackB heq
  have hC : unpackC (packSegment a₁ b₁ c₁) =
      unpackC (packSegment a₂ b₂ c₂) := congrArg unpackC heq
  exact ⟨h₁.1.symm.trans (hA.trans h₂.1),
    h₁.2.1.symm.trans (hB.trans h₂.2.1),
    h₁.2.2.symm.trans (hC.trans h₂.2.2)⟩


/-- Decoding any octet produces values within the declared 3|2|3 field widths. -/
theorem segment_3_2_3_decode_bounds
    (wire : Nat) (hwire : wire < 256) :
    unpackA wire < 8 ∧ unpackB wire < 4 ∧ unpackC wire < 8 := by
  unfold unpackA unpackB unpackC
  have hA : wire / 32 < 8 := by omega
  have hB : wire / 8 % 4 < 4 := Nat.mod_lt _ (by decide)
  have hC : wire % 8 < 8 := Nat.mod_lt _ (by decide)
  exact ⟨hA, hB, hC⟩

/--
The opposite round trip: every octet in the 8-bit domain is reconstructed
exactly after decoding its 3|2|3 fields and packing them again.
-/
theorem segment_3_2_3_decode_encode
    (wire : Nat) :
    packSegment (unpackA wire) (unpackB wire) (unpackC wire) = wire := by
  unfold packSegment unpackA unpackB unpackC
  omega

#print axioms segment_3_2_3_round_trip
#print axioms segment_3_2_3_fits_octet
#print axioms segment_3_2_3_injective
#print axioms segment_3_2_3_decode_bounds
#print axioms segment_3_2_3_decode_encode
#print axioms byte_array_octet_round_trip
#print axioms byte_array_rejects_empty

end PlacementProof
