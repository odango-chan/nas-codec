import InstanceResolutionIffProof

namespace PlacementProof

/-- Resolution fails exactly when no stack member has the requested message
type. -/
theorem resolve_instance_none_iff_no_matching_member
    (messageType : Nat) (stack : InstanceStack) :
    resolveInstanceType messageType stack = none ↔
      ∀ frame, frame ∈ stack → frame.messageType ≠ messageType := by
  constructor
  · intro hnone frame hmem htype
    rcases resolve_instance_some_of_member messageType stack frame hmem htype with
      ⟨result, hres⟩
    rw [hnone] at hres
    simp at hres
  · intro hno
    cases hres : resolveInstanceType messageType stack with
    | none => rfl
    | some frame =>
        have hm := resolve_instance_member_and_type messageType stack frame hres
        exact False.elim (hno frame hm.1 hm.2)

#print axioms resolve_instance_none_iff_no_matching_member

end PlacementProof
