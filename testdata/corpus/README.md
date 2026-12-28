# External NAS R4 corpus

The original samples.csv and contexts.csv and six replay output sets are archived privately in NAS_R4_Corpus_20261228.zip. The public tree carries the manifest and license notices only. Redistribution clearance for hzane remains pending. Do not commit either input or the full encoded replay outputs.

For local integrity checks place both files here and run go test -run TestRestoredSamplesCorpusIntegrity . The test skips when both are absent. CI builds the driver. Use tools/r4/replay.py with --samples and --contexts against each pinned descriptor for full verification. The original full replay was verified before removing these inputs from the merge tree.

## File identity

| Item | Value |
|---|---|
| File | `samples.csv` |
| Bytes | `125674` |
| SHA-256 | `4463ecfe22174d92178b828a645d101f1d467449f9713db0fdba5c03c867b8cb` |
| CSV data rows | `408` |
| Candidate rows (`review` empty) | `391` |
| CHECK rows (`review=CHECK`) | `17` |
| Unique `plain_sha256` values | `299` |
| Candidate unique | `283` |
| CHECK unique | `16` |
| Source counts | OxiRush `238`, free5gc `151`, hzane `19` |

The CSV header is:

```text
file,line,label,sender,direction,family,type,inventory_name,plain_hex,wire_hex,plain_sha256,source,review,outer,outer_hex,inner,inner_hex
```

Every one of the 408 `plain_hex` values was decoded and re-hashed during the
restore check; all 408 recomputed SHA-256 values equal the row's recorded
`plain_sha256`. The 299 unique count is computed from those verified plain
bytes, not from the `wire_hex` or from the earlier spreadsheet fingerprint
grouping.

## Recovery provenance

The file was extracted by the Owner from the private
`NAS_Corpus_Archive_20261217.zip` (the archive named by the acceptance
ledger) and its bytes matched the locked SHA-256 above. The source archive is
not committed. No row was regenerated, filtered, synthesized, or moved to a
different denominator.

The companion contexts.csv was restored separately from the Phase 2-E.1 kit, which credits NAS_Phase2B_Replay_v0.10.zip. Its 177987 bytes match the locked SHA-256 in manifest.json. The 848 rows include 408 empty contexts and 440 hypothetical boolean assignments. Historical stage/status/key/error columns are diagnostic outputs, not expected results or observed UE state. Never select a hypothesis by matching the output. The private replay passes both CSV files to tools/r4/replay.py for each pinned descriptor.

## Upstream source and license mapping

The source column was restored as recorded in the original archive. The
upstream pins below are the fixed source baselines recorded by the historical
acceptance ledger and recovery audit; they are provenance references, not a
claim that every upstream file was redistributed verbatim.

| `source` | Upstream repository @ commit | Rows | Upstream license | Recorded source paths in `file` |
|---|---|---:|---|---|
| OxiRush | `linouxis9/oxirush-nas@6736583957cdc9d2f3feb3bc2d59eb74e58d620d` | 238 | Apache-2.0 | `captured.tsv`, `nas-5gs.tsv`, `initial-nas.tsv`, `seeds-5gs.tsv` |
| free5gc | `free5gc/nas@ff5ea67383b7b5841247aab712889890b4c67d55` | 151 | Apache-2.0 | `free5gc/message/*_test.go` (42 files) |
| hzane | `hzane/nas-5gs@2b84467b3954a2abdee802984e4f788162b16ca2` | 19 | GPL-3.0 | `hzane/data/*.bin` (19 files) |

License references:

- OxiRush: [upstream LICENSE](https://github.com/linouxis9/oxirush-nas/blob/6736583957cdc9d2f3feb3bc2d59eb74e58d620d/LICENSE) (Apache-2.0); pinned copy at [`licenses/oxirush-LICENSE.txt`](licenses/oxirush-LICENSE.txt), SHA-256 `43070e2d4e532684de521b885f385d0841030efa2b1a20bafb76133a5e1379c1`.
- free5gc: [upstream LICENSE](https://github.com/free5gc/nas/blob/ff5ea67383b7b5841247aab712889890b4c67d55/LICENSE) (Apache-2.0); pinned copy at [`licenses/free5gc-LICENSE.txt`](licenses/free5gc-LICENSE.txt), SHA-256 `ed127da2459a21616a5b84450ed3b77a68468db5758592bdfbf5f0008f90a925`.
- hzane: [upstream LICENSE](https://github.com/hzane/nas-5gs/blob/2b84467b3954a2abdee802984e4f788162b16ca2/LICENSE) (GPL-3.0); pinned copy at [`licenses/hzane-LICENSE.txt`](licenses/hzane-LICENSE.txt), SHA-256 `3972dc9744f6499f0f9b2dbf76696f2ae7ad8af9b23dde66d6af86c9dfb36986`.

The repository's 0BSD license does **not** relicense these third-party sample
bytes. Apache-2.0 attribution remains with OxiRush and free5gc. The hzane rows
are GPL-3.0 material, and redistribution clearance for the restored raw table
was still recorded as pending in Issue #39's recovery note; this README does
not assert that clearance has been obtained. Do not treat the presence of
`samples.csv` in the integration branch as a legal conclusion.

The CSV contains only the recorded metadata and plain/wire NAS hex columns; it
does not include the upstream key columns from `captured.tsv`. Whether any
individual vector is security-sensitive or may be publicly redistributed is a
separate rights/security review item, not a Codec acceptance conclusion.

## Reproduce the integrity check

From the repository root:

```sh
python - <<'PY'
import csv, hashlib, collections, pathlib
p = pathlib.Path("testdata/corpus/samples.csv")
raw = p.read_bytes()
rows = list(csv.DictReader(raw.decode("utf-8-sig").splitlines()))
assert len(raw) == 125674
assert hashlib.sha256(raw).hexdigest() == "4463ecfe22174d92178b828a645d101f1d467449f9713db0fdba5c03c867b8cb"
assert len(rows) == 408
assert collections.Counter(r["source"] for r in rows) == {"OxiRush": 238, "free5gc": 151, "hzane": 19}
assert sum(r["review"] == "CHECK" for r in rows) == 17
assert len({r["plain_sha256"] for r in rows}) == 299
for r in rows:
    assert hashlib.sha256(bytes.fromhex(r["plain_hex"])).hexdigest() == r["plain_sha256"]
print("samples.csv: OK")
PY
```

The machine-readable manifest is [manifest.json](manifest.json). The R4 replay
tool and the sample-level evidence are in [`tools/r4/README.md`](../../tools/r4/README.md)
and [`testdata/r4/samples-only-20261225/README.md`](../r4/samples-only-20261225/README.md).
