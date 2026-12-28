# Third-party notices

This repository is released under the BSD Zero Clause License (0BSD); see
[LICENSE](LICENSE). The 0BSD license applies to the original code and the
original options contract in this repository. It does not relicense third-party
material, specifications, schemas or data.

## Runtime dependency

### google.golang.org/protobuf

- Project: Protocol Buffers for Go
- Source: https://github.com/protocolbuffers/protobuf-go
- License: BSD 3-Clause "New" or "Revised" License
- Use: Protocol Buffers runtime, descriptor reflection and dynamic messages

## Material embedded in committed test artifacts

### google/protobuf/descriptor.proto

- Project: Protocol Buffers
- Source: https://github.com/protocolbuffers/protobuf
- License: BSD 3-Clause "New" or "Revised" License
- Use: `testdata/schema/example.descriptor.pb` is compiled with
  `--include_imports`, so it embeds the `FileDescriptorProto` of
  `google/protobuf/descriptor.proto`. The engine resolves the descriptors it
  needs from the descriptor set, which is why the import is included.

### Restored NAS R4 sample table

`testdata/corpus/samples.csv` contains restored raw NAS sample rows from three
upstream sources. The repository's 0BSD license does not relicense these
third-party sample bytes.

| Source | Rows | Upstream revision | License |
|---|---:|---|---|
| OxiRush | 238 | `linouxis9/oxirush-nas@6736583957cdc9d2f3feb3bc2d59eb74e58d620d` | Apache-2.0 |
| free5gc | 151 | `free5gc/nas@ff5ea67383b7b5841247aab712889890b4c67d55` | Apache-2.0 |
| hzane | 19 | `hzane/nas-5gs@2b84467b3954a2abdee802984e4f788162b16ca2` | GPL-3.0 |

The file's SHA-256, source paths, row counts and integrity checks are recorded
in `testdata/corpus/README.md` and `testdata/corpus/manifest.json`. The hzane
rows are GPL-3.0 material; the redistribution clearance note in Issue #39
remains open. This notice is not legal advice and does not assert that
clearance has been obtained.

## Build-time tool

### protoc (the Protocol Buffers compiler)

- Source: https://github.com/protocolbuffers/protobuf
- License: BSD 3-Clause "New" or "Revised" License
- Use: generated the committed fixture descriptor set. `protoc` is not
  redistributed in this repository and CI does not require it.

## Out of scope

No 3GPP specification text, restricted NAS schema, generated NAS protocol model
or third-party protocol implementation is bundled in this repository. The
separately documented restored sample table in `testdata/corpus/samples.csv`
is the only bundled restored R4 corpus; see [PROVENANCE.md](PROVENANCE.md).
