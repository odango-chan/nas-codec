# CiotSmallDataContainer — negative decode evidence (2026-12-26)

This is executable negative evidence for the fixed Ciot baseline, following
Owner comment 8084137366 and the Owner direction to retain truncation, illegal
length, illegal discriminator, boundary and unsupported-operation negative
vectors. It is **test support**, not a T1/T5 proof.

## Test

`ciot_negative_evidence_test.go` — `TestCandidateDescriptorCiotNegativeEvidence`.
The test is in the Go workflow's required candidate-descriptor test list.

## Negative cases (independent of the reserved DDX=3 decision)

| Case | Full wire | Expected Runtime code |
|---|---|---|
| Truncated Ciot value (declared length 3, only 2 value bytes) | `7e004f016f0305a1` | `TRUNCATED` |
| Illegal data type 3 (no oneof variant) | `7e004f016f0260a1` | `ONEOF_SELECTION` |
| Location additional-information length 5 exceeds one-octet tail | `7e004f016f03400501` | `INVALID_LENGTH` |
| Ciot value below minimum 2 octets | `7e004f016f0105` | `INVALID_LENGTH` |
| SMS spare bits nonzero | `7e004f016f0321a1b2` | `VALUE_RANGE` |
| Location spare bits nonzero | `7e004f016f0341a1b2` | `VALUE_RANGE` |

Positive boundary kept beside the negatives: zero-length location
additional-information `7e004f016f024000` decodes successfully (value `40 00`).

Captured output:
[ciot-instance-negative-test-evidence-20261226.txt](ciot-instance-negative-test-evidence-20261226.txt).

## Encode negative cases

`ciot_encode_negative_evidence_test.go` —
`TestCandidateDescriptorCiotEncodeNegativeEvidence` constructs invalid Ciot
fields on a from-scratch ControlPlaneServiceRequest and checks production Encode:

| Invalid field input | Expected Runtime code |
|---|---|
| SMS spare bits 1 | `VALUE_RANGE` |
| CP empty payload (Ciot value becomes 1 octet, below minimum 2) | `INVALID_LENGTH` |
| location payload 254 octets (Ciot value becomes 256 octets, above maximum 255) | `INVALID_LENGTH` |

The test is in the Go workflow's required candidate-descriptor test list.
Captured output:
[ciot-instance-encode-negative-test-evidence-20261226.txt](ciot-instance-encode-negative-test-evidence-20261226.txt).

## Boundary

- Reserved DDX=3 (`7e004f016f031fffb2`) is **not** included here because its
  acceptance policy is still open in nas-codec #127 / ca-schemas #57.
- These are Runtime decode/encode failure-code checks; they do not prove
  generic error completeness or Go ↔ Lean refinement.
- T0 Load-fidelity and T5 Go implementation correspondence remain open.
