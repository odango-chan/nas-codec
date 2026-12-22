# Phase 2-D.3 Round 3 — fixed value-plan boundaries and IPv6/IPv4v6 connection paths

## Scope

The Round 2 capability model still blocked the IPv4v6 and IPv6 connection
layouts. The blocking member was the non-terminal one-of message
`Ipv6AddressAndPrefix` inside the `ipv6-address-or-prefix` conditional block.
That value-plan message has no element layout and no message-level fixed-size
metadata, but its fields declare fixed bit coordinates: a 16-octet IPv6 address
and a 1-octet prefix length, for 17 octets total. The engine previously treated
any layout-less message member without fixed message metadata as open-ended,
so the one-of step failed outside a terminal position.

Round 3 adds a generic fixed-value-plan inference and uses it to make these
fixed nested message members bounded. This unblocks the IPv6/IPv4v6 connection
one-ofs and the port-range blocks that follow them.

## Implementation

- `fixedValuePlanOctets` computes a fixed encoded size for a nested value-plan
  message only when all of the following hold:
  - no element layout, no wire-meta `ValueOctets`, no IE metadata, and the
    message is not a dispatchable NAS message;
  - no oneofs, lists, maps, message/group/string/float/double fields;
  - no conditions, counts, length derivations, placement positions, variable
    positions or length-width rules;
  - no ProtoBuf explicit presence, no optional/conditional NAS presence;
  - every field is explicitly `value_source: wire` and has fixed bit
    coordinates;
  - wire fixed-bit regions are included only when they begin within the field
    extent; a region that starts at or beyond the field extent is an optional
    extension octet and does not enlarge the inferred value.
  The returned size is the maximum declared bit extent rounded up to octets.
- `fixedMessageValueOctets` falls back to this inference after its existing
  wire-meta and IE fixed-size checks.
- `deriveValueOctets` uses the inferred size for value-plan messages, so a
  trailing default field is still present as its declared zero octets and a
  17-octet `Ipv6AddressAndPrefix` member stays 17 octets even when
  `prefix_length` is zero.
- The inference remains fail-closed: messages without explicit wire metadata,
  with variable-length fields, or with a non-fixed bit plan keep the previous
  open-ended behavior. The synthetic `P2D2BUnsupportedChild` now also carries a
  variable bytes field, so the existing fail-closed test still exercises a
  genuinely unbounded message child rather than only the metadata guard.

## Tests

### Direct formal layouts

`TestPhase2D3EFormalIpv6ConnectionAddressAndPrefix` covers
`R-IPV6-CONNECTION-INFORMATION-LAYOUT`:

- IPv6 address plus one port range;
- IPv6 prefix with length 64 plus one port range;
- IPv6 prefix with length 0 and no port range (the fixed 17-octet path);
- IPv6 address with no port range (the zero-valued sibling discriminator).
- IPv6 address with zero port ranges (count 0).

`TestPhase2D3FFormalIpv4v6ConnectionLayout` covers
`R-IPV4V6-CONNECTION-INFORMATION-LAYOUT`:

- IPv4 address plus IPv6 address;
- IPv4 address plus IPv6 prefix of length 0;
- IPv4 address plus IPv6 prefix of length 64 with both IPv4 and IPv6 port
  ranges;
- IPv4 address absent with IPv6 address present;
- IPv4 address with two IPv4 port ranges and IPv6 absent.

### Public wire paths

`TestPhase2D3GFormalNon3gppConnectionBranchesPublicWire` builds full
`PduSessionModificationRequest` values and verifies these branches:

| Branch | Fixed expected wire (header and IE length included) |
|---|---|
| IPv6 address and one port range | `2e0101c97c001b021902aabb02<addr>0101020304` |
| IPv6 prefix length 0, no port range | `2e0101c97c0017021502aabb01<addr>00` |
| IPv4v6, IPv4 address and IPv6 address | `2e0101c97c001a031802aabb090a000001<addr>` |
| IPv4v6, IPv4 address, IPv6 prefix 0, both port ranges | `2e0101c97c0025032302aabb350a0000010101020304<addr>000105060708` |
| Ethernet, no VLAN tag | `2e0101c97c000c050a02aabb00010203040506` |
| Ethernet, VLAN tag | `2e0101c97c000e050c02aabb010102030405061234` |

`<addr>` is `20010db8000000000000000000000001`.

`TestPhase2D3GFormalNon3gppMultiDevicePublicWire` encodes two Ethernet devices
in one `Non3gppDeviceInformation` value:

```
2e0101c97c0017050a02aabb000102030405060a02ccdd00060504030201
```

The existing Round 2 IPv4 public path plus these tests cover all four
non-3GPP connection variants (`IPv4`, `IPv6`, `IPv4v6`, `Ethernet`), the
Ethernet VLAN block in both states, and the repeated device list with two
entries. Every public test also decodes the wire, checks the nested fields and
re-encodes to the same bytes.

## Capability model

The conditional-block inventory now reports:

- **25 of 35** complete conditional-block layouts;
- **53 of 64** conditional-block child sequences;
- **15 of 64** formal wire-tested conditional blocks (from the D.2-B baseline
  4/64, plus the PayloadContainer event/multiple-payloads blocks and the IPv4
  connection blocks from D.3/Round 2, plus the IPv6, IPv4v6 and Ethernet
  blocks in this round).

