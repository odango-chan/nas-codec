# Round 1 — full NAS schema enablement report

Date: 2026-12-16

This report records the Round 1 result for making `nas-codec` load the CA full
5GMM + 5GSM DescriptorSet with default `LoadOptions`. **Load PASS is not Decode
PASS and is not a complete protocol implementation.**

> **Round 1.1 update (superseding statement):** the engine now supports
> rule-registry **v5 only**. The `{1, 5}` acceptance and "v1 fixture still
> loads" statements below describe the Round 1 snapshot and are no longer
> current. See [full-schema-round1-1-report.md](full-schema-round1-1-report.md).

> **Round 1.2 errata (2026-12-16):** The historical NewNAS positive results
> noted in this report depended on an invalid registry-v5 redeclaration of
> eight rules extracted from source registry generation 6. Round 1.2 restores
> the true source generation and keeps the engine v5-only; NewNAS Engine Load
> is an expected `UNSUPPORTED_REGISTRY_VERSION` rejection and NewNAS
> Decode/Encode is `NOT_RUN`. See
> [full-schema-round1-2-report.md](full-schema-round1-2-report.md).

## Baselines verified at start

- `odango-chan/nas-codec`: branch built from `origin/main`
  `f2d247c319cdd24c62bb9ce2f1f082a686b361fd`. The probe's pinned engine
  `1ad5f90dc810967974d31d6bc311c827703bc6be` differs only by the NewNAS example
  and CI/documentation changes; the engine source itself is unchanged between
  the two commits. Remote PR #4 is open/draft on the unrelated brand branch
  `feat/jiesheng-brand-identity-20261216` (head
  `88f7af34811290b2d5f7e1336bd7c34c17433a67`); it was not inspected or modified
  by this work.
- `odango-chan/ca-schemas`: the branch named in the handoff,
  `feat/nas-qos-flow-bitrate-presence-20261214`, is no longer present in the
  fetched remote. The current full-schema work is
  `feat/nas-full-schema-20261215` (local audited head
  `cb310cdc180c1717214945af3f540f5f0fdfe9d3`; fetched remote head
  `77dae24b3c1e97aadcd1e3b2a97a7ff8dc6b65af`). The full descriptor at both
  refs has SHA-256
  `6d965cb63a6ca289595fd124e7a8e3f0dda45fc00dd3b28ff831c44e6fa836f1`.
  PR #41 is open/draft at head
  `c6ddb7faee607df9fa16e43f9775f3167ef3e0d1`; PR #42 is merged with merge
  commit `c6ddb7faee607df9fa16e43f9775f3167ef3e0d1` (head
  `89256907a48c71e6210391028fe141b0257c4e62`). Later commits on the fetched
  full-schema branch are documentation/evidence refreshes; the descriptor SHA
  did not change. The ca-schemas formal schema, descriptor, PR #41 and PR #42
  were not modified by this work.
- Full schema metadata: schema `2.2.0`, registry `5`, 833 rules, 58 messages
  (37 5GMM + 20 5GSM + 1 wrapper), 108 rules reachable from the 0xC9 family.
- The full descriptor is not copied into this repository. The round-1
  environment test loads it from an external path.
- Independent review: [independent-review-round1.md](independent-review-round1.md).

## Implemented changes

### Registry v5

- *Round 1 snapshot:* default `LoadOptions{}` accepted registry generations 1
  and 5. **Superseded by Round 1.1:** only v5 is accepted; v1 and unknown
  generations are rejected.
- An unknown generation is rejected. `SupportedRegistryVersions` can only narrow
  the accepted set and can never make an unimplemented generation acceptable.
- Unknown rule kinds are rejected while loading. Known rule kinds that the
  interpreter does not implement remain fail-closed.
- Explicit rule-payload field references and element-layout step fields are
  resolved against the descriptor message graph at Load; contextual references
  without a message are checked when the rule is applied.
- A length-derivation rule's `length_width_rule_id` is now read correctly from
  the non-optional proto3 field and validated against the registered
  `LENGTH_WIDTH` rule (the three full-schema dependencies are recognised).
- No public `nascodec.v1` contract change was needed.

Details: [registry-compatibility.md](registry-compatibility.md).

### Mandatory imperative part (V, LV / LV-E)

- The fixed header is the mandatory no-IEI part through and including the
  message-type selector. Every mandatory no-IEI field after the selector is in
  the mandatory imperative part, whether its format is V, LV or LV-E. The
  presence bit alone does not make a field a header field.
