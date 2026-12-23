# Phase 2-F.1 parse/validate regression replay

This tool compares the strict Decode/Encode behavior of the Phase 2-F.1 base
commit with the new Parse/Validate split and records the new API's parse and
validation outcome for every external corpus row. It uses the same external
Phase 2-E corpus and the pinned ca-schemas descriptor. Neither the corpus nor
the descriptor is vendored here.

## Inputs

Place the Phase 2-E corpus outside the repository:

- `samples.csv` (408 rows, SHA-256 `4463ecfe22174d92178b828a645d101f1d467449f9713db0fdba5c03c867b8cb`)
- `contexts.csv` (848 rows)
- `nas_schema.descriptor.pb` from `odango-chan/ca-schemas@707d8132b5e28478589402410ceaae26f230e263`,
  path `packages/ca/protocol/nas/v1/evidence/nas_schema.descriptor.pb`,
  SHA-256 `0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6`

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
`GOWORK=off`.

## Outputs

- `baseline.jsonl` / `new.jsonl`: one result per historical row, including the
  strict Decode/Encode status, the first error code and diagnostic fields, and
  the encoded octets when Encode succeeded.
- `comparison.csv`: baseline versus new per row, including Parse success and
  the first Validate error code.
- `summary.json`: raw and deduplicated empty-context counts for strict
  Decode/Encode, `PARSE_OK`, and the four validation outcomes. It also records
  the count of strict field mismatches and Parse+Validate versus Decode
  equivalence failures.

The script exits non-zero when any strict Decode/Encode field differs or when
Parse followed by Validate does not reproduce Decode exactly. Parse success is
not counted as protocol validation success: the validation counts are reported
separately, and missing context is a distinct outcome from a condition or
required-presence violation.
