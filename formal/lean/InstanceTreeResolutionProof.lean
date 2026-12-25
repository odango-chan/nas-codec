import InstanceTreeProof
import InstanceScopeProof

namespace PlacementProof

/-- Resolving an active instance-tree path yields a frame on that path and the
path starts at the tree's root frame. -/
theorem tree_paths_resolution_head_and_member
    (tree : InstanceTree) (path : List InstanceFrame)
    (name : Nat) (frame : InstanceFrame)
    (hpath : path ∈ treePaths tree)
    (hres : resolveInstanceType name path = some frame) :
    path.head? = some tree.frame ∧ frame ∈ path := by
  exact ⟨tree_paths_head tree path hpath,
    resolve_instance_member name path frame hres⟩

#print axioms tree_paths_resolution_head_and_member

end PlacementProof
