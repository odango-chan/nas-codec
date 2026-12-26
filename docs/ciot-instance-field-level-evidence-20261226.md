# CiotSmallDataContainer — independent field-level Encode/Decode evidence (2026-12-26)

This is executable field-level evidence for the fixed Ciot baseline, following
Owner comment 8084137366. It is **test support**, not a T5 refinement proof and
not a generic Codec theorem.

## Test

`ciot_field_level_evidence_test.go` — `TestCandidateDescriptorCiotFieldLevelEvidence`.

The test starts from the fixed CP vector's surrounding
`ControlPlaneServiceRequest`, clears its Ciot field, then sets the Ciot branch
fields from independent inputs. It checks:

- `Schema.Encode` against independent expected full wire bytes;
- `Schema.Decode` of those expected wires against the independent field values.

The surrounding header bytes are fixed from the existing vector; only the Ciot
field inputs are independently constructed. This is field-level evidence, not a
from-scratch independent message oracle for every surrounding header field.

## Independent cases

| Branch | Independent field inputs | Expected full wire |
|---|---|---|
| CP | data_type 0, DDX 1, PDU session identity 2, payload `aa bb` | `7e004f016f030aaabb` |
| SMS | data_type 1, spare 0, payload `cc dd` | `7e004f016f0320ccdd` |
| Location | data_type 2, DDX 2, spare 0, additional `11 22`, payload `33` | `7e004f016f055002112233` |

Expected Ciot value bytes:

- CP: `0a aa bb` (shared octet `0x0a` = data type 0 + DDX 1 + PDU 2)
- SMS: `20 cc dd` (shared octet `0x20` = data type 1, spare 0)
- Location: `50 02 11 22 33` (shared octet `0x50` = data type 2 + DDX 2; length 2; additional `11 22`; payload `33`)

## Result

With the fixed ca-schemas PR #52 Descriptor
(`NAS_CODEC_CANDIDATE_DESCRIPTOR`), the three cases PASS. The test is added to
the Go workflow's required candidate-descriptor test list so it cannot SKIP in
CI. Captured output:
[ciot-instance-field-level-test-evidence-20261226.txt](ciot-instance-field-level-test-evidence-20261226.txt).

## Boundary

- This does not resolve reserved DDX=3 (nas-codec #127 / ca-schemas #57); no
  reserved vector is included here.
- It does not prove the surrounding header fields independently.
- It does not prove `Schema.Encode` / `Schema.Decode` refine the Lean model
  (T5 remains open).
- It does not prove generic variable-length/condition/oneof behavior.
