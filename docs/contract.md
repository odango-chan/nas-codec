# Custom options contract

The public contract is [`contracts/nascodec/v1/nas_options.proto`](../contracts/nascodec/v1/nas_options.proto).
It is a Protocol Buffers file that declares custom options for
`google.protobuf.FileOptions`, `MessageOptions` and `FieldOptions`. A schema that
imports it describes both a protocol model (its messages and enums) and the NAS
wire facts that Protocol Buffers itself cannot express.

The contract is versioned with its package path (`nascodec.v1`). Extension
numbers 52210–52215 are stable:

| Extension | Extends | Payload |
|---|---|---|
| `nascodec.v1.nas_file` | `google.protobuf.FileOptions` | `NasFileMetadata`: schema version, specification, identity, policies and the embedded rule registry. |
| `nascodec.v1.nas_message` | `google.protobuf.MessageOptions` | `NasMessageMetadata`: message name, EPD, message type, direction, IE counts. |
| `nascodec.v1.nas_ie` | `google.protobuf.MessageOptions` | `NasIeMetadata`: IE value-structure metadata. |
| `nascodec.v1.nas_wire` | `google.protobuf.MessageOptions` | `NasMessageWireMetadata`: fixed bit regions, value width, value layout rule. |
| `nascodec.v1.nas_envelope` | `google.protobuf.MessageOptions` | `NasEnvelopeMetadata`: explicit envelope role, composite selector, opaque-payload boundary. |
| `nascodec.v1.nas` | `google.protobuf.FieldOptions` | `NasFieldMetadata`: IEI/format/presence, bit coordinates, rules and references. |

## What a schema must declare

- One file option `(nascodec.v1.nas_file)` on the schema file that carries rules.
  It must set `schema_version`, `rules_registry_version` and, for every rule
  referenced by a `*_rule_id` option, a matching `NasRuleDefinition` in `rules`.
  `schema_version` is the caller's own schema version; the engine does not pin
  one. `rules_registry_version` must be `5` for the current Engine. The Engine
  natively supports only v5 and does not keep a v1 compatibility interpreter.
- One `(nascodec.v1.nas_message)` option per top-level NAS message, declaring its
  EPD and message type code. The message's mandatory header must contain an enum
  field whose enum declares that message type code; the engine derives the
  message-type selector from that metadata. An explicit
  `(nascodec.v1.nas_envelope)` message is the exception: it has no message-type
  selector and must leave `message_type_code` at zero; its selector is the
  explicit composite one in the envelope option.
- `(nascodec.v1.nas_ie)` / `(nascodec.v1.nas_wire)` on information-element value
  messages and other value structures when their layout is not derived from the
  field plan.
- `(nascodec.v1.nas)` on every header field, IE-carrying field and value field.
- For every top-level field of a `nas_message`, an explicit `wire_role`:
  `HEADER`, `SPARE_HALF_OCTET`, `MANDATORY_IE` or `OPTIONAL_IE`. A
  `decoder_only` field must not declare a role. A top-level non-decoder field
  without a role, or with `UNSPECIFIED`, is invalid. Fields of an IE value
  structure must not declare a role.

## Wire roles and coordinates

`NasWireRole` is an explicit classification, not a hint:

| Role | Meaning |
|---|---|
| `HEADER` | Mandatory V field of the NAS message header/outer header. |
| `SPARE_HALF_OCTET` | Mandatory half-octet (four-bit) wire field. |
| `MANDATORY_IE` | Mandatory non-IEI occurrence (V, LV or LV-E). |
| `OPTIONAL_IE` | IEI-bearing occurrence with optional or conditional presence. |

`CONDITIONAL_IE` is not a role: a conditional IEI occurrence is
`OPTIONAL_IE` with `presence = NAS_IE_PRESENCE_CONDITIONAL`.
`decoder_only` is an independent field flag, not part of the role enum.

Coordinates have two origins and there is no `coordinate_base` field:

- a top-level field of a `nas_message` is relative to the NAS Message first
  octet;
- a field inside an IE value structure is relative to that IE Value Part first
  octet.

The Loader checks coordinates, overflow, overlap and byte alignment. Overlaps
between conditionally exclusive alternatives or fields with an explicit
`variable_position` are not treated as a conflict because the Loader cannot
evaluate those predicates or placement segments. The message-type selector must
be one octet at a byte boundary.

## Security envelope

