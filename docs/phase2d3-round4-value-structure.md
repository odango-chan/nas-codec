# Phase 2-D.3 Round 4 — value-structure one-ofs, message fields and derived lengths

## 1. Scope and commits

Round 4 extends the generic value-plan (non-layout) message interpreter and adds
public evidence for the Remote UE report path. It is split into two implementation
commits and one targeted review-fix commit on top of the Round 3 documentation tip
`ee0d5e8`:

| Commit | Purpose |
|---|---|
| `dff834d` | Round 4A: value-plan one-ofs, non-repeated message fields, strings/bytes and conditional element-layout one-of fields |
| `e9eb501` | Round 4B: value-plan following/constant length derivation, mandatory length-field validation, bytes cursor advance, named-length-bounded nested layouts and the public RemoteUeReport path |
| `0ed9bc8` | Round 4 review fixes: condition-false bit-field coverage checks, mandatory length-field presence, mixed encoding-order guard and the PRUK/HPLMN public RemoteUeReport case |

The branch is `feat/phase2d3-generic-codec-overnight-20261222`, stacked on
unmerged PR #11 head `034b5deb6a8263b6fd5fcf183771c6faf89a39e2`. PR #12 remains
Draft; no merge, tag or publish was performed.

## 2. Round 4A — value structures

- Real value-plan one-of groups are detected and encoded/decoded through the
  existing one-of selection machinery. Message, bytes and scalar members are
  supported. Selection uses `WhichOneof`, declared discriminators and conditions;
  wire-type discriminator octets fail closed, synthetic proto3 optional one-ofs
  are ignored, and child boundaries use fixed value plans, declared lengths,
  element layouts or terminal-value limits. Unselected or ambiguous members fail
  closed.
- Non-repeated message fields in value plans use fixed bit coordinates, fixed
  value sizes, layout boundaries, declared/derived lengths or terminal
  consumption. Child IE `value_min_octets`/`value_max_octets` and mandatory
  presence are validated at the value-plan boundary.
- Terminal unframed strings (UTF-8) and bytes are supported, including empty
  values, without minimum-length padding. Non-terminal unframed values fail
  closed.
- Message-value octet bounds are validated at value-plan encode/decode
  boundaries, including nested one-of and message children.
- Conditional one-of member FIELD steps in element layouts execute: the step is
  skipped when its condition is false/absent, and a selected-but-absent or
  false-but-present member fails closed. `RemoteUeProtocolAndAddressInformation`
  round-trips directly through this path.
- Value-plan decoding is condition-aware. A condition-false bit-coordinate field
  is skipped so its absent value does not trigger range errors; the Round 4
  review fix verifies that any bits in the skipped field that are not covered by
  another decoded field or a declared fixed region are zero (see section 5).
  Conditional fields without bit coordinates are not silently skipped; their
  normal decoders fail closed or the post-decode condition walk validates
  presence.

## 3. Round 4B — derived value-plan lengths and the Remote UE path

- Value-plan length-derived scalar fields execute for following-octets and
  constant measures when the field has explicit, octet-aligned bit coordinates
  of at most eight octets. The length field is reserved, the containing value is
  sized (including variable tails and IE/wire minimum padding where applicable),
  then the derived value is written and range-checked. The caller's placeholder
  value is ignored.
- Decode reads the length field and verifies after the complete element that its
  declared following/constant length ends exactly at the value boundary. Length
  fields with named measures, length-width rules or non-octet-aligned widths fail
  closed in value plans; layout rules retain their separate support for those
  measures. A length-derived field is treated as structurally mandatory for
  decoding, so an empty or truncated value cannot pass by skipping the field.
- The value-plan byte decoder now advances the sequential cursor after an
  absolute bit-coordinate bytes field, so following variable tails do not reread
  the consumed bytes.
- Nested message layouts that may consume the remaining parent octets are now
  allowed when the enclosing step has a named length (or a length source). Encode
  and Decode therefore agree on the Remote UE ID layout, whose `nai` one-of
  member is terminal and variable. Capture and named-length derivation happen
  around the independently encoded child; no unbounded child is accepted.
- Mixed nil/non-nil encoding-order declarations in a value-plan one-of group are
  rejected rather than being treated as equal.

## 4. Public evidence, tests and vectors

New focused tests:

- `TestPhase2D4ServiceLevelValueMessages` — ServiceLevelDeviceId string/empty
  rejection and ServiceLevelAaServerAddress IPv4/IPv6/IPv4v6/FQDN one-of paths.
