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

All committed fixture schemas use rule-registry version 5, the only generation
the engine accepts.

`example.descriptor.pb` is the `FileDescriptorSet` compiled from
`example.proto` with `--include_imports` (libprotoc 37.0) by
`scripts/gen-test-fixture.sh`. The descriptor set contains three files:

1. `testdata/schema/example.proto` — the synthetic schema;
2. `nascodec/v1/nas_options.proto` — the public options contract;
3. `google/protobuf/descriptor.proto` — third-party import, see
   [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md).

Regenerate with `scripts/gen-test-fixture.sh`.

## Framing fixture (round 1)

`framing.proto` is a second **original, synthetic, non-normative** schema. It
uses registry version 5 and exercises the round-1 framing additions:

- a mandatory header whose two half-octet fields share one octet, in both
  low-then-high and high-then-low declaration order;
- a mandatory non-IEI imperative part after the selector: message-typed `V`
  fields (including two half-octet values sharing one octet and one full-octet
  value) followed by `LV` and `LV-E` fields;
- a non-dispatchable wrapper with no message-type selector and no message type;
- spare-half fields whose allowed numeric range comes from field metadata.

`framing.descriptor.pb` is compiled from `framing.proto` with the same pinned
toolchain by `scripts/gen-framing-fixture.sh`. It contains only the synthetic
schema, the public contract and `google/protobuf/descriptor.proto`. It is not a
3GPP schema and is not derived from the CA full DescriptorSet.
