# NAS Corpus Recovery (2026-12-23)

This directory contains a reproducible, provenance-preserving recovery subset. It is **not** a byte-for-byte restoration of the missing `NAS_Corpus_Archive_20261217.zip`.

## Recovered source files

- `oxirush-nas-5gs.tsv`: copied verbatim from `linouxis9/oxirush-nas` at commit `6736583957cdc9d2f3feb3bc2d59eb74e58d620d`, upstream path `tests/fixtures/nas-5gs.tsv`. 105 records (header/comments excluded), 57 message variants/types according to the source inventory. Contains canonical wire hex.
- `oxirush-seeds-5gs.tsv`: copied verbatim from the same commit, upstream path `fuzz/seeds-5gs.tsv`. 3 seeds.
- `free5gc-row-map.tsv`: 151 historical corpus rows mapped to exact upstream source file, line, label and recorded SHA-256 at `free5gc/nas` commit `ff5ea67383b7b5841247aab712889890b4c67d55`. This is provenance metadata, **not extracted bytes**; some vectors use Go constants or runtime hex decoding and need an evaluator before exact bytes can be reconstructed.
- `hzane-row-map.tsv`: 19 historical binary sample rows with exact upstream paths and recorded SHA-256 at `hzane/nas-5gs` commit `2b84467b3954a2abdee802984e4f788162b16ca2`. Binary payloads are not vendored here because the source repository is GPL-3.0; retrieve from upstream under its license.

## Exclusions

- OxiRush `tests/fixtures/captured.tsv` is not copied: it includes protected/plain capture data and NAS key columns. Do not import the full file or any key material. A future safe subset must be independently reviewed and stripped of key/security-sensitive columns.
- OxiRush `tests/fixtures/initial-nas.tsv` is not copied: it contains KAMF/security vectors and remains outside the current plain NAS Codec corpus scope.
- OxiRush mixed `trees.tsv` is not copied in this pass; it requires a 5GS-only split and separate provenance/release review.
- Open5GS, pycrate and other oracle sources are not copied; retain references only.

## Licensing

The two OxiRush TSV files are reproduced from an Apache-2.0 project. See `OxiRush-LICENSE.txt`. Free5GC test vectors are represented only by source pointers and metadata; no free5GC source code is copied. hzane binary files are represented only by pointers and metadata; no GPL-3.0 payload is copied.

## Verification status

- Source commit pins: recorded.
- OxiRush TSV source blob SHAs: fixture `2f36003496abafb23d487101ae524f8df630667c`, seeds `a989341ce06ee0c52aa4fa44c5983db41a044640`.
- Recovered TSV bytes: verbatim source text; wire bytes are hex strings and should be decoded before byte-level deduplication.
- Full historical 408-row corpus: **not restored**. This subset is not interchangeable with the historical 408 rows / 299 SHA-256 groups.
- No NAS Codec runtime replay or current-main acceptance is claimed by this recovery commit.

## free5GC wire-vector extraction (2026-12-23)

- Source: `free5gc/nas` at pinned commit `ff5ea67383b7b5841247aab712889890b4c67d55`.
- `free5gc-extracted.tsv` consolidates the 151 historical ledger rows, with the source file, line, label, recorded SHA-256, extraction status and any byte literals found.
- Exact source-byte SHA-256 matches: 110 / 151.
- Rows not yet verified against the historical fingerprint: 41. These include symbolic Go byte constants and/or byte literals whose computed SHA-256 differs from the historical ledger. A non-empty `wire_hex` on a non-match row may be partial or from a different upstream test-vector revision; do not treat it as a recovered historical sample without resolving the mismatch.
- This is a source-pinned extraction aid, not proof that all 151 historical bytes were recovered. Only rows marked `SHA256_MATCH` are linked to their historical fingerprint.

## Verified merged corpus (2026-12-23)

- `nas-corpus-verified-unique.tsv` is the current usable byte-level corpus. It merges the 105 OxiRush 5GS fixture records and only the 110 free5GC rows whose extracted bytes reproduce the historical ledger fingerprint; exact duplicates are collapsed by full wire-hex equality while all source references are retained.
- Unique merged messages: 168. Cross-source byte-identical messages: 8.
- `corpus-recovery-summary.tsv` records counts and exclusions. Fuzz seeds remain separate; GPL-3.0 hzane binaries remain provenance-only.
- The remaining 41 free5GC rows are not included as recovered historical messages. See `free5gc-extracted.tsv` and its extraction status; non-matching/partial byte literals must not be treated as recovered corpus entries.

## Formal Descriptor replay diagnostic (2026-12-23)

The pinned formal ca-schemas DescriptorSet was loaded in GitHub Actions. The 168 exact-byte-unique messages were replayed with an **empty caller context**. This is a diagnostic baseline, not a final codec acceptance gate.

- Decode: 88 succeeded; 80 failed.
- Decode failure categories: 49 `MISSING_CONTEXT`, 12 `INCOMPLETE_RULE`, 10 `TRUNCATED`, 3 `CONDITION_VIOLATION`, 3 `UNSUPPORTED_RULE`, 2 `UNKNOWN_MESSAGE_TYPE`, 1 `INVALID_LENGTH`.
- Encode after successful Decode: 51 succeeded; 37 failed, all with `MISSING_CONTEXT`.
- All 51 successful Encode results were byte-identical to their input; 0 round-trip mismatches.

Interpretation:
- The largest current blocker is not raw byte framing but Decode executing context-dependent conditional-presence validation. 49 complete wire inputs could not be decoded with an empty context because the current API requires caller-supplied procedure/UE/network-state decisions.
- This supports a follow-up design separation: structural wire parsing should be able to return the decoded message without requiring out-of-band context; context-dependent semantic/conditional validation should be a separate, explicit operation. Do not silently default context values.
- The 12 incomplete-rule, 3 unsupported-rule, 3 condition-violation, 2 unknown-message-type and 1 invalid-length cases remain separate schema/engine/sample triage items.
- The 37 Encode context failures show the same external-decision dependency on serialization. Successful round trips prove byte parity only for the 51 vectors that passed both stages.
