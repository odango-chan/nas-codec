# Phase 2-D.3-C: Length and Count Derivation

Phase 2-D.3-C makes the NAS element-layout interpreter execute the length and
count rules that the formal contract already declares. The work stays inside
the declarative interpreter: no message-name switches, no 3GPP field offsets
and no `proto.Marshal` wire path were added.

## Commits and base

- Base commit: PR #11 head `034b5deb6a8263b6fd5fcf183771c6faf89a39e2`
  (PR #11 remains unmerged).
- Phase 2-D.3-C commit: `9e02772` on
  `feat/phase2d3-generic-codec-overnight-20261222`.
- Cumulative Draft PR: <https://github.com/odango-chan/nas-codec/pull/12>.

## Implemented semantics

### Following-octets lengths across multiple steps

`LENGTH_FIELD` is no longer paired with only the immediately following value
step. A `FOLLOWING_OCTETS_IN_ELEMENT` measure now covers every octet after the
length field up to the end of the element:

- multiple following fields and conditional blocks;
- nested message layouts whose values are part of the element;
- fields that describe inner lengths themselves.

Encode reserves the length placeholder at the field's position, encodes the
remaining steps, then backfills the measured value after the element size is
known. Decode records the declared element end and rejects a decoder cursor that
does not finish exactly at that end.

### Named-field measures

A `NAMED_FIELD_OCTETS` rule captures the encoded size of the named field and
uses it when the length field is finalized. The capture supports:

- bytes fields;
- message-valued fields, including their element boundaries;
- repeated message/scalar fields;
- scalar octet spans such as a 16-bit counter.

Named measurements are resolved after all steps have run, so the measured field
may follow the length field or occur outside a conditional block that contains
the length field. Length-derived scalar `FIELD` values with bit coordinates
(for example identifier lengths) use the same mechanism.

### Constant and discriminator measures

`CONSTANT_OCTETS` measures may be selected by a discriminator case. Encode
checks the following content against the declared constant before writing the
length value. Decode resolves the same case and rejects a length value that does
not match the constant. Other discriminator cases may fall back to following or
named measurement.

### Boundaries, one-of variants and nesting

- A following-octets or constant measure establishes the element end for
  terminal one-of variants.
- A one-of variant without any declared element boundary still fails with
  `UNSUPPORTED_RULE`; the engine does not guess a boundary.
- Nested outer/inner lengths (a following outer length containing a named inner
  scalar length) are resolved independently.
- The length derivation honors rule-declared dynamic length width and
  `includes_length_field_itself`.
- Length values continue to be range-checked against the field's declared
  scalar bounds.

### Count consistency

- A decoded count field is validated after the whole element has been read, so
  the count may precede the list it counts.
- The same count evaluator is used by Encode and Decode.
- A count rule may name a list field in another reachable message instance. The
  instance is resolved through the live scope stack (current message, ancestor
  or direct child); ambiguous instances fail closed. An absent reachable child
  contributes an empty list.
- Constant and discriminator case sources are honored.
- `R-COUNT-QOSRULE-PACKET-FILTERS` executes its constant and cross-message list
  cases, but the containing `R-QOSRULE-LAYOUT` is still blocked by
  `PLACEMENT`, `DISCRIMINATOR_OCTET`, an unbounded one-of child and an
  `INCOMPLETE` delegated child.

## Review remediation included

The D.3-A/B independent review findings were addressed in the D.3-C change set
and the post-review follow-up:

- the may-consume analysis now recognizes guaranteed length boundaries and
  repeated element layouts;
- bare conditional message and fixed-bytes `FIELD` steps that are not inside a
  `CONDITIONAL_BLOCK` fail closed instead of being skipped by Encode only;
- repeated bytes/string elements require an octet-aligned start/width and use
  exactly `width / 8` value octets;
- repeated scalar widths of 64 bits no longer trip the overflow check, and
  widths above 64 fail closed;
- fixed bytes Decode validates declared value octets;
- the inventory test again asserts the wire-tested block set;
- the layout recursion guard has an explicit test.

An explicit synthetic over-limit count fixture for the 65,536-element cap is
still a residual test gap; the guard remains in the decode path.

## Post-review follow-up (commit 960a686)

An independent review of the delivered D.3-C commits found a zero-count defect
and several latent asymmetries. They were fixed in commit `960a686`:

- `number_of_optional_ies` and other implicit-presence proto3 count fields with
  value zero were rejected by Decode as "missing". Count-source availability
  now treats an implicit-presence scalar's default zero as readable;
  `TestPhase2D3CFormalPayloadContainerMultiplePayloadsZeroOptionalIE` covers the
  zero-optional-IE wire `7e00680f000601000301aabb` end to end.
- The fixed-bytes Decode path now performs the declared value-octet validation
  that Encode already performed.
- `includes_length_field_itself` is now symmetric for named measures: Decode
  subtracts the length field's own span before checking the measured field.
  The synthetic `P2D3CInclusive` fixture covers a named inclusive length.
- Cross-message count list references validate the target field even when the
  child message instance is absent.

The review also identified residual semantic gaps that are tracked explicitly:

- some CAG length rules state that superfluous trailing octets are ignored;
  the generic following-length check still requires an exact end (the affected
  rules remain Partial);
- cross-message count validation can still run before an ancestor list is
  decoded if the count field is in a child decoded first (latent; no current
  formal wire path);
- no over-limit fixture for the 65,536-element cap has been added;
- non-terminal unframed bytes FIELD steps remain encodable but not decodable.

## Synthetic fixture and tests

`testdata/schema/phase2d3c.proto` and its generated descriptor are original
synthetic material, not 3GPP content. The fixture covers:

- a following length spanning scalar fields and a conditional block, with and
  without the block;
- named lengths for bytes, a scalar span, a nested outer/inner pair and a
  repeated list;
- a length field inside a conditional block that measures a list outside it;
- discriminator-selected constant and following measures;
- length-derived scalar `FIELD` values and a repeated 64-bit scalar;
- cross-message count derivation and mismatch rejection;
- bare conditional message/fixed-bytes `FIELD` failures;
- octet-aligned and non-aligned repeated bytes elements;
- explicit depth-guard errors.

Tests: `phase2d3c_test.go`
(`TestPhase2D3CLengthDerivationRoundTrip`,
`TestPhase2D3CLengthDerivationFailures`,
`TestPhase2D3CLayoutDepthGuard`).

CI regenerates the fixture with `scripts/gen-phase2d3c-fixture.sh` and compares
the generated descriptor with the checked-in one.

## Formal Descriptor evidence

### Public wire path

`TestPhase2D3CFormalPayloadContainerMultiplePayloads` builds a
`DlNasTransport` with `payload_container_type = MULTIPLE_PAYLOADS`. The wire
value contains:

- `number_of_entries`;
- a length-delimited `PayloadContainerEntry`;
- `number_of_optional_ies` and `payload_container_type` in the shared octet;
- one length-delimited optional IE;
- terminal entry contents.

The test asserts a fixed wire, decodes it, and re-encodes it byte-for-byte. This
path makes the whole `R-5GMM-PAYLOAD-CONTAINER-LAYOUT` chain public-wire
verified (combined with the earlier event-notification and payload-content
tests).

`TestPhase2D3CFormalPayloadContainerMultiplePayloadsZeroOptionalIE` adds the
zero optional-IE case (`7e00680f000601000301aabb`), exercising the implicit
scalar count value 0 and the zero-length repeated list.

### Direct formal layout execution

`TestPhase2D3CFormalSnssaiTimeValidityWindow` executes
`R-SNSSAI-TIME-VALIDITY-WINDOW-LAYOUT` with following content of 16, 17 and 25
octets, exercising the parent length-conditioned recurrence block and the
recurrence-end-time block.

`TestPhase2D3CFormalExtCagAdditionalInfo` executes
`R-5GMM-EXT-CAG-ADDITIONAL-INFO-ELEMENT` with and without the conditional time
validity information. It covers a 16-bit following length, a message child, the
shared svii/tvii octet, a nested repeated list and the nested count field.

### Inventory

At the end of D.3-C, the static capability model reports:

- 49 of 64 conditional-block child sequences;
- 22 of 35 complete conditional-block layouts.

Newly complete layouts include the ext-CAG entry/additional-info pair, the
extended rejected-NSSAI entry/partial-list pair, mapped-SNSSAI content, NSAG and
ODACD SNSSAI values, the PayloadContainer chain, rejected-NSSAI entries, SOR
PLMN list and SNPN SI, MBS TMGI session ID, protocol-description entries,
received-MBS information and the SNSSAI time-validity window.

The public-wire-verified layouts among these are the PayloadContainer chain;
the SNSSAI window and ext-CAG additional-info are direct-layout-verified. The
remaining complete layouts have no public formal wire path yet.

After the Phase 2-D.4/D.5 review corrections the same model reports 47 of 64
block sequences and 22 of 35 complete layouts; see
[phase2d3e-oneof-discriminator.md](phase2d3e-oneof-discriminator.md).

## Coverage changes

`docs/rule-coverage-matrix.md` now records:

- `SUPPORTED 399 / PARTIAL 413 / UNSUPPORTED 18 / SCHEMA_INCOMPLETE 3`;
- 7 supported element layouts, 3 supported count rules and 5 supported length
  derivation rules.

Promoted with public wire evidence:

- `R-5GMM-PAYLOAD-CONTAINER-LAYOUT`
- `R-5GMM-PAYLOAD-CONTAINER-MULTIPLE-LAYOUT`
- `R-5GMM-PAYLOAD-CONTAINER-ENTRY-LAYOUT`
- `R-5GMM-PAYLOAD-CONTAINER-OPTIONAL-IE-LAYOUT`
- `R-5GMM-PAYLOAD-CONTAINER-ENTRY-COUNT`
- `R-5GMM-PAYLOAD-CONTAINER-OPTIONAL-IE-COUNT`
- `R-5GMM-PAYLOAD-CONTAINER-ENTRY-LENGTH`
- `R-5GMM-PAYLOAD-CONTAINER-OPTIONAL-IE-LENGTH`

No other formal rule was promoted. The delegated entry/optional value rules
remain Partial because the opaque payload semantics are outside this phase.

## Verification commands and results

Local, `GOWORK=off`:

- `go build ./...` - PASS
- `go vet ./...` - PASS
- `go test -count=1 ./...` (no formal descriptor) - PASS
- `go test -count=1 ./...` (with formal descriptor) - PASS
- `go test -count=1 -race ./...` (no formal descriptor) - PASS
- `go test -count=1 -race ./...` (with formal descriptor) - PASS

## Remaining work

1. Phase 2-D.4 and Phase 2-D.5 are recorded in
   [phase2d3d-iphc-self-reference.md](phase2d3d-iphc-self-reference.md) and
   [phase2d3e-oneof-discriminator.md](phase2d3e-oneof-discriminator.md).
2. Real NAS corpus regression.
3. Final independent review, PR update and final report.

## Round 2 — sequential derived count fields

A later round added generic sequential count-derived scalar FIELD support (no
`bit_octet`, whole-octet width) and a public `PduSessionModificationRequest`
non-3GPP device IPv4 wire path. It promotes five rules and raises the current
model to 23/35 complete conditional-block layouts and 51/64 child sequences;
rule totals are `SUPPORTED 405 / PARTIAL 407 / UNSUPPORTED 18 /
SCHEMA_INCOMPLETE 3`. See
[phase2d3c-round2-sequential-counts.md](phase2d3c-round2-sequential-counts.md).
