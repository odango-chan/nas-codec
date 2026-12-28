# NAS Layout metadata — Proto → internal model → Runtime consumer trace

Fixed source snapshot: `d8a460dd18ba28580d982c0eba4e633198c044b9`, PR #38 integration branch before this audit's documentation commits.

## Scope

- `NasLayoutStep`: 17 fields.
- `NasElementLayoutRule`: 2 fields.
- Total: 19 fields; 18 are converted into internal `LayoutStep` / `ElementLayoutRule` members and have production read sites in the inspected Runtime paths; `NasLayoutStep.notes` is not copied to Runtime.
- The field-by-field CSV records Proto field number/source line, converter line, internal member and production consumer paths.

## Confirmed conversion and execution structure

- `NasElementLayoutRule.element_message` maps to `ElementLayoutRule.ElementMessage`; `steps` is recursively converted by `convertLayoutSteps`.
- `NasLayoutStep` maps to `LayoutStep`. The converter reads the step identity/kind, target field, octet count, length width, rule references, termination metadata, length-from-field, delegation rule and nested steps.
- `shares_discriminator_octet` is read as an optional bool and stored in `LayoutStep.SharesDiscriminatorOctet`; it is consumed by shared-octet/oneof execution paths in `layout_oneof.go`.
- Runtime execution is distributed across `layout_nested.go`, `layout_oneof.go`, `layout_bytes.go`, `length_layout.go`, and the production Decode/Encode entry paths. The CSV gives concrete source-line anchors.

## Load validation and runtime boundary

The Load path checks rule readiness and references, then validates layout/field relationships and constructs placement plans. The execution paths interpret layout steps for sequential fields, nested messages, oneof variants, length-derived fields, repeated/count-bound fields, terminators, shared discriminator octets and delegated boundaries.

This is a source-level conversion and consumer trace, not a proof that every step kind is well-formed or correctly interpreted. The independent meaning of each step kind, its preconditions, cursor/bounds effects, and failure behavior must be specified independently and then connected to the Go implementation.

## Next

Continue with Placement, LengthWidth, Count, LengthDerivation, Consistency and Delegated rule messages, then Message/IE/Wire/Envelope metadata. Use the resulting matrix to define the independent recursive Layout semantics and the corresponding WF/Encode/Decode proof obligations. Do not add isolated theorem modules unless each theorem closes a named dependency in the top-level proof.
