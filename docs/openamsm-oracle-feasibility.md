# OpenAMSM C-oracle feasibility (Round 1)

**Status for this round: NOT_RUN.**

No OpenAMSM output was produced or consumed for the `nas-codec` round-1
acceptance run. The existing specification-derived vectors and the synthetic
fixtures in this repository are **not** an independent C oracle.

## Investigation

### Is an executable OpenAMSM C implementation available?

Yes, outside this repository:

- `env-openamsm/upstream/openamsm/` holds the imported OpenAMSM 2.8.0 C source
  snapshot (Open5GS 2.8.0 lineage). The oracle README records the imported tree
  SHA-256 as
  `7dfe5a3db4d4bc920bfaa7b844b80336698f90f6c7086b060b93afa4c8556c8d`.
  It is a ZIP import, not a verified upstream Git checkout.
- `env-openamsm` provides the native build/install/run drivers
  (`bin/env-openamsm`, `scripts/build.sh`).
- `ca-client-tools/tools/nas5gsm-oracle/openamsm-oracle.c` is an existing C
  harness that calls the OpenAMSM decoder entry points
  `ogs_nas_5gsm_decode()` and
  `ogs_nas_parse_qos_flow_descriptions()` directly. Its runner is
  `ca-client-tools/tools/nas5gsm-oracle/run.sh`.

In WSL Ubuntu a prebuilt native tree was found under
`/home/z00587616/env-openamsm/.runtime/install/`: the installed
`open5gs-amfd` reports `Open5GS v2.8.0`, and the installed `libogsnas-5gs` /
`libogsnas-common` / `libogscore` libraries export the decoder and encoder
symbols. The repository HEAD on the Windows host is
`3398bd157fc88ca500016adce614aa12b3feb4d5`. The harness itself was not rebuilt
or executed for this report. Its README records a prior native PASS for the
scoped 5GSM Modify decode family (2026-11-28, CI run 46161385918); that PASS is
evidence for that scoped decode comparison, not for the full schema and not for
this round.

### Are real OpenAMSM-generated NAS messages available?

There are two different evidence classes:

1. **Committed decode fixtures** in
   `ca-client-tools/testdata/nas5gsm/openamsm-oracle/`:
   `modify-request.hex` (`0xC9`), `modify-command.hex` (`0xCB`) and
   `modify-complete.hex` (`0xCC`), with `*.expected.json` OpenAMSM decoder
   projections. The input bytes are the same Go golden vectors; the expected
   JSON is produced by the native OpenAMSM decoder. They therefore establish a
   C **Decode** check for those three messages, not a C **Encode** check.
2. **Encode output** is not a retained, committed oracle corpus. An untracked
   scratch note under `ca-client-tools/.agent-tmp/` mentions several 5GSM
   vectors produced by a harness linked against OpenAMSM, but the harness was
   not retained and the note is not tracked evidence. No `0xC9` C-encoded
   vector and no 5GMM C-encoded vector was found there. These leads require
   reconfirmation with a reproducible harness before they can be called Golden
   Vectors.

No OpenAMSM-generated NAS pcap was found. Live AMF traces contain mock-AMF/Go
input and parsed outputs, not an independently SMF-encoded raw N1 frame.

### Can the existing AMF test environment produce real input/output?

The environment is available but not turnkey in this session:

- The WSL build contains 17 OpenAMSM binaries (including `open5gs-amfd`) and a
  UERANSIM build under `/home/z00587616/env-ueransim/`.
- `env-openamsm status` reports no managed processes running. The D3 live path
  needs root, MongoDB (not present in the WSL environment) and the external mock
  AMF; the mock AMF is a Go SBI peer, not an OpenAMSM C encode oracle.
- The inspected WSL environment copy has no `.git` (its run script invokes
  `git rev-parse HEAD`), so a reproducible rerun needs a git-backed checkout at
  the pinned tree/commit.
- Therefore a live capture could be produced after environment work, but it was
  not produced in this round and is not required for the round-1 Load gate.

### Can independent Encode/Decode cross-validation be built?

Not as a complete turnkey gate:

- **Decode** cross-validation is already demonstrated for the three scoped 5GSM
  Modify-like fixtures, out of tree.
- **Encode** cross-validation has no ready retained harness. It is feasible to
  write one around `ogs_nas_5gs_plain_encode` (the built library exports it), but
  the harness, pinning and evidence are new work.
- The full 833-rule descriptor and the 5GMM family have no C-oracle vectors.
  The full descriptor now loads in this round, but Load is not a C-oracle
  result.

Round 4 should select a small message scope, rebuild/verify the pinned OpenAMSM
tree, write or recover an out-of-tree encode harness, and record each input,
C output, expected fields, codec Decode/Encode output, byte equality and
evidence SHA-256. None of that is claimed here.

## Rights and handling constraints

The imported OpenAMSM tree has mixed licensing: the root `LICENSE` is an
unfilled MIT template, while `meson.build` identifies AGPL-3.0-or-later and the
core libraries used by the oracle are AGPL. The C harness therefore cannot be
vendored here on the strength of the root LICENSE alone. The existing
`ca-client-tools` oracle harness has no repository license at that head, and
this repository's provenance excludes the oracle tool and its vectors.

Do not copy OpenAMSM source, harness code, tokens, private environment files or
restricted fixtures into `nas-codec`. Use an out-of-tree, rights-reviewed
process for any future Golden Corpus and keep raw evidence hashes in the
governing repository.

## Conclusion

An independent C implementation and a prebuilt WSL environment exist. A scoped
C **decode** oracle has prior evidence; a C **encode** harness and a full-schema
oracle corpus do not exist yet. This round's acceptance still records
**OpenAMSM C-oracle = NOT_RUN** and makes no full-schema oracle claim.
