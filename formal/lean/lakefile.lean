import Lake
open Lake DSL

package placementProof

lean_lib PlacementProof where
  roots := #[`PlacementProof, `SharedBufferProof, `GoBitLoopProof, `GoByteMaskProof, `GoByteIndexProof, `GoUInt8BridgeProof, `GoByteUpdateProof, `GoByteLoopProof, `LengthBoundaryProof, `LengthMeasureProof, `LengthWidthProof, `LengthCountProof, `ConditionPresenceProof, `BranchSelectionProof, `ScopeResolutionProof, `InstanceScopeProof, `MessageDispatchProof, `MessageRoundTripProof, `MessageReverseRoundTripProof, `ErrorBoundaryProof, `ErrorPropagationProof, `DispatchOffsetProof, `HeaderSelectorProof, `MessageRejectionProof, `PlacementValidationProof, `PlacementCompositionProof, `RegistryValidationProof]
