# NAS Codec unified integration candidate — 2026-12-25

Status: **OPEN / Draft integration candidate**. This report is the engineering
close-out for the unified candidate. It is not merge authorization, a release,
or a claim that the external R4 replay was re-executed on the candidate.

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
| Final documentation head | The Draft PR head OID (the only commits after the merge add repository documentation) |
| ca-schemas historical snapshot | `f71a0991206a4e002bfc4fb02121ecb387aeb22d` |
| ca-schemas main-base snapshot | `73b5a7cba27c92217933cec87d414cf408812888` |
| ca-schemas PR #52 head snapshot | `be93b0e826e3b5a890b65d1e3ef0a8af444ba605` |

`main` was not modified. The original PR branches were not rewritten. The
integration branch is independent and remains a Draft PR target for `main`.

The candidate runtime code is byte-for-byte the accepted PR #31 head. The
post-merge commits in this candidate add documentation only. Consequently the
source-level R4 comparison is a code-identity argument, not a newly observed
replay result; see section 7 for the separate evidence blocker.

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
- **No corpus bytes committed.** The external R4 corpus remains external; the
  only R4 addition is tooling/documentation. See section 7.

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

## 7. R4 complete external corpus replay

### Required inputs

| Input | Required identity |
|---|---|
| `samples.csv` | 408 raw rows = 391 candidate + 17 CHECK; 299 unique = 283 candidate unique + 16 CHECK unique; SHA-256 `4463ecfe22174d92178b828a645d101f1d467449f9713db0fdba5c03c867b8cb` |
| `contexts.csv` | 848 historical trials = 408 empty-context + 440 candidate-context; SHA-256 `0a4aad9eb51b921a16304d626593db8eaf368366d5e4a807a2fd8d2cbddc6f95` |
| historical descriptor | `f71a0991206a4e002bfc4fb02121ecb387aeb22d`, SHA-256 `9cd48e67cc3eeab6c0049aefefcec541a83a530bce424ea1174ead888c676ff5` |
| main-base descriptor | `73b5a7cba27c92217933cec87d414cf408812888`, SHA-256 `858133e3424b15f7c960ac5d61537eb7a8ef481bc780382d722b6cc6ed532cca` |
| PR #52 head descriptor | `be93b0e826e3b5a890b65d1e3ef0a8af444ba605`, SHA-256 `358028e28380f468d3fe24177c68c0d530d4cdd4cb87b4eeab190ac988c52e84` |

The three descriptors were extracted from Git and their SHA-256 values match.
The `samples.csv` and `contexts.csv` inputs are **not present** in the execution
environment. Searches of the workspace, user profile, temporary storage, WSL
filesystem and Git objects found no corpus CSV or archive; the PR/issue
discussions contain no attachment URL, and the published Actions artifacts
contain the replay driver/descriptors/script, not the external corpus. The
recovered-subset branch is not a substitute for the locked 408/848 dataset.

### Accepted PR #31 head baseline (published, not rerun here)

The following are the published results of the accepted head
`3cadb1057beb3359c482086eae0d3fa986ab2e21` in PR #22's independent replay.
They are included to preserve the baseline and are not presented as a new
candidate replay. Cells are `MATCH / DECODE / ENCODE / DIFF`.

| Snapshot | Raw 408 | Unique 299 | Candidate raw 391 | Candidate unique 283 | CHECK 17 | Context 848 |
|---|---:|---:|---:|---:|---:|---:|
| historical `f71a099` | 358 / 47 / 0 / 3 | 253 / 43 / 0 / 3 | 358 / 30 / 0 / 3 | 253 / 27 / 0 / 3 | 0 / 17 / 0 / 0 | 778 / 67 / 0 / 3 |
| main-base `73b5a7c` | 339 / 47 / 19 / 3 | 240 / 43 / 13 / 3 | 339 / 30 / 19 / 3 | 240 / 27 / 13 / 3 | 0 / 17 / 0 / 0 | 759 / 67 / 19 / 3 |
| PR #52 head `be93b0e` | 345 / 41 / 19 / 3 | 244 / 39 / 13 / 3 | 345 / 24 / 19 / 3 | 244 / 23 / 13 / 3 | 0 / 17 / 0 / 0 | 771 / 55 / 19 / 3 |

CHECK unique is 16 in every snapshot: 0 / 16 / 0 / 0. The PR #52-head context
split is 408 empty-context = 345 / 41 / 19 / 3 and 440 candidate-context =
426 / 14 / 0 / 0. These denominators are never mixed.

The accepted-head per-row comparison covered
`3 × (408 + 299 + 283 + 848) = 5514` entries. The earlier `0047d79 -> 3cadb10`
boundary follow-up had 0 changed entries and no new ambiguity; the original
`fa97ce5 -> 0047d79` remediation changed the first diagnostic for the same
row-132 input from the old scope ambiguity to the later T3512 condition
failure. Row 132 (and its empty-context trial row 328) remain `DECODE /
CONDITION_VIOLATION / R-REGREQ-REQUESTED-T3512-VALUE`; they are not counted as
success. The 3 byte-different rows are semantic-equal canonical-order results.

### Candidate replay status: BLOCKED (external evidence)

The integration candidate has not re-executed the required 408/299/283/848
replay because the two locked external inputs are absent. Therefore:

- no candidate `MATCH`/`DECODE`/`ENCODE`/`DIFF` counts are claimed here;
- no "zero new failures" observation is claimed; the only candidate guarantee
  is that its runtime code tree is identical to the accepted `3cadb10` tree;
- no sample was deleted, fabricated, substituted with the recovered subset, or
  moved to a different denominator;
- the full R4 exact-head replay remains a final delivery blocker until the
  external `samples.csv` and `contexts.csv` are supplied.

To close it, provide the two external files with the hashes above, build the
candidate's `tools/phase2f2/driver`, and run `tools/r4/replay.py` separately for
each of the three descriptors with `--contexts`. Then compare every row of
raw-408, unique-299, candidate-unique-283 and contexts-848 to the accepted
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

Existing proof PRs #30, #32–#37 are a separate Lean 4 experiment on a proof
branch chain. They are not merged into the candidate and no second proof
system was created. The mapping from their proved properties, assumptions,
coverage and open obligations to this candidate is in
[Formal verification coverage matrix](formal-verification-coverage-20261225.md).

Key boundary: the Lean CI has kernel-checked abstract fixed-width bit-field,
ByteArray, loop-model and representation lemmas, but it has not proved the Go
source refinement, variable-length fields, conditional presence, sequential
Element Layout execution, all 24 Placement segments, or whole-Codec
termination/completeness. Passing tests are not formal proof.

## 10. Known defects, unresolved items and delivery blockers

### Codec candidate

- No new Codec defect was confirmed during integration.
- R1–R3, PR #31 Scope Resolver and the local full/race/formal-descriptor gates
  are green on the candidate merge tree.
- The original PRs remain OPEN / Draft; no Ready, merge, tag or release action
  was taken.

### Final delivery blockers / owner decisions

1. **External R4 evidence (blocker).** `samples.csv` and `contexts.csv` with
   the locked hashes are missing from this environment. The exact-head
   candidate replay and row-by-row comparison to `3cadb10` cannot be executed
   or honestly reported until they are supplied.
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
- **#30, #32–#37** remain separate Draft proof experiments. Keep them out of
  the runtime candidate; continue or close them according to the formal
  verification workstream.
- **ca-schemas #52** remains an independent Draft Schema PR. Do not merge or
  alter it as part of this Codec integration; Owner adjudication is required
  for the legacy items above.

No original PR, branch, tag, release or `main` ref was modified by this
integration task.
