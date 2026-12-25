# Formal verification coverage matrix — 2026-12-25

This document maps the existing Lean 4 proof work to the unified Codec
candidate. It does not create another proof system and does not merge proof
experiments into the runtime branch. The proof snapshot is the current
stacked PR chain as observed on 2026-12-25:

```text
main
 └─ #30 Phase 0 PlacementProof            56c35982
      └─ #32 Phase 1 SharedBufferProof    7665324d
           └─ #33 Phase 2-A GoBitLoop     66df0a61
                └─ #34 Phase 2-B GoByteMask   55daf689
                     └─ #35 Phase 2-C GoByteIndex  8be1035a
                          └─ #36 Phase 2-D.1 GoUInt8Bridge  931c3a3e
                                └─ #37 Phase 2-D.2 GoByteUpdate  b28cb785
                                     └─ #51 Phase 2-E GoByteLoop  0175464
                                          └─ #52 Phase 3-A LengthBoundary  d7e2c39
                                               └─ #53 Phase 3-B LengthMeasure  3e6d131
                                                    └─ #54 Phase 3-C LengthWidth  b2747c0
                                                         └─ #55 Phase 4-A ConditionPresence  79b2aed
                                                              └─ #56 Phase 5-A ScopeResolution  c016579
                                                                   └─ #57 Phase 6-A MessageDispatch  9ee0ff1
                                                                        └─ #58 Phase 7-A MessageRoundTrip  efa297d
                                                                             └─ #59 Phase 7-B MessageReverseRoundTrip  89e4b4a
                                                                                  └─ #60 Phase 8-A ErrorBoundary  4d776f8
                                                                                       └─ #61 Phase 6-B DispatchOffset  d87f754
                                                                                           └─ #62 Phase 6-C HeaderSelector  d09b942
                                                                                               └─ #63 Phase 8-B MessageRejection  48630fd
                                                                                                   └─ #64 Phase 3-D PlacementValidation  c00cbd9
                                                                                                       └─ #65 Phase 5-B InstanceScope  3d84bcd
                                                                                                           └─ #66 Phase 8-C ErrorPropagation  a1309b8
                                                                                                                └─ #67 Phase 6-D RegistryValidation  0662735
                                                                                                                    └─ #68 Phase 4-B BranchSelection  dcef302
                                                                                                                        └─ #69 Phase 3-E LengthCount  43231e1
                                                                                                                            └─ #70 Phase 3-F PlacementComposition  b2f4664
                                                                                                                                └─ #71 Phase 7-C TwoFieldRoundTrip  9936953
                                                                                                                                    └─ #72 Phase 4-C ReadinessClassification  eb1c253
                                                                                                                                        └─ #73 Phase 6-E RegistryChecker  cb18d0f
                                                                                                                                            └─ #74 Phase 5-C InstanceTree  036fea2
                                                                                                                                                └─ #75 Phase 8-D FuelTraversal  8f710bd
                                                                                                                                                    └─ #76 Phase 3-G LengthExact  8bc0c79
                                                                                                                                                        └─ #77 Phase 7-D OctetFieldList  fb0f5e2
                                                                                                                                                            └─ #78 Phase 6-F RegistryConstruction  0a840f0
                                                                                                                                                                └─ #79 Phase 7-E OptionalField  cf7ac4b
                                                                                                                                                                    └─ #80 Phase 4-D ReadinessAggregation  c31dd57
                                                                                                                                                                        └─ #81 Phase 8-E FuelTraversalSuccess  c5f410f
                                                                                                                                                                             └─ #82 Phase 6-G RegistryDispatch  8921294
                                                                                                                                                                                   └─ #83 Phase 7-F FieldListPacking  84fa756
                                                                                                                                                                                        └─ #84 Phase 7-G ByteFieldList  613e13c
                                                                                                                                                                                              └─ #85 Phase 8-F FuelTraversalFailure  0d1b77a
                                                                                                                                                                                                    └─ #86 Phase 8-G FuelTraversalNoneIff  cdf6cb6
                                                                                                                                                                                                          └─ #87 Phase 8-H FuelTraversalSomeIff  e180ae2
                                                                                                                                                                                                                └─ #88 Phase 7-I ByteFieldListLength  4ce3cf1
                                                                                                                                                                                                                     └─ #89 Phase 6-H RegistryBuildDispatch  dad5ed5
                                                                                                                                                                                                                          └─ #90 Phase 5-D InstanceTreeResolution  c41eb9c
                                                                                                                                                                                                                                └─ #91 Phase 8-I FuelTraversalCorrespondence  d526375
                                                                                                                                                                                                                                      └─ #92 Phase 8-J FuelTraversalCorrespondenceLength  4fdf51c
                                                                                                                                                                                                                                            └─ #93 Phase 3-H LengthWidthNoneIff  0f6b87a
                                                                                                                                                                                                                                                  └─ #94 Phase 3-I LengthWidthSomeIff  fc21ff6
                                                                                                                                                                                                                                                        └─ #95 Phase 4-E ReadinessReadyIff  bc566e4
                                                                                                                                                                                                                                                             └─ #96 Phase 4-F ReadinessOutcomeIff  4a327c0
                                                                                                                                                                                                                                                                   └─ #97 Phase 5-E InstanceTreeResolutionType  fe5c73d
                                                                                                                                                                                                                                                                        └─ #98 Phase 5-F InstanceTreeFallback  0397106
                                                                                                                                                                                                                                                                             └─ #99 Phase 5-G InstanceTreeHeadMatch  9239124
                                                                                                                                                                                                                                                                                  └─ #100 Phase 5-H InstanceTreeResolutionCases  dd41b50
                                                                                                                                                                                                                                                                                      └─ #101 Phase 4-G ReadinessReadyNoUnknown  bbaf4c8
                                                                                                                                                                                                                                                                                           └─ #102 Phase 3-J PlacementShiftAlgebra  d311aa2
                                                                                                                                                                                                                                                                                                 └─ #103 Phase 3-K PlacementShiftStructure  5ad8668
                                                                                                                                                                                                                                                                                                       └─ #104 Phase 3-L PlacementShiftMembership  8b8116a
                                                                                                                                                                                                                                                                                                           └─ #105 Phase 3-M PlacementShiftWithin  12fbcc6
```

