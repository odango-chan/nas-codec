# Rule / File / Message / IE / Wire / Envelope metadata — full consumer trace

Fixed source snapshot: `d8a460dd18ba28580d982c0eba4e633198c044b9`, PR #38 integration branch before this audit's documentation commits.

## Scope and counts

78 fields across nine Proto messages:
- NasRuleDefinition (15)
- NasFileMetadata (10)
- NasMessageMetadata (14)
- NasIeMetadata (11)
- NasMessageWireMetadata (4)
- NasFixedBitRegion (6)
- NasEnvelopeSelectorTerm (3)
- NasEnvelopeMetadata (7)
- NasSpecConflict (8)

Classification from the current source trace:
- CODEC_RUNTIME: 26
- STORED_NO_RUNTIME_READ: 21
- NOT_COPIED: 10
- LOAD_ONLY: 12
- ENCODE_ONLY: 1
- NO_RUNTIME_CONVERTER: 8

Machine-readable field table: `docs/formal-rule-message-wire-envelope-consumer-trace-20261226.csv`.

## Important findings

### Rule registry and RuleDefinition

Rule ID, kind, readiness and structured payloads are converted into the internal Rule registry and consumed by Load validation and Runtime paths for Condition, Layout, Placement, LengthWidth, Alternate IEI, Count, LengthDerivation and Consistency. Delegated is only used by the fail-closed readiness gate; actual delegated layout execution is rejected by Decode and Encode. Rule `spec_ref` and `summary` are stored but not read by Runtime; `readiness_note` is not copied.

### File and message metadata policies

- File `schema_version` and `rules_registry_version` are checked during Load; embedded `rules` populate the registry.
- `specification` and `schema_identity` are copied into Schema fields, but no later Runtime read was found in the audited source paths.
- `field_number_policy`, `iei_mapping_policy`, and `rules_registry_description` are copied into FileMeta but have no Runtime read site.
- Message `message_type_code`, EPD and direction drive dispatch/Encode/Decode; `schema_version` is checked during Load.
- Message `name`, specification/clause/table, significance, mandatory/optional IE counts, field-number policy and `mandatory_header_presence_policy` have no Runtime read site. In particular, `mandatory_header_presence_policy` carries a normative comment requiring all four mandatory header fields to be emitted regardless of Proto3 presence; the string itself is not read or validated. The actual header behavior appears to be implemented directly from the HEADER field layout. This needs an independent semantic check and should not be mistaken for a dynamically enforced policy.

### IE and Wire metadata

- IE value min/max, repetition and value-layout rule ID have concrete Load/Decode/Encode consumers.
- IE `name`, specification, clause and table are stored but no Runtime read was found.
- `definition_source`, `notes`, and `spec_conflicts` are not copied into Runtime. `definition_source` describes externally defined value structures; if such a value requires delegated interpretation, the separate Delegated construct currently fails closed. `spec_conflicts` are described as contradictions affecting encoding, but the Codec does not load or enforce these records. Conflicts that affect wire behavior therefore need an explicit resolved schema decision before use.
- Wire fixed-bit regions and layout rule ID are consumed by Decode/Encode. `value_octets` is read by Encode; no Decode read was found in the current source scan, so its Decode-side role needs confirmation.
- FixedBitRegion bit coordinates and value are consumed by Decode/Encode; `spec_ref` is stored without a Runtime read, and notes are not copied.

### Envelope metadata: Load validation only

Envelope fields and selector terms are converted and checked by `validateEnvelope` in `layout_validation.go:343-450`: role, boundary, selector fields, accepted integer/enum values, opaque payload field, payload format, bounds and final-field placement.

However, Decode and Encode contain no Envelope-specific read path. `MessageType.Envelope` is attached during Load and influences message classification/layout building, but the envelope selector and opaque payload are not actually encoded/decoded by the current codec paths. Treat this as descriptor validation / non-dispatchable wrapper metadata, not as a completed Envelope Codec implementation.

### SpecConflict

All eight `NasSpecConflict` fields have no Runtime converter or registration path. These records are audit metadata only in the current implementation. If a recorded contradiction affects wire encoding, the engine does not interpret its `schema_resolution` or `validator_treatment`; resolve the conflict in the authored schema/decision record before claiming that Codec behavior is covered.

## Proof implications

This trace identifies the remaining independent-semantics requirements:
- make file/message policies either fixed validated invariants or explicit non-semantic documentation fields;
- encode mandatory-header behavior in independent WF/Decode/Encode semantics rather than relying only on prose metadata;
- define how delegated/external value structures are rejected or supported;
- keep Envelope as an explicitly unsupported/non-dispatchable wrapper until its actual Decode/Encode semantics exist;
- do not count SpecConflict audit annotations as executable rules.

This is a source-level consumer audit, not a Lean proof. No production Schema/Runtime/Lean files were modified.
