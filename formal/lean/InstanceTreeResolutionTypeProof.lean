import InstanceTreeResolutionProof

namespace PlacementProof

/-- Resolving an active tree path yields a frame on the path, starting at the
tree root and matching the requested message type. -/
theorem tree_paths_resolution_matches
    (tree : InstanceTree) (path : List InstanceFrame)
    (name : Nat) (frame : InstanceFrame)
    (hpath : path ∈ treePaths tree)
    (hres : resolveInstanceType name path = some frame) :
    path.head? = some tree.frame ∧ frame ∈ path ∧ frame.messageType = name := by
  have hheadMember := tree_paths_resolution_head_and_member tree path name frame hpath hres
  exact ⟨hheadMember.1, hheadMember.2,
    resolve_instance_type_matches name path frame hres⟩

#print axioms tree_paths_resolution_matches

end PlacementProof
