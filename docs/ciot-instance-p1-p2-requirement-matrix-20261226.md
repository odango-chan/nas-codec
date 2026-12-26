# CiotSmallDataContainer — P1 Schema language and P2 protocol requirement matrix (2026-12-26)

This matrix follows Owner v0.17 direction (P1 Schema language specification and
P2 NAS protocol requirement matrix). It is a requirements/status review for the
fixed Ciot instance, not a new proof claim.

Repo-side P1 language draft:
[formal-schema-language-spec-draft-20261226.md](formal-schema-language-spec-draft-20261226.md).
Generic 58-message P2 inventory:
[nas-p2-message-matrix-20261226.md](nas-p2-message-matrix-20261226.md).

Baseline: TS 24.501 V19.6.2 clause 9.11.3.18B; ca-schemas PR #52 head
`be93b0e`; Descriptor SHA-256
`358028E28380F468D3FE24177C68C0D530D4CDD4CB87B4EEAB190AC988C52E84`;
Runtime tree `3cadb10`; Lean snapshot 85 modules / 345 theorem declarations /
330 audits.

## P1 — Schema language constructs used by the Ciot instance

| Schema construct | Loaded/actual evidence | Lean/model status | Gap |
|---|---|---|---|
| message and field names/numbers | `ControlPlaneServiceRequest` field 7, `CiotSmallDataContainer`, branch messages; loaded metadata test | snapshot names/field number in `ciot_occurrence_snapshot` | no generic `Load` fidelity theorem |
| IEI / TLV occurrence | loaded occurrence: IEI 111, width 8, format 5, category 4, presence 2, length indicator 1, value 2..255, encoding order 7 | `ciot_occurrence_snapshot` | no proof that occurrence framing is preserved by `Load` |
| fixed bit coordinates | data_type 1/8/3; CP ddx 1/5/2; PDU identity 1/3/3; SMS spare 1/5/5; location spare 1/3/3; length 2/8/8 | `ciotDescriptorSnapshot`, `ciot_descriptor_snapshot_coordinates` | snapshot is manual alignment to test evidence |
| enum value domain / reserved codes | `CiotDataContainerDataType` values 0,1,2; `CiotDownlinkDataExpected` reserved 3 | `LegalCiot` currently requires `ddx < 3` | **Runtime accepts reserved DDX=3; #127 / ca-schemas #57** |
| condition rules | three biconditional data-type bindings, scope both, enum values | `ciot_condition_bindings_snapshot` | no generic condition evaluator proof; spare data type policy #133 |
| oneof / shared discriminator octet | container layout: data-type field, contents oneof with `SharesDiscriminatorOctet:true`; CP/SMS/location branch layouts | `ciot_layout_snapshots`; field projections in `CiotDescriptorInstantiationProof` | no generic shared-octet interpreter proof |
| length derivation | `R-5GMM-CIOT-ADDITIONAL-INFORMATION-LENGTH`: length field, measured field, named-field-octet measure | `ciot_length_derivation_snapshot` | no generic length/count proof for all rules |
| value bounds / min-max | CP/SMS payload 1..254; location additional/payload 0..253; IE value 2..255 | `LegalCiot`; boundary tests pass | model range is not connected to Go `Load` |
| value source derived | location `length_of_additional_information` value_source derived | occurrence/length snapshots; model uses `additionalInfo.length` | no generic derived-field proof |
| direction | TS clause says DDX only used UE→network | Lean `CiotMessage` has no direction field | not modeled/enforced; no direction-specific tests |
| readiness/executability | loaded Ciot rules readiness=1 (executable) | not represented in Lean snapshot | no generic readiness audit in Lean |
| DELEGATED_PAYLOAD / unsupported operations | not used by this Ciot instance | n/a | generic delegated behavior remains outside the instance |

## P2 — NAS protocol requirement matrix for clause 9.11.3.18B

Source: TS 24.501 V19.6.2, local spec text lines 26242 onward.

| Requirement | Evidence/status | Gap |
|---|---|---|
| CIoT small data container is a type 4 IE, min total 4 octets, max total 257 octets | Schema value min 2/max 255, TLV framing; boundary tests CP/SMS/location value 2..255 | no generic TLV/IE length proof |
| Data type octet 3 bits 8–6: 000 CP, 001 SMS, 010 location | loaded field coordinate, condition bindings, first-octet scan | no generic condition/shared-octet proof |
| All other data type values are spare and shall be ignored | Runtime currently rejects data type 3 as `ONEOF_SELECTION`; test currently asserts this | **new issue #133; protocol behavior needs Owner/Schema decision** |
| CP: PDU session identity bits 3–1, values 0..7 | CP field snapshot; first-octet and field tests | no generic bit-field proof |
| CP: DDX bits 5–4, codes 0..2; 11 reserved | Lean model requires <3; Runtime accepts 3 | **#127 / ca-schemas #57** |
| CP: user data follows first octet; length 1..254 | field-level and boundary tests; model `LegalCiot` | no Go/Lean refinement |
| SMS: bits 5–1 spare and shall be zero | Runtime rejects nonzero spare; model first=32; negative tests | sender/receiver policy not explicitly documented |
| SMS: SMS message follows first octet | field-level and boundary tests | no generic layout proof |
| Location: DDX bits 5–4, bits 3–1 spare zero | field snapshot; negative spare test; model | **DDX=3 accepted by Runtime; #127** |
| Location: one-octet length of additional information | length field snapshot, length derivation snapshot; boundary tests | no generic derived-length proof |
| Location: additional information and payload follow | field-level/boundary tests; model | no generic nested/field-layout proof |
| DDX is only used in UE→network direction | not modeled in Lean; no direction-specific test | assumption / gap |
| IE received with spare data type shall be ignored | not implemented; see #133 | open protocol decision |

## Immediate follow-ups

1. Owner/Schema decision on #133 (spare data type ignore policy) and #127
   (reserved DDX=3).
2. Generic Schema language semantics/`Load` fidelity beyond the fixed Ciot
   snapshot.
3. T8 Go Runtime refinement; current field-level, negative, boundary, first-octet
   and layout-cursor tests are executable evidence only.
4. Generic protocol matrix across all NAS messages and formats remains outside
   this single-instance matrix.
