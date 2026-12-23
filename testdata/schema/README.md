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

All committed synthetic fixture schemas use rule-registry version 5, the only
generation the engine accepts. The NewNAS example under `examples/newnas` is a
Registry-v6 source fixture and is intentionally not supported.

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

## Container fixture (Round 1.2)

`container.proto` is a third **original, synthetic, non-normative** schema. It
uses registry version 5 and preserves generic engine coverage that the
unsupported NewNAS Registry-v6 example can no longer execute:

- a count-less repeated element list terminated by the enclosing value
  (`CONTAINER_END`);
- an Entry element layout with a two-octet length field followed by a
  sibling-discriminator oneof variant;
- an optional message-typed IE with a declared minimum value length;
- a present zero-length opaque payload with a known delegated boundary.

`container.descriptor.pb` is compiled from `container.proto` with the same
pinned toolchain by `scripts/gen-container-fixture.sh`. It contains only the
synthetic schema, the public contract and `google/protobuf/descriptor.proto`.
It is not derived from NewNAS or any 3GPP schema.

## Phase 2-C wire fixture

`wire.proto` is a fourth **original, synthetic, non-normative** schema. It
exercises the Phase 2-C generic wire paths that the full ca-schemas descriptor
does not currently use:

- a type-only (T) optional IE whose value structure is empty;
- a conditional type-only IE gated by caller-supplied context;
- a repeated TLV IE represented by a ProtoBuf list field, with one framed
  occurrence per list element;
- a non-repeatable TLV IE for the duplicate-IEI error;
- malformed TLV, unknown IEI and unknown message-type cases.

`wire.descriptor.pb` is compiled from `wire.proto` with the same pinned
toolchain by `scripts/gen-wire-fixture.sh`. It contains only the synthetic
schema, the public contract and `google/protobuf/descriptor.proto`. It is not
derived from any real NAS message or 3GPP schema.

## Phase 2-D.2-A conditional-presence and consistency fixture

`phase2d2a.proto` is an original, synthetic, non-normative Registry-v5 fixture.
It exercises the four-state conditional-presence matrix for ordinary and
repeated fields, condition binding scopes, missing caller context,
`REPEATED_REQUIRED` regression, `MUTUAL_EXCLUSION` with zero/one/two/three
present fields and `SEQUENCE_PAIRING` with valid single/multiple pairs and the
rejected missing, reversed, non-adjacent and duplicate shapes.
`phase2d2a.descriptor.pb` is compiled from it by
`scripts/gen-phase2d2a-fixture.sh` with the same pinned toolchain. It is not
derived from any real NAS message or 3GPP schema.

`phase2d2a_blocks.proto` is an original, synthetic, non-normative Registry-v5
fixture for conditional-block binding selection in element layouts. It covers
Decode-only, Encode-only and BOTH binding scopes, a multi-binding rule with
mixed scopes, a binding that does not match the block's field, a binding that
does not match the block's element message, and the fail-closed behavior when
no binding applies to the current operation. `phase2d2a_blocks.descriptor.pb`
is compiled from it by `scripts/gen-phase2d2a-blocks-fixture.sh` with the same
pinned toolchain. It is not derived from any real NAS message or 3GPP schema.

## Phase 2-D.2-B conditional-block encode fixture

`phase2d2b.proto` is an original, synthetic, non-normative Registry-v5 fixture
for recursive conditional-block encoding. It covers selected one-field and
multi-field blocks, unselected blocks with absent and forbidden present fields,
missing conditionally required fields, consecutive and nested blocks, ordinary
fields before and after blocks, non-byte-aligned fields, length/value pairs
inside blocks, cross-message conditions, per-repeated-instance conditions and
an unsupported child step that fails closed without partial bytes.
`phase2d2b.descriptor.pb` is compiled from it by
`scripts/gen-phase2d2b-fixture.sh` with the same pinned toolchain. It is not
derived from any real NAS message or 3GPP schema.
