# CiotSmallDataContainer — value-length boundary evidence (2026-12-26)

This is executable boundary evidence for the fixed Ciot baseline. It is test
support, not a generic length or T5 proof.

`ciot_boundary_evidence_test.go` — `TestCandidateDescriptorCiotBoundaryEvidence`
uses production `Schema.Encode` / `Schema.Decode` on a from-scratch
ControlPlaneServiceRequest and checks:

| Boundary | Expected wire length | Result |
|---|---:|---|
| CP payload 1 octet (Ciot value 2) | 8 | PASS |
| CP payload 254 octets (Ciot value 255) | 261 | PASS |
| SMS payload 254 octets (Ciot value 255) | 261 | PASS |
| Location additional 253 + payload 0 (value 255) | 261 | PASS |
| Location additional 0 + payload 253 (value 255) | 261 | PASS |

The test is in the Go workflow's required candidate-descriptor test list.
Captured output:
[ciot-instance-boundary-test-evidence-20261226.txt](ciot-instance-boundary-test-evidence-20261226.txt).

Boundary notes:

- These are Runtime tests, not proofs of generic length completeness.
- Reserved DDX=3 is excluded pending #127 / ca-schemas #57.
- T0 Load fidelity and T5 Go refinement remain open.
