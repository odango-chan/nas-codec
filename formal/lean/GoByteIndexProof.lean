import GoByteMaskProof

namespace PlacementProof

/--
The exact byte and intra-byte coordinates used by the Go loop:
  octetIndex = i / 8
  bitFromMSB = i % 8
-/
def goOctetIndex (i : Nat) : Nat := i / 8
def goBitFromMSB (i : Nat) : Nat := i % 8

/-- Quotient/remainder reconstruct the original stream bit index. -/
theorem go_byte_coordinate_reconstruct (i : Nat) :
    i = 8 * goOctetIndex i + goBitFromMSB i := by
  simp [goOctetIndex, goBitFromMSB]
  omega

/-- The intra-octet coordinate is always a valid MSB-relative byte index. -/
theorem go_byte_coordinate_in_range (i : Nat) :
    goBitFromMSB i < 8 := by
  simp [goBitFromMSB]
  omega

/-- The selected octet exists whenever the stream bit lies inside the byte array. -/
theorem go_byte_coordinate_octet_in_range
    (i octetCount : Nat) (hfit : i < octetCount * 8) :
    goOctetIndex i < octetCount := by
  simp [goOctetIndex]
  omega

/--
The stream view of a byte slice. Each stream position selects byte i/8 and
the MSB-relative bit 7-(i%8), exactly as the Go read/write loops do.
The list model is bounded by the slice's actual octet count.
-/
def goByteArrayBits (octets : List (BitVec 8)) : List Bool :=
  (List.range (octets.length * 8)).map fun i =>
    (octets.getD (i / 8) 0#8).getLsbD (7 - i % 8)

/-- A bit lookup before the end of a list is unaffected by appending a suffix. -/
theorem get_stream_bit_append_left
    (xs ys : List Bool) (index : Nat) (hfit : index < xs.length) :
    getStreamBit (xs ++ ys) index = getStreamBit xs index := by
  induction xs generalizing index with
  | nil => simp at hfit
  | cons head tail ih =>
      cases index with
      | zero => rfl
      | succ index =>
          simp only [List.length_cons] at hfit
          simp only [getStreamBit, List.cons_append]
          exact ih index (by omega)

/-- The appended final element is found at the original list length. -/
theorem get_stream_bit_append_singleton
    (xs : List Bool) (value : Bool) :
    getStreamBit (xs ++ [value]) xs.length = value := by
  induction xs with
  | nil => rfl
  | cons head tail ih =>
      simp [getStreamBit]

/-- Indexing a mapped finite range returns the mapped value at that index. -/
theorem get_stream_bit_map_range
    (f : Nat → Bool) (count index : Nat) (hfit : index < count) :
    getStreamBit ((List.range count).map f) index = f index := by
  induction count generalizing index with
  | zero => omega
  | succ count ih =>
      rw [List.range_succ, List.map_append]
      have hlen : ((List.range count).map f).length = count := by simp
      by_cases hlt : index < count
      · rw [get_stream_bit_append_left _ _ _ (by omega)]
        exact ih index hlt
      · have heq : index = count := by omega
        subst index
        simpa [hlen] using
          get_stream_bit_append_singleton ((List.range count).map f) (f count)

/--
For every in-range stream bit, the byte-list stream view selects the exact
byte and MSB-relative bit given by Go's quotient/remainder coordinates.
-/
theorem go_byte_array_stream_bit
    (octets : List (BitVec 8)) (index : Nat)
    (hfit : index < octets.length * 8) :
    getStreamBit (goByteArrayBits octets) index =
      (octets.getD (goOctetIndex index) 0#8).getLsbD
        (7 - goBitFromMSB index) := by
  unfold goByteArrayBits
  have hmap := get_stream_bit_map_range
    (fun i => (octets.getD (i / 8) 0#8).getLsbD (7 - i % 8))
    (octets.length * 8) index hfit
  simpa [goOctetIndex, goBitFromMSB] using hmap

/--
The source-bit mask used by Go writeBitsAt, represented at uint64 width.
The finite shift makes the Go shift-count precondition explicit.
-/
def goUint64Mask (shift : Fin 64) : BitVec 64 :=
  BitVec.twoPow 64 shift.val

/--
BitVec model of Go's source-bit test:
  value & (1 << shift) != 0
-/
def goUint64SourceBit (value : BitVec 64) (shift : Fin 64) : Bool :=
  decide ((value &&& goUint64Mask shift).toNat > 0)

/-- Go's uint64 mask test selects exactly the requested source bit. -/
theorem go_uint64_mask_extracts_source_bit
    (value : BitVec 64) (shift : Fin 64) :
    goUint64SourceBit value shift = value.getLsbD shift.val := by
  have hpow_lt : 2 ^ shift.val < 2 ^ 64 :=
    Nat.pow_lt_pow_right (by decide) shift.isLt
  have hpow_value :
      (BitVec.twoPow 64 shift.val).toNat = 2 ^ shift.val := by
    simp [BitVec.toNat_twoPow, Nat.mod_eq_of_lt hpow_lt]
  have hand := BitVec.and_twoPow value shift.val
  cases hbit : value.getLsbD shift.val with
  | false =>
      have hbitElem : value[shift.val] = false := by
        simpa [BitVec.getLsbD_eq_getElem shift.isLt] using hbit
      simp [goUint64SourceBit, goUint64Mask, hand, hbit, hbitElem, hpow_value]
  | true =>
      have hbitElem : value[shift.val] = true := by
        simpa [BitVec.getLsbD_eq_getElem shift.isLt] using hbit
      have hpow_pos : 0 < 2 ^ shift.val := Nat.pow_pos (by decide)
      simp [goUint64SourceBit, goUint64Mask, hand, hbit, hbitElem, hpow_value, hpow_pos]

#print axioms go_byte_coordinate_reconstruct
#print axioms go_byte_coordinate_in_range
#print axioms go_byte_coordinate_octet_in_range
#print axioms go_uint64_mask_extracts_source_bit
#print axioms get_stream_bit_map_range
#print axioms go_byte_array_stream_bit

end PlacementProof