- The mandatory imperative part has a leading fixed V block (scalar, bytes or
  message-typed values, including shared half octets) followed by LV/LV-E
  fields. Decode and Encode derive the V block from the same bit metadata and
  use the LV/LV-E length prefix for the remaining values. Load rejects a
  mandatory LV/LV-E field whose `length_indicator` width disagrees with its
  format.
- The full-descriptor scan classifies all 304 mandatory non-IEI fields: 234
  fixed-header fields (196 non-spare + 38 spare halves) and 70 mandatory
  imperative fields (44 V = 36 message-valued mandatory IEs + 8 spare halves,
  plus 26 LV/LV-E). No mandatory non-IEI field uses T/TV/TLV/TLV-E. The complete
  list of 70 fields, including the 26-field LV/LV-E subset, is in
  [mandatory-non-iei-fields.md](mandatory-non-iei-fields.md).
- The implementation is generic: there is no field-name or message-type switch.

### Half-octet mandatory header

- The mandatory V header now has a derived absolute bit layout. Field positions
  come from `bit_octet`, `bit_msb` and `bit_width`; fixed-width fields without
  bit coordinates take the next contiguous octet position. The fixed header must
  be contiguous and octet-aligned.
- Two half-octet fields can share one octet, in either declaration order. The
  same layout applies to the leading V block of the mandatory imperative part,
  where message-valued half fields are normalized to their value structure.
  The message-type selector offset is derived from the header layout.
- Decode and Encode validate the field's declared numeric range. A spare half
  can be declared fixed-zero with `value_min: 0`, `value_max: 0`; the engine does
  not infer that from its name.
- The synthetic fixture verifies single/shared nibbles, low-first and high-first
  order, selector offset, illegal spare values, and Decode→Encode byte equality.

### Security-protected wrapper boundary

- `SecurityProtected5gsNasMessage` has no message type and is loaded as a
  non-dispatchable message (`MessageType.Dispatchable == false`). It has no
  message-type selector, receives no invented type code and is not inserted into
  an EPD dispatch group. Its fixed fields and trailing plain payload are part of
  the descriptor model.
- A message with no `message_type_code` is structurally classified as
  non-dispatchable; no message name or free-text note is consulted.
- The engine may carry the wrapper's typed fields, but it performs no MAC
  generation/verification, ciphering or integrity processing. `Decode` targets
  plain dispatchable messages only.
- The public contract has no explicit per-message dispatch-role field. If a
  future API must automatically classify an arbitrary outer frame as plain
  message versus protected wrapper, the contract would need an explicit
  dispatch-role/security-header declaration. That is a design item, not a
  Round 1 code change.

### Rule coverage audit

The full 833-rule matrix is in
[rule-coverage-matrix.md](rule-coverage-matrix.md). Headline audit facts:

- All 833 rule payloads decode at Load.
- 819 rule ids are directly referenced by field/message metadata; following
  rule-to-rule references reaches all 833.
- 35 layout rules contain a conditional block, 1 contains a
  `DISCRIMINATOR_OCTET` step and 1 uses `NEXT_MARKER` termination.
- 3 length-derivation rules depend on `LENGTH_WIDTH`; 1 count rule uses a
  cross-message list field.
- 3 rules are INCOMPLETE (1 element layout, 2 delegated structures). They remain
  in the formal registry and fail closed if reached.

## Acceptance gates

| Gate | Status | Evidence |
|---|---|---|
| A — Registry | **PASS (Round 1 snapshot)** | *Superseded by Round 1.1:* v1 is rejected; v5 fixture and full descriptor load by default; unknown generations are rejected; caller narrowing cannot bypass. |
| B — Descriptor | **PASS (Load only)** | `Load(fullDescriptor, LoadOptions{})` succeeds: schema 2.2.0, registry 5, 833 rules, 58 messages, digest matches. |
| C — Header / mandatory IE | **PASS with one schema-metadata gap** | 234 header fields and 70 mandatory imperative fields (including 26 LV/LV-E) classified; half-octet header and mandatory V layouts and selector offsets derive from metadata; wrapper is non-dispatchable. The 46 spare half-octet fields in the formal schema do not declare fixed-zero ranges, so zero-spare validation is not active for those fields unless metadata declares it; the generic mechanism is tested on the synthetic fixture. |
| D — Regression | **PASS** | `go test ./...`, `go test -race ./...`, `go vet ./...`, and the format check were run for this branch. |
| E — Evidence levels | **PASS for the claimed levels; other levels not claimed** | See the table below. |

