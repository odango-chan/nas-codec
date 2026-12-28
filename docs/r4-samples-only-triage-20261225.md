# R4 samples-only first-pass triage — 2026-12-25

This is the first-pass per-row triage of the 299 unique samples replayed with
the PR #52 candidate Descriptor (`be93b0e`) at integration head `a911154`
(runtime tree unchanged from `3cadb10`). It does **not** claim full R4
acceptance: `contexts.csv` / contexts-848 remains missing and `NOT_RUN`.

The machine-readable row-level result is
[`testdata/r4/samples-only-20261225/triage-unique-299.csv`](../testdata/r4/samples-only-20261225/triage-unique-299.csv).
Every row records its first diagnostic and a first-pass classification. The
classification is evidence-based, not a claim that every Schema/Source Owner
question has been finally adjudicated.

## Summary

| Classification | Rows | Meaning |
|---|---:|---|
| `MATCH` | 244 | Decode and Encode byte-equal |
| `NEGATIVE_SAMPLE_EXPECTED_REJECTION` | 13 | CHECK negative/boundary inputs correctly rejected |
| `SCHEMA_SCOPE_ENCODE_ONLY` | 13 | Decode succeeds; Encode rejects a missing conditional field because the rule scope is `ENCODE` |
| `SAMPLE_MISSING_REQUIRED_IE` | 5 | Selected PDU session type is IPv4 but PDU address IEI 0x29 is absent |
| `SAMPLE_OPTIONAL_VECTOR_INVALID` | 5 | OxiRush optional-IE vectors violate necessary-only timer/backoff conditions |
| `SCHEMA_OWNER_QFD_RELATION` | 4 | QFD EPS bearer identity relation pending Schema Owner |
| `UNSUPPORTED_SECURITY_WRAPPER` | 3 | Non-zero security header type; outside the plain-codec contract |
| `LEGAL_NON_UNIQUE_ENCODING` | 3 | Byte-different but semantic-equal normalization (not byte-equal) |
| `SAMPLE_RESERVED_BITS_NONZERO` | 2 | free5gc vectors carry non-zero spare/reserved bits |
| `SCHEMA_OWNER_SUGGESTED_IID_LENGTH` | 2 | Occurrence-specific 9-octet vs generic PDU-address bound pending Owner |
| `SAMPLE_SYNTHETIC_OPTIONAL_INVALID` | 1 | Row 132 optional-IE vector violates the T3512 necessary-only condition |
| `SAMPLE_UPSTREAM_TEST_DEFECT` | 1 | Row 276 free5gc input uses 0x44 where CfgUpdateComplete is 0x55 |
| `SAMPLE_OR_SCHEMA_QUESTION_MAPPED_EPS` | 1 | Row 319 uses arbitrary bytes as structured MappedEpsBearerContexts |
| `SCHEMA_OWNER_CPSR_RELATION` | 1 | CPSR PDU session ID one-way inclusion question pending Owner |
| `SCHEMA_SPEC_CONFLICT_RELAYK` | 1 | RelayKeyRequestParameters LV vs type-6/TLV-E specification conflict |

Roll-up: **244 MATCH**, **13 correctly rejected negative samples**, **22
Schema/Owner-pending**, **14 sample problems / invalid positive vectors**,
**3 unsupported security wrappers**, **3 legal normalization candidates**.
No Runtime defect was confirmed in this first pass. That is not a proof that
no Runtime defect exists.

## Confirmed sample/source finding: row 276

Row 276 is free5gc
`message/configuration_update_complete_test.go` "Configuration Update
Complete" at upstream commit `ff5ea67383b7b5841247aab712889890b4c67d55`.
The test input is `7e 00 44`; the same test's `MarshalBinary` expectation is
`7e 00 55`. In the pinned source, `CfgUpdateComplete` is the 0x55 message
type, while 0x44 is RegistrationReject.

The Codec therefore dispatches `7e 00 44` as RegistrationReject and reports
the expected missing mandatory cause (`TRUNCATED` at offset 3). Replacing only
the sample message type with 0x55 (`7e 00 55`) decodes as
`ConfigurationUpdateComplete` with the candidate Descriptor. This is a
free5gc test-vector defect, not a Runtime defect.

- Upstream test: <https://github.com/free5gc/nas/blob/ff5ea67383b7b5841247aab712889890b4c67d55/message/configuration_update_complete_test.go>
- Upstream message implementation: <https://github.com/free5gc/nas/blob/ff5ea67383b7b5841247aab712889890b4c67d55/message/configuration_update_complete.go>

No corpus byte was modified in this triage.

## Schema/Owner-pending groups

These are not Codec workarounds. The Codec continues to execute the declared
Descriptor rule.

