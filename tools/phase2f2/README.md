# Phase 2-F.2 historical explicit-presence replay

> Historical experiment note: this replay predates the 2026-12-23 Owner decision that removes the public Parse/Validate API. The driver now reports only Decode/Encode behavior; no standalone semantic-validation result is produced.

This tool runs the external Phase 2-E corpus against two code revisions and two
separately supplied descriptors:

| Group | Code | Descriptor |
| --- | --- | --- |
| A | baseline (`d1a7528...`) | old `0dc3c79c...` |
| B | baseline (`d1a7528...`) | new `520273ad...` |
| C | Phase 2-F.2 head | new `520273ad...` |

The optional `--include-new-code-old-descriptor` adds group D. The driver checks
the descriptor SHA-256 through `LoadOptions.ExpectedSHA256`; `replay.py` also
checks both files before running, and refuses a mismatch. Neither the corpus nor
the descriptor is vendored in this repository.

## Inputs

- `samples.csv` (408 rows, SHA-256
  `4463ecfe22174d92178b828a645d101f1d467449f9713db0fdba5c03c867b8cb`)
- `contexts.csv` (848 rows, SHA-256
  `0a4aad9eb51b921a16304d626593db8eaf368366d5e4a807a2fd8d2cbddc6f95`)
- old descriptor from `odango-chan/ca-schemas@707d8132b5e28478589402410ceaae26f230e263`,
  SHA-256 `0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6`
- new descriptor from `odango-chan/ca-schemas@8b181d751ab0fc2b75648af4cc202e8abe574849`,
  SHA-256 `520273add0f33b7f72fa9397eb0d24687445ec4a3711878462935c1e8d29a5f6`

## Run

```sh
python tools/phase2f2/replay.py \
  --samples /path/to/samples.csv \
  --contexts /path/to/contexts.csv \
  --old-descriptor /path/to/old/nas_schema.descriptor.pb \
  --old-descriptor-sha256 0dc3c79c... \
  --new-descriptor /path/to/new/nas_schema.descriptor.pb \
  --new-descriptor-sha256 520273ad... \
  --baseline-repo /path/to/nas-codec \
  --baseline-ref d1a75289d78eda3afbeecae744debc7454189ba1 \
  --new-repo /path/to/nas-codec \
  --new-ref HEAD \
  --out phase2f2-results
```

## Outputs

- `a.jsonl`, `b.jsonl`, `c.jsonl` (and `d.jsonl` when requested): strict
  Decode/Encode status, first error code/field/rule/message type and encoded
  bytes when Encode succeeds.
- `comparison.csv`: per-row A/B/C values, including first error fields and rules.
- `summary.json`: raw, empty and deduplicated group counts plus A→B, B→C and
  A→C transition statistics (failure/success changes, error-code and rule
  changes, target-field MISSING_MANDATORY fixes and subsequent errors).
- A target fix is counted only when the old descriptor produced
  `MISSING_MANDATORY` on one of the nine migrated fields; a row that remains
  failing for another reason is reported separately.
