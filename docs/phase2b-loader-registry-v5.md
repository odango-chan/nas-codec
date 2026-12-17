# Phase 2-B loader / registry v5 delivery note

Date: 2026-12-17
Branch: `feat/phase2b-loader-registry-20261216` (Draft PR against `main`)

This note records the implementation evidence for **Phase 2-B only**. It is not
a claim that Phase 2-C/D/E, Wire Decode/Encode Runtime, Rule Interpreter,
Security Runtime or Message-level IE repetition are complete.

## Contract and schema

| Item | Value |
|---|---|
| Public contract | `nascodec.v1` unchanged as a package; new enum/messages: `NasWireRole`, `NasEnvelopeRole`, `NasEnvelopePayloadBoundary`, `NasEnvelopeSelectorTerm`, `NasEnvelopeMetadata` |
| New contract fields | `NasFieldMetadata.wire_role` = field 40; `nas_envelope` = MessageOptions extension 52215 |
| Reserved-field check | existing field 39 `decoder_only` and extension numbers 52210-52214 retained; no collision |
| Registry | v5 native only; no v1 compatibility interpreter |
| Schema version | 2.2.0, following the ca-schemas package's validation-metadata rule; no unapproved 2.3.0 bump |
| Descriptor | full untrimmed ca-schemas DescriptorSet, 1,241,029 bytes |
| Descriptor SHA-256 | `0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6` |

The contract in `ca-schemas/contracts/nascodec/v1/nas_options.proto` is a
byte-identical copy of the contract committed in nas-codec (commit
`70fcff1cb362ad4ca0d6a278f4fb183ebfa93ab0` at the time of this note).

### Wire-role classification

The 670 top-level fields of the 58 ca-schemas NAS messages were classified from
the real schema structure, not by a name heuristic:

| Role | Count |
|---|---:|
| `HEADER` | 195 |
| `SPARE_HALF_OCTET` | 46 |
| `MANDATORY_IE` | 63 |
| `OPTIONAL_IE` | 365 |
| decoder-only (independent `decoder_only` flag, no role) | 1 |
| **Total** | **670** |

The 365 `OPTIONAL_IE` fields are 362 optional and 3 conditional occurrences.
`CONDITIONAL_IE` is not a role in the frozen D-03 vocabulary.

The 58 messages are 57 dispatchable messages and one envelope wrapper. The
fixed header has 233 fields (195 `HEADER` plus 38 `SPARE_HALF_OCTET`); the
mandatory imperative part has 71 fields (63 `MANDATORY_IE` plus 8
`SPARE_HALF_OCTET`). The 63 mandatory-role fields are 37 V, 8 LV and 18 LV-E;
the 71-field mandatory part is 45 V and 26 LV/LV-E. The envelope's opaque
payload is the 37th V mandatory field.

### Security envelope

`ca.protocol.nas.v1.SecurityProtected5gsNasMessage` has an explicit
`(nascodec.v1.nas_envelope)` record:

- role `NAS_ENVELOPE_ROLE_SECURITY_PROTECTED`;
- selector term 1: `extended_protocol_discriminator` =
  `EXTENDED_PROTOCOL_DISCRIMINATOR_5GMM` (0x7E);
- selector term 2: `security_header_type` in the four protected values 1..4;
- opaque payload: `plain_5gs_nas_message`, mandatory non-IEI bytes field,
  boundary `TO_ENVELOPE_END`, 2..65535 octets. The two-octet minimum preserves the TS 38.509 Test Mode Control exception.

No message name, field-name convention or default `message_type_code` is used
to find the selector or payload. Loading does not implement decryption, MAC/SQN
verification, security state, ciphering or integrity protection.

## Loader behavior

Implemented at Load:

- registry v5 native set and caller narrowing only;
- `NasWireRole` parsing, required-presence check and role/metadata consistency;
- decoder-only is not a role and cannot coexist with a role;
- roles only on top-level `nas_message` fields, never on IE value fields;
- dual-origin coordinates (NAS Message origin vs IE Value Part origin),
  capacity/overflow checks, unconditional overlap checks and selector alignment;
- generic envelope role, non-empty composite selector, selector field/value
  resolution, opaque payload shape/boundary and last-field check;
- rule payload/kind parsing, nested layout references, layout-cycle rejection;
- complete `NasFieldReference` resolution in owner scope and retention;
- legal `INCOMPLETE` rules load and remain fail-closed at runtime;
- deterministic file/message/rule traversal; load errors fail closed at the
  first structural blocker.

## Runtime boundary

This phase does not implement:

- Wire Decode/Encode Runtime for the new envelope or for previously unsupported
  formats;
- Phase 2-D rule interpreter work, Phase 2-E presence/readiness runtime;
- message-level IE repetition, cross-message runtime, INCOMPLETE-branch runtime;
- security runtime, ciphering, integrity, MAC/SQN or inner plain-NAS dispatch;
- new map[string]bool, map[string]object or typed EvaluationContext APIs.

The existing public Decode/Encode API remains plain-message oriented. The
Loader accepts the full 5GS DescriptorSet, but full-runtime Decode/Encode is not
claimed by this phase.

## Validation evidence (2026-12-17)

| Check | Result |
|---|---|
| Local `go build ./...`, `go vet ./...`, `gofmt -l .` | **PASS**; Go 1.26.6, no format output |
| Local `go test -count=1 ./...` and `go test -count=1 -race ./...` | **PASS**; includes both full-descriptor tests when their paths are provisioned |
| Full untrimmed ca-schemas DescriptorSet `Load(descriptor, LoadOptions{})` | **PASS locally**; descriptor SHA-256 `0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6`, 58 NAS messages, registry v5, no error offset |
| Local `FuzzLoadDescriptor` run (10 s) | **PASS**; 220,414 executions, 123 baseline inputs, 0 crashes |
| GitHub Actions for this final head | **Reported separately after the commit is pushed**; this table does not turn a local run or an old run into CI evidence |
| Full-descriptor Decode/Encode, rule execution and security runtime | **NOT_RUN**; outside Phase 2-B |

The previous full-descriptor Load recorded run `49953687204` used descriptor
SHA-256 `b04b04b47ac4d574c8d116785ce32520f4c3904841f53a6343b6dddb943a2007`.
The current descriptor changes one NAS message's `schema_version` metadata from
stale `2.1.0` to the file-level `2.2.0`; it is therefore a different artifact,
now pinned as `0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6`.
The current verification is reported separately in the final closeout report;
old run IDs are not evidence for the new bytes. The one-off probe workflow was
removed after its result was captured; it is not a permanent cross-repository
CI dependency. The regular nas-codec and ca-schemas workflows remain separate.

## Not executed

- Full-descriptor Decode/Encode/Round-trip Runtime, Rule Interpreter,
  Presence/Readiness Runtime, security runtime and inner plain-NAS dispatch.
- OpenAMSM C-oracle comparison: no independent golden vector was provisioned.
- Runtime execution of every rule and message-level IE repetition semantics.
- `go test` against an unprovisioned external C/OpenAMSM oracle: NOT_RUN.
- Security runtime, Wire Decode/Encode Runtime and Phase 2-C/D/E tests: out of
  scope, not RUN.
