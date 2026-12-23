# Custom options contract

The public NAS-specific contract is [`contracts/nascodec/v1/nas_options.proto`](../contracts/nascodec/v1/nas_options.proto).
It is a Protocol Buffers file that declares custom options for
`google.protobuf.FileOptions`, `MessageOptions` and `FieldOptions`. A schema that
imports it describes both a NAS protocol model (its messages and enums) and the NAS wire facts that
Protocol Buffers itself cannot express. It is not a cross-protocol schema DSL.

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
  `schema_version` is the schema author's own version; the engine does not impose
  a default schema version. `rules_registry_version` must be `7` for current
  main. The Engine natively supports only v7 and does not keep a v1 compatibility
  interpreter.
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

## Scope and known limitations

The engine implements the framing primitives and rule kinds below. Anything else
is rejected explicitly.

Supported:

- Plain, unprotected NAS messages only.
- Mandatory header fields with fixed octet width or bit coordinates (V framing),
  through the selector, including shared half-octet fields and derived selector
  offsets.
- Mandatory imperative-part fields with no IEI after the selector: a fixed V
  block (scalar, bytes or message-typed values, including shared half octets)
  followed by LV or LV-E fields.
- IE occurrences in V, TV (8-bit IEI and 4-bit type 1 IEI), TLV and TLV-E
  framing, plus type-only (T) optional/conditional occurrences and repeated
  optional/conditional IEI occurrences represented by ProtoBuf list fields.
- Value structures driven by bit coordinates, including fields spanning several
  octets, fixed/spare bit-region validation and value ranges.
- Non-layout value structures: real one-of groups (message, bytes and scalar
  members), non-repeated message fields, terminal unframed UTF-8 strings and
  bytes, and value-plan following/constant length-derived scalar fields on
  explicit octet-aligned bit coordinates. Decode is condition-aware for
  bit-coordinate fields; condition-false bits must be zero unless covered by
  another decoded field or a fixed region.
- Repeated lists with an element layout rule and an optional encoded count field
  (`ENCODED_ELEMENT_COUNT`).
- Top-level repeated optional/conditional IE occurrences: each list element is
  one IEI-framed occurrence, list order is wire order, and Decode/Encode
  preserve it.
- Element layouts with field steps, a length field followed by a oneof variant or
  an unframed bytes value, repeated element steps (`ELEMENT_COUNT` /
  `CONTAINER_END` / `NEXT_MARKER` termination), fixed octets, conditional blocks
  on Decode and Encode (recursive, including nested blocks), and an explicit end
  step. A conditional block that is false emits no bytes; a present field that
  the skipped block would have encoded fails closed instead of being dropped.
  Conditional one-of member FIELD steps and named-length-bounded nested message
  layouts execute. Type 1 `LENGTH_WIDTH NONE` values share the discriminator
  octet when the following oneof declares `shares_discriminator_octet`; the IEI
  occupies the high bits, the member's `value_bits` value the low bits, and
  Encode/Decode preserve the canonical octet.
- Rule kinds: `CONDITIONAL`, `ELEMENT_LAYOUT`, `COUNT`, `LENGTH_DERIVATION`,
  `LENGTH_WIDTH` (default width, discriminator cases and direction cases),
  `CONSISTENCY` (`MUTUAL_EXCLUSION` and one-to-one adjacent `SEQUENCE_PAIRING`)
  and `DELEGATED_STRUCTURE` whose boundary is known (length-delimited,
  enclosing-remaining, fixed octets, variant octets).
- Condition operands: caller context flag, field value, field presence, message
  direction; boolean `all_of` / `any_of` / `not` composition. Field-value and
  field-presence operands can reference the current message, an enclosing
  message, or an explicitly named direct-child message; multiple live instances
  are ambiguous and fail closed.
- Conditional presence uses the same four-state validation on Decode and
  Encode: condition true with the field present passes, true with the field
  absent is `MISSING_MANDATORY`, false with the field present is
  `CONDITION_VIOLATION`, and false with the field absent passes. This covers
  ordinary and repeated fields; an inapplicable binding scope is skipped.
- `REPEATED_REQUIRED` means at least one element on both Decode and Encode;
  `REPEATED_OPTIONAL` permits zero elements and list order is wire order. A
  conditionally gated required list is required only when its applicable
  condition is true.
- `MUTUAL_EXCLUSION` rejects two or more present bound fields (zero remains
  governed by conditional presence). `SEQUENCE_PAIRING` validates one-to-one
  adjacent First/Second pairing in live list order.
