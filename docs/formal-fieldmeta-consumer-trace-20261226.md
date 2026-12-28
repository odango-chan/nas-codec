# NasFieldMetadata — 40 fields to internal member and production consumer trace

Fixed source snapshot: `d8a460dd18ba28580d982c0eba4e633198c044b9`, PR #38 integration branch before this audit's documentation commits.

## Result

- Proto `NasFieldMetadata`: 40 fields.
- 38 fields are read by `convertFieldMeta` and assigned to internal `FieldMeta` members or the `AlternateIEIs` collection.
- 2 fields (`condition_spec_ref`, `notes`) are not copied to the runtime `FieldMeta`.
- Of the 38 internal members, 34 have production read sites in the inspected Runtime call paths; 4 are stored but have no production read site found:
  - `SpecClause`
  - `SpecTable`
  - `SpecDelegation`
  - `DiscriminatorKind`
- `ConsistencyRuleID` is consumed through `references.go` and `message.go`; it is not unused.
- The CSV lists every Proto field, field number, source line, internal member, converter source line, consumer file/line references and status.

## Interpretation

- `SpecClause`, `SpecTable`, `SpecDelegation` are provenance/specification annotations in the current implementation; they do not currently affect wire behavior.
- `DiscriminatorKind` is converted and retained in `FieldMeta`, but no production Runtime read was found in the inspected production source files. It must be treated as “loaded but not consumed”, not as implemented discriminator semantics.
- `condition_spec_ref` and `notes` are not copied into `FieldMeta`; do not treat them as execution conditions.
- All other fields have concrete production references, including Decode/Encode, condition evaluation, layout validation, length/placement, shared-octet/oneof and consistency paths.

This closes the converter → internal member → production read-site mapping for the `NasFieldMetadata` message only. It does not yet prove the semantic meaning of each read, establish every Load guard, or prove Encode/Decode refinement. Other 31 Proto messages remain to be traced to their internal rule structures and execution consumers.

## Next

Continue with the nested rule structures (`NasCondition*`, `NasLayoutStep`, `NasPlacement*`, `NasLengthWidth*`, `NasCount*`, `NasLengthDerivation*`, `NasConsistencyRule`, `NasDelegatedRule`, and message/IE/wire/envelope metadata). For each field, distinguish Load-only validation, Encode-only, Decode-only, both directions, and metadata-only. Then map the resulting runtime behavior to independent `WF(Desc)`, `SemEncode`, and `SemDecode`.
