import OctetFieldListProof

namespace PlacementProof

/-- Executable registry constructor: accept the list only when the Boolean
registry checker succeeds. -/
def buildRegistry (entries : List DispatchEntry) : Option (List DispatchEntry) :=
  if checkRegistry entries = true then some entries else none

theorem build_registry_sound
    (entries result : List DispatchEntry)
    (h : buildRegistry entries = some result) :
    result = entries ∧ RegistryWellFormed entries := by
  unfold buildRegistry at h
  by_cases hcheck : checkRegistry entries = true
  · simp only [hcheck, if_true, Option.some.injEq] at h
    subst result
    exact ⟨rfl, (check_registry_iff_well_formed entries).mp hcheck⟩
  · simp [hcheck] at h

theorem build_registry_complete
    (entries : List DispatchEntry) (hwell : RegistryWellFormed entries) :
    buildRegistry entries = some entries := by
  simp [buildRegistry, (check_registry_iff_well_formed entries).mpr hwell]

theorem build_registry_some_iff
    (entries : List DispatchEntry) :
    buildRegistry entries = some entries ↔ RegistryWellFormed entries := by
  constructor
  · intro h
    exact (build_registry_sound entries entries h).2
  · exact build_registry_complete entries

theorem build_registry_none_iff
    (entries : List DispatchEntry) :
    buildRegistry entries = none ↔ ¬ RegistryWellFormed entries := by
  unfold buildRegistry
  by_cases hcheck : checkRegistry entries = true
  · have hwell := (check_registry_iff_well_formed entries).mp hcheck
    simp [hcheck, hwell]
  · have hnot : ¬ RegistryWellFormed entries := by
      intro hwell
      exact hcheck ((check_registry_iff_well_formed entries).mpr hwell)
    simp [hcheck, hnot]

#print axioms build_registry_sound
#print axioms build_registry_complete
#print axioms build_registry_some_iff
#print axioms build_registry_none_iff

end PlacementProof
