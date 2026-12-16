# NewNAS UL/DL Cooperation example (Registry v6 source fixture)

This directory preserves a project-owned **NewNAS 6G UL/DL Cooperation
Protocol v0.5** vendor extension as an example and future cross-validation
source fixture. It is not a supported engine schema.

**Status:** Vendor-specific Draft; not a 3GPP standard. The example is retained,
but the current engine cannot load it and does not claim NewNAS protocol
support.

## Current support status

| Object | Status |
|---|---|
| CA Registry v5 | SUPPORTED |
| Registry v6 | UNSUPPORTED |
| NewNAS Schema Example | RETAINED as a source fixture |
| NewNAS Descriptor Generation | SUPPORTED |
| NewNAS Engine Load | EXPECTED REJECTION: `UNSUPPORTED_REGISTRY_VERSION` |
| NewNAS Decode/Encode | NOT_RUN |
| NewNAS formal protocol support | OUT OF SCOPE |

The source registry snapshot recorded in
[provenance.json](provenance.json) is
`odango-chan/ca-schemas` at
`b29c833f08218cb7d8f8616739a103a0f014f582`. It declares registry generation 6
and contains 496 rules, including the eight `R-NEWNAS-*` rules.

`nas_newnas_rules.proto` is an **extracted eight-rule subset** of that source
registry. It declares generation 6, the true source generation, and is
explicitly not described as:

- the complete generation-6 registry (it has 8 of 496 rules);
- a new formal registry generation;
- the formal CA v5 registry (the CA-wide v5 registry does not contain these
  eight NewNAS rules).

The engine supports registry generation 5 only. It therefore rejects this
source fixture at `Load` with the structured error
`UNSUPPORTED_REGISTRY_VERSION`. This is the intended result, not a skipped
version-conflict test. `LoadOptions` can only narrow the accepted set `{5}`; no
configuration can enable generation 6.

## What is included

- `schema/nas_newnas.proto`: the NewNAS UL/DL message and IE schema from the
  source snapshot recorded in [provenance.json](provenance.json). The example
  corrects one common-type import, removes redundant bit coordinates from the
  eight full-octet V-framed header fields, and adds a 10-octet minimum for a
  present UL/DL AP Container IE so at least one complete Entry is required.
- `schema/nas_newnas_common.proto`: a minimal example-local dependency containing
  only the `ExtendedProtocolDiscriminator` enum used by NewNAS. The source
  NewNAS schema's incorrect common-file import is redirected to this minimal
  dependency.
- `schema/nas_newnas_rules.proto`: the extracted eight-rule source fixture.
  The structured payloads are unchanged from the source registry; the
  `APPLICATION-PAYLOAD` rule has a documentation-only example-local
  clarification for the owner-approved zero-length Application Payload
  semantics.
- `testdata/real-vectors.json`: the actual UERANSIM 3.2.6 NAS-library output
  retained as a source asset. It is not executed through the current engine.

The public options contract is reused from the repository root:
`contracts/nascodec/v1/nas_options.proto`. No `ca-schemas` checkout or runtime
dependency is required.

## Generate the descriptor and run the tests

The descriptor is generated from the same example schema that the current tests
inspect for structure and provenance:

```sh
# Requires the pinned protoc version: libprotoc 37.0
bash scripts/gen-newnas-fixture.sh
go test -count=1 -run '^TestNewNASExample' -v .
```

CI installs the pinned compiler, verifies its SHA-256, generates the descriptor,
and then runs the normal build, vet, test and race-test jobs. The generated
`newnas.descriptor.pb` is intentionally not committed.

## What the current tests prove

The current tests prove only the following source-fixture properties:

- the example schema compiles with the pinned protoc and produces a descriptor
  containing the expected files;
- the descriptor declares registry generation 6 and contains the eight expected
  `R-NEWNAS-*` rule IDs;
- the rule payloads match an independent source baseline derived from the
  source commit (full definitions for seven rules, structured payload equality
  plus the documented documentation-only delta for `APPLICATION-PAYLOAD`);
- `Load` returns `UNSUPPORTED_REGISTRY_VERSION` with default options and with
  caller requests `{5}`, `{6}` and `{5, 6}`;
- the source vector manifest is still present and records generation 6.

The tests do **not** Decode or Encode the NewNAS vector. Those operations are
`NOT_RUN` because the descriptor is rejected at `Load`. The retained vector and
the documented DL example are future cross-validation materials, not current
codec acceptance results.

## Historical Round 1.1 acceptance record (superseded)

Round 1.1 temporarily redeclared the extracted eight-rule registry as version 5
so that the then-current engine could load it. That declaration violated the
registry-generation semantics in the public contract. The Round 1.1 reports and
the source vector assets are retained as historical evidence; their positive
NewNAS engine results are **superseded and must not be cited as current
acceptance**.

For the historical record only, the superseded Round 1.1 tests ran the actual
UERANSIM vector through Load, Decode, field assertions and Encode, checked byte
equality, checked the UL message type, Message ID, AP Container entry type and
length, PTI, payload ID, flags, fragment offset, selected `intent` variant and
opaque payload bytes. A separate superseded test used the documented DL AP
Container example from the handoff's Appendix B.2. Additional superseded
derived tests covered a zero-length Application Payload in both UL and DL, empty
UL/DL AP Container rejection, header-only messages without the optional AP
Container, truncation, and an Entry Length crossing the enclosing container
boundary. Those tests are not part of the current acceptance suite, and the
v5 declaration that made them loadable was incorrect.

The generic engine paths previously exercised through NewNAS (container-end
element lists, nested Entry layouts with a length field and oneof variant,
minimum IE length, and a present zero-length opaque payload) are now covered by
an independent synthetic Registry-v5 fixture in
[`testdata/schema/container.proto`](../../testdata/schema/container.proto).

## Security boundary

`nas-codec` handles **plain, unprotected NAS-PDU bytes**. The included vector
has `SHT=0x00`, as emitted by the UERANSIM NAS-library self-test. In production,
the caller's NAS security layer must verify integrity and decrypt a protected
`SHT=0x02` frame before passing the inner plain NAS-PDU to this codec. The
codec does not implement MAC, SQN, ciphering, integrity protection or security
context handling.

## Scope and limitations

- This is a vendor-specific Draft extension, not a 3GPP 6G or 5G standard.
- It is not a supported engine schema and is not formal NewNAS protocol support.
- The example is not a complete conformance suite and does not claim that all
  NewNAS procedures or open items are resolved.
- The example includes one actual implementation-output vector. Further pcap or
  JSON artifacts named by the handoff were not available and were not fabricated.
- No raw pcap, subscriber identity, key material, secured NAS frame or 3GPP
  specification text is included.

## Provenance

See [provenance.json](provenance.json) for the source repository, commit, source
registry version and rule count, the eight extracted rule IDs, the independent
source content SHA-256 baselines, the declared source-fixture identity, and the
exact vector source.
