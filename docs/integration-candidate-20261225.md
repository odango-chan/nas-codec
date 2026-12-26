# NAS Codec unified integration candidate — 2026-12-25

Status: **OPEN / Draft integration candidate**. This report is the engineering
close-out for the unified candidate. It is not merge authorization, a release,
or a claim that the full external R4 replay (including contexts-848) was
executed on the candidate. The samples-only replay at integration head
`7b0219e` is recorded in section 7; contexts-848 remains blocked.

## 1. Baseline and immutable boundaries

| Item | Value |
|---|---|
| Repository | `odango-chan/nas-codec` |
| Latest `main` used as base | `9ace711c277d88e6280b5d5542d213454d60d0fa` |
| Integration branch | `integration/nas-codec-candidate-20261225` |
| Accepted source head merged | `3cadb1057beb3359c482086eae0d3fa986ab2e21` (PR #31) |
| Integration merge commit | `6f225c97ff2ff6d2e3ef6e79af28b33d01b49b69` |
| Merge method | `git merge --no-ff 3cadb1057beb3359c482086eae0d3fa986ab2e21` on a branch created from latest `main` |
| Source merge tree | Equal to the PR #31 head tree; no code conflicts and no extra code commits |
| Latest integration head | `7b0219e3d508d9c159dcc0fae218e49d37c3df69` (docs, restored corpus/provenance, integrity test and R4 samples-only evidence; runtime tree unchanged) |
| ca-schemas historical snapshot | `f71a0991206a4e002bfc4fb02121ecb387aeb22d` |
| ca-schemas main-base snapshot | `73b5a7cba27c92217933cec87d414cf408812888` |
| ca-schemas PR #52 head snapshot | `be93b0e826e3b5a890b65d1e3ef0a8af444ba605` |

`main` was not modified. The original PR branches were not rewritten. The
integration branch is independent and remains a Draft PR target for `main`.

The candidate runtime code is byte-for-byte the accepted PR #31 head. The
post-merge commits add documentation, the restored original `samples.csv`,
provenance/license material, an integrity test and the samples-only R4
evidence. The candidate exact-head samples-only replay observed zero row
differences against the accepted head; `contexts.csv` remains missing. See
section 7 for the separate contexts-848 blocker.

## 2. Actual dependency graph and integration order

The PR numbers are not the dependency order. Git ancestry gives the actual
stack:

```text
main 9ace711
  └─ #26 R1                         b9fdd21  (81 commits vs main)
       └─ #29 Placement on R1     4b0e383  (50 commits vs #26 head)
            └─ #20 R2             ab73dc6  (75 commits vs #29 head)
                 └─ #21 R3        a1084e2  (6 Git commits vs #20 head)
                      └─ #22 R4   fa97ce5  (47 Git commits vs #21 head)
                           └─ #31 Scope resolver  3cadb10  (2 commits vs #22 head)

Parallel, not an ancestor of #29:
main 9ace711 ── #28 standalone Placement 9c9b645 (156 commits vs main)
```

`#26`, `#29`, `#20`, `#21`, `#22` and `#31` are all ancestors of the accepted
head `3cadb10`. `#28` has a different merge base (`main`) and is not an
ancestor of `#29`; it is the earlier standalone Placement line on `main`, while
`#29` is the R1-compatible Placement successor. Both must not be merged into
the same candidate.

### Pull-request inventory

The commit count is computed from Git (`git rev-list --count base..head`) for
the current base/head refs. GitHub's PR timeline can list older commits from a
stacked base that has since advanced; that is not an additional Git dependency.

| PR | Actual base ref @ head | Head | Git commits vs current base | Target | Exact-head CI | Disposition |
|---|---|---|---:|---|---|---|
| #26 R1 | `main` @ `9ace711` | `b9fdd21b214dd5660dfaa9c79f820872831ed613` | 81 | `main` | [run 51483272305](https://github.com/odango-chan/nas-codec/actions/runs/51483272305) — **FAILURE** | Superseded by #29; its commits are ancestors of #29. Do not merge separately. |
| #28 standalone Placement | `main` @ `9ace711` | `9c9b645dd03b82a82e46e32bf789a0e13e29be44` | 156 | `main` | [run 51534908311](https://github.com/odango-chan/nas-codec/actions/runs/51534908311) — **SUCCESS** | Parallel earlier implementation; not an ancestor of #29. Superseded by #29 for this candidate. Do not merge both. |
| #29 Placement on R1 | `feat/r1-load-decode-encode-no-validate-20261223` @ `b9fdd21` | `4b0e3834679347a423133c7bfefad1b2b526c988` | 50 | R1 branch | [run 51710456266](https://github.com/odango-chan/nas-codec/actions/runs/51710456266) — **SUCCESS** | Accepted integration carrier for R1 + Placement; integrated through #31 ancestry. |
| #20 R2 | `feat/placement-r1-integration-20261224` @ `4b0e383` | `ab73dc6cf57dc41596b9f767248cb76668d9f586` | 75 | #29 branch | [run 51717135188](https://github.com/odango-chan/nas-codec/actions/runs/51717135188) — **SUCCESS** | Integrated through #31 ancestry. |
| #21 R3 | `feat/r2-remove-digest-load-options-20261225` @ `ab73dc6` | `a1084e22c71419ccd77da49001ac207706603e2c` | 6 | #20 branch | [run 51717573050](https://github.com/odango-chan/nas-codec/actions/runs/51717573050) — **SUCCESS** | Integrated through #31 ancestry. |
| #22 R4 | `feat/r3-nas-boundary-newnas-20261225` @ `a1084e2` | `fa97ce54524e6791c3e89393e8a8b65c1fbd9bfd` | 47 | #21 branch | [run 51722462174](https://github.com/odango-chan/nas-codec/actions/runs/51722462174) — **SUCCESS** | Integrated through #31 ancestry. |
| #31 Scope resolver | `feat/r4-deduplicated-corpus-regression-20261225` @ `fa97ce5` | `3cadb1057beb3359c482086eae0d3fa986ab2e21` | 2 | #22 branch | [run 51744266958](https://github.com/odango-chan/nas-codec/actions/runs/51744266958) — **SUCCESS**; fresh same-head dispatch [51754389311](https://github.com/odango-chan/nas-codec/actions/runs/51754389311) — **SUCCESS** | Accepted source head for this candidate; independent review accepted at code-review level. |

The six code PRs are all OPEN / Draft at the recorded heads. PR #31's
independent review accepted the scope-stack boundary correction at
`3cadb10`; it did not grant merge authorization. The earlier #21/#22 GitHub
timeline commit counts are 11 and 53 because they include commits that are
already in the advanced stacked base; Git's `base..head` counts above are the
actual remaining unique commits.

### Minimal integration path

1. Fetch the latest `main` (`9ace711`) and all PR heads.
2. Verify `main -> #26 -> #29 -> #20 -> #21 -> #22 -> #31` by
   `git merge-base --is-ancestor`.
3. Create `integration/nas-codec-candidate-20261225` from `main`.
4. Merge only the accepted descendant `#31` head with `--no-ff`.
5. Do not cherry-pick or merge #26/#28 separately; their relevant work is
   already in the descendant chain or is the superseded parallel line.
6. Add integration documentation; leave all original PRs and `main` unchanged.

The merge had no conflicts (`Merge made by the 'ort' strategy`). The integration
merge tree equals `3cadb10`; no duplicate implementation was introduced.

## 3. Integrated capabilities and their source PRs

| Capability | Source PRs | Candidate evidence |
|---|---|---|
| Public API is Load / Decode / Encode only; no public Parse/Validate/Parsed | #26, #29, #31 | `Load(descriptorSet []byte)`, `Schema.Decode`, `Schema.Encode`; removed `parsed.go` and Parse/Validate APIs; no `LoadOptions`/digest API restored |
| Generic Placement plans and segments, anchors, shared-octet validation, sequential/named-length execution, QoS wire vectors | #28 (standalone predecessor), #29 | `placement_plan.go`, `placement_segment.go`, `placement_*_test.go`, `placement_sequential_layout_test.go`; 10 formal rules / 24 segments are inventoried as 3 segment-codec + 21 Element-Layout + 0 fail-closed |
| Loader simplification and removal of runtime descriptor SHA-256 / caller version negotiation | #20 | `Load(descriptorSet []byte)`; no `LoadOptions`, `DescriptorSHA256`, `ErrDescriptorDigestMismatch`; native Registry v8 gate remains |
| NAS-specific boundary without a new generic framework or public wire package | #21 | `nas_coordinates.go` holds TS 24.007 mapping; `wire.go` holds package-private coordinate-independent primitives; NewNAS remains a source-only v6 fixture and is rejected by Load |
| R4 external replay tooling, deduplicated denominators, unknown/repeated IE handling, semantic round-trip attribution, fixed oneof boundary | #22 | `tools/r4/`, `tools/phase2f2/driver`, `phase2d7_packet_filter_test.go`, R4 README and regression tests |
| Lexical condition-scope resolution and fail-closed Scope Stack membership | #31 | `condition.go` resolver, `condition_scope_resolution_test.go`, `registration_scope_test.go`, `phase2d1_test.go`; Decode and Encode share the same evaluator |

## 4. Conflict resolution and cleanup

- **No merge conflict.** `--no-ff` merge of `3cadb10` into the `main`-based
  integration branch completed with the `ort` strategy and produced the same
  tree as `3cadb10`.
- **No duplicate implementation imported.** #29 already carries the R1-compatible
  Placement code and supersedes the parallel #28 line. #26 is an ancestor of
  #29 and is not merged a second time.
- **Replaced implementations are not reintroduced.** R2 removed the public
  descriptor digest / LoadOptions surface; R3 moved NAS coordinates out of
  `wire.go`; R1 removed Parse/Validate and `parsed.go`; #31 replaced the old
  pooled-scope lookup. None of those removed APIs or old resolver paths exist in
  the candidate tree.
- **No Codec workaround for Schema items.** The candidate keeps the descriptor-
  declared rules and lengths. Schema recommendations are in
  [the Schema legacy adjudication](schema-legacy-adjudication-20261225.md).
- **Restored corpus committed; contexts remain external.** The original
  `samples.csv` is committed by `0a3e28b` with provenance, license and
  integrity records; `contexts.csv` is not committed and remains missing. See
  section 7 and Issue #39.

## 5. Local engineering acceptance

Environment: Windows Go `1.26.2` for the ordinary suite; WSL Linux Go `1.27.2`
with GCC `16.2.1` and CGO for the race suite. All formal descriptor environment
variables were set to the three extracted snapshots:

- `NAS_CODEC_FULL_DESCRIPTOR` and `CA_NAS_DESCRIPTOR`: historical `f71a099`
- `NAS_MAIN_BASE_DESCRIPTOR`: `73b5a7c`
- `NAS_PLACEMENT_DESCRIPTOR`: PR #52 head `be93b0e`

The NewNAS generated fixture was produced locally with the pinned protoc
`37.0` and is ignored/generated, not committed.

| Gate | Result |
|---|---|
| `gofmt -l .` | **PASS** — no unformatted files |
| `go build ./...` | **PASS** |
| `go vet ./...` | **PASS** |
| `go test -count=1 -v ./...` with all formal descriptors | **PASS** — 224 PASS, 0 SKIP, 0 FAIL |
| Required formal-descriptor pattern from `.github/workflows/go.yml` | **71/71 PASS**, 0 missing, 0 skip |
| `go test -count=1 -race ./...` (WSL/CGO) | **PASS** |
| R1 `^TestPlacement` | **17/17 PASS**, 0 skip |
| R2 API / Loader / NewNAS selection | **21/21 PASS**, 0 skip |
| R3 generic boundary selection | **21/21 PASS**, 0 skip |
| PR #31 Scope Resolver selection | **14/14 PASS**, 0 skip |
| Public API inspection (`go doc -all`) | Load/Decode/Encode present; `LoadOptions`, `DescriptorSHA256`, `ErrDescriptorDigestMismatch`, `Parse(`, `Validate(` absent; doc text explicitly says no Validator operations |

The Windows host has CGO disabled and no C compiler; the first local race
attempt therefore reported `-race requires cgo`. The race suite was run in WSL
with CGO enabled and a Linux C compiler, where it passed. The integration PR's
exact-head GitHub Actions run is the authoritative Linux CI result; its run
link and status are recorded in the PR body/comments and must be checked for
the final documentation head OID.

## 6. Exact-head CI evidence

The local checks above are on the integration merge tree. After pushing the
documentation commit, the Draft PR head is the exact head that triggers the Go
workflow. The PR body/comments record:

- final head OID and base OID;
- exact-head GitHub Actions run URL and job/step status;
- required formal test count (71) and no-skip evidence;
- race and tracked-files-clean status.

No claim of a green final-head CI is made in this committed file before that
run exists. The earlier exact-head CI runs for the original PRs are in the
inventory table in section 2.

## 7. R4 replay — samples-only executed, contexts-848 blocked

### Required inputs

| Input | Required identity |
|---|---|
| `samples.csv` | 408 raw rows = 391 candidate + 17 CHECK; 299 unique = 283 candidate unique + 16 CHECK unique; SHA-256 `4463ecfe22174d92178b828a645d101f1d467449f9713db0fdba5c03c867b8cb` |
| `contexts.csv` | 848 historical trials = 408 empty-context + 440 candidate-context; SHA-256 `0a4aad9eb51b921a16304d626593db8eaf368366d5e4a807a2fd8d2cbddc6f95` |
| historical descriptor | `f71a0991206a4e002bfc4fb02121ecb387aeb22d`, SHA-256 `9cd48e67cc3eeab6c0049aefefcec541a83a530bce424ea1174ead888c676ff5` |
| main-base descriptor | `73b5a7cba27c92217933cec87d414cf408812888`, SHA-256 `858133e3424b15f7c960ac5d61537eb7a8ef481bc780382d722b6cc6ed532cca` |
| PR #52 head descriptor | `be93b0e826e3b5a890b65d1e3ef0a8af444ba605`, SHA-256 `358028e28380f468d3fe24177c68c0d530d4cdd4cb87b4eeab190ac988c52e84` |

The three descriptors were extracted from Git and their SHA-256 values match.
The original `samples.csv` was restored by commit `0a3e28b` and its 408 rows,
125674 bytes and SHA-256 above were verified, including all per-row
`plain_hex` hashes. Source pins, license texts and the integrity test are in
`testdata/corpus/` and commit `2a12534`. `contexts.csv` is **not present** in the
recovered archive; it remains missing and no generated or filtered context
file is substituted.

### Actual samples-only replay at integration head `7b0219e`

The candidate driver was built from `7b0219e3d508d9c159dcc0fae218e49d37c3df69`
and `tools/r4/replay.py` was run without `--contexts` for all three descriptors.
The same three runs were also executed from accepted PR #31 head `3cadb10` with
the identical samples and descriptors. Cells are `MATCH / DECODE / ENCODE / DIFF`:

| Descriptor snapshot | raw-408 | unique-299 | candidate unique-283 | CHECK raw-17 | accepted-vs-integration differing rows |
|---|---:|---:|---:|---:|---:|
| historical `f71a099` | 358 / 47 / 0 / 3 | 253 / 43 / 0 / 3 | 253 / 27 / 0 / 3 | 0 / 17 / 0 / 0 | 0 of 408 / 299 / 283 |
| main-base `73b5a7c` | 339 / 47 / 19 / 3 | 240 / 43 / 13 / 3 | 240 / 27 / 13 / 3 | 0 / 17 / 0 / 0 | 0 of 408 / 299 / 283 |
| PR #52 head `be93b0e` | 345 / 41 / 19 / 3 | 244 / 39 / 13 / 3 | 244 / 23 / 13 / 3 | 0 / 17 / 0 / 0 | 0 of 408 / 299 / 283 |

The comparison covered 990 rows per descriptor (2970 total) and found zero
differing rows. CHECK unique-16 is `0 / 16 / 0 / 0` in every run. The three
`DIFF` rows per descriptor are `BYTE_DIFFERENT_SEMANTIC_EQUAL`; they are not
counted as byte-equal. Full integration JSONL (gzip), row-level comparison
CSV, summaries and driver/descriptor hashes are in
`testdata/r4/samples-only-20261225/`. The integration and accepted
`go build -trimpath` drivers have the same SHA-256
`5ffed4d482f62ae96397ee38456d3975100678ca601783262691a1c34ecf2cbe`.
Exact-head CI: [Go run 51801144381](https://github.com/odango-chan/nas-codec/actions/runs/51801144381) — SUCCESS.

### Accepted PR #31 published context baseline (not rerun here)

The following 848-context counts were published for accepted head `3cadb10`
and are retained as historical baseline only, not as candidate replay evidence:

| Snapshot | Raw 408 | Unique 299 | Candidate raw 391 | Candidate unique 283 | CHECK 17 | Context 848 |
|---|---:|---:|---:|---:|---:|---:|
| historical `f71a099` | 358 / 47 / 0 / 3 | 253 / 43 / 0 / 3 | 358 / 30 / 0 / 3 | 253 / 27 / 0 / 3 | 0 / 17 / 0 / 0 | 778 / 67 / 0 / 3 |
| main-base `73b5a7c` | 339 / 47 / 19 / 3 | 240 / 43 / 13 / 3 | 339 / 30 / 19 / 3 | 240 / 27 / 13 / 3 | 0 / 17 / 0 / 0 | 759 / 67 / 19 / 3 |
| PR #52 head `be93b0e` | 345 / 41 / 19 / 3 | 244 / 39 / 13 / 3 | 345 / 24 / 19 / 3 | 244 / 23 / 13 / 3 | 0 / 17 / 0 / 0 | 771 / 55 / 19 / 3 |

The earlier accepted-head per-row comparison covered
`3 × (408 + 299 + 283 + 848) = 5514` entries. The `0047d79 -> 3cadb10` boundary
follow-up had 0 changed entries; the original `fa97ce5 -> 0047d79`
remediation changed row 132's first diagnostic from the old scope ambiguity to
the later T3512 condition failure. Row 132 and its empty-context trial row 328
remain `DECODE / CONDITION_VIOLATION / R-REGREQ-REQUESTED-T3512-VALUE`.

### Candidate replay status: samples-only PASS, full R4 BLOCKED

The candidate exact-head samples-only replay is actual observed evidence:
zero row differences against accepted head for raw-408, unique-299 and
candidate-unique-283 on all three descriptors. The required contexts-848
replay has **not** been executed because `contexts.csv` is missing. Therefore:

- the 848-context trial counts are `NOT_RUN` for this candidate, and no
  candidate contexts-848 PASS is claimed;
- the historical baseline table above is not presented as a candidate rerun;
- no sample was deleted, fabricated, substituted with the recovered subset, or
  moved to a different denominator;
- the full R4 acceptance remains blocked until `contexts.csv` is supplied.

To close it, provide the locked `contexts.csv`, build the candidate
`tools/phase2f2/driver`, and run `tools/r4/replay.py --contexts` for each of
the three descriptors. Then compare every row of contexts-848 to the accepted
baseline. No Codec special case or Schema workaround should be added.

## 8. Schema legacy adjudication

Detailed current definitions, normative citations, proposed before/after
semantics, affected samples and owner decisions are in
[Schema legacy adjudication](schema-legacy-adjudication-20261225.md).

Summary:

- `R-QFD-EPS-BEARER-IDENTITY-MO`: the `biconditional` requires EPS bearer
  identity in network-to-UE messages, while TS 24.501 only forbids it in
  mobile-originated 5GSM messages. Recommended Schema correction:
  `biconditional -> necessary-only`, keeping the expression and binding.
- `R-CPSERVICEREQ-PDU-SESSION-ID`: the standard states a one-way inclusion
  requirement; the current `biconditional` may overconstrain. Owner should
  confirm `sufficient-only` (or provide an "only when" basis).
- `RelayKeyRequestParameters`: the message table says `LV`/22–65537 while the
  dedicated clause says type 6 with a two-octet length and an IEI. The
  descriptor follows the table; this is a spec/owner conflict, not a Codec
  workaround opportunity.
- `Suggested interface identifier`: the per-message table gives total length
  11 (value 9), while the referenced generic PDU address IE permits total
  7–31 (value 5–29). Owner must confirm the occurrence-specific bound; the
  candidate does not relax it.
- T3512: TS 24.501 V19.6.2, V19.7.0 and V19.8.0 have identical relevant
  wording and table rows for the checked clauses. No rule change is recommended;
  row 132 is a synthetically constructed optional-IE vector that violates the
  necessary-only condition. Source classification remains an Owner decision.

No `ca-schemas` PR #52 changes were made by this integration task.

## 9. Formal verification mapping

Existing proof PRs #30, #32–#37, #51, #52, #53, #54, #55, #56, #57, #58, #59, #60, #61, #62, #63, #64, #65, #66, #67, #68, #69, #70, #71, #72, #73, #74, #75, #76, #77, #78, #79, #80, #81, #82, #83, #84, #85, #86, #87, #88, #89, #90, #91, #92, #93, #94, #95, #96, #97, #98, #99, #100, #101, #102, #103, #104, #105, #106, #107, #108, #110, #111, #112, #113, #114, #115, #116, #117, #118, #119, #120, #121, #123, #125, #126, #128, #129, #130, #131, #132, #134, #135, #137, #139, #140, #141, #142, #143, #144, #146, #147, #149 and #150 are a separate Lean 4 experiment
on a proof branch chain. They are not merged into the candidate and no second
proof system was created. The mapping from their proved properties,
assumptions, coverage and open obligations to this candidate is in
[Formal verification coverage matrix](formal-verification-coverage-20261225.md). The Owner-direction proof design and 327-row theorem inventory are in [formal-semantics-design-20261226.md](formal-semantics-design-20261226.md) and [formal-theorem-inventory-20261226.csv](formal-theorem-inventory-20261226.csv).

Key boundary: the Lean CI has kernel-checked abstract fixed-width bit-field,
ByteArray, loop-model, representation and byte-list write/read loop-composition
lemmas (Phase 2-E PR #51), abstract length-prefix decoding and
following/inclusive boundary arithmetic (Phase 3-A PR #52), and Go width
restriction plus constant/named-field length measures (Phase 3-B PR #53). It
has also modelled LENGTH_WIDTH default/case/conflict selection (Phase 3-C PR
#54), condition-presence/unknown truth tables (Phase 4-A PR #55), and lexical
scope resolution/ambiguity (Phase 5-A PR #56). It has
also modelled EPD/message-type dispatch lookup and duplicate/unknown rejection
(Phase 6-A PR #57), and a generic micro-message `Decode(Encode(x)) = x` round
trip (Phase 7-A PR #58), its canonical reverse (Phase 7-B PR #59), and checked
UInt64 overflow/bounded-slice rejection (Phase 8-A PR #60). It has
also modelled EPD-group selector-offset agreement (Phase 6-B PR #61). It has
also modelled bounded wire-selector extraction and dispatch consistency
(Phase 6-C PR #62), and invalid simple-message rejection boundaries
(Phase 8-B PR #63). It has also proved contiguous-layout validator soundness
(Phase 3-D PR #64), and modelled dynamic instance-stack resolution
(Phase 5-B PR #65), fail-closed error propagation (Phase 8-C PR #66), and
registry well-formedness ⇒ unambiguous dispatch (Phase 6-D PR #67), and
conditional branch selection/unknown-guard handling (Phase 4-B PR #68), and
length-derived element-count arithmetic (Phase 3-E PR #69), and sequential
placement composition (Phase 3-F PR #70), and a two-field fixed-width message
round trip (Phase 7-C PR #71), and abstract presence-readiness classification
(Phase 4-C PR #72), and a sound/complete executable registry checker
(Phase 6-E PR #73), and root-to-node instance-tree active paths
(Phase 5-C PR #74), and a fuel-bounded traversal resource model
(Phase 8-D PR #75), and exact length/count remainder equivalence
(Phase 3-G PR #76), and an arbitrary-length one-octet field-list round trip
(Phase 7-D PR #77), and an executable registry constructor accept/reject
contract (Phase 6-F PR #78), and an optional one-octet field presence round
trip (Phase 7-E PR #79), and rule-list readiness aggregation
(Phase 4-D PR #80), and a success-implies-all-steps-succeed traversal property
(Phase 8-E PR #81), and end-to-end registry/dispatch/wire consistency
(Phase 6-G PR #82), and an arbitrary-width field-list Nat packing round trip
(Phase 7-F PR #83), and a byte-aligned variable-width field-list byte-level
round trip (Phase 7-G PR #84), and failure propagation for a failing element
step (Phase 8-F PR #85), and an exact characterization of bounded traversal
failure (Phase 8-G PR #86), and an exact characterization of bounded traversal
success (Phase 8-H PR #87), and a byte-aligned field-list encoded-length
property (Phase 7-I PR #88), and a constructor-composed dispatch consistency
corollary (Phase 6-H PR #89), and a tree-path resolution head/member
composition (Phase 5-D PR #90), and pointwise traversal/result correspondence
(Phase 8-I PR #91), correspondence length preservation (Phase 8-J PR #92), and
an exact LENGTH_WIDTH failure characterization (Phase 3-H PR #93), and an exact
LENGTH_WIDTH success characterization (Phase 3-I PR #94), and an exact
ready rule-list characterization (Phase 4-E PR #95), and exact notReady/unknown
rule-list characterizations (Phase 4-F PR #96), and a tree-path resolution
type/member agreement composition (Phase 5-E PR #97), and a head-mismatch
tree-path resolution fallback (Phase 5-F PR #98), and immediate root resolution
on a matching tree head (Phase 5-G PR #99), and a root/tail resolution case
split (Phase 5-H PR #100), and a ready rule-list absence characterization
(Phase 4-G PR #101), placement shift algebra identities (Phase 3-J PR #102), and
placement shift structural identities (Phase 3-K PR #103), and a shifted-field
membership characterization (Phase 3-L PR #104), and a fields-within bound
preservation property (Phase 3-M PR #105), and instance-resolution soundness
(Phase 5-I PR #106), an instance-resolution existence property (Phase 5-J
PR #107), and a resolution success iff matching member exists characterization
(Phase 5-K PR #108), a resolution failure iff no matching member exists
characterization (Phase 5-L PR #110), a found-dispatch unique-selector
characterization (Phase 6-I PR #111), and necessary-only/sufficient-only
presence-readiness characterizations (Phase 4-H PR #112), and a shifted
fields-within iff characterization (Phase 3-N PR #113), and a zero encoded
length characterization for byte-aligned field lists (Phase 7-J PR #114), and
a shift-preservation-of-pairwise-disjointness characterization (Phase 3-O PR #115),
and relation-specific notReady characterizations (Phase 4-I PR #116), and a
length-prefix read-failure characterization (Phase 3-P PR #117), and a
length-prefix read-success characterization (Phase 3-Q PR #118), and bounded-slice
success/failure characterizations (Phase 8-K PR #119), and a checked-UInt64
addition failure characterization (Phase 8-L PR #120), and a checked-UInt64
addition success characterization (Phase 8-M PR #121), and the first
real-description CiotSmallDataContainer instance (PR #123), and its decoder-legality /
octet-range validity strengthening (PR #125), and exact decoder acceptance/failure
characterization (PR #126), and the Lean Ciot descriptor snapshot / field-level
projections (PR #128), and the Lean Ciot layout/condition/length rule snapshots (PR #129), and Ciot first-octet model range facts (PR #130), and the Ciot occurrence metadata snapshot
(PR #131), and the Ciot model/snapshot summary bundles (PR #132), and a first independent generic sequential core with round-trip theorems (PR #134), and PR #135 extends that generic core with two-octet length-prefixed fields, PR #137 adds a minimum-length-bounded one-octet field, PR #139 adds a generic whole-tag-octet variant over core bodies, PR #140 connects its WF tag-distinctness to branch lookup, PR #141 connects the generic core length prefixes to existing F02 primitives, PR #142 characterizes successful variant decode, PR #143 characterizes variant decode failure, PR #144 adds a minimum-length bound for two-octet core fields, PR #146 connects the min-bound prefixes to F02 primitives, PR #147 connects core decode steps to readLengthAt, PR #149 extends this to min-bound decode steps, and PR #150 adds sequential core append composition.
It has
not proved the Go source refinement, runtime LENGTH_WIDTH field lookup, actual
Runtime length derivation/counts, runtime named-field lookup, actual Descriptor
condition/branch evaluation, actual ProtoBuf graph construction, real reference evaluator,
full descriptor-to-execution-path coverage, Decode/Encode evaluator equivalence,
descriptor-derived selector offsets, complete Runtime error propagation,
whole-Codec termination/resource bounds, sequential Element Layout execution, all 24
Placement segments, or whole-Codec
termination/completeness. Passing tests are not formal proof.

## 10. Known defects, unresolved items and delivery blockers

### Codec candidate

- No new Codec defect was confirmed during integration.
- R1–R3, PR #31 Scope Resolver and the local full/race/formal-descriptor gates
  are green on the candidate merge tree.
- The original PRs remain OPEN / Draft; no Ready, merge, tag or release action
  was taken.

### Final delivery blockers / owner decisions

1. **External R4 contexts (blocker).** `samples.csv` is restored and the
   samples-only exact-head replay (raw-408 / unique-299 / candidate unique-283)
   was executed with zero row differences against `3cadb10`. `contexts.csv`
   with its locked hash is still missing, so contexts-848 and the full R4
   acceptance remain blocked until it is supplied.
2. **Schema Owner / 3GPP decisions.** QFD relation correction; CPSR one-way
   reading; RelayKey table-vs-clause authority; Suggested IID occurrence length;
   T3512 source classification. These do not block integrating the confirmed
   generic Codec implementation, but remain final-delivery open items.
3. **Formal-proof obligations.** Source-level Go refinement, variable-length
   and conditional execution, all Placement paths, and completeness/termination
   of the whole Codec remain unproved. This is a verification gap, not evidence
   that the tested implementation is incorrect.

## 11. Recommended disposition of the original PRs

- **#29** is the integration carrier for R1 + Placement. After independent
  review and Owner authorization of this unified candidate, the integration PR
  should be merged to `main`; then #29 can be closed as superseded/merged
  indirectly rather than merged a second time.
- **#20, #21, #22, #31** are descendants of #29 and are already in the
  candidate ancestry. Close them after the unified PR is accepted/merged, with
  the exact-head review/CI record preserved; do not merge each stacked PR
  independently.
- **#26** is an ancestor of #29 and is superseded by it. Close as superseded
  after the unified candidate is accepted; do not merge separately.
- **#28** is the parallel standalone Placement line, not an ancestor of #29.
  Close as superseded by #29 for this candidate; do not merge both.
- **#30, #32–#37, #51** remain separate Draft proof experiments. Keep them out of
  the runtime candidate; continue or close them according to the formal
  verification workstream.
- **ca-schemas #52** remains an independent Draft Schema PR. Do not merge or
  alter it as part of this Codec integration; Owner adjudication is required
  for the legacy items above.

No original PR, branch, tag, release or `main` ref was modified by this
integration task.
