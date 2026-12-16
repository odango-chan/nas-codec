# Independent review — Round 1

Date: 2026-12-16

An independent, read-only review was performed on the frozen branch before the
commit. The reviewer ran the Go test, race, vet and format gates and the
environment-gated full-descriptor tests, and inspected the diff against
`origin/main`.

## Result

**No blockers.** The reviewer confirmed:

- Registry v5 loads natively; `SupportedRegistryVersions` cannot make an
  unimplemented generation acceptable.
- The header/mandatory classification is correct: 234 header fields (228
  dispatchable plus 6 wrapper fields), 70 mandatory imperative fields (44 V =
  36 message-valued + 8 spare halves, plus 26 LV/LV-E).
- Selector offset derivation, shared half-octets, wrapper non-dispatchability
  and rule-reference validation behave on the reviewed snapshot.
- The committed framing descriptor contains only the synthetic fixture, the
  public contract and `descriptor.proto`; no CA schema data was copied.
- The formal ca-schemas descriptor SHA-256 matches the expected digest and the
  ca-schemas tree was not modified.

## Findings and disposition

| # | Severity | Finding | Disposition |
|---|---|---|---|
| 1 | Minor | The full `AuthenticationRequest` spot check decoded a mandatory V octet of `0x00`, so it did not assert the mandatory V value. | **Fixed.** The spot vector is now `7e00560b020102`; it asserts `ng_ksi.nas_key_set_identifier == 3`, `ng_ksi.tsc == true` and `spare_half_octet_2 == 0`, in addition to the ABBA value and byte-identical round trip. |
| 2 | Minor | The reviewer could not see a `length_width_rule_id` dependency in the engine-facing rule metadata and suggested the docs overstate three length-derivation dependencies. | **Investigation found a real metadata bug.** The schema and the descriptor rule payloads do declare the three dependencies, but `convertLengthDerivationRule` read the non-optional proto3 string with `optString`, which returns empty for a no-presence scalar. It now uses `getString`. A v5 synthetic `LENGTH_WIDTH` + `LENGTH_DERIVATION` pair covers the read and Load validation. The three length-derivation rules and three fields that declare the dependency are both recorded. |
| 3 | Minor | Fixed V field paths ignored `Field.Condition` and `Field.Delegation`, while the LV/LV-E path checked them. | **Fixed.** Both fixed V decode and encode paths now evaluate conditions and check delegation executability. The full schema has no such rules on these 44 V fields, so this is generic fail-closed hardening. |
| 4 | Nit | Mandatory LV/LV-E framing used `FieldMeta.Format` without validating `length_indicator`. | **Fixed.** Load now rejects mandatory LV/LV-E fields whose declared `length_indicator` is not one or two octets respectively. |
| 5 | Nit | Documented full-descriptor commands selected only the Load test. | **Fixed.** The commands now use `-run '^TestFullDescriptor'`, which includes the Load test and the limited AuthenticationRequest spot check. |

## Residual scope statement

The review and the round-1 acceptance remain **Load and framing** evidence. The
limited AuthenticationRequest spot check is not a full NAS Decode/Encode result,
and OpenAMSM C-oracle remains NOT_RUN.

## Follow-up confirmation

A read-only follow-up review confirmed that all five findings were resolved and
that no blocker remains. The follow-up reran the Go test, race, vet and format
gates and the environment-gated `^TestFullDescriptor` suite.

One non-blocking future note remains: fixed-V field conditions are evaluated
inline during decode, so a future schema whose condition references a later
fixed-V sibling would evaluate before that sibling is populated. The reviewed
full schema has no condition or delegation rules on its header or mandatory V
fields, so this does not affect Round 1.
