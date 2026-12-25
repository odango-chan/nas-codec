import InstanceTreeResolutionProof

namespace PlacementProof

/-- If an active tree path's root frame matches the requested message type,
resolution returns that root frame immediately. -/
theorem tree_paths_resolution_root_of_head_match
    (tree : InstanceTree) (path : List InstanceFrame) (name : Nat)
    (hpath : path ∈ treePaths tree)
    (hmatch : tree.frame.messageType = name) :
    resolveInstanceType name path = some tree.frame := by
  cases path with
  | nil => exact False.elim (tree_paths_nonempty tree [] hpath rfl)
  | cons head rest =>
      have hheadEq : head = tree.frame := by
        simpa using tree_paths_head tree (head :: rest) hpath
      subst head
      subst name
      simp [resolveInstanceType]

#print axioms tree_paths_resolution_root_of_head_match

end PlacementProof
