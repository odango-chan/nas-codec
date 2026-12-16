# Decision proposal — D-02 bit-coordinate origin

Date: 2026-12-16
Status: **proposal for Owner confirmation**; the public contract was not changed.

## Proposed decision

Freeze the following coordinate origins:

| Object | Coordinate origin | `bit_octet` | `bit_msb` |
|---|---|---|---|
| Top-level NAS message field (header or mandatory imperative part) | start of the NAS message | 1-based octet | 1-based bit (1 = least significant bit of the octet) |
| Field inside an IE Value Structure | start of the IE value part | 1-based octet | 1-based bit |
| Field inside a nested message value / oneof variant value | start of that nested value part | 1-based octet | 1-based bit |
| Field inside a layout element | start of that element value | 1-based octet | 1-based bit |

Bits are read from the declared starting bit toward bit 1 of the first octet and
then from bit 8 toward bit 1 of following octets, as already stated by the
contract. Coordinates are not inherited from a parent value: each nested value
part and layout element has its own origin.

## Verification against the formal descriptor

Descriptor: CA full 5GMM + 5GSM set at PR #42 head `8925690`, SHA-256
`6d965cb63a6ca289595fd124e7a8e3f0dda45fc00dd3b28ff831c44e6fa836f1`.

### Top-level NAS fields

- 670 top-level fields with `(nas)` metadata across 58 NAS messages.
- 102 top-level fields declare explicit bit coordinates; they occur in 39
  messages:
  - 76 header fields (including shared half-octet fields) in 38 messages;
  - 26 mandatory imperative `V` fields in 13 shared-half groups.
- The remaining 158 header fields and 18 mandatory `V` fields use the declared
  fixed-octet `V` framing; their positions follow sequentially from the start
  of the NAS message (header) or from the end of the fixed header (mandatory
  block).
- The header bit layout has no gaps, no overlaps and no unaligned end. The
  message-type selector is one octet at a byte boundary in every message.
- Selector offsets derived from this layout are octet index 2 for 37 messages
  and octet index 3 for 20 messages (0-based indices; 57 dispatchable messages,
  one wrapper).

Examples that establish the top-level origin:

- `AuthenticationRequest.security_header_type` is declared at
  `bit_octet=2`, `bit_msb=4`, `bit_width=4`. It is the low nibble of NAS message
  octet 2, not octet 2 of an IE value.
- `AuthenticationRequest.spare_half_octet` is the high nibble of the same NAS
  message octet 2.
- `AuthenticationRequest.ng_ksi` is declared at `bit_octet=4`, `bit_msb=4`,
  `bit_width=4`, and `spare_half_octet_2` is its high-nibble partner. The fixed
  header is three octets, so these are the two nibbles of NAS message octet 4.
- `AuthenticationRequest.message_type` has no explicit bit coordinates and
  follows the first two octets sequentially; its derived selector offset is 2
  (zero-based), i.e. message octet 3. `PduSessionEstablishmentAccept` has a
  three-octet header and a derived selector offset of 3.

### IE Value Structure fields

Examples that establish the value-part origin:

- `NasKeySetIdentifier.nas_key_set_identifier` is at `bit_octet=1`,
  `bit_msb=3`, `bit_width=3`; `tsc` is at `bit_octet=1`, `bit_msb=4`,
  `bit_width=1`. Both are fields of the IE value part starting at its own
  first octet.
- `FiveGsRegistrationType.five_gs_registration_type_value` is at value octet
  1, bits 3..1, and `for` is bit 4 of the same value octet.
- `Snssai.sst` is at value octet 1, `sd` at value octet 2 with width 24,
  `mapped_hplmn_sst` at value octet 5 and `mapped_hplmn_sd` at value octet 6.
  These offsets are relative to the `Snssai` IE value part, not to the NAS
  message header.

### Nested message and layout step inheritance

The current engine has one origin per value interpretation:

- a message-typed mandatory `V` field's bytes are extracted as its own value
  part and decoded with that slice as offset zero (`decodeFixedFields` /
  `encodeFixedFields`);
- a oneof variant value is sliced from the declared length and decoded/encoded
  with that slice as origin zero (`decodeOneofVariant` / `encodeOneofVariant`);
- a repeated element layout receives the slice starting at the current
  element (`decodeRepeatedElement` / `encodeRepeatedElement`), and layout
  `FIELD` steps read the element's field coordinates relative to that slice;
- a nested layout step starts at the cursor position of its containing layout.

There is no bit-offset inheritance from an enclosing NAS message or IE. A
nested message's `bit_octet=1` means its own first value octet.

## Selector offset

The selector offset is not computed by summing field widths. `buildHeaderLayout`
derives the header bit layout from declared bit coordinates, using the declared
sequential fixed-octet `V` framing only for fields whose coordinates are omitted
by the schema. `SelectorOffset` is the selector's derived `bitOffset / 8`, and
Load rejects a selector that is not one octet at a byte boundary. The formal
57 dispatchable messages all have a unique selector and offsets 2 or 3; no
header-region gap or overlap was found.

## Contract observation and minimal proposal

The current comment for `NasFieldMetadata.bit_octet` says:

> `bit_octet` is the 1-based octet inside the value part where the field starts

That wording describes IE value structures and does not explicitly state the
top-level NAS message origin. The engine's use of top-level coordinates relative
to the NAS message start is the working semantics. The minimal contract change
would be **clarification only**, with no new field and no wire/behavior change:

> `bit_octet` is a 1-based octet offset from the start of the containing value:
> the NAS message start for top-level NAS message fields, and the IE value-part
> (or nested value-part / layout-element) start for fields of an IE value
> structure.

This clarification should be applied only after Owner confirmation. This round
does not modify `contracts/nascodec/v1/nas_options.proto`.

## Open points for Owner

- The formal descriptor's message-type selector and most full-octet header
  fields omit explicit bit coordinates and rely on the declared sequential `V`
  framing. The engine derives them deterministically, but a stricter future
  requirement that the selector itself carry explicit `bit_octet`/`bit_msb`/
  `bit_width` would require a ca-schemas metadata change, not a codec change.
- The global `variable_position` exception is not part of this decision; it
  remains as declared by the relevant field metadata.
