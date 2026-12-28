# NAS P2 gap register (repo-side, 2026-12-26)

This is a repo-side P2 gap register derived from the fixed ca-schemas PR #52
Descriptor's real `Schema.Load` output. It complements the 58-message matrix and
the 833-rule readiness CSV.

Sources:
[nas-p2-rule-readiness-20261226.csv](nas-p2-rule-readiness-20261226.csv),
[nas-p2-rule-inventory-20261226.md](nas-p2-rule-inventory-20261226.md),
[ciot-instance-p1-p2-requirement-matrix-20261226.md](ciot-instance-p1-p2-requirement-matrix-20261226.md).

## Known rule-readiness gaps

- **3 incomplete rules**
  - `R-5GMM-SOR-GAD-SHAPE-DESCRIPTION` (delegated_structure): shape description
    width depends on TS 23.032 shape type; descriptor fixes the start after the
    type but not the end.
  - `R-DELEGATED-UNKNOWN-PACKET-FILTER-COMPONENT` (delegated_structure): an
    unknown packet-filter component type has unknown value length and boundary;
    strict engine must fail closed instead of guessing.
  - `R-NON-3GPP-DELAY-BUDGET-ENTRY-LAYOUT` (element_layout): delay budget entries
    are concatenated without an outer count or per-entry length; a packet-filter
    list boundary is not derivable.
- **114 delegated rules**
  - 113 delegated_structure
  - 1 element_layout
- **258 semantic-only rules**
  - all are conditional rules with external/context policy semantics; they are
    outside the stateless structural Codec and require explicit context policy.

## Protocol gaps found for the Ciot instance

- **#127 / ca-schemas #57**: reserved DDX=3 is accepted by Runtime in CP and
  location branches while Lean `LegalCiot` requires `ddx < 3`.
- **#133**: TS 24.501 says other data type values are spare and "shall be
  ignored"; Runtime currently returns `ONEOF_SELECTION` for data type 3.

## Other known limits

- Seven outer formats: top-level fields observed V/TV/LV/TLV/LV-E/TLV-E plus
  unspecified; format T was not observed in this snapshot's top-level fields.
- `DELEGATED_PAYLOAD` layout step was not observed in element-layout steps; the
  Runtime reports `ErrDelegationRequired` when a delegated payload step is
  reached.
- Ciot direction is not represented in the Lean model; no direction-specific
  test exists.
- T0 Load fidelity and T8 Go Runtime refinement remain open.

This register is an inventory of gaps, not a claim that every listed item is a
Runtime bug or that the list is exhaustive.
