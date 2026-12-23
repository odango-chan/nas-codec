# Phase 2-E.1 / 2-E.2 context-dependency regression

This directory contains the reproducible Phase 2-E evidence tooling. It is
independent of the production Codec API and does not vendor the NAS corpus or
the ca-schemas descriptor.

## Why the corpus is external

`NAS_Phase2E_Replay.zip` mixes three sources:

- OxiRush (Apache-2.0)
- free5GC (Apache-2.0)
- hzane data (official distribution license not established)

The hzane provenance prevents a clean whole-corpus redistribution. The 408
samples and 848 historical rows therefore remain outside this repository. The
loader verifies the exact SHA-256 values in `manifest.json` before running, so
an unmodified external copy is required.

The descriptor is also external. It is the unmodified CI-pinned ca-schemas
artifact at commit `707d8132b5e28478589402410ceaae26f230e263`:

```
packages/ca/protocol/nas/v1/evidence/nas_schema.descriptor.pb
sha256 0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6
```

## Inputs

The clone must contain both PR commits:

```
git fetch origin refs/pull/11/head refs/pull/12/head
```

Place `samples.csv` and `contexts.csv` in one external directory. The recorded
commits are:

- PR #11 (`pr11`): `034b5deb6a8263b6fd5fcf183771c6faf89a39e2`
- PR #12 (`pr12`): `802e674c72619917aac2c6e7f10312c1ccbd1c4d`

## 1. Dual-revision replay

```
python tools/phase2e/replay.py \
  --repo /path/to/nas-codec \
  --samples-dir /path/to/external-corpus \
  --descriptor /path/to/nas_schema.descriptor.pb \
  --out phase2e-results
```

For each revision the runner extracts that exact commit with `git archive`,
places the public-API-only replay driver inside the extracted module, and runs
`go run` with `GOWORK=off`. It emits `replay_pr11.jsonl` and `replay_pr12.jsonl`
with every input row and its independently executed result. No previously
reported count is read or imported.

## 2. Statistics

```
python tools/phase2e/analyze.py --results phase2e-results
```

Outputs:

- `comparison-848.csv`: every historical row with both revisions
- `per-sample-408.csv`: the 408 empty-context records
- `dedup-299.csv`: unique `plain_sha256` records with duplicate groups
- `transitions-408.csv`: new successes, success-to-failure and error changes
- `summary.json`: raw/dedup state and transition counts
- `context-keys.csv`: per-key blocking, rule, operation and stage attribution
- `empty-missing-408.csv`: first missing key per empty-context record
- `stage-events.csv`: every observed MISSING_CONTEXT event and its actual stage

## 3. Build-gated diagnostics

The diagnostics are compiled only with `-tags phase2ediag`. The default build
does not expose them and keeps the production Decode/Encode paths unchanged.

```
go run -tags phase2ediag ./tools/phase2e/diag \
  -descriptor /path/to/nas_schema.descriptor.pb \
  -samples /path/to/external-corpus/samples.csv \
  -contexts /path/to/external-corpus/contexts.csv \
  -mode empty > phase2e-results/diag_empty.jsonl

go run -tags phase2ediag ./tools/phase2e/diag \
  -descriptor /path/to/nas_schema.descriptor.pb \
  -samples /path/to/external-corpus/samples.csv \
  -contexts /path/to/external-corpus/contexts.csv \
  -mode all > phase2e-results/diag_all.jsonl
```

Then rerun the analysis with diagnostics:

```
python tools/phase2e/analyze.py \
  --results phase2e-results \
  --diag phase2e-results/diag_all.jsonl
```

`diag` records the real call stage (wire decode, conditional block, oneof,
length/count, post-parse presence, or pre-encode validation) of every
MISSING_CONTEXT, plus the exact rule and field. The schema-wide static view is
available without a corpus:

```
go run -tags phase2ediag ./tools/phase2e/diag \
  -descriptor /path/to/nas_schema.descriptor.pb -static \
  > phase2e-results/static-context.json
```

## 4. Controlled experiment

`DecodePhase2EResearch` (phase2ediag only) first runs the production parser and
then a tolerant post-parse validation walk. A missing context is recorded as
indeterminate; every other validation—including structural conditions, length
and count checks, oneof selection, mutual exclusion and sequence pairing—still
fails. The result carries explicit `wire_complete`, `validation_complete`,
`recoverable` and `other_error` fields. A returned ProtoBuf message with
`validation_complete=false` is never treated as validated.

The production `Schema.Decode` and `Schema.Encode` entry points still fail
closed on a missing context. Nothing in the experiment is reachable through the
default build.

## 5. Context-key classification

`context-keys.csv` records, for each observed key:

- number of empty-context records blocked (raw 408 and unique 299)
- message types, operations and associated rule IDs
- candidate-context marginal effect (paired contexts differing by one key)
- actual call stages and call sites
- whether it affects decode wire structure, length/count, oneof selection or a
  conditional block
- whether the dependency is a post-parse semantic check
- whether the caller must supply it

`determinable_from_message=false` is deliberate for context keys: they are
procedure, UE, network, security or external-layer state. A field's presence
cannot be used to infer the same flag that authorizes that field, otherwise the
check would be circular. EAP-layer keys likewise need an EAP decision, not the
NAS message alone.

## 6. Scope limits

- The 440 historical candidate contexts are diagnostic only. They are not
  selected by a MATCH outcome and are never used as protocol proof.
- No ca-schemas file is modified.
- No public API is added in the default build.
- No production decode/encode default behavior is changed.
- No merge, release or tag is created by this tooling.
