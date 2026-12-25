# Phase 2-F.1 historical Decode/Encode regression replay

> Historical experiment note: Phase 2-F.1 originally introduced a public Parse/Validate split. The Owner decision of 2026-12-23 supersedes that API. The current library exposes Load / Decode / Encode only; this replay tool has been updated to compare only the strict Decode/Encode behavior. It no longer reports Parse or Validate outcomes.

This tool compares the Phase 2-F.1 base commit with the current implementation
using the same external Phase 2-E corpus and ca-schemas descriptor.
Neither the corpus nor the descriptor is vendored here.

## Inputs

Place the Phase 2-E corpus outside the repository:

- `samples.csv` (408 rows, SHA-256 `4463ecfe22174d92178b828a645d101f1d467449f9713db0fdba5c03c867b8cb`)
- `contexts.csv` (848 rows)
- `nas_schema.descriptor.pb` from `odango-chan/ca-schemas@707d8132b5e28478589402410ceaae26f230e263`,
  path `packages/ca/protocol/nas/v1/evidence/nas_schema.descriptor.pb`

## Run

```sh
python tools/phase2f1/replay.py \
  --samples /path/to/samples.csv \
  --contexts /path/to/contexts.csv \
  --descriptor /path/to/nas_schema.descriptor.pb \
  --baseline-repo /path/to/nas-codec \
  --baseline-ref 850655f74e7f0edb3954b1d563154743d258d57c \
  --new-repo /path/to/nas-codec \
  --new-ref HEAD \
  --out phase2f1-results
```

`--baseline-ref` is the Phase 2-F.1 base commit and is checked out with
`git archive`; `--new-ref` defaults to `HEAD`. Both revisions are executed with
`GOWORK=off`. The baseline-only driver uses the historical `LoadOptions` call
shape required by that old commit; the current driver calls `Load(descriptorSet)`.

## Outputs

- `baseline.jsonl` / `new.jsonl`: one Decode/Encode result per historical row,
  including the first error code and diagnostic fields, and encoded octets when
  Encode succeeds.
- `comparison.csv`: baseline versus current Decode/Encode outcome per row.
- `summary.json`: raw and deduplicated empty-context counts by strict outcome,
  plus the count of field-level mismatches.

The script exits non-zero when any strict Decode/Encode result differs. The
historical Parse/Validate metrics in the original Phase 2-F.1 report are not
current API acceptance metrics.
