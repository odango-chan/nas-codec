# Round 1.2 — Registry Version Semantics Remediation

Date: 2026-12-16 (Asia/Shanghai)
PR: `odango-chan/nas-codec` #5, branch
`feat/full-nas-schema-load-20261216`
Baseline head: `076da176e485897c0fe08c5adfa8fca5fb81cbbf`
Fix commit: `ca8e507523a90d841f39b8d741f2f155b7e7bae0`
Status: incremental commits on the original branch; PR remains OPEN / Draft.
**This report does not declare Owner acceptance, approval, merge readiness, or
final protocol support.**

## 1. Scope

This round addresses the single P1 finding from the Round 1.1 independent and
integration reviews: the NewNAS example declared eight rules extracted from
source registry generation 6 as a formal registry generation 5. The engine's
Registry-v5-only constraint, the public contract, and the Round 1.1 engine
implementation are unchanged.

No public Protobuf field, custom option, contract version, registry compatibility
matrix, payload-version negotiation, registry downgrade/conversion, NewNAS
engine branch, Full NAS Decode/Encode feature, or Free5GC/YAML schema dependency
was added.

## 2. Source evidence

Source registry: `odango-chan/ca-schemas`,
`feat/newnas-real-vector-schema-20261215` at
`b29c833f08218cb7d8f8616739a103a0f014f582`:

| Item | Verified value |
|---|---|
| Registry version | 6 |
| Registry rules | 496 |
| `R-NEWNAS-*` top-level rule definitions | 8 |
| Source path | `packages/ca/protocol/nas/v1/nas_rules.proto` |
| Git blob SHA-1 | `d86664687e408a6f127ccb673871c2a47c0e1112` |
| Source file SHA-256 | `ab9b87ab22d02fc6216e0ebead43d3d63e44cfaf7277acd838d215bb7c189fae` |

Formal CA registry: `odango-chan/ca-schemas` at
`c6ddb7faee607df9fa16e43f9775f3167ef3e0d1`:

| Item | Verified value |
|---|---|
| Registry version | 5 |
| Registry rules | 833 |
| `R-NEWNAS-*` top-level rule definitions | 0 |
| Source file SHA-256 | `c4892a1b14ddd5f3c10a370849d61374f811f8daedae6168cf175837fac1946d` |

The eight extracted rule IDs are:

- `R-NEWNAS-UL-CAPABILITY-IE-ALLOWED`
- `R-NEWNAS-UL-AP-CONTAINER-IE-ALLOWED`
- `R-NEWNAS-DL-NETWORK-CAPABILITY-IE-ALLOWED`
- `R-NEWNAS-DL-AP-CONTAINER-IE-ALLOWED`
- `R-NEWNAS-AP-CONTAINER-LAYOUT`
- `R-NEWNAS-AP-CONTAINER-ENTRY-LAYOUT`
- `R-NEWNAS-AP-CONTAINER-ENTRY-LENGTH`
- `R-NEWNAS-APPLICATION-PAYLOAD`

The public contract defines `rules_registry_version` as the generation of the
embedded rule registry, changing when rules are added, removed, renamed or
re-kinded. Rule execution capability is a separate axis. The source generation
of these eight rules is therefore 6, not 5.

## 3. Remediation

### 3.1 NewNAS source fixture

- `examples/newnas/schema/nas_newnas_rules.proto` now declares
  `rules_registry_version: 6`.
- The file is identified as an eight-rule extracted subset of a 496-rule source
  registry. It is not described as the complete generation-6 registry, not as a
  new registry generation, and not as the formal CA v5 registry.
- The structured payloads are preserved. A deterministic ProtoBuf comparison
  against the compiled source registry shows seven rules byte-identical after
  canonicalization. `R-NEWNAS-APPLICATION-PAYLOAD` differs only in
  `NasRuleDefinition.summary` and `NasDelegatedRule.note`, the two
  documentation-only fields carrying the earlier owner-approved zero-length
  clarification; its structured payload digest is identical to the source.
- The rule registry and example now use the true source generation 6, so the
  artifact cannot be loaded as a supported v5 schema by accident.
- The generated NewNAS descriptor is still produced by
  `scripts/gen-newnas-fixture.sh` with libprotoc 37.0 and is intentionally not
  committed. The schema, vectors, documented DL example, expected fields and
  source provenance are retained.

