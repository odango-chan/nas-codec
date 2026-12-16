# Round 1.1 — Design Alignment Report

Date: 2026-12-16 (Asia/Shanghai)
PR: `odango-chan/nas-codec` #5, branch
`feat/full-nas-schema-load-20261216`
Previous head: `ce33184070ec2e2e9f93f5fead90a20135b42d21`
Status: incremental commits on the original branch; PR remains OPEN / Draft.
**This report does not declare final acceptance.**

> **Round 1.2 errata (2026-12-16):** This historical report records a superseded
> NewNAS acceptance result. The example's eight rules originate from source
> registry generation 6 and were incorrectly redeclared as generation 5. Round
> 1.2 restores the true source generation in the source fixture and keeps the
> engine at v5 only; NewNAS Engine Load now returns
> `UNSUPPORTED_REGISTRY_VERSION`, and NewNAS Decode/Encode is `NOT_RUN`. The
> original report is retained as evidence; see
> [full-schema-round1-2-report.md](full-schema-round1-2-report.md).

## 1. Baseline re-read

- `nas-codec` PR #5 was OPEN/Draft with head
  `ce33184070ec2e2e9f93f5fead90a20135b42d21` and base `f2d247c`. The Round 1.1
  commits are incremental on that branch; main was not modified.
- `ca-schemas` PR #42 is MERGED at head
  `89256907a48c71e6210391028fe141b0257c4e62` (merge commit
  `c6ddb7faee607df9fa16e43f9775f3167ef3e0d1`), merged into
  `feat/nas-qos-flow-bitrate-presence-20261214`, not into `main`. The current
  `main` does not contain the full NAS package.
- The external descriptor used for validation is the CA full 5GMM + 5GSM
  `evidence/nas_schema.descriptor.pb` from the PR #42 head snapshot:
  `_nas-codec-phase2a-audit-20261216/_work/verify-pr42-8925690/ca-schemas/packages/ca/protocol/nas/v1/evidence/nas_schema.descriptor.pb`.
  It was read from that external path only. It was not copied into this
  repository.
- PR #4 and the `feat/jiesheng-brand-identity-20261216` branch were not
  modified. The formal ca-schemas schemas, registry and descriptor were not
  modified.

## 2. Changes

### Registry v5 only

`ContractRulesRegistryVersion` and the engine-supported set are now `5` only.
Registry v1 has no compatibility acceptance path; v1, v6 and any other unknown
generation return `UNSUPPORTED_REGISTRY_VERSION`. `LoadOptions` can only
narrow `{5}`. All committed formal fixtures and the example-local NewNAS
registry declaration are v5. See
[round1-1-registry-v5-only.md](round1-1-registry-v5-only.md).

### Mandatory IEI classification

`buildMessageType` now classifies IEI-bearing fields by declared presence:
`Optional` and `Conditional` are separate classification slices and both join
the canonical IEI index; mandatory IEI occurrences are rejected at Load with
the existing `UNSUPPORTED_FORMAT` code, before any MessageType is returned.
Every wire-positioned field now needs an explicit unique `encoding_order`.
See [round1-1-mandatory-iei.md](round1-1-mandatory-iei.md).

### D-02 / D-03 / wrapper / D-06 decisions

- [decision-d02-bit-coordinates.md](decision-d02-bit-coordinates.md)
- [decision-d03-wire-role.md](decision-d03-wire-role.md)
- [decision-wrapper-dispatch-role.md](decision-wrapper-dispatch-role.md)
- [decision-d06-cross-message-reference.md](decision-d06-cross-message-reference.md)

These are decision proposals; the public `nascodec.v1` contract was not
changed. In particular, `bit_octet` origin wording, explicit Wire Role and
dispatch-role metadata were **not** added to the contract.

### Cross-message runtime behavior

COUNT and LENGTH_DERIVATION runtime field-reference checks now reject any
explicit reference to another message with `UNSUPPORTED_RULE`; no full-name
lookup or same-name fallback is performed. No cross-message runtime resolution
was implemented. D-06 recommends a typed immutable EvaluationContext and an
explicit Field Path design before any such implementation.

## 3. Complete-descriptor evidence

Descriptor identity:

| Item | Value |
|---|---|
| SHA-256 | `6d965cb63a6ca289595fd124e7a8e3f0dda45fc00dd3b28ff831c44e6fa836f1` |
| Bytes | 1,237,115 |
| Schema version | `2.2.0` |
| Rule registry version | `5` |
| Rules | 833 |
| Messages | 58 (57 dispatchable + 1 wrapper) |
| Top-level NAS message fields with `(nas)` | 670 |
| Mandatory non-IEI fields | 304 (234 header + 70 mandatory part) |
| Optional IEI / conditional IEI / decoder-only | 362 / 3 / 1 |
| Mandatory IEI fields | 0 |
| Optional/conditional non-IEI fields | 0 |
| Mandatory/optional interleaving messages | 0 |
| Missing or duplicate wire `encoding_order` | 0 / 0 |
| Wire fields with explicit bit coordinates | 102 (39 messages) |
| Shared-octet groups | 51 (38 header + 13 mandatory) |
| Selector offsets | octet 2: 37; octet 3: 20 |

Load result: **PASS** with default `LoadOptions{}`. The full-descriptor tests
also assert the classification counts, D-02 coordinate examples and the
AuthenticationRequest spot check.

AuthenticationRequest spot check:

- vector: `7e00560b020102`;
- decoded message type: `0x56`;
- `ng_ksi.nas_key_set_identifier = 3`, `ng_ksi.tsc = true`;
- `spare_half_octet_2 = 0`;
- `abba.value = 0102`;
- Decode → Encode is byte-identical.