### Gate E — distinct verification levels

| Level | Status | Scope / evidence |
|---|---|---|
| Full Descriptor Load | **PASS** | Default options; full external descriptor; `TestFullDescriptorLoadFromEnvironment`; 833 rules, 58 messages, 234 header fields, 70 mandatory imperative fields, schema 2.2.0, registry 5. |
| Rule Metadata Validation | **PASS** | All 833 rule payloads decoded; every rule id referenced from field/message metadata and every reachable nested rule reference resolved and kind-checked; explicit field references in rule payloads and element-layout step fields resolved; unknown kind rejected; layout reference cycles rejected. |
| Rule Execution | **NOT_RUN for the full registry** | This round did not execute the full schema's message set. Known unsupported kinds remain fail-closed; no rule was silently skipped. |
| Full NAS Decode | **NOT CLAIMED** | No full-message vector suite was run. One deliberately limited `AuthenticationRequest` spot check (`7e005600020102`) decoded with the full descriptor. This is not a Full NAS Decode pass. |
| Full NAS Encode | **NOT CLAIMED** | No full-message vector suite was run. The same limited `AuthenticationRequest` spot check re-encoded byte-identically. This is not a Full NAS Encode pass. |
| Encode / Decode Round-trip | **PASS on the synthetic framing fixture and the limited spot check; NOT CLAIMED for the full schema** | Synthetic mandatory V (including message-valued shared halves), mandatory LV/LV-E, shared header halves and wrapper-field tests; one full-descriptor AuthenticationRequest spot check. |
| OpenAMSM C-oracle | **NOT_RUN** | Feasibility recorded separately; no implementation-output oracle vector was produced or copied. |

## Regression evidence

The ordinary Go gates were run on the implementation branch:

```sh
go test ./...
go test -race ./...
go vet ./...
```

The full-schema acceptance test is environment-gated because the descriptor is
external:

```sh
NAS_CODEC_FULL_DESCRIPTOR=/path/to/nas_schema.descriptor.pb \
  go test -count=1 -run '^TestFullDescriptor' -v .
```

The branch also keeps the pre-existing synthetic schema, NewNAS example
(generated descriptor), concurrency tests, error-code tests and fail-closed
tests. The new synthetic framing fixture is committed under
`testdata/schema/framing.proto` and
`testdata/schema/framing.descriptor.pb`.

The NewNAS example tests were run with the descriptor generated from the
example's `.proto` schema and passed. The external full-descriptor tests were
run with `-race` and passed.

The full-descriptor spot check is intentionally narrow. Its vector is
specification-derived, not an independent oracle; it covers the Authentication
Request's header, its `ng_ksi` mandatory V message and its ABBA LV value. It
does not exercise the 5GMM/5GSM message set and must not be cited as a full
Decode/Encode result.

## Remaining gaps

- Full 5GMM/5GSM Decode and Encode are not claimed. Round 2 must implement the
  remaining rule interpreter and then verify messages individually.
- `ALTERNATE_IEI`, `LENGTH_WIDTH`, `PLACEMENT` and `CONSISTENCY` are still not
  executed. Conditional-block encoding, `DISCRIMINATOR_OCTET`,
  `DELEGATED_PAYLOAD`, `NEXT_MARKER`, cross-message count and LENGTH_WIDTH
  dependencies remain open.
- The formal schema represents 46 spare half-octet fields without a
  numeric range; the engine cannot tell a spare from an arbitrary scalar without
  schema metadata. The generic `value_min/value_max` enforcement is implemented
  and tested, but the formal schema needs `0..0` metadata (or an explicit
  fixed-bit declaration) before this can be reported as full-schema spare-bit
  validation. The formal schema was not changed in this round.
- The formal `security_header_type` fields also do not declare the plain-only
  value range. The engine remains a plain-NAS codec; a caller must not pass
  protected frames. Automatic frame-classification needs a contract/API design.
- OpenAMSM remains NOT_RUN; see
  [openamsm-oracle-feasibility.md](openamsm-oracle-feasibility.md).

## Contract-change position

No public `nascodec/v1` Protobuf contract change was made. The existing
`value_min`/`value_max` fields are sufficient for explicit spare-bit
constraints. An explicit dispatch-role/security-header field would be a
backward-compatible addition for a future automatic wrapper-routing API, but it
is outside this round's scope and was not added.
