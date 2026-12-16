# Decision proposal — D-03 Wire Role

Date: 2026-12-16
Status: **proposal for Owner confirmation**; the public contract was not changed.

## Current scheme

The engine uses the following selector-boundary scheme:

- mandatory non-IEI `V` fields whose `encoding_order` is at or before the
  message-type selector belong to the **Header**;
- mandatory non-IEI fields after the selector belong to the **Mandatory
  Occurrence / mandatory imperative part**;
- IEI-bearing fields with optional or conditional presence are the **Optional /
  Conditional IE** part, located by IEI and ordered by `encoding_order` for
  Encode.

The selector itself belongs to the Header. `buildMessageType` derives the
selector from structured enum metadata, then uses the selector's
`encoding_order` to split the mandatory non-IEI fields. No field name, message
name, default value or free text is consulted.

## Complete-descriptor evidence

Descriptor: CA full 5GMM + 5GSM set at PR #42 head `8925690`, SHA-256
`6d965cb63a6ca289595fd124e7a8e3f0dda45fc00dd3b28ff831c44e6fa836f1`.

| Fact | Result |
|---|---:|
| NAS messages | 58 |
| Dispatched messages with selector | 57 |
| Non-dispatchable wrapper with no selector | 1 |
| Top-level message fields with `(nas)` | 670 |
| Mandatory non-IEI fields | 304 |
| — header part (through selector, including spare halves) | 234 |
| — mandatory imperative part after selector | 70 |
| Optional IEI fields | 362 |
| Conditional IEI fields | 3 |
| Mandatory IEI fields | 0 |
| Optional/conditional non-IEI fields | 0 |
| Decoder-only fields | 1 |
| Messages with mandatory/optional interleaving | 0 |
| Messages with duplicate wire `encoding_order` | 0 |
| Wire fields missing `encoding_order` | 0 |
| Messages with more than one selector candidate | 0 |
| Messages with no selector candidate | 0 |
| Header gaps/overlaps/unaligned ends | 0 |

The 304 mandatory non-IEI fields split as:

- Header: 196 regular header fields + 38 spare half-octet fields = 234;
- Mandatory imperative: 62 mandatory IE occurrences (36 `V` + 26 `LV`/`LV-E`)
  + 8 post-selector spare half-octet fields = 70.

That accounts for all 304 fields. The schema's own rows count 62 mandatory
imperative IE rows separately; the engine keeps the 8 post-selector spare
halves in the mandatory `V` block because they share an octet with an adjacent
message-valued `V` field.

### Selector uniqueness

- All 57 dispatched messages have exactly one selector candidate: a mandatory,
  non-IEI `V` enum field whose enum declares the message's `message_type_code`.
- Selector offsets derived from the header layout are octet index 2 for the 37
  messages whose selector enum is `Nas5gmmMessageType`, and octet index 3 for
  the 20 messages whose selector enum is `NasMessageType`.
- Every selector is one octet at a byte boundary. Header coverage has no gap or
  overlap.

### Mandatory/Optional ordering

For every message the minimum optional/conditional IE `encoding_order` is
greater than the maximum mandatory imperative `encoding_order`. No message
interleaves mandatory and optional IEs. This is also enforced at Load by
`validatePartEncodingOrder`; the formal descriptor passes with no exception.

### Presence classification

Presence decides the IEI-bearing role:

- 362 `OPTIONAL` fields are optional IEs;
- 3 `CONDITIONAL` fields are conditional IEs, all with a structured condition
  rule;
- no `MANDATORY` field carries an IEI;
- no optional/conditional field lacks an IEI.

## Conclusion

The selector-boundary + presence/IEI scheme is **sufficient for the complete
current formal descriptor**. No field in that descriptor requires an explicit
Wire Role to determine whether it is Header, Mandatory Occurrence, or
Optional/Conditional IE.

The remaining semantic gap is narrower: the contract does not have a distinct
role for the 46 spare half-octet fields (38 in the header, 8 in the mandatory
part). Their **wire placement** is determined by the same order rules, but
their fixed-zero validation depends on declared value ranges, and the formal
schema does not declare `value_min=0`/`value_max=0` for all of them. That is a
metadata/validation gap, not a boundary-ambiguity gap.

## When an explicit Wire Role would be required

The current scheme would become ambiguous if a future schema contained any of:

- mandatory IEI occurrences (a mandatory field that is not a fixed `V` header
  field);
- optional/conditional fields without an IEI;
- mandatory fields that must appear after an optional field, or any
  mandatory/optional interleaving not expressible by the selector boundary;
- multiple selectors for which the header boundary is not unique.

In that case the minimal contract extension would be an explicit, optional
`wire_role` enum on `NasFieldMetadata` (for example `HEADER`,
`MANDATORY_OCCURRENCE`, `OPTIONAL_IE`, `CONDITIONAL_IE`, `SPARE_HALF_OCTET`)
with validation that it agrees with the selector/order/presence metadata. This
is a design option only; it is not needed for the current formal schema and
was not added.

The current Round 1.1 implementation rejects the first two cases (mandatory
IEI and non-IEI optional/conditional fields) at Load. Interleaving and multiple
selector candidates are rejected by the order and selector checks.