All sixty-two are OPEN / Draft proof PRs. They change only the isolated
`formal/lean` proof package and its workflow; none changes production Go code,
the Descriptor contract or the public API. The formal chain is independent of
the Codec PR stack and is not an ancestor of the integration candidate.

## Exact proof heads and CI

| PR | Phase | Exact head | Lean CI run |
|---|---|---|---|
| #30 | 0 — PlacementProof | `56c35982c5ac618ad6b4c95f1927d2dd2b67aab7` | [51746192378](https://github.com/odango-chan/nas-codec/actions/runs/51746192378) — SUCCESS |
| #32 | 1 — SharedBufferProof | `7665324df75d137eb15ecd0fe683e033b3e8f0a9` | [51757003257](https://github.com/odango-chan/nas-codec/actions/runs/51757003257) — SUCCESS |
| #33 | 2-A — GoBitLoopProof | `66df0a6152e51a4d79972fa61261b38d50f77104` | [51758951319](https://github.com/odango-chan/nas-codec/actions/runs/51758951319) — SUCCESS |
| #34 | 2-B — GoByteMaskProof | `55daf6899e989ba780bb8ee6638d3d5d8e33e154` | [51760699595](https://github.com/odango-chan/nas-codec/actions/runs/51760699595) — SUCCESS |
| #35 | 2-C — GoByteIndexProof | `8be1035a3e94dc8ebc2df49209abb3c466e80993` | [51764110329](https://github.com/odango-chan/nas-codec/actions/runs/51764110329) — SUCCESS |
| #36 | 2-D.1 — GoUInt8BridgeProof | `931c3a3e635357b6d5b731c9b2bfe628817d976b` | [51789020682](https://github.com/odango-chan/nas-codec/actions/runs/51789020682) — SUCCESS |
| #37 | 2-D.2 — GoByteUpdateProof | `b28cb78598320ac9320c1ab55bdff2824743312f` | [51790966280](https://github.com/odango-chan/nas-codec/actions/runs/51790966280) — SUCCESS |
| #51 | 2-E — GoByteLoopProof | `017546476041a8e0e8fa7fce610dd9d0da1a1c32` | [51803576949](https://github.com/odango-chan/nas-codec/actions/runs/51803576949) — SUCCESS |
| #52 | 3-A — LengthBoundaryProof | `d7e2c395c192f84f44bd6b9ca9c817c09aba8df5` | [51806010584](https://github.com/odango-chan/nas-codec/actions/runs/51806010584) — SUCCESS |
| #53 | 3-B — LengthMeasureProof | `3e6d131ccd6203e167163cf853a66856b665afa7` | [51807093246](https://github.com/odango-chan/nas-codec/actions/runs/51807093246) — SUCCESS |
| #54 | 3-C — LengthWidthProof | `b2747c0abffa21529f4fd53d29be9b8568e5947e` | [51808199354](https://github.com/odango-chan/nas-codec/actions/runs/51808199354) — SUCCESS |
| #55 | 4-A — ConditionPresenceProof | `79b2aed7220df11d32e9a42c449c3d1156fce3f2` | [51809263546](https://github.com/odango-chan/nas-codec/actions/runs/51809263546) — SUCCESS |
| #56 | 5-A — ScopeResolutionProof | `c0165791f9c15cb1832d4063a3ca7e4cf2b10722` | [51810313427](https://github.com/odango-chan/nas-codec/actions/runs/51810313427) — SUCCESS |
| #57 | 6-A — MessageDispatchProof | `9ee0ff125336c4c8e4761d94d93a929c13c9ebea` | [51811418321](https://github.com/odango-chan/nas-codec/actions/runs/51811418321) — SUCCESS |
| #58 | 7-A — MessageRoundTripProof | `efa297d96bd41879c15586c9c6fe06e9b59919b0` | [51812574880](https://github.com/odango-chan/nas-codec/actions/runs/51812574880) — SUCCESS |
| #59 | 7-B — MessageReverseRoundTripProof | `89e4b4a2de1a88765d051025c2a99f4f960e1f3a` | [51813828777](https://github.com/odango-chan/nas-codec/actions/runs/51813828777) — SUCCESS |
| #60 | 8-A — ErrorBoundaryProof | `4d776f865b9d251ca0343152c2310f9f6b3d61fe` | [51814978099](https://github.com/odango-chan/nas-codec/actions/runs/51814978099) — SUCCESS |
| #61 | 6-B — DispatchOffsetProof | `d87f754f138108f0d8a3ec64d58c1abdd16f9cc2` | [51816238080](https://github.com/odango-chan/nas-codec/actions/runs/51816238080) — SUCCESS |
| #62 | 6-C — HeaderSelectorProof | `d09b9428f7df6bdfb2f301e7d9c8bd31758fcdd2` | [51817251223](https://github.com/odango-chan/nas-codec/actions/runs/51817251223) — SUCCESS |
| #63 | 8-B — MessageRejectionProof | `48630fd1e4ef95e2262130057e8deb8e171c4bcf` | [51818290757](https://github.com/odango-chan/nas-codec/actions/runs/51818290757) — SUCCESS |
| #64 | 3-D — PlacementValidationProof | `c00cbd94fd5870914da56fb476a806f176de8026` | [51819530297](https://github.com/odango-chan/nas-codec/actions/runs/51819530297) — SUCCESS |
| #65 | 5-B — InstanceScopeProof | `3d84bcd1934b20b5b405f3c39bf67479a3bfe1a2` | [51820583815](https://github.com/odango-chan/nas-codec/actions/runs/51820583815) — SUCCESS |

