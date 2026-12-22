# Phase 2-D.5: Generic One-of Members and Discriminator Octets

Phase 2-D.5 extends the declarative layout interpreter with the one-of and
discriminator forms the formal contract already declares. The implementation
stays generic: member selection is driven by declared discriminators,
conditions and delegated boundaries; no message name or rule ID is used as a
wire selector.

## Commit

- Phase 2-D.5 implementation commit: `7c16b13`.
- Base: `960a686` (Phase 2-D.3-C review fixes).
- No message-name or rule-ID special case and no `proto.Marshal` NAS encoder was
  added.

## One-of member selection

Decode now selects a one-of member by the first applicable declared mechanism:

1. a numeric discriminator read by a preceding `DISCRIMINATOR_OCTET` step;
2. a numeric discriminator compared with a sibling source field;
3. a member's conditional-presence rule evaluated with live scope resolution;
4. a fallback member protected by a delegated boundary.

Ambiguous matches fail with `ONEOF_SELECTION`. A fallback member is accepted
only when its delegated structural rule has a known, executable boundary.
Encode uses the selected ProtoBuf one-of member and validates its declared
discriminator/condition or delegated fallback before writing.

## Member representations

The selected member is encoded and decoded according to the member's own
declared shape:

- **message members** with an element layout, a fixed value size or a value
  field plan; terminal open-ended members use the element value limit, while
  non-terminal open-ended members still require a named length or a bounded
  member;
- **bytes members** with octet-aligned bit coordinates or with terminal
  unframed bytes (a named length is honored when present);
- **scalar members** with bit coordinates for enum, bool and integer kinds.

The encode path and decode path use the same member layout resolution,
including a field-level layout rule before the message's value layout rule.
The existing sibling-field discriminator behavior and the synthetic one-of
fixture remain compatible.

## Terminal variants without an inner length

A terminal `ONE_OF_VARIANT` no longer requires an internal `LENGTH_FIELD`. The
element value limit frames the member when no named length is present. This
unblocks terminal variants such as:

- the terminal discriminator-selected member of a packet filter component;
- a terminal unframed-bytes member selected by a condition;
- a terminal message member whose own layout is self-delimiting or covered by
  the enclosing element.

Non-terminal one-of members still fail closed when their member value is
open-ended and no named length can bound it. A preceding following-octets
length establishes the element end, not a per-member end, so it is not treated
as an unconditional member boundary.

## Discriminator octet

`NAS_LAYOUT_STEP_KIND_DISCRIMINATOR_OCTET` now executes in both directions:

- Encode resolves the selected member's numeric discriminator and writes the
  declared number of octets, zero-extended in network order, at the current
  cursor.
- Decode reads the declared discriminator width and carries the value to the
  following one-of variant. A discriminator with no matching member and no
  fallback fails with `ONEOF_SELECTION`.
- A discriminator that is read but never consumed by a one-of variant fails
  when the element ends.

## Condition value semantics

The condition evaluator now treats a proto3 implicit-presence scalar as
readable for `FIELD_VALUE` comparisons even when its value is the default zero.
Presence conditions still use the proto presence policy. This is required for
formal selectors such as `protection_scheme_id = NULL_SCHEME` and other
type/value discriminators whose zero value is a valid branch.

## Delegated boundaries

Layout `FIELD` steps for bytes fields now check a declared
`DELEGATED_STRUCTURE` rule's executability before framing the opaque value.
Known-boundary delegated bytes are preserved at field level; unknown or
INCOMPLETE delegated rules fail closed. The layout-level
`DELEGATED_PAYLOAD` step kind has no formal instances and remains explicitly
unsupported.

## Formal verification added

All tests below use the external formal descriptor and direct formal layout
execution:

- `TestPhase2D3EFormalPacketFilterComponentDiscriminatorOctet`
  - match-all component: discriminator octet only, zero value octets;
  - IPv4 address/mask component: discriminator plus a value-field message;
  - unknown discriminator: fail-closed `ONEOF_SELECTION`.
- `TestPhase2D3EFormalSorContainerConditionalOneofs`
  - `sor_data_type` selects the ACK members of four one-ofs;
  - scalar bit-coordinate members for flags;
  - a terminal message payload member.
- `TestPhase2D3EFormalSuciImsiBytesOneof`
  - condition-selected terminal unframed-bytes member (`msin_digits`).
- `TestPhase2D3EFormalTaiListPartialOneof`
  - condition-selected terminal message member with nested PLMN/TAC message
    fields.

Each test asserts fixed expected layout bytes, decodes them, verifies the
selected member and re-encodes the decoded message to the same bytes.

## Capability model changes

The formal encode-capability model now reflects condition-based one-of
selection, scalar bit members, bytes members, message members and the
discriminator-octet step. It reports:

- **23 of 35** conditional-block layouts are statically encode-capable;
- **51 of 64** conditional-block child sequences are statically encode-capable.

The newly complete layout relative to D.3-C is
`R-5GMM-CIPHERING-DATA-SET-LAYOUT`. Newly capable blocks include
`R-5GMM-CIPHERING-DATA-SET-LAYOUT#tais-list-block`,
`R-5GMM-ODACD-DEFINITION-LAYOUT#standardized-category-block`,
`R-5GMM-SOR-ADDITIONAL-PARAMETERS-LAYOUT#sor-snpn-si-block`, and the IPv4v6/IPv6
address-or-prefix blocks.

## Coverage and promotion status

No formal rule is promoted to SUPPORTED in Phase 2-D.5. The new capabilities
are verified through direct formal layout tests, but no new public NAS wire
path is verified for them. The rule-level totals therefore remain:

- `SUPPORTED 400 / PARTIAL 412 / UNSUPPORTED 18 / SCHEMA_INCOMPLETE 3`.

The newly capable layouts remain Partial until a public message path is
verified.

## Residual gaps

The following remain explicitly fail-closed or unverified:

1. Type 1 `LENGTH_WIDTH` `NONE` / shared discriminator octet semantics for the
   Service-level-AA embedded type 1 IE. The type 1 path currently fails at the
   length-width check instead of guessing the shared-octet layout.
2. Layout-level `DELEGATED_PAYLOAD` steps (zero formal instances).
3. Value-structure messages without an element layout that contain one-ofs,
   non-repeated message fields, string fields or length-derived scalars. These
   block some enclosing public message paths for the new one-of capabilities.
4. The D.3-C review residuals: CAG superfluous-trailing-octet tolerance,
   cross-message count deferral when a target list has not been decoded yet,
   the 65,536-element cap fixture, and non-terminal unframed bytes asymmetry.

## Verification commands and results

Local, `GOWORK=off`:

- `go build ./...` - PASS
- `go vet ./...` - PASS
- `go test -count=1 ./...` (no formal descriptor) - PASS
- `go test -count=1 ./...` (with formal descriptor) - PASS
- `go test -count=1 -race ./...` (no formal descriptor) - PASS
- `go test -count=1 -race ./...` (with formal descriptor) - PASS

## Remaining work

1. Real NAS corpus regression.
2. Final independent review and final report.
3. Public wire paths for the new one-of/discriminator capabilities, if the
   enclosing message or value structure becomes executable.
