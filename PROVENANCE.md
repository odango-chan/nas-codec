# Provenance and rights

This repository is the migration of a generic, descriptor-driven 5GS NAS codec
engine that was developed and validated in other repositories of the same
project. This file records what was migrated, from where, under which rights
basis, and what was deliberately **not** migrated.

It is an engineering provenance record. It is not legal advice.

Phase 2-B (`feat/phase2b-loader-registry-20261216`) adds original Loader work
over the migrated engine: native registry v5 only, explicit `NasWireRole`
loading, dual-origin coordinate validation, explicit generic security-envelope
metadata, rule-reference validation and the corresponding tests. It adds no
3GPP specification text, no full schema, no captured traffic and no security
implementation. The `nascodec.v1` package and registry v5 remain unchanged.

Phase 2-C (`feat/phase2c-generic-wire-20261217`) adds generic wire paths for
type-only IEs and top-level repeated IE occurrences, an original synthetic
wire fixture, and a public-source vector manifest. It does not import a NAS
runtime, a full schema, a packet capture or a security implementation. The
vector manifest keeps third-party raw NAS octets under their original source
and license attribution; the repository's 0BSD license does not relicense that
data.

## Summary

| Material | Source | Rights basis | Migrated |
|---|---|---|---|
| Generic codec engine (`protocol/nasengine`) | `odango-chan/ca-client-tools`, PR #62, head `e3507b51274b94258cb7bbfb4a6511f6165a3b9b` | Original work by the copyright holder; relicensed here under 0BSD | Yes, adapted |
| Multi-message genericity probe | `odango-chan/ca-client-tools`, PR #63, head `8e8a5bf51ac5178b98f3aa9d9d0c9dcc6874c379` | Original work by the copyright holder; relicensed here under 0BSD | Technique only, re-implemented against the synthetic fixture |
| Custom options vocabulary | `odango-chan/ca-schemas`, PR #41, head `8972b905cb92c94d18e2f8cca81d332c867b244c`, file `packages/ca/protocol/nas/v1/nas_options.proto`, vocabulary portion only | Original expression by the copyright holder, with factual 3GPP references; relicensed here under 0BSD | Yes, renamed to `nascodec.v1`, registry instance removed |
| Full 3GPP NAS message/IE schemas, CA-wide rule registry, full descriptor artifacts, golden vectors, NAS runtime helpers, OpenAMSM oracle tool, Free5GC mapping, generated Python | Same source PRs / branches | Rights unresolved; the full schema package and derived artifacts remain excluded | **No** |
| NewNAS v0.5 vendor-specific Draft schema and one UERANSIM implementation-output vector | `odango-chan/ca-schemas` branch `feat/newnas-real-vector-schema-20261215` at `b29c833f08218cb7d8f8616739a103a0f014f582`; UERANSIM handoff §9.5 | Original project-owner work; explicitly authorized by the owner for this public example on 2026-12-15; no 3GPP specification text is copied | Yes, example-only |

## Source detail

### Engine code

- Repository: `https://github.com/odango-chan/ca-client-tools`
- Pull request: #62, branch `feat/issue-60-nas-codec-engine-phase-b-20261214`
- Head commit: `e3507b51274b94258cb7bbfb4a6511f6165a3b9b`
- Files: `protocol/nasengine/{schema,metadata,message,wire,condition,decode,encode,errors}.go`,
  tests `engine_test.go`, `review_remediation_test.go`, `wire_test.go`
- Authorship: committed by the same project owner through
  `odango-chan` / `sangachy` identities. The package contains no third-party
  source; it imports only the Go standard library and
  `google.golang.org/protobuf`.

Migration changes:

- moved to the module root and renamed `package nasengine` -> `package nascodec`;
- renamed the option namespace `ca.protocol.nas.v1` -> `nascodec.v1` in the
  extension lookups;
- removed the pinned CA descriptor SHA-256, the pinned CA schema version and the
  CA rule-registry version default; replaced them with optional caller-supplied
  digest/version gates and the contract registry version;