The Lean workflow builds all sixty-two proof modules, requires an explicit axiom
audit for each of 289 named theorems, rejects `sorryAx`, and allows only
reviewed Lean core axioms (`propext`, `Classical.choice`, `Quot.sound`). The
snapshot contains 299 theorem declarations in sixty-two modules; the remaining
helper theorems are still kernel-checked by the module build.

## Relation to the unified candidate

The proof work uses the `wire.go` primitives from the standalone Placement
baseline at PR #28 head `9c9b645dd03b82a82e46e32bf789a0e13e29be44`. The
candidate keeps those `readBitsAt` and `writeBitsAt` loop bodies unchanged.
R3 moved the NAS coordinate wrappers (`bitOffset`, `readBits`,
`writeBits`, `ensureBits`) from `wire.go` into `nas_coordinates.go`; the
coordinate formula remains `(octet-1)*8 + (8-msb)`. Thus the formal model's
targeted bit-loop/coordinate primitives are textually still the same
implementation targets. This is source inspection, not a source-level
refinement proof.

The candidate's higher-level R1 Placement interpreter, R2 API cleanup, R3
boundary split and R4/PR #31 condition changes were not added to the Lean
model. The proofs remain an isolated mathematical model of selected primitives,
not a proof of the whole Codec.

## What each proof phase establishes

