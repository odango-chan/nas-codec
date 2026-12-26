# CiotSmallDataContainer — T0–T8 status under Owner v0.17 (2026-12-26)

This maps the current fixed-Ciot evidence to the T0–T8 decomposition in Owner
comment 8086370483 / Google Docs v0.17. It is a status/requirements document,
not a claim that any T0–T8 item is complete end-to-end.

| Label | Owner obligation | Current Ciot evidence | Status / gap |
|---|---|---|---|
| T0 | Load fidelity | T0 source trace, loaded metadata test, field/layout/condition/length/occurrence Lean snapshots, mapping doc | **Partial**; no `load_wf_sound` / `load_metadata_faithful`; nested metadata mostly package-internal test access |
| T1 | Encode soundness | `CiotContainerValidityProof`, `decode_encode_ciot`, field-level/boundary tests, encode negatives | **Partial model-level**; no generic proof, no Go refinement; DDX=3 mismatch #127 |
| T2 | Encode completeness | `decode_encode_ciot`, `decodeCiot_some_iff`, field-level/boundary tests | **Partial model-level**; no generic schema proof or Go link; encode error semantics not a Lean failure type |
| T3 | Decode soundness | `decodeCiot_some_legal`, `decodeCiot_some_iff`, decode negatives, first-octet scan | **Partial model-level**; no generic proof or Go refinement; spare data-type #133, DDX=3 #127 |
| T4 | Decode completeness | `decodeCiot_some_iff`, `decodeCiot_none_iff`, first-octet/boundary tests | **Partial model-level**; no generic proof or Go link; protocol spare handling open #133 |
| T5 | Bidirectional normalization | `decode_encode_ciot`, `encode_decode_ciot`, `decodeCiot_some_iff`, field-level tests | **Partial model-level**; only Ciot instance, no generic Descriptor-driven layout/condition/repeated/nested/placement theorem |
| T6 | Error rejection consistency | `decodeCiot_none_iff`, decode/encode negative tests, T5 source trace | **Partial model/test**; no Lean failure-class theorem, no Runtime error-code refinement; #127/#133 open |
| T7 | Termination / resource bounds | abstract existing F08 lemmas only; Ciot Lean functions total by construction | **Missing for Go**; no Go loop/fuel/termination connection |
| T8 | Go Runtime refinement | Go call-path trace, direct `decodeLayout`/`encodeLayout` state tests, field/negative/boundary tests | **Missing**; no Lean state relation or `runtime_decode_refines` / `runtime_encode_refines` proof |

## Evidence index

- [Ciot baseline and closure](ciot-instance-baseline-and-closure-20261226.md)
- [Evidence index](ciot-instance-evidence-index-20261226.md)
- [P1/P2 requirement matrix](ciot-instance-p1-p2-requirement-matrix-20261226.md)
- [T5 Go call-path trace](ciot-instance-go-call-path-trace-20261226.md)

No T0–T8 item is complete end-to-end. The model-level bundle
`ciot_model_correct` and the descriptor snapshot bundle
`ciot_descriptor_snapshot_complete` do not change this.

PR #134 adds the first independent generic core (`CoreDesc`, `WellFormed`,
`decodeCore`, `encodeCore`) for sequential fixed-width and one-octet
length-prefixed fields with two round-trip theorems; PR #135 extends it with
`bytes2` two-octet length-prefixed fields and PR #137 adds `bytes1Min` with a
minimum-length bound; PR #139 adds a simple whole-tag-octet `VariantDesc` over
core bodies, and PR #140 connects WF tag distinctness to branch lookup and the
round trip; PR #141 connects the core bytes1/bytes2 prefixes to the existing F02
`encodeBigEndianOctets`/`readLengthAt` primitives, PR #142 characterizes
successful variant decode, PR #143 characterizes variant decode failure, and
PR #144 adds a minimum-length bound for two-octet core fields, PR #146
connects the min-bound prefixes to F02 primitives, PR #147 connects core
decode steps to readLengthAt, PR #149 extends this to min-bound decode steps,
and PR #150 adds sequential core append composition. It remains a small
core/variant and does not yet cover the full Schema language or Go refinement.