- `TestPhase2D4RemoteUeValueMessageFields` — TCP and UDP+TCP port-range message
  fields.
- `TestPhase2D4MobileIdentityValueOneof` — 5G-GUTI and 5G-S-TMSI one-of members,
  missing member and inconsistent member rejection.
- `TestPhase2D4PublicServiceLevelValues` — public
  `ServiceLevelAuthenticationCommand` wire
  `2e0000d8000c10034142432005010a000001`, including the length placeholder
  derivation cases.
- `TestPhase2D4RemoteUeProtocolLayout` — direct
  `RemoteUeProtocolAndAddressInformation` wire `090a00000101020304`.
- `TestPhase2D4ValuePlanLengthFields` — MbsTaiList (following length before
  bytes), EcsFqdnAddress, EcsSupportedPlmnInformation (24-bit length before
  bytes), NrCgiList (length before a repeated element list) and negative
  following-length cases.
- `TestPhase2D4PublicRemoteUeReport` — public `RemoteUeReport` wire with one NAI
  remote UE context, TCP/IPv4 port range and HPLMN absent:
  `2e0101da760010010e0103616263090a00000101020304`.
- `TestPhase2D4PublicRemoteUeReportPrukHplmn` — public `RemoteUeReport` wire with
  one 64-bit PRUK context, TCP/IPv4 port range and HPLMN present:
  `2e0101da760018011609080102030405060708090a00000101020304010203`.
- `TestPhase2D4ConditionalBitFieldPresence` — valid zero PCP bits
  (`ExtendedVlanPcpDeiComponent` `11`) and rejected non-zero PCP bits when the
  condition is false (`1f`), with `CONDITION_VIOLATION`.
- `TestPhase2D4TruncatedLengthField` — empty MbsTaiList value is rejected as
  `MISSING_MANDATORY` for `length_of_mbs_tai_list_contents`.

The two new real-vector samples in `testdata/vectors/phase2c.json` are:

| Vector | Message | Wire | Source |
|---|---|---|---|
| `oxirush-service-level-authentication-command-device-id` | `ServiceLevelAuthenticationCommand` | `2e0101d80003100131` | OxiRush `nas-5gs.tsv:92` |
| `oxirush-service-level-authentication-complete-device-id` | `ServiceLevelAuthenticationComplete` | `2e0101d90003100131` | OxiRush `nas-5gs.tsv:93` |

Both were checked against `corpus-v0.4/samples.csv` and strict round-trip through
`TestPhase2CRealVectors`. They exercise the known Service-level-AA parameter type
0x10 (device ID) only; they do not establish full Service-level-AA coverage.

The existing `free5gc-registration-request-range` reject vector changed from
`VALUE_RANGE` to `TRAILING_OCTETS`: the condition-aware decoder now correctly
skips the identity-typed fixed bits when `type_of_identity` is no-identity, and
the remaining extra value octets are reported as trailing. The vector remains an
invalid-input rejection and was not weakened. No other real-vector expectation
changed.

## 5. Independent review and fixes

- `reviewer-round4a` reviewed `dff834d` and returned **GO** with no HIGH finding.
  It raised one MEDIUM: a condition-false bit-coordinate value field was skipped
  without checking for non-zero bits, so an input such as
  `ExtendedVlanPcpDeiComponent` `1f` could be accepted. It also noted LOWs for
  conditional message fields without bit coordinates, the lack of an
  encode-side condition skip, and the mixed nil/non-nil one-of encoding-order
  guard. It independently verified the two OxiRush vectors, the
  `free5gc-registration-request-range` expectation change, and a message count of
  21/58 at `dff834d`. It recommended no promotion from `dff834d` alone because
  `R-REMOTE-UE-PROTOCOL-AND-ADDRESS-INFORMATION-LAYOUT` had direct formal
  evidence but no public wire path yet.
