# CiotSmallDataContainer fixed baseline, T0–T5 dependency closure and end-to-end traceability (2026-12-26)

This is the first report after Owner comment
[8083304218](https://github.com/odango-chan/nas-codec/issues/50#issuecomment-8083304218).
It fixes the first real-description instance baseline, records the actual Lean
theorem-call closure, and starts the clause → Schema → Descriptor → independent
semantics → Lean theorem → Go function → test-vector traceability table.

It is **not** an end-to-end instance completion claim. T0 and T5 remain open,
and the baseline check found one real model-vs-Runtime counterexample (issue
[#127](https://github.com/odango-chan/nas-codec/issues/127)).

The first T0 source trace is
[ciot-instance-load-fidelity-trace-20261226.md](ciot-instance-load-fidelity-trace-20261226.md).
The loaded-metadata-test ↔ Lean snapshot mapping is
[ciot-instance-load-snapshot-mapping-20261226.md](ciot-instance-load-snapshot-mapping-20261226.md).
The independent field-level Go Encode/Decode evidence is
[ciot-instance-field-level-evidence-20261226.md](ciot-instance-field-level-evidence-20261226.md).
The negative decode evidence is
[ciot-instance-negative-evidence-20261226.md](ciot-instance-negative-evidence-20261226.md).
The value-length boundary evidence is
[ciot-instance-boundary-evidence-20261226.md](ciot-instance-boundary-evidence-20261226.md).
The exhaustive first-octet evidence is
[ciot-instance-first-octet-evidence-20261226.md](ciot-instance-first-octet-evidence-20261226.md).
The production layout-cursor evidence is
[ciot-instance-layout-state-evidence-20261226.md](ciot-instance-layout-state-evidence-20261226.md).
The first T5 Go call-path trace is
[ciot-instance-go-call-path-trace-20261226.md](ciot-instance-go-call-path-trace-20261226.md).
The collected evidence index is
[ciot-instance-evidence-index-20261226.md](ciot-instance-evidence-index-20261226.md).

## 1. Fixed baseline for the instance

| Layer | Fixed pin |
|---|---|
| Protocol clause | 3GPP TS 24.501 V19.6.2, clause 9.11.3.18B, page 967; local spec text `nas-integration-evidence/specs/24501-j62/24501-j62.txt:26242` onward |
| Schema source | ca-schemas PR #52 head `be93b0e826e3b5a890b65d1e3ef0a8af444ba605` |
| Schema files | `packages/ca/protocol/nas/v1/nas_5gmm_ies.proto` (CiotSmallDataContainer `3676-3754`, CiotControlPlaneUserData `3758-3797`, CiotSmsData `3801`, CiotLocationServicesMessage `3836-3901`, CiotDownlinkDataExpected `3653-3658`); `nas_rules.proto` (Ciot layout/condition rules `3831-3945`); `nas_5gmm.proto` (ControlPlaneServiceRequest occurrence `7628`, message `7513`) |
| Descriptor | `packages/ca/protocol/nas/v1/evidence/nas_schema.descriptor.pb`, 1,255,317 bytes, SHA-256 `358028E28380F468D3FE24177C68C0D530D4CDD4CB87B4EEAB190AC988C52E84` |
| Loaded descriptor identity | real `Load` reports `schema_version=2.4.0`, `registry=8`, `spec=3GPP TS 24.501 V19.6.2` (evidence: [ciot-instance-loaded-metadata-20261226.txt](ciot-instance-loaded-metadata-20261226.txt)) |
| Go Runtime | integration candidate head `7114bf736807278d92c4ad8387ed960cde60113c`; Runtime tree equals accepted `3cadb1057beb3359c482086eae0d3fa986ab2e21`; `go 1.26.2`; `google.golang.org/protobuf v1.36.12` |
| Lean model | formal snapshot PR #126 head `47489b011aca1efbe9f9bc4ee26fa90dd70b440b`; `CiotContainerSemanticsProof.lean`, `CiotContainerValidityProof.lean`, `CiotContainerCharacterizationProof.lean`; Lean toolchain `leanprover/lean4:v4.24.0` |
| Test-vector baseline | `ciot_shared_test.go:8-35`, four vectors; test run with the pinned descriptor passed (evidence: [ciot-instance-test-evidence-20261226.txt](ciot-instance-test-evidence-20261226.txt)) |
| Lean vector evaluation | same value parts evaluated in Lean (evidence: [ciot-instance-lean-eval-20261226.txt](ciot-instance-lean-eval-20261226.txt)) |

The Descriptor is loaded through the production `Schema.Load` path (`schema.go:143`).
The Go test uses `NAS_CODEC_FULL_DESCRIPTOR` pointing at the same Descriptor
file and calls production `Schema.Decode` / `Schema.Encode`.

## 2. T0–T5 working labels and current status

These labels are the working decomposition used for the dependency closure
(they are not new proof claims):

Owner v0.17 (comment 8086370483) now splits total completeness into T0–T8.
The table below records the earlier T0–T5 working view; the current per-label
status is in
[ciot-instance-t0-t8-status-20261226.md](ciot-instance-t0-t8-status-20261226.md).

| Label | Obligation | Lean target names | Ciot instance status |
|---|---|---|---|
| T0 | Load fidelity: `Load` produces a `WF` model and preserves field paths, bit regions, formats, length bases, conditions, scopes and dispatch keys | `load_wf_sound`, `load_metadata_faithful` | **Missing.** No Lean `Load` model/proof exists. Only source and loaded-metadata evidence: [ciot-instance-loaded-metadata-20261226.txt](ciot-instance-loaded-metadata-20261226.txt). |
| T1a | Decode success correctness | `decode_sound` | **Partial model only.** `decodeCiot_some_legal` + `decodeCiot_some_iff`; no Go link. |
| T1b | Decode legal-input completeness | `decode_complete` | **Partial model only.** `decodeCiot_some_iff` / `decodeCiot_none_iff` characterize accepted wire; no generic schema or Go link. |
| T1c | Decode failure behavior | `decode_error_complete` | **Partial model only.** `decodeCiot_none_iff` says no legal message encodes to the wire; no Runtime error-code class mapping. |
| T2a | Encode success correctness | `encode_sound` | **Partial model only.** `decode_encode_ciot`, `encodeCiot_octets_valid`; no Go link. |
| T2b | Encode legal-input completeness | `encode_complete` | **Partial model only.** `decode_encode_ciot` + `decodeCiot_some_iff`; no separate error-return encode semantics. |
| T2c | Encode failure behavior | `encode_error_complete` | **Missing** for the Ciot model (its `encodeCiot` is total; no failure result type). |
| T3 | Round-trip / canonical-vs-semantic equivalence | `decode_encode_roundtrip`, `encode_decode_canonical`, `encode_decode_semantic` | **Partial model only.** `decode_encode_ciot`, `encode_decode_ciot`, `decodeCiot_some_iff`; no generic Descriptor-driven layout. |
| T4 | Termination / resource bounds | `decode_total`, `encode_total` plus bounded recursion/fuel | **Missing** for Go; Ciot Lean functions are total by construction but not connected to Runtime loops. |
| T5 | Go implementation correspondence | `runtime_decode_refines`, `runtime_encode_refines` | **Missing.** Only ordinary test support; no state/refinement proof. |

No T0–T5 item is complete for the end-to-end instance. The Ciot model proofs
are model-level assets, not T5.

## 3. Actual Lean theorem-call closure for the Ciot instance

Roots used for the closure:

`decode_encode_ciot`, `encode_decode_ciot`, `decodeCiot_some_legal`,
`encodeCiot_octets_valid`, `decodeCiot_some_iff`, `decodeCiot_none_iff`.

A direct-reference scan of the compiled proof bodies (inventory CSV) gives a
closure of **10 theorems**, all in the three Ciot modules:

| Theorem | Module | Direct theorem calls |
|---|---|---|
| `decode_encode_ciot` | CiotContainerSemanticsProof | `ciot_cp_div`, `ciot_cp_lt`, `ciot_cp_mod`, `ciot_location_lt` |
| `encode_decode_ciot` | CiotContainerSemanticsProof | none |
| `ciot_cp_div` | CiotContainerSemanticsProof | none |
| `ciot_cp_lt` | CiotContainerSemanticsProof | none |
| `ciot_cp_mod` | CiotContainerSemanticsProof | none |
| `ciot_location_lt` | CiotContainerSemanticsProof | none |
| `decodeCiot_some_legal` | CiotContainerValidityProof | none |
| `encodeCiot_octets_valid` | CiotContainerValidityProof | none |
| `decodeCiot_some_iff` | CiotContainerCharacterizationProof | `decodeCiot_some_legal`, `decode_encode_ciot`, `encode_decode_ciot` |
| `decodeCiot_none_iff` | CiotContainerCharacterizationProof | `decodeCiot_some_legal`, `decode_encode_ciot`, `encode_decode_ciot` |

Machine-readable form:
[ciot-instance-theorem-closure-20261226.csv](ciot-instance-theorem-closure-20261226.csv).

**Consequence:** none of the pre-existing F01–F06 theorem families is in the
actual Lean theorem-call closure of the Ciot instance. The module
`CiotContainerSemanticsProof.lean` imports `PlacementShiftWithinIffProof` for
context, but no theorem from that module appears as a direct or transitive
theorem dependency of the six Ciot roots. Those F01–F06 results are adjacent /
similar properties, not current support for the Ciot proof. The closure is a
source-level theorem-name scan of compiled proof bodies, not a kernel-normalized
call graph; planned dependency edges are not counted as actual calls.

## 4. Fixed-baseline conformance check: found counterexample (issue #127)

The check compared the Lean model's `CiotMessage`, `LegalCiot`, `encodeCiot`
and `decodeCiot` against the actual Schema metadata and production Runtime
behavior.

Matched points:

- data type occupies bits 8–6 and the selected branch occupies bits 5–1 of the
  same first value octet;
- CP branch: DDX bits 5–4, PDU session identity bits 3–1, variable payload;
- SMS branch: bits 5–1 spare zero, SMS payload;
- location branch: DDX bits 5–4, bits 3–1 spare zero, one-octet additional
  information length, additional information, location payload;
- payload length bounds: CP/SMS 1–254, location information/payload 0–253 with
  total value length ≤255 (from Schema metadata and `LegalCiot`);
- `encodeCiot_octets_valid` establishes `<256` for legal byte-valid messages.

Real mismatch found:

- The protocol table marks DDX bits 5–4 code `11` (value 3) **reserved**
  (TS 24.501 V19.6.2 clause 9.11.3.18B, local spec lines 26377–26392).
- Schema `nas_5gmm_ies.proto:3653-3658` declares `reserved 3;` for
  `CiotDownlinkDataExpected`.
- The existing production test vector `7e004f016f031fffb2` passes
  `TestCIoTSharedDiscriminator`; real `Schema.Decode` returns
  `control_plane_user_data.ddx = 3`, `pdu_session_identity = 7`,
  `control_plane_user_data = ff b2`, and re-encoding is byte-identical.
- Lean `LegalCiot` requires `ddx < 3` and `decodeCiot` checks that condition.
  Evaluating the value part `[0x1f, 0xff, 0xb2]` returns `none` in Lean while
  Runtime returns the message above.
- The same reserved DDX=3 mismatch also occurs in the location-services branch:
  Runtime accepts full wire `7e004f016f025800` (Ciot value `58 00`) and decodes
  `location_services_message.ddx = 3`; Lean `decodeCiot` returns `none`.

This is tracked in [issue #127](https://github.com/odango-chan/nas-codec/issues/127).
The legal domain and Runtime acceptance policy must be reconciled before any
T1/T2/T5 claim for Ciot. The existing positive test expects acceptance; no
Runtime/Schema change was made here.

A second protocol gap found while preparing the P1/P2 requirement matrix is
tracked in [issue #133](https://github.com/odango-chan/nas-codec/issues/133):
TS 24.501 says other data type values are spare and "If received they shall be
ignored", while Runtime currently rejects data type 3 as `ONEOF_SELECTION`.

## 5. End-to-end traceability table (first pass)

Each arrow is marked as proved / test-supported / assumption / missing.

| Clause → Schema | Schema → Descriptor | Descriptor → independent semantics | Independent semantics → Lean theorem | Lean theorem → Go function | Go function → test vector | Status |
|---|---|---|---|---|---|---|
| TS 24.501 9.11.3.18B table 9.11.3.18B.1 → `CiotSmallDataContainer` data_type bits 8–6, oneof contents; `nas_5gmm_ies.proto:3676-3754`, `nas_rules.proto:3831-3847` | Descriptor contains Ciot rules and occurrence field; loaded rule summaries shown in [loaded metadata](ciot-instance-loaded-metadata-20261226.txt); **T0 proof missing** | `CiotMessage`, `encodeCiot`, `decodeCiot` model first-octet branch selection; proof-level model only | `decode_encode_ciot`, `encode_decode_ciot`, `decodeCiot_some_iff` | Production path: `Schema.Decode` → `decodeValueFields` (`decode.go:673`) → `decodeLayout` (`decode.go:1035`) → `decodeLayoutSteps` (`decode.go:1134`) → `decodeOneofVariant` (`decode.go:634`); `Schema.Encode` → `encodeValueFields` (`encode.go:466`) → `encodeLayout` (`encode.go:858`) → `encodeLayoutSteps` (`encode.go:913`) → `encodeOneofVariant` (`encode.go:355`) — **T5 missing** | `TestCIoTSharedDiscriminator` four vectors PASS; only test support | Model proved; T0/T5 missing; DDX=3 mismatch |
| CP branch DDX bits 5–4, PDU session identity bits 3–1, payload 1–254 → `CiotControlPlaneUserData` (`nas_5gmm_ies.proto:3758-3797`) and layout rule `R-5GMM-CIOT-CONTROL-PLANE-USER-DATA-LAYOUT` | Loaded rule summary present; field-level nested metadata not exposed by public API — **T0 missing** | `CiotMessage.controlPlane`, `LegalCiot` bounds, `encodeCiot`/`decodeCiot` CP branch | `decode_encode_ciot`, `encode_decode_ciot`; **reserved DDX mismatch #127** | same production layout path; **T5 missing** | `7e004f016f0305a1b2` PASS (pdu=5, payload a1b2); `7e004f016f031fffb2` passes Runtime but Lean returns none | partial; counterexample |
| SMS branch spare zero bits and `sms_message` 1–254 → `CiotSmsData` (`nas_5gmm_ies.proto:3801`) and `R-5GMM-CIOT-SMS-DATA-LAYOUT` | Loaded rule summary present; **T0 missing** | `CiotMessage.sms`, `LegalCiot`, `decodeCiot` first=32 check | `decode_encode_ciot`, `encode_decode_ciot` | same production layout path; **T5 missing** | `7e004f016f0320a1b2` PASS; Lean eval returns SMS [161,178] | partial |
| Location branch DDX, spare bits, additional-information length, additional info, payload → `CiotLocationServicesMessage` (`nas_5gmm_ies.proto:3836-3901`) and `R-5GMM-CIOT-LOCATION-SERVICES-LAYOUT`, length rule `R-5GMM-CIOT-ADDITIONAL-INFORMATION-LENGTH` | Loaded rules present; **T0 missing** | `CiotMessage.locationServices`, `LegalCiot`, `decodeCiot` length split | `decode_encode_ciot`, `encode_decode_ciot` | same production layout path; **T5 missing** | `7e004f016f044001a1b2` PASS; Lean eval returns location [161] + [178] | partial |
| Outer value length 2–255 and IE occurrence → `nas_5gmm.proto:7628` field `ciot_small_data_container` | Loaded occurrence metadata: format 5, category 4, presence 2, IEI 111, IEI width 8, length indicator 1, value min 2, max 255, encoding order 7; **T0 missing** | Ciot model value bounds; outer IE framing not modeled in Ciot Lean functions | no outer-IE theorem yet | `Schema.Decode` / `encodeIEOccurrence` (`encode.go:100`) path; **T5 missing** | four vectors through production path | partial / missing |
| DDX direction: protocol says DDX only used UE→network | Schema field / metadata; **T0 missing** | Lean `CiotMessage` has no direction field or direction theorem | none | production direction policy not modeled | no direction-specific vector | assumption / missing |
| Error behavior: truncation, illegal length, illegal discriminator, unsupported operation | Schema/rules; **T0 missing** | `decodeCiot_none_iff` covers model-level failure for this value; no error classes | no `Ciot` failure-type theorem; no Go error mapping | Go `ErrorCode` paths traced in T5 trace; not connected to Lean | `TestCandidateDescriptorCiotNegativeEvidence` (6 decode negatives + zero-length location) and `TestCandidateDescriptorCiotEncodeNegativeEvidence` (3 encode negatives) pass; DDX=3 excluded | partial; tests added, no error-class theorem/T5 |

The field-level Encode/Decode test, the six decode negatives, the three encode
negatives and the T5 source trace are now recorded in
[ciot-instance-field-level-evidence-20261226.md](ciot-instance-field-level-evidence-20261226.md),
[ciot-instance-negative-evidence-20261226.md](ciot-instance-negative-evidence-20261226.md)
and
[ciot-instance-go-call-path-trace-20261226.md](ciot-instance-go-call-path-trace-20261226.md).

## 6. Next steps, in dependency order

1. Resolve #127: decide whether reserved DDX=3 must be rejected by Runtime or
   included in the independent legal domain; add the minimal regression vector.
2. Add negative Ciot vectors (truncated value, bad length, illegal discriminator,
   boundary lengths, unsupported branch) and run them through production
   Decode/Encode.
3. Start T0 (source trace recorded): expose or model the loaded field/rule graph for nested Ciot
   messages, then prove field path/bit-region/format/length/condition/scope/
   dispatch-key preservation for this fixed Descriptor.
4. Start T5: state a Go-state refinement relation and prove the production
   `Schema.Decode` / `Schema.Encode` path for Ciot, including shared-octet,
   variable-length branches, parent boundary, cursor movement, error classes and
   integer bounds.
5. Re-run the fixed-baseline checks and update the traceability table; do not
   claim end-to-end completion until T0 and T5 and T1/T2 negative paths are
   actually closed.
