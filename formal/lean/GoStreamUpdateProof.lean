import GoByteUpdateProof

namespace PlacementProof

def goStreamRead (bs : List (BitVec 8)) (i : Nat) : Bool :=
  (bs.getD (i / 8) 0#8).getLsbD (7 - i % 8)

def goStreamWrite (bs : List (BitVec 8)) (i : Nat) (v : Bool) :
    List (BitVec 8) :=
  goUpdateOctet bs (i / 8) ⟨i % 8, by omega⟩ v

theorem go_stream_write_length (bs : List (BitVec 8)) (i : Nat) (v : Bool) :
    (goStreamWrite bs i v).length = bs.length := by
  exact go_update_octet_length _ _ _ _

theorem go_stream_write_same (bs : List (BitVec 8)) (i : Nat) (v : Bool)
    (h : i < bs.length * 8) :
    goStreamRead (goStreamWrite bs i v) i = v := by
  unfold goStreamRead goStreamWrite
  exact go_update_octet_selected_bit bs (i / 8) ⟨i % 8, by omega⟩ v (by omega)

theorem go_stream_write_other (bs : List (BitVec 8)) (i j : Nat) (v : Bool)
    (h : i < bs.length * 8) (hne : i ≠ j) :
    goStreamRead (goStreamWrite bs i v) j = goStreamRead bs j := by
  unfold goStreamRead goStreamWrite
  by_cases ho : i / 8 = j / 8
  · have hp : (⟨i % 8, by omega⟩ : Fin 8) ≠ ⟨j % 8, by omega⟩ := by
      intro he
      have hv := congrArg Fin.val he
      simp at hv
      omega
    rw [← ho]
    exact go_update_octet_other_bit bs (i / 8) ⟨i % 8, by omega⟩
      ⟨j % 8, by omega⟩ v (by omega) hp
  · rw [go_update_octet_other bs (i / 8) (j / 8) _ v ho]

#print axioms go_stream_write_length
#print axioms go_stream_write_same
#print axioms go_stream_write_other

end PlacementProof