- removed project-specific package comments, error wording and test material;
- fixed a latent lazy-cache data race so a loaded `Schema` is genuinely
  immutable and concurrency-safe;
- replaced the engine tests (which depended on an external, restricted schema)
  with an independent regression suite against an original synthetic schema.

`ca-client-tools` declares no repository-wide license file at the migration
head. The copyright holder is the author of this migration and grants the
migrated code under 0BSD in this repository.

Round 1 (2026-12-16) adds generic registry-v5 acceptance, mandatory non-IEI
LV/LV-E framing, shared half-octet header placement, and non-dispatchable
wrapper classification. It does not migrate the CA full schema, its descriptor,
its rule registry data, or any restricted 3GPP-derived artifact into this
repository. The full descriptor is loaded only from an external path in an
environment-gated test. The new committed test descriptor is built from the
original synthetic `testdata/schema/framing.proto`.

Round 1.1 (2026-12-16) makes registry v5 the only accepted generation (registry
v1 compatibility is removed), rejects Mandatory IEI occurrences at Load instead
of classifying them as optional IEs, separates optional and conditional IEI
classification, and moves the committed synthetic fixtures and the example-local
NewNAS registry declaration to v5. The NewNAS redeclaration is superseded by
Round 1.2: the example is a source fixture extracted from generation 6 and is
not a supported engine schema. Round 1.1 did not change the public
`nascodec.v1` contract or migrate any restricted CA schema artifact.

Round 1.2 (2026-12-16) restores the NewNAS source fixture's true registry
generation (6), records its independent source rule digests and extracted-subset
identity, retains the schema, vectors and expected results as future
cross-validation material, and verifies that the v5-only engine rejects the
fixture at Load with `UNSUPPORTED_REGISTRY_VERSION`. It does not change the
public `nascodec.v1` contract, the engine's `{5}` support set, or any other
repository.

### Genericity probe

- Repository: `https://github.com/odango-chan/ca-client-tools`
- Pull request: #63, branch `review/nas-descriptor-multi-message-probe-20261214`
- Head commit: `8e8a5bf51ac5178b98f3aa9d9d0c9dcc6874c379`
- File: `protocol/nasengine/descriptor_multi_message_probe_test.go`

The probe proved that a second message could be added to a descriptor set
without engine changes. The original probe depended on the restricted CA
descriptor set, so it could not be migrated verbatim. Its technique is
re-implemented in `genericity_test.go` against the synthetic fixture: a third
message is derived from the fixture's Beta message at run time, through the same
descriptor-option representation that `protoc` produces.

### Custom options vocabulary

- Repository: `https://github.com/odango-chan/ca-schemas`
- Pull request: #41, branch `feat/nas-qos-flow-bitrate-presence-20261214`
- Head commit: `8972b905cb92c94d18e2f8cca81d332c867b244c`
- File: `packages/ca/protocol/nas/v1/nas_options.proto`

Only the vocabulary portion of that file was migrated:

- the enums and messages that describe wire facts (IE formats, categories,
  presence, repetition, length indicators, discriminators, condition trees,
  layouts, placement, counts, length derivation, consistency, delegation,
  metadata messages and rule payloads);
- the `extend google.protobuf.*Options` declarations.

Not migrated from that file: the embedded `(nas_file)` rule registry instance
(101 rules with 3GPP-derived summaries, clause references and structured
payloads for a specific NAS schema), the schema identity, and the NAS schema
version. Those are schema data of the restricted NAS package, not contract
vocabulary. The contract therefore contains no rules; a schema author declares
their own.

Why this is publishable here:

- `ca-schemas` has no blanket license and its NAS package keeps
  `rights_status: review-required`; that status applies to the NAS schema and its
  derived artifacts, which are not copied here.
