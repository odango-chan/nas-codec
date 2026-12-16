# Phase 2-B loader / registry v5 delivery note

Date: 2026-12-16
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
| Descriptor SHA-256 | `33d44f99325a9074f5f2fce9d67a71175e6725bbb95361297e64d9e92a6fb6cc` |

The contract in `ca-schemas/contracts/nascodec/v1/nas_options.proto` is a
byte-identical copy of the contract committed in nas-codec (commit
`70fcff1cb362ad4ca0d6a278f4fb183ebfa93ab0` at the time of this note).

### Wire-role classification

The 670 top-level fields of the 58 ca-schemas NAS messages were classified from
the real schema structure, not by a name heuristic:

| Role | Count |
|---|---:|
| `HEADER` | 196 |
| `SPARE_HALF_OCTET` | 46 |
| `MANDATORY_IE` | 62 |
| `OPTIONAL_IE` | 365 |
| decoder-only (independent `decoder_only` flag, no role) | 1 |
| **Total** | **670** |

The 365 `OPTIONAL_IE` fields are 362 optional and 3 conditional occurrences.
`CONDITIONAL_IE` is not a role in the frozen D-03 vocabulary.

### Security envelope

`ca.protocol.nas.v1.SecurityProtected5gsNasMessage` has an explicit
`(nascodec.v1.nas_envelope)` record:

- role `NAS_ENVELOPE_ROLE_SECURITY_PROTECTED`;
- selector term 1: `extended_protocol_discriminator` =
  `EXTENDED_PROTOCOL_DISCRIMINATOR_5GMM` (0x7E);
- selector term 2: `security_header_type` in the four protected values 1..4;
- opaque payload: `plain_5gs_nas_message`, mandatory non-IEI bytes field,
  boundary `TO_ENVELOPE_END`, 3..65535 octets.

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

## Tests run locally

| Command | Result |
|---|---|
| `go test ./...` (with `CA_NAS_DESCRIPTOR` pointing at the full ca-schemas DescriptorSet) | PASS |
| `go test -race ./...` (with the same descriptor) | PASS |
| `go vet ./...` | PASS |
| `gofmt -l .` | no files |
| `go test -run='^$' -fuzz=FuzzLoadDescriptor -fuzztime=10s` | PASS; 12,782 execs in the 10 s fuzz window, 46 interesting inputs |

The full-descriptor test is `TestPhase2BFullDescriptorLoad`. When
`CA_NAS_DESCRIPTOR` is absent it is reported as skipped, not PASS.

## Not executed

- No `workflow_dispatch` engine run was needed. The `pull_request` workflow run
  `49767296502` and the `push` workflow run `49765689414` both completed
  SUCCESS for the implementation commit
  `777de33fb857899ee10fb528adbe677435d64dc6`. This docs-only evidence update
  does not change code; its own run is reported with the PR.
- `go test` against an unprovisioned external C/OpenAMSM oracle: NOT_RUN.
- Security runtime, Wire Decode/Encode Runtime and Phase 2-C/D/E tests: out of
  scope, not RUN.