`(nascodec.v1.nas_envelope)` is generic structure metadata. It is not a security
implementation:

- `role` is explicit (currently `NAS_ENVELOPE_ROLE_SECURITY_PROTECTED`);
- `selector` is a non-empty list of `NasEnvelopeSelectorTerm`; every term names
  a real field and a non-empty accepted value set (integers and/or declared enum
  names). All terms are ANDed and no term is derived from a message name or a
  default value;
- `opaque_payload` names one mandatory, non-IEI, non-repeated bytes field with a
  variable octet length; the field must be the last wire field;
- `opaque_payload_boundary = NAS_ENVELOPE_PAYLOAD_BOUNDARY_TO_ENVELOPE_END`
  makes the boundary explicit.

Loading an envelope validates this structure only. It does not decrypt, verify
MAC/SQN, maintain security state, or interpret the inner plain NAS message.

## Compilation

```sh
protoc -I path/to/nas-codec/contracts -I path/to/your/schema \
  --include_imports --descriptor_set_out=schema.descriptor.pb schema.proto
```

`--include_imports` is mandatory: the engine resolves the option extension
descriptors and `google/protobuf/descriptor.proto` from the descriptor set it is
given, so it never compiles a schema into Go. A descriptor set without the
contract file is rejected (`INVALID_DESCRIPTOR`).

## Non-inference rule

The engine reads only typed option fields and the structured rule payloads. It
never derives an encoding fact from a ProtoBuf field name, from a rule `summary`,
from `readiness_note`, or from free-form `notes`. Those fields are documentation.

## Executable subset

The engine build in this repository implements the following declarations. A
declaration outside this set fails closed when an operation needs it, with
`UNSUPPORTED_RULE`, `UNSUPPORTED_FORMAT`, `INCOMPLETE_RULE` or
`DELEGATION_REQUIRED`.

| Area | Executable |
|---|---|
| Message dispatch | EPD group + message-type selector derived from header metadata; selector offset derived from the bit/octet header layout; non-dispatchable messages (no message type) are indexed but excluded from the EPD dispatch groups. |
| Mandatory header | Fields through and including the message-type selector, with positions from `bit_octet`/`bit_msb`/`bit_width` or fixed octet widths; two half-octet fields may share one octet in either declaration order; the fixed header must be contiguous and octet-aligned. |
| Mandatory imperative part | No-IEI mandatory fields after the selector and before the optional IEI part: a leading V block (fixed-width scalar, bytes or message-typed values, including shared half octets), then LV or LV-E fields for message-typed, bytes, string and fixed-width scalar values. |
| Presence classification | IEI-bearing fields with explicit optional or conditional presence are indexed as the IEI part; mandatory non-IEI fields are classified by the selector boundary. Mandatory IEI occurrences are rejected at Load. A repeated ProtoBuf list field is indexed as a sequence of occurrences; its `repetition` metadata must agree with the list cardinality. Every wire-positioned field needs a unique `encoding_order`. |
| IE framing | V (fixed header or mandatory V block), T (type-only optional/conditional occurrence with no value part), TV with 8-bit IEI, TV with 4-bit type 1 IEI, TLV, TLV-E. Every repeatable optional/conditional occurrence is reinterpreted per list element, preserving list order. |
| Value layout | Field plan by `bit_octet`/`bit_msb`/`bit_width`, multi-octet bit fields, fixed bit regions, value ranges, optional byte fields with a known delegation boundary. |
| Repeated lists in a value part | Element layout rule plus optional `count_source_field` / `ENCODED_ELEMENT_COUNT` count rule. |
| Element layout steps | `FIELD` (bit-coordinate scalars, length-derived scalars, fixed or unframed bytes, message and repeated elements), `LENGTH_FIELD` (following-octets, named-field and constant measures with dynamic width), `ONE_OF_VARIANT` (message, bytes or scalar members selected by a discriminator, condition or delegated fallback; terminal members may use the element value limit), `DISCRIMINATOR_OCTET`, `REPEATED_ELEMENT` (`ELEMENT_COUNT`, `CONTAINER_END` or `NEXT_MARKER`), `CONDITIONAL_BLOCK` (recursive, Decode and Encode), `FIXED_OCTETS`, `END`. |
| Rule kinds | `CONDITIONAL`, `ELEMENT_LAYOUT`, `COUNT` (constant and same-message or live-scope cross-message list fields), `LENGTH_DERIVATION` (following, named and constant measures, including the length field itself), `LENGTH_WIDTH` (default width, discriminator/direction cases, one/two-octet widths), `CONSISTENCY` (`MUTUAL_EXCLUSION`, `SEQUENCE_PAIRING` with one-to-one adjacent pairing), `DELEGATED_STRUCTURE` with a known boundary. |
| Condition operands | `CONTEXT_FLAG`, `FIELD_VALUE` (including implicit-presence scalar defaults), `FIELD_PRESENCE`, `MESSAGE_DIRECTION`; `all_of`, `any_of`, `not`. Field references resolve the current message, an enclosing message or an explicitly named direct-child message instance; multiple live instances are ambiguous and fail closed. |
| Delegated boundaries | `LENGTH_DELIMITED`, `ENCLOSING_REMAINING`, `FIXED_OCTETS`, `VARIANT_OCTETS` (payload carried as `bytes`). |