| Proof phase / module | Kernel-checked result | Explicit scope limit |
|---|---|---|
| Phase 0 `PlacementProof.lean` | Unique bit ownership for covered disjoint fields; fixed-width field encode/decode round trips; checked overflow rejection; arbitrary-offset MSB-first field round trips; lower/higher-field non-interference including gaps; packed-layout value uniqueness; descriptor `(octet,msb)` coordinate bridge; ByteArray bounds/empty rejection | Finite fixed-size abstract layouts. No Go source refinement, variable-length fields, conditions or sequential interpreter. |
| Phase 1 `SharedBufferProof.lean` | A finite list of placed fields serialized into one shared fixed-size MSB-first `ByteArray`; selected field recovery with arbitrary finite lower/higher contributions under packed-layout, disjointness and segment-bound premises | Abstract packed-field model. Does not prove the in-place Go write loop or the real Placement compiler/executor. |
| Phase 2-A `GoBitLoopProof.lean` | Boolean-stream model of the imperative MSB-first writer/reader loop; read-after-write recovery for an in-range destination; preservation of every bit outside the written interval; length preservation | Boolean stream, not Go bytes or memory; destination-fit premise is explicit. |
| Phase 2-B `GoByteMaskProof.lean` | `BitVec 8` model of `1 << (7-bitFromMSB)`, set branch `|=` and clear branch `&^=`; selected bit set correctly and other bits in the octet preserved | Single-octet fixed-width model, not the full Go function. |
| Phase 2-C `GoByteIndexProof.lean` | Stream-index quotient/remainder reconstruction, in-range octet bound, bounded byte-list stream lookup, and `uint64` source mask extraction for shifts 0–63 | Mathematical byte-list/`BitVec` model; no concrete Go `[]byte`/`byte` refinement or multi-octet loop composition. |
| Phase 2-D.1 `GoUInt8BridgeProof.lean` | Lossless `UInt8`/`BitVec 8` view in both directions; pointwise byte-list view preserves length and round-trips | Representation bridge only. It does not prove Go memory semantics or ByteArray mutation. |
| Phase 2-D.2 `GoByteUpdateProof.lean` | Functional list model of indexed octet update: length preserved, selected octet updated, other octets unchanged, selected bit correct and other bits in the selected octet unchanged | Functional list model, not actual Go memory semantics or the complete read/write loop. |
| Phase 2-E `GoByteLoopProof.lean` | Indexed octet update equals one stream-bit update; the byte-list `writeBitsAt` loop flattens to `writeBitsLoop`; length preserved; read-after-write recovers `valueBitsMSB`; bits outside the written interval are preserved (also through direct byte-indexed read) | Mathematical `List (BitVec 8)` model with explicit fit premise `start+width ≤ octets.length*8`; not actual Go memory/overflow/bounds/error refinement. |
| Phase 3-A `LengthBoundaryProof.lean` | Big-endian length-prefix reads with value < 256^width and truncation rejection; encoded-prefix round trip; following-octets and inclusive boundary soundness/rejection; composed read-and-boundary corollaries | Abstract `List Nat` model; width-generic read; no LENGTH_WIDTH selection, length derivation/count/named-field/constant measures, conditional overlap, integer overflow or Go source refinement. |
| Phase 3-B `LengthMeasureProof.lean` | Go one/two-octet width restriction with value < 65536; constant exclusive/inclusive boundary soundness and rejection; named-field boundary/value matching and short/mismatch rejection | Abstract arithmetic; no actual LENGTH_WIDTH selection, runtime named-field lookup, counts, conditional/overlapping boundaries, overflow or Go source refinement. |
| Phase 3-C `LengthWidthProof.lean` | LENGTH_WIDTH default/case width selection; unknown-direction rejection; conflicting-width rejection; successful-result candidate consistency | Selection arithmetic only; no actual descriptor field lookup, discriminator/direction extraction, runtime parser or Go source refinement. |
| Phase 3-D `PlacementValidationProof.lean` | Simple contiguous validator acceptance implies ordered fields, coverage, pairwise disjointness, unique bit ownership and length lower bound; gap start rejected | Contiguous fixed-width validator model only; no actual Placement compiler, variable/conditional fields, all 24 segments or Go source refinement. |
| Phase 3-E `LengthCountProof.lean` | Count derived from total/header/element bit widths; count×width and header+product fit within total; remainder smaller than one element | Abstract count arithmetic only; no actual Runtime length derivation/count parser, malformed-length policy, variable widths or conditional blocks. |
| Phase 3-G `LengthExactProof.lean` | Derived length equals total iff the count division remainder is zero; remainder-zero iff exact derived length | Exact-count arithmetic only; no actual Runtime length derivation/count parser, malformed-length policy, variable widths or conditional blocks. |
| Phase 3-H `LengthWidthNoneIffProof.lean` | LENGTH_WIDTH selection returns `none` iff a direction error occurs or two distinct candidate widths exist | Abstract selection failure characterization only; no actual Runtime length derivation/count parser, malformed-length policy, variable widths or Go source refinement. |
| Phase 3-I `LengthWidthSomeIffProof.lean` | LENGTH_WIDTH selection returns `some w` iff no direction error, all candidates equal `w`, and `w` is the default or a candidate | Abstract selection success characterization only; no actual Runtime length derivation/count parser, malformed-length policy, variable widths or Go source refinement. |
| Phase 3-J `PlacementShiftAlgebraProof.lean` | Shift by `b` then `a` equals shift by `a+b`; shift by zero is identity | Algebraic properties of the abstract placement-shift helper only; no R1 Element Layout interpreter, variable/conditional/repeated/nested blocks or Go source refinement. |
| Phase 3-K `PlacementShiftStructureProof.lean` | Shift distributes over list append and preserves field count | Structural properties of the abstract placement-shift helper only; no R1 Element Layout interpreter, variable/conditional/repeated/nested blocks or Go source refinement. |
| Phase 3-L `PlacementShiftMembershipProof.lean` | Shifted-field membership iff the field is the image of a source field under the same shift | Membership property of the abstract placement-shift helper only; no R1 Element Layout interpreter, variable/conditional/repeated/nested blocks or Go source refinement. |
| Phase 3-M `PlacementShiftWithinProof.lean` | A fields-within bound shifts with the segment: `FieldsWithin fields length` implies `FieldsWithin (shiftFields offset fields) (offset + length)` | Bounds-preservation property of the abstract placement-shift helper only; no R1 Element Layout interpreter, variable/conditional/repeated/nested blocks or Go source refinement. |
| Phase 3-F `PlacementCompositionProof.lean` | Uniform field shift preserves disjointness; coverage/disjointness compose across adjacent segments; combined layout has unique bit ownership | Fixed-width sequential segment composition only; no R1 Element Layout interpreter, variable/conditional/repeated/nested blocks or all 24 segments. |
| Phase 4-A `ConditionPresenceProof.lean` | Three-valued condition AST with unknown short-circuit boundaries and determinism; biconditional/necessary-only/sufficient-only presence truth tables; fail-closed unknown check | Abstract truth-table/AST model; no real descriptor evaluator, reference/scope resolution, readiness classification, Decode/Encode evaluator equivalence or Go source refinement. |
| Phase 4-B `BranchSelectionProof.lean` | First-true conditional branch selection, unknown-guard fail-closed blocking, selected-tag provenance, determinism and all-false behavior | Abstract branch-selection model; no actual Descriptor branch evaluator, readiness classification, Decode/Encode evaluator equivalence or Go source refinement. |
| Phase 4-C `ReadinessClassificationProof.lean` | Three-valued readiness classification from presence checks; exact ready/notReady/unknown iff characterizations, unknown-condition handling and biconditional readiness | Abstract presence readiness model; no actual Descriptor rule readiness walk, complete message readiness, Decode/Encode evaluator equivalence or Go source refinement. |
| Phase 4-D `ReadinessAggregationProof.lean` | Rule-list readiness aggregation with precedence notReady > unknown > ready; empty, notReady member/origin, unknown-without-notReady theorems | Abstract rule-list aggregation; no actual Descriptor rule-list readiness walk, complete message readiness, Decode/Encode evaluator equivalence or Go source refinement. |
| Phase 4-E `ReadinessReadyIffProof.lean` | Rule-list aggregation is ready exactly when every member rule is ready | Abstract ready-outcome characterization only; no actual Descriptor rule-list readiness walk, complete message readiness, Decode/Encode evaluator equivalence or Go source refinement. |
| Phase 4-F `ReadinessOutcomeIffProof.lean` | Aggregation is notReady iff some member is notReady; aggregation is unknown iff no member is notReady and some member is unknown | Abstract outcome characterizations only; no actual Descriptor rule-list readiness walk, complete message readiness, Decode/Encode evaluator equivalence or Go source refinement. |
| Phase 4-G `ReadinessReadyNoUnknownProof.lean` | Aggregation is ready iff no member rule is notReady or unknown | Abstract ready-outcome characterization only; no actual Descriptor rule-list readiness walk, complete message readiness, Decode/Encode evaluator equivalence or Go source refinement. |
| Phase 5-A `ScopeResolutionProof.lean` | Lexical scope lookup (missing/unique/ambiguous), nearest-scope resolution, inner shadowing, outer fallback, ambiguity blocking outer unique binding, all-missing stack | Abstract lexical-name model; no dynamic ProtoBuf instance identity, real reference evaluator, sibling discovery, repeated/nested traversal or Go source refinement. |
| Phase 5-B `InstanceScopeProof.lean` | Active instance-stack lookup with explicit instance ids, nearest-type shadowing, path membership, matched-type correctness and sibling exclusion | Instance-path model; no actual ProtoBuf graph construction, repeated/nested traversal, sibling discovery, real reference evaluator or Go source refinement. |
| Phase 5-C `InstanceTreeProof.lean` | Root-to-node active paths in a dynamic instance tree; nonempty paths, root head and parent-prefix child paths | Abstract nested-instance traversal model; no actual ProtoBuf graph construction, child ordering/sibling semantics, real reference evaluator or Go source refinement. |
| Phase 5-D `InstanceTreeResolutionProof.lean` | Composes tree-path head/root with resolution membership: resolving an active path yields a frame on the path and starts at the root | Abstract composition only; no actual ProtoBuf graph construction, child ordering/sibling semantics, real reference evaluator or Go source refinement. |
| Phase 5-E `InstanceTreeResolutionTypeProof.lean` | Composes tree-path resolution with matched message type: frame on path, starts at tree root, frame.messageType = requested type | Abstract composition only; no actual ProtoBuf graph construction, child ordering/sibling semantics, real reference evaluator or Go source refinement. |
| Phase 5-F `InstanceTreeFallbackProof.lean` | If an active tree path's root frame does not match the requested message type, resolution on the full path equals resolution on the tail | Abstract composition only; no actual ProtoBuf graph construction, child ordering/sibling semantics, real reference evaluator or Go source refinement. |
| Phase 5-G `InstanceTreeHeadMatchProof.lean` | If an active tree path's root frame matches the requested message type, resolution returns that root frame immediately | Abstract composition only; no actual ProtoBuf graph construction, child ordering/sibling semantics, real reference evaluator or Go source refinement. |
| Phase 5-H `InstanceTreeResolutionCasesProof.lean` | Active tree-path resolution either returns its matching root frame immediately or falls back to the path tail on head mismatch | Abstract composition only; no actual ProtoBuf graph construction, child ordering/sibling semantics, real reference evaluator or Go source refinement. |
| Phase 6-A `MessageDispatchProof.lean` | EPD/message-type dispatch lookup, unknown EPD/selector rejection, unique found message, duplicate ambiguity, nonempty group/selector invariants | Abstract dispatch table; no selector-offset agreement, registry construction, header parsing, full descriptor-to-execution-path coverage or Go source refinement. |
| Phase 6-B `DispatchOffsetProof.lean` | Common EPD group selector offset, all-member agreement, conflicting-offset rejection, unique found entry extraction and successful-dispatch offset consistency | Abstract dispatch table; no actual descriptor registry construction, header parsing or full descriptor-to-execution-path coverage. |
| Phase 6-C `HeaderSelectorProof.lean` | Bounded one-octet wire selector read, truncation rejection, byte bound, and successful-dispatch entry consistency with the agreed EPD offset | Abstract header selector extraction; no actual descriptor registry construction, selector-offset derivation from descriptors or full descriptor-to-execution-path coverage. |
| Phase 7-A `MessageRoundTripProof.lean` | `Decode(Encode(x)) = x` for a generic micro-message with one header octet and optional one-octet length-delimited payload below 256 bytes; supporting one-octet length-prefix lemma | Micro-message model only; no reverse `Encode(Decode(b)) = b`, full Descriptor-driven layout, conditions/Placement or Go source refinement. |
| Phase 7-B `MessageReverseRoundTripProof.lean` | `Encode(Decode(b)) = b` for valid canonical bytes of the same simple micro-message; cursor-advance and zero-cursor one-octet value lemmas | Micro-message model only; no full Descriptor-driven layout, multiple/variable/conditional fields, Placement, semantic normalization or Go source refinement. |
| Phase 7-C `TwoFieldRoundTripProof.lean` | Header plus two one-octet fields: `Decode(Encode(x)) = x` for in-range values, canonical `Encode(Decode(b)) = b` for valid bytes, encoded length three | Fixed three-octet message only; no Descriptor-driven layout, variable/conditional/repeated fields, Placement or Go source refinement. |
| Phase 7-D `OctetFieldListProof.lean` | Header plus any number of one-octet fields; flatMap identity on valid octets; `Decode(Encode(x)) = x` and canonical `Encode(Decode(b)) = b` | Arbitrary fixed one-octet fields only; no Descriptor-driven variable-width layout, conditional/repeated nested fields, Placement or Go source refinement. |
| Phase 7-E `OptionalFieldProof.lean` | One-octet header plus optional one-octet value; canonical presence tag/value; `Decode(Encode(x)) = x` and canonical `Encode(Decode(b)) = b` | Optional presence only; no Descriptor-driven condition evaluation, variable-width/repeated nested fields, Placement or Go source refinement. |
| Phase 7-F `FieldListPackingProof.lean` | Arbitrary-width `(value,width)` field-list MSB-first packing over Nat; pack below total width; unpack-pack and pack-unpack round trips; width preservation | Abstract Nat bit-packing only; no byte-level encoding, Descriptor-driven layout, conditional/repeated nested fields, Placement or Go source refinement. |
| Phase 7-G `ByteFieldListProof.lean` | Byte-aligned variable-width field list; big-endian octet encode/decode; bit-width/octet-count power bridge; `Decode(Encode(fields)) = fields` and canonical `Encode(Decode(octets)) = octets` | Byte-aligned total width only; no Descriptor-driven layout, conditional/repeated nested fields, Placement or Go source refinement. |
| Phase 7-I `ByteFieldListLengthProof.lean` | Byte-aligned field-list encoder emits exactly `totalFieldWidth fields / 8` octets | Encoded-length property only; no Descriptor-driven layout, conditional/repeated nested fields, Placement or Go source refinement. |
| Phase 8-A `ErrorBoundaryProof.lean` | Checked UInt64 addition rejects overflow and returns exact sums; bounded slice success/rejection, result length and bounds postconditions, zero-length read | Generic abstract error model; no Go `int` implementation, complete Runtime error propagation, termination/resource bounds or Go source refinement. |
| Phase 8-B `MessageRejectionProof.lean` | Empty/header-only, truncated payload, trailing bytes, excess length and exact-length behavior for the F07 micro-message | Generic micro-message only; no full Descriptor-driven Codec, complete Runtime error propagation or Go source refinement. |
| Phase 8-C `ErrorPropagationProof.lean` | Fail-closed `ErrorOutcome` bind/map/combine laws, first-error short circuit, list-traversal error origin and success-length preservation | Generic error algebra only; no concrete Runtime error-code mapping, termination/resource bounds or Go source refinement. |
| Phase 8-D `FuelTraversalProof.lean` | Fuel-bounded traversal consumes one unit per element; successful result length ≤ fuel and = input length; enough fuel succeeds and insufficient fuel fails closed | Abstract fuel/resource model only; no Go `int` loop implementation, whole-Codec termination/complexity, concrete Runtime error-code paths or Go source refinement. |
| Phase 8-E `FuelTraversalSuccessProof.lean` | A successful fuel-bounded traversal implies every input element's step returned `some`; no element silently skipped | Abstract success property only; no Go `int` loop implementation, whole-Codec termination/complexity, concrete Runtime error-code paths or Go source refinement. |
| Phase 8-F `FuelTraversalFailureProof.lean` | A failing element step makes the fuel-bounded traversal return `none` | Abstract failure propagation only; no Go `int` loop implementation, whole-Codec termination/complexity, concrete Runtime error-code paths or Go source refinement. |
| Phase 8-G `FuelTraversalNoneIffProof.lean` | Traversal returns `none` iff the list is longer than the fuel or some element step fails | Abstract failure characterization only; no Go `int` loop implementation, whole-Codec termination/complexity, concrete Runtime error-code paths or Go source refinement. |
| Phase 8-H `FuelTraversalSomeIffProof.lean` | Traversal succeeds iff the list fits in the fuel and every element step succeeds | Abstract success characterization only; no Go `int` loop implementation, whole-Codec termination/complexity, concrete Runtime error-code paths or Go source refinement. |
| Phase 8-I `FuelTraversalCorrespondenceProof.lean` | Inductive `StepCorrespondence` and pointwise alignment between successful traversal results and input element steps | Abstract correspondence only; no Go `int` loop implementation, whole-Codec termination/complexity, concrete Runtime error-code paths or Go source refinement. |
| Phase 8-J `FuelTraversalCorrespondenceLengthProof.lean` | Pointwise step correspondence implies equal input/result lengths | Abstract length preservation only; no Go `int` loop implementation, whole-Codec termination/complexity, concrete Runtime error-code paths or Go source refinement. |
| Phase 6-D `RegistryValidationProof.lean` | Well-formed registry (agreed group offsets, at most one entry per key) implies unambiguous dispatch and selector uniqueness; successful-dispatch offset extraction | Registry-level invariant model only; no actual registry construction, descriptor-derived offsets or full descriptor-to-execution-path coverage. |
| Phase 6-E `RegistryCheckerProof.lean` | Executable Boolean registry checker; group-offset check iff; acceptance implies well-formedness; completeness for well-formed registries; empty registry accepted | Concrete checker ↔ abstract invariant only; no actual descriptor registry construction, descriptor-derived offsets or full descriptor-to-execution-path coverage. |
| Phase 6-F `RegistryConstructionProof.lean` | Executable `buildRegistry` accepts exactly well-formed registries; accepted result is the input list; some/none iff characterizations | Accept/reject constructor contract only; no actual descriptor registry construction, descriptor-derived offsets or full descriptor-to-execution-path coverage. |
| Phase 6-G `RegistryDispatchProof.lean` | End-to-end consistency: well-formed registry + successful dispatch + wire selector at the agreed EPD offset identify one entry with matching offset, message type and message | Abstract registry/dispatch/header-selector consistency only; no actual descriptor registry construction, descriptor-derived offsets or full descriptor-to-execution-path coverage. |
| Phase 6-H `RegistryBuildDispatchProof.lean` | Composes an accepted `buildRegistry` result with end-to-end dispatch/wire consistency: same offset/type/message agreement | Abstract constructor/dispatch composition only; no actual descriptor registry construction, descriptor-derived offsets or full descriptor-to-execution-path coverage. |

