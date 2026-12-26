# Formal proof consolidation manifest

Date: 2026-12-26

Consolidation branch: `integration/formal-codec-proof-consolidated-20261226`
Base: `experiment/formal-generic-core-append-composition-20261226` @ `f7f69a10f80988290c252dd53cdf2acaad209173`

## Source proof PRs retained as provenance

The following stacked proof PR heads are included by ancestry in the base branch. Their original PRs and branches are intentionally left open and unchanged until this consolidated Draft has passed exact-head CI and independent review.

| PR | Source branch | Head |
|---:|---|---|
| #29 | `feat/placement-r1-integration-20261224` | `4b0e3834679347a423133c7bfefad1b2b526c988` |
| #30 | `experiment/formal-placement-lean-phase0-20261225` | `56c35982c5ac618ad6b4c95f1927d2dd2b67aab7` |
| #32 | `experiment/formal-placement-shared-buffer-phase1-20261225` | `7665324df75d137eb15ecd0fe683e033b3e8f0a9` |
| #33 | `experiment/formal-go-bit-loop-refinement-phase2a-20261225` | `66df0a6152e51a4d79972fa61261b38d50f77104` |
| #34 | `experiment/formal-go-byte-mask-refinement-phase2b-20261225` | `55daf6899e989ba780bb8ee6638d3d5d8e33e154` |
| #35 | `experiment/formal-go-byte-index-refinement-phase2c-20261225` | `8be1035a3e94dc8ebc2df49209abb3c466e80993` |
| #36 | `experiment/formal-go-uint8-bridge-phase2d1-20261225` | `931c3a3e635357b6d5b731c9b2bfe628817d976b` |
| #37 | `experiment/formal-go-byte-update-phase2d2-20261225` | `b28cb78598320ac9320c1ab55bdff2824743312f` |
| #51 | `experiment/formal-go-byte-loop-phase2e-20261225` | `017546476041a8e0e8fa7fce610dd9d0da1a1c32` |
| #52 | `experiment/formal-length-boundary-phase3a-20261225` | `d7e2c395c192f84f44bd6b9ca9c817c09aba8df5` |
| #53 | `experiment/formal-length-measure-phase3b-20261225` | `3e6d131ccd6203e167163cf853a66856b665afa7` |
| #54 | `experiment/formal-length-width-phase3c-20261225` | `b2747c0abffa21529f4fd53d29be9b8568e5947e` |
| #55 | `experiment/formal-condition-presence-phase4a-20261225` | `79b2aed7220df11d32e9a42c449c3d1156fce3f2` |
| #56 | `experiment/formal-scope-resolution-phase5a-20261225` | `c0165791f9c15cb1832d4063a3ca7e4cf2b10722` |
| #57 | `experiment/formal-message-dispatch-phase6a-20261225` | `9ee0ff125336c4c8e4761d94d93a929c13c9ebea` |
| #58 | `experiment/formal-message-roundtrip-phase7a-20261225` | `efa297d96bd41879c15586c9c6fe06e9b59919b0` |
| #59 | `experiment/formal-message-reverse-roundtrip-phase7b-20261225` | `89e4b4a2de1a88765d051025c2a99f4f960e1f3a` |
| #60 | `experiment/formal-error-boundary-phase8a-20261225` | `4d776f865b9d251ca0343152c2310f9f6b3d61fe` |
| #61 | `experiment/formal-dispatch-offset-phase6b-20261225` | `d87f754f138108f0d8a3ec64d58c1abdd16f9cc2` |
| #62 | `experiment/formal-header-selector-phase6c-20261225` | `d09b9428f7df6bdfb2f301e7d9c8bd31758fcdd2` |
| #63 | `experiment/formal-message-rejection-phase8b-20261225` | `48630fd1e4ef95e2262130057e8deb8e171c4bcf` |
| #64 | `experiment/formal-placement-validation-phase3d-20261225` | `c00cbd94fd5870914da56fb476a806f176de8026` |
| #65 | `experiment/formal-instance-scope-phase5b-20261225` | `3d84bcd1934b20b5b405f3c39bf67479a3bfe1a2` |
| #66 | `experiment/formal-error-propagation-phase8c-20261225` | `a1309b826347ae0342fe18ba5ee4154752411192` |
| #67 | `experiment/formal-registry-validation-phase6d-20261225` | `06627355bd7ac9dbd7f0945541e30eba1a9869b6` |
| #68 | `experiment/formal-branch-selection-phase4b-20261225` | `dcef30233ea71fd4a9901109db54ce7517a4291c` |
| #69 | `experiment/formal-length-count-phase3e-20261225` | `43231e153a77da11695e0fc9d9ce3ba38703b40b` |
| #70 | `experiment/formal-placement-composition-phase3f-20261225` | `b2f4664e1b74bc66006904e35b43d8bbdbe6a0d7` |
| #71 | `experiment/formal-two-field-roundtrip-phase7c-20261225` | `9936953158a990b6f039e5776eb6772c52d3a8fe` |
| #72 | `experiment/formal-readiness-classification-phase4c-20261225` | `eb1c25334b593155421423e8c6116859bed3fcf1` |
| #73 | `experiment/formal-registry-checker-phase6e-20261225` | `cb18d0fceaca10657196a0fb25e46ab4f5ac1f73` |
| #74 | `experiment/formal-instance-tree-phase5c-20261225` | `036fea23990a123e0697b32d2dc740ab5cc31267` |
| #75 | `experiment/formal-fuel-traversal-phase8d-20261225` | `8f710bd9e8686652298c99dd60497d69a938eb47` |
| #76 | `experiment/formal-length-exact-phase3g-20261225` | `8bc0c7982617c8580168abd420af051fbd9779e1` |
| #77 | `experiment/formal-octet-field-list-phase7d-20261225` | `fb0f5e2ebfa7e4363a8f904efb43b28982c62e6f` |
| #78 | `experiment/formal-registry-construction-phase6f-20261225` | `0a840f0e75459bf38b345fda95ae5775770fa877` |
| #79 | `experiment/formal-optional-field-phase7e-20261225` | `cf7ac4b2d5b0568ef2bf97a6b3e53c53ae1c4956` |
| #80 | `experiment/formal-readiness-aggregation-phase4d-20261225` | `c31dd575746b6f8c5889f0ea65ff8ce156e6d184` |
| #81 | `experiment/formal-fuel-success-phase8e-20261225` | `c5f410f947e7b5b67744cf2a583336e2b2ca257e` |
| #82 | `experiment/formal-registry-dispatch-phase6g-20261225` | `892129401a24ddfef20079c0d3d872f114597a32` |
| #83 | `experiment/formal-field-list-packing-phase7f-20261225` | `84fa756fa39c58498c30543e0b8e4815abcb7eb6` |
| #84 | `experiment/formal-byte-field-list-phase7g-20261225` | `613e13c18cbf4e0198c70c15f56bb9ae502cb9b7` |
| #85 | `experiment/formal-fuel-failure-phase8f-20261225` | `0d1b77a80484e1524c476d7b7d48b5079b7144aa` |
| #86 | `experiment/formal-fuel-none-iff-phase8g-20261225` | `cdf6cb600faaaae847dc8f88137a8260dca15efb` |
| #87 | `experiment/formal-fuel-some-iff-phase8h-20261225` | `e180ae2ab90f1537715632df91d4925e395c990b` |
| #88 | `experiment/formal-byte-field-length-phase7i-20261225` | `4ce3cf1b9de59720c105a4d43e2f7d34c0cef3fa` |
| #89 | `experiment/formal-registry-build-dispatch-phase6h-20261225` | `dad5ed5cd89b3458dabb7b80a49b09f4bacb8e4c` |
| #90 | `experiment/formal-tree-resolution-phase5d-20261225` | `c41eb9cf405c43a3783c45002ec5a7391a883604` |
| #91 | `experiment/formal-fuel-correspondence-phase8i-20261225` | `d526375dcf603b2508627168205df059e072667f` |
| #92 | `experiment/formal-correspondence-length-phase8j-20261225` | `4fdf51cf00e7aa1e64053466da3024ae72a9bff8` |
| #93 | `experiment/formal-length-width-none-iff-phase3h-20261225` | `0f6b87a2a1e8088e21f0a974e6622366534cc9ee` |
| #94 | `experiment/formal-length-width-some-iff-phase3i-20261225` | `fc21ff6485771f94684dcdb09a18a6c5ed78472e` |
| #95 | `experiment/formal-readiness-ready-iff-phase4e-20261225` | `bc566e4d870501cb6764c4ea3e50bf6f44514374` |
| #96 | `experiment/formal-readiness-outcome-iff-phase4f-20261225` | `4a327c00a24e11d595b2fe7f793d727567a8bd24` |
| #97 | `experiment/formal-tree-resolution-type-phase5e-20261225` | `fe5c73d35cc421cf876c783b6393a94bae0dfd92` |
| #98 | `experiment/formal-tree-fallback-phase5f-20261225` | `0397106cc43569516cfc68cea2c0d1bd8befee28` |
| #99 | `experiment/formal-tree-head-match-phase5g-20261225` | `9239124cf5fdcb64055eaa48ff78c9c74551cdae` |
| #100 | `experiment/formal-tree-resolution-cases-phase5h-20261225` | `dd41b506fc6fd50ba05a06b40ffa7e620c7ebd67` |
| #101 | `experiment/formal-readiness-ready-no-unknown-phase4g-20261225` | `bbaf4c883068bf7ee63944ea0a63df118d2deba5` |
| #102 | `experiment/formal-placement-shift-algebra-phase3j-20261225` | `d311aa2f8e8c473e39015cb7a0795048c375c4fb` |
| #103 | `experiment/formal-placement-shift-structure-phase3k-20261225` | `5ad866863a23f19c4418425d2ad8c5cb8677998d` |
| #104 | `experiment/formal-placement-shift-membership-phase3l-20261225` | `8b8116a2e35b7b78e20dd841e5397c99ad68956e` |
| #105 | `experiment/formal-placement-shift-within-phase3m-20261225` | `12fbcc6e90bd273f562ec9a51e26c0372c2883b8` |
| #106 | `experiment/formal-instance-resolution-soundness-phase5i-20261225` | `2c48947e784ed7d22e522ef5a04bad6095bc07a2` |
| #107 | `experiment/formal-instance-resolution-existence-phase5j-20261225` | `6ca33a0e6385d8b1313809f03db74ac498630f0b` |
| #108 | `experiment/formal-instance-resolution-iff-phase5k-20261225` | `6fd732e951befc24e81b539216ca56a27d40b552` |
| #110 | `experiment/formal-instance-resolution-none-iff-phase5l-20261225` | `721c3abef32a94aa957a8bd6b5ef7d5818669b9b` |
| #111 | `experiment/formal-dispatch-found-iff-phase6i-20261225` | `6ddaa85df2e72e9dad54d78091e3b881bea41319` |
| #112 | `experiment/formal-readiness-relations-phase4h-20261225` | `1c7b357814886ac39751de7881bde6afbb99933f` |
| #113 | `experiment/formal-placement-shift-within-iff-phase3n-20261225` | `4045f84325f6e6986f0aa214407ee01e6ba8c405` |
| #114 | `experiment/formal-byte-field-list-length-iff-phase7j-20261225` | `bd72087769e95f0e736be1af1743d1bd8b2e91f6` |
| #115 | `experiment/formal-placement-shift-disjoint-iff-phase3o-20261225` | `d7d4dc7acbd06fa6d9ed544f1547fbdffcf9a2c4` |
| #116 | `experiment/formal-readiness-not-ready-phase4i-20261225` | `a81f9af216febea45de9bec2f751469e7ad8e58a` |
| #117 | `experiment/formal-length-read-none-iff-phase3p-20261225` | `9410d212fe7a7f83e2fec822ac4024710c00d58c` |
| #118 | `experiment/formal-length-read-some-iff-phase3q-20261225` | `9e150f0138b994711961d3061e3713b80f74713e` |
| #119 | `experiment/formal-slice-within-iff-phase8k-20261225` | `506009b579bc2a4b3f4653d4af2ce443d82707dd` |
| #120 | `experiment/formal-checked-uint64-none-iff-phase8l-20261225` | `d5957d15f45304069815c386901261dc06e71625` |
| #121 | `experiment/formal-checked-uint64-some-iff-phase8m-20261225` | `f80ba243e5e29b5155e70d0bee6f07fa8ccc79d3` |
| #123 | `experiment/formal-ciot-container-semantics-20261226` | `064b4ff927aa8568abc57229e78241758e8a2b80` |
| #125 | `experiment/formal-ciot-container-validity-20261226` | `916840bb4bd0cb95e1749eb84f6cde0310fcc3dd` |
| #126 | `experiment/formal-ciot-container-characterization-20261226` | `47489b011aca1efbe9f9bc4ee26fa90dd70b440b` |
| #128 | `experiment/formal-ciot-descriptor-instantiation-20261226` | `a6bb233daa35351681c1f6bf06046b5c2c8ff8ae` |
| #129 | `experiment/formal-ciot-descriptor-rules-20261226` | `2b25cdc8ad7794f6785f8e3ef0f142cd4c5c0bce` |
| #130 | `experiment/formal-ciot-first-octet-20261226` | `d5bc2b6bd71fa4985953a294d913dbd4490d197a` |
| #131 | `experiment/formal-ciot-occurrence-20261226` | `952f470620dc70d96d982ebf123e3c52119212bd` |
| #132 | `experiment/formal-ciot-instance-summary-20261226` | `8bec4b381550248f0538d92128bfba8e50ab6a67` |
| #134 | `experiment/formal-generic-core-semantics-20261226` | `7aa8e56116c1b926fe9dbd7e35e20f263b4ff98b` |
| #135 | `experiment/formal-generic-core-bytes2-20261226` | `3c210a116b7d572518a7813e5072292884ac3108` |
| #137 | `experiment/formal-generic-core-minlen-20261226` | `5b8e641f8c351f7dd24c4c2757775e74d2ffb34b` |
| #139 | `experiment/formal-generic-variant-20261226` | `c3c2690587c8b21819c503fabebc59e8b095b049` |
| #140 | `experiment/formal-generic-variant-wf-20261226` | `3f1ce8d4423eb081d6dac7014b1cb534febd6c8a` |
| #141 | `experiment/formal-generic-core-length-connection-20261226` | `fd74f0044976cd3124151900cb752d45a530007d` |
| #142 | `experiment/formal-generic-variant-characterization-20261226` | `7b6fb33bf11e58d47c90b416bf93cdf2b88a71c0` |
| #143 | `experiment/formal-generic-variant-failure-characterization-20261226` | `434f2e2ff1c91f7ad91b8cc1f0d1c8a8d49e36dd` |
| #144 | `experiment/formal-generic-core-bytes2min-20261226` | `cfa7f1499ec239deebad63860624d4d046a8f0ef` |
| #146 | `experiment/formal-generic-core-min-connection-20261226` | `4bb0595a1ff8ef32dddc97330e2e69568c3e91d4` |
| #147 | `experiment/formal-generic-core-decode-length-connection-20261226` | `09f5de6fc1448e938be93e4615c08bd35f96733a` |
| #149 | `experiment/formal-generic-core-min-decode-length-connection-20261226` | `b2505ae2ca7de74c77ec4cf6e47b4518370545c4` |
| #150 | `experiment/formal-generic-core-append-composition-20261226` | `f7f69a10f80988290c252dd53cdf2acaad209173` |

## Independent model-contract contribution

PR #151 was based on main, not on the stacked proof chain. Only its unique `formal/lean/CodecModel.lean` module is carried into this consolidation. Its stale copies of the workflow, PlacementProof, SharedBufferProof, README, lakefile and toolchain files are not copied over the later proof-chain versions.

`CodecModel.lean` is explicitly a type/contract skeleton. Predicates and execution/specification functions currently contain placeholders; it is not counted as a completed semantic or runtime-refinement proof. CI compiles the module and rejects `sorryAx`, but does not claim the contract obligations are discharged.

## Scope and safety

- No Go runtime, production API, Schema, NAS wire format, main, release, tag, or published artifact is changed.
- No source PR is merged or closed by this consolidation commit.
- The final consolidated PR remains Draft until exact-head Lean CI, axiom audit, source-to-model correspondence review, and independent review are complete.