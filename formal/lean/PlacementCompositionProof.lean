import LengthCountProof

namespace PlacementProof

/-- Shift every field of a layout by a fixed bit offset. -/
def shiftFields (offset : Nat) (fields : List FieldRange) : List FieldRange :=
  fields.map (fun field => ⟨offset + field.start, field.width⟩)

/-- Every field lies entirely inside the segment of the given length. -/
def FieldsWithin (fields : List FieldRange) (length : Nat) : Prop :=
  ∀ field, field ∈ fields → field.start + field.width ≤ length

theorem shift_fields_pairwiseDisjoint
    (offset : Nat) (fields : List FieldRange)
    (hdisjoint : PairwiseDisjoint fields) :
    PairwiseDisjoint (shiftFields offset fields) := by
  intro left hleft right hright hne bit hownLeft hownRight
  rcases List.mem_map.mp hleft with ⟨left0, hleft0, rfl⟩
  rcases List.mem_map.mp hright with ⟨right0, hright0, rfl⟩
  have hne0 : left0 ≠ right0 := by
    intro hEq
    apply hne
    rw [hEq]
  apply hdisjoint left0 hleft0 right0 hright0 hne0 (bit - offset)
  · rcases hownLeft with ⟨hleftStart, hleftEnd⟩
    change offset + left0.start ≤ bit at hleftStart
    change bit < offset + left0.start + left0.width at hleftEnd
    unfold owns
    constructor <;> omega
  · rcases hownRight with ⟨hrightStart, hrightEnd⟩
    change offset + right0.start ≤ bit at hrightStart
    change bit < offset + right0.start + right0.width at hrightEnd
    unfold owns
    constructor <;> omega

theorem covers_append_shift
    (left right : List FieldRange) (leftLength rightLength : Nat)
    (hleft : Covers left leftLength) (hright : Covers right rightLength) :
    Covers (left ++ shiftFields leftLength right) (leftLength + rightLength) := by
  intro bit hbit
  by_cases hlt : bit < leftLength
  · rcases hleft bit hlt with ⟨field, hmem, howns⟩
    exact ⟨field, by simp [hmem], howns⟩
  · have hge : leftLength ≤ bit := by omega
    rcases hright (bit - leftLength) (by omega) with ⟨field, hmem, howns⟩
    refine ⟨⟨leftLength + field.start, field.width⟩, ?_, ?_⟩
    · apply List.mem_append_right
      exact List.mem_map.mpr ⟨field, hmem, rfl⟩
    · rcases howns with ⟨hstart, hend⟩
      simp [owns]
      omega

theorem pairwise_disjoint_append_shift
    (left right : List FieldRange) (leftLength : Nat)
    (hdisjointLeft : PairwiseDisjoint left)
    (hdisjointRight : PairwiseDisjoint right)
    (hwithinLeft : FieldsWithin left leftLength) :
    PairwiseDisjoint (left ++ shiftFields leftLength right) := by
  intro leftField hleft rightField hright hne bit hownLeft hownRight
  rcases List.mem_append.mp hleft with hleftIn | hleftIn
  · rcases List.mem_append.mp hright with hrightIn | hrightIn
    · exact hdisjointLeft leftField hleftIn rightField hrightIn hne bit
        hownLeft hownRight
    · rcases List.mem_map.mp hrightIn with ⟨right0, hright0, rfl⟩
      rcases hownLeft with ⟨hleftStart, hleftEnd⟩
      rcases hownRight with ⟨hrightStart, _hrightEnd⟩
      have hwithin := hwithinLeft leftField hleftIn
      change leftLength + right0.start ≤ bit at hrightStart
      omega
  · rcases List.mem_append.mp hright with hrightIn | hrightIn
    · rcases List.mem_map.mp hleftIn with ⟨left0, hleft0, rfl⟩
      rcases hownRight with ⟨hrightStart, hrightEnd⟩
      rcases hownLeft with ⟨hleftStart, _hleftEnd⟩
      have hwithin := hwithinLeft rightField hrightIn
      change leftLength + left0.start ≤ bit at hleftStart
      omega
    · rcases List.mem_map.mp hleftIn with ⟨left0, hleft0, rfl⟩
      rcases List.mem_map.mp hrightIn with ⟨right0, hright0, rfl⟩
      have hne0 : left0 ≠ right0 := by
        intro hEq
        apply hne
        rw [hEq]
      apply hdisjointRight left0 hleft0 right0 hright0 hne0 (bit - leftLength)
      · rcases hownLeft with ⟨hstart, hend⟩
        change leftLength + left0.start ≤ bit at hstart
        change bit < leftLength + left0.start + left0.width at hend
        unfold owns
        constructor <;> omega
      · rcases hownRight with ⟨hstart, hend⟩
        change leftLength + right0.start ≤ bit at hstart
        change bit < leftLength + right0.start + right0.width at hend
        unfold owns
        constructor <;> omega

theorem composed_layout_unique_owner
    (left right : List FieldRange) (leftLength rightLength : Nat)
    (hcoverLeft : Covers left leftLength)
    (hcoverRight : Covers right rightLength)
    (hdisjointLeft : PairwiseDisjoint left)
    (hdisjointRight : PairwiseDisjoint right)
    (hwithinLeft : FieldsWithin left leftLength) :
    ∀ bit, bit < leftLength + rightLength →
      ∃ field, field ∈ left ++ shiftFields leftLength right ∧
        owns field bit ∧
        ∀ other, other ∈ left ++ shiftFields leftLength right →
          owns other bit → other = field := by
  have hcover := covers_append_shift left right leftLength rightLength
    hcoverLeft hcoverRight
  have hdisjoint := pairwise_disjoint_append_shift left right leftLength
    hdisjointLeft hdisjointRight hwithinLeft
  exact segment_has_unique_owner (left ++ shiftFields leftLength right)
    (leftLength + rightLength) hcover hdisjoint

#print axioms shift_fields_pairwiseDisjoint
#print axioms covers_append_shift
#print axioms pairwise_disjoint_append_shift
#print axioms composed_layout_unique_owner

end PlacementProof
