# NAS P2 message matrix — 58 messages from the fixed loaded Descriptor (2026-12-26)

This is a repo-side P2 inventory following Owner v0.17. It enumerates the 58
top-level messages returned by production `Schema.Load` for the fixed ca-schemas
PR #52 Descriptor (SHA-256
`358028E28380F468D3FE24177C68C0D530D4CDD4CB87B4EEAB190AC988C52E84`).

Machine-readable matrix:
[nas-p2-message-matrix-20261226.csv](nas-p2-message-matrix-20261226.csv).

## Columns

`message`, `message_type_code`, `epd`, `direction`, `significance`,
`header_fields`, `mandatory_fields`, `optional_fields`, `conditional_fields`,
`total_fields`, `clause`, `table`.

The counts are loaded `MessageType.Header/Mandatory/Optional/Conditional/Fields`
lengths; `clause`/`table` are the Schema metadata for the message.

## Summary from the real Load output

- 58 top-level messages.
- direction: 29 network-to-UE, 26 UE-to-network, 3 both.
- significance: 57 dual, 1 local.
- 362 optional fields and 3 conditional fields total.
- 39 messages have at least one optional field; 3 messages have at least one
  conditional field.

## Scope and gaps

- This is a structural inventory of messages, not a per-message proof of
  protocol conformance or Runtime coverage.
- It does not list the seven outer IE formats or rule-kind counts; those need a
  separate generic Schema-language inventory (see
  [nas-p2-rule-inventory-20261226.md](nas-p2-rule-inventory-20261226.md)).
- The matrix includes only top-level dispatchable messages from
  `Schema.Messages()`, not nested IE value messages.
- No claim is made that all message paths are executable, supported or proved.
- The Ciot-specific P1/P2 matrix remains
  [ciot-instance-p1-p2-requirement-matrix-20261226.md](ciot-instance-p1-p2-requirement-matrix-20261226.md).
