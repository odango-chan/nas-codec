# Decision proposal — D-06 cross-message field references

Date: 2026-12-16
Status: **proposal for Owner/design review**; no runtime cross-message resolution
was implemented and the public API was not changed.

## Current behavior

`DecodeOptions.Context` and `EncodeOptions.Context` are `map[string]bool`.
They can carry only caller-supplied boolean context flags; they cannot carry a
typed ProtoBuf message, a field path, an instance identity or a scope stack.

The engine never resolves an external field by guessing from a message full
name or a field name. A condition operand that names another message, a COUNT
list field in another message, and a LENGTH_DERIVATION or COUNT reference in
another message return `UNSUPPORTED_RULE`. Contextual references (empty
`NasFieldReference.message`) are resolved only against the message currently
applying the rule.

Round 1.1 additionally made the COUNT and LENGTH_DERIVATION runtime checks
explicit for all their field references (`count_field`, `list_field`,
`discriminator_field`, case list fields, `length_field`, `measured_field` and
`length_discriminator`), so a cross-message reference fails closed with
`UNSUPPORTED_RULE` instead of reading a same-named field of the current message.

## Actual use in the formal descriptor

Descriptor: CA full 5GMM + 5GSM set at PR #42 head `8925690`, SHA-256
`6d965cb63a6ca289595fd124e7a8e3f0dda45fc00dd3b28ff831c44e6fa836f1`.

Mesh of rule field references (all positions in rule payloads, including
condition bindings/expressions, count, length derivation, placement and
consistency):

| Item | Count |
|---|---:|
| Field-reference occurrences | 984 |
| Occurrences with empty message (contextual) | 209 |
| Occurrences with explicit message | 775 |
| Expanded owner usages of explicit references | 778 |
| Cross-message owner usages | 70 |
| Rules with at least one cross-message usage | 56 |
| — CONDITIONAL rules | 55 |
| — COUNT rules | 1 |
| — LENGTH_DERIVATION rules | 0 |
| Distinct owner-message → target-message pairs | 26 |

The 70 cross usages split into 68 condition operand/binding usages and 2 COUNT
usages. There are no cross-message `LENGTH_DERIVATION` usages and no
cross-message placement or consistency usages in the formal descriptor. The
55 conditional rules refer mostly to value-structure fields of a direct child
message or to an enclosing/child component, for example:

- `RegistrationRequest` conditions reading
  `FiveGsRegistrationType.five_gs_registration_type_value`;
- `PduSessionEstablishmentAccept` conditions reading
  `PduSessionType.pdu_session_type_value`;
- `UlNasTransport`/`DlNasTransport` conditions reading
  `PayloadContainerType.payload_container_type_value` and
  `RequestType.request_type_value`;
- `SuciIdentity` conditions reading `FiveGsMobileIdentity.supi_format`;
- `SorUpdateData` / `SorPlmnAccessTechnologyList` conditions reading fields of
  `SorTransparentContainer`;
- `SnssaiTimeValidityRecurrence` and `SnssaiTimeValidityWindow` conditions
  referring to each other's fields;
- `RemoteUeId` conditions reading `RemoteUeContext` fields.

These references are not a single "current message" shape: some cross a
parent/child value-structure boundary, and some are between mutually nested
components. A full-name lookup would be insufficient in general, because an IE
value structure can be instantiated multiple times in a message (repeated
fields, oneof variants, repeated list elements).

### COUNT rules

There are 28 COUNT rules and 60 reference occurrences: 58 same-message and 2
cross-message. The only cross-message COUNT rule is
`R-COUNT-QOSRULE-PACKET-FILTERS`:

- owner/context: `ca.protocol.nas.v1.QosRule`;
- `count_field`: `QosRule.number_of_packet_filters` (same message);
- `list_field`: `PacketFilterList.packet_filters` (another message);
- `discriminator_field`: `QosRule.rule_operation_code` (same message);
- `cases[2].list_field`: `PacketFilterIdentifiers.identifiers` (another
  message).

The engine returns `UNSUPPORTED_RULE` at runtime for that rule's cross-message
list field. The synthetic tests `TestCrossMessageCountReferenceFailsClosed`
cover Decode and Encode through a mutated fixture.

### LENGTH_DERIVATION rules

There are 82 LENGTH_DERIVATION rules and 97 field-reference occurrences. Every
reference is either same-message or contextual; there are **no** explicit
cross-message references. The engine's new check is therefore a safeguard for
future schemas, not a change to current formal-schema execution.

## Decision proposal

### Keep current scope

Keep cross-message runtime resolution **unsupported** in this round, with the
existing `UNSUPPORTED_RULE` behavior. Do not expand `map[string]bool` and do not
add a generic `map[string]any` context. The first implementation of
cross-message resolution should wait for a typed evaluation-context design and
an explicit field-path contract.

### Typed immutable EvaluationContext

A future context should be an immutable, typed object supplied by the caller
for one Decode or Encode operation. It should expose named, typed values (and
possibly typed message instances with instance identity), not a generic
string-keyed object bag. A missing required value must fail closed; the engine
must not substitute zero values or guess defaults. The context should be
validated against the Load-time plan so that a key/type mismatch is
deterministic.

### Explicit Field Path

Cross-message references should become structured paths resolved at Load, not
full-name lookups:

- a path must start from the current message (the message applying the rule);
- each segment identifies a declared field and a cardinality/instance policy:
  - singular message field: the one instance is unambiguous;
  - repeated field: an explicit index or list-element instance anchor is
    required; no implicit "first" or "all" selection;
  - oneof member: the selected member is the instance anchor;
  - map field: an explicit key is required;
- a path may name a direct child, an ancestor via an explicit upward segment,
  or a sibling through the parent; the path must include the instance anchors
  at every repeated/oneof/map boundary;
- an external source is not a ProtoBuf field path; it must be a typed context
  value with an explicit source, not an unresolved message full name.

Load should resolve each path to a field descriptor and a cardinality plan and
reject paths that are ambiguous, cyclic, or whose instance cannot be
identified. Runtime should resolve only paths whose instance is present and
unique in the current evaluation scope.

### Scope classes

| Class | Proposal |
|---|---|
| Current Message | Keep the implicit contextual reference (`message` empty) as the only supported form now. |
| Direct Child | First future candidate. Support only via an explicit path to a singular child, or an indexed path after explicit instance anchoring. |
| Ancestor | Require an explicit upward path and an instance anchor; do not infer from full name. Not implemented this round. |
| Sibling | Require an explicit path through the common parent and instance anchors; reject ambiguous repeated parents. Not implemented this round. |
| External Source | Use a typed immutable context value, not a ProtoBuf message lookup; not implemented this round. |
| Multi-instance ambiguity | Always reject unless an explicit index/discriminator/key selects exactly one instance. Never select by first match or message full name. |
| Typed immutable EvaluationContext | Required design prerequisite for non-boolean caller values. |
| Explicit Field Path | Required design prerequisite for any cross-message static resolution. |

## Minimal next design

Before implementation, freeze:

1. the `FieldPath` representation (field names or numbers, cardinality rules,
   instance anchors, oneof discriminator);
2. the immutable `EvaluationContext` API with typed values and missing-value
   errors;
3. the Load-time validation and runtime resolution rules for the five scope
   classes above;
4. exhaustiveness/ambiguity errors and their stable error codes.

No such API or contract extension is proposed for implementation in Round 1.1.
