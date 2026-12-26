import InstanceTreeHeadMatchProof
import InstanceTreeFallbackProof

namespace PlacementProof

/-- Resolution on an active tree path either returns the matching root frame
immediately or falls back to resolution on the path tail. -/
theorem tree_paths_resolution_cases
    (tree : InstanceTree) (path : List InstanceFrame) (name : Nat)
    (hpath : path ∈ treePaths tree) :
    (tree.frame.messageType = name ∧
        resolveInstanceType name path = some tree.frame) ∨
      (tree.frame.messageType ≠ name ∧
        ∃ rest, path = tree.frame :: rest ∧
          resolveInstanceType name path = resolveInstanceType name rest) := by
  by_cases hmatch : tree.frame.messageType = name
  · exact Or.inl ⟨hmatch,
      tree_paths_resolution_root_of_head_match tree path name hpath hmatch⟩
  · cases path with
    | nil => exact False.elim (tree_paths_nonempty tree [] hpath rfl)
    | cons head rest =>
        have hheadEq : head = tree.frame := by
          simpa using tree_paths_head tree (head :: rest) hpath
        subst head
        have hfallback := resolve_instance_fallback name tree.frame rest hmatch
        exact Or.inr ⟨hmatch, rest, rfl, hfallback⟩

#print axioms tree_paths_resolution_cases

end PlacementProof