The spot check is intentionally narrow and is specification-derived. It is
**not** a full 5GMM/5GSM Decode/Encode result and is not a C-oracle
comparison.

## 4. Test evidence

Environment: Go `go1.26.6 windows/amd64`; `GOWORK=off` was set because the
parent workspace `go.work` does not include this module. The repository's
`go.mod` was not changed.

Commands run from the repository root:

```powershell
$env:GOWORK = 'off'
go test -count=1 ./...
# exit 0: ok github.com/odango-chan/nas-codec

go test -count=1 -race ./...
# exit 0: ok github.com/odango-chan/nas-codec

go vet ./...
# exit 0 (no output)

gofmt -l .
# exit 0 (no files listed)
```

Full external descriptor:

```powershell
$env:GOWORK = 'off'
$env:NAS_CODEC_FULL_DESCRIPTOR = 'C:\Users\z00587616\Documents\ConnectionAgent\_nas-codec-phase2a-audit-20261216\_work\verify-pr42-8925690\ca-schemas\packages\ca\protocol\nas\v1\evidence\nas_schema.descriptor.pb'
go test -count=1 -run '^TestFullDescriptor' -v ./...
# exit 0:
# --- PASS: TestFullDescriptorLoadFromEnvironment
# --- PASS: TestFullDescriptorAuthenticationRequestSpotCheck
```

NewNAS example:

- the example descriptor was regenerated with the pinned libprotoc 37.0 after
  the example-local registry declaration changed to v5;
- `go test -count=1 -run '^TestNewNASExample' -v .` passed the UL/DL
  round-trip, negative, optional-AP-container and zero-length payload cases;
- the example registry is example-local v5. Its source NewNAS registry
  snapshot was generation 6 and it is not part of the CA-wide 833-rule v5
  registry. The eight payloads were validated against the v5 rule vocabulary
  and the example tests. See
  [round1-1-registry-v5-only.md](round1-1-registry-v5-only.md).

New Round 1.1 tests include:

- `TestRegistryV5Only`
- `TestMandatoryIEIClassificationIsFailClosed`
- `TestConditionalIEIClassification`
- `TestWireOrderMustBeExplicitAndUnique`
- `TestCrossMessageCountReferenceFailsClosed`
- `TestCrossMessageLengthDerivationFailsClosed`
- `TestCrossMessageConditionReferenceFailsClosed`
- `TestWrapperBytesAreNotPlainDispatch`

The full-descriptor assertions in `TestFullDescriptorLoadFromEnvironment`
cover the new classification and coordinate checks when
`NAS_CODEC_FULL_DESCRIPTOR` is supplied.

## 5. CI versus external descriptor acceptance

The external descriptor acceptance is a **local, environment-gated** run. The
descriptor is not in the repository and is not available to GitHub CI. CI does
not run the external-descriptor tests or any C-oracle.

GitHub CI runs the ordinary Go gates and generates the NewNAS example
descriptor from the committed example schema. The Go workflow triggered by the
Round 1.1 code/fixtures/tests commit `5921219` and the initial report commit
`a5397f8` completed with conclusion `success`:

- run `49751277687` (push): success;
- run `49751287247` (pull_request): success;
- URLs: <https://github.com/odango-chan/nas-codec/actions/runs/49751277687>
  and <https://github.com/odango-chan/nas-codec/actions/runs/49751287247>.

This report's CI-result note is a documentation-only follow-up commit; it does
not change the tested code or external-descriptor path. Local PASS results
above must not be read as CI execution of the external descriptor.

## 6. Remaining issues

1. **Full NAS Decode/Encode is still not claimed.** Only Load, framing tests,
   one narrow AuthenticationRequest spot check and the NewNAS example were
   executed. The full rule interpreter and full message vectors remain future
   work.
2. **Mandatory IEI codec is not implemented.** It is rejected at Load this
   round. Future implementation must check the expected IEI and deterministic
   mandatory order.
3. **D-02 origin semantics are not yet Owner-confirmed.** The engine uses
   top-level NAS-message origin and IE value-part origin. The contract comment
   for `bit_octet` is unclear for top-level fields; a comment-only clarification
   is proposed and not applied.
4. **D-03 needs no explicit Wire Role for the current descriptor**, but the
   contract has no distinct role for spare half-octet fields. The formal schema
   also lacks fixed-zero range metadata for those spare fields; that validation
   gap remains.
5. **Wrapper dispatch semantics remain the implicit zero sentinel.** Option B
   (explicit dispatch role/message kind) is recommended for the future but not
   implemented. Plain-frame handling remains the caller's responsibility; the
   engine cannot detect a protected outer frame without schema/API support.
6. **D-06 cross-message resolution remains unsupported.** 70 cross-message
   owner usages across 56 rules (55 conditional, one COUNT) exist in the formal
   descriptor. No API or contract expansion was made. The proposed typed
   EvaluationContext and explicit Field Path require independent design review.
7. **NewNAS registry provenance is an example-local v5 declaration**, while the
   NewNAS source registry snapshot is generation 6 and the CA-wide v5 registry
   does not contain those eight rules. This is documented; if Owner requires
   strict registry-content provenance, the example needs an explicit decision.
8. **The public contract was not changed.** D-02, explicit Wire Role, wrapper
   dispatch role and D-06 are proposals awaiting Owner/reviewer input.
9. **CI scope limitation:** external descriptor acceptance and the full
   descriptor tests remain local-only; GitHub CI does not set
   `NAS_CODEC_FULL_DESCRIPTOR`.

## 7. Review status

This round is ready for the next independent ChatGPT code review and then
independent integration review. It is not a final acceptance, approval,
merge, Ready transition, tag or release. The PR remains OPEN / Draft.