## Coverage against the required properties

Legend:

- **Proved (abstract):** a kernel-checked Lean theorem for the stated abstract
  model, under the listed assumptions.
- **Partial:** a relevant abstract theorem or source/test fact exists, but the
  full production property is not proved.
- **Tested only:** covered by tests/corpus diagnostics, not a formal proof.
- **Not proved:** no proof obligation discharged.

| Required property | Status in the existing work | Evidence and precise boundary |
|---|---|---|
| Codec execution termination | **Partial (abstract fuel model/success/failure/correspondence properties) / not proved for whole Codec** | Lean functions are total over finite lists/naturals and finite-width loops; Phase 8-D adds a fuel-bounded traversal resource model with successful result length ≤ fuel and enough/insufficient fuel behavior; Phase 8-E proves success implies every element step succeeded; Phase 8-F proves a failing element step makes traversal fail; Phase 8-G characterizes failure exactly (insufficient fuel or failing step); Phase 8-H characterizes success exactly (enough fuel and all element steps succeed); Phase 8-I proves pointwise result/step correspondence; Phase 8-J proves correspondence preserves lengths. There is still no source-level termination proof of `Decode`, `Encode`, conditional walks or the Placement interpreter. Tests exercise normal, truncated and malformed paths. |
| Bit and byte consumption boundaries | **Proved (abstract) + source/test evidence** | Lean proves field-fit/ByteArray bounds, empty-input rejection and outside-interval preservation under explicit in-range premises. Phase 2-E proves indexed octet update equals one stream-bit update and that the byte-list write/read loops compose under `start+width ≤ octets.length*8`. Candidate `readBitsAt` checks negative offsets/width and `start+width > 8*len(data)`; tests cover truncation and fixed bits. No Lean proof relates the Go integer/bounds/error code to the model. |
| Length and scope consistency | **Partial (abstract length measures/selection/count arithmetic/exactness/scope/instance/tree paths/resolution/type/tail/head composition) + tested only for derivations/runtime evaluator** | Phases 3-A/3-B/3-C prove big-endian length-prefix reading, encoded-prefix round trip, following/inclusive boundary arithmetic, Go width restriction, constant/named-field measure arithmetic, and LENGTH_WIDTH default/case/conflict selection under explicit premises; Phase 3-E proves count-from-bit-length arithmetic and remainder < element width; Phase 3-G proves exact derived length iff zero remainder; Phase 3-H characterizes LENGTH_WIDTH selection failure exactly; Phase 3-I characterizes LENGTH_WIDTH selection success exactly. Phase 5-A models lexical scope lookup, nearest-hit resolution, outer fallback and same-scope ambiguity; Phase 5-B adds explicit instance-stack resolution, shadowing and sibling exclusion; Phase 5-C models root-to-node instance-tree active paths; Phase 5-D composes tree-path head/root with resolution membership; Phase 5-E composes resolution with matched message type; Phase 5-F reduces head-mismatch tree-path resolution to the tail; Phase 5-G resolves a matching tree root immediately; Phase 5-H combines the root-match and head-mismatch fallback cases. No Lean model yet of actual descriptor field lookup, actual Runtime length derivation/counts, runtime named-field lookup, actual ProtoBuf graph construction, real reference evaluator or conditional-block binding; candidate scope/length tests remain empirical. |
| Decode/Encode semantic round-trip | **Proved (abstract) / partial** | Abstract fixed-width MSB-first field and shared-buffer round trips are proved; Phase 7-A proves `Decode(Encode(x)) = x` for a generic one-header/optional length-delimited payload micro-message, Phase 7-B proves canonical `Encode(Decode(b)) = b` for its valid bytes, Phase 7-C extends both directions to a three-octet message with header plus two one-octet fields, Phase 7-D extends to an arbitrary number of one-octet fields, Phase 7-E adds canonical optional one-octet field presence, Phase 7-F proves arbitrary-width field-list Nat packing/unpacking round trips, Phase 7-G adds byte-aligned big-endian octet round trips, and Phase 7-I proves the encoded octet length. The whole message pipeline with variable-length fields, repeated/oneof layouts, conditions and Placement is not proved. Full tests and the actual samples-only R4 replay are tests/diagnostics, not completeness proof. |
| Placement execution path coverage | **Abstract partial (validator soundness/composition/shift algebra/structure/membership/bounds) + tested paths** | Lean covers fixed-coordinate packed fields, shared-buffer composition, Phase 3-D contiguous-validator soundness, Phase 3-F sequential composition (uniform shift, coverage/disjointness composition, unique ownership), Phase 3-J placement shift composition/zero-shift identities, Phase 3-K shift append distribution/length preservation, Phase 3-L shifted-field membership characterization, and Phase 3-M fields-within bound preservation. It does not cover the R1 sequential segment interpreter or every Element Layout. Candidate tests assert 10 formal Placement rules / 24 segments = 3 segment-codec + 21 Element-Layout + 0 fail-closed, and exercise QoS/full-PDU vectors. This is test coverage, not a theorem that all 24 production paths are correct. |
| Message dispatch coverage | **Partial (abstract dispatch lookup/offset agreement/header selector/registry well-formedness/checker/constructor/end-to-end consistency/composition) + tested** | Phases 6-A/6-B/6-C/6-D/6-E/6-F/6-G/6-H prove EPD/message-type lookup, unknown EPD/selector rejection, unique found message, duplicate ambiguity, selector-offset agreement, bounded wire-selector extraction/dispatch consistency, registry well-formedness ⇒ unambiguous dispatch/selector uniqueness, a sound/complete executable registry checker, an accept/reject constructor contract, end-to-end registry/dispatch/wire consistency and its composition with the constructor. They do not prove actual descriptor registry construction, descriptor-derived selector offsets or full descriptor-to-execution-path coverage. |
| Conditional rule execution consistency | **Partial (abstract presence truth table/branch selection/readiness classification/aggregation/outcome characterizations) + tested** | Phase 4-A proves three-valued condition evaluation for an abstract AST, unknown short-circuit boundaries, determinism, and the three presence-relation truth tables; Phase 4-B proves first-true branch selection with fail-closed unknown guards and selected-tag provenance; Phase 4-C classifies presence outcomes into ready/notReady/unknown; Phase 4-D aggregates rule-list readiness with precedence notReady > unknown > ready; Phase 4-E characterizes ready aggregation exactly (every member rule ready); Phase 4-F characterizes notReady and unknown aggregation exactly; Phase 4-G characterizes ready aggregation as no notReady and no unknown member. No Lean proof yet of the actual Descriptor evaluator, reference/scope resolution, complete message readiness or Decode/Encode evaluator equivalence; candidate scope and formal-descriptor tests remain empirical. |
| Completeness for the valid input domain | **Not proved** | The abstract field encoder accepts all in-range values for its fixed-width model, but no theorem states that every valid NAS/3GPP message in the full domain decodes and round-trips. The actual samples-only PR #52-head replay at integration head `030d5aa` gives 244/299 unique MATCH; that empirical rate is not a completeness result. |
| Explicit rejection of invalid input | **Partial** | Lean proves out-of-range checked field encoding rejection, empty ByteArray rejection, Phase 8-A checked UInt64 overflow/bounded-slice rejection, Phase 8-B truncated/trailing/excess-length rejection for the simple micro-message, and Phase 8-C fail-closed first-error propagation/error-origin laws. Candidate negative/CHECK tests cover malformed/truncated/unknown/comprehension-required/security-wrapped inputs and fail-closed conditions. No theorem proves every malformed full message is rejected with a defined error rather than merely failing later. |

