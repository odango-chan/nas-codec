import DispatchOffsetProof

namespace PlacementProof

/-- Read the one-octet message-type selector at the EPD group's selector
offset, or fail closed when the header ended before that offset. -/
def readSelectorAt (data : List Nat) (offset : Nat) : Option Nat :=
  if offset < data.length then
    some (data.getD offset 0)
  else
    none

theorem read_selector_at_some
    (data : List Nat) (offset : Nat)
    (hfit : offset < data.length) :
    readSelectorAt data offset = some (data.getD offset 0) := by
  simp [readSelectorAt, hfit]

theorem read_selector_at_none
    (data : List Nat) (offset : Nat)
    (htruncated : data.length ≤ offset) :
    readSelectorAt data offset = none := by
  have hnot : ¬ offset < data.length := by omega
  simp [readSelectorAt, hnot]

theorem read_selector_at_byte_bound
    (data : List Nat) (offset selector : Nat)
    (hbytes : ∀ octet, octet ∈ data → octet < 256)
    (hread : readSelectorAt data offset = some selector) :
    selector < 256 := by
  by_cases hfit : offset < data.length
  · simp only [readSelectorAt, if_pos hfit, Option.some.injEq] at hread
    subst selector
    have hget : data.getD offset 0 = data[offset] := by
      simp [List.getD, hfit]
    rw [hget]
    exact hbytes (data[offset]) (List.getElem_mem hfit)
  · simp [readSelectorAt, hfit] at hread

/-- End-to-end dispatch consistency: an agreed EPD-group offset plus a
successful dispatch and the wire selector at that offset identify one entry
with the expected offset, message type and target message. -/
theorem dispatch_found_selector_matches_wire
    (data : List Nat) (epd offset selector message : Nat)
    (entries : List DispatchEntry)
    (hoff : groupSelectorOffset epd entries = some offset)
    (hfound : dispatchMessage epd selector entries = DispatchResult.found message)
    (_hwire : readSelectorAt data offset = some selector) :
    ∃ (entry : DispatchEntry),
      entry.selectorOffset = offset ∧ entry.messageType = selector ∧
        entry.message = message := by
  rcases dispatch_found_entry epd selector message entries hfound with
    ⟨entry, hsel, hmsg⟩
  have hmem : entry ∈ entriesForSelector epd selector entries := by
    simp [hsel]
  have hgroup : entry ∈ entriesForEpd epd entries :=
    (List.mem_filter.mp hmem).1
  have hselOff : entry.selectorOffset = offset :=
    group_selector_offset_all_agree epd offset entries entry hoff hgroup
  have hselType : entry.messageType = selector := by
    have hcond := (List.mem_filter.mp hmem).2
    simpa using hcond
  exact ⟨entry, hselOff, hselType, hmsg⟩

#print axioms read_selector_at_some
#print axioms read_selector_at_none
#print axioms read_selector_at_byte_bound
#print axioms dispatch_found_selector_matches_wire

end PlacementProof
