import MessageRoundTripProof

namespace PlacementProof

theorem read_length_at_cursor
    (data : List Nat) (cursor width value next : Nat)
    (h : readLengthAt data cursor width = some (value, next)) :
    next = cursor + width := by
  by_cases hfit : cursor + width ≤ data.length
  · simp only [readLengthAt, if_pos hfit, Option.some.injEq, Prod.mk.injEq] at h
    exact h.2.symm
  · simp [readLengthAt, hfit] at h

theorem read_length_at_zero_one_value
    (data : List Nat) (value next : Nat)
    (h : readLengthAt data 0 1 = some (value, next)) :
    value = decodeBigEndianOctets (data.take 1) := by
  by_cases hfit : 1 ≤ data.length
  · simp only [readLengthAt, Nat.zero_add, if_pos hfit, List.drop_zero,
      Option.some.injEq, Prod.mk.injEq] at h
    exact h.1.symm
  · simp [readLengthAt, hfit] at h

theorem encode_decode_simple
    (data : List Nat) (m : SimpleMessage)
    (hbytes : ∀ octet, octet ∈ data → octet < 256)
    (h : decodeSimple data = some m) :
    encodeSimple m = data := by
  cases data with
  | nil => simp [decodeSimple] at h
  | cons header rest =>
      cases rest with
      | nil =>
          simp only [decodeSimple, Option.some.injEq] at h
          subst m
          simp [encodeSimple]
      | cons b tail =>
          have hrestLenPos : 0 < (b :: tail).length := by simp
          simp only [decodeSimple] at h
          cases hread : readLengthAt (b :: tail) 0 1 with
          | none => simp [hread] at h
          | some readResult =>
              rcases readResult with ⟨length, cursorAfter⟩
              cases hstop : followingOctetsEnd cursorAfter length (tail.length + 1) with
              | none => simp [hread, hstop] at h
              | some stop =>
                  by_cases heq : stop = tail.length + 1
                  · simp [hread, hstop, heq] at h
                    subst m
                    have hcursor := read_length_at_cursor (b :: tail) 0 1 length cursorAfter hread
                    have hcursor1 : cursorAfter = 1 := by simpa using hcursor
                    have hvalue := read_length_at_zero_one_value (b :: tail) length cursorAfter hread
                    have hstopSound := following_octets_end_sound cursorAfter length
                      (tail.length + 1) stop hstop
                    have hrestLen : tail.length + 1 = 1 + length := by
                      rcases hstopSound with ⟨hstopEq, _hle, _hspan⟩
                      rw [heq] at hstopEq
                      omega
                    have htakeLen : ((b :: tail).take 1).length = 1 := by
                      rw [List.length_take]
                      omega
                    have hvalidTake : ∀ octet, octet ∈ (b :: tail).take 1 → octet < 256 := by
                      intro octet hmem
                      apply hbytes octet
                      have hmemTail : octet ∈ (b :: tail) :=
                        List.mem_of_mem_take (l := b :: tail) hmem
                      exact List.mem_cons_of_mem header hmemTail
                    have hencodeTake :
                        encodeBigEndianOctets 1 length = (b :: tail).take 1 := by
                      have hrev := encode_decode_big_endian_octets
                        ((b :: tail).take 1) hvalidTake
                      rw [htakeLen] at hrev
                      rw [hvalue]
                      exact hrev
                    have hrestLen' : (b :: tail).length = 1 + length := by
                      simpa using hrestLen
                    have hdropLen : ((b :: tail).drop cursorAfter).length = length := by
                      rw [List.length_drop, hcursor1, hrestLen']
                      omega
                    have hdropLen1 : ((b :: tail).drop 1).length = length := by
                      simpa [hcursor1] using hdropLen
                    have hpayload :
                        ((b :: tail).drop cursorAfter).take length = (b :: tail).drop 1 := by
                      rw [hcursor1]
                      rw [← hdropLen1]
                      exact List.take_length
                    rw [hpayload]
                    have hrestSplit : (b :: tail).take 1 ++ (b :: tail).drop 1 = b :: tail :=
                      List.take_append_drop 1 (b :: tail)
                    have hencodePayload :
                        encodeBigEndianOctets 1 ((b :: tail).drop 1).length ++
                            (b :: tail).drop 1 =
                          (b :: tail).take 1 ++ (b :: tail).drop 1 := by
                      rw [hdropLen1, hencodeTake]
                    simp only [encodeSimple]
                    rw [hencodePayload, hrestSplit]
                  · simp [hread, hstop, heq] at h

#print axioms read_length_at_cursor
#print axioms read_length_at_zero_one_value
#print axioms encode_decode_simple

end PlacementProof
