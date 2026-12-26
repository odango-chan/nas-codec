import GoByteIndexProof

namespace PlacementProof

/-- Lean UInt8 is a fixed-width model of Go byte, not a Go source semantics. -/
def goByteView (b : UInt8) : BitVec 8 := b.toBitVec

theorem go_uint8_view_roundtrip (b : UInt8) :
    UInt8.ofBitVec (goByteView b) = b := by
  cases b
  rfl

theorem go_uint8_view_reverse (b : BitVec 8) :
    goByteView (UInt8.ofBitVec b) = b := by
  rfl

/-- Pointwise representation of a byte slice, preserving its length. -/
def goUInt8SliceView (bs : List UInt8) : List (BitVec 8) :=
  bs.map goByteView

theorem go_uint8_slice_length (bs : List UInt8) :
    (goUInt8SliceView bs).length = bs.length := by
  simp [goUInt8SliceView]

theorem go_uint8_slice_roundtrip (bs : List UInt8) :
    (goUInt8SliceView bs).map UInt8.ofBitVec = bs := by
  induction bs with
  | nil => rfl
  | cons b bs ih =>
    simp [goUInt8SliceView] at ih ⊢
    exact ⟨go_uint8_view_roundtrip b, ih⟩

#print axioms go_uint8_view_roundtrip
#print axioms go_uint8_view_reverse
#print axioms go_uint8_slice_length
#print axioms go_uint8_slice_roundtrip

end PlacementProof
