import RegistryConstructionProof
import RegistryDispatchProof

namespace PlacementProof

/-- Composing the registry constructor with end-to-end dispatch/wire consistency:
any accepted registry result supports the same offset/type/message agreement. -/
theorem build_registry_dispatch_wire_consistent
    (entries built : List DispatchEntry)
    (hbuilt : buildRegistry entries = some built)
    (data : List Nat) (epd selector message : Nat)
    (hfound : dispatchMessage epd selector built = DispatchResult.found message)
    (hwire : ∀ offset, groupSelectorOffset epd built = some offset →
      readSelectorAt data offset = some selector) :
    ∃ (offset : Nat) (entry : DispatchEntry),
      groupSelectorOffset epd built = some offset ∧
        readSelectorAt data offset = some selector ∧
        entry.selectorOffset = offset ∧
        entry.messageType = selector ∧
        entry.message = message := by
  rcases build_registry_sound entries built hbuilt with ⟨hresult, hwell⟩
  subst built
  exact registry_dispatch_wire_consistent entries hwell data epd selector message
    hfound hwire

#print axioms build_registry_dispatch_wire_consistent

end PlacementProof
