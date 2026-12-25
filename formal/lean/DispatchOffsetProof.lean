import MessageDispatchProof

namespace PlacementProof

/-- The common selector offset of one EPD group, or `none` when the group is
empty or its entries disagree. Go rejects a descriptor group whose messages
use different selector offsets. -/
def groupSelectorOffset
    (epd : Nat) (entries : List DispatchEntry) : Option Nat :=
  match entriesForEpd epd entries with
  | [] => none
  | entry :: rest =>
      if rest.all (fun other => other.selectorOffset = entry.selectorOffset) then
        some entry.selectorOffset
      else
        none

theorem group_selector_offset_empty
    (epd : Nat) (entries : List DispatchEntry)
    (h : entriesForEpd epd entries = []) :
    groupSelectorOffset epd entries = none := by
  simp [groupSelectorOffset, h]

theorem group_selector_offset_some
    (epd : Nat) (entries : List DispatchEntry) (entry : DispatchEntry)
    (rest : List DispatchEntry)
    (hgroup : entriesForEpd epd entries = entry :: rest)
    (hall : rest.all (fun other => other.selectorOffset = entry.selectorOffset) = true) :
    groupSelectorOffset epd entries = some entry.selectorOffset := by
  simp [groupSelectorOffset, hgroup, hall]

theorem group_selector_offset_all_agree
    (epd offset : Nat) (entries : List DispatchEntry) (entry : DispatchEntry)
    (h : groupSelectorOffset epd entries = some offset)
    (hmem : entry ∈ entriesForEpd epd entries) :
    entry.selectorOffset = offset := by
  unfold groupSelectorOffset at h
  cases hgroup : entriesForEpd epd entries with
  | nil => simp [hgroup] at hmem
  | cons first rest =>
      by_cases hall : rest.all (fun other => other.selectorOffset = first.selectorOffset) = true
      · simp only [hgroup, hall, if_true, Option.some.injEq] at h
        have hmem' : entry ∈ first :: rest := by simpa [hgroup] using hmem
        rcases List.mem_cons.mp hmem' with rfl | hrest
        · exact h
        · have hdec := (List.all_eq_true.mp hall) entry hrest
          have heq : entry.selectorOffset = first.selectorOffset := by simpa using hdec
          exact heq.trans h
      · simp [hgroup, hall] at h

theorem group_selector_offset_conflict
    (epd : Nat) (entries : List DispatchEntry) (left right : DispatchEntry)
    (hleft : left ∈ entriesForEpd epd entries)
    (hright : right ∈ entriesForEpd epd entries)
    (hne : left.selectorOffset ≠ right.selectorOffset) :
    groupSelectorOffset epd entries = none := by
  cases hoff : groupSelectorOffset epd entries with
  | none => rfl
  | some offset =>
      have hleft' := group_selector_offset_all_agree epd offset entries left hoff hleft
      have hright' := group_selector_offset_all_agree epd offset entries right hoff hright
      exact False.elim (hne (hleft'.trans hright'.symm))

theorem dispatch_found_entry
    (epd selector message : Nat) (entries : List DispatchEntry)
    (h : dispatchMessage epd selector entries = DispatchResult.found message) :
    ∃ entry, entriesForSelector epd selector entries = [entry] ∧
      entry.message = message := by
  by_cases hgroup : entriesForEpd epd entries = []
  · simp [dispatchMessage, hgroup] at h
  · cases hgroup' : entriesForEpd epd entries with
    | nil => exact False.elim (hgroup hgroup')
    | cons first rest =>
        cases hsel : entriesForSelector epd selector entries with
        | nil => simp [dispatchMessage, hgroup', hsel] at h
        | cons selected restSelected =>
            cases restSelected with
            | nil =>
                refine ⟨selected, ?_, ?_⟩
                · rfl
                · simp [dispatchMessage, hgroup', hsel] at h
                  exact h
            | cons second restMore =>
                simp [dispatchMessage, hgroup', hsel] at h

theorem dispatch_found_selector_offset
    (epd selector offset message : Nat) (entries : List DispatchEntry)
    (hoff : groupSelectorOffset epd entries = some offset)
    (h : dispatchMessage epd selector entries = DispatchResult.found message) :
    ∃ (entry : DispatchEntry), entry.selectorOffset = offset ∧ entry.message = message := by
  rcases dispatch_found_entry epd selector message entries h with ⟨entry, hsel, hmsg⟩
  refine ⟨entry, ?_, hmsg⟩
  apply group_selector_offset_all_agree epd offset entries entry hoff
  have hmem : entry ∈ entriesForSelector epd selector entries := by
    simp [hsel]
  exact (List.mem_filter.mp hmem).1

#print axioms group_selector_offset_empty
#print axioms group_selector_offset_some
#print axioms group_selector_offset_all_agree
#print axioms group_selector_offset_conflict
#print axioms dispatch_found_entry
#print axioms dispatch_found_selector_offset

end PlacementProof
