# Phase 2-C public-source wire vectors

`phase2c.json` is a small, explicit manifest of NAS wire octets collected from
public open-source NAS implementations or their public test expectations. It is
**test data**, not implementation source. Nothing in this directory is copied
from the full CA schema, a packet capture, a subscriber database, a key store or
a secured NAS frame.

## Sources and rights

| Key | Source | Revision | License | What is used |
|---|---|---|---|---|
| `free5gc-nas` | [free5gc/nas](https://github.com/free5gc/nas) | `ff5ea67383b7b5841247aab712889890b4c67d55` | Apache-2.0 | Named fuzz-corpus seeds under `testdata/fuzz/FuzzGmmMessageDecode` and `testdata/fuzz/FuzzGsmMessageDecode`; raw NAS octets only. |
| `ueransim` | [aligungr/UERANSIM](https://github.com/aligungr/UERANSIM) | `e22e057c6c460ccc5df0d8604b53f1e2dc0890c2` | AGPL-3.0-only | Expected or malformed plain NAS octets from `test/lib/nas/encode.cpp`; raw NAS octets only. |

The repository does not relicense this third-party test data. Each entry keeps
the source key, source path, revision and error expectation needed to audit it.
The two sources are independent implementations; the free5GC seeds are project
test-corpus data, while the UERANSIM entries are expectations assembled in that
project's NAS test suite. None is claimed to be a live network capture.

## What the manifest covers

The manifest contains 29 entries:

- **16 accepted** messages, each with its expected descriptor full name and the
  caller-supplied context needed by the schema rules. All 16 are tested through
  `NAS Bytes -> Decode -> ProtoBuf -> Encode -> NAS Bytes`, and each currently
  round-trips byte-identically. They cover 5GMM and 5GSM messages, both message
  directions, TLV/TLV-E/TV occurrences, mandatory LV/LV-E parts, optional IEs and
  conditional presence.
- **13 rejected** messages. They are deliberately retained so the suite records
  the engine's real support boundary instead of selecting only passing inputs.
  Rejections include `TRUNCATED`, `UNKNOWN_MESSAGE_TYPE`, `UNKNOWN_IEI`,
  `DUPLICATE_IE`, `VALUE_RANGE`, `UNSUPPORTED_RULE` and `INCOMPLETE_RULE`. Where
  a rule is the blocker, the manifest pins the expected rule id.

The accepted UERANSIM Registration Accept is a plain message with one T3512 IE.
The rejected UERANSIM entries include header truncation, unknown message types,
truncated mandatory information, an unknown comprehension-required IEI and a
duplicate non-repeatable optional IE. The schema is stricter than a permissive
decoder for unknown and duplicate IEs; these entries document that deliberate
fail-closed choice.

The free5GC rejected entries include both inputs that the schema legitimately
rejects (for example a five-GS mobile identity below the declared minimum) and
inputs blocked by rule capabilities left to Phase 2-D (cross-message condition
operands, `LENGTH_WIDTH`, and rules marked `INCOMPLETE`). They are not silently
skipped and are not counted as codec successes.

## Running

The manifest is tested against the complete, untrimmed ca-schemas descriptor,
which is external to this repository:

```sh
NAS_CODEC_FULL_DESCRIPTOR=/path/to/nas_schema.descriptor.pb \
  go test -count=1 -run '^TestPhase2CRealVectors$' -v .
```

When the environment variable is absent the test skips; it never reports a pass
without executing. The manifest pins the descriptor identity
(`0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6`), schema
version `2.2.0`, registry version `5`, 58 messages and 833 rules.
