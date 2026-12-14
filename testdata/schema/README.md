# Synthetic test schema

Everything in this directory is **original, synthetic, non-normative test
material**. It exists to exercise the generic engine:

- two invented messages (EPD `0x7E`, message types `0xE1` and `0xE2`);
- ten invented information elements covering V, TV, type 1 TV, TLV, TLV-E, bit
  fields, fixed spare bits, value ranges, a counted repeated list, a
  sibling-discriminator oneof with a derived length, a delegated payload, an
  `EXECUTABLE_WITH_CONTEXT` condition, a direction condition, an alternate IEI,
  an `INCOMPLETE` rule and an unimplemented rule kind;
- an invented rule registry declared in the schema file's `(nas_file)` option.

It is not a 3GPP schema. It must not be presented as NAS protocol conformance
evidence, and no real NAS message, capture or restricted schema is derived from
it or bundled with it.

`example.descriptor.pb` is the `FileDescriptorSet` compiled from
`example.proto` with `--include_imports` (libprotoc 37.0) by
`scripts/gen-test-fixture.sh`. The descriptor set contains three files:

1. `testdata/schema/example.proto` — the synthetic schema;
2. `nascodec/v1/nas_options.proto` — the public options contract;
3. `google/protobuf/descriptor.proto` — third-party import, see
   [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md).

Regenerate with `scripts/gen-test-fixture.sh`.
