# Round 1.1 — Mandatory IEI Classification

Date: 2026-12-16

## Problem

`buildMessageType` previously classified every IEI-bearing field as
`MessageType.Optional`, regardless of its declared `presence`. A schema
declaring a **mandatory IEI occurrence** would therefore be loaded as an optional
IE. That is a silent reinterpretation: mandatory occurrence framing (including
the expected IEI and its deterministic position) is different from optional IE
dispatch. This violates the presence-based Wire Role decision and the
fail-closed rule.

## Change

Classification now uses the declared `presence` option, never the field name,
message name, default value or free-form notes:

| Declared field | Classification | Result |
|---|---|---|
| `decoder_only = true` | decoder-only | no wire position; excluded from the IEI index |
| IEI present, `OPTIONAL` | `MessageType.Optional` | indexed by IEI; condition rule, if any, still applies |
| IEI present, `CONDITIONAL` | `MessageType.Conditional` | indexed by IEI; a condition rule is required |
| IEI present, `MANDATORY` | mandatory IEI | **rejected at Load** |
| IEI present, unspecified/other | invalid | rejected at Load |
| no IEI, `MANDATORY` | header or mandatory imperative part | split by the selector boundary |
| no IEI, not mandatory | invalid | rejected at Load |

The engine does not implement mandatory IEI codec this round. The declaration
is rejected with the existing stable error code `UNSUPPORTED_FORMAT`, at
`Load`, with the message and field identified. No new error code was created.
The rejection happens before a `MessageType` can be returned, so a mandatory
IEI cannot enter the optional IE dispatch path or a partial execution plan.

`MessageType` now exposes:

- `Optional` — optional IEI-bearing occurrences only;
- `Conditional` — conditional IEI-bearing occurrences only;
- an internal `ieFields` index containing both classes in the message's
  canonical `encoding_order`. Decode/Encode use this combined index, while the
  two exported slices preserve the distinction.

Every non-decoder wire field must now declare `encoding_order`. Duplicate
`encoding_order` values in one message are rejected at Load. This makes the
mandatory occurrence order explicit and deterministic; the engine no longer
falls back to declaration order or field number for an ordered field.

## Formal schema evidence

The CA full DescriptorSet at PR #42 head `8925690` (SHA-256
`6d965cb63a6ca289595fd124e7a8e3f0dda45fc00dd3b28ff831c44e6fa836f1`) contains:

| Item | Count |
|---|---:|
| Top-level NAS message fields with `(nas)` | 670 |
| Mandatory non-IEI fields | 304 |
| — header part (through the selector) | 234 |
| — mandatory imperative part (after the selector) | 70 |
| Optional IEI fields | 362 |
| Conditional IEI fields | 3 |
| Decoder-only fields | 1 |
| **Mandatory IEI fields** | **0** |
| Optional/conditional non-IEI fields | 0 |
| Messages with mandatory/optional interleaving | 0 |
| Wire fields missing `encoding_order` | 0 |
| Messages with duplicate wire `encoding_order` | 0 |

All 3 conditional IEI fields declare a condition rule. Therefore the new
classification rules do not change the formal Full Descriptor Load result; the
full descriptor still loads with default `LoadOptions{}` and produces
`Optional=362`, `Conditional=3`, `Header=234`, `Mandatory=70`.

No mandatory IEI is present in the current formal CA schema, so this round does
not affect the current Full Descriptor Load. The rejection path is exercised
with synthetic fixture mutations in `TestMandatoryIEIClassificationIsFailClosed`.

## Tests

- `TestMandatoryIEIClassificationIsFailClosed`:
  - an existing mandatory field gains an IEI → `UNSUPPORTED_FORMAT`;
  - an existing optional IE becomes mandatory → `UNSUPPORTED_FORMAT`;
  - an IEI-bearing field with unspecified presence → `INVALID_DESCRIPTOR`;
  - a conditional IEI field without a condition rule → `INVALID_DESCRIPTOR`.
- `TestConditionalIEIClassification`: a condition-bearing optional IE changed to
  conditional presence is classified in `Conditional`, remains in the combined
  IEI index, and round-trips with caller context; without context it fails with
  `MISSING_CONTEXT`.
- `TestWireOrderMustBeExplicitAndUnique`: missing or duplicate `encoding_order`
  fails at Load.
- `TestFullDescriptorLoadFromEnvironment` asserts the formal classification
  counts and that no mandatory IEI is present.

## Remaining work

Implementing mandatory IEI framing in a later phase requires:

1. accepting the presence class only when the wire format combination is
   implemented;
2. checking the expected IEI value against the declared `iei` for each
   mandatory occurrence;
3. deriving a deterministic mandatory order from `encoding_order` plus the
   selector boundary;
4. exercising the path with explicit synthetic mandatory-IEI fixtures.

Until then, rejection at Load is the intended fail-closed outcome.
