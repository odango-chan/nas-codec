# CiotSmallDataContainer evidence index (2026-12-26)

This index collects the current fixed-baseline evidence for the first real
instance. It is a navigation/status document, not a new proof claim.

## Status in one table

| T0–T5 | Status | Evidence | What is missing |
|---|---|---|---|
| T0 Load fidelity | partial: source trace + executable loaded-metadata test + Lean snapshots | [load-fidelity trace](ciot-instance-load-fidelity-trace-20261226.md), [loaded metadata](ciot-instance-loaded-metadata-20261226.txt), `TestCandidateDescriptorCiotLoadMetadataFidelity` | no `load_wf_sound` / `load_metadata_faithful` Lean proof; nested field metadata mostly package-internal test access |
| T1 Decode | partial model-level | `CiotContainerValidityProof`, `CiotContainerCharacterizationProof`, decode negative tests | no generic schema proof; no Go refinement; reserved DDX=3 mismatch |
| T2 Encode | partial model-level | `CiotContainerSemanticsProof`, validity, field-level and encode-negative tests | no generic schema proof; no Go refinement; encode error semantics not modeled as a Lean failure type |
| T3 Round-trip | partial model-level | `decode_encode_ciot`, `encode_decode_ciot`, `decodeCiot_some_iff`, field-level tests | only Ciot instance, no generic layout/condition/repeated/nested/placement theorem |
| T4 Termination/resource | missing for Go | abstract existing F08 lemmas only | no Go loop/fuel/termination connection |
| T5 Go correspondence | missing | [Go call-path trace](ciot-instance-go-call-path-trace-20261226.md), field/negative/boundary tests | no Lean state relation or `runtime_decode_refines` / `runtime_encode_refines` proof |

## Evidence artifacts

### Baseline / dependency closure

- [ciot-instance-baseline-and-closure-20261226.md](ciot-instance-baseline-and-closure-20261226.md)
- [T0–T8 status under Owner v0.17](ciot-instance-t0-t8-status-20261226.md)
- [P1 Schema language / P2 protocol requirement matrix](ciot-instance-p1-p2-requirement-matrix-20261226.md)
- [P1 Schema language specification draft (repo-side)](formal-schema-language-spec-draft-20261226.md)
- [NAS P2 message matrix — 58 loaded messages](nas-p2-message-matrix-20261226.md)
- [NAS P2 rule/layout/format inventory](nas-p2-rule-inventory-20261226.md)
- [NAS P2 rule readiness gap inventory](nas-p2-rule-readiness-20261226.md)
- [NAS P2 gap register](nas-p2-gap-register-20261226.md)
- [ciot-instance-theorem-closure-20261226.csv](ciot-instance-theorem-closure-20261226.csv)
- [ciot-instance-loaded-metadata-20261226.txt](ciot-instance-loaded-metadata-20261226.txt)
- [ciot-instance-test-evidence-20261226.txt](ciot-instance-test-evidence-20261226.txt)
- [ciot-instance-lean-eval-20261226.txt](ciot-instance-lean-eval-20261226.txt)

Key closure finding: the six Ciot root theorems have a 10-theorem actual Lean
call closure, all inside the Ciot modules. No pre-existing F01–F06 theorem is
actually called by those roots.

### Lean model-level modules

- `CiotContainerSemanticsProof.lean`: `decode_encode_ciot`, `encode_decode_ciot`.
- `CiotContainerValidityProof.lean`: `decodeCiot_some_legal`, `encodeCiot_octets_valid`.
- `CiotContainerCharacterizationProof.lean`: `decodeCiot_some_iff`, `decodeCiot_none_iff`.
- `CiotDescriptorInstantiationProof.lean`: field-coordinate snapshot and
  `ciot_cp_header_projection` / `ciot_sms_header_projection` /
  `ciot_location_header_projection` / `ciot_encoded_payload_projection`.
- `CiotDescriptorRulesProof.lean`: `ciot_layout_snapshots`,
  `ciot_condition_bindings_snapshot`, `ciot_length_derivation_snapshot`.
