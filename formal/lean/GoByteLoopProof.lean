import GoByteUpdateProof

namespace PlacementProof

theorem getStreamBit_eq_getD (bits : List Bool) (i : Nat) :
    getStreamBit bits i = bits.getD i false := by
  induction bits generalizing i with
  | nil => simp [getStreamBit]
  | cons head tail ih =>
      cases i with
      | zero => rfl
      | succ i => simp [getStreamBit, ih]

theorem getStreamBit_eq_getElem (bits : List Bool) (i : Nat)
    (h : i < bits.length) :
    getStreamBit bits i = bits[i] := by
  rw [getStreamBit_eq_getD]
  simp [List.getD, h]

theorem go_byte_array_bits_update_octet
    (bs : List (BitVec 8)) (index : Nat) (pos : Fin 8) (value : Bool)
    (hindex : index < bs.length) :
    goByteArrayBits (goUpdateOctet bs index pos value) =
      setStreamBit (goByteArrayBits bs) (8 * index + pos.val) value := by
  let target := 8 * index + pos.val
  have hlen : (goByteArrayBits (goUpdateOctet bs index pos value)).length =
      (setStreamBit (goByteArrayBits bs) target value).length := by
    simp [goByteArrayBits, go_update_octet_length, set_stream_bit_preserves_length]
  apply List.ext_getElem hlen
  intro i hiUpdated hiSet
  rw [← getStreamBit_eq_getElem _ i hiUpdated,
      ← getStreamBit_eq_getElem _ i hiSet]
  have hiBits : i < bs.length * 8 := by
    simpa [goByteArrayBits, go_update_octet_length] using hiUpdated
  have hupdated := go_byte_array_stream_bit
    (goUpdateOctet bs index pos value) i (by
      simpa [goByteArrayBits, go_update_octet_length] using hiUpdated)
  rw [hupdated]
  by_cases hit : i = target
  · subst i
    have htarget : target < (goByteArrayBits bs).length := by
      simp [goByteArrayBits, target]
      omega
    rw [get_stream_bit_after_set_same _ _ _ htarget]
    have hidx : goOctetIndex target = index := by
      simp [goOctetIndex, target]
      omega
    have hbit : goBitFromMSB target = pos.val := by
      simp [goBitFromMSB, target]
    rw [hidx, hbit]
    have hsel := go_update_octet_selected_bit bs index pos value hindex
    simpa [goOctetIndex, goBitFromMSB] using hsel
  · rw [get_stream_bit_after_set_other _ _ _ _ (by omega)]
    rw [go_byte_array_stream_bit bs i hiBits]
    by_cases hsame : goOctetIndex i = index
    · let other : Fin 8 := ⟨goBitFromMSB i, go_byte_coordinate_in_range i⟩
      have hne : pos ≠ other := by
        intro heq
        have hpos : pos.val = goBitFromMSB i := by simpa [other] using congrArg Fin.val heq
        have htargetEq : target = i := by
          change 8 * index + pos.val = i
          rw [← hsame, hpos]
          exact (go_byte_coordinate_reconstruct i).symm
        exact hit htargetEq.symm
      have hother := go_update_octet_other_bit bs index pos other value hindex hne
      rw [hsame]
      simpa [goBitFromMSB, other] using hother
    · have hother := go_update_octet_other bs index (goOctetIndex i) pos value
        (by omega : index ≠ goOctetIndex i)
      rw [hother]

/-- The valid MSB-relative intra-octet position at a stream bit index. -/
def goBitPosition (i : Nat) : Fin 8 :=
  ⟨goBitFromMSB i, go_byte_coordinate_in_range i⟩

/-- The Go writeBitsAt loop over a list of octets, mirroring its index
arithmetic and byte-mask update. -/
def goWriteBitsOctets
    (octets : List (BitVec 8)) (start width value : Nat) : List (BitVec 8) :=
  match width with
  | 0 => octets
  | width + 1 =>
      goWriteBitsOctets
        (goUpdateOctet octets (goOctetIndex start) (goBitPosition start)
          ((value / 2 ^ width) % 2 == 1))
        (start + 1) width value

theorem go_write_bits_octets_length
    (octets : List (BitVec 8)) (start width value : Nat) :
    (goWriteBitsOctets octets start width value).length = octets.length := by
  induction width generalizing octets start with
  | zero => rfl
  | succ width ih =>
      simp [goWriteBitsOctets, go_update_octet_length, ih]

theorem go_write_bits_octets_stream
    (octets : List (BitVec 8)) (start width value : Nat)
    (hfit : start + width ≤ octets.length * 8) :
    goByteArrayBits (goWriteBitsOctets octets start width value) =
      writeBitsLoop (goByteArrayBits octets) start width value := by
  induction width generalizing octets start with
  | zero => simp [goWriteBitsOctets, writeBitsLoop]
  | succ width ih =>
      simp only [goWriteBitsOctets, writeBitsLoop]
      have hstart : start < octets.length * 8 := by omega
      have hidx : goOctetIndex start < octets.length :=
        go_byte_coordinate_octet_in_range start octets.length hstart
      have hupdBits :
          goByteArrayBits
            (goUpdateOctet octets (goOctetIndex start) (goBitPosition start)
              ((value / 2 ^ width) % 2 == 1)) =
          setStreamBit (goByteArrayBits octets) start
            ((value / 2 ^ width) % 2 == 1) := by
        rw [go_byte_array_bits_update_octet octets (goOctetIndex start)
          (goBitPosition start) ((value / 2 ^ width) % 2 == 1) hidx]
        have htarget : 8 * goOctetIndex start + (goBitPosition start).val = start := by
          simpa [goBitPosition] using (go_byte_coordinate_reconstruct start).symm
        rw [htarget]
      have hlenUpdated :
          (goUpdateOctet octets (goOctetIndex start) (goBitPosition start)
            ((value / 2 ^ width) % 2 == 1)).length =
            octets.length := go_update_octet_length _ _ _ _
      have hfitTail : start + 1 + width ≤
          (goUpdateOctet octets (goOctetIndex start) (goBitPosition start)
            ((value / 2 ^ width) % 2 == 1)).length * 8 := by
        rw [hlenUpdated]
        omega
      rw [ih (goUpdateOctet octets (goOctetIndex start) (goBitPosition start)
        ((value / 2 ^ width) % 2 == 1))
        (start + 1) hfitTail]
      rw [hupdBits]

