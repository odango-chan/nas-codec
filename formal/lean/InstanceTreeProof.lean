import RegistryCheckerProof

namespace PlacementProof

/-- A dynamic message-instance tree. Every child instance is reachable through
its parent, so the active path for a node is its root-to-node path. -/
structure InstanceTree where
  frame : InstanceFrame
  children : List InstanceTree

/-- All root-to-node active paths in an instance tree. -/
def treePaths : InstanceTree → List (List InstanceFrame)
  | ⟨frame, children⟩ =>
      [[frame]] ++
        children.flatMap (fun child =>
          (treePaths child).map (fun path => frame :: path))

theorem tree_paths_root_mem (tree : InstanceTree) :
    [tree.frame] ∈ treePaths tree := by
  cases tree
  simp [treePaths]

theorem tree_paths_nil_not_mem (tree : InstanceTree) :
    [] ∉ treePaths tree := by
  cases tree with
  | mk frame children =>
      simp [treePaths, List.mem_flatMap]

theorem tree_paths_nonempty
    (tree : InstanceTree) (path : List InstanceFrame)
    (h : path ∈ treePaths tree) :
    path ≠ [] := by
  intro hnil
  apply tree_paths_nil_not_mem tree
  simpa [hnil] using h

theorem tree_paths_head
    (tree : InstanceTree) (path : List InstanceFrame)
    (h : path ∈ treePaths tree) :
    path.head? = some tree.frame := by
  cases tree with
  | mk frame children =>
      simp only [treePaths, List.mem_append, List.mem_singleton, List.mem_flatMap,
        List.mem_map] at h
      rcases h with hroot | ⟨child, _hchild, inner, hinner, rfl⟩
      · subst path
        rfl
      · simp

theorem tree_paths_child
    (tree : InstanceTree) (child : InstanceTree)
    (path : List InstanceFrame)
    (hchild : child ∈ tree.children)
    (hpath : path ∈ treePaths child) :
    tree.frame :: path ∈ treePaths tree := by
  cases tree with
  | mk frame children =>
      simp only [treePaths]
      apply List.mem_append_right
      apply List.mem_flatMap.mpr
      refine ⟨child, hchild, ?_⟩
      exact List.mem_map.mpr ⟨path, hpath, rfl⟩

#print axioms tree_paths_root_mem
#print axioms tree_paths_nil_not_mem
#print axioms tree_paths_nonempty
#print axioms tree_paths_head
#print axioms tree_paths_child

end PlacementProof
