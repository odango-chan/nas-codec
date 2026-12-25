# Schema legacy adjudication — 2026-12-25

This is the integration-candidate audit of the five Schema/Source-owner items.
It does not change `ca-schemas` PR #52 and does not add Codec special cases.
The current Schema snapshot is ca-schemas PR #52 head
`be93b0e826e3b5a890b65d1e3ef0a8af444ba605`.

Normative editions used below are the official 3GPP TS 24.501 Release 19
archives:

| Edition | Date on cover | Archive | SHA-256 |
|---|---|---|---|
| V19.6.2 | 2026-03 | [24501-j62.zip](https://www.3gpp.org/ftp/Specs/archive/24_series/24.501/24501-j62.zip) | `ac94ed9674f1da9125ee00d530a56a46acafaadbedb11c883e1d71a514757d9d` |
| V19.7.0 | 2026-06 | [24501-j70.zip](https://www.3gpp.org/ftp/Specs/archive/24_series/24.501/24501-j70.zip) | `45352dc66a24ff49d34a9e276715b63a0c4a1058606776c60b4352d6bee62ece` |
| V19.8.0 | 2026-09 | [24501-j80.zip](https://www.3gpp.org/ftp/Specs/archive/24_series/24.501/24501-j80.zip) | `a5f89e78df7ee8c274a151c2181f799965cf9c32eff33c3cc64c08b46818942b` |

The four conditional rule payloads audited here are byte-identical in the
historical `f71a099`, main-base `73b5a7c` and PR #52-head `be93b0e` rule
snapshots. The differences in observed R4 results between those snapshots come
from earlier descriptor capabilities (QoS Placement and capability readiness),
not from a change to these four rule payloads.

Presence-relation notation used below:

- `biconditional`: field present iff expression true;
- `necessary-only`: field present implies expression true;
- `sufficient-only`: expression true implies field present.

## 1. `R-QFD-EPS-BEARER-IDENTITY-MO`

### Current Schema

- Rule `R-QFD-EPS-BEARER-IDENTITY-MO` is an executable conditional rule in
  `packages/ca/protocol/nas/v1/conditional-rules.json`.
- Binding field:
  `ca.protocol.nas.v1.QosFlowParameter.eps_bearer_identity`
  ([`QosFlowParameter`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gsm_ies.proto#L2133-L2236),
  field at lines 2224–2236).
- Current relation: `presence_relation: biconditional`, scope `both`.
- Expression: `not(message-direction == ms-to-network)`.
- Therefore the current descriptor requires the field to be present in every
  network-to-UE 5GSM message carrying `QosFlowParameter`, and forbids it in
  mobile-originated messages.
- The field is the EPS bearer identity parameter, identifier `0x07`; the
  containing value is a QoS flow parameter of a QoS flow description.

### Normative basis

TS 24.501 V19.8.0 clause 9.11.4.12 (same wording in V19.6.2), after defining
the one-octet parameter contents:

> “The UE shall not include the EPS bearer identity parameter in any mobile
> originated 5GSM messages (see NOTE 1).”

The same clause says bits 5–8 contain the EPS bearer identity and bits 1–4 are
spare and coded as zero. The provision is a prohibition in the
mobile-originated direction. It does not state that the parameter is mandatory
in the network-to-UE direction.

### Proposed exact semantics

| | Current | Proposed |
|---|---|---|
| `presence_relation` | `biconditional` | `necessary-only` |
| Binding, scope and expression | unchanged | unchanged: `not(message-direction == ms-to-network)` |
| Mobile-originated message | Field forbidden | Field still forbidden |
| Network-to-UE message | Field required | Field optional: presence is allowed, absence is allowed |

This is the minimal generic Schema correction. It removes an unsupported
network-to-UE mandatory-presence requirement without weakening the normative
mobile-originated prohibition. No Codec code or message-name branch is needed.

### Affected messages, fields, rules and samples

- Message family: any network-to-UE 5GSM message containing
  `QosFlowParameter` in an Authorized QoS flow descriptions list. The observed
  R4 cases are `PduSessionEstablishmentAccept` network-to-UE messages.
- Field: `QosFlowParameter.eps_bearer_identity`.
- Rule: `R-QFD-EPS-BEARER-IDENTITY-MO` only.
- At PR #52 head, four unique inputs / four raw rows are first rejected by
  this rule with `DECODE / MISSING_MANDATORY`: U19 (row 239), U25 (row 310),
  U37 (row 322), U38 (row 323). At the older historical/main-base descriptors
  the same inputs stop earlier at the old QoS Placement metadata gap
  (`R-QOSRULE-TRAILER-OCTETS`); that earlier failure is not a QFD rule pass.

### Owner decision

**Schema Owner approval required.** Recommend the exact change
`biconditional -> necessary-only`. The Codec must continue to execute the
declared relation; no Codec workaround should be introduced while PR #52 is
unchanged.

## 2. `R-CPSERVICEREQ-PDU-SESSION-ID`

### Current Schema

- Rule `R-CPSERVICEREQ-PDU-SESSION-ID` is an executable conditional rule in
  `conditional-rules.json`.
- Binding field: `ca.protocol.nas.v1.ControlPlaneServiceRequest.pdu_session_id`
  ([`ControlPlaneServiceRequest`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gmm.proto#L7513),
  field at lines 7683–7699).
- Current relation: `presence_relation: biconditional`, scope `both`.
- Expression: field-value
  `ca.protocol.nas.v1.PayloadContainerType.payload_container_type_value == 8`
  (`8` is the CIoT user data container value).
- Therefore the current descriptor requires PDU session ID when the payload
  container type is CIoT user data container and forbids it for every other
  payload type.

### Normative basis

TS 24.501 V19.8.0 clause 8.2.30.5, “PDU session ID” (same wording in
V19.6.2), for CONTROL PLANE SERVICE REQUEST:

> “The UE shall include this IE when the Payload container type IE is set to
> ‘CIoT user data container’.”

The message table gives the field presence requirement `C` and the field
format `TV` (IEI `0x12`, one value octet). The clause states a one-way
inclusion obligation (“shall include … when …”). It does not say “only when”
or prohibit the PDU session ID for another payload-container type.

### Proposed exact semantics

If the Owner confirms the literal one-way reading:

| | Current | Proposed |
|---|---|---|
| `presence_relation` | `biconditional` | `sufficient-only` |
| Binding, scope and expression | unchanged | unchanged: `payload_container_type_value == 8` |
| Payload type is CIoT user data container | Field required | Field required |
| Other payload type | Field forbidden | Field optional; presence is not automatically a violation |

If the Owner has a normative source making this “only when” rather than
one-way, the existing biconditional may remain and the affected source vectors
should be classified as invalid instead. The Codec must not decide between
those readings.

### Affected messages, fields, rules and samples

- Message: `ControlPlaneServiceRequest`.
- Field: `ControlPlaneServiceRequest.pdu_session_id`.
- Rule: `R-CPSERVICEREQ-PDU-SESSION-ID` only.
- U03 (raw rows 122 and 128) has a non-CIoT payload type and includes PDU
  session ID 5. All three descriptor snapshots report `DECODE /
  CONDITION_VIOLATION / R-CPSERVICEREQ-PDU-SESSION-ID` on `pdu_session_id`.
- The rule payload still carries a historical `readiness_note` mentioning an
  old engine build; that note is editorial and does not change the executable
  predicate. Do not use it to reclassify the rule.

### Owner decision

**Schema Owner adjudication required.** Confirm whether the literal one-way
obligation is authoritative and approve `biconditional -> sufficient-only`;
otherwise record the “only when” basis and retain the current rule with the
source vectors classified accordingly.

## 3. `RelayKeyRequestParameters` — LV versus TLV-E conflict

### Current Schema

- The `RELAY KEY REQUEST` occurrence is
  `RelayKeyRequest.relay_key_request_parameters = 6`
  ([`nas_5gmm.proto`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gmm.proto#L8287-L8298)).
- It is declared mandatory, format `NAS_IE_FORMAT_LV`, category type 4,
  one-octet length indicator, `value_min_octets: 21`, `value_max_octets:
  65536`, table `8.2.34.1.1`.
- The `RelayKeyRequestParameters` IE message itself records the conflict in
  `spec_conflicts` and chooses the table-following LV bounds
  ([`nas_5gmm_ies.proto`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gmm_ies.proto#L12160-L12182)):
  its clause is `9.11.3.89`, its value bounds are 21–65536, and it records
  that the clause calls the IE type 6 while the occurrence table says LV
  22–65537. A one-octet LV length cannot encode a value above 255 octets, so
  the recorded 65536 maximum is itself not encodable with that length width.
- `R-5GMM-RELAYKEY-REQUEST-LAYOUT` is an executable element-layout rule for the
  value: 3-octet relay service code, 16-octet Nonce_1, UIT octet and UE ID
  variant. It does not resolve the enclosing LV/TLV-E conflict.

### Normative conflict

TS 24.501 V19.8.0 (same relevant text in V19.6.2):

1. **Message table 8.2.34.1** lists `Relay key request parameters` as
   mandatory, format **LV**, length **22–65537**.
2. **Clause 9.11.3.89** says:
   > “The relay key request parameters is a type 6 information element.”
   Figures 9.11.3.89.1 and 9.11.3.89.2 show an IEI octet, a two-octet length
   field, then the relay service code, Nonce_1, UIT and UE ID; the table
   describes the value layout but gives no overall length range.
3. The pinned OxiRush `RelayKeyRequest` vector (PR corpus row 183) has the
   four-octet NAS header and one-octet PRTI, followed by `00 21` and exactly
   33 value octets. The 33-octet value begins with the 3-octet relay service
   code, 16-octet Nonce_1, UIT/UE-ID bytes and matches the clause's value
   shape.
   - Under the descriptor's **LV** reading, the first byte `00` is a zero
     one-octet length, so the current Codec correctly returns
     `DECODE / INVALID_LENGTH` at `relay_key_request_parameters`.
   - Under a **type-6 / two-octet big-endian length** reading, `00 21` is 33
     and the following value shape matches. Whether the IEI octet shown in
     Figure 9.11.3.89.1 is required for this mandatory occurrence, or is the
     reason one additional octet would be needed, is not resolved by the
     conflicting table and clause. It must not be guessed from the sample.

The exact bytes matter: this is not a case of an LV length of 33 followed by
33 bytes; the first LV length byte is `00`. The dedicated clause and the
message table do not describe the same framing.

### Proposed exact semantics — owner/3GPP choice

**Option A — message table is authoritative (current descriptor behavior):**

- Keep the occurrence `LV`, one-octet length, and the type-4 value layout.
- Correct the table/descriptor metadata so the maximum is consistent with a
  one-octet LV length (at most 257 total octets / 256 value octets including
  the length width); do not advertise a 65536-octet value that cannot be
  encoded. The exact corrected bound should be Owner-approved rather than
  invented by the Codec.
- Row 183 remains an invalid LV sample (`INVALID_LENGTH`); the source/owner
  should classify or correct that vector.

**Option B — clause 9.11.3.89 is authoritative:**

- Change the occurrence to the clause's type-6 / TLV-E framing: IEI width and
  value, two-octet length, and value bounds derived from the clause (not the
  contradictory LV row). Decide explicitly whether the IEI octet is present
  for this mandatory occurrence.
- Reassess row 183 under the chosen TLV-E framing and update the occurrence
  metadata, tests and source classification together.

No third option that lets the Codec try both framings or pick one from a
message name is acceptable.

### Affected messages, fields, rules and samples

- Message: `RelayKeyRequest` (message type `0x69`).
- Field: `RelayKeyRequest.relay_key_request_parameters`; value message
  `RelayKeyRequestParameters` and its `R-5GMM-RELAYKEY-REQUEST-LAYOUT` rule.
- Current descriptor status: row 183 / U11 is `DECODE / INVALID_LENGTH` at
  `relay_key_request_parameters` in all three snapshots.
- This is a **specification conflict**; no generic Codec defect is established.

### Owner decision

**Schema Owner plus 3GPP/Source clarification required.** Choose the
authoritative framing and the corrected bounds/IEI requirement. Keep PR #52
unchanged until that decision; do not add a Codec compatibility branch.

## 4. Suggested Interface Identifier length

### Current Schema

- `PduSessionEstablishmentRequest.suggested_interface_identifier = 21`
  ([`nas_5gsm.proto`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gsm.proto#L800-L816))
  is optional, TLV, IEI `41` (`0x29`), one-octet length, with
  `value_min_octets: 9` and `value_max_octets: 9`.
- The field references the generic `PduAddress` message
  ([`nas_5gsm_ies.proto`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gsm_ies.proto#L3830-L3839)),
  whose IE metadata allows value octets 5–29 (total TLV 7–31).
- `R-PDUSESSESTREQ-SUGGESTED-INTERFACE-IDENTIFIER` is a `semantic-only`
  permission rule using caller context
  `sender_is_wagf_acting_on_behalf_of_fn_rg`; it is not the length constraint.
  The occurrence's fixed 9-octet bound is the wire length constraint.

### Normative basis

- TS 24.501 V19.8.0 clause 8.3.1.15:
  > “This IE may be included by the W-AGF acting on behalf of the FN-RG.”
- Clause 6.4.1.2 (PDU session establishment initiation) says the W-AGF acting
  on behalf of the FN-RG may include the Suggested interface identifier IE
  with the PDU session type value field set to `IPv6`, containing the
  interface identifier for the IPv6 link local address suggested to be
  allocated to the FN-RG.
- The PDU SESSION ESTABLISHMENT REQUEST table 8.3.1.1.1 row for
  `Suggested interface identifier` gives type/reference `PDU address`,
  presence `O`, format `TLV`, and total length **11**. Eleven total octets
  with one IEI and one length octet leaves 9 value octets: one PDU address
  type octet plus an 8-octet IPv6 interface identifier. This matches the
  current occurrence-specific 9-octet bound.
- The generic PDU address clause 9.11.4.10 describes a type-4 IE with minimum
  length 7 and maximum length 31 total octets (value 5–29): it can carry
  IPv4, IPv6, IPv4v6 and optional SMF link-local addresses. Those variants
  are broader than the specific Suggested interface identifier use.

### Proposed exact semantics

| | Current | Option A — keep occurrence-specific table bound | Option B — generic PDU address bound |
|---|---|---|---|
| Occurrence value length | exactly 9 octets | exactly 9 octets (unchanged) | 5–29 octets |
| Total TLV length | 11 | 11 | 7–31 |
| Accepted content | 9-octet value; per-message table | 9-octet value; clause 8.3.1.15/6.4.1.2 IPv6 interface identifier | All generic PDU address variants, unless additional semantic rules are added |

**Recommendation:** keep Option A pending explicit Owner evidence for the
broader generic bound. The per-message table is the occurrence-specific
normative source; relaxing to 5–29 would admit generic variants not shown as
permitted by clauses 8.3.1.15/6.4.1.2 and would need separate semantic
restrictions. The Codec must not infer that relaxation from the referenced
message name.

### Affected messages, fields, rules and samples

- Message: `PduSessionEstablishmentRequest`.
- Field: `suggested_interface_identifier` (generic value type `PduAddress`).
- Rule: `R-PDUSESSESTREQ-SUGGESTED-INTERFACE-IDENTIFIER` for sender
  applicability; the 9-octet bound is occurrence metadata, not that rule's
  predicate.
- U39/U40 (raw rows 326/327) are free5GC PDU-address test vectors carrying a
  29-octet value in this occurrence. All three snapshots report `DECODE /
  INVALID_LENGTH` at `suggested_interface_identifier`.
- If Option A is confirmed, those vectors are over-bound source tests, not a
  Codec defect. If Option B is confirmed, the occurrence and tests must be
  revised together.

### Owner decision

**Schema Owner/Source Owner confirmation required.** Confirm that the
per-message length 11 (value 9) controls this occurrence and classify the
free5GC vectors accordingly, or provide the normative basis for applying the
generic PDU address 7–31 length range and approve a corresponding occurrence
change.

## 5. T3512 clauses — TS 24.501 V19.6.2 to V19.8.0

### Current Schema

- `RegistrationRequest.requested_t3512_value` is optional, IEI `0x3B`, TLV,
  one-octet value, clause 8.2.6.39
  ([`nas_5gmm.proto`](https://github.com/odango-chan/ca-schemas/blob/be93b0e826e3b5a890b65d1e3ef0a8af444ba605/packages/ca/protocol/nas/v1/nas_5gmm.proto#L1558-L1574)).
- `RegistrationRequest.mico_indication` is optional, IEI `0x0B`, TV, clause
  8.2.6.10; `RegistrationRequest.t3324_value` is optional, IEI `0x6A`, TLV,
  clause 8.2.6.24.
- Rule `R-REGREQ-REQUESTED-T3512-VALUE` is executable and
  `presence_relation: necessary-only` on `requested_t3512_value`, with
  expression `all_of(mico_indication present, t3324_value present)`.
- Therefore the current Schema requires: if Requested T3512 is present, both
  MICO indication and T3324 must be present. It does not require Requested
  T3512 when MICO/T3324 are present, and it does not synthesize a missing
  field.
- This rule is identical in all three descriptor snapshots.

### Normative version-delta result

The relevant text in all three editions is identical after DOCX paragraph
extraction; no wording or table-row change was found for:

| Clause | Topic | V19.6.2 | V19.7.0 | V19.8.0 |
|---|---|---|---|---|
| 5.5.1.2.2 | Initial registration initiation, MICO/T3324/T3512 paragraph | present, same wording | present, same wording | present, same wording |
| 5.5.1.3.2 | Mobility and periodic registration update, MICO/T3324/T3512 paragraph | present, same wording | present, same wording | present, same wording |
| 8.2.6.10 | MICO indication | “The UE may include this IE to request the use of MICO mode.” | same | same |
| 8.2.6.24 | T3324 value | “The UE may include this IE during the registration update procedure if it requests to use MICO mode and use the active time timer.” | same | same |
| 8.2.6.39 | Requested T3512 value | “The UE may include this IE during the registration procedure if it requests to use MICO mode and T3324 IE is included, to request a particular T3512 timer value.” | same | same |
| Table 8.2.6.1.1 | Registration Request IE rows for MICO, T3324, Requested T3512 | `O`, `TV`/`TLV`, same IEIs and lengths | same | same |

The V19.6.2 and V19.8.0 key paragraph in clause 5.5.1.2.2 reads:

> “If the UE supports MICO mode and requests the use of MICO mode, then the UE
> shall include the MICO indication IE in the REGISTRATION REQUEST message.
> If the UE requests to use an active time value, it shall include the active
> time value in the T3324 IE in the REGISTRATION REQUEST message. If the UE
> includes the T3324 IE, it may also request a particular T3512 value by
> including the Requested T3512 IE in the REGISTRATION REQUEST message.”

Clause 5.5.1.3.2 has the same MICO/T3324/T3512 paragraph (with the additional
sentence that a UE stopping MICO mode shall not include MICO indication).
No T3512 semantic delta exists between the three editions.

### Proposed exact semantics and affected samples

- **No Schema rule change recommended.** Keep `necessary-only` and the
  two-field conjunction exactly as currently defined.
- Row 132 / U06 (plain SHA-256
  `7369f55271d7e6ccf99194d192ad7417d85b947cf14e807ce28b75a0da016942`,
  OxiRush `tests/fixtures/nas-5gs.tsv` line 3, label
  `RegistrationRequest-optional`) parses `requested_t3512_value` and
  `t3324_value` but has no `mico_indication`. It remains `DECODE /
  CONDITION_VIOLATION / R-REGREQ-REQUESTED-T3512-VALUE` in all three
  snapshots; the empty-context trial row 328 is the same failure.
- The source is a hand-authored optional-IE coverage vector, not a live
  network capture. The condition is message-intrinsic here; the standard's
  “requests to use MICO mode” is evidenced by the MICO indication IE. The
  vector is not a conformant positive example for this combination.
- Encode is not reached by R4 after a Decode failure; do not count it as an
  Encode pass or a Codec failure.

### Owner decision

**No Codec or Schema rule change.** The Source/Schema Owner may reclassify
this synthetic vector as a negative/invalid optional-IE coverage vector in the
corpus manifest. That classification change is separate from the Codec and
does not alter the pinned descriptors or R4 counts.

## Owner adjudication summary

| Item | Current relation / framing | Recommendation | Owner decision |
|---|---|---|---|
| QFD EPS bearer identity | `biconditional` | `necessary-only`; same expression/binding | Required; approve correction |
| CPSR PDU session ID | `biconditional` | `sufficient-only` if one-way reading confirmed; otherwise retain and classify source | Required |
| RelayKeyRequestParameters | LV per table; clause says type 6/two-octet length | Do not guess; choose table or clause and correct bounds/IEI together | Required; 3GPP/Source clarification |
| Suggested interface identifier | occurrence value exactly 9; generic PDU address 5–29 | Keep occurrence-specific 9 pending explicit owner basis for broader range | Required |
| T3512 | `necessary-only` (MICO AND T3324) | No rule change; all three editions identical | Source classification only |

No `ca-schemas` PR #52 file was modified by this integration task. All items
remain recorded as open final-delivery items even though they do not block
integration of the confirmed generic Codec implementation.