- `reviewer-round4b` reviewed `e9eb501` and returned **GO** with no HIGH finding.
  It raised one MEDIUM: a value-plan length-derived field with unspecified
  presence could be skipped when it started beyond the available data, so an
  empty MbsTaiList value passed without a length check. It also noted LOWs that
  value-plan named/length-width/non-octet length fields now fail closed (broader
  than the change's new support) and that value-plan length coverage is limited
  to the four tested structures. It confirmed the
  `RemoteUeReport` wire and the 22/58 message count, and recommended the 11
  promotions listed in section 7.
- `reviewer-round4fix` returned **GO** on `0ed9bc8` with no HIGH or MEDIUM
  findings. Commit `0ed9bc8` closes both MEDIUM findings:
  - skipped condition-false bit fields are checked against decoded-field and
    fixed-region coverage; uncovered non-zero bits return `CONDITION_VIOLATION`;
  - value-plan length-derived fields are required to be read, so empty/truncated
    values fail with `MISSING_MANDATORY`;
  - the mixed nil/non-nil one-of encoding-order guard is hardened;
  - the PRUK/HPLMN public RemoteUeReport case adds the HPLMN-present conditional
    block and the 64-bit PRUK variant.
  The reviewer's remaining LOW items are:
  - `checkSkippedConditionalBits` only receives top-level skipped fields;
    conditional scalar-bit one-of members are not included, and unselected
    one-of members are excluded from coverage. In this descriptor all such
    members are in layout-driven messages, so no formal value-plan path is
    reachable; this is a theoretical future-descriptor gap.
  - Condition-false fields without bit coordinates now fall through to normal
    decoding. Public Decode/Encode still rejects condition-false present fields
    through the post-decode condition walk, and conditional message fields
    without bit coordinates fail closed. The internal `decodeMessageValue`
    helper does not run that walk and may over-reject a valid condition-false
    absent non-bit-coordinate field; no formal reachable value-plan case was
    found. The encode-side condition skip for non-terminal unframed bytes and
    the intentionally fail-closed value-plan named/width/non-octet length
    measures also remain documented residuals.
  - RemoteUeReport public evidence covers NAI and 64-bit PRUK identities,
    TCP/IPv4, and HPLMN present/absent. IMEI/IMEISV identities and UDP-only,
    UDP+TCP, IPv6 and Ethernet address variants remain direct/formal or
    untested, not public-wire verified. This caveat attaches to the seven
    RemoteUE-chain promotions and to any claim of full Service-level-AA/QoS
    coverage.
  The reviewer independently reconfirmed 22/58, 48/304/56/0 corpus results
  (unique 22/230/47/0), the one-of encoding-order guard against all 36 formal
  value-plan one-of groups, and the PRUK/HPLMN wire byte layout.

## 6. Correction to the RemoteUeReport wire

An earlier review prompt contained a typo in the NAI wire
(`...0e0301616263...`). The committed and independently verified wire is
`2e0101da760010010e0103616263090a00000101020304`: context length `0e`, format/type
`01`, remote UE ID length `03`, NAI `616263`. The typo is not present in the
implementation or tests.

## 7. Rule promotions and counts

Eleven rules were promoted from Partial to Supported:

- Layouts: `R-REMOTE-UE-CONTEXT-LIST-LAYOUT`,
  `R-REMOTE-UE-CONTEXT-LAYOUT`, `R-REMOTE-UE-ID-LAYOUT`,
  `R-REMOTE-UE-PROTOCOL-AND-ADDRESS-INFORMATION-LAYOUT`.
- Count: `R-COUNT-REMOTE-UE-CONTEXTS`.
- Lengths: `R-LENGTH-REMOTE-UE-CONTEXT`, `R-LENGTH-REMOTE-UE-ID`,
  `R-LENGTH-MBS-TAI-LIST`, `R-LENGTH-NR-CGI-LIST-CONTENTS`,
  `R-LENGTH-ECS-FQDN`, `R-LENGTH-ECS-SUPPORTED-PLMN-INFORMATION`.

The Remote UE rules are backed by the two public `RemoteUeReport` wires and the
direct `RemoteUeProtocolAndAddressInformation` test. The four value-plan length
rules are backed by the direct formal value-plan round-trip tests and the MBS/ECS
negative length cases. The public `RemoteUeReport` evidence covers NAI and
64-bit PRUK remote UE identities, TCP/IPv4 port range, and HPLMN present/absent;
the IMEI/IMEISV remote UE identity variant and other protocol/address variants
remain direct/formal or layout-level support, not public-wire verified.

Kept Partial (not claimed complete):

- `R-LENGTH-ECS-SUPPORTED-PLMNS-LIST`, `R-LENGTH-RTP-PAYLOAD-INFORMATION-LIST`
  and `R-LENGTH-MAPPED-EPS-CONTEXT` have generic following-length support but no
  targeted new evidence.
- `R-SERVICE-LEVEL-AA-PARAMETER-LAYOUT`,
  `R-SERVICE-LEVEL-AA-CONTAINER-LAYOUT`, `R-QOS-FLOW-PARAMETER-LAYOUT`,
  `R-QOS-FLOW-DESCRIPTION-LAYOUT` and `R-N3QAI-PARAMETER-LAYOUT` retain the
  unselectable `unknown` one-of member. The OxiRush vectors cover only known
  parameter type 0x10.
- `R-QOSRULE-LAYOUT`, `R-QOSRULE-PACKET-FILTER-LIST-LAYOUT`,
  `R-QOSRULE-PARAMETER-LIST-LAYOUT` and `R-QOSRULE-PACKET-FILTER-OCTET-LAYOUT`
  retain placement, discriminator, unbounded one-of and incomplete delegated
  child blockers.
- Value-plan named-field length measures, length-width rules and
  non-octet-aligned length widths remain fail-closed in the value-plan
  interpreter; the layout interpreter's separate support is unchanged.
- TAI-list container semantics, PLACEMENT, ALTERNATE_IEI and the three
  SCHEMA_INCOMPLETE rules remain outside this round.

Resulting counts:

- Rule status: **SUPPORTED 424 / PARTIAL 388 / UNSUPPORTED 18 /
  SCHEMA_INCOMPLETE 3** (total 833).
- Conditional-block static model: **25/35** complete layouts and **53/64** child
  sequences. The static model remains conservative about named-length-bounded
  nested layouts; the public `RemoteUeReport` wires execute the complete
  `R-REMOTE-UE-CONTEXT-LAYOUT`, including both states of its `hplmn-id`
  conditional block.
- Formal public-wire-verified conditional blocks: **16/64**.
- Formal message types with public wire evidence: **22/58** — 19 real-vector
  message types plus formal-only `DlNasTransport`,
  `PduSessionModificationCommand` and `RemoteUeReport`.

## 8. Corpus regression

The temporary v0.4 harness was rerun with the pinned descriptor and empty caller
context after Round 4A, Round 4B and the review fixes. All runs produce:

| Slice | Records | MATCH | DECODE | ENCODE | DIFF |
|---|---:|---:|---:|---:|---:|
| All records | 408 | 48 | 304 | 56 | 0 |
| Unique inputs | 299 | 22 | 230 | 47 | 0 |

No previously matching sample was lost and DIFF remains 0. The two new matches
are the OxiRush Service-level-AA samples. No old non-match became a match except
those two. Sixty-eight records changed error classification, mostly from
`VALUE_RANGE` to `MISSING_CONTEXT` or `MISSING_MANDATORY` as condition-false
identity fields are now correctly skipped; six became
`ENCODE:MISSING_CONTEXT`, two became `DECODE:FIXED_BITS`, one became
`DECODE:TRUNCATED`, and the two OxiRush samples became matches. The temporary
harness is not committed.

## 9. Verification

Local validation used `GOWORK=off`:

- `go build ./...` — PASS.
- `go vet ./...` — PASS.
- `go test -count=1 ./...` without the formal descriptor — PASS.
- `go test -count=1 ./...` with the pinned formal descriptor — PASS.
- `go test -count=1 -race ./...` without the formal descriptor — PASS.
- `go test -count=1 -race ./...` with the pinned formal descriptor — PASS.
- Targeted Round 4 tests (`TestPhase2D4...`), `TestPhase2CRealVectors`, and the
  full corpus regression — PASS.

GitHub Actions for `0ed9bc8`:
[run 51150938862](https://github.com/odango-chan/nas-codec/actions/runs/51150938862)
— success.

## 10. Remaining risks and next priorities

1. Implement TAI-list container semantics for multiple open-ended partial-list
   elements; this is the next broad blocker for CIPHERING/LADN/NSAG layouts.
2. Implement PLACEMENT for the QoS rule packet-filter list and its fixed trailer
   fields.
3. Decide and implement the unknown/untyped one-of fallback contract for the
   ServiceLevel-AA/QoS/N3QAI parameter layouts; do not guess from wire bytes.
4. Extend value-plan length support to named-field/dynamic-width measures where
   the layout path is not used, with targeted formal tests.
5. Close the residual D.3-C items: CAG trailing-octet tolerance, cross-message
   count ordering, the 65,536-element cap fixture and non-terminal unframed
   bytes.
6. Add more real public vectors for the Remote UE address/identity variants and
   the remaining ServiceLevel-AA parameter types.