- The custom-options vocabulary was independently assessed in that repository's
  rights analysis as original project expression plus short factual metadata
  (enum code points, bit coordinates, clause citations). Those facts are not
  copied specification text, and the expression is authored by this project's
  copyright holder, who relicenses it here under 0BSD.
- Comments in the migrated contract may cite 3GPP clause and table numbers as
  factual references. No specification prose, table extract or figure is
  reproduced.


### NewNAS example schema and vector

- The example is included under explicit project-owner instruction dated
  2026-12-15. The authorization is limited to the public example in
  `examples/newnas`; it does not authorize raw pcap captures, subscriber
  identifiers, keys, the full CA NAS registry or 3GPP specification text.
- Source repository: `odango-chan/ca-schemas`; source branch:
  `feat/newnas-real-vector-schema-20261215`; source commit:
  `b29c833f08218cb7d8f8616739a103a0f014f582`.
- `nas_newnas.proto` is based on
  `packages/ca/protocol/nas/v1/nas_newnas.proto` (source blob
  `bc47ab713f127986477ccb962677c5d18ed218ca`). Two schema-compatibility
  corrections and one explicit value-boundary guard are applied:
  1. The source import of `nas_5gmm_common.proto` is replaced with the
     example-local `nas_newnas_common.proto`, which extracts only the
     `ExtendedProtocolDiscriminator` enum from source `nas_5gsm_common.proto`.
  2. Redundant `bit_octet`, `bit_msb` and `bit_width` coordinates are
     removed from the four full-octet V-framed header fields in each UL/DL
     message. Their sequential V framing and one-octet widths remain unchanged.
  3. Both UL and DL AP Container occurrence fields declare
     `value_min_octets: 10`. The bound applies to the IE value after removing
     the IEI and two-octet length indicator: one Entry has a four-octet
     type/length header and a six-octet fixed body. The IE itself remains
     optional; the unresolved presence requirement, maximum and empty
     application-payload legality remain open under OI-01/OI-07/OI-05.
- `nas_newnas_common.proto` contains only the `ExtendedProtocolDiscriminator`
  enum extracted from source `nas_5gsm_common.proto` (source blob
  `84245f49f0a8b0cf03f690d63817e9b6c018f10a`). Other 5GSM common enums are
  deliberately excluded.
- `nas_newnas_rules.proto` contains only the eight `R-NEWNAS-*` structured
  rule payloads extracted from the source
  `nas_rules.proto` (source blob
  `d86664687e408a6f127ccb673871c2a47c0e1112`). The source registry generation
  at that snapshot is version 6 and contains 496 rules. The example is an
  extracted eight-rule subset, not a complete generation-6 registry. It
  declares generation 6, its true source generation, and is not a new formal
  registry generation. The engine supports generation 5 only, so it rejects
  this source fixture at Load with `UNSUPPORTED_REGISTRY_VERSION`;
  Decode/Encode are not run. The rules are not part of the CA-wide v5 registry,
  and the full registry is not bundled. The per-rule source and documentation-
  adjusted payload digests are recorded in `examples/newnas/provenance.json`.
  The only example-local rule delta is the documentation-only zero-length
  Application Payload clarification on `R-NEWNAS-APPLICATION-PAYLOAD`; its
  structured payload is unchanged from the source.
- The public options contract is the existing repository file
  `contracts/nascodec/v1/nas_options.proto` (blob
  `980ac6ee2d41fd0dc58e201324fed2cbfd9683b2`).
- The only implementation-output vector in
  `examples/newnas/testdata/real-vectors.json` is the actual UL Cooperation
  output from the UERANSIM 3.2.6 NAS-library self-test, recorded in the project
  implementation handoff `粘贴的文本 (1)(20261215-014439).txt`, §9.5:
  `7E00E10271000F0100000B01000102000068656C6C6F`. It is a plain
  implementation-output vector with a dummy `hello` payload, not a pcap
  capture.
