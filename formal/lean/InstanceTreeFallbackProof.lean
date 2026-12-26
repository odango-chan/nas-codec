import InstanceTreeResolutionProof

namespace PlacementProof

/-- If an active tree path's root frame does not match the requested message
type, resolution on the full path is resolution on the path tail. -/
theorem tree_paths_resolution_tail_of_head_mismatch
    (tree : InstanceTree) (path : List InstanceFrame)
    (name : Nat) (frame : InstanceFrame)
    (hpath : path ∈ treePaths tree)
    (hhead : tree.frame.messageType ≠ name)
    (hres : resolveInstanceType name path = some frame) :
    ∃ rest, path = tree.frame :: rest ∧ resolveInstanceType name rest = some frame := by
  cases path with
  | nil => exact False.elim (tree_paths_nonempty tree [] hpath rfl)
  | cons head rest =>
      have hheadEq : head = tree.frame := by
        simpa using tree_paths_head tree (head :: rest) hpath
      subst head
      have hfallback := resolve_instance_fallback name tree.frame rest hhead
      refine ⟨rest, rfl, ?_⟩
      rwa [hfallback] at hres

#print axioms tree_paths_resolution_tail_of_head_mismatch

end PlacementProof
