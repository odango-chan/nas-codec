# R4 external NAS corpus regression

This runner executes the current Codec against the externally held NAS corpus. It
does not vendor sample bytes, context trials, or third-party source files.

## Inputs and denominators

- `samples.csv`: 408 source rows, 391 candidate rows and 17 CHECK rows.
  The corpus checksum is fixed to
  `4463ecfe22174d92178b828a645d101f1d467449f9713db0fdba5c03c867b8cb`.
- Unique plain NAS bytes: 299, split into 283 candidate unique inputs and
  16 CHECK unique inputs. Duplicate source rows remain linked in the raw CSV
  output but are counted once in unique-input results.
- Optional `contexts.csv`: 848 historical driver rows (408 empty-context and
  440 candidate-context trials), checksum
  `0a4aad9eb51b921a16304d626593db8eaf368366d5e4a807a2fd8d2cbddc6f95`.
  These candidate contexts are diagnostic hypotheses, not evidence of actual
  UE/network procedure state. If this file is unavailable, context trials are
  explicitly reported as NOT_RUN; they are never synthesized.

The 408/299/848 denominators are distinct and must not be conflated.

## Descriptor selection

CI publishes three descriptor snapshots with the standalone replay binary
as `nas-replay-linux-amd64` so the R4 comparison does not attribute unrelated
mainline changes to PR #52:

- `nas_schema.descriptor.pb`: the historical pinned baseline at ca-schemas
  commit `f71a0991206a4e002bfc4fb02121ecb387aeb22d`. Keep this run to reproduce
  the earlier R1 baseline result.
- `nas_schema.main-base.descriptor.pb`: the exact `main` base of ca-schemas
  PR #52, commit `73b5a7cba27c92217933cec87d414cf408812888`. This is the
  correct pre-PR52 comparison point.
- `nas_schema.placement-pr52.descriptor.pb`: ca-schemas PR #52 head,
  commit `be93b0e826e3b5a890b65d1e3ef0a8af444ba605`. This is the current
  Placement integration descriptor.

Run all three separately. The main-base versus PR52-head delta isolates the
actual PR #52 schema changes; historical pinned-baseline versus main-base
captures intervening mainline schema changes. No Descriptor SHA-256 is used as
a Codec runtime identity pin; the workflow's ordinary file checksums are
integrity metadata only.

## Run

```sh
python3 tools/r4/replay.py \
  --samples /path/to/samples.csv \
  --descriptor /path/to/nas_schema.placement-pr52.descriptor.pb \
  --driver /path/to/replay \
  --out r4-results
```

When the external context file is available, add:

```sh
  --contexts /path/to/contexts.csv
```

## Protocol behavior covered by the R4 regression

The current decoder now applies the Release 19 NAS compatibility rules:

- Unknown non-comprehension IEs in the non-imperative part are skipped using
  their inferred 5GS TV/T, TLV or TLV-E framing (TS 24.007 clause 11.2.4 and
  TS 24.501 clause 7.6.1). Unknown comprehension-required IEIs remain errors.
- When repetition is not specified for an IE, the first occurrence is handled
  and subsequent occurrences are ignored (TS 24.501 clause 7.6.3).
- Known IEs received out of sequence are decoded according to their declared
  format; the encoder emits the schema's listed order (TS 24.007 clauses
  11.2.4 and 11.2.6). Byte differences caused only by this ordering are
  reported as DIFF until separately classified, not counted as byte-equal.

## Outputs

- `raw-408.csv` and `results-raw-408.jsonl`: every source row, including
  duplicate provenance and CHECK inputs.
- `unique-299.csv` and `results-unique-299.jsonl`: one row per unique
  `plain_sha256`.
- `candidate-unique-283.csv`: unique candidate inputs excluding CHECK.
- Optional `contexts-848.csv`: the historical context scenarios, reported
  separately from raw and unique sample denominators.
- `summary.json`: explicit denominators, status counts and attribution counts.
- Each successful encode is decoded again. Outputs report both byte equality
  and semantic ProtoBuf equality after canonical re-decode. A byte difference
  with semantic equality is kept distinct from a semantic mismatch or a
  re-decode error.

Errors are emitted with their first code, offset, field, rule, context key and
message type. Decode/encode errors remain
`UNCLASSIFIED_NEEDS_REVIEW`; a status code alone is not enough to label a
Codec defect, Schema gap, unsupported capability, correct rejection, corpus
problem, or permitted normalization difference. A byte-different but
semantically equal result is evidence of a normalization candidate, not
automatic approval: field ordering and unknown-IE handling still require
normative review.
