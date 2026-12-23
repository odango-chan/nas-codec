# Phase 2-D.3-C Round 2 — Sequential derived count fields

## Scope

The D.3-C count work validated a count field after the element was decoded and
derived counts for repeated layout elements. One formal shape was still
blocked: a count-derived scalar `FIELD` step with a `bit_width` but no
`bit_octet`. The formal `number_of_ipv4_port_ranges` and
`number_of_ipv6_port_ranges` fields use this shape. They occupy the next octet
at the current cursor and are derived from the following port-range list.

The block-level inventory still showed the IPv4 address layout as partially
blocked and the IPv6/IPv4v6 port-range blocks as blocked solely by the missing
count field. Supporting the sequential count shape is therefore a generic
count-derivation improvement, not a message-specific patch.

## Implementation

- `sequentialCountFieldOctets` accepts a `FIELD` step only when it has no
  `bit_octet`, has a documented `bit_width`, uses an octet-aligned MSB (absent
  or 8), and the width is a whole number of octets from 1 through 8. Other
  widths or non-aligned MSBs fail closed.
- **Encode** resolves the count rule from the step or field metadata, derives
  the count from the repeated list through the shared `deriveCount` path,
  enforces the count bounds and scalar range, verifies that the derived count
  fits the declared sequential octet width and that the count rule names this
  step's own field, writes the big-endian value at the current cursor, and
  captures the field length for named-length rules. The caller's count value is
  not trusted; a conflicting value is replaced by the derived value on the
  wire.
- **Decode** resolves the same rule, reads the sequential octets at the cursor,
  sets the scalar, validates its range, registers a pending count check so the
  final count is validated after the entire element is read, and advances the
  cursor and `maxEnd`. A count larger than the available list elements fails
  during the element-count list read; a truncated sequential field fails with
  `TRUNCATED`.
- Existing absolute bit-coordinate scalars, length-derived scalars, bytes
  fields, message fields and repeated fields keep their existing paths.

## Tests

`TestPhase2D3CFormalSequentialPortRangeCount` executes the formal
`R-IPV4-CONNECTION-INFORMATION-LAYOUT` directly:

- IPv4 address plus one port range, with a conflicting caller count of `0x7F`;
  the wire count is derived as `1`;
- address only (port-range block absent; the count and list are absent);
- port-range block only (the sequential count starts at the next octet after
  the indicator);
- two port ranges (derived count `2`, two list elements);
- a present port-range block with zero ranges (derived count `0`);
- a count larger than the available ranges (`count=2`, one range) fails with
  `TRUNCATED`;
- a count rule that names another field fails with `INVALID_DESCRIPTOR`.

`TestPhase2D3CFormalNon3gppDeviceIPv4PublicWire` constructs a full
`PduSessionModificationRequest` and verifies the fixed public wire:

```
2e0101c97c000f010d02aabb03c00002010101020304
```

The IE is `0x7C`, two-octet value length `000F`; its value has
`pdu_session_type` IPv4, one non-3GPP device entry whose length is `0D`, an
identifier of `AABB`, and an IPv4 connection with both indicator bits, address
`C0000201`, derived port-range count `01`, and one port range `0102`–`0304`.
The test then decodes the wire, checks the nested fields and re-encodes to the
same bytes. The caller context sets every declared `PduSessionModificationRequest`
context flag false except
`ue_requests_qos_differentiation_change_for_non_3gpp_devices=true`. No context
is inferred from the wire.

The public test also covers two negative cases:

- omitting the derived count field while `ipv4_port_range_present=true` fails
  with `MISSING_MANDATORY`: the wire value is derived, but the ProtoBuf field
  still participates in its conditional-presence rule;
- a public wire with an understated count (`0` and one trailing port range)
  fails with `TRUNCATED`. The public message path therefore does not accept a
  count/list mismatch even though a raw element decode may report a shorter
  consumed length.

`TestSequentialCountFieldWidthOverflow` unit-tests the sequential width
capacity guard: 255 fits one octet, 256 does not, 65535 fits two octets, 65536
does not, and negative counts are rejected.

The capability inventory now reports **23 of 35** complete conditional-block
layouts and **51 of 64** conditional-block child sequences. The newly counted
complete layout is `R-IPV4-CONNECTION-INFORMATION-LAYOUT`; its
`ipv4-address-block` and `ipv4-port-range-block`, plus the IPv4v6/IPv6
port-range blocks, are counted capable. The IPv4v6 and IPv6 complete layouts
remain blocked by the non-terminal open-ended IPv6 address/prefix one-of.

## Coverage and promotions

The independent review confirmed these rule promotions on the strength of the
public wire and direct tests:

- `R-COUNT-NON-3GPP-IPV4-PORT-RANGES`: COUNT, same-message count derived and
  validated on public Encode/Decode;