## Assumptions and unproved obligations

The proof results depend on explicit abstract premises: finite fixed-size
segments, valid field widths, values fitting their declared widths, pairwise
disjoint coverage for ownership, packed/lower/higher layout bounds, a
destination interval that fits the existing stream, and valid shift/width
ranges. They do not model Go slice memory, integer overflow, compiler
acceptance of a Descriptor, or error propagation through the whole Codec.

The following remain open and are not claimed as proved:

1. source-level refinement from the concrete Go `[]byte`/`byte`/`uint64`
   operations and error paths to the Lean models;
2. variable-length fields, length derivations, nested/repeated/oneof
   structures and sequential Element Layout execution;
3. conditional presence, lexical scope resolution and Decode/Encode evaluator
   equivalence across the whole pipeline;
4. compiler acceptance implying coverage, disjointness, width and bounds;
5. all 24 formal Placement segments and whole-message round-trip/completeness;
6. whole-Codec termination and an exhaustive invalid-input rejection theorem.

Accordingly, the candidate may cite existing proofs only for the abstract
primitive properties above. Passing Go tests, R1/R2/R3 regressions, samples-only
R4 diagnostics and the Lean kernel checks are four distinct evidence classes.
No claim is made that the entire 3GPP NAS protocol is complete or formally proved.
