import PlacementProof

namespace PlacementProof

/--
A Boolean bit stream uses the same coordinate convention as Go's
readBitsAt/writeBitsAt: index zero is the most-significant bit of octet zero.
This is the loop-level state model; the byte-to-bit interpretation is made
explicit by bitAtByte below.
-/
def getStreamBit : List Bool → Nat → Bool
  | [], _ => false
  | bit :: _, 0 => bit
  | _ :: rest, index + 1 => getStreamBit rest index

/-- Replace one bit at a stream-relative index; out-of-range writes are no-ops. -/
def setStreamBit : List Bool → Nat → Bool → List Bool
  | [], _ , _ => []
  | _ :: rest, 0, bit => bit :: rest
  | current :: rest, index + 1, bit =>
      current :: setStreamBit rest index bit

theorem set_stream_bit_preserves_length
    (bits : List Bool) (index : Nat) (value : Bool) :
    (setStreamBit bits index value).length = bits.length := by
  induction bits generalizing index with
  | nil => simp [setStreamBit]
  | cons head tail ih =>
      cases index with
      | zero => simp [setStreamBit]
      | succ index => simp [setStreamBit, ih]

theorem get_stream_bit_after_set_same
    (bits : List Bool) (index : Nat) (value : Bool)
    (hfit : index < bits.length) :
    getStreamBit (setStreamBit bits index value) index = value := by
  induction bits generalizing index with
  | nil => simp at hfit
  | cons head tail ih =>
      cases index with
      | zero => simp [getStreamBit, setStreamBit]
      | succ index =>
          simp only [getStreamBit, setStreamBit]
          exact ih index (by simp at hfit; omega)

theorem get_stream_bit_after_set_other
    (bits : List Bool) (written read : Nat) (value : Bool)
    (hne : written ≠ read) :
    getStreamBit (setStreamBit bits written value) read =
      getStreamBit bits read := by
  induction bits generalizing written read with
  | nil => simp [getStreamBit, setStreamBit]
  | cons head tail ih =>
      cases written with
      | zero =>
          cases read with
          | zero => exact False.elim (hne rfl)
          | succ read => rfl
      | succ written =>
          cases read with
          | zero => rfl
          | succ read =>
              simp only [getStreamBit, setStreamBit]
              apply ih
              omega

/--
The writer loop visits bits from left to right. At each iteration it selects
the next most-significant source bit and updates exactly one destination bit.
This mirrors the control/data flow of Go writeBitsAt.
-/
def writeBitsLoop (bits : List Bool) (start width value : Nat) : List Bool :=
  match width with
  | 0 => bits
  | width + 1 =>
      let sourceBit := (value / 2 ^ width) % 2 == 1
      writeBitsLoop (setStreamBit bits start sourceBit)
        (start + 1) width value

/-- The bit sequence selected from a natural value, in MSB-first order. -/
def valueBitsMSB (width value : Nat) : List Bool :=
  match width with
  | 0 => []
  | width + 1 =>
      ((value / 2 ^ width) % 2 == 1) :: valueBitsMSB width value

/-- The reader loop visits the same destination coordinates in MSB-first order. -/
def readBitsLoop (bits : List Bool) (start width : Nat) : List Bool :=
  match width with
  | 0 => []
  | width + 1 =>
      getStreamBit bits start :: readBitsLoop bits (start + 1) width

/-- Later writer iterations cannot modify a bit strictly before their cursor. -/
theorem write_bits_loop_preserves_before
    (bits : List Bool) (start width value index : Nat)
    (hbefore : index < start) :
    getStreamBit (writeBitsLoop bits start width value) index =
      getStreamBit bits index := by
  induction width generalizing bits start with
  | zero => simp [writeBitsLoop]
  | succ width ih =>
      simp only [writeBitsLoop]
      rw [ih (setStreamBit bits start
        ((value / 2 ^ width) % 2 == 1)) (start + 1) (by omega)]
      exact get_stream_bit_after_set_other bits start index _ (by omega)

/-- A writer iteration preserves every bit at or after the end of its range. -/
theorem write_bits_loop_preserves_after
    (bits : List Bool) (start width value index : Nat)
    (hafter : start + width ≤ index) :
    getStreamBit (writeBitsLoop bits start width value) index =
      getStreamBit bits index := by
  induction width generalizing bits start with
  | zero => simp [writeBitsLoop]
  | succ width ih =>
      simp only [writeBitsLoop]
      rw [ih (setStreamBit bits start
        ((value / 2 ^ width) % 2 == 1)) (start + 1) (by omega)]
      exact get_stream_bit_after_set_other bits start index _ (by omega)

/--
Algorithm-level refinement theorem: reading the exact bit range after the
imperative-style writer loop returns the MSB-first source bit sequence.
The theorem holds for arbitrary stream length, start offset, width and value.
-/
theorem read_after_write_bits_loop
    (bits : List Bool) (start width value : Nat)
    (hfit : start + width ≤ bits.length) :
    readBitsLoop (writeBitsLoop bits start width value) start width =
      valueBitsMSB width value := by
  induction width generalizing bits start with
  | zero => simp [readBitsLoop, valueBitsMSB]
  | succ width ih =>
      simp only [readBitsLoop, writeBitsLoop, valueBitsMSB]
      have htailFit : start + 1 + width ≤ bits.length := by omega
      have hfirst :
          getStreamBit
            (writeBitsLoop
              (setStreamBit bits start ((value / 2 ^ width) % 2 == 1))
              (start + 1) width value) start =
            ((value / 2 ^ width) % 2 == 1) := by
        rw [write_bits_loop_preserves_before
          (setStreamBit bits start ((value / 2 ^ width) % 2 == 1))
          (start + 1) width value start (by omega)]
        exact get_stream_bit_after_set_same bits start _ (by omega)
      rw [hfirst]
      have htailFit' :
          start + 1 + width ≤
            (setStreamBit bits start ((value / 2 ^ width) % 2 == 1)).length := by
        rw [set_stream_bit_preserves_length]
        exact htailFit
      rw [ih (setStreamBit bits start
        ((value / 2 ^ width) % 2 == 1)) (start + 1) htailFit']

/--
The writer leaves all bits outside its half-open destination interval unchanged.
This is the formal neighboring-field preservation property needed by shared
Placement buffers.
-/
theorem write_bits_loop_preserves_outside
    (bits : List Bool) (start width value index : Nat)
    (houtside : index < start ∨ start + width ≤ index) :
    getStreamBit (writeBitsLoop bits start width value) index =
      getStreamBit bits index := by
  cases houtside with
  | inl hbefore =>
      exact write_bits_loop_preserves_before bits start width value index hbefore
  | inr hafter =>
      exact write_bits_loop_preserves_after bits start width value index hafter

/--
One byte represented as eight Boolean bits, most-significant bit first.
-/
def byteToMSBBits (octet : Nat) : List Bool :=
  (List.range 8).map fun index =>
    (octet / 2 ^ (7 - index)) % 2 == 1

/-- Flatten octets to the bit-stream coordinate system used by the Go loops. -/
def octetsToMSBBits (octets : List Nat) : List Bool :=
  octets.flatMap byteToMSBBits

#print axioms read_after_write_bits_loop
#print axioms write_bits_loop_preserves_outside

end PlacementProof
