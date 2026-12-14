# Provenance and rights

This repository is the migration of a generic, descriptor-driven 5GS NAS codec
engine that was developed and validated in other repositories of the same
project. This file records what was migrated, from where, under which rights
basis, and what was deliberately **not** migrated.

It is an engineering provenance record. It is not legal advice.

## Summary

| Material | Source | Rights basis | Migrated |
|---|---|---|---|
| Generic codec engine (`protocol/nasengine`) | `odango-chan/ca-client-tools`, PR #62, head `e3507b51274b94258cb7bbfb4a6511f6165a3b9b` | Original work by the copyright holder; relicensed here under 0BSD | Yes, adapted |
| Multi-message genericity probe | `odango-chan/ca-client-tools`, PR #63, head `8e8a5bf51ac5178b98f3aa9d9d0c9dcc6874c379` | Original work by the copyright holder; relicensed here under 0BSD | Technique only, re-implemented against the synthetic fixture |
| Custom options vocabulary | `odango-chan/ca-schemas`, PR #41, head `8972b905cb92c94d18e2f8cca81d332c867b244c`, file `packages/ca/protocol/nas/v1/nas_options.proto`, vocabulary portion only | Original expression by the copyright holder, with factual 3GPP references; relicensed here under 0BSD | Yes, renamed to `nascodec.v1`, registry instance removed |
| NAS message/IE schema, embedded 101-rule registry, descriptor artifact, golden vectors, NAS 5GSM runtime helpers, OpenAMSM oracle tool, Free5GC mapping, generated Python | Same source PRs / branches | `ca-schemas` publishes no blanket license; its NAS package declares `rights_status: review-required`; derived 3GPP material and the OpenAMSM/Free5GC provenance chains are not cleared for relicensing here | **No** |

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

## Deliberately not migrated

The following materials are **not** in this repository. Their rights are
unresolved, or they are project-specific rather than part of a neutral engine.

| Material | Why it is excluded |
|---|---|
| `ca-schemas` NAS schema protos (`nas_5gsm.proto`, `nas_5gsm_common.proto`, `nas_5gsm_ies.proto`) | Restricted schema package; `rights_status: review-required`; no relicensing authorization. The engine does not need any specific NAS schema. |
| `evidence/nas_schema.descriptor.pb` and descriptor identity records | Compiled artifact of the restricted schema; not licensed for redistribution. |
| Embedded rule registry / `conditional-rules.json` / evidence JSON / generated Python | Derived from the restricted schema and 3GPP tables; not cleared. |
| Golden NAS wire vectors (`openAMSMVector`, `simpleVector`, `testdata/nas5gsm/openamsm-oracle/*`) | Tied to the restricted schema and to the OpenAMSM oracle provenance chain; not cleared for public redistribution. |
| `tools/nas5gsm-oracle` (C oracle, shell runner) and its data | Third-party-derived test material; not needed by the generic engine. |
| `protocol/nas5gsm` and `protocol/codec` packages | Project-specific 5GSM classifier/projection code, not the generic DescriptorSet-driven engine. |
| Free5GC mapping files and Free5GC runtime references | Third-party identifiers and a NAS runtime dependency outside this library's scope. |
| Engine tests and the descriptor-provisioning script/workflow | They depend on the restricted descriptor artifact; replaced by the synthetic regression suite and a self-contained CI. |

Because of these exclusions, the migrated regression suite is an **independent
regression for the generic engine**, not a 3GPP conformance suite. The synthetic
fixture in `testdata/schema/example.proto` is original and explicitly
non-normative. No real NAS message, capture or restricted schema is bundled, and
nothing here should be read as protocol-conformance evidence.

## Third-party material in this repository

- `google.golang.org/protobuf` is a runtime dependency (BSD-3-Clause). See
  [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
- The committed fixture descriptor sets embed the `FileDescriptorProto` of
  `google/protobuf/descriptor.proto` because they are compiled with
  `--include_imports`; the engine resolves it from the set. That file is
  third-party material under the Protocol Buffers license, recorded in
  [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
- `protoc` was used as a build-time tool to generate the committed fixture
  descriptor set. It is not redistributed here.

## Verification performed for the migration

- No `ca.protocol`, `ca-schemas`, `ca-client`, `free5gc`, OpenAMSM or other
  project-specific references remain in Go sources or the contract.
- `go.mod` requires only `google.golang.org/protobuf`.
- The committed descriptor set contains only the synthetic schema file, the
  `nascodec/v1/nas_options.proto` contract and
  `google/protobuf/descriptor.proto`.
- No NAS schema, golden vector, oracle, evidence file or restricted descriptor is
  present in the repository tree.
- `go build ./...`, `go test ./...`, `go vet ./...` and `go test -race ./...`
  pass on the migrated tree.
