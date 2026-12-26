import PlacementValidationProof

namespace PlacementProof

/-- One active dynamic message instance on the path from the current message to
the root. The instance id distinguishes repeated instances of the same message
type; `messageType` is the lexical declaration key used for nearest lookup. -/
structure InstanceFrame where
  instanceId : Nat
  messageType : Nat

abbrev InstanceStack := List InstanceFrame

/-- Resolve a message-type reference by walking active instances from the
current (innermost) instance outward. -/
def resolveInstanceType (messageType : Nat) : InstanceStack → Option InstanceFrame
  | [] => none
  | frame :: outer =>
      if frame.messageType = messageType then
        some frame
      else
        resolveInstanceType messageType outer

theorem resolve_instance_empty (messageType : Nat) :
    resolveInstanceType messageType [] = none := rfl

theorem resolve_instance_nearest
    (messageType : Nat) (frame : InstanceFrame) (outer : InstanceStack)
    (h : frame.messageType = messageType) :
    resolveInstanceType messageType (frame :: outer) = some frame := by
  simp [resolveInstanceType, h]

theorem resolve_instance_fallback
    (messageType : Nat) (frame : InstanceFrame) (outer : InstanceStack)
    (h : frame.messageType ≠ messageType) :
    resolveInstanceType messageType (frame :: outer) =
      resolveInstanceType messageType outer := by
  simp [resolveInstanceType, h]

theorem resolve_instance_shadows_outer
    (messageType : Nat) (frame : InstanceFrame) (outer : InstanceStack)
    (h : frame.messageType = messageType) :
    resolveInstanceType messageType (frame :: outer) = some frame :=
  resolve_instance_nearest messageType frame outer h

theorem resolve_instance_member
    (messageType : Nat) (stack : InstanceStack) (frame : InstanceFrame)
    (h : resolveInstanceType messageType stack = some frame) :
    frame ∈ stack := by
  induction stack with
  | nil => simp [resolveInstanceType] at h
  | cons head rest ih =>
      by_cases hmatch : head.messageType = messageType
      · simp only [resolveInstanceType, if_pos hmatch, Option.some.injEq] at h
        subst h
        simp
      · simp only [resolveInstanceType, if_neg hmatch] at h
        exact List.mem_cons_of_mem head (ih h)

theorem resolve_instance_type_matches
    (messageType : Nat) (stack : InstanceStack) (frame : InstanceFrame)
    (h : resolveInstanceType messageType stack = some frame) :
    frame.messageType = messageType := by
  induction stack with
  | nil => simp [resolveInstanceType] at h
  | cons head rest ih =>
      by_cases hmatch : head.messageType = messageType
      · simp only [resolveInstanceType, if_pos hmatch, Option.some.injEq] at h
        subst h
        exact hmatch
      · simp only [resolveInstanceType, if_neg hmatch] at h
        exact ih h

theorem resolve_instance_not_sibling
    (messageType : Nat) (activePath : InstanceStack) (frame : InstanceFrame)
    (h : resolveInstanceType messageType activePath = some frame)
    (hnot : frame ∉ activePath) : False :=
  hnot (resolve_instance_member messageType activePath frame h)

#print axioms resolve_instance_empty
#print axioms resolve_instance_nearest
#print axioms resolve_instance_fallback
#print axioms resolve_instance_shadows_outer
#print axioms resolve_instance_member
#print axioms resolve_instance_type_matches
#print axioms resolve_instance_not_sibling

end PlacementProof
