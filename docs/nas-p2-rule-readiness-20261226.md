# NAS P2 rule readiness gap inventory (2026-12-26)

This is a repo-side P2 gap inventory from real `Schema.Load` for the fixed
ca-schemas PR #52 Descriptor. It lists all 833 rules with kind, readiness,
spec reference, summary and structure counts.

CSV:
[nas-p2-rule-readiness-20261226.csv](nas-p2-rule-readiness-20261226.csv).
Cross-gap summary:
[nas-p2-gap-register-20261226.md](nas-p2-gap-register-20261226.md).

## Readiness totals

- executable: 458
- delegated: 114
- incomplete: 3
- semantic-only: 258

## Gap sets

### Incomplete (3)

- `R-5GMM-SOR-GAD-SHAPE-DESCRIPTION` — delegated_structure
- `R-DELEGATED-UNKNOWN-PACKET-FILTER-COMPONENT` — delegated_structure
- `R-NON-3GPP-DELAY-BUDGET-ENTRY-LAYOUT` — element_layout

### Delegated (114)

- delegated_structure: 113
- element_layout: 1

### Semantic-only (258)

All semantic-only rules are conditional rules (kind conditional). These are
context/external-state rules, not executable message-local structural rules.

## Scope

The CSV is a structural readiness listing, not a proof of Runtime coverage,
Schema correctness or formal completeness. Readiness labels come from the
loaded rule registry; semantic-only rules are outside the stateless structural
Codec and require explicit context policy. See the Ciot P1/P2 matrix for the
first instance gaps and #127/#133 for open protocol decisions.
