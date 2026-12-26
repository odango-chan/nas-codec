import InstanceResolutionExistenceProof

namespace PlacementProof

/-- Resolution succeeds exactly when the stack contains a frame with the
requested message type. -/
theorem resolve_instance_some_iff_exists_member
    (messageType : Nat) (stack : InstanceStack) :
    (∃ frame, resolveInstanceType messageType stack = some frame) ↔
      ∃ frame, frame ∈ stack ∧ frame.messageType = messageType := by
  constructor
  · rintro ⟨frame, h⟩
    exact ⟨frame, resolve_instance_member_and_type messageType stack frame h⟩
  · rintro ⟨frame, hmem, htype⟩
    exact resolve_instance_some_of_member messageType stack frame hmem htype

#print axioms resolve_instance_some_iff_exists_member

end PlacementProof
