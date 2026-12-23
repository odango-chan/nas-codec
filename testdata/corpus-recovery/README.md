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