### 3.2 Independent provenance baseline

`examples/newnas/provenance.json` now records source repository, commit, path,
blob SHA-1, file SHA-256, source generation (6), source rule count (496),
extracted count (8), extracted IDs, and two pinned per-rule digest maps:

- full `NasRuleDefinition` digest for the source rule;
- structured-payload digest after clearing only `summary` and `delegated.note`.

The digests were computed from the compiled source registry at the pinned
commit, not from the current example. The test file pins the same baseline
constants, so an example change cannot silently redefine its own reference.
The generated descriptor is checked against those constants. No network access
is required by the tests.

### 3.3 Tests

The current NewNAS tests are in `newnas_example_test.go` and do not call `Load`
to obtain a usable schema. The regression mapping is:

| Test | Coverage | Result |
|---|---|---|
| R12-T01 | Schema compilation: pinned protoc and `scripts/gen-newnas-fixture.sh` | PASS |
| R12-T02 | Descriptor generation/shape: `TestNewNASExampleDescriptorGenerated` | PASS |
| R12-T03 | Source generation 6: `TestNewNASExampleRegistryVersionProvenance` | PASS |
| R12-T04 | Eight-rule source/content consistency: `TestNewNASExampleRuleProvenance` | PASS |
| R12-T05 | Default `LoadOptions{}` returns `UNSUPPORTED_REGISTRY_VERSION` | PASS |
| R12-T06 | `SupportedRegistryVersions: []uint32{5}` returns the same code | PASS |
| R12-T07 | Attempted `{6}` force returns the same code | PASS |
| R12-T08 | Mixed `{5, 6}` request returns the same code | PASS |
| R12-T09 | Formal CA v5 complete descriptor `Load` | PASS (external, local) |
| R12-T10 | Existing valid v5 fixture regression | PASS |

R12-T05 through R12-T08 are subtests of
`TestNewNASExampleEngineLoadRejected`. They require the structured
`UNSUPPORTED_REGISTRY_VERSION` code, reject a returned schema, and check that
the error names registry version 6. An arbitrary non-nil error is not accepted.

The tests are skipped only by the pre-existing external-full-descriptor gate
when `NAS_CODEC_FULL_DESCRIPTOR` is not set. The NewNAS v6 conflict tests are
never skipped. NewNAS Decode/Encode is `NOT_RUN`, not reported as PASS.

### 3.4 Generic coverage preservation

The retired NewNAS positive tests had exercised generic engine features that
the v5-only fixture cannot execute. To avoid a coverage regression, a new
original synthetic Registry-v5 fixture,
`testdata/schema/container.proto`, with committed descriptor
`testdata/schema/container.descriptor.pb` and generator
`scripts/gen-container-fixture.sh`, covers:

- an element list terminated by the enclosing container (`CONTAINER_END`);
- nested Entry layouts with a two-octet length field and sibling-discriminated
  oneof variant;
- an optional message-typed IE with a minimum value length;
- a present zero-length opaque payload;
- empty-container rejection and header-only optional-IE behavior;
- an Entry Length crossing the enclosing container boundary.

Its tests are `TestContainerFixtureDecodeEncodeRoundTrip`,
`TestContainerFixtureZeroLengthPayloadPresence`,
`TestContainerFixtureEmptyContainerRejected`,
`TestContainerFixtureOptionalIEWhenAbsent`, and
`TestContainerFixtureRejectsEntryLengthBeyondContainer`. This fixture is
independent test material, not a copy of the eight NewNAS rules.

The superseded NewNAS Decode/Encode tests were removed rather than skipped,
because their premise (a v5-loadable v6 subset) was invalid. Their real vector,
expected values, documented DL bytes and provenance remain under
`examples/newnas`. This is a disclosed replacement of invalid tests, not a
silent deletion of positive coverage.

### 3.5 Documentation

Current README, contract, compatibility, provenance and example documentation
now state:

- CA Registry v5 is SUPPORTED;
- Registry v6 is UNSUPPORTED;
- the NewNAS example is retained as a source fixture;
- NewNAS descriptor generation is SUPPORTED;
- NewNAS Engine Load is an expected `UNSUPPORTED_REGISTRY_VERSION` rejection;
- NewNAS Decode/Encode is NOT_RUN;
- formal NewNAS protocol support is OUT OF SCOPE.

