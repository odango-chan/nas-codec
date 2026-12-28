# NAS Options Proto — 226-field end-to-end static trace summary

Source snapshot for field extraction: `d8a460dd18ba28580d982c0eba4e633198c044b9`.
Current branch: `integration/nas-codec-candidate-20261225`.
Master field table: `docs/formal-proto-field-consumer-master-20261226.csv`.

## Coverage

- 32 Proto messages
- 226 message fields
- 25 enums / 130 enum values (enumeration inventory remains a separate audit)
- 226 unique fields merged from the converter inventory and six consumer-trace slices
- 0 unmatched detailed rows
- 0 untraced fields after merge

## Unified consumer classification

- HAS_PRODUCTION_READ: 152
- STORED_NO_RUNTIME_READ: 37
- NOT_COPIED: 16
- LOAD_ONLY: 12
- NO_RUNTIME_CONVERTER: 8
- ENCODE_ONLY: 1

Interpretation:
- HAS_PRODUCTION_READ means a production Load/validation/Codec consumer was identified; it does not imply that every such field affects wire bytes.
- LOAD_ONLY means the field is read only while validating/constructing the Descriptor or envelope wrapper.
- ENCODE_ONLY means the field has an Encode read site but no Decode read site was found.
- STORED_NO_RUNTIME_READ means it is converted/stored but no production read site was found in the audited call paths.
- NOT_COPIED means the field is intentionally not copied into the runtime model by the current converter.
- NO_RUNTIME_CONVERTER means the message/field has no Runtime conversion path.

The master CSV combines, per field: Proto number/type/cardinality/source line, converter, conversion status, internal member, converter line, Load entry, validation path, production consumer path, consumer status and notes.

## Major semantic gaps identified

1. **Stored but unused fields:** 36 fields are converted/stored but no production read was found. These include provenance/summary/policy fields, Condition context descriptions, FieldMeta Spec annotations, `DiscriminatorKind`, the per-case LengthDerivation discriminator, `NasAlternateIei.spec_ref`, and most Delegated payload details. Each must be classified as descriptive metadata, redundant, or an unimplemented semantic requirement.
2. **Not copied to Runtime:** 16 fields are omitted by converters, mainly notes, provenance, readiness notes and IE conflict annotations.
3. **No converter:** all eight `NasSpecConflict` fields are not loaded into the Codec. They cannot be treated as executable conflict-resolution rules.
4. **Delegated:** Decode/Encode reject delegated layout execution with `ErrDelegationRequired`; current support is fail-closed only.
5. **Envelope:** Load validates the wrapper metadata, but Decode/Encode have no envelope-specific path. This is not full envelope Codec support.
6. **Mandatory header policy:** the message metadata field is stored but not read/validated; the required-header behavior appears implemented directly from HEADER layout. It must be stated and proved as an invariant, not inferred from the policy string.
7. **Wire value octets:** Encode reads `value_octets`; no Decode consumer was found. Confirm whether Decode relies on another framing boundary or is missing a check.

## Next proof work

The 226-field inventory is now suitable as the source-to-runtime trace input for defining the independent Descriptor AST and `WF(Desc)`. The next step is not to prove each field independently. Instead:
- derive a finite supported DSL constructor set from the fields actually consumed;
- state exact WF predicates for references, ranges, presence, rule-kind/payload, length/count, layout/placement, and unsupported constructs;
- define independent Encode/Decode semantics for those constructors;
- prove Go Load/Encode/Decode refinement to that model;
- explicitly reject or exclude unsupported Delegated/Envelope constructs until implemented.

No production Schema, Go Runtime or Lean proof was changed by this static trace. No PR was merged, marked Ready, tagged or released.
