# P1 — Schema language specification draft (repo-side, 2026-12-26)

This is a repo-side P1 draft following Owner v0.17 direction. It records the
Schema language constructs and their intended semantics from the actual
metadata types and Runtime interpretation code. It is not a completed formal
specification and does not replace the Owner's Google Docs.

Source anchors: `metadata.go`, `condition.go`, `layout_*.go`, `length_*.go`,
`schema.go`, and ca-schemas PR #52 `nas_rules.proto` / `nas_5gmm_ies.proto`.

## 1. Core syntax

A loaded Schema is derived from a FileDescriptorSet plus the embedded rule
registry. The syntax currently includes:

- message metadata: name, specification, clause, table, message type code,
  EPD, direction, significance, mandatory/optional IE counts, schema version,
  field-number policy, mandatory-header presence policy;
- IE/wire metadata: value min/max octets, repetition, layout rule ID, fixed bit
  regions (octet, MSB, width, value, spec reference);
- field metadata: field number/name, kind, IEI/width, format, category,
  presence, encoding order, length indicator, value min/max octets, bit
  coordinates, value source, repetition, element layout rule, count source,
  discriminator source, placement rule, value bounds, length-width rule,
  length derivation rule, delegation rule, consistency rule, wire role,
  decoder-only flag;
- rule kinds: conditional, element layout, placement, length width, alternate
  IEI, count, length derivation, consistency, delegated structure;
- layout step kinds: fixed octets, field, length field, discriminator, oneof
  variant, repeated element, conditional block, end, delegated payload.

## 2. Domain constants observed in Runtime

| Concept | Constants |
|---|---|
| presence | mandatory=1, optional=2, conditional=3 |
| length indicator | none=0, one-octet=1, two-octet=2, not-IW=-1 |
| condition scope | encode=1, decode=2, both=3 |
| presence relation | necessary-only=1, sufficient-only=2, biconditional=3, advisory=4 |
| condition operators | is-true=1, is-false=2, equals=3, not-equals=4, in=5, not-in=6, present=7, absent=8 |
| direction | unspecified=0, MS-to-network=1, network-to-MS=2 |
| rule kinds | conditional=1, element-layout=2, placement=3, length-width=4, alternate-IEI=5, count=6, length-derivation=7, consistency=8, delegated-structure=9 |
| layout steps | fixed-octets=1, field=2, length-field=3, discriminator=4, oneof-variant=5, repeated-element=6, conditional-block=7, end=8, delegated-payload=9 |

These are implementation-level constants; a formal specification should give
them names and independent meanings rather than rely only on integers.

## 3. Semantics to define (P1 acceptance criteria)

For each construct, the eventual spec must state:

1. **Well-formedness**: valid references, required fields/coordinates, coherent
   bounds, no ambiguous ownership, finite/bounded recursion, closed condition
   expressions, declared context flags only.
2. **Independent meaning**: what the construct means on a value/wire without
   referring to Runtime success.
3. **Encoding/decoding rule**: order, bit/byte consumption, length/count/limit
   interaction, presence and oneof selection, error/fail-closed behavior.
4. **Composition rule**: how conditional blocks, repeated elements, nested
   messages, placement segments and delegated payloads compose.
5. **Runtime correspondence obligation**: which Go function implements it and
   what theorem must relate the independent semantics to that function.

## 4. Current evidence / gaps

- Loaded Ciot metadata gives concrete instances of message/field metadata,
  bit coordinates, value bounds, oneof/shared discriminator, condition
  bindings, layout steps, length derivation and occurrence framing.
- `CiotDescriptorInstantiationProof`, `CiotDescriptorRulesProof`,
  `CiotFirstOctetProof` and `CiotOccurrenceSnapshotProof` are fixed-instance
  Lean snapshots, not generic Schema language semantics.
- Generic `WF`/`SemDecode`/`SemEncode` remain a draft; no theorem yet defines
  all nine rule kinds or all nine layout step kinds.
- DELEGATED_PAYLOAD and some rule/readiness/context cases remain unsupported or
  unproven generically.
- `conditionOpPresent`/`Absent`, advisory relations, semantic-only context flags
  and external-state separation need explicit formal semantics and failure
  policy.
- `Load` fidelity for all metadata/rule constructs is open (T0).
- The actual Runtime interprets these constructs through Go code; Go
  refinement is open (T8).

## 5. Next P1 work

1. Give a formal AST/IR for messages, fields, rules and layout steps.
2. Define `WF` and independent semantics for each rule kind/layout step.
3. Prove Ciot as a small instance of the generic semantics.
4. Prove `Load` reflection and Go correspondence separately.

This document is a requirements draft; it is not a proof of Schema language
completeness.