- Opaque delegated payloads framed by a known boundary, carried as `bytes`.
- Legacy alternate IEI codepoints declared by `alternate_iei` rules are accepted
  on Decode only in their declared message, with the primary field's framing,
  value bounds and duplicate semantics. Encode emits only the primary codepoint,
  so a legacy alternate wire canonically re-encodes to the primary wire; unknown
  or out-of-message codepoints remain `UNKNOWN_IEI`.

Not supported (fails closed with an explicit error):

- Ciphering, integrity protection, NAS security processing, message
  authentication.
- Message-specific or IE-specific Go parsers: none exist by design.
- Unknown IEIs, duplicate non-repeatable IEs, spare bits with a non-declared
  value, trailing octets, out-of-range values: always errors.
- `INCOMPLETE` rules.
- Rule kinds `PLACEMENT`, consistency kinds other than
  `MUTUAL_EXCLUSION` and `SEQUENCE_PAIRING` (including `PRESENCE_PAIRING`),
  `SEQUENCE_PAIRING` with a false `one_to_one`/`adjacent` flag, and unknown
  kinds.
- Layout step `DELEGATED_PAYLOAD`. Octet-aligned layout `bytes` fields with bit
  coordinates execute; non-octet-aligned forms fail explicitly.
- Other `shares_discriminator_octet` shapes without a preceding
  `LENGTH_WIDTH NONE` rule (for example the CIoT small data container) remain
  outside this mechanism.
- Condition operands `SEQUENCE_PREDECESSOR` / `SEQUENCE_SUCCESSOR`.
- Mandatory IEI occurrences (rejected at Load) and optional/conditional
  non-IEI occurrences. Cross-message COUNT list-field references resolve only through the live message
  scope stack; the count field itself remains same-message. Cross-message
  LENGTH_DERIVATION field references remain unsupported.
- IEI-bearing LV/LV-E occurrences (LV/LV-E remain supported for the mandatory
  no-IEI imperative part); string-typed value fields other than terminal
  unframed UTF-8 strings.
- Dispatch of a non-dispatchable message (for example the security-protected
  wrapper) or any message-type inference for it.
- A default descriptor digest, a default schema version, or any built-in NAS
  schema. The current optional SHA-256 compatibility field is not required and
  is scheduled for removal under R2. Nothing is inferred from field names or
  free-form `notes`/`summary` text.

NAS message coverage is exactly the coverage of the schema the caller supplies.
The library ships no built-in schema. The repository includes one optional,
vendor-specific NewNAS Draft source fixture under `examples/newnas`; it is not a
3GPP standard schema, is not a supported engine schema, and does not imply
standard protocol conformance.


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

## Schema and registry versions

- `nascodec.v1` is the public NAS Options package namespace. It is not a NAS
  schema release or a registry generation.
- `schema_version` belongs to the schema author. Current main does not impose a
  default schema version; callers may optionally narrow accepted values through
  the transitional `LoadOptions.SupportedSchemaVersions` field.
- `rules_registry_version` identifies the generation of NAS rule vocabulary.
  Current main accepts Registry v7 only. `LoadOptions.SupportedRegistryVersions`
  can only narrow that native set; it cannot enable another generation.
- Registry acceptance and rule execution are separate gates. A v7 descriptor
  can still contain a rule, operand or layout shape that is not executable; the
  Engine must fail closed when an operation requires it.
- The target Codec usage does not require a Descriptor SHA-256, digest pin or
  artifact identity input. Current main still retains an optional
  `ExpectedSHA256` compatibility field while R2 (#20) removes the runtime
  artifact-binding API. Do not use or add that field in new examples.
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

This engine build implements registry generation 7 only; registry v1 and
unknown generations are rejected with `UNSUPPORTED_REGISTRY_VERSION`, not
interpreted through a compatibility path. Registry acceptance does not mean
every rule in that generation is executable. The public contract file defines
the available vocabulary; the executable subset above is the runtime boundary.

## Toolchain used for the committed fixtures

| Item | Value |
|---|---|
| `protoc` | libprotoc 37.0 |
| Descriptor flags | `--include_imports` |
| Imports | `google/protobuf/descriptor.proto` (third-party, see [THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md)) |
| Fixture source | [`testdata/schema/example.proto`](../testdata/schema/example.proto) (original, synthetic, non-normative; registry v7) |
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
generation-6 registry. The eight rules are not part of the CA-wide v7 registry.
The engine accepts generation 7 only and rejects this example at Load with
`UNSUPPORTED_REGISTRY_VERSION`; its Decode/Encode status is `NOT_RUN`.

The synthetic container fixture is an independent Registry-v7 regression for
the generic paths that the unsupported NewNAS example no longer executes. It is
not derived from NewNAS and must not be cited as protocol evidence.
