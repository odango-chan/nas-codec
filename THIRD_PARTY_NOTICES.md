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

## Build-time tool

### protoc (the Protocol Buffers compiler)

- Source: https://github.com/protocolbuffers/protobuf
- License: BSD 3-Clause "New" or "Revised" License
- Use: generated the committed fixture descriptor set. `protoc` is not
  redistributed in this repository and CI does not require it.

## Out of scope

No 3GPP specification text, restricted NAS schema, generated NAS protocol model,
third-party protocol implementation or captured traffic is bundled in this
repository. See [PROVENANCE.md](PROVENANCE.md).
