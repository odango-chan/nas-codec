import InstanceResolutionSoundnessProof

namespace PlacementProof

/-- A stack containing a frame with the requested message type resolves to some
frame (at least that member). -/
theorem resolve_instance_some_of_member
    (messageType : Nat) (stack : InstanceStack) (frame : InstanceFrame)
    (hmem : frame ∈ stack) (htype : frame.messageType = messageType) :
    ∃ result, resolveInstanceType messageType stack = some result := by
  induction stack with
  | nil => simp at hmem
  | cons head rest ih =>
      by_cases hhead : head.messageType = messageType
      · exact ⟨head, by simp [resolveInstanceType, hhead]⟩
      · rcases List.mem_cons.mp hmem with rfl | hrest
        · exact False.elim (hhead htype)
        · rcases ih hrest with ⟨result, hres⟩
          exact ⟨result, by simp [resolveInstanceType, hhead, hres]⟩

#print axioms resolve_instance_some_of_member

end PlacementProof
