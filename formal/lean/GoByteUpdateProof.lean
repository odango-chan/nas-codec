import GoUInt8BridgeProof

namespace PlacementProof

def goUpdateOctet (bs : List (BitVec 8)) (index : Nat)
    (pos : Fin 8) (value : Bool) : List (BitVec 8) :=
  match bs, index with
  | [], _ => []
  | b :: rest, 0 => goByteWriteBit b pos value :: rest
  | b :: rest, i + 1 => b :: goUpdateOctet rest i pos value

theorem go_update_octet_length (bs : List (BitVec 8)) (index : Nat)
    (pos : Fin 8) (value : Bool) :
    (goUpdateOctet bs index pos value).length = bs.length := by
  induction bs generalizing index with
  | nil => rfl
  | cons b rest ih =>
    cases index <;> simp [goUpdateOctet, ih]

theorem go_update_octet_selected (bs : List (BitVec 8)) (index : Nat)
    (pos : Fin 8) (value : Bool) (h : index < bs.length) :
    (goUpdateOctet bs index pos value).getD index 0#8 =
      goByteWriteBit (bs.getD index 0#8) pos value := by
  induction bs generalizing index with
  | nil => simp at h
  | cons b rest ih =>
    cases index with
    | zero => rfl
    | succ i =>
      exact ih i (by simp at h; omega)

theorem go_update_octet_other (bs : List (BitVec 8)) (index read : Nat)
    (pos : Fin 8) (value : Bool) (hne : index ≠ read) :
    (goUpdateOctet bs index pos value).getD read 0#8 =
      bs.getD read 0#8 := by
  induction bs generalizing index read with
  | nil => rfl
  | cons b rest ih =>
    cases index <;> cases read
    · exact False.elim (hne rfl)
    · rfl
    · rfl
    · exact ih _ _ (by omega)

theorem go_update_octet_selected_bit (bs : List (BitVec 8)) (index : Nat)
    (pos : Fin 8) (value : Bool) (h : index < bs.length) :
    ((goUpdateOctet bs index pos value).getD index 0#8).getLsbD
      (7 - pos.val) = value := by
  rw [go_update_octet_selected bs index pos value h]
  exact go_byte_mask_sets_selected_bit _ _ _

theorem go_update_octet_other_bit (bs : List (BitVec 8)) (index : Nat)
    (pos other : Fin 8) (value : Bool) (h : index < bs.length)
    (hne : pos ≠ other) :
    ((goUpdateOctet bs index pos value).getD index 0#8).getLsbD
      (7 - other.val) = (bs.getD index 0#8).getLsbD (7 - other.val) := by
  rw [go_update_octet_selected bs index pos value h]
  exact go_byte_mask_preserves_other_bits _ _ _ _ hne

#print axioms go_update_octet_length
#print axioms go_update_octet_selected
#print axioms go_update_octet_other
#print axioms go_update_octet_selected_bit
#print axioms go_update_octet_other_bit

end PlacementProof
