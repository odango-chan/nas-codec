# Generic stateless Codec — formal semantics and proof design (2026-12-26)

This is the response to the Owner direction in
[Master #50 comment 8082604279](https://github.com/odango-chan/nas-codec/issues/50#issuecomment-8082604279).
It is a design and inventory document, not a new theorem claim. Existing Lean
proofs and Draft PRs are retained unchanged. No new isolated numbered lemma was
added after the direction; the next work should fill gaps in the dependency
chain below.

## 1. Baseline

| Item | Pin / count |
|---|---|
| nas-codec design baseline commit | `e053af699f608f461257ea7328a98f99330b0bef` |
| Runtime tree | unchanged from accepted `3cadb1057beb3359c482086eae0d3fa986ab2e21` to `e053af6` (only `corpus_integrity_test.go` differs among Go files) |
| ca-schemas Schema snapshot | PR #52 head `be93b0e826e3b5a890b65d1e3ef0a8af444ba605` |
| Formal snapshot after core append composition PR | 87 proof modules, 372 theorem declarations, 357 `#print axioms` audits |
| Latest formal Draft PR | [#150](https://github.com/odango-chan/nas-codec/pull/150), sequential core append composition, head `f7f69a10f80988290c252dd53cdf2acaad209173`, CI SUCCESS |
| Integration PR | [#38](https://github.com/odango-chan/nas-codec/pull/38), OPEN / Draft, exact-head CI SUCCESS |
| Full theorem inventory | [formal-theorem-inventory-20261226.csv](formal-theorem-inventory-20261226.csv) |

The 372-row inventory CSV is the machine-readable companion to this document.
It contains every theorem declaration at this snapshot with file, line,
statement, direct theorem calls/callers, a mechanical triage status, the
intended upper-goal path, and the current gap. It is not a claim that all 372
theorems are part of one completed proof.

## 2. What the current formal work does and does not establish

The existing Lean package establishes many useful *abstract* facts: finite
bit/byte operations, length and boundary arithmetic, fixed-width field-list
round trips, abstract placement shift properties, condition truth tables,
abstract scope/instance resolution, abstract dispatch/registry facts, and
abstract error/fuel models.

It does **not** yet establish the statement the Owner asked for: for every
well-formed Schema accepted by the generic stateless Codec, actual execution
matches an independently defined semantics. In particular:

- no definition of the generic Descriptor/rule syntax and independent wire
  semantics exists as a single model;
- no theorem connects the abstract models to `Schema.Decode` / `Schema.Encode`;
- no theorem connects `Load` to a separately defined `WF` predicate;
- no theorem covers whole-message variable-length, conditional, repeated,
  nested, Placement and shared-octet execution in one semantics;
- the current F07 round trips are micro-message models, not the full
  Descriptor-driven Codec;
- the current F08 fuel model is an abstract resource model, not a proof of the
  actual Go loop implementation or its error-code paths;
- passing NAS samples, formal-descriptor tests and CI is empirical evidence,
  not a generic completeness theorem.

The NAS messages remain useful as an expressiveness test and as concrete
adapters for the generic model. They are not the definition of the model.

## 3. Proposed independent semantic model

The following is a design draft in mathematical / Lean-like notation. Names
are proposals; no file in this document is claimed to compile.

### 3.1 Syntax

```text
Octet      := Nat with value < 256
Wire       := List Octet
Bit        := Nat
Ctx        := Map String Bool          -- only declared context flags

MessageId  := qualified name
FieldId    := (MessageId, field number or name)
RuleId     := String

inductive Value where
  | nat (n : Nat)
  | bytes (bs : Wire)
  | message (m : Message)
  | list (vs : List Value)
  | absent

Message := Map FieldId Value             -- typed ProtoBuf-level value
```

`Desc` is the generic Descriptor/rule graph read from the FileDescriptorSet
and its NAS metadata/rule registry. It contains, without referring to Go
functions:

- `messages`: message names, direction, EPD/message-type/selector metadata,
  header layout and field order;
- `fields`: kind, cardinality, presence, IEI/format/length-width metadata,
  fixed bit region, and references to length/count/layout/condition/placement
  rules;
- `rules`: `Condition`, `ElementLayout`, `LengthWidth`, `Count`,
  `LengthDerivation`, `Placement`, `AlternateIEI`, `Consistency`,
  `Delegated` and the executable/semantic-only distinction;
- `dispatch`: EPD group, selector offset/width and message-type mapping;
- `layout`: ordered `Field`, `LengthField`, `OneOfVariant`, `Repeated`,
  `Nested`, `SharedDiscriminatorOctet`, `Terminator`, `End` steps;
- `context`: the declared context-flag names, kept separate from message-local
  syntax.

### 3.2 Independent well-formedness (`WF`)

`WF(Desc)` must be a predicate on `Desc`, not “`Load` returns success”. Its
conditions should include at least:

1. unique message/field/rule identifiers; every rule/field/message reference
   resolves to an object of the expected kind;
2. every dispatched message has a complete decode/encode plan; header selector
   offset and width are in the header, and the EPD/selector key is unique;
3. each layout step has a determinate boundary: a length, count, terminator,
   fixed width or a finite `End`; no unguarded recursive expansion; every
   nested/repeated layout is bounded by an explicit length/count/finite list;
4. fixed bit regions and declared fields have a consistent owner; shared
   octets have one declared discriminator and one selected variant; fields
   are not accidentally duplicated or placed outside their segment;
5. length/count/derivation references have the required kind and direction,
   count/length bounds are coherent, and the corresponding field is present
   where the rule requires it;
6. condition expressions are closed and well-typed, bindings target declared
   fields, presence relations are one of the three reviewed relations (or the
   declared advisory case), and every external-context operand is a declared
   context flag rather than an undeclared procedure/session state;
7. `AlternateIEI` aliases do not create two valid owners; delegated boundaries
   are explicitly marked and never silently decoded as arbitrary bytes;
8. every declared fixed value/spare/reserved bit and every numeric range is
   representable by its width.

`WF` is an input-domain assumption for the total theorem. The runtime loader
must separately prove that a successful `Load` yields a `Desc` satisfying `WF`
(`load_wf_sound`), and ideally the converse (`load_complete`) where the
Descriptor representation is capable of expressing the same structure.

### 3.3 Input domain and independent semantics

```text
data DecodeResult := ok Message | error Failure
data EncodeResult := ok Wire    | error Failure

SemDecode (D : Desc) (ctx : Ctx) (w : Wire) : DecodeResult
SemEncode (D : Desc) (ctx : Ctx) (m : Message) : EncodeResult
```

`SemDecode` is a compositional function defined from `Desc` alone:

- dispatch from the wire header to a `MessageId`;
- read the header and mandatory fields in declared order;
- read optional/repeated fields using their declared IEI/format and explicit
  length/count/terminator boundaries;
- for shared-octet steps, evaluate the discriminator and select the variant
  before assigning the shared bits;
- for nested/repeated values, recurse on the selected sub-message with the
  enclosing length as an upper bound;
- check length derivations, count rules, fixed bits, numeric ranges,
  one-of selection, placement and consistency;
- evaluate conditions with the three-valued truth table, using only current
  message fields and declared `ctx` flags; unknown is fail-closed;
- reject trailing bytes and every boundary violation.

`SemEncode` is the inverse plan: first check the independently defined legal
message domain, then emit header/fields/variants/lengths/placement in the
declared order. It is deterministic; canonical bytes are defined by this
semantics, not by “whatever the program emits”.

The legal domains are independent predicates:

```text
LegalMessage (D : Desc) (ctx : Ctx) (m : Message) : Prop
LegalWire    (D : Desc) (ctx : Ctx) (w : Wire) : Prop
```

`LegalMessage` contains all field/presence/condition/length/count/placement/
value constraints required for a successful *semantic* encode. `LegalWire` is
defined by `SemDecode` returning an ok message in the legal domain (and by the
declared input byte domain), not by Runtime success. A message/bytes value is
not legal merely because a particular implementation happens to accept it.

Failure is an explicit result class. The draft error classes are:

```text
DispatchError | Truncated | LengthError | MissingRequired | PresenceError
| ValueError | UnknownIEI | DuplicateIEI | UnsupportedRule
| ContextUnknown | ResourceError | InternalError
```

A later refinement theorem maps these abstract classes to the Runtime's
`ErrorCode` values. Error *messages* and offsets need not be byte-identical;
the class and success/failure outcome must be specified.

### 3.4 Equivalence

There are two distinct notions, and the theorem must say which one applies:

- **byte equality** `w₁ = w₂` — only for canonical/byte-preserving wire;
- **semantic equivalence** `w₁ ≡ w₂` — `SemDecode D ctx w₁` and
  `SemDecode D ctx w₂` return the same decoded message/result class (and same
  context domain).

`CanonicalWire(D, ctx)` is defined independently by
`∃ m, SemEncode D ctx m = ok w` (plus the legal-message precondition). A wire
outside `CanonicalWire` may still be legal but non-unique; only semantic
equivalence is required for it. Typed message round-trip equality is equality
of the decoded ProtoBuf-level message, not byte equality.

### 3.5 External history state

External procedure/session/network/history flags are kept in a separate
`Ctx` layer. They are never part of `WF`, `SemDecode`'s local field semantics
or a new Validate API. A theorem that uses them is conditional on an explicitly
supplied, declared context and on the caller's obligations. The stateless core
must not invent or remember such state. The current Schema has 258
semantic-only context-flag condition rules and 122 executable message-local
condition rules; the design keeps those categories separate and does not
promote or delete either category.

## 4. Total theorem draft

The following signatures are the intended top-level statements. `DecodeGo` and
`EncodeGo` denote the actual Go entry points (after a separate Go refinement
model); `SemDecode`/`SemEncode` are the independent semantics above.

```text
theorem load_wf_sound
  (ds : FileDescriptorSet) (S : Schema)
  (hload : Load ds = ok S) : WF (DescOf ds S) := ...

theorem load_metadata_faithful
  (ds : FileDescriptorSet) (S : Schema) (hload : Load ds = ok S) :
    SchemaFields S = DescFields (DescOf ds S) ∧
    SchemaRules  S = DescRules  (DescOf ds S) := ...

theorem decode_total
  (D : Desc) (ctx : Ctx) (w : Wire) :
    ∃ result, SemDecode D ctx w = result := ...

theorem encode_total
  (D : Desc) (ctx : Ctx) (m : Message) :
    ∃ result, SemEncode D ctx m = result := ...

theorem decode_sound
  (D : Desc) (ctx : Ctx) (w : Wire) (m : Message)
  (hwf : WF D)
  (h : DecodeGo D ctx w = ok m) :
    SemDecode D ctx w = ok m ∧ LegalMessage D ctx m := ...

theorem decode_complete
  (D : Desc) (ctx : Ctx) (w : Wire) (m : Message)
  (hwf : WF D)
  (h : SemDecode D ctx w = ok m)
  (hlegal : LegalMessage D ctx m) :
    DecodeGo D ctx w = ok m := ...

theorem decode_error_complete
  (D : Desc) (ctx : Ctx) (w : Wire) (e : Failure)
  (hwf : WF D)
  (h : SemDecode D ctx w = error e) :
    ∃ eGo, DecodeGo D ctx w = error eGo ∧
      ErrorClass eGo = ErrorClass e := ...

theorem encode_sound
  (D : Desc) (ctx : Ctx) (m : Message) (w : Wire)
  (hwf : WF D)
  (h : EncodeGo D ctx m = ok w) :
    SemEncode D ctx m = ok w ∧ LegalMessage D ctx m := ...

theorem encode_complete
  (D : Desc) (ctx : Ctx) (m : Message) (w : Wire)
  (hwf : WF D)
  (hlegal : LegalMessage D ctx m)
  (h : SemEncode D ctx m = ok w) :
    EncodeGo D ctx m = ok w := ...

theorem encode_error_complete
  (D : Desc) (ctx : Ctx) (m : Message) (e : Failure)
  (hwf : WF D)
  (h : SemEncode D ctx m = error e) :
    ∃ eGo, EncodeGo D ctx m = error eGo ∧
      ErrorClass eGo = ErrorClass e := ...

theorem decode_encode_roundtrip
  (D : Desc) (ctx : Ctx) (m : Message)
  (hwf : WF D) (hlegal : LegalMessage D ctx m) :
    SemDecode D ctx (SemEncode D ctx m).get = ok m := ...

theorem encode_decode_canonical
  (D : Desc) (ctx : Ctx) (w : Wire)
  (hwf : WF D) (hcanon : CanonicalWire D ctx w) :
    SemEncode D ctx (SemDecode D ctx w).get = ok w := ...

theorem encode_decode_semantic
  (D : Desc) (ctx : Ctx) (w : Wire)
  (hwf : WF D) (hlegal : LegalWire D ctx w) :
    let w' := (SemEncode D ctx (SemDecode D ctx w).get).get
    w' ≡ w := ...

theorem runtime_decode_refines
  (D : Desc) (ctx : Ctx) (w : Wire) :
    WF D → DecodeGo D ctx w = SpecResult (SemDecode D ctx w) := ...

theorem runtime_encode_refines
  (D : Desc) (ctx : Ctx) (m : Message) :
    WF D → EncodeGo D ctx m = SpecResult (SemEncode D ctx m) := ...

theorem total_codec_correct :
    load_wf_sound ∧ load_metadata_faithful ∧
    runtime_decode_refines ∧ runtime_encode_refines ∧
    decode_total ∧ encode_total ∧
    decode_sound ∧ decode_complete ∧ decode_error_complete ∧
    encode_sound ∧ encode_complete ∧ encode_error_complete ∧
    decode_encode_roundtrip ∧ encode_decode_canonical ∧
    encode_decode_semantic := ...
```

The exact Lean shape may use a result/`Except` type and a refinement relation
instead of literal equality. The important separation is:

- **model correctness** — `SemDecode`/`SemEncode` satisfy soundness,
  completeness, round-trip, failure and termination statements;
- **Descriptor load fidelity** — `Load` produces a model satisfying `WF` and
  faithfully reflects the descriptor/rule graph;
- **Go implementation correspondence** — actual `Schema.Decode`/`Schema.Encode`
  (and later the loop-level implementation) refine the model and error map.

A theorem for one layer must not be presented as a theorem for another layer.

### 4.1 T0–T8 labels (Owner v0.17 decomposition)

Owner comment 8086370483 / Google Docs v0.17 splits total completeness into
T0–T8. The earlier working T0–T5 grouping is superseded by this table; these
are decomposition labels, not additional proved claims.

| Label | Obligation | Main Lean target names |
|---|---|---|
| T0 | Load fidelity: `Load` produces a `WF` model and preserves field paths, bit regions, formats, length bases, conditions, scopes and dispatch keys | `load_wf_sound`, `load_metadata_faithful` |
| T1 | Encode soundness | `encode_sound` |
| T2 | Encode completeness | `encode_complete` |
| T3 | Decode soundness | `decode_sound` |
| T4 | Decode completeness | `decode_complete` |
| T5 | Bidirectional normalization | `decode_encode_roundtrip`, `encode_decode_canonical`, `encode_decode_semantic` |
| T6 | Error rejection consistency | `decode_error_complete`, `encode_error_complete` |
| T7 | Termination and resource bounds | `decode_total`, `encode_total` plus bounded recursion/fuel |
| T8 | Go Runtime refinement | `runtime_decode_refines`, `runtime_encode_refines` |

Each direction has separate soundness and completeness obligations; a
round-trip result alone does not establish either direction's independent
correctness. The current fixed-baseline, T0–T8 status and dependency-closure
report is
[ciot-instance-baseline-and-closure-20261226.md](ciot-instance-baseline-and-closure-20261226.md);
the per-label status is
[ciot-instance-t0-t8-status-20261226.md](ciot-instance-t0-t8-status-20261226.md).

## 5. Dependency graph derived from the total theorem

```text
total_codec_correct
├─ load_wf_sound / load_metadata_faithful
│  └─ Load parsing + Descriptor/rule-graph reflection
├─ runtime_decode_refines / runtime_encode_refines
│  └─ Go implementation correspondence (not yet started)
├─ decode_total / encode_total
│  └─ WF + bounded recursion/iteration + F08 fuel/resource lemmas
├─ decode_sound / encode_sound
│  ├─ F01 bit/byte primitives
│  ├─ F02 length/framing/consumption
│  ├─ F03 placement/disjointness/coverage
│  ├─ F04 condition/presence/branch
│  ├─ F05 scope/instance/nested resolution
│  ├─ F06 dispatch/registry
│  └─ F08 value/error checks
├─ decode_complete / encode_complete
│  ├─ LegalMessage/LegalWire definition
│  ├─ the same F01–F06 components in the converse direction
│  └─ no-missed-input coverage of every declared field/rule
├─ decode_error_complete / encode_error_complete
│  ├─ error classification
│  ├─ decode_total/encode_total
│  └─ soundness + determinism (no other successful outcome)
├─ decode_encode_roundtrip
│  ├─ LegalMessage + encode_sound → CanonicalWire
│  ├─ F07 message-level round-trip / normalization
│  └─ decode_complete
└─ encode_decode_canonical / encode_decode_semantic
   ├─ CanonicalWire / semantic-equivalence definition
   ├─ F07 byte-level round-trip
   ├─ F08 trailing/boundary/error behavior
   └─ F01/F02/F03 layout composition
```

Who supplies the premise for the next step:

- `WF` supplies unique dispatch, resolved rule references, bounded layouts,
  non-overlapping owners and well-typed conditions;
- `decode_sound` supplies `LegalMessage` from a successful decode, which
  enables the message round-trip and canonical-wire arguments;
- `encode_sound` supplies `CanonicalWire` from a successful encode, which
  enables `decode_complete`;
- `decode_error_complete` uses `decode_total` plus the absence of any other
  successful result, not just a sample failure;
- `termination` must be proved from `WF` plus finite input/fuel; the current
  abstract fuel lemmas need to be connected to the actual loops before they
  can serve this edge.

## 6. F01–F08 inventory at this HEAD

The complete theorem-level table is in
[formal-theorem-inventory-20261226.csv](formal-theorem-inventory-20261226.csv).
The table below is the unit-level summary. “Integrated” means the theorem has
a direct theorem caller in another module (a real reference in a compiled proof
body); “local” means callers only in the same module; “reusable” means a module
root with no theorem caller at this snapshot. These are mechanical triage
labels, not a final semantic classification. “Planned path” is design intent,
not a Lean dependency that already exists.

| Unit | Modules | Theorems | Integrated | Local | Reusable root | What exists / path to total goal | Main missing link |
|---|---:|---:|---:|---:|---:|---|---|
| F01 (#40) bit/byte | 8 | 79 | 22 | 28 | 29 | Bit-loop, byte-mask/index, UInt8 bridge, byte update, shared-buffer and fixed-field primitives → field decode/encode soundness | No generic wire-value semantics; no connection to actual Go `readBitsAt`/`writeBitsAt` |
| F02 (#41) length/framing | 9 | 44 | 10 | 4 | 30 | Length-prefix read/encode, following/inclusive boundaries, width selection, count/exact arithmetic → total parser/encoder framing | No runtime LENGTH_WIDTH lookup/derivation; no whole-message variable-length consumption theorem |
| F03 (#42) placement/shared bytes | 8 | 20 | 3 | 7 | 10 | Contiguous validator, shift algebra/structure/membership/bounds/iff, disjointness composition → layout semantics | No R1 Element Layout interpreter; no full shared-octet/placement path theorem |
| F04 (#43) conditions | 9 | 45 | 11 | 0 | 34 | Three-valued AST, branch selection, presence relations, readiness classification/aggregation/outcomes → condition semantics | No actual Descriptor rule-list readiness walk; no evaluator/condition-to-Go connection |
| F05 (#44) scope/nesting | 12 | 32 | 9 | 5 | 18 | Lexical scope, instance stack/tree, resolution soundness/existence/iff/none, tree-path cases → reference/nesting semantics | No actual ProtoBuf graph construction, repeated/nested traversal or real reference evaluator |
| F06 (#45) dispatch/registry | 9 | 35 | 9 | 5 | 21 | EPD/selector lookup, offsets, header selector, registry checker/constructor, dispatch consistency → message selection semantics | No actual descriptor registry construction or full descriptor-to-execution-path coverage |
| F07 (#46) roundtrip | 19 | 74 | 19 | 15 | 40 | Micro-message, two-field, octet-list, optional, packing, byte-list and encoded-length round trips, the Ciot instance/snapshot bundles, a first generic sequential core (fixed/bytes1/bytes2/bytes1Min/bytes2Min) with F02 length-prefix encode/decode connections for all length-prefixed and min-bound constructors plus sequential append composition, and a generic tag-octet variant over core bodies with WF-to-lookup, success and failure characterization → equivalence theorem | Generic core/variant cover only sequential fields and a whole-tag-octet variant; no shared octet, condition, repeated/nested, placement, delegated payload or Go refinement |
| F08 (#47) errors/termination | 13 | 43 | 6 | 2 | 35 | Checked UInt64, bounded slice, rejection, error propagation, fuel traversal, correspondence → total/failure semantics | No actual Go loop/termination bound, no complete Runtime error-code mapping |

Examples of root theorems (full list in the CSV):

- F01: `segment_has_unique_owner`, `decode_encode_field`,
  `byte_array_multi_octet_round_trip`, `go_byte_array_bits_update_octet`;
- F02: `read_length_at_encoded_following_boundary`,
  `read_length_at_encoded_inclusive_boundary`, `count_remainder_eq_zero_iff`,
  `read_length_at_none_iff`, `read_length_at_some_iff`;
- F03: `composed_layout_unique_owner`, `shift_fields_pairwiseDisjoint_iff`,
  `shiftFields_fieldsWithin_iff`, `check_contiguous_unique_owner`;
- F04: `select_branch_true`, `eval_condition_deterministic`,
  `classify_presence_biconditional_ready_iff`,
  `classify_rules_ready_iff_no_not_ready_no_unknown`;
- F05: `lookup_scope_unique`, `resolve_instance_some_iff_exists_member`,
  `tree_paths_resolution_cases`, `tree_paths_resolution_matches`;
- F06: `dispatch_found_iff_unique_selector`, `group_selector_offset_all`,
  `registry_dispatch_wire_consistent`, `build_registry_dispatch_wire_consistent`;
- F07: `decode_encode_simple`, `encode_decode_simple`,
  `decode_encode_field_list_bytes`, `encodeFieldListBytes_length_zero_iff`;
- F08: `checked_uint64_add_some_iff`, `checked_uint64_add_none_iff`,
  `slice_within_some_iff`, `slice_within_none_iff`,
  `traverse_bounded_some_iff`, `traverse_bounded_none_iff`.

The inventory has 89 cross-module integrated theorems, 66 local-helper
theorems and 217 reusable module-root theorems at this snapshot. These numbers
count syntactic direct references in compiled proof bodies; they do not claim
that every root theorem is needed by the total theorem. Examples of deliberate
aliases or local wrappers include `slice_within_take` (alias of
`slice_within_some`) and `dispatch_ambiguous_blocks_lookup` (alias of
`dispatch_ambiguous`); they are retained, not deleted. The `gap` column in the
CSV is a design note for every row; the unit table above gives the substantive
missing links.

## 7. First real-description demonstration instance

Selected instance: `CiotSmallDataContainer` in
`ca-schemas` PR #52 head `be93b0e` (TS 24.501 9.11.3.18B), a real NAS IE with a
shared discriminator octet and variable-length fields.

- Message: `ca.protocol.nas.v1.CiotSmallDataContainer`
  ([`nas_5gmm_ies.proto`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gmm_ies.proto#L3676-L3754)).
  Value length 2–255 octets; `data_type` occupies bits 8–6 of the first value
  octet; the selected `oneof contents` variant shares bits 5–1 of that same
  octet.
- Variant layout rule:
  `R-5GMM-CIOT-CONTAINER-LAYOUT`
  ([`nas_rules.proto`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_rules.proto#L3831-L3847));
  condition rule `R-5GMM-CIOT-DATA-TYPE-VARIANT` at
  [`nas_rules.proto#L3850`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_rules.proto#L3850).
- Control-plane branch: `CiotControlPlaneUserData` has `ddx` (2 bits),
  `pdu_session_identity` (3 bits) sharing the first octet, then
  `control_plane_user_data` bytes of 1–254 octets
  ([`nas_5gmm_ies.proto#L3758-L3797`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gmm_ies.proto#L3758-L3797)).
- SMS branch: `CiotSmsData` has five spare zero bits sharing the first octet,
  then `sms_message` bytes of 1–254 octets
  ([`nas_5gmm_ies.proto#L3801`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gmm_ies.proto#L3801)).
- Location-services branch: `CiotLocationServicesMessage` shares `ddx` and
  spare zero bits in the first octet, then one-octet
  `length_of_additional_information`, `additional_information` (0–253 bytes)
  and `location_services_message` (0–253 bytes)
  ([`nas_5gmm_ies.proto#L3836-L3901`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gmm_ies.proto#L3836-L3901)).
- Branch layout rules: `R-5GMM-CIOT-CONTROL-PLANE-USER-DATA-LAYOUT`,
  `R-5GMM-CIOT-SMS-DATA-LAYOUT`, `R-5GMM-CIOT-LOCATION-SERVICES-LAYOUT` at
  [`nas_rules.proto#L3899-L3945`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_rules.proto#L3899-L3945).

Why this is the first demo:

- it exercises a real shared discriminator octet (`data_type` + branch bits);
- it has three branch-specific variable-length layouts, including an explicit
  one-octet length and trailing payload fields;
- it exercises condition selection, `oneof` membership, bit ownership,
  length/framing and value bounds in one small real Descriptor instance;
- it is small enough to state a full `SemDecode`/`SemEncode` instance before
  attempting the whole NAS message set.

Implementation update (Draft PR #123): `CiotContainerSemanticsProof.lean`
defines `CiotMessage`, `LegalCiot`, `encodeCiot` and `decodeCiot` for this
instance and proves `decode_encode_ciot` (legal message → encode → decode = the
same message) and `encode_decode_ciot` (accepted wire → decode → encode = the
same bytes). Follow-up PR #125 adds `CiotContainerValidityProof.lean` with
`decodeCiot_some_legal` (successful decode returns a legal message) and
`encodeCiot_octets_valid` (legal, byte-valid messages encode to values `< 256`).
PR #126 adds `CiotContainerCharacterizationProof.lean` with
`decodeCiot_some_iff` and `decodeCiot_none_iff` (exact acceptance/failure by
canonical legal encodings). PR #128 adds
`CiotDescriptorInstantiationProof.lean` with the Lean field-coordinate snapshot
and shared-octet/payload field projections. PR #129 adds
`CiotDescriptorRulesProof.lean` with layout, condition-binding and
length-derivation rule snapshots. PR #130 adds `CiotFirstOctetProof.lean` with
model-level first-octet range facts. PR #131 adds
`CiotOccurrenceSnapshotProof.lean` with the loaded occurrence metadata
snapshot. PR #132 adds `CiotInstanceSummaryProof.lean` with
`ciot_model_correct` and `ciot_descriptor_snapshot_complete` instance bundles.
PR #134 adds `GenericCoreSemanticsProof.lean`, an independent first generic core
`CoreDesc` with `WellFormed`, `decodeCore`, `encodeCore`, `LegalCoreValues` and
two round-trip theorems for sequential fixed-width / one- and two-octet
length-prefixed fields (PR #135 adds `bytes2`, PR #137 adds `bytes1Min`,
PR #144 adds `bytes2Min`).
PR #139 adds `GenericVariantSemanticsProof.lean` with a simple whole-tag-octet
variant over `CoreDesc` bodies (`VariantDesc`, `findVariantBranch`,
`decodeVariant`, `encodeVariant`, two round-trip theorems). PR #140 adds
`findVariantBranch_some_of_mem_nodup`,
`findVariantBranch_some_of_mem_wellFormed` and
`decodeVariant_encodeVariant_of_wellFormed`, linking WF tag distinctness to
branch lookup and the round trip. PR #141 connects the core `bytes1`/`bytes2`
length prefixes to the existing F02 `encodeBigEndianOctets` / `readLengthAt`
primitives. PR #142 adds `decodeVariant_eq_some_iff`, characterizing successful
variant decode by tag, branch lookup and core-body decode. PR #143 adds
`decodeVariant_eq_none_iff`, characterizing variant decode failure. PR #146
connects the min-bound `bytes1Min`/`bytes2Min` prefixes to the same F02
primitives. PR #147 connects successful `bytes1`/`bytes2` core decode steps to
`readLengthAt` and its remaining-octet slice. PR #149 extends this to the
min-bound `bytes1Min`/`bytes2Min` decode steps. PR #150 adds sequential
descriptor append composition for decode and encode. This is the first
model-level instance plus a first generic core/variant; the
assumptions below remain open and no Go/Descriptor-load connection is claimed.

What is still assumed or tested, not proved:

- the actual Go `R1`/layout interpreter on shared octets and the branch
  condition path;
- the actual ProtoBuf graph construction for `oneof`/nested values;
- exact-length boundary interaction between the outer value length and the
  location-services additional-information length;
- canonical-byte uniqueness and semantic equivalence for non-unique wire;
- Descriptor load fidelity and Go implementation correspondence;
- all values/ranges/spare bits and all three branches at every length boundary
  remain empirical/test obligations until the total theorem connects them.

## 8. Next proof work, in dependency order

1. Define `Desc`/`WF` and the independent `SemDecode`/`SemEncode` for a small
   core (header, fixed field, explicit-length field, one conditional branch,
   shared discriminator octet, nested/repeated boundary) and instantiate it on
   `CiotSmallDataContainer`.
2. Prove the model-level core soundness/completeness for that instance, then
   lift to a general schema theorem.
3. Add the missing generic semantics for length derivation/count/width,
   placement, repeated/nested, condition and scope; reuse F01–F06 lemmas only
   where their premises are actually met.
4. Add the equivalence/round-trip theorem with explicit canonical vs semantic
   wire domains and failure classes.
5. Prove `Load` fidelity and the Go implementation correspondence last; keep
   `runtime_decode_refines`/`runtime_encode_refines` separate from model
   correctness.

No existing Lean result is deleted, and no new numbered isolated lemma is
planned merely to increase theorem count. Every new theorem should name the
upper-level conclusion it serves (model soundness/completeness, round-trip,
error/termination, load fidelity or Go refinement).
