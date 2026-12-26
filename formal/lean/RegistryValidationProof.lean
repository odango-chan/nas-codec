import HeaderSelectorProof
import ErrorPropagationProof

namespace PlacementProof

/-- A registry-level well-formedness contract: every nonempty EPD group has an
agreed selector offset, and no EPD/selector key occurs more than once. -/
def RegistryWellFormed (entries : List DispatchEntry) : Prop :=
  (∀ epd, entriesForEpd epd entries ≠ [] → groupSelectorOffset epd entries ≠ none) ∧
    (∀ epd selector, (entriesForSelector epd selector entries).length ≤ 1)

theorem registry_well_formed_empty :
    RegistryWellFormed [] := by
  constructor
  · intro epd hgroup
    simp [entriesForEpd] at hgroup
  · intro epd selector
    simp [entriesForSelector, entriesForEpd]

theorem registry_well_formed_selector_at_most_one
    (entries : List DispatchEntry) (hwell : RegistryWellFormed entries)
    (epd selector : Nat) :
    (entriesForSelector epd selector entries).length ≤ 1 :=
  hwell.2 epd selector

theorem registry_well_formed_not_ambiguous
    (entries : List DispatchEntry) (hwell : RegistryWellFormed entries)
    (epd selector : Nat) :
    dispatchMessage epd selector entries ≠ DispatchResult.ambiguous := by
  have hatmost := hwell.2 epd selector
  unfold dispatchMessage
  cases hgroup : entriesForEpd epd entries with
  | nil => simp
  | cons head tail =>
      cases hsel : entriesForSelector epd selector entries with
      | nil => simp
      | cons first rest =>
          rw [hsel] at hatmost
          cases rest with
          | nil => simp
          | cons second more =>
              simp at hatmost

theorem registry_well_formed_group_offset_exists
    (entries : List DispatchEntry) (hwell : RegistryWellFormed entries)
    (epd : Nat) (hgroup : entriesForEpd epd entries ≠ []) :
    ∃ offset, groupSelectorOffset epd entries = some offset := by
  have hnot := hwell.1 epd hgroup
  cases hoff : groupSelectorOffset epd entries with
  | none => exact False.elim (hnot hoff)
  | some offset => exact ⟨offset, rfl⟩

theorem registry_well_formed_selector_unique
    (entries : List DispatchEntry) (hwell : RegistryWellFormed entries)
    (epd selector : Nat) (left right : DispatchEntry)
    (hleft : left ∈ entriesForSelector epd selector entries)
    (hright : right ∈ entriesForSelector epd selector entries) :
    left = right := by
  have hatmost := hwell.2 epd selector
  cases hsel : entriesForSelector epd selector entries with
  | nil => simp [hsel] at hleft
  | cons first rest =>
      rw [hsel] at hatmost
      cases rest with
      | nil =>
          simp only [hsel, List.mem_singleton] at hleft hright
          rw [hleft, hright]
      | cons second more => simp at hatmost

theorem registry_well_formed_dispatch_offset
    (entries : List DispatchEntry) (hwell : RegistryWellFormed entries)
    (epd selector message : Nat)
    (hfound : dispatchMessage epd selector entries = DispatchResult.found message) :
    ∃ (offset : Nat) (entry : DispatchEntry), groupSelectorOffset epd entries = some offset ∧
      entry.selectorOffset = offset ∧ entry.message = message := by
  have hgroup : entriesForEpd epd entries ≠ [] :=
    dispatch_found_implies_group_nonempty epd selector message entries hfound
  rcases registry_well_formed_group_offset_exists entries hwell epd hgroup with
    ⟨offset, hoff⟩
  rcases dispatch_found_selector_offset epd selector offset message entries hoff hfound with
    ⟨entry, hentryOffset, hentryMessage⟩
  exact ⟨offset, entry, hoff, hentryOffset, hentryMessage⟩

#print axioms registry_well_formed_empty
#print axioms registry_well_formed_selector_at_most_one
#print axioms registry_well_formed_not_ambiguous
#print axioms registry_well_formed_group_offset_exists
#print axioms registry_well_formed_selector_unique
#print axioms registry_well_formed_dispatch_offset

end PlacementProof
