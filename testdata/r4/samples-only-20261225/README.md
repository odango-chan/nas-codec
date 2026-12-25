# R4 samples-only replay evidence — 2026-12-25

**Status: PARTIAL / NO CONTEXTS.** This directory preserves the actual
samples-only replay for the unified integration candidate and its row-by-row
comparison with the accepted PR #31 head. It is **not** the complete R4
acceptance: the external `contexts.csv` with 848 rows is still missing, so the
context trials are `NOT_RUN`.

## Runtime and input identities

| Item | Value |
|---|---|
| Integration candidate | `0a3e28b3d92108b2feec33965a09a80a724392b8` (`integration/nas-codec-candidate-20261225`) |
| Accepted comparison head | `3cadb1057beb3359c482086eae0d3fa986ab2e21` (PR #31) |
| Driver build | `go build -trimpath` from `./tools/phase2f2/driver` |
| Integration driver SHA-256 | `5ffed4d482f62ae96397ee38456d3975100678ca601783262691a1c34ecf2cbe` |
| Accepted driver SHA-256 | `5ffed4d482f62ae96397ee38456d3975100678ca601783262691a1c34ecf2cbe` |
| Samples | `testdata/corpus/samples.csv`, 125674 bytes, SHA-256 `4463ecfe22174d92178b828a645d101f1d467449f9713db0fdba5c03c867b8cb` |
| Environment | Windows; Go `go1.26.1 windows/amd64`; Python `3.14.5` |

The integration and accepted driver binaries are byte-identical for this
build; the integration branch's post-acceptance changes were documentation and
the restored sample CSV. This is build/run evidence, not a substitute for the
missing context file.

## Descriptor snapshots

All three descriptor files were downloaded from the pinned ca-schemas commits
and verified before use:

| Role | ca-schemas commit | Descriptor SHA-256 |
|---|---|---|
| `historical` | `f71a0991206a4e002bfc4fb02121ecb387aeb22d` | `9cd48e67cc3eeab6c0049aefefcec541a83a530bce424ea1174ead888c676ff5` |
| `main-base` | `73b5a7cba27c92217933cec87d414cf408812888` | `858133e3424b15f7c960ac5d61537eb7a8ef481bc780382d722b6cc6ed532cca` |
| `candidate` | `be93b0e826e3b5a890b65d1e3ef0a8af444ba605` | `358028e28380f468d3fe24177c68c0d530d4cdd4cb87b4eeab190ac988c52e84` |

## Actual results (format: MATCH / DECODE / ENCODE / DIFF)

| Descriptor | raw-408 | unique-299 | candidate unique-283 | accepted-vs-integration differing rows |
|---|---:|---:|---:|---:|
| historical | 358 / 47 / 0 / 3 | 253 / 43 / 0 / 3 | 253 / 27 / 0 / 3 | 0 (all three denominators) |
| main-base | 339 / 47 / 19 / 3 | 240 / 43 / 13 / 3 | 240 / 27 / 13 / 3 | 0 (all three denominators) |
| candidate | 345 / 41 / 19 / 3 | 244 / 39 / 13 / 3 | 244 / 23 / 13 / 3 | 0 (all three denominators) |

- CHECK raw-17 and CHECK unique-16 are all `DECODE` in each run.
- The three `DIFF` rows in each descriptor are
  `BYTE_DIFFERENT_SEMANTIC_EQUAL`, not byte-equal.
- `accepted_vs_integration` compared 408 + 299 + 283 rows for each of the
  three descriptors; every row is identical and every
  `*_accepted_vs_integration_equal` column is `true`.
- The complete accepted-head outputs are not copied here; their hashes equal
  the integration hashes recorded in `summary.json`.
- **contexts-848 is `NOT_RUN`.** The required external `contexts.csv` has
  848 rows and SHA-256
  `0a4aad9eb51b921a16304d626593db8eaf368366d5e4a807a2fd8d2cbddc6f95`;
  it was not in the recovered archive. No generated, filtered, or inferred
  contexts were used. Do not cite this directory as a full R4 PASS.

## Files

- `summary.json` — machine-readable metadata, input hashes, per-denominator
  counts, JSONL hashes, and accepted-vs-integration row comparison.
- `raw-408-comparison.csv`, `unique-299-comparison.csv`,
  `candidate-unique-283-comparison.csv` — one row per input with identity and
  each descriptor's status, attribution, first error fields, round-trip flags,
  and accepted-vs-integration equality.
- `triage-unique-299.csv` — first-pass per-row classification of all 299
  unique samples; see the summary in
  [`docs/r4-samples-only-triage-20261225.md`](../../../docs/r4-samples-only-triage-20261225.md).
  The triage does not finally adjudicate Schema/Source Owner questions and
  does not alter any corpus byte.
- `integration/<descriptor>/<denominator>.jsonl.gz` — the full integration
  output rows, including `encode_hex` and error text, compressed losslessly.
- `integration/<descriptor>/summary.json` — the replay tool's original
  per-descriptor summary.

The JSONL field `row` is the original sample row number (1-based). CSV fields
are emitted by `tools/r4/replay.py`; an empty error code on a `DIFF` row is
expected because `DIFF` records byte difference, not a decode/encode error.

## Reproduction

From a checkout of the integration head, build the replay driver:

```sh
go build -trimpath -o replay ./tools/phase2f2/driver
```

Then, for each descriptor role:

```sh
python tools/r4/replay.py \
  --samples testdata/corpus/samples.csv \
  --descriptor /path/to/<role>.pb \
  --driver ./replay \
  --out /tmp/r4-<role>
```

The same three commands were also run from the accepted head
`3cadb10` with the same samples and descriptor files. The comparison was
performed by loading each JSONL row as a JSON object and comparing every
object in order; `summary.json` records the resulting zero differing rows and
the full-output SHA-256 values. No `--contexts` argument was passed because the
file is unavailable.
