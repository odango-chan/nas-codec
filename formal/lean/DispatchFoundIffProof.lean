import MessageDispatchProof

namespace PlacementProof

/-- A found dispatch result is exactly a singleton selector group whose
message is the found message. -/
theorem dispatch_found_iff_unique_selector
    (epd selector message : Nat) (entries : List DispatchEntry) :
    dispatchMessage epd selector entries = DispatchResult.found message ↔
      ∃ entry, entriesForSelector epd selector entries = [entry] ∧
        entry.message = message := by
  constructor
  · intro h
    by_cases hgroup : entriesForEpd epd entries = []
    · simp [dispatchMessage, hgroup] at h
    · cases hgroup' : entriesForEpd epd entries with
      | nil => exact False.elim (hgroup hgroup')
      | cons head tail =>
          cases hsel : entriesForSelector epd selector entries with
          | nil => simp [dispatchMessage, hgroup', hsel] at h
          | cons entry rest =>
              cases rest with
              | nil =>
                  have hmsg : entry.message = message := by
                    simpa [dispatchMessage, hgroup', hsel] using h
                  exact ⟨entry, rfl, hmsg⟩
              | cons second more =>
                  simp [dispatchMessage, hgroup', hsel] at h
  · rintro ⟨entry, hsel, hmsg⟩
    rw [dispatch_unique epd selector entries entry hsel, hmsg]

#print axioms dispatch_found_iff_unique_selector

end PlacementProof
