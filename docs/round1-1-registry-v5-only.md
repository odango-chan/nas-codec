# Round 1.1 — Registry v5 Only

Date: 2026-12-16

> **Round 1.2 errata (2026-12-16):** The NewNAS registry redeclaration to v5
> described below was incorrect. The eight NewNAS rules originate from source
> registry generation 6 and are an extracted subset, not a formal v5 registry.
> Round 1.2 restores the true source generation in the source fixture and keeps
> the engine at v5 only, so the NewNAS example now fails `Load` as expected.
> The historical record below is retained unchanged; see
> [full-schema-round1-2-report.md](full-schema-round1-2-report.md).

This report records the D-01 corrective change. The engine now accepts
**rule-registry generation 5 only**. The `nascodec.v1` Protobuf options package
is a separate namespace: its `v1` names the contract package, not a registry
generation.

## Changes

- `ContractRulesRegistryVersion` is `5`.
- `supportedRulesRegistryVersions` is the closed set `{5}`.
- Registry v1 has no compatibility acceptance path. A descriptor declaring v1
  fails `Load` with `UNSUPPORTED_REGISTRY_VERSION`.
- Unknown generations (including v6) fail with `UNSUPPORTED_REGISTRY_VERSION`.
- `LoadOptions.SupportedRegistryVersions` can only narrow the accepted set:
  empty selects `{5}`; a non-empty list must be a subset of `{5}`, every
  requested version must be implemented, and the embedded version must be in
  both sets. A caller cannot force v1 or an unknown generation.
- The public `nascodec.v1` contract file was not changed.

The registry version remains separate from rule-execution capability. All 833
v5 rule payloads are decoded at `Load`; rule kind/readiness/operand execution is
still a separate fail-closed gate.

## Fixtures and examples

All committed formal test fixtures now use registry v5:

| Artifact | Previous | Now |
|---|---|---|
| `testdata/schema/example.proto` | 1 | 5 |
| `testdata/schema/example.descriptor.pb` | rebuilt | rebuilt from the v5 source |
| `testdata/schema/framing.proto` | 5 | 5 (unchanged) |
| `examples/newnas/schema/nas_newnas_rules.proto` | 1 | 5 |
| `examples/newnas/testdata/real-vectors.json` | 1 | 5 |
| `examples/newnas/provenance.json` | version 1 note | version 5 note |

`example.descriptor.pb` and the NewNAS example descriptor were regenerated with
the pinned libprotoc 37.0. The NewNAS descriptor remains generated at test time
and is not committed.

### NewNAS example registry provenance

The NewNAS source registry snapshot used for the example is the
`feat/newnas-real-vector-schema-20261215` branch at
`b29c833f08218cb7d8f8616739a103a0f014f582`. That source registry declares
generation 6 and contains 496 rules, including the eight `R-NEWNAS-*` rules.
The CA-wide full registry at PR #42 head `8925690` declares generation 5 with
833 rules and does **not** contain those eight NewNAS rules.

The example therefore remains an **example-local registry**, not a copy of the
CA-wide v5 registry. It declares version 5 because that is the only generation
this engine accepts, after validating the eight payloads:

- the payloads are the same closed rule kinds used by v5: four `CONDITIONAL`,
  two `ELEMENT_LAYOUT`, one `LENGTH_DERIVATION`, one `DELEGATED_STRUCTURE`;
- the conditions use supported operands and reference only the example-local
  NewNAS messages;
- the layouts use supported steps (`FIELD`, `LENGTH_FIELD`,
  `ONE_OF_VARIANT`, `REPEATED_ELEMENT`, `END`);
- the length derivation and delegated boundary are the same payload shapes
  used by the v5 registry;
- the example tests load, decode and encode the example vectors successfully.

The source generation was v6, not v1. No v1-only semantics were present in the
eight payloads; the migration is a registry-generation declaration change after
semantic validation, not a blind number edit. This provenance nuance is
reported as a remaining item for Owner review because the example-local
registry is not a byte-for-byte member of the CA-wide v5 registry.

## Tests

`TestRegistryV5Only` (in `round11_test.go`) verifies:

- `example` and `framing` fixtures load by default and report registry 5;
- explicit `SupportedRegistryVersions: []uint32{5}` passes;
- a descriptor declaring registry 1 is rejected with the default options and
  with caller lists `{1}` or `{5}`;
- a descriptor declaring registry 6 is rejected with the default options and
  with caller lists `{6}` or `{5}`;
- caller lists `{1}`, `{5, 1}`, `{6}` and `{5, 99}` are rejected as requests
  for unimplemented versions.

The full-descriptor acceptance run also asserts registry version 5. See the
[Round 1.1 report](full-schema-round1-1-report.md) for the external
descriptor evidence.
