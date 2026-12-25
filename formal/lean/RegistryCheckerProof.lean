import ReadinessClassificationProof

namespace PlacementProof

def hasGroupOffset (epd : Nat) (entries : List DispatchEntry) : Bool :=
  match groupSelectorOffset epd entries with
  | none => false
  | some _ => true

def checkRegistry (entries : List DispatchEntry) : Bool :=
  entries.all (fun entry => hasGroupOffset entry.epd entries) &&
    entries.all (fun entry =>
      (entriesForSelector entry.epd entry.messageType entries).length == 1)

theorem has_group_offset_iff
    (epd : Nat) (entries : List DispatchEntry) :
    hasGroupOffset epd entries = true ↔ groupSelectorOffset epd entries ≠ none := by
  unfold hasGroupOffset
  cases groupSelectorOffset epd entries with
  | none => simp
  | some offset => simp

theorem check_registry_sound
    (entries : List DispatchEntry) (h : checkRegistry entries = true) :
    RegistryWellFormed entries := by
  have hboth := Bool.and_eq_true_iff.mp h
  have hgroups := List.all_eq_true.mp hboth.1
  have hselectors := List.all_eq_true.mp hboth.2
  constructor
  · intro epd hgroup
    cases hlist : entriesForEpd epd entries with
    | nil => exact False.elim (hgroup hlist)
    | cons entry rest =>
        have hmemFilter : entry ∈ entriesForEpd epd entries := by
          simp [hlist]
        have hmem : entry ∈ entries := (List.mem_filter.mp hmemFilter).1
        have hepd : entry.epd = epd := by
          have hcond := (List.mem_filter.mp hmemFilter).2
          simpa using hcond
        have hsome := (has_group_offset_iff entry.epd entries).mp
          (hgroups entry hmem)
        simpa [hepd] using hsome
  · intro epd selector
    by_cases hgroup : entriesForEpd epd entries = []
    · simp [entriesForSelector, hgroup]
    · cases hgroup' : entriesForEpd epd entries with
      | nil => exact False.elim (hgroup hgroup')
      | cons entry rest =>
          by_cases hsel : entriesForSelector epd selector entries = []
          · simp [hsel]
          · cases hsel' : entriesForSelector epd selector entries with
            | nil => exact False.elim (hsel hsel')
            | cons selected restSelected =>
                have hmemSel : selected ∈ entriesForSelector epd selector entries := by
                  simp [hsel']
                have hmem : selected ∈ entries := by
                  have hmemGroup := (List.mem_filter.mp hmemSel).1
                  exact (List.mem_filter.mp hmemGroup).1
                have hcond : (selected.messageType == selector) = true :=
                  (List.mem_filter.mp hmemSel).2
                have hselEq : selected.messageType = selector := by
                  simpa using hcond
                have hcondEpd : (selected.epd == epd) = true :=
                  (List.mem_filter.mp (List.mem_filter.mp hmemSel).1).2
                have hepd : selected.epd = epd := by
                  simpa using hcondEpd
                have hlen := hselectors selected hmem
                have hlenEq : (entriesForSelector selected.epd selected.messageType entries).length = 1 := by
                  simpa using hlen
                rw [hepd, hselEq] at hlenEq
                have hlenEq' : (selected :: restSelected).length = 1 := by
                  simpa [hsel'] using hlenEq
                exact Nat.le_of_eq hlenEq'

theorem check_registry_complete
    (entries : List DispatchEntry) (hwell : RegistryWellFormed entries) :
    checkRegistry entries = true := by
  apply Bool.and_eq_true_iff.mpr
  constructor
  · rw [List.all_eq_true]
    intro entry hmem
    have hgroup : entriesForEpd entry.epd entries ≠ [] := by
      intro hempty
      have hmemGroup : entry ∈ entriesForEpd entry.epd entries := by
        simp [entriesForEpd, hmem]
      simp [hempty] at hmemGroup
    have hne := hwell.1 entry.epd hgroup
    exact (has_group_offset_iff entry.epd entries).mpr hne
  · rw [List.all_eq_true]
    intro entry hmem
    have hmemSel : entry ∈ entriesForSelector entry.epd entry.messageType entries := by
      simp [entriesForSelector, entriesForEpd, hmem]
    have hle := hwell.2 entry.epd entry.messageType
    have hpos : 0 < (entriesForSelector entry.epd entry.messageType entries).length :=
      List.length_pos_of_mem hmemSel
    have heq : (entriesForSelector entry.epd entry.messageType entries).length = 1 := by
      omega
    simp [heq]

theorem check_registry_iff_well_formed (entries : List DispatchEntry) :
    checkRegistry entries = true ↔ RegistryWellFormed entries := by
  constructor
  · exact check_registry_sound entries
  · exact check_registry_complete entries

theorem check_registry_empty :
    checkRegistry [] = true := by
  decide

#print axioms has_group_offset_iff
#print axioms check_registry_sound
#print axioms check_registry_complete
#print axioms check_registry_iff_well_formed
#print axioms check_registry_empty

end PlacementProof
