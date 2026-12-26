# Placement / LengthWidth / Count / LengthDerivation — consumer trace

Fixed source snapshot: `d8a460dd18ba28580d982c0eba4e633198c044b9`, PR #38 integration branch before this audit's documentation commits.

## Scope and result

38 Proto fields across eight messages:
- NasPlacementRule (3) and NasPlacementSegment (4);
- NasLengthWidthRule (2) and NasLengthWidthCase (4);
- NasCountRule (8) and NasCountCase (5);
- NasLengthDerivationRule (7) and NasLengthDerivationCase (5).

Current source trace:
- 36 fields are converted and have a Runtime consumer path identified;
- 1 field (`NasPlacementSegment.notes`) is not copied to Runtime;
- 1 field (`NasLengthDerivationCase.discriminator_field`) is converted into `LengthDerivationCase.DiscriminatorField` but no production Runtime read was found.

The CSV records field numbers, Proto line numbers, internal members, converter line numbers, consumer functions/source lines and status.

## Load validation and execution

### Placement

- `validateRulePayloadReferences` validates Placement shape and every segment field reference.
- `buildPlacementPlan` validates anchor field/oneof, segment membership, same-rule binding, duplicate ownership, decoder-only restrictions and the relationship between placement fields and the declared segments.
- Placement plans are then consumed by the Decode and Encode after-anchor paths; shared-octet segment boundaries are checked by the placement compiler.

### LengthWidth

- `checkLengthWidthRule` validates the default width, case discriminator name, case width, direction and duplicate discriminator/direction cases.
- `evaluateLengthWidthRule` reads the discriminator value, applies direction matching and selects the declared case width or default width.

### Count

- Load validates count/list/discriminator/case-list references through `validateRulePayloadReferences`.
- `deriveCount` selects the default or discriminator-specific source, then derives either a constant or encoded list length.
- `matchCountCase` matches integer or enum values.
- `validateCountBounds` applies MinCount/MaxCount; repeated-element Decode checks the encoded count against actual decoded element count and derived count.

### LengthDerivation

- Load validates the length field, optional measured field, optional rule-level discriminator and referenced LengthWidth rule.
- `effectiveLengthMeasure` uses the rule-level `LengthDerivationRule.DiscriminatorField` to choose among cases, then interprets measure and constant octets.
- Encode resolves pending length values and checks measured field presence/cardinality and `includes_length_field_itself`.

## Important discrepancy: case-level discriminator field

`NasLengthDerivationCase.discriminator_field` is converted at `metadata.go:1807` into `LengthDerivationCase.DiscriminatorField`. However, the inspected production consumer `length_layout.go` reads only the parent `LengthDerivationRule.DiscriminatorField` (lines 96–113); `matchLengthDerivationCase` reads `WhenValues`, `WhenEnumValues`, `Measure`, and `ConstantOctets`, not the case-level discriminator field. No consumer was found for `LengthDerivationCase.DiscriminatorField` in the inspected production paths.

This is not automatically a bug: the field may be a redundant legacy annotation, or it may represent an intended per-case override that Runtime never implemented. The current contract has no comment clarifying this. Do not silently delete it or claim it is implemented. Compare the Schema authoring usage and protocol meaning, then decide explicitly whether to remove it from the contract, validate it equals the parent discriminator, or implement the intended per-case behavior. Any choice must update `WF(Desc)` and the Runtime refinement obligation.

## Next

Continue Consistency, Delegated, Message, IE, Wire and Envelope metadata. Then consolidate the field matrix into the independent Descriptor AST and WF rules. Only after that should Lean proofs be added for the actual supported construct semantics.