theorem go_read_after_write_bits_octets_stream
    (octets : List (BitVec 8)) (start width value : Nat)
    (hfit : start + width ≤ octets.length * 8) :
    readBitsLoop
        (goByteArrayBits (goWriteBitsOctets octets start width value)) start width =
      valueBitsMSB width value := by
  rw [go_write_bits_octets_stream octets start width value hfit]
  have hfitBits : start + width ≤ (goByteArrayBits octets).length := by
    simpa [goByteArrayBits] using hfit
  exact read_after_write_bits_loop (goByteArrayBits octets) start width value hfitBits

theorem go_write_bits_octets_preserves_outside
    (octets : List (BitVec 8)) (start width value index : Nat)
    (hfit : start + width ≤ octets.length * 8)
    (houtside : index < start ∨ start + width ≤ index) :
    getStreamBit
        (goByteArrayBits (goWriteBitsOctets octets start width value)) index =
      getStreamBit (goByteArrayBits octets) index := by
  rw [go_write_bits_octets_stream octets start width value hfit]
  exact write_bits_loop_preserves_outside
    (goByteArrayBits octets) start width value index houtside

/-- One direct byte-indexed read, using the same quotient/remainder coordinates
as Go readBitsAt. -/
def goReadBitAtOctets (octets : List (BitVec 8)) (i : Nat) : Bool :=
  (octets.getD (goOctetIndex i) 0#8).getLsbD (7 - goBitFromMSB i)

/-- The direct byte-indexed read loop over width bits. -/
def goReadBitsOctets
    (octets : List (BitVec 8)) (start width : Nat) : List Bool :=
  match width with
  | 0 => []
  | width + 1 =>
      goReadBitAtOctets octets start ::
        goReadBitsOctets octets (start + 1) width

theorem go_read_bit_at_octets_eq_stream
    (octets : List (BitVec 8)) (i : Nat)
    (hfit : i < octets.length * 8) :
    goReadBitAtOctets octets i = getStreamBit (goByteArrayBits octets) i := by
  rw [go_byte_array_stream_bit octets i hfit]
  simp [goReadBitAtOctets, goOctetIndex, goBitFromMSB]

theorem go_read_bits_octets_eq_readBitsLoop
    (octets : List (BitVec 8)) (start width : Nat)
    (hfit : start + width ≤ octets.length * 8) :
    goReadBitsOctets octets start width =
      readBitsLoop (goByteArrayBits octets) start width := by
  induction width generalizing start with
  | zero => rfl
  | succ width ih =>
      simp only [goReadBitsOctets, readBitsLoop]
      have hstart : start < octets.length * 8 := by omega
      rw [go_read_bit_at_octets_eq_stream octets start hstart]
      rw [ih (start + 1) (by omega)]

theorem go_read_after_write_bits_octets
    (octets : List (BitVec 8)) (start width value : Nat)
    (hfit : start + width ≤ octets.length * 8) :
    goReadBitsOctets (goWriteBitsOctets octets start width value) start width =
      valueBitsMSB width value := by
  have hlen := go_write_bits_octets_length octets start width value
  have hfitUpdated : start + width ≤
      (goWriteBitsOctets octets start width value).length * 8 := by
    rw [hlen]
    exact hfit
  rw [go_read_bits_octets_eq_readBitsLoop _ _ _ hfitUpdated]
  exact go_read_after_write_bits_octets_stream octets start width value hfit

theorem go_read_bit_at_octets_outside_after_write
    (octets : List (BitVec 8)) (start width value index : Nat)
    (hfit : start + width ≤ octets.length * 8)
    (hindex : index < octets.length * 8)
    (houtside : index < start ∨ start + width ≤ index) :
    goReadBitAtOctets (goWriteBitsOctets octets start width value) index =
      goReadBitAtOctets octets index := by
  have hlen := go_write_bits_octets_length octets start width value
  have hindexUpdated : index <
      (goWriteBitsOctets octets start width value).length * 8 := by
    rw [hlen]
    exact hindex
  rw [go_read_bit_at_octets_eq_stream _ _ hindexUpdated]
  rw [go_write_bits_octets_preserves_outside octets start width value index hfit houtside]
  rw [← go_read_bit_at_octets_eq_stream octets index hindex]

#print axioms go_byte_array_bits_update_octet
#print axioms go_write_bits_octets_length
#print axioms go_write_bits_octets_stream
#print axioms go_read_after_write_bits_octets_stream
#print axioms go_write_bits_octets_preserves_outside
#print axioms go_read_bit_at_octets_eq_stream
#print axioms go_read_bits_octets_eq_readBitsLoop
#print axioms go_read_after_write_bits_octets
#print axioms go_read_bit_at_octets_outside_after_write

end PlacementProof
