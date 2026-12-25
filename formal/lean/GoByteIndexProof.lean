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
  decide (value &&& goUint64Mask shift != 0#64)

/-- Go's uint64 mask test selects exactly the requested source bit. -/
theorem go_uint64_mask_extracts_source_bit
    (value : BitVec 64) (shift : Fin 64) :
    goUint64SourceBit value shift = value.getLsbD shift.val := by
  have hmask_nonzero : goUint64Mask shift ≠ 0#64 := by
    intro hzero
    have hbit := congrArg (fun x : BitVec 64 => x.getLsbD shift.val) hzero
    have h := BitVec.getLsbD_twoPow 64 shift.val shift.val
    simp [goUint64Mask, shift.isLt] at hbit
  by_cases hbit : value.getLsbD shift.val = true
  · have hand := BitVec.and_twoPow value shift.val
    simp [goUint64SourceBit, goUint64Mask, hand, hbit, hmask_nonzero]
  · have hand := BitVec.and_twoPow value shift.val
    simp [goUint64SourceBit, goUint64Mask, hand, hbit]

#print axioms go_byte_coordinate_reconstruct
#print axioms go_byte_coordinate_in_range
#print axioms go_byte_coordinate_octet_in_range
#print axioms go_uint64_mask_extracts_source_bit

end PlacementProof