- **Encode-only conditional scope (13 rows: 111, 119, 124, 131, 225, 376, 377,
  379, 381, 382, 385, 387, 389).** Decode succeeds and Encode reports
  `MISSING_MANDATORY` for `R-REGREQ-FIVE-GMM-CAPABILITY` (12) or
  `R-REGREQ-UE-SECURITY-CAPABILITY` (1). The rules are declared
  `NAS_CONDITION_SCOPE_ENCODE`; the decoded inputs omit a field the encode
  predicate requires. This matches the declared scope semantics but exposes a
  Schema question: should the scope be `BOTH`, or are these source vectors
  invalid? Owner decision needed.
- **QFD EPS bearer identity (4 rows: 239, 310, 322, 323).** The current
  `biconditional` requires the field in network-to-UE messages; TS 24.501
  9.11.4.12 only forbids it in mobile-originated messages. The existing
  adjudication recommends `necessary-only`; Owner approval is pending.
- **CPSR PDU session ID (row 122).** The standard's one-way "shall include
  when" wording may require `sufficient-only`; Owner adjudication pending.
- **RelayKeyRequestParameters (row 183).** Message table says LV/22–65537;
  clause 9.11.3.89 says type 6 with two-octet length. Codec follows the
  descriptor LV framing and rejects the sample as invalid; Owner/3GPP must
  choose the framing.
- **Suggested Interface Identifier (rows 326, 327).** Occurrence table gives
  value 9 octets; referenced generic PDU address permits value 5–29. Current
  descriptor keeps the occurrence-specific 9; Owner confirmation pending.
- **MappedEpsBearerContexts (row 319).** The free5gc vector uses arbitrary
  bytes `01 02 03 04` as "unimplemented optional IE" content. The current
  Schema models the TS 24.501 structured value and rejects those bytes as an
  invalid length. Schema/Source Owner should decide whether this vector is
  invalid or opaque content support is required; this is not a confirmed
  Runtime defect.

Full normative citations and proposed changes for the first four items are in
[Schema legacy adjudication](schema-legacy-adjudication-20261225.md).

## Sample-invalid / source-strictness groups

- **Missing PDU address (5 rows: 192, 193, 238, 320, 321).** The decoded
  selected PDU session type is IPv4; the PDU address IEI 0x29 is absent while
  `R-PDUSESSESTACC-PDU-ADDRESS` requires it for IPv4/IPv6/IPv4v6. These are
  not positive acceptance vectors under the declared rule.
- **Optional-IE timer/backoff vectors (5 rows: 137, 141, 148, 177, 205).**
  OxiRush's synthetic optional-IE vectors include a timer/backoff IE while the
  rule's necessary-only cause condition is false.
- **Reserved bits (2 rows: 378, 380).** free5gc test vectors carry non-zero
  spare/reserved bits while the Schema enforces the TS zero value.
- **Row 132 (1).** Synthetic optional-IE vector has requested_t3512_value
  without mico_indication; the necessary-only rule is unchanged across the
  checked V19.6.2/V19.7.0/V19.8.0 editions.

These are classified as sample problems under the current authoritative
Schema; Source Owner may reclassify them in the corpus manifest, but no
sample was deleted or mutated here.

## Correct negative rejections and unsupported inputs

- **Negative CHECK samples (13 rows: 277, 311, 312, 313, 314, 315, 316, 317,
  318, 383, 384, 398, 399).** Truncated headers/lengths, wrong/invalid EPD or
  missing mandatory container type; each is rejected with a structured error
  as expected.
- **Security-protected wrappers (3 rows: 297, 298, 400).** Non-zero security
  header type (`SHT` 2/3) is outside the plain-codec contract; the README
  states that ciphering/integrity protection and automatic protected-wrapper
  dispatch are not provided. This is an unsupported capability, not a Runtime
  defect.
- **Legal normalization candidates (3 rows: 303, 405, 407).** All are
  `BYTE_DIFFERENT_SEMANTIC_EQUAL`: row 303 drops an ignored unknown
  non-comprehension IE; rows 405/407 change IE ordering. They are not
  byte-equal and are not counted as MATCH.

## Next actions

1. Get Schema Owner decisions for the 22 Schema/Owner-pending rows; if a rule
   or scope changes, regenerate the Descriptor and rerun samples-only and
   contexts-848 replay.
2. If source vectors are confirmed invalid, reclassify them in the corpus
   manifest without editing the original bytes.
3. Report the free5gc row-276 test defect upstream; retain the original row
   and its classification here.
4. Restore `contexts.csv` and run contexts-848. Until then, full R4 remains
   blocked and no 848-trial result is claimed.
