import InstanceScopeProof

namespace PlacementProof

/-- A successful instance resolution returns a member of the instance stack
whose message type is the requested type. -/
theorem resolve_instance_member_and_type
    (messageType : Nat) (stack : InstanceStack) (frame : InstanceFrame)
    (h : resolveInstanceType messageType stack = some frame) :
    frame ∈ stack ∧ frame.messageType = messageType :=
  ⟨resolve_instance_member messageType stack frame h,
    resolve_instance_type_matches messageType stack frame h⟩

#print axioms resolve_instance_member_and_type

end PlacementProof