- `CiotFirstOctetProof.lean`: `ciot_cp_first_octet_range`,
  `ciot_invalid_data_type_range`, `ciot_first_octet_ranges`.
- `CiotOccurrenceSnapshotProof.lean`: `ciot_occurrence_snapshot`.
- `CiotInstanceSummaryProof.lean`: `ciot_model_correct`,
  `ciot_descriptor_snapshot_complete`.
- `GenericCoreSemanticsProof.lean`: independent `CoreDesc` (`fixed` / `bytes1` / `bytes2` / `bytes1Min` / `bytes2Min`)
  with `WellFormed`, `decodeCore`, `encodeCore`, `LegalCoreValues` and
  `decodeCore_encodeCore`, `encodeCore_decodeCore` plus helper theorems; ten
  length-prefix encode/decode connection theorems to
  `encodeBigEndianOctets`/`readLengthAt` (including `bytes1Min`/`bytes2Min`),
  and sequential append composition (`decodeCoreSteps_append`, `decodeCore_append`,
  `encodeCore_append` and tail helpers).
- `GenericVariantSemanticsProof.lean`: simple whole-tag-octet `VariantDesc` over
  `CoreDesc` bodies with `findVariantBranch`, `decodeVariant`, `encodeVariant`
  and seven theorems including WF tag-distinctness → branch lookup and
  `decodeVariant_eq_some_iff` / `decodeVariant_eq_none_iff` success/failure characterization.

Snapshot counts at this HEAD: 87 proof modules, 372 theorem declarations,
357 axiom-audit records.

### T0 executable evidence

- `TestCandidateDescriptorCiotLoadMetadataFidelity` (passes with pinned
  candidate Descriptor; package-internal loaded metadata assertions).
- [Loaded-metadata test ↔ Lean snapshot mapping](ciot-instance-load-snapshot-mapping-20261226.md).

### T1/T2 executable evidence

- `TestCandidateDescriptorCiotFieldLevelEvidence`: from-scratch
  ControlPlaneServiceRequest + independent CP/SMS/location field inputs and
  expected full wires.
- `TestCandidateDescriptorCiotNegativeEvidence`: six decode negatives and a
  zero-length location boundary.
- `TestCandidateDescriptorCiotEncodeNegativeEvidence`: three Encode negatives.
- `TestCandidateDescriptorCiotBoundaryEvidence`: CP min and CP/SMS/location
  maximum value-length boundaries.
- `TestCandidateDescriptorCiotFirstOctetEvidence`: exhaustive first-octet scan
  (256 values; reserved DDX=3 excluded).
- `TestCandidateDescriptorCiotLayoutStateEvidence`: direct production
  `decodeLayout` cursor consumption for CP/SMS/location values.
- `TestCandidateDescriptorCiotEncodeLayoutStateEvidence`: direct production
  `encodeLayout` value bytes for CP/SMS/location fields.

All are in the Go workflow's required candidate-descriptor test list.

### T5 source trace

- [ciot-instance-go-call-path-trace-20261226.md](ciot-instance-go-call-path-trace-20261226.md):
  production Decode/Encode function paths, `layoutDecoder` / `layoutEncoder`
  state, candidate Lean/Go correspondences and missing obligations.

## Unresolved counterexample

Reserved DDX=3 is accepted by production Runtime in both CP and location
branches, while Lean `LegalCiot` requires `ddx < 3`:

- CP vector `7e004f016f031fffb2` (value `1f ff b2`)
- location vector `7e004f016f025800` (value `58 00`)

Tracked in nas-codec #127 and ca-schemas #57. No reserved-DDX classification
or fix was made here; no positive/negative vector for it is in the required
tests.

Additional P2 gap: TS 24.501 says spare data type values "shall be ignored",
while Runtime rejects data type 3 as `ONEOF_SELECTION`; tracked in #133.

## What this does not claim

- It is not an end-to-end Ciot completion proof.
- It is not a generic Codec proof.
- It is not a Go ↔ Lean refinement theorem.
- It does not restore `contexts.csv` or produce full R4 results.