Declared but **not** executable in this engine build (fail closed):

- `NAS_RULE_KIND_ALTERNATE_IEI`: alternate codepoints are recognized only to
  reject them explicitly; primary codepoints work normally.
- `NAS_RULE_KIND_PLACEMENT`; `CONSISTENCY` kinds other than `MUTUAL_EXCLUSION`
  and `SEQUENCE_PAIRING` (including `PRESENCE_PAIRING`), and a
  `SEQUENCE_PAIRING` whose declared `one_to_one` or `adjacent` flag is false.
- The type 1 `LENGTH_WIDTH` `NONE` case (the value shares the discriminator
  octet): the case is recognized but fails with `UNSUPPORTED_RULE` instead of
  guessing the shared-octet value.
- `NAS_LAYOUT_STEP_KIND_DELEGATED_PAYLOAD` (the formal schema has no instance of
  this step kind; field-level known-boundary delegation is executable).
- One-of variants that share the discriminator octet, and non-terminal
  open-ended one-of members without a named length.
- Condition operands `SEQUENCE_PREDECESSOR` and `SEQUENCE_SUCCESSOR`.
- Cross-message `LENGTH_DERIVATION` field references (the runtime returns
  `UNSUPPORTED_RULE`; resolution is not guessed from a message full name).
  Cross-message `COUNT` list fields resolve through the live scope stack; the
  count field itself remains same-message and ambiguous instances fail closed.
- Mandatory IEI occurrences (rejected at Load; the engine does not silently
  classify them as optional IEs).
- Any rule with `readiness = NAS_RULE_READINESS_INCOMPLETE`.
- IEI-bearing `LV`/`LV-E` (the implemented `LV`/`LV-E` path is the mandatory
  non-IEI imperative part); string-typed value-structure fields; one-ofs,
  non-repeated message fields and length-derived scalars in value structures
  that have no element layout.

`NAS_RULE_READINESS_EXECUTABLE_WITH_CONTEXT` rules are executable only when the
caller supplies the declared `context_key` in `DecodeOptions.Context` /
`EncodeOptions.Context`. A missing key is `MISSING_CONTEXT`; a false value where
inclusion is required is `CONDITION_VIOLATION`.

## Conditional presence

A field that carries a conditional rule is validated on both Decode and Encode,
whether the field is present or absent. The condition and the live field state
must agree:

| Condition | Field | Result |
|---|---|---|
| true | present | pass |
| true | absent | `MISSING_MANDATORY` |
| false | present | `CONDITION_VIOLATION` |
| false | absent | pass |

- The binding for the current message and field is selected by the binding's
  `message` and `field` references; several bindings of one rule can target
  different messages or fields. A binding whose scope does not cover the
  current operation does not apply.
- A condition that needs a caller context key and does not receive it fails
  with `MISSING_CONTEXT` even when the field is absent; the engine never
  defaults the decision.
- Ordinary fields and repeated fields follow the same table. Presence of a
  repeated field means at least one list element. `REPEATED_REQUIRED` keeps its
  existing semantics: an unconditional required list needs at least one
  element, and a conditionally gated required list is required only when its
  applicable condition is true.
- Fields without a conditional rule are not evaluated by this check, so
  unconditional field behavior is unchanged.
