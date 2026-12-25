import Std.Tactic
import GoBitLoopProof

namespace PlacementProof

/--
The mask used by Go writeBitsAt for a position counted from the most
significant bit of an octet: 1 << (7 - bitFromMSB).
The finite index makes the valid byte-position precondition explicit.
-/
def goByteMask (bitFromMSB : Fin 8) : BitVec 8 :=
  BitVec.ofNat 8 (2 ^ (7 - bitFromMSB.val))

/--
BitVec model of the exact Go byte update:
  if source bit is one: octet |= mask
  otherwise:            octet &^= mask
The Go mask's shift is represented by goByteMask.
-/
def goByteWriteBit
    (octet : BitVec 8) (bitFromMSB : Fin 8) (value : Bool) : BitVec 8 :=
  let mask := goByteMask bitFromMSB
  if value then octet ||| mask else octet &&& ~~~mask

/-- The Go byte mask update sets the selected MSB-relative bit to the source bit. -/
theorem go_byte_mask_sets_selected_bit
    (octet : BitVec 8) (bitFromMSB : Fin 8) (value : Bool) :
    (goByteWriteBit octet bitFromMSB value).getLsbD
        (7 - bitFromMSB.val) = value := by
  fin_cases bitFromMSB <;> simp [goByteWriteBit, goByteMask] <;> bv_decide

/--
The Go byte mask update preserves every non-selected bit in the same octet.
This is the single-octet counterpart of the stream-level neighboring-bit
invariant from Phase 2-A.
-/
theorem go_byte_mask_preserves_other_bits
    (octet : BitVec 8) (bitFromMSB otherFromMSB : Fin 8)
    (value : Bool) (hne : bitFromMSB ≠ otherFromMSB) :
    (goByteWriteBit octet bitFromMSB value).getLsbD
        (7 - otherFromMSB.val) =
      octet.getLsbD (7 - otherFromMSB.val) := by
  fin_cases bitFromMSB <;> fin_cases otherFromMSB <;>
    simp_all [goByteWriteBit, goByteMask] <;> bv_decide

/--
For every 8-bit octet and every valid MSB-relative position, the Go update
preserves the octet width. BitVec 8 makes overflow/truncation explicit.
-/
theorem go_byte_mask_preserves_width
    (octet : BitVec 8) (bitFromMSB : Fin 8) (value : Bool) :
    (goByteWriteBit octet bitFromMSB value).getWidth = 8 := by
  rfl

#print axioms go_byte_mask_sets_selected_bit
#print axioms go_byte_mask_preserves_other_bits
#print axioms go_byte_mask_preserves_width

end PlacementProof
