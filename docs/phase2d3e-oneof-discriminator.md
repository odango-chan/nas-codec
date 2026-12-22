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
- `TestPhase2D3EFormalZeroValuedSiblingDiscriminator`
  - implicit-presence enum value 0 selects the discriminator-0 member, and the
    discriminator-1 branch also round-trips.
- `TestPhase2D3EFormalAncestorDiscriminatorSource`
  - a member selected by a discriminator field in an ancestor message, with a
    full length-delimited `Non3gppDevice` round-trip.

Each test asserts fixed expected layout bytes, decodes them, verifies the
selected member and re-encodes the decoded message to the same bytes.

## Capability model changes

The formal encode-capability model now reflects condition-based one-of
selection, scalar bit members, bytes members, message members, the
discriminator-octet step and the true enclosing tail context of each conditional
block. After the review corrections it reports:

- **22 of 35** conditional-block layouts are statically encode-capable;
- **47 of 64** conditional-block child sequences are statically encode-capable.

The earlier 23/35 and 51/64 counts were based on a block-tail context and a
one-of consumption analysis that were too permissive. The corrected model no
longer counts the IPv4v6/IPv6 address-or-prefix blocks, the SOR update-data
PLMN-list block or the CIPHERING-data-set TAI-list block. The direct
TAI-list partial one-of test still covers a single partial-list branch, but the
CIPHERING container's repeated open-ended partial-list elements are not
considered completely delimited.

The later Round 2 sequential-count work raises the model to 23/35 layouts and
51/64 blocks; the newly complete layout is
`R-IPV4-CONNECTION-INFORMATION-LAYOUT`. See
[phase2d3c-round2-sequential-counts.md](phase2d3c-round2-sequential-counts.md).

The later Round 3 fixed value-plan work raises the model to 25/35 layouts and
53/64 blocks. The newly complete layouts are
`R-IPV4V6-CONNECTION-INFORMATION-LAYOUT` and
`R-IPV6-CONNECTION-INFORMATION-LAYOUT`, and the new capable blocks are their
`ipv6-address-or-prefix-block` steps. The D.5 claims for those blocks were
withdrawn when the model was corrected; Round 3 re-establishes them with
fixed-boundary support and public-wire evidence. The CIPHERING container claim
remains withdrawn. See
[phase2d3-round3-fixed-value-plan.md](phase2d3-round3-fixed-value-plan.md).

## Coverage and promotion status

No formal rule is promoted to SUPPORTED in Phase 2-D.5. The new capabilities
are verified through direct formal layout tests, but no new public NAS wire
path is verified for them. The rule-level totals therefore remain:

- `SUPPORTED 400 / PARTIAL 412 / UNSUPPORTED 18 / SCHEMA_INCOMPLETE 3`.

The newly capable layouts remain Partial until a public message path is
verified.

## Post-review corrections (D.4/D.5 review)

The independent D.4/D.5 review (range `0903457..1d360a1`) found no
message-name/rule-ID special-casing and confirmed the D.4 self-referential
fallback and the `960a686` D.3-C fixes. It identified these issues, which were
addressed in the follow-up:

- **HIGH: zero-valued sibling discriminator.** The encode-side source check used
  proto presence, so an implicit-presence enum/bool value 0 could not select its
  discriminator-0 member while Decode could. Source availability now follows
  the same implicit-zero rule as `FIELD_VALUE` conditions. The LP-WUSPS test
  round-trips type 0 to the paging-subgroup member and type 1 to the
  paging-probability member.
- **MEDIUM: discriminator source kinds.** The source kind and source message are
  no longer ignored. `SIBLING_FIELD`, `EMBEDDED_IEI` and an unspecified source
  with a declared field use that field in the current message;
  `ANCESTOR_FIELD` resolves the named source message through the active scope
  stack; `WIRE_TYPE_OCTET` requires a discriminator octet written by a preceding
  step; unknown kinds fail closed. The formal ancestor-source test round-trips a
  length-delimited `Non3gppDevice` entry selected by
  `Non3gppDeviceInformation.pdu_session_type`.
- **MEDIUM: block capability overclaim.** Conditional block capabilities are
  evaluated in the enclosing tail context, and the generic may-consume analysis
  now handles `ONE_OF_VARIANT`. The corrected static model is 22/35 layouts and
  47/64 blocks; the previous CIPHERING/IPv4v6/IPv6 capability claims are removed.

The low-severity latent items were also addressed: the fallback encode path
again rejects a typed or condition-selected match, one-of variant steps honor
`ElementLayoutRuleID`, and Encode validates `LengthFromField` on the same terms
as Decode.

## Residual gaps

The following remain explicitly fail-closed or unverified:

Round 3 resolved the previously non-terminal IPv6 address/prefix member through
fixed value-plan boundaries; the IPv6/IPv4v6 connection layouts and the
IPv6/IPv4v6/Ethernet non-3GPP public branches now have public-wire evidence.
The gaps below remain.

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
5. TAI-list containers with multiple open-ended partial-list elements are not
   counted as completely encodable. The direct TAI-list partial one-of test
   covers a single partial-list branch; the repeated-container split remains
   unverified.

## Verification commands and results

Local, `GOWORK=off`:

- `go build ./...` - PASS
- `go vet ./...` - PASS
- `go test -count=1 ./...` (no formal descriptor) - PASS
- `go test -count=1 ./...` (with formal descriptor) - PASS
- `go test -count=1 -race ./...` (no formal descriptor) - PASS
- `go test -count=1 -race ./...` (with formal descriptor) - PASS

## Remaining work

1. Public wire paths for the remaining one-of/discriminator capabilities, if the
   enclosing message or value structure becomes executable. The
   IPv6/IPv4v6/Ethernet non-3GPP paths are now public-wire verified in Round 3.
2. A context-complete real corpus replay; the v0.4 archive lacks caller contexts
   for the newer schema and is recorded in the overnight report.