- A conditional block in an element layout uses the same message+field binding
  selection whether the rule has one binding or several: a binding applies to
  the block only when its message is the block's element message (or is
  contextual) and its field occurs in the block. A binding whose scope does not
  cover the current operation is not evaluated. The block is selected when at
  least one applicable binding is true. A block with no matching binding, or
  with no matching binding in scope for the current operation, fails closed
  with `UNSUPPORTED_RULE`; the engine never falls back to an unrelated binding
  or guesses the block presence.
- On Encode a selected conditional block executes its declared steps in order
  through the same element encoder, including nested conditional blocks,
  length/value pairs and repeated elements. A false block emits no bytes. If a
  field that the skipped block would have encoded is present in the message,
  Encode fails with `CONDITION_VIOLATION` instead of silently dropping it; a
  field that carries its own conditional-presence rule is also validated by
  the shared condition walker.

## Consistency rules

Consistency rules are validated on the live message instance by one generic
dispatcher and field-reference resolver; Decode and Encode call the same
validator.

- `MUTUAL_EXCLUSION` rejects a message in which two or more bound fields are
  present. Zero or one present field is allowed by this rule; whether zero is
  legal is decided independently by conditional presence. The error carries the
  rule id and the present field names.
- `SEQUENCE_PAIRING` resolves the bound repeated list and its element
  discriminator and validates the live list in instance order. Each First value
  must be immediately followed by a Second value, each Second must have an
  immediately preceding First, and each value belongs to exactly one pair.
  Duplicate or missing partners, reversed order and non-adjacent pairs fail
  with `CONDITION_VIOLATION`; a discriminator value matching neither First nor
  Second is an unrelated element and is ignored unless it breaks a pair's
  adjacency. Multiple valid pairs in one list are supported.
- Load validates the rule payload independently of any instance: consistency
  kind and payload shape must agree, field references must resolve, the
  sequence-pairing list field must be a repeated message field, the
  discriminator must exist and be a comparable scalar, First/Second values must
  be non-empty, distinct within each set, non-overlapping and inside the
  discriminator's domain, and bound fields must not conflict with the sequence
  list field. Empty lists, actual ordering/pairing and multiple live instances
  remain runtime facts and are not Load errors.
- Unimplemented consistency kinds fail closed with `UNSUPPORTED_RULE` when a
  message instance triggers them.

## Descriptor and schema identity

- The engine has **no default descriptor digest** and **no default schema
  version**. `LoadOptions.ExpectedSHA256` pins bytes when supplied; otherwise the
  digest is computed and reported by `Schema.DescriptorSHA256` but not checked.
- `LoadOptions.SupportedSchemaVersions` restricts the declared schema version.
  When empty, any version declared consistently by the schema files is accepted,
  because the version belongs to the caller's schema.
- `LoadOptions.SupportedRegistryVersions` defaults to the engine's closed
  implemented set `{5}`. A non-empty caller list can only narrow that set; it
  can never make an unimplemented registry version acceptable. The embedded
  version must be in both sets.
- A loaded `Schema` is immutable and safe for concurrent use. Derived caches are
  populated during `Load`.

## Registry generations and execution capability

`rules_registry_version` is a generation identifier for the embedded rule
collection: it changes when rules are added, removed, renamed or re-kinded. It
is not a promise that this engine executes every rule in that generation.
Registry acceptance and rule execution are separate gates:

- `Load` decodes every rule payload, rejects unknown rule kinds, validates the
  registry structure and resolves every rule identifier referenced from field
  and message metadata (including nested element-layout references and layout
  cycles).
- Decode/Encode fail closed when an operation needs a rule kind, layout step,
  condition operand or readiness class this engine does not implement.

This engine build implements registry generation 5 only; registry v1 and
unknown generations are rejected with `UNSUPPORTED_REGISTRY_VERSION`, not
interpreted through a compatibility path. The public contract file is unchanged.
The exact coverage of the full 833-rule v5 registry is recorded in
[rule-coverage-matrix.md](rule-coverage-matrix.md).

## Toolchain used for the committed fixtures

