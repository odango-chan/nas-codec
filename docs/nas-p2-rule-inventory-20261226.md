# NAS P2 rule/layout/format inventory from fixed loaded Descriptor (2026-12-26)

This is a repo-side P2 structural inventory from real `Schema.Load` for the fixed
ca-schemas PR #52 Descriptor. It complements the 58-message matrix and is not a
conformance or coverage proof.

Raw output:
[nas-p2-rule-inventory-20261226.txt](nas-p2-rule-inventory-20261226.txt).
Per-rule readiness CSV:
[nas-p2-rule-readiness-20261226.csv](nas-p2-rule-readiness-20261226.csv)
([gap summary](nas-p2-rule-readiness-20261226.md)).

## Rule counts

- total rules: 833
- by kind:
  - conditional 380
  - element layout 205
  - placement 10
  - length width 3
  - alternate IEI 8
  - count 28
  - length derivation 82
  - consistency 2
  - delegated structure 115
- by readiness:
  - executable 458
  - delegated 114
  - incomplete 3
  - semantic-only 258
- conditional rules: 122 executable + 258 semantic-only (380 total)
- element layout: 203 executable + 1 delegated + 1 incomplete
- delegated structure: 113 delegated + 2 incomplete

## Layout step counts

Across all loaded element-layout rules (recursively including nested steps):

- field 447
- length field 79
- discriminator 1
- oneof variant 29
- repeated element 80
- conditional block 64
- end 205

No `fixed octets` or `delegated payload` step was observed in this loaded
Descriptor's element-layout rules.

## Top-level field formats

Across `MessageType.Fields` for the 58 top-level messages:

- unspecified 1
- V 278
- TV 56
- LV 8
- TLV 201
- LV-E 18
- TLV-E 108

Format T is not observed in top-level fields in this snapshot.

## Condition bindings

- total bindings: 490
- by relation: necessary-only 76, sufficient-only 206, biconditional 207,
  advisory 1
- by scope: encode 175, both 315

## Scope

These are counts from the fixed loaded metadata. They do not establish that all
rules are semantically correct, executable through Runtime, or covered by Lean.
The Ciot-specific requirements are in
[ciot-instance-p1-p2-requirement-matrix-20261226.md](ciot-instance-p1-p2-requirement-matrix-20261226.md).
