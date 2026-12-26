# CiotSmallDataContainer — exhaustive first-octet evidence (2026-12-26)

This is executable first-octet evidence for the fixed Ciot baseline. It is
test support, not a formal model theorem or T5 refinement proof.

`ciot_first_octet_evidence_test.go` —
`TestCandidateDescriptorCiotFirstOctetEvidence` loops over all 256 possible
first octets with a fixed one-octet tail `00` (value length 2, IE length 2) and
checks production `Schema.Decode`:

- first octet `0x00..0x17`: CP branch accepted (DDX 0..2);
- `0x20`: SMS branch accepted;
- `0x40`, `0x48`, `0x50`: location branch accepted (DDX 0..2);
- `0x21..0x3f` and `0x41..0x5f` (except accepted `0x48`, `0x50`): `VALUE_RANGE`
  (spare bits nonzero);
- `0x60..0xff`: `ONEOF_SELECTION` (data type 3);
- `0x18..0x1f` and `0x58` (reserved DDX=3): **skipped**, pending
  nas-codec #127 / ca-schemas #57.

The test is in the Go workflow's required candidate-descriptor test list.
Captured output:
[ciot-instance-first-octet-test-evidence-20261226.txt](ciot-instance-first-octet-test-evidence-20261226.txt).

Boundary notes:

- The reserved DDX=3 octets are excluded because their classification is still
  open; this test does not resolve #127.
- This is an exhaustive first-octet Runtime test, not a proof for all tails,
  lengths, generic layouts or Go ↔ Lean refinement.
