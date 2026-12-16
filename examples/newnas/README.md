# NewNAS UL/DL Cooperation example

This directory is a self-contained, schema-driven example for the project-owned
**NewNAS 6G UL/DL Cooperation Protocol v0.5** vendor extension.

**Status:** Vendor-specific Draft; not a 3GPP standard.

## What is included

- `schema/nas_newnas.proto`: the NewNAS UL/DL message and IE schema from the
  source snapshot recorded in [provenance.json](provenance.json). The example
  corrects one common-type import, removes redundant bit coordinates from the
  eight full-octet V-framed header fields, and adds a 10-octet minimum for a
  present UL/DL AP Container IE so at least one complete Entry is required.
- `schema/nas_newnas_common.proto`: a minimal example-local dependency containing
  only the `ExtendedProtocolDiscriminator` enum used by NewNAS. The enum is
  extracted from the source `nas_5gsm_common.proto`; unrelated 5GSM common enums
  are deliberately not copied. The source NewNAS schema's incorrect common-file
  import is redirected to this minimal dependency.
- `schema/nas_newnas_rules.proto`: an example-local registry containing only
  the eight NewNAS rules referenced by `nas_newnas.proto`. The structured rule
  payloads are extracted without semantic changes from the source registry.
  The example-local registry declares version 5, the only generation this
  engine supports; the eight NewNAS rules are not part of the CA-wide v5
  registry.
- `testdata/real-vectors.json`: the actual UERANSIM 3.2.6 NAS-library output
  used by the regression test.

The public options contract is reused from the repository root:
`contracts/nascodec/v1/nas_options.proto`. No `ca-schemas` checkout or runtime
dependency is required.

## Generate the descriptor and run the test

The descriptor is generated from the same example schema that the test exercises;
there is no simplified test-only schema.

```sh
# Requires the pinned protoc version: libprotoc 37.0
bash scripts/gen-newnas-fixture.sh
go test -run '^TestNewNASExample' .
```

CI installs the pinned compiler, verifies its SHA-256, generates the descriptor,
and then runs the normal build, vet, test and race-test jobs. The generated
`newnas.descriptor.pb` is intentionally not committed.

## What the test proves

The test feeds the real UERANSIM output bytes through:

`Load → Decode → field assertions → Encode`

It checks the UL message type, Message ID, AP Container entry type and length,
PTI, payload ID, flags, fragment offset, selected `intent` variant and opaque
payload bytes. The encoded NAS-PDU must be byte-for-byte identical to the input.

A separate test covers the documented DL AP Container example in the handoff's
Appendix B.2 with the same Decode → field assertions → Encode byte-equality
check. It is explicitly a documented example, not an implementation-output
vector or capture.

A positive derived regression case also covers a zero-length Application
Payload in both UL and DL. The payload field remains present with 0 octets,
Entry Length is 6, the complete Entry is 10 octets, and both directions
round-trip byte-for-byte. This does not make an empty AP Container valid.

Negative tests mutate or truncate the real UL vector and verify that empty UL
and DL AP Container values are rejected. An AP Container IE is optional at the
message level, but when present its value must contain at least one complete
Entry (minimum 10 octets). Header-only UL/DL messages remain valid when the
optional AP Container IE is absent. These cases are derived tests, not
additional captured vectors.

## Security boundary

`nas-codec` handles **plain, unprotected NAS-PDU bytes**. The included vector
has `SHT=0x00`, as emitted by the UERANSIM NAS-library self-test. In production,
the caller's NAS security layer must verify integrity and decrypt a protected
`SHT=0x02` frame before passing the inner plain NAS-PDU to this codec. The
codec does not implement MAC, SQN, ciphering, integrity protection or security
context handling.

## Scope and limitations

- This is a vendor-specific Draft extension, not a 3GPP 6G or 5G standard.
- The example is not a complete conformance suite and does not claim that all
  NewNAS procedures or open items are resolved.
- The example includes one actual implementation-output vector. The handoff
  also names pcap and JSON verification artifacts, but those raw artifacts were
  not present in the accessible source repository or file library during this
  change. They are not fabricated, reconstructed from field tables or bundled.
  Add further vectors only from the actual source artifacts, with provenance.
- No raw pcap, subscriber identity, key material, secured NAS frame or 3GPP
  specification text is included.

## Provenance

See [provenance.json](provenance.json) for source commit, source blob SHAs,
the example-local registry extraction and the exact vector source.
