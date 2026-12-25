# Phase 2-F.2 historical explicit-presence replay

> Historical experiment note: this replay predates the 2026-12-23 Owner decision that removes the public Parse/Validate API. The driver now reports only Decode/Encode behavior; no standalone semantic-validation result is produced.

This tool runs the external Phase 2-E corpus against two code revisions and two
separately supplied descriptors:

| Group | Code | Descriptor |
| --- | --- | --- |
| A | baseline (`d1a7528...`) | old descriptor (ca-schemas source commit below) |
| B | baseline (`d1a7528...`) | new descriptor (ca-schemas source commit below) |
| C | Phase 2-F.2 head | new descriptor (ca-schemas source commit below) |

The optional `--include-new-code-old-descriptor` adds group D. The baseline-only
driver uses the historical `LoadOptions` call shape needed by the old code; the
current driver calls `Load(descriptorSet)`. The replay script continues to verify
the corpus files and does not impose a descriptor digest pin.
Neither the corpus nor the descriptor is vendored in this repository.

## Inputs

- `samples.csv` (408 rows, SHA-256
  `4463ecfe22174d92178b828a645d101f1d467449f9713db0fdba5c03c867b8cb`)
- `contexts.csv` (848 rows, SHA-256
  `0a4aad9eb51b921a16304d626593db8eaf368366d5e4a807a2fd8d2cbddc6f95`)
- old descriptor from `odango-chan/ca-schemas@707d8132b5e28478589402410ceaae26f230e263`
- new descriptor from `odango-chan/ca-schemas@8b181d751ab0fc2b75648af4cc202e8abe574849`

## Run

```sh
python tools/phase2f2/replay.py \
  --samples /path/to/samples.csv \
  --contexts /path/to/contexts.csv \
  --old-descriptor /path/to/old/nas_schema.descriptor.pb \
  --new-descriptor /path/to/new/nas_schema.descriptor.pb \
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
