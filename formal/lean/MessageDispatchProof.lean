import ScopeResolutionProof

namespace PlacementProof

/-- One dispatchable descriptor message keyed by its EPD and one-octet
message-type selector. -/
structure DispatchEntry where
  epd : Nat
  selectorOffset : Nat
  messageType : Nat
  message : Nat

inductive DispatchResult where
  | unknownEpd
  | unknownMessageType
  | ambiguous
  | found (message : Nat)

def entriesForEpd (epd : Nat) (entries : List DispatchEntry) : List DispatchEntry :=
  entries.filter (fun entry => entry.epd == epd)

def entriesForSelector
    (epd selector : Nat) (entries : List DispatchEntry) : List DispatchEntry :=
  (entriesForEpd epd entries).filter
    (fun entry => entry.messageType == selector)

/-- Abstract model of the Go EPD group/message-type map lookup: unknown EPD,
known EPD with unknown selector, ambiguous duplicate selector, or found message. -/
def dispatchMessage
    (epd selector : Nat) (entries : List DispatchEntry) : DispatchResult :=
  match entriesForEpd epd entries with
  | [] => DispatchResult.unknownEpd
  | _ =>
      match entriesForSelector epd selector entries with
      | [] => DispatchResult.unknownMessageType
      | [entry] => DispatchResult.found entry.message
      | _ => DispatchResult.ambiguous

theorem dispatch_unknown_epd
    (epd selector : Nat) (entries : List DispatchEntry)
    (h : entriesForEpd epd entries = []) :
    dispatchMessage epd selector entries = DispatchResult.unknownEpd := by
  simp [dispatchMessage, h]

theorem dispatch_unknown_message_type
    (epd selector : Nat) (entries : List DispatchEntry)
    (hgroup : entriesForEpd epd entries ≠ [])
    (hselector : entriesForSelector epd selector entries = []) :
    dispatchMessage epd selector entries = DispatchResult.unknownMessageType := by
  cases hgroup' : entriesForEpd epd entries with
  | nil => exact False.elim (hgroup hgroup')
  | cons head tail =>
      simp [dispatchMessage, hgroup', hselector]

theorem dispatch_unique
    (epd selector : Nat) (entries : List DispatchEntry) (entry : DispatchEntry)
    (h : entriesForSelector epd selector entries = [entry]) :
    dispatchMessage epd selector entries = DispatchResult.found entry.message := by
  by_cases hgroup : entriesForEpd epd entries = []
  · have hsel : entriesForSelector epd selector entries = [] := by
      simp [entriesForSelector, hgroup]
    rw [h] at hsel
    cases hsel
  · cases hgroup' : entriesForEpd epd entries with
    | nil => exact False.elim (hgroup hgroup')
    | cons head tail =>
        simp [dispatchMessage, hgroup', h]

theorem dispatch_ambiguous
    (epd selector : Nat) (entries : List DispatchEntry)
    (first second : DispatchEntry) (rest : List DispatchEntry)
    (h : entriesForSelector epd selector entries = first :: second :: rest) :
    dispatchMessage epd selector entries = DispatchResult.ambiguous := by
  by_cases hgroup : entriesForEpd epd entries = []
  · have hsel : entriesForSelector epd selector entries = [] := by
      simp [entriesForSelector, hgroup]
    rw [h] at hsel
    cases hsel
  · cases hgroup' : entriesForEpd epd entries with
    | nil => exact False.elim (hgroup hgroup')
    | cons head tail =>
        simp [dispatchMessage, hgroup', h]

theorem dispatch_found_implies_group_nonempty
    (epd selector message : Nat) (entries : List DispatchEntry)
    (h : dispatchMessage epd selector entries = DispatchResult.found message) :
    entriesForEpd epd entries ≠ [] := by
  intro hempty
  simp [dispatchMessage, hempty] at h

theorem dispatch_found_selector_nonempty
    (epd selector message : Nat) (entries : List DispatchEntry)
    (h : dispatchMessage epd selector entries = DispatchResult.found message) :
    entriesForSelector epd selector entries ≠ [] := by
  by_cases hgroup : entriesForEpd epd entries = []
  · simp [dispatchMessage, hgroup] at h
  · intro hsel
    cases hgroup' : entriesForEpd epd entries with
    | nil => exact False.elim (hgroup hgroup')
    | cons head tail =>
        simp [dispatchMessage, hgroup', hsel] at h

theorem dispatch_ambiguous_blocks_lookup
    (epd selector : Nat) (entries : List DispatchEntry)
    (first second : DispatchEntry) (rest : List DispatchEntry)
    (h : entriesForSelector epd selector entries = first :: second :: rest) :
    dispatchMessage epd selector entries = DispatchResult.ambiguous :=
  dispatch_ambiguous epd selector entries first second rest h

#print axioms dispatch_unknown_epd
#print axioms dispatch_unknown_message_type
#print axioms dispatch_unique
#print axioms dispatch_ambiguous
#print axioms dispatch_found_implies_group_nonempty
#print axioms dispatch_found_selector_nonempty
#print axioms dispatch_ambiguous_blocks_lookup

end PlacementProof
