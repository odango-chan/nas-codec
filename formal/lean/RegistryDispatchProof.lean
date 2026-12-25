import ReadinessAggregationProof

namespace PlacementProof

/-- End-to-end consistency: a well-formed registry and a successful dispatch,
with the wire selector present at the agreed EPD offset, identify one entry
whose offset, message type and target message all agree. -/
theorem registry_dispatch_wire_consistent
    (entries : List DispatchEntry) (hwell : RegistryWellFormed entries)
    (data : List Nat) (epd selector message : Nat)
    (hfound : dispatchMessage epd selector entries = DispatchResult.found message)
    (hwire : ∀ offset, groupSelectorOffset epd entries = some offset →
      readSelectorAt data offset = some selector) :
    ∃ (offset : Nat) (entry : DispatchEntry),
      groupSelectorOffset epd entries = some offset ∧
        readSelectorAt data offset = some selector ∧
        entry.selectorOffset = offset ∧
        entry.messageType = selector ∧
        entry.message = message := by
  rcases dispatch_found_entry epd selector message entries hfound with
    ⟨entry, hsel, hmsg⟩
  have hmemSel : entry ∈ entriesForSelector epd selector entries := by
    simp [hsel]
  have hmemGroup : entry ∈ entriesForEpd epd entries :=
    (List.mem_filter.mp hmemSel).1
  have hgroupNonempty : entriesForEpd epd entries ≠ [] := by
    intro hempty
    simp [hempty] at hmemGroup
  rcases registry_well_formed_group_offset_exists entries hwell epd hgroupNonempty with
    ⟨offset, hoff⟩
  have hwireOffset := hwire offset hoff
  have hoffset : entry.selectorOffset = offset :=
    group_selector_offset_all_agree epd offset entries entry hoff hmemGroup
  have htype : entry.messageType = selector := by
    have hcond := (List.mem_filter.mp hmemSel).2
    simpa using hcond
  exact ⟨offset, entry, hoff, hwireOffset, hoffset, htype, hmsg⟩

#print axioms registry_dispatch_wire_consistent

end PlacementProof
