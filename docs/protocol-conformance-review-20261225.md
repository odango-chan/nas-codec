# Protocol conformance review — 2026-12-26 Owner follow-up

This report answers the Owner supplementary instruction in
[Master #50 comment 8077944009](https://github.com/odango-chan/nas-codec/issues/50#issuecomment-8077944009).
It is an evidence review, not a Schema or Runtime change. The formal Schema and
Runtime remain untouched; all decisions below are for Owner review.

## Evidence pins

| Input | Pin |
|---|---|
| nas-codec integration evidence | `c911519944997ad7c6c8cbe3770cde8410f7a115` |
| nas-codec runtime tree | unchanged from accepted `3cadb1057beb3359c482086eae0d3fa986ab2e21` to `c911519`; only `corpus_integrity_test.go` was added |
| ca-schemas Schema snapshot | PR #52 head `be93b0e826e3b5a890b65d1e3ef0a8af444ba605` |
| R4 samples-only triage | [triage-unique-299.csv](https://github.com/odango-chan/nas-codec/blob/c911519944997ad7c6c8cbe3770cde8410f7a115/testdata/r4/samples-only-20261225/triage-unique-299.csv) |
| Condition-rule inventory | [protocol-conformance-condition-rules-20261225.csv](protocol-conformance-condition-rules-20261225.csv) |
| Prior detailed adjudication | [schema-legacy-adjudication-20261225.md](schema-legacy-adjudication-20261225.md) |

The runtime code references below use the files at integration head `c911519`.
No message-specific Codec workaround is proposed or present.

## Normative editions and method

Official 3GPP TS 24.501 Release 19 archives used:

| Edition | Cover date | Archive | SHA-256 |
|---|---|---|---|
| V19.6.2 | 2026-03 | [24501-j62.zip](https://www.3gpp.org/ftp/Specs/archive/24_series/24.501/24501-j62.zip) | `ac94ed9674f1da9125ee00d530a56a46acafaadbedb11c883e1d71a514757d9d` |
| V19.7.0 | 2026-06 | [24501-j70.zip](https://www.3gpp.org/ftp/Specs/archive/24_series/24.501/24501-j70.zip) | `45352dc66a24ff49d34a9e276715b63a0c4a1058606776c60b4352d6bee62ece` |
| V19.8.0 | 2026-09 | [24501-j80.zip](https://www.3gpp.org/ftp/Specs/archive/24_series/24.501/24501-j80.zip) | `a5f89e78df7ee8c274a151c2181f799965cf9c32eff33c3cc64c08b46818942b` |

Quotes and page numbers below are from V19.8.0 unless stated otherwise. The
clauses for QFD and the capability rules were also checked in V19.6.2. The
T3512 clauses and tables were checked in all three editions (identical wording
and row structure). Page numbers are the document's printed pages.

Method:

1. Read the normative clause and table rows from the pinned official archive.
2. Read the exact Schema field metadata and `conditional-rules.json` rule at
   `be93b0e` (JSON and `.proto` line numbers below).
3. Trace the Go Runtime through the generic Decode/Encode condition and
   length/placement paths at `c911519`.
4. Read the R4 samples-only per-row result and classification at `c911519`.
5. Parse all 380 `kind: conditional` Descriptor rules into the inventory CSV,
   including bindings, scopes, presence relations, expression operators,
   context keys and R4 candidate error-row hits.

## Historical edition and CR check

The Owner instruction requires historical-version and CR evidence for
normative conflicts. We checked the same clauses in the three pinned Release 19
editions above:

- **RelayKeyRequestParameters conflict is present in all three editions.**
  V19.6.2, V19.7.0 and V19.8.0 all show the message table row `M / LV /
  22-65537` and the clause text `The relay key request parameters is a type 6
  information element` with the IEI + two-octet-length figure. This is not a
  transcription error in one edition.
- The change history printed in all three editions contains the same related
  entries: `Some corrections related to the Relay Key Request procedure`
  (edition 17.8.0, 2022-09, CT#97e, CR 4616, CP-222146, change category B),
  `Introducing the 5GPRUK ID in the Relay key Request procedure` (same
  meeting/CP, CR 4617) and `Mandatory inclusion of 5GPRUK ID in the RELAY KEY
  ACCEPT message` (edition 18.1.0, 2022-12, CT#98e, CR 4790, CP-223148).
  CR 4616 is the directly relevant correction; the published CR text itself is
  not in the local evidence archive, so this report records the change-history
  entry as a fact and does not infer what the CR changed.
- **Suggested interface identifier** is unchanged across the three editions:
  the per-message table row gives total length 11, while the generic PDU
  address clause gives total length 7–31 (value 5–29). There is no edition
  change that resolves the occurrence/generic range question.
- **CPSR PDU session ID**, **QFD EPS bearer identity**, the two capability
  clauses and the T3512 clauses have the same wording in the checked editions;
  the conflict/over-constraint findings above are not edition drift.

## Unified decision list

Classification uses the Owner categories: correct implementation, Schema error,
Runtime error, invalid sample correctly rejected, normative ambiguity, external
state constraint.

| Item | Classification | Current finding and proposed decision | Owner decision |
|---|---|---|---|
| `R-REGREQ-FIVE-GMM-CAPABILITY`, `R-REGREQ-UE-SECURITY-CAPABILITY` (encode-only scope) | Correct implementation under literal sender wording; source classification pending | `The UE shall include this IE, unless the UE performs a periodic registration updating procedure.` Current scope `encode`, relation `sufficient-only`, expression `not(five_gs_registration_type_value == 3)` matches that sender obligation. The 13 source rows omit the field with registration type 1 and fail only at Encode. Recommend keeping the rule; classify those source rows as invalid/non-conformant for a UE-originated message, or decide separately whether Decode should also enforce this sender obligation. Do not add message-specific Codec logic. | Confirm `encode` only vs `BOTH`; confirm source rows invalid |
| `MappedEpsBearerContexts` content | Invalid sample correctly rejected | TS 24.501 9.11.4.8 defines a structured type-6 IE (minimum 7, maximum 65538 octets). Row 319's value `01 02 03 04` has nested context length `0x0203 = 515` with only one octet remaining after that length. `INVALID_LENGTH` at nested `length` is correct. The spec has no opaque-content alternative. Recommend classifying row 319 as an invalid free5GC test vector; no opaque support change. | Confirm row 319 invalid; confirm no opaque requirement |
| `R-QFD-EPS-BEARER-IDENTITY-MO` | Schema error (over-constrained) | 9.11.4.12 only says `The UE shall not include the EPS bearer identity parameter in any mobile originated 5GSM messages`. Current `biconditional` additionally requires the field in every network-to-UE message. Recommend `presence_relation: necessary-only`; binding, scope and expression stay unchanged. | Approve `biconditional -> necessary-only` |
| `R-CPSERVICEREQ-PDU-SESSION-ID` | Schema error / normative wording review | 8.2.30.5 says `The UE shall include this IE when the Payload container type IE is set to "CIoT user data container"` — a one-way inclusion obligation. Current `biconditional` also forbids the field when the payload type is not CIoT. Recommend `sufficient-only` if the one-way reading is confirmed; otherwise retain and classify the source row. | Confirm one-way reading / approve `sufficient-only` |
| `RelayKeyRequestParameters` | Normative ambiguity (table vs clause) | Message table 8.2.34.1.1 says `M`, `LV`, length `22-65537`; clause 9.11.3.89 says `The relay key request parameters is a type 6 information element` and its figure shows IEI + two-octet length. The conflict is identical in V19.6.2/V19.7.0/V19.8.0 and the change history lists CR 4616/4617/4790. Current Schema follows the table (`LV`, one-octet length, value 21–65536). Row 183's `00 21` is an invalid LV length 0 but is consistent with a two-octet length 33. Do not guess; choose the authoritative framing and correct format/category/length together. | Owner/3GPP decision; no unilateral Schema change |
| `Suggested interface identifier` | Normative ambiguity (occurrence vs generic PDU address) | Message table 8.3.1.1.1 gives total length 11 (one IEI + one length + 9 value octets); generic PDU address 9.11.4.10 allows total 7–31 (value 5–29). Current occurrence metadata is value exactly 9, matching the per-message table. Rows 326/327 carry 29 value octets and fail `INVALID_LENGTH`. Recommend keeping 9 unless Owner supplies a normative basis for the generic range. | Confirm occurrence-specific 9; classify source rows |
| `T3512` (`R-REGREQ-REQUESTED-T3512-VALUE`) | Correct implementation; invalid sample correctly rejected | 8.2.6.39 says `The UE may include this IE during the registration procedure if it requests to use MICO mode and T3324 IE is included`. Current `necessary-only` predicate `mico_indication present AND t3324_value present` is correct in V19.6.2, V19.7.0 and V19.8.0. Row 132 has `requested_t3512_value` without `mico_indication`; `CONDITION_VIOLATION` is correct. No rule change. | Confirm row 132 source classification; no rule change |
| All Descriptor condition rules | Inventory complete; no Runtime defect found in reviewed items | 380 conditional rules: 122 executable (message-intrinsic, 232 bindings, 72 messages) and 258 semantic-only (context-flag dependent, 258 bindings, 38 messages, 256 distinct context keys). All 122 executable rules are message-intrinsic (no context-flag); all 258 semantic-only rules use at least one context-flag and Runtime does not enforce them. See the inventory CSV and the candidate list below. | Review candidate context flags; confirm no rule deletion/simplification |

## Detailed evidence

### 1. Encode-only capability rules

#### Normative requirement

TS 24.501 V19.8.0:

- 8.2.6.3 (p. 791): `The UE shall include this IE, unless the UE performs a periodic registration updating procedure.`
- 8.2.6.4 (p. 791): the identical sentence for UE security capability.

The 5GS registration type value is defined in 9.11.3.7 (p. 914); the Schema
enum `FiveGsRegistrationTypeValue` gives `FIVE_GS_REGISTRATION_TYPE_PERIODIC_REGISTRATION_UPDATING = 3`
([`nas_5gmm_common.proto`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gmm_common.proto#L258-L267)).

#### Current Schema

- `RegistrationRequest.five_gmm_capability` is optional, IEI 16, TLV, value
  1–13, `condition_rule_id: R-REGREQ-FIVE-GMM-CAPABILITY`, `spec_clause: 8.2.6.3`
  ([`nas_5gmm.proto`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gmm.proto#L890-L906)).
- `RegistrationRequest.ue_security_capability` is optional, IEI 46, TLV, value
  2–8, `condition_rule_id: R-REGREQ-UE-SECURITY-CAPABILITY`, `spec_clause: 8.2.6.4`
  ([`nas_5gmm.proto`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gmm.proto#L908-L924)).
- Both rules are `kind: conditional`, `readiness: executable`, binding
  `scope: encode`, `presence_relation: sufficient-only`, expression
  `not(five_gs_registration_type_value == 3)`
  ([`conditional-rules.json`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/conditional-rules.json#L20624)
  and [L20660](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/conditional-rules.json#L20660)).

#### Codec actual implementation

Generic Runtime path at `c911519`:

- `Encode` calls `validateMessageConditions(..., decode=false)`
  ([`encode.go:52`](https://github.com/odango-chan/nas-codec/blob/c911519944997ad7c6c8cbe3770cde8410f7a115/encode.go#L52)).
- `Decode` calls `validateMessageConditions(..., decode=true)`
  ([`decode.go:52`](https://github.com/odango-chan/nas-codec/blob/c911519944997ad7c6c8cbe3770cde8410f7a115/decode.go#L52)).
- Both enter `walkMessageConditions` -> `requiredPresence`
  ([`condition.go:727`](https://github.com/odango-chan/nas-codec/blob/c911519944997ad7c6c8cbe3770cde8410f7a115/condition.go#L727),
  [L1076](https://github.com/odango-chan/nas-codec/blob/c911519944997ad7c6c8cbe3770cde8410f7a115/condition.go#L1076)).
- `conditionBindingFor` and `scopeIncludes` decide applicability
  ([`condition.go:77`](https://github.com/odango-chan/nas-codec/blob/c911519944997ad7c6c8cbe3770cde8410f7a115/condition.go#L77),
  [`decode.go:1908`](https://github.com/odango-chan/nas-codec/blob/c911519944997ad7c6c8cbe3770cde8410f7a115/decode.go#L1908)).
- `evaluateConditionForOperation` returns `applies=false` when the binding's
  scope does not include the current operation
  ([`condition.go:100`](https://github.com/odango-chan/nas-codec/blob/c911519944997ad7c6c8cbe3770cde8410f7a115/condition.go#L100)).

Consequences: Decode does not enforce either encode-only rule and accepts the
missing optional field. Encode evaluates the predicate; with registration type
1 the expression is true and `sufficient-only` requires presence. The generic
presence check returns `MISSING_MANDATORY` at the missing field. No message-name
branch or message-specific workaround exists.

#### Sample behavior

R4 candidate unique triage at `c911519`:

- `R-REGREQ-FIVE-GMM-CAPABILITY`: 12 rows — 111, 119, 124, 131, 225, 376, 379,
  381, 382, 385, 387, 389.
- `R-REGREQ-UE-SECURITY-CAPABILITY`: 1 row — 377.

All 13 are `status: ENCODE`, `error_code: MISSING_MANDATORY`; Decode succeeds
because the declared scope is encode-only. Example row 111 (OxiRush
`captured.tsv` line 200, `RegistrationRequest`) has `plain_hex` beginning
`7e004179000d0102f839...`; the decoded registration type value is 1 and
`five_gmm_capability` is absent. Row 377 similarly omits
`ue_security_capability`.

#### Difference, root cause and recommendation

The literal standard is a UE sender obligation: include unless the procedure is
periodic registration updating. The current encode-only, sufficient-only rule
matches that wording. The rows are not conformant as UE-originated requests if
the rule is applied at the sending side. The standard does not state a receiver
rejection requirement for the missing optional IE, so requiring Decode to fail
is a separate policy decision.

Recommendation: keep the Schema rule as-is and classify these 13 source vectors
as invalid/non-conformant for Encode, unless the Owner decides that receiver-side
validation should be enforced by changing scope to `BOTH`. A scope change would
require Descriptor/artifact regeneration and a rerun of all 13 rows; it must not
be replaced by a Codec branch. Confidence: high for the literal wording; medium
for the source-vector classification.

### 2. MappedEpsBearerContexts content

#### Normative requirement

TS 24.501 V19.8.0 clause 9.11.4.8 (p. 1055):

- `The mapped EPS bearer contexts information element is a type 6 information element with a minimum length of 7 octet and a maximum length of 65538 octets.`
- Figure 9.11.4.8.1 shows IEI, two-octet length and a sequence of Mapped EPS
  bearer contexts.
- Figure 9.11.4.8.2/table 9.11.4.8.1 define each context: EPS bearer identity
  (bits 5–8; bits 1–4 spare and zero), length of the context (two octets),
  operation code, E bit, number of EPS parameters, and the EPS parameters list.
  `The number of EPS parameters field is encoded in bits 4 through 1 of octet 7...`
- The clause defines no opaque or arbitrary-content alternative for this IE.

#### Current Schema

- `MappedEpsBearerContexts` has value length 4–65535 (so type-6 total 7–65538
  including the IEI and two-octet length), repeated `MappedEpsBearerContext`
  with `element_layout_rule_id: R-MAPPED-EPS-CONTEXT-LAYOUT`
  ([`nas_5gsm_ies.proto`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gsm_ies.proto#L834-L854)).
- `MappedEpsBearerContext` fields include `eps_bearer_identity` (4 bits),
  `length` (16 bits, `R-LENGTH-MAPPED-EPS-CONTEXT`), `operation_code`, `e_bit`,
  `number_of_eps_parameters` (`R-COUNT-MAPPED-EPS-PARAMETERS`) and repeated
  `eps_parameters` (`R-MAPPED-EPS-PARAMETER-LAYOUT`)
  ([`nas_5gsm_ies.proto`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gsm_ies.proto#L856-L945)).
- The related rules are at
  [`nas_rules.proto#L333`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_rules.proto#L333)
  and
  [`nas_rules.proto#L2245`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_rules.proto#L2245).

#### Codec actual implementation

Decode goes through the generic nested message path
`decodeMessageValue`/`decodeValueFields`
([`decode.go:626`](https://github.com/odango-chan/nas-codec/blob/c911519944997ad7c6c8cbe3770cde8410f7a115/decode.go#L626),
[L673](https://github.com/odango-chan/nas-codec/blob/c911519944997ad7c6c8cbe3770cde8410f7a115/decode.go#L673)).
It applies the declared length derivation, count and element-layout rules; it
does not have a free5GC-specific branch.

#### Sample behavior

Row 319 (free5GC `message/pdu_session_establishment_accept_test.go` line 204,
`PduSessionEstablishmentAccept`) has `plain_hex` containing:

```
... c880 75 00 04 01 02 03 04 1802 ...
```

`75` is the Mapped EPS bearer contexts IEI; `00 04` is the two-octet outer
length (4 value octets); the value is `01 02 03 04`. The first nested
`MappedEpsBearerContext` reads EPS bearer identity `01`, then a two-octet
length `02 03` = 515, then operation octet `04`, with only one octet remaining.
The candidate result is `DECODE / INVALID_LENGTH`, field `length`, offset 4
(`plain_sha256 = 9ee5b4117360a13288fc07d28a1ae8b0a78ea2937445a37b5c149f96a62fc430`).
The earlier historical/main-base snapshots reported a different rule error
(`R-QOSRULE-TRAILER-OCTETS`), but under the current structured Schema the
nested length is already invalid.

#### Difference and recommendation

The free5GC test comment `With unimplemented Optional IE` treats the value as
opaque. TS 24.501 9.11.4.8 does not permit arbitrary bytes for
MappedEpsBearerContexts; it defines the structured content above. Therefore
row 319 is an invalid source vector under the current authoritative Schema.
No Runtime defect is established.

Recommendation: classify row 319 invalid; keep the structured Schema; do not add
opaque-content support unless the Owner obtains a normative requirement for it.
Confidence: high.

### 3. QFD EPS bearer identity

#### Normative requirement

TS 24.501 V19.8.0 clause 9.11.4.12 (p. 1061):

- `When the parameter identifier indicates EPS bearer identity, ... bits 5 to 8 of the parameter contents contain the EPS bearer identity ... and bits 1 to 4 of the parameter contents are spare and shall be coded as zero. The UE shall not include the EPS bearer identity parameter in any mobile originated 5GSM messages (see NOTE 1).`

This is a prohibition on mobile-originated messages only. The clause does not
say the parameter is mandatory in the network-to-UE direction.

#### Current Schema

- `R-QFD-EPS-BEARER-IDENTITY-MO`, `kind: conditional`, binding
  `QosFlowParameter.eps_bearer_identity`, `scope: both`,
  `presence_relation: biconditional`, expression
  `not(message-direction == ms-to-network)`
  ([`conditional-rules.json`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/conditional-rules.json#L2083)).
- Field definition is in
  [`nas_5gsm_ies.proto#L2133-L2236`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gsm_ies.proto#L2133-L2236),
  with `eps_bearer_identity` at L2224–L2236.

#### Codec actual implementation

The message-direction operand is evaluated by the generic
`evaluateExpression`/`evaluateOperand` path; `requiredPresence` then applies
the declared `biconditional` in both directions. For a network-to-UE message the
expression is true and a missing field yields `MISSING_MANDATORY`; for a
mobile-originated message the expression is false and a present field yields
`CONDITION_VIOLATION`. See the generic paths cited in section 1 and
[`condition.go:272`](https://github.com/odango-chan/nas-codec/blob/c911519944997ad7c6c8cbe3770cde8410f7a115/condition.go#L272),
[`condition.go:311`](https://github.com/odango-chan/nas-codec/blob/c911519944997ad7c6c8cbe3770cde8410f7a115/condition.go#L311).

#### Sample behavior

Four candidate unique rows — 239, 310, 322, 323 — are
network-to-UE PduSessionEstablishmentAccept messages. All report
`DECODE / MISSING_MANDATORY`, rule `R-QFD-EPS-BEARER-IDENTITY-MO`, field
`eps_bearer_identity`. Row 239 (hzane binary, `PduSessionEstablishmentAccept`)
has `plain_sha256 = 3b3823f2a90ae987c002a66df4bbab1c4ceb9145fd1eb6ca6c9fc4684d3c21e5`.
These messages omit the EPS bearer identity parameter, which the spec permits
in the network-to-UE direction.

#### Difference and recommendation

Current `biconditional` turns a mobile-originated prohibition into a
network-to-UE mandatory-presence requirement. The Schema is over-constrained;
the Runtime correctly follows the declared rule. Change
`presence_relation` to `necessary-only`, keeping binding, scope and expression
unchanged. Expected acceptance: network-to-UE absence accepted, network-to-UE
presence allowed, mobile-originated presence still rejected. Regenerate
Descriptor/generated artifacts and rerun the four rows. Confidence: high.

### 4. CPSR PDU session ID

#### Normative requirement

TS 24.501 V19.8.0 clause 8.2.30.5 (p. 835):

> `The UE shall include this IE when the Payload container type IE is set to "CIoT user data container".`

The wording is a one-way inclusion obligation (`when`, not `only when`).

#### Current Schema

- `R-CPSERVICEREQ-PDU-SESSION-ID`, `kind: conditional`, binding
  `ControlPlaneServiceRequest.pdu_session_id`, `scope: both`,
  `presence_relation: biconditional`, expression
  `payload_container_type_value == 8`
  ([`conditional-rules.json`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/conditional-rules.json#L26569)).
- Field is optional, TV, IEI 18, condition rule id
  `R-CPSERVICEREQ-PDU-SESSION-ID`
  ([`nas_5gmm.proto#L7683-L7699`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gmm.proto#L7683-L7699)).

#### Codec actual implementation

`biconditional` is applied by the generic `requiredPresence` in both directions.
When the payload container type is not CIoT, the expression is false and the
current rule rejects a present `pdu_session_id` with `CONDITION_VIOLATION`.
When the expression is true, it requires the field.

#### Sample behavior

Row 122 (OxiRush `initial-nas.tsv` line 10, `ControlPlaneServiceRequest`,
`plain_hex = 7e004f01847b0002a1b21205`) is
`DECODE / CONDITION_VIOLATION`, rule `R-CPSERVICEREQ-PDU-SESSION-ID`, field
`pdu_session_id`. The payload container type is not the CIoT container while
the field is present.

#### Difference and recommendation

The current biconditional adds a prohibition not stated in the one-way
`shall include when` text. Recommend `presence_relation: sufficient-only` if the
Owner confirms the one-way reading. If a separate normative sentence supports
“only when”, retain `biconditional` and classify the source vector. Expected
acceptance after `sufficient-only`: field present with non-CIoT payload type is
allowed; field required when payload type is CIoT. Regenerate artifacts and
rerun affected rows. Confidence: medium-high.

### 5. RelayKeyRequestParameters

#### Normative requirement

- Message table 8.2.34.1.1 (p. 838) for RELAY KEY REQUEST:

  | IE | Type/reference | Presence | Format | Length |
  |---|---|---|---|---|
  | Relay key request parameters | 9.11.3.89 | M | LV | 22–65537 |

- Clause 9.11.3.89 (p. 1026) says:

  > `The relay key request parameters is a type 6 information element.`

  Figure 9.11.3.89.1 shows `Relay key request parameters IEI` at octet 1 and
  `Length of Relay key request parameters` at octets 2–3, followed by the
  Relay service code, Nonce_1 and UE identity fields. Table 9.11.3.89.1
  describes those fields.

Thus the message table and the IE clause disagree on framing (LV vs type 6 with
IEI and two-octet length).

#### Current Schema

`RelayKeyRequest.relay_key_request_parameters` is mandatory, format `LV`,
one-octet length indicator, value 21–65536 (total LV length 22–65537), matching
the message table but not clause 9.11.3.89
([`nas_5gmm.proto#L8287-L8298`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gmm.proto#L8287-L8298)).

#### Codec actual implementation

The Runtime uses the declared field format and length indicator. It reads a
one-octet LV length and rejects an overrun/truncated value with
`INVALID_LENGTH`. There is no special RelayKey path.

#### Sample behavior

Row 183 (OxiRush `nas-5gs.tsv` line 54, `RelayKeyRequest`) has plain bytes:

```
7e 00 69 01 00 21 00 00 01 11 11 ... 00 01 02 f8 39 ... f9
```

`7e 00 69` is the plain 5GMM header; `01` is the PRTI. After PRTI the bytes are
`00 21` followed by exactly 33 octets. The current LV framing reads length
`0x00` and reports `DECODE / INVALID_LENGTH` at
`relay_key_request_parameters` (`plain_sha256 =
e381b5af83dacacd6505ab5e26d1259f5db0f224a29cef94a2e1065a3f76d659`). A type-6
two-octet length reading would interpret `00 21` as 33, but the clause's figure
also shows an IEI octet that the sample does not present as such; that is the
conflict, not a resolution.

#### Difference and recommendation

This is a normative/source ambiguity, not a confirmed Runtime bug. The Codec
currently follows the message table. The Owner/3GPP must choose the
authoritative framing. If the clause (type 6) is chosen, update
format/category/length-indicator/value bounds together, regenerate the
Descriptor/artifacts and rerun the affected rows; if the table is chosen, keep
the current LV framing and classify row 183 invalid. Do not silently guess or
add a Codec branch. Confidence: high that the conflict exists; resolution
confidence: low until Owner/3GPP decides.

### 6. Suggested interface identifier length

#### Normative requirement

- TS 24.501 V19.8.0 clause 8.3.1.15 (p. 844): `This IE may be included by the W-AGF acting on behalf of the FN-RG.`
- Clause 6.4.1.2 (p. 680) says the W-AGF may include the Suggested interface
  identifier IE in PDU SESSION ESTABLISHMENT REQUEST with the PDU session type
  value field set to `IPv6`, containing the interface identifier for the IPv6
  link-local address suggested to be allocated to the FN-RG.
- Table 8.3.1.1.1 row for Suggested interface identifier: type/reference
  `PDU address` (9.11.4.10), presence `O`, format `TLV`, total length `11`.
  One IEI and one length octet leave 9 value octets (PDU address type octet +
  8-octet IPv6 interface identifier).
- Generic PDU address 9.11.4.10 (p. 1059): type 4 IE, minimum 7 octets, maximum
  31 octets total (value 5–29), covering IPv4, IPv6, IPv4v6 and optional SMF
  link-local address variants.

#### Current Schema

- `PduSessionEstablishmentRequest.suggested_interface_identifier` is optional
  TLV, IEI 41, value exactly 9 octets, `spec_clause: 8.3.1.15`,
  `condition_rule_id: R-PDUSESSESTREQ-SUGGESTED-INTERFACE-IDENTIFIER`
  ([`nas_5gsm.proto#L800-L816`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gsm.proto#L800-L816)).
- Generic `PduAddress` allows value 5–29
  ([`nas_5gsm_ies.proto#L3830-L3839`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gsm_ies.proto#L3830-L3839)).
- The semantic-only rule `R-PDUSESSESTREQ-SUGGESTED-INTERFACE-IDENTIFIER` is a
  sender/permission rule, not the length constraint.

#### Codec actual implementation

The Runtime applies the field's `value_min_octets`/`value_max_octets` bounds
through the generic TLV length check. A 29-octet value is rejected with
`INVALID_LENGTH` at `suggested_interface_identifier`.

#### Sample behavior

Rows 326 and 327 (free5GC `pdu_session_establishment_request_test.go` lines 22
and 135, `PduSessionEstablishmentRequest`) contain an IEI `29` and length
`0x1d` = 29 followed by 29 value octets, e.g. row 326 ends
`... 29 1d 0b aa bb cc dd ... 12 34 56 78`. Both report
`DECODE / INVALID_LENGTH`, field `suggested_interface_identifier`.

#### Difference and recommendation

The per-message table's occurrence-specific length 11 (value 9) and the generic
PDU address range 7–31 conflict. The current Schema uses the per-message bound.
The generic message type alone does not justify relaxing the occurrence bound.
Recommend keeping value 9 unless the Owner supplies a normative basis for the
generic range and approves occurrence change plus source-vector classification.
Confidence: medium-high for keeping the occurrence-specific bound; the generic
range is real but broader than the specific Suggested interface identifier use.

### 7. T3512 clauses

#### Normative requirement

TS 24.501 V19.8.0:

- 8.2.6.39 (p. 795): `The UE may include this IE during the registration procedure if it requests to use MICO mode and T3324 IE is included, to request a particular T3512 timer value.`
- 8.2.6.10 (p. 792): `The UE may include this IE to request the use of MICO mode.`
- 8.2.6.24 (p. 794): `The UE may include this IE during the registration update procedure if it requests to use MICO mode and use the active time timer.`
- 5.5.1.2.2 (p. 348) repeats that if the UE includes T3324, it may also request
  a particular T3512 value by including Requested T3512 value.

The same clauses and table rows were checked in V19.6.2, V19.7.0 and V19.8.0
and are identical.

#### Current Schema

- `RegistrationRequest.requested_t3512_value` is optional GprsTimer3, IEI 0x3B,
  TLV, one-octet value, `spec_clause: 8.2.6.39`, condition rule
  `R-REGREQ-REQUESTED-T3512-VALUE`
  ([`nas_5gmm.proto#L1558-L1574`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gmm.proto#L1558-L1574)).
- Rule `R-REGREQ-REQUESTED-T3512-VALUE` is `readiness: executable`,
  `scope: both`, `presence_relation: necessary-only`, expression
  `mico_indication present AND t3324_value present`
  ([`conditional-rules.json#L21908`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/conditional-rules.json#L21908)).
- MICO indication field is optional, IEI 0x2B
  ([`nas_5gmm.proto#L1016`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gmm.proto#L1016));
  T3324 value is optional, IEI 0x6A
  ([`nas_5gmm.proto#L1323`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gmm.proto#L1323)).

#### Codec actual implementation

`necessary-only` means presence of `requested_t3512_value` implies both
`mico_indication` and `t3324_value` are present. The generic
`requiredPresence` path reports `CONDITION_VIOLATION` when the field is present
and the predicate is false; absence is allowed. No T3512-specific branch.

#### Sample behavior

Row 132 (OxiRush `nas-5gs.tsv` line 3, `RegistrationRequest-optional`) is
`DECODE / CONDITION_VIOLATION`, rule `R-REGREQ-REQUESTED-T3512-VALUE`, field
`requested_t3512_value`. The synthetic optional-IE vector includes the T3512 IE
without `mico_indication`, so the necessary condition fails.

#### Difference and recommendation

No Schema difference: the rule is a faithful abstract model of the `may include
... if` text and is identical across the checked editions. Row 132 is an
invalid synthetic vector under the rule; the Source Owner may reclassify it as
invalid/negative. No rule change, no Codec change. Confidence: high.

## All Descriptor condition rules inventory

Source: `ca-schemas` PR #52 head `be93b0e`, `packages/ca/protocol/nas/v1/conditional-rules.json`.
The complete per-rule table is in
[protocol-conformance-condition-rules-20261225.csv](protocol-conformance-condition-rules-20261225.csv)
(380 rows; one row per `kind: conditional` rule; includes message/field refs,
scopes, presence relations, expression kinds/operators, context keys and R4
candidate error rows). The inventory covers every rule in the Descriptor
condition-rule registry, including the one rule whose `spec_ref` is TS 24.008
rather than TS 24.501.

### Counts

- 380 `kind: conditional` rules, 490 bindings, 98 distinct bound messages.
- `readiness: executable`: 122 rules, 232 bindings, 72 messages.
  - bindings: `biconditional` 205, `necessary-only` 18, `sufficient-only` 9.
  - scopes: `both` 229, `encode` 3; no decode-only.
  - 0 executable rules use a `context-flag`.
- `readiness: semantic-only`: 258 rules, 258 bindings, 38 messages.
  - bindings: `sufficient-only` 197, `necessary-only` 58, `biconditional` 2,
    `advisory` 1.
  - scopes: `encode` 172, `both` 86.
  - all 258 rules use at least one `context-flag`; 256 distinct context keys.
- Across all bindings: `both` 315, `encode` 175; `biconditional` 207,
  `sufficient-only` 206, `necessary-only` 76, `advisory` 1.
- There are no decode-only condition rules.

### Runtime readiness behavior

- `evaluateConditionForOperation` returns not-applicable for
  `readinessSemanticOnly`
  ([`condition.go:101`](https://github.com/odango-chan/nas-codec/blob/c911519944997ad7c6c8cbe3770cde8410f7a115/condition.go#L101));
  `requiredPresence` also returns not-applicable for semantic-only
  ([`condition.go:1077`](https://github.com/odango-chan/nas-codec/blob/c911519944997ad7c6c8cbe3770cde8410f7a115/condition.go#L1077)).
- All 122 executable rules are message-intrinsic in the current Schema and are
  evaluated by the generic condition path. All 258 semantic-only rules require
  caller-supplied context flags and are not enforced by Runtime.
- The `readiness_note` text on some executable rules mentions the older engine
  build `nas-codec 1ad5f90` and named-message operands; the current `c911519`
  Runtime evaluated the capability rules in R4 and the current generic operand
  path includes named-message resolution. Treat those notes as historical, not
  as a current blocker.
- Other condition-rule observations: the three executable `encode`-only rules
  are the two capability rules plus
  `R-ULNASTRANSPORT-ADDITIONAL-INFORMATION` (payload container type in `{3,12}`);
  only the two capability rules have R4 error hits. The two executable rules
  using `message-direction` are `R-QFD-EPS-BEARER-IDENTITY-MO` (above) and
  `R-PDU-ADDRESS-SMF-LINK-LOCAL-PRESENCE`; the latter has no R4 hit and was not
  identified as a defect.

### R4 candidate unique error-rule hits

12 condition rules account for 30 candidate unique rows with an `error_rule`
(these are the only condition rules hit in the triage; absence of a hit is not
evidence the rule is unused):

| Rule | Rows |
|---|---:|
| `R-REGREQ-FIVE-GMM-CAPABILITY` | 12 |
| `R-PDUSESSESTACC-PDU-ADDRESS` | 5 |
| `R-QFD-EPS-BEARER-IDENTITY-MO` | 4 |
| `R-CPSERVICEREQ-PDU-SESSION-ID` | 1 |
| `R-REGREQ-REQUESTED-T3512-VALUE` | 1 |
| `R-REGREQ-UE-SECURITY-CAPABILITY` | 1 |
| `R-REGREQ-PAYLOAD-CONTAINER-TYPE` | 1 |
| `R-REGREJ-LOWER-BOUND-TIMER-VALUE` | 1 |
| `R-DEREGREQUETERM-LOWER-BOUND-TIMER-VALUE` | 1 |
| `R-SERVICEREJ-LOWER-BOUND-TIMER-VALUE` | 1 |
| `R-DLNASTRANSPORT-LOWER-BOUND-TIMER-VALUE` | 1 |
| `R-PDUSESSMODREJ-BACK-OFF-TIMER-VALUE` | 1 |

### Candidate context flags for Owner review (not findings of defect)

The inventory shows that every semantic-only rule depends on caller context.
The following flags mention message content or previous-message facts rather
than obviously external state. They are listed only as Owner review candidates;
no rule was deleted, simplified or reclassified:

| Context flag | Example rules | Why review |
|---|---|---|
| `eap_message_contains_eap_success` | `R-AUTHRES-ABBA`, `R-SECMODECMD-ABBA` and related | Refers to content of the EAP message carried in the same message; could be message-intrinsic if EAP content is modelled. |
| `message_conveys_eap_failure` | `R-AUTHREJ-EAP-MESSAGE`, `R-REGACC-EAP-MESSAGE` and related | Same: EAP failure is conveyed by the message itself. |
| `payload_container_contains_pdu_session_establishment_or_modification_request_not_for_ps_data_off_status_change` | `R-ULNASTRANSPORT-REQUEST-TYPE` | Refers to nested payload-container content, not an external procedure state. |
| `payload_container_contains_uplink_payload_not_forwarded` | `R-DLNASTRANSPORT-FIVE-GMM-CAUSE` | Refers to nested payload content. |
| `pdu_session_type_is_ip_or_ethernet` | `R-MODREQ-MAX-PACKET-FILTERS` | May be derivable from message/selected PDU session fields; needs normative check. |
| `ue_5gsm_capabilities_relevant_for_pdu_session` | `R-PDUSESSESTREQ-FIVE-GSM-CAPABILITY` | Could be a UE decision rather than a message field; needs normative check. |
| `ue_indicates_5gsm_capability` | `R-MODREQ-5GSM-CAPABILITY` | Same: "decides to indicate" may be sender intent. |
| `cp_ciot_5gs_optimization_selected` | `R-PDUSESSESTACC-IP-HEADER-COMPRESSION-CONFIGURATION`, Ethernet equivalent | May be a previous-negotiation state; confirm whether it is external. |
| `registration_type_in_request_is_periodic_registration_updating` | `R-REGACC-T3512-VALUE` | Refers to the earlier request, external to RegistrationAccept; likely external state. |
| `ue_included_*_in_request` (several) | `R-REGACC-*`, `R-SERVICEACC-*` | Previous request content, not current-message state. |
| `message_is_initial_nas_message` | `R-DEREGREQUEORIG-NAS-MESSAGE-CONTAINER`, `R-SERVICEREQ-NAS-MESSAGE-CONTAINER` | Security/procedure context, likely external. |
| `sender_is_wagf_acting_on_behalf_of_fn_rg` | `R-PDUSESSESTREQ-SUGGESTED-INTERFACE-IDENTIFIER` | Sender role, not message field. |

All 256 distinct context keys and their rule IDs are present in the inventory
CSV. The Owner should decide whether any candidate is a protocol-mandated
message-intrinsic constraint that should become executable; this review does
not change readiness or delete any condition rule.

## What was not changed

- No `ca-schemas` `.proto`, rule JSON, Descriptor or generated artifact was
  modified by this review.
- No `nas-codec` Runtime `.go` file was modified by this review.
- No condition rule was deleted, simplified, weakened or given a
  message-specific Codec branch.
- `ca-schemas #54/#55` remain the Owner decision threads; the Master #50 and
  PR #38 decision table is the summary above.