| Item | Value |
|---|---|
| `protoc` | libprotoc 37.0 |
| Descriptor flags | `--include_imports` |
| Imports | `google/protobuf/descriptor.proto` (third-party, see [THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md)) |
| Fixture source | [`testdata/schema/example.proto`](../testdata/schema/example.proto) (original, synthetic, non-normative; registry v5) |
| Fixture descriptor | [`testdata/schema/example.descriptor.pb`](../testdata/schema/example.descriptor.pb) |
| Generator | [`scripts/gen-test-fixture.sh`](../scripts/gen-test-fixture.sh) |
| Framing fixture source | [`testdata/schema/framing.proto`](../testdata/schema/framing.proto) (original, synthetic, non-normative; registry v5) |
| Framing fixture descriptor | [`testdata/schema/framing.descriptor.pb`](../testdata/schema/framing.descriptor.pb) |
| Framing fixture generator | [`scripts/gen-framing-fixture.sh`](../scripts/gen-framing-fixture.sh) |
| Container fixture source | [`testdata/schema/container.proto`](../testdata/schema/container.proto) (original, synthetic, non-normative; registry v5) |
| Container fixture descriptor | [`testdata/schema/container.descriptor.pb`](../testdata/schema/container.descriptor.pb) |
| Container fixture generator | [`scripts/gen-container-fixture.sh`](../scripts/gen-container-fixture.sh) |
| Phase 2-D.2-A synthetic fixture source | [`testdata/schema/phase2d2a.proto`](../testdata/schema/phase2d2a.proto) (original, synthetic, non-normative; registry v5) |
| Phase 2-D.2-A synthetic fixture descriptor | [`testdata/schema/phase2d2a.descriptor.pb`](../testdata/schema/phase2d2a.descriptor.pb) |
| Phase 2-D.2-A fixture generator | [`scripts/gen-phase2d2a-fixture.sh`](../scripts/gen-phase2d2a-fixture.sh) |
| Phase 2-D.2-A conditional-block fixture source | [`testdata/schema/phase2d2a_blocks.proto`](../testdata/schema/phase2d2a_blocks.proto) (original, synthetic, non-normative; registry v5) |
| Phase 2-D.2-A conditional-block fixture descriptor | [`testdata/schema/phase2d2a_blocks.descriptor.pb`](../testdata/schema/phase2d2a_blocks.descriptor.pb) |
| Phase 2-D.2-A conditional-block fixture generator | [`scripts/gen-phase2d2a-blocks-fixture.sh`](../scripts/gen-phase2d2a-blocks-fixture.sh) |
| Phase 2-D.2-B synthetic fixture source | [`testdata/schema/phase2d2b.proto`](../testdata/schema/phase2d2b.proto) (original, synthetic, non-normative; registry v5) |
| Phase 2-D.2-B synthetic fixture descriptor | [`testdata/schema/phase2d2b.descriptor.pb`](../testdata/schema/phase2d2b.descriptor.pb) |
| Phase 2-D.2-B fixture generator | [`scripts/gen-phase2d2b-fixture.sh`](../scripts/gen-phase2d2b-fixture.sh) |
| NewNAS example schema | [`examples/newnas/schema/nas_newnas.proto`](../examples/newnas/schema/nas_newnas.proto) |
| NewNAS common enum dependency | [`examples/newnas/schema/nas_newnas_common.proto`](../examples/newnas/schema/nas_newnas_common.proto) |
| NewNAS source-fixture rule subset | [`examples/newnas/schema/nas_newnas_rules.proto`](../examples/newnas/schema/nas_newnas_rules.proto), source registry generation 6 (8 of 496 rules; unsupported by the engine) |
| NewNAS example descriptor | Generated at test time by [`scripts/gen-newnas-fixture.sh`](../scripts/gen-newnas-fixture.sh); not committed |

The synthetic fixture is not a NAS schema. It invents one EPD (0x7E), two
message types (0xE1, 0xE2) and ten information elements to exercise the engine;
it must not be cited as evidence of 3GPP conformance.

The NewNAS example descriptor is compiled from the actual example schema files
with the same pinned `protoc 37.0` toolchain. CI generates it before running
the NewNAS example tests. The schema used by the test is the same schema
published in `examples/newnas/schema`; there is no separate simplified
test-only schema. Its eight-rule source fixture declares the true source
registry generation 6 and is explicitly an extracted subset, not a complete
generation-6 registry. The eight rules are not part of the CA-wide v5 registry.
The engine accepts generation 5 only and rejects this example at Load with
`UNSUPPORTED_REGISTRY_VERSION`; its Decode/Encode status is `NOT_RUN`.

The synthetic container fixture is an independent Registry-v5 regression for
the generic paths that the unsupported NewNAS example no longer executes. It is
not derived from NewNAS and must not be cited as protocol evidence.
