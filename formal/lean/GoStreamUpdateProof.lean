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


/-- MSB-first sequence of writes over consecutive stream positions. -/
def goStreamWriteLoop (bs : List (BitVec 8)) (start : Nat) (values : List Bool) :
    List (BitVec 8) :=
  match values with
  | [] => bs
  | v :: rest => goStreamWriteLoop (goStreamWrite bs start v) (start + 1) rest

theorem go_stream_loop_length (bs : List (BitVec 8)) (start : Nat)
    (values : List Bool) :
    (goStreamWriteLoop bs start values).length = bs.length := by
  induction values generalizing bs start with
  | nil => rfl
  | cons v rest ih =>
    simp only [goStreamWriteLoop]
    rw [ih, go_stream_write_length]

theorem go_stream_loop_outside (bs : List (BitVec 8)) (start j : Nat)
    (values : List Bool) (hfit : start + values.length ≤ bs.length * 8)
    (hout : j < start ∨ start + values.length ≤ j) :
    goStreamRead (goStreamWriteLoop bs start values) j = goStreamRead bs j := by
  induction values generalizing bs start with
  | nil => rfl
  | cons v rest ih =>
    simp only [List.length_cons] at hfit hout
    simp only [goStreamWriteLoop]
    rw [ih (goStreamWrite bs start v) (start + 1)
      (by rw [go_stream_write_length]; omega) (by omega)]
    exact go_stream_write_other bs start j v (by omega) (by omega)

def goStreamReadLoop (bs : List (BitVec 8)) (start : Nat) (width : Nat) : List Bool :=
  match width with
  | 0 => []
  | n + 1 => goStreamRead bs start :: goStreamReadLoop bs (start + 1) n

theorem go_stream_loop_roundtrip (bs : List (BitVec 8)) (start : Nat)
    (values : List Bool) (hfit : start + values.length ≤ bs.length * 8) :
    goStreamReadLoop (goStreamWriteLoop bs start values) start values.length = values := by
  induction values generalizing bs start with
  | nil => rfl
  | cons v rest ih =>
    simp only [List.length_cons] at hfit
    simp only [List.length_cons, goStreamWriteLoop, goStreamReadLoop]
    have hnext : start + 1 + rest.length ≤ (goStreamWrite bs start v).length * 8 := by
      rw [go_stream_write_length]
      omega
    rw [go_stream_loop_outside (goStreamWrite bs start v) (start + 1) start rest hnext (Or.inl (by omega))]
    rw [go_stream_write_same bs start v (by omega)]
    rw [ih (goStreamWrite bs start v) (start + 1) hnext]

#print axioms go_stream_loop_length
#print axioms go_stream_loop_outside
#print axioms go_stream_loop_roundtrip

end PlacementProof