The newly complete layouts are `R-IPV4V6-CONNECTION-INFORMATION-LAYOUT` and
`R-IPV6-CONNECTION-INFORMATION-LAYOUT`; the new capable blocks are their
`ipv6-address-or-prefix-block` steps. The earlier D.5 overclaims for the
IPv4v6/IPv6 address-or-prefix blocks and the CIPHERING container had been
withdrawn because the model at that time was too permissive. Round 3
re-establishes the two IPv6 address-or-prefix blocks through fixed value-plan
boundaries and public-wire evidence, with a different block set; the CIPHERING
container claim remains withdrawn.

## Promotions

The independent review confirmed all eight of these promotions:

- `R-IPV6-CONNECTION-INFORMATION-LAYOUT`
- `R-IPV4V6-CONNECTION-INFORMATION-LAYOUT`
- `R-ETHERNET-CONNECTION-INFORMATION-LAYOUT`
- `R-COUNT-NON-3GPP-IPV6-PORT-RANGES`
- `R-COUNT-NON-3GPP-IPV4V6-IPV4-PORT-RANGES`
- `R-COUNT-NON-3GPP-IPV4V6-IPV6-PORT-RANGES`
- `R-NON-3GPP-DEVICE-LAYOUT`
- `R-NON-3GPP-DEVICE-INFORMATION-LAYOUT`

The resulting rule totals are
`SUPPORTED 413 / PARTIAL 399 / UNSUPPORTED 18 / SCHEMA_INCOMPLETE 3`.

## Independent review

`reviewer-round3` reviewed commit
`6da9c871e31f407baf3c2ac9e76b59153e255d2a` against the pinned descriptor and
returned **GO** with no HIGH findings. It independently confirmed:

- the capability counts 25/35 layouts and 53/64 blocks, with the two new
  `ipv6-address-or-prefix-block` keys and the two new complete layouts;
- 32 qualifying nested value-plan messages (not 33), all genuinely fixed after
  applying the final narrow criteria; `ExtendedCagId` is correctly excluded by
  the `value_source` guard and already has an explicit element layout;
- every expected public wire, including indicator bits, 17-octet IPv6
  address/prefix values with a zero prefix length, IPv4v6 indicator values
  `0x09`/`0x11`/`0x35`, Ethernet indicator values and VLAN octets, the
  two-device outer value, IE lengths, and the context map;
- all eight proposed promotions are justified; no other rule should be
  promoted from this commit alone because the other newly fixed messages lack
  targeted public-wire evidence.

The review raised one latent MEDIUM and several LOW items, all handled in the
follow-up commit `3c238fcc5b9fdd69f57f5ee32d1d38788ad5f55f`:

- **MEDIUM (latent):** a future fixed region starting beyond the produced field
  extent could be an optional extension octet and should not enlarge an
  inferred fixed size. The inference now ignores regions that begin at or
  beyond the field extent. No current formal message has such a region.
- **LOW:** the synthetic fail-closed test became dependent on the
  `value_source` guard. `P2D2BUnsupportedChild` was given a variable bytes
  field and the synthetic descriptor was regenerated, so the test again
  exercises a genuinely unbounded child.
- **LOW:** the inventory's `wireTestedBlocks` list was missing
  `R-IPV6-CONNECTION-INFORMATION-LAYOUT#ipv6-port-range-block`; added.
- **LOW:** extra boundary cases were added: IPv6 zero port ranges; IPv4v6 with
  the IPv4 address absent and an IPv6 address present; IPv4v6 with two IPv4
  port ranges and IPv6 absent.
- **LOW:** the review's count of 32 qualifying messages is recorded here; the
  earlier working estimate of 33 is not used.
- **LOW:** this report, the rule matrix rows, promotion record and final
  totals are committed together in the documentation commit.

## Remaining limitations

1. Fixed-value-plan inference is intentionally narrow. Value-structure messages
   containing strings, non-repeated message fields, oneofs or length-derived
   scalars outside an element layout remain unsupported; value-structure one-of
   support is still a separate gap.
2. The pinned descriptor has 32 qualifying fixed nested value-plan messages;
   this round verified the IPv6/IPv4v6 connection and non-3GPP public paths.
   A broader audit of the other newly fixed messages and any element layouts
   or public paths that could now become executable is still needed.
3. Type 1 `LENGTH_WIDTH NONE` / shared discriminator octet, layout-level
   `DELEGATED_PAYLOAD`, CAG trailing-octet tolerance, cross-message count
   ordering, the 65,536-element cap fixture, non-terminal unframed bytes and
   TAI-list containers with multiple open-ended partial-list elements remain.

## Verification

Local, `GOWORK=off`, without the formal descriptor:

- `go build ./...` — PASS
- `go vet ./...` — PASS
- `go test -count=1 ./...` — PASS
- `go test -count=1 -race ./...` — PASS

With `NAS_CODEC_FULL_DESCRIPTOR` and `CA_NAS_DESCRIPTOR` set to the pinned formal
descriptor:

- `go test -count=1 ./...` — PASS
- `go test -count=1 -race ./...` — PASS

Implementation commits: `6da9c871e31f407baf3c2ac9e76b59153e255d2a` and
`3c238fcc5b9fdd69f57f5ee32d1d38788ad5f55f`. CI run `51129682115` (first commit)
succeeded and CI run `51133499441` succeeded on the review-fix commit. The
documentation tip and final CI are recorded by the PR
body.
