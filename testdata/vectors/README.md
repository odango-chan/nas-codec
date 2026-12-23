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

The free5GC rejected entries include inputs that the schema legitimately
rejects (for example a five-GS mobile identity below the declared minimum) and
rules marked `INCOMPLETE`. They are not silently skipped and are not counted as
codec successes.

## Phase 2-D.1 manifest

`phase2d1.json` adds the Phase 2-D.1 public-source evidence against the same
ca-schemas DescriptorSet and the same two source revisions/licenses:

| ID | Outcome | What it exercises |
|---|---|---|
| `free5gc-pdu-session-modification-request-epco` | accept, byte-identical | `R-EPCO-PROTOCOL-OPTION-LENGTH-WIDTH` and the MS-to-network 0023H/0024H cases of `R-EPCO-CONTAINER-LENGTH-WIDTH`. |
| `free5gc-pdu-session-modification-reject-cross-message` | accept, byte-identical | The cross-message condition `R-PDUSESSMODREJ-BACK-OFF-TIMER-VALUE` and the ePCO LENGTH_WIDTH rule. |
| `free5gc-authentication-failure-cross-message-condition` | reject, `CONDITION_VIOLATION` | The cross-message condition is evaluated; the sample carries 5GMM cause 0, not cause 21. |
| `free5gc-pdu-session-authentication-command-epco-fixed-bits` | reject, `FIXED_BITS` | LENGTH_WIDTH now executes, so the invalid ePCO configuration-protocol extension bit is reached and rejected. |

The two Phase 2-C entries whose expected error changed when Phase 2-D.1
implemented the previously unsupported capability are documented in
`phase2c.json` itself: the cross-message Authentication Failure vector and the
ePCO LENGTH_WIDTH vector.

## Running

The manifest is tested against the complete, untrimmed ca-schemas descriptor,
which is external to this repository:

```sh
NAS_CODEC_FULL_DESCRIPTOR=/path/to/nas_schema.descriptor.pb \
  go test -count=1 -run '^TestPhase2CRealVectors$|^TestPhase2D1RealVectors$|^TestPhase2D1FormalDescriptorFacts$' -v .
```

When the environment variable is absent the test skips; it never reports a pass
without executing. The manifest pins the descriptor identity
(`520273add0f33b7f72fa9397eb0d24687445ec4a3711878462935c1e8d29a5f6`), schema
version `2.3.0`, registry version `5`, 58 messages and 833 rules.