- A separate regression test also uses the documented DL AP Container example
  from the same handoff's Appendix B.2:
  `7E00E20271000C100000080100010200004F4B`. This is a documented example,
  not a capture or implementation-output vector, and is not added to the
  implementation-output vector manifest.
- The handoff names additional pcap and JSON vector artifacts, but those files
  were not present in the accessible source repository or file library during
  this change. They are not fabricated, reconstructed from field tables or
  bundled. The example descriptor is generated at test time and is not
  committed.

### Phase 2-C public-source test vectors

- `testdata/vectors/phase2c.json` retains raw NAS octets from two independent
  public implementations; it does not copy implementation source.
- `free5gc/nas`, revision `ff5ea67383b7b5841247aab712889890b4c67d55`, is
  Apache-2.0. The entries come from named seeds under
  `testdata/fuzz/FuzzGmmMessageDecode` and
  `testdata/fuzz/FuzzGsmMessageDecode`. The source paths, required caller
  context, expected message names and deliberately rejected errors are recorded
  per entry.
- `aligungr/UERANSIM`, revision `e22e057c6c460ccc5df0d8604b53f1e2dc0890c2`, is
  AGPL-3.0-only. The entries are raw plain-NAS octets assembled from the public
  expectations in `test/lib/nas/encode.cpp`, including malformed and duplicate
  cases. No UERANSIM source file is copied.
- The manifest records the complete ca-schemas descriptor identity it is tested
  against. The descriptor itself is not bundled. The source projects' licenses
  continue to apply to their test data; the repository's 0BSD license does not
  relicense it.

## Deliberately not migrated

The following materials are **not** in this repository. Their rights are
unresolved, or they are project-specific rather than part of a neutral engine.

| Material | Why it is excluded |
|---|---|
| Remaining 3GPP TS 24.501 NAS schema protos (`nas_5gsm.proto`, `nas_5gmm.proto`, `nas_5gsm_ies.proto`, `nas_5gmm_ies.proto`, etc.) | Restricted full schema package; `rights_status: review-required`; no relicensing authorization. Only the `ExtendedProtocolDiscriminator` enum required by NewNAS is extracted into an example-local dependency; the rest of the 5GSM common schema is excluded. |
| Full CA `evidence/nas_schema.descriptor.pb` and descriptor identity records | Compiled artifact of the full restricted schema; not redistributed. The NewNAS example descriptor is generated from its example-local schema at test time and is not committed. |
| Full CA embedded rule registry / `conditional-rules.json` / full-schema evidence JSON / generated Python | Derived from the restricted schema and 3GPP tables; not cleared. Only the eight NewNAS rules needed by the example are included in an extracted source fixture declaring the source generation 6; generation 6 is not supported by the engine. |
| Other 3GPP golden NAS wire vectors and raw packet captures beyond `testdata/corpus/samples.csv` | Tied to the restricted schema and external implementation/oracle provenance; not cleared for public redistribution. No raw pcap is included. The NewNAS example includes only the one UERANSIM output vector documented above. |
| `tools/nas5gsm-oracle` (C oracle, shell runner) and its data | Third-party-derived test material; not needed by the generic engine. |
| `protocol/nas5gsm` and `protocol/codec` packages | Project-specific 5GSM classifier/projection code, not the generic DescriptorSet-driven engine. |
| Free5GC mapping files and Free5GC runtime references | Third-party identifiers and a NAS runtime dependency outside this library's scope. |
| Engine tests and the descriptor-provisioning script/workflow | They depend on the restricted descriptor artifact; replaced by the synthetic regression suite and a self-contained CI. |

Because of these exclusions, the generic regression suite remains an
**independent regression for the codec engine**, not a 3GPP conformance suite.
The repository also contains one vendor-specific NewNAS Draft example, one
actual UERANSIM implementation-output vector, one documented DL example, the
Phase 2-C public-source manifest described above, and the separately recorded
R4 sample table at `testdata/corpus/samples.csv`. Apart from that restored
sample table, it contains no 3GPP standard NAS schema, raw packet capture,
subscriber data, security material or specification text; the NewNAS example
is not protocol-conformance evidence and is rejected by the v5-only engine at
Load.

