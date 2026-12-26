import CiotContainerValidityProof

namespace PlacementProof

/-- The abstract Ciot decoder accepts exactly the canonical encodings of legal
Ciot messages. -/
theorem decodeCiot_some_iff
    (w : List Nat) (m : CiotMessage) :
    decodeCiot w = some m ↔
      LegalCiot m ∧ encodeCiot m = w := by
  constructor
  · intro h
    exact ⟨decodeCiot_some_legal w m h, encode_decode_ciot w m h⟩
  · rintro ⟨hlegal, henc⟩
    rw [← henc]
    exact decode_encode_ciot m hlegal

/-- The abstract Ciot decoder fails exactly when the wire is not the canonical
encoding of any legal Ciot message. -/
theorem decodeCiot_none_iff (w : List Nat) :
    decodeCiot w = none ↔
      ∀ m, LegalCiot m → encodeCiot m ≠ w := by
  constructor
  · intro hnone m hlegal henc
    have hsome := decode_encode_ciot m hlegal
    rw [henc, hnone] at hsome
    simp at hsome
  · intro hno
    cases h : decodeCiot w with
    | none => rfl
    | some m =>
        have hlegal := decodeCiot_some_legal w m h
        have henc := encode_decode_ciot w m h
        exact False.elim (hno m hlegal henc)

#print axioms decodeCiot_some_iff
#print axioms decodeCiot_none_iff

end PlacementProof
