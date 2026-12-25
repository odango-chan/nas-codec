import Lake
open Lake DSL

package placementProof

lean_lib PlacementProof where
  roots := #[`PlacementProof, `SharedBufferProof, `GoBitLoopProof, `GoByteMaskProof, `GoByteIndexProof, `GoUInt8BridgeProof, `GoByteUpdateProof, `GoByteLoopProof, `LengthBoundaryProof, `LengthMeasureProof, `LengthWidthProof, `LengthWidthNoneIffProof, `LengthWidthSomeIffProof, `LengthCountProof, `LengthExactProof, `ConditionPresenceProof, `BranchSelectionProof, `ReadinessClassificationProof, `ReadinessAggregationProof, `ReadinessReadyIffProof, `ReadinessOutcomeIffProof, `ScopeResolutionProof, `InstanceScopeProof, `InstanceTreeProof, `InstanceTreeResolutionProof, `MessageDispatchProof, `MessageRoundTripProof, `MessageReverseRoundTripProof, `TwoFieldRoundTripProof, `OctetFieldListProof, `FieldListPackingProof, `ByteFieldListProof, `ByteFieldListLengthProof, `OptionalFieldProof, `ErrorBoundaryProof, `ErrorPropagationProof, `FuelTraversalProof, `FuelTraversalSuccessProof, `FuelTraversalFailureProof, `FuelTraversalNoneIffProof, `FuelTraversalSomeIffProof, `FuelTraversalCorrespondenceProof, `FuelTraversalCorrespondenceLengthProof, `DispatchOffsetProof, `HeaderSelectorProof, `MessageRejectionProof, `PlacementValidationProof, `PlacementCompositionProof, `RegistryValidationProof, `RegistryCheckerProof, `RegistryConstructionProof, `RegistryDispatchProof, `RegistryBuildDispatchProof]
