# nas-codec

A Go library for descriptor-driven 5GS NAS encoding and decoding.

## Status

The repository is initialized. The codec implementation has not been migrated into this repository yet. No protocol conformance or stable API is claimed.

## Design

- Accept caller-supplied Protocol Buffers `FileDescriptorSet` data with NAS wire-format custom options.
- Decode supported unprotected 5GS NAS messages into dynamic Protocol Buffers messages.
- Encode supported Protocol Buffers messages into 5GS NAS wire bytes.
- Validate metadata, field layouts, conditions, and supported rule semantics explicitly.
- Reject unsupported or malformed inputs instead of silently guessing.

The library does not bundle any 3GPP specifications, normative source documents, copyrighted schemas, or third-party captured traffic. Users provide schemas and vectors for which they have appropriate rights.

This is a library, not a network service, CLI, protocol stack, or security processor.

## Getting started

The public API and examples will be documented after the existing engine is migrated and validated. This scaffold intentionally contains no placeholder decoder or misleading sample output.

## License

This repository scaffold is released under the [BSD Zero Clause License (0BSD)](LICENSE). The license of this repository does not automatically relicense external specifications, schemas, fixtures, or third-party code.