### Restored R4 sample table

- `testdata/corpus/samples.csv` is the 408-row raw sample table restored by
  commit `0a3e28b3d92108b2feec33965a09a80a724392b8`, SHA-256
  `4463ecfe22174d92178b828a645d101f1d467449f9713db0fdba5c03c867b8cb`.
- Its 408 rows come from OxiRush (238), free5gc (151), and hzane (19). The
  fixed upstream commits and licenses are recorded in
  [`testdata/corpus/README.md`](testdata/corpus/README.md) and
  [`testdata/corpus/manifest.json`](testdata/corpus/manifest.json).
- The file was extracted by the Owner from the private
  `NAS_Corpus_Archive_20261217.zip`; it is restored original data, not a
  regenerated or filtered corpus. The archive itself is not committed.
- The repository's 0BSD license does not relicense the third-party sample
  bytes. OxiRush and free5gc are Apache-2.0 sources; hzane is GPL-3.0. The
  redistribution clearance note in Issue #39 remains open, so inclusion here
  is not a claim that hzane redistribution has been cleared.
- `contexts.csv` (848 rows, SHA-256
  `0a4aad9eb51b921a16304d626593db8eaf368366d5e4a807a2fd8d2cbddc6f95`) was
  not in the archive and is not present. Its context trials remain `NOT_RUN`;
  no generated contexts are substituted.

## Third-party material in this repository

- `google.golang.org/protobuf` is a runtime dependency (BSD-3-Clause). See
  [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
- The committed fixture descriptor sets embed the `FileDescriptorProto` of
  `google/protobuf/descriptor.proto` because they are compiled with
  `--include_imports`; the engine resolves it from the set. That file is
  third-party material under the Protocol Buffers license, recorded in
  [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
- `protoc` is used as a build-time tool to generate the committed synthetic
  fixture descriptor and the NewNAS example descriptor generated in CI. The
  compiler is not redistributed here.
- `testdata/vectors/phase2c.json` contains raw NAS octets from free5gc/nas
  (Apache-2.0) and UERANSIM (AGPL-3.0-only). Their source revisions, paths and
  licenses are recorded in the manifest and in
  `testdata/vectors/README.md`; the repository does not relicense this data.
- `testdata/corpus/samples.csv` contains restored raw NAS octets from OxiRush
  (Apache-2.0), free5gc (Apache-2.0), and hzane (GPL-3.0). The row counts,
  source pins, integrity checks and license boundary are recorded in
  `testdata/corpus/README.md` and `testdata/corpus/manifest.json`; the
  repository does not relicense this data.

## Verification performed for the migration

- The generic engine and public options contract remain neutral. Project-specific
  schema package names and NewNAS rule references are confined to
  `examples/newnas`; the engine does not reference or depend on them.
- `go.mod` requires only `google.golang.org/protobuf`.
- The committed descriptor set contains only the synthetic schema file, the
  `nascodec/v1/nas_options.proto` contract and
  `google/protobuf/descriptor.proto`.
- The NewNAS example descriptor is generated in CI from the example-local
  `.proto` files and is not committed.
- The Phase 2-C vector test is environment-gated on the external ca-schemas
  descriptor and reports skip when it is absent. A skipped vector run is not
  reported as a codec pass.
- No full 3GPP NAS message/IE schema or complete CA descriptor, 3GPP golden vector, oracle,
  evidence bundle or raw pcap is present. The only protocol-specific materials
  are the NewNAS Draft example, its example-local rule subset and the single
  UERANSIM implementation-output vector documented above.
- The migration baseline passed `go build ./...`, `go test ./...`,
  `go vet ./...` and `go test -race ./...`. The NewNAS example adds
  CI-generated descriptor provenance validation and expected v5-only rejection
  checks, and is verified by this branch's CI.