- `R-IPV4-CONNECTION-INFORMATION-LAYOUT`: ELEMENT_LAYOUT, public wire with both
  conditional blocks and direct cases for address-only, port-range-only, zero
  and two ranges;
- `R-LENGTH-NON-3GPP-DEVICE`: LENGTH_DERIVATION, following-octets entry length
  in the public non-3GPP device wire;
- `R-LENGTH-NON-3GPP-DEVICE-ID`: LENGTH_DERIVATION, named identifier length in
  the same wire;
- `R-NON-3GPP-DEVICE-PORT-RANGE-ELEMENT`: ELEMENT_LAYOUT, the 2-octet low and
  high limits in the public port-range list.

`R-NON-3GPP-DEVICE-INFORMATION-LAYOUT` and `R-NON-3GPP-DEVICE-LAYOUT` remain
Partial: their IPv4 branch is now public-wire verified, but the IPv6 and
IPv4v6 connection branches still contain the unsupported non-terminal
open-ended IPv6 address/prefix one-of.

The rule totals become `SUPPORTED 405 / PARTIAL 407 / UNSUPPORTED 18 /
SCHEMA_INCOMPLETE 3` from the previous `SUPPORTED 400 / PARTIAL 412`.

## Independent review

`reviewer-d3c-round2` reviewed `138a8c2..57ef7cc`, ran the targeted formal
tests and verified the fixed wire bytes and context map independently. It
found no HIGH or MEDIUM issue and confirmed the 23/35 and 51/64 model delta
and the five promotions. It raised five LOW items:

1. A sequential count could exceed its declared octet width when a future
   descriptor declared a larger count-rule maximum. This is now guarded by
   `sequentialCountFitsWidth` and covered by
   `TestSequentialCountFieldWidthOverflow`.
2. The count rule was not checked to name the same field as the layout step.
   This is now guarded by `validateSequentialCountRuleField` and a formal
   negative subtest.
3. A derived count field still obeys its conditional-presence rule; omitting
   the field fails with `MISSING_MANDATORY`. The public test now asserts this
   behavior.
4. A public wire with an understated count fails with `TRUNCATED`; the public
   test now covers it. A raw element decode may return a shorter consumed
   length, which is the documented element-boundary contract.
5. The static inventory does not resolve ancestor-source one-of
   discriminators and therefore under-reports `R-NON-3GPP-DEVICE-LAYOUT`. The
   runtime resolves the ancestor source and the public IPv4 wire passes.

Review-fix commit: `ca76a55` (with `57ef7cc` as the feature commit).

## Remaining limitations

1. Sequential count widths that are not a whole number of octets, or that carry
   a non-octet-aligned MSB, remain fail-closed. No formal rule currently uses
   such a shape.
2. At the end of Round 2 the IPv6 and IPv4v6 address/prefix one-of still needed
   a generic bounded decoding rule when the selected message member could
   consume the remaining element octets but was not the terminal step. Round 3
   resolved this with fixed value-plan boundaries; see
   [phase2d3-round3-fixed-value-plan.md](phase2d3-round3-fixed-value-plan.md).
3. The original residual gaps remain: type 1 `LENGTH_WIDTH NONE` shared
   octet, layout-level `DELEGATED_PAYLOAD`, value-structure one-ofs and
   non-layout message/string/length-derived scalar fields, CAG trailing-octet
   tolerance, cross-message count decode ordering, the 65,536-element fixture,
   non-terminal unframed bytes asymmetry and TAI-list containers with multiple
   open-ended partial-list elements.
4. A derived count field remains subject to its conditional-presence rule in
   the ProtoBuf message. A caller must supply the field (a placeholder is
   replaced by the wire-derived count); omitting it fails with
   `MISSING_MANDATORY`.
5. The static inventory model does not resolve ancestor-source one-of
   discriminators and can under-report such layouts. Runtime execution
   resolves the ancestor through the live scope stack; this is verified by the
   public `Non3gppDevice` path.

## Verification

Local, `GOWORK=off`, without the formal descriptor:

- `go build ./...` — PASS
- `go vet ./...` — PASS
- `go test -count=1 ./...` — PASS
- `go test -count=1 -race ./...` — PASS
- `TestSequentialCountFieldWidthOverflow` — PASS

With `NAS_CODEC_FULL_DESCRIPTOR` and `CA_NAS_DESCRIPTOR` set to the pinned formal
descriptor:

- `go test -count=1 ./...` — PASS
- `go test -count=1 -race ./...` — PASS

Feature commit: `57ef7cc03695f4dbd38637f26019cf5a70789941`.
Review-fix and implementation HEAD:
`ca76a5505b19615813ea30e272adf5d805b019e7`.
CI run: [51121195273](https://github.com/odango-chan/nas-codec/actions/runs/51121195273)
— success.
