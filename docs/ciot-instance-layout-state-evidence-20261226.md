# CiotSmallDataContainer — production layout cursor evidence (2026-12-26)

This is executable T5-adjacent state evidence for the fixed Ciot baseline. It
calls the production `decodeLayout` directly on the Ciot container rule and
observes the consumed layout cursor for the three branches. It is not a Lean
refinement proof.

`ciot_layout_state_evidence_test.go` —
`TestCandidateDescriptorCiotLayoutStateEvidence`:

- rule `R-5GMM-CIOT-CONTAINER-LAYOUT`, message `CiotSmallDataContainer`;
- CP value `0a aa bb`: `decodeLayout` consumed 3 of 3 octets, `data_type=0`,
  `control_plane_user_data` selected;
- SMS value `20 cc dd`: consumed 3 of 3, `data_type=1`, `sms_data` selected;
- location value `50 02 11 22 33`: consumed 5 of 5, `data_type=2`,
  `location_services_message` selected.

The test is in the Go workflow's required candidate-descriptor test list.
Captured output:
[ciot-instance-layout-state-test-evidence-20261226.txt](ciot-instance-layout-state-test-evidence-20261226.txt).

`ciot_layout_encode_state_evidence_test.go` —
`TestCandidateDescriptorCiotEncodeLayoutStateEvidence` calls production
`encodeLayout` directly on the same container rule and checks the emitted
value bytes:

- CP fields (DDX 1, PDU 2, payload `aa bb`) → `0a aa bb`;
- SMS fields (spare 0, payload `cc dd`) → `20 cc dd`;
- location fields (DDX 2, additional `11 22`, payload `33`) →
  `50 02 11 22 33`.

It is also in the required candidate-descriptor test list. Captured output:
[ciot-instance-encode-layout-state-test-evidence-20261226.txt](ciot-instance-encode-layout-state-test-evidence-20261226.txt).

Boundary: this observes production layout decode cursor consumption and encode
value bytes for fixed values. It does not prove a Lean state relation, generic
layout semantics, termination or error mapping. Reserved DDX=3 remains
nas-codec #127 / ca-schemas #57.
