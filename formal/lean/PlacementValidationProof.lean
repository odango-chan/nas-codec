import MessageRejectionProof

namespace PlacementProof

/-- A simple contiguous-layout validator: fields must start at the current
cursor and advance it by their declared width. Acceptance returns the total
segment length. -/
def checkContiguous (cursor : Nat) : List FieldRange → Option Nat
  | [] => some cursor
  | field :: rest =>
      if field.start = cursor then
        checkContiguous (cursor + field.width) rest
      else
        none

/-- The order invariant induced by the contiguous-layout validator. -/
def FieldsOrdered (cursor : Nat) : List FieldRange → Prop
  | [] => True
  | field :: rest => field.start = cursor ∧ FieldsOrdered (cursor + field.width) rest

/-- Coverage of the interval `[lo, hi)`. -/
def CoversInterval (fields : List FieldRange) (lo hi : Nat) : Prop :=
  ∀ bit, lo ≤ bit → bit < hi → ∃ field, field ∈ fields ∧ owns field bit

theorem check_contiguous_ordered
    (cursor : Nat) (fields : List FieldRange) (length : Nat)
    (h : checkContiguous cursor fields = some length) :
    FieldsOrdered cursor fields := by
  induction fields generalizing cursor with
  | nil => trivial
  | cons field rest ih =>
      by_cases hstart : field.start = cursor
      · simp [checkContiguous, hstart] at h
        exact ⟨hstart, ih (cursor + field.width) h⟩
      · simp [checkContiguous, hstart] at h

theorem check_contiguous_length_ge
    (cursor : Nat) (fields : List FieldRange) (length : Nat)
    (h : checkContiguous cursor fields = some length) :
    cursor ≤ length := by
  induction fields generalizing cursor with
  | nil =>
      simp [checkContiguous] at h
      omega
  | cons field rest ih =>
      by_cases hstart : field.start = cursor
      · simp [checkContiguous, hstart] at h
        have hle := ih (cursor + field.width) h
        omega
      · simp [checkContiguous, hstart] at h

theorem fields_ordered_member_start_ge
    (cursor : Nat) (fields : List FieldRange)
    (h : FieldsOrdered cursor fields) :
    ∀ field, field ∈ fields → cursor ≤ field.start := by
  induction fields generalizing cursor with
  | nil => simp
  | cons head rest ih =>
      simp [FieldsOrdered] at h
      rcases h with ⟨hhead, hrest⟩
      intro field hfield
      rcases List.mem_cons.mp hfield with rfl | hmem
      · omega
      · have hge := ih (cursor + head.width) hrest field hmem
        omega

theorem fields_ordered_disjoint
    (cursor : Nat) (fields : List FieldRange)
    (h : FieldsOrdered cursor fields) :
    PairwiseDisjoint fields := by
  induction fields generalizing cursor with
  | nil =>
      intro left hleft
      simp at hleft
  | cons head rest ih =>
      simp [FieldsOrdered] at h
      rcases h with ⟨hhead, hrest⟩
      have hrestDisjoint := ih (cursor + head.width) hrest
      intro left hleft right hright hne bit hownLeft hownRight
      rcases hownLeft with ⟨hleftStart, hleftEnd⟩
      rcases hownRight with ⟨hrightStart, hrightEnd⟩
      rcases List.mem_cons.mp hleft with hleftHead | hleftRest
      · subst left
        rcases List.mem_cons.mp hright with hrightHead | hrightRest
        · subst right
          exact hne rfl
        · have hge := fields_ordered_member_start_ge
            (cursor + head.width) rest hrest right hrightRest
          omega
      · rcases List.mem_cons.mp hright with hrightHead | hrightRest
        · subst right
          have hge := fields_ordered_member_start_ge
            (cursor + head.width) rest hrest left hleftRest
          omega
        · exact hrestDisjoint left hleftRest right hrightRest hne bit
            ⟨hleftStart, hleftEnd⟩ ⟨hrightStart, hrightEnd⟩

theorem check_contiguous_covers
    (cursor : Nat) (fields : List FieldRange) (length : Nat)
    (h : checkContiguous cursor fields = some length) :
    CoversInterval fields cursor length := by
  induction fields generalizing cursor with
  | nil =>
      simp [checkContiguous] at h
      intro bit hlo hhi
      omega
  | cons head rest ih =>
      by_cases hstart : head.start = cursor
      · simp [checkContiguous, hstart] at h
        have hrestCovers := ih (cursor + head.width) h
        intro bit hlo hhi
        by_cases hwithin : bit < cursor + head.width
        · refine ⟨head, by simp, ?_⟩
          simp [owns, hstart]
          exact ⟨hlo, hwithin⟩
        · have hbitRest : cursor + head.width ≤ bit := by omega
          rcases hrestCovers bit hbitRest hhi with ⟨field, hmem, howns⟩
          exact ⟨field, by simp [hmem], howns⟩
      · simp [checkContiguous, hstart] at h

theorem check_contiguous_accepts_sound
    (fields : List FieldRange) (length : Nat)
    (h : checkContiguous 0 fields = some length) :
    Covers fields length ∧ PairwiseDisjoint fields := by
  constructor
  · intro bit hbit
    have hcovers := check_contiguous_covers 0 fields length h
    exact hcovers bit (Nat.zero_le bit) hbit
  · exact fields_ordered_disjoint 0 fields
      (check_contiguous_ordered 0 fields length h)

theorem check_contiguous_unique_owner
    (fields : List FieldRange) (length : Nat)
    (h : checkContiguous 0 fields = some length) :
    ∀ bit, bit < length →
      ∃ field, field ∈ fields ∧ owns field bit ∧
        ∀ other, other ∈ fields → owns other bit → other = field := by
  have hsound := check_contiguous_accepts_sound fields length h
  exact segment_has_unique_owner fields length hsound.1 hsound.2

theorem check_contiguous_rejects_gap
    (cursor : Nat) (head : FieldRange) (rest : List FieldRange)
    (hne : head.start ≠ cursor) :
    checkContiguous cursor (head :: rest) = none := by
  simp [checkContiguous, hne]

#print axioms check_contiguous_ordered
#print axioms check_contiguous_length_ge
#print axioms fields_ordered_member_start_ge
#print axioms fields_ordered_disjoint
#print axioms check_contiguous_covers
#print axioms check_contiguous_accepts_sound
#print axioms check_contiguous_unique_owner
#print axioms check_contiguous_rejects_gap

end PlacementProof