The Round 1 and Round 1.1 reports are retained as historical evidence and carry
Round 1.2 errata notes. No historical evidence was deleted.

## 4. Local regression evidence

Environment: Go `go1.26.6 windows/amd64`; `GOWORK=off`; libprotoc 37.0.

```text
bash scripts/gen-newnas-fixture.sh       PASS (descriptor generated)
bash scripts/gen-container-fixture.sh    PASS (descriptor generated)
go test -count=1 ./...                   PASS
go test -count=1 -race ./...             PASS
go vet ./...                             PASS
gofmt -l .                               PASS (no files)
git diff --check                         PASS
```

Generated descriptor reproducibility:

| Artifact | Before/after SHA-256 |
|---|---|
| NewNAS generated descriptor | `7297a9b7334b8d9192c422d8eb06fe8f4776fc6e8b34ac59833468374d259b79` |
| Synthetic container descriptor | `971e651fb961a84c8b25b123a9b2d247479519d9361d63b713f61964c423fb6a` |

The formal CA v5 complete descriptor was loaded from the external PR #42
verification snapshot. Its side-car identity records the same descriptor digest
and the formal rules source file SHA-256 (`c4892a...`). The descriptor source
commit is `c6ddb7faee607df9fa16e43f9775f3167ef3e0d1`.

| Property | Result |
|---|---|
| Descriptor SHA-256 | `6d965cb63a6ca289595fd124e7a8e3f0dda45fc00dd3b28ff831c44e6fa836f1` |
| Descriptor bytes | 1,237,115 |
| Schema version | 2.2.0 |
| Registry version | 5 |
| Rules | 833 |
| Messages | 58 |
| Dispatchable messages | 57 |
| Security-protected wrappers | 1 |
| Load | PASS |
| AuthenticationRequest narrow spot check | PASS |

The external descriptor acceptance is local and environment-gated. GitHub CI
does not set `NAS_CODEC_FULL_DESCRIPTOR`, so this result is not a CI claim.

## 5. Mutation verification

All mutations were performed in isolated temporary copies. None were committed.

1. **NewNAS source version changed from 6 to 5** (and descriptor regenerated).
   `TestNewNASExampleRegistryVersionProvenance` failed:
   `NewNAS descriptor registry version = 5, want true source generation 6`.
2. **Engine v6 support enabled** by changing the supported set to `{5, 6}`.
   `TestRegistryV5Only` failed:
   `supportedRulesRegistryVersions = [5 6], want [5]`.
3. **NewNAS Load made to fail with an unrelated error** by making the example
   schema versions inconsistent before the registry gate.
   `TestNewNASExampleEngineLoadRejected` failed with:
   `Load error code = INVALID_DESCRIPTOR, want UNSUPPORTED_REGISTRY_VERSION`.

These results show that the provenance test detects the original v5
redeclaration, the v5-only regression detects an attempted engine expansion, and
the Load-rejection tests do not treat unrelated errors as expected rejection.

## 6. CI evidence for the fix commit

The code/test/docs fix commit is
`ca8e507523a90d841f39b8d741f2f155b7e7bae0`.

- push run `49762433201`:
  <https://github.com/odango-chan/nas-codec/actions/runs/49762433201> — success;
- pull_request run `49762444120`:
  <https://github.com/odango-chan/nas-codec/actions/runs/49762444120> — success.

The CI workflow installed libprotoc 37.0, generated the NewNAS descriptor, built,
vetted, checked formatting, ran tests and ran the race tests. The external CA
descriptor acceptance was not part of CI.

This report is added by a separate documentation-only evidence commit. The CI
result for the final evidence head is reported with the delivery; it does not
change the tested code or external-descriptor scope.

## 7. Remaining Owner decisions

The following remain open and are not closed by this round:

- Registry Generation versus Rule Payload Contract Version dual-version model;
- D-02 coordinate final decision;
- Wrapper dispatch model final decision;
- Spare Half-Octet fixed-zero constraint;
- Full NAS Decode/Encode;
- OpenAMSM C-oracle.

## 8. Self-check

**READY_FOR_INDEPENDENT_REVIEW**

This is not Owner acceptance, not merge approval, and not a release statement.
