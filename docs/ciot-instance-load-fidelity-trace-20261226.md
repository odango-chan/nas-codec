# CiotSmallDataContainer — T0 Load-fidelity trace (2026-12-26)

This is the first T0 trace after Owner comment
[8083304218](https://github.com/odango-chan/nas-codec/issues/50#issuecomment-8083304218).
It follows the real Schema source through the production `Load` path to the
loaded rule/occurrence metadata for the fixed Ciot baseline.

It is **evidence and an obligation list, not a Load-fidelity proof**. The Lean
theorems `load_wf_sound` and `load_metadata_faithful` do not exist yet.

## 1. Fixed baseline used here

Same baseline as
[ciot-instance-baseline-and-closure-20261226.md](ciot-instance-baseline-and-closure-20261226.md):

- ca-schemas PR #52 head `be93b0e826e3b5a890b65d1e3ef0a8af444ba605`;
- Descriptor `evidence/nas_schema.descriptor.pb`, SHA-256
  `358028E28380F468D3FE24177C68C0D530D4CDD4CB87B4EEAB190AC988C52E84`;
- production `Load` from integration Runtime tree `3cadb10` (report baseline
  integration head `7114bf7`, later remote test commits did not change the
  production Runtime tree).

## 2. Production Load path (real functions)

`schema.go:143` `Load(descriptorSet []byte)`:

1. unmarshal `descriptorpb.FileDescriptorSet`;
2. `protodesc.NewFiles` builds the protobuf file/message/field registry;
3. `resolveExtensions` (`schema.go:280`) resolves NAS extension descriptors;
4. `loadFileMetadata` (`schema.go:314`) reads file/message/field metadata;
5. `loadRuleRegistry` (`schema.go:385`) loads embedded rules from the
   DescriptorSet;
6. `validateRuleRegistryReferences` validates rule references;
7. `scanDescriptors` (`schema.go:462`) records message/IE/wire metadata;
8. `buildMessages` (`schema.go:520`) builds dispatchable message/field plans;
9. `validateRuleReferences` validates resolved rule references;
10. `buildPlacementPlans` builds placement plans;
11. `validateConsistencyRules` validates consistency rules;
12. `prewarmRuleCaches` (`schema.go:214`) warms and validates reachable rules.

The actual `Load` output for this Descriptor is
[ciot-instance-loaded-metadata-20261226.txt](ciot-instance-loaded-metadata-20261226.txt):
`schema_version=2.4.0`, `registry=8`, `spec=3GPP TS 24.501 V19.6.2`.

## 3. Loaded Ciot rule/occurrence evidence

The loaded metadata output records the following real rule objects:

| Rule ID | Loaded kind | Readiness | Loaded content relevant to Ciot |
|---|---:|---:|---|
| `R-5GMM-CIOT-CONTAINER-LAYOUT` | element layout | executable | steps `data-type` field; `contents` one-of variant with `SharesDiscriminatorOctet:true`; `end` |
| `R-5GMM-CIOT-DATA-TYPE-VARIANT` | condition | executable | three biconditional bindings for `control_plane_user_data`, `sms_data`, `location_services_message`, scope 3, data-type condition expression |
| `R-5GMM-CIOT-CONTROL-PLANE-USER-DATA-LAYOUT` | element layout | executable | steps `ddx`, `pdu-session-identity`, `control-plane-user-data`, `end` |
| `R-5GMM-CIOT-SMS-DATA-LAYOUT` | element layout | executable | steps `spare-bits`, `sms-message`, `end` |
| `R-5GMM-CIOT-LOCATION-SERVICES-LAYOUT` | element layout | executable | steps `ddx`, `spare-bits`, one-octet length field (`LengthWidth:1`, derivation `R-5GMM-CIOT-ADDITIONAL-INFORMATION-LENGTH`), `additional-information` with `LengthFromField:length_of_additional_information`, `location-services-message`, `end` |
| `R-5GMM-CIOT-ADDITIONAL-INFORMATION-LENGTH` | length derivation | executable | loaded rule present |

The loaded occurrence metadata for the real
`ControlPlaneServiceRequest.ciot_small_data_container` field
(`nas_5gmm.proto:7628`) is:

- format `5`, category `4`, presence `2`;
- IEI `111`, IEI width `8`, length indicator `1`, encoding order `7`;
- value minimum `2` octets, value maximum `255` octets;
- condition rule `R-CPSERVICEREQ-CIOT-SMALL-DATA-CONTAINER`.

This matches the Schema source fields and the Ciot model's first-octet / branch
/ length structure at the level recorded above.

### 3.1 Executable metadata-fidelity test

The integration branch also contains
`ciot_load_metadata_fidelity_test.go`
(`TestCandidateDescriptorCiotLoadMetadataFidelity`), which uses package-internal
accessors to assert the actual `Load` result for the fixed Descriptor:
`ieMeta`, `wireMeta`, per-field bit coordinates, value bounds, condition
bindings, layout steps, length derivation and the occurrence metadata.

Two fixes were needed in that concurrently added test before it could run:
`protoreflect.FullName` was formatted with `.String()` instead of `string(...)`,
and the expected location enum value omitted the actual `_CONTAINER` suffix.
After those fixes the test passes locally with the pinned Descriptor; see
[ciot-instance-load-test-evidence-20261226.txt](ciot-instance-load-test-evidence-20261226.txt).
This is executable T0 test evidence, not a formal proof of `Load` fidelity.

## 4. What is still missing for T0

The following are **not proved** and are required for T0:

1. **No Lean model of `Load` / Descriptor.** There is no Lean definition of
   `Desc`, `WF`, `load_wf_sound` or `load_metadata_faithful`. The current Ciot
   Lean module is an independent model over `CiotMessage`, not a model of
   `Load`.
2. **No source-to-Descriptor proof.** ca-schemas has generated Descriptor and
   drift checks, but no Lean proof that `nas_5gmm_ies.proto` / `nas_rules.proto`
   generation preserves field paths, bit regions, formats, length bases,
   conditions, scopes and dispatch keys.
3. **No proof for `loadFileMetadata`, `loadRuleRegistry`, `scanDescriptors`,
   `buildMessages`, `validateRuleReferences`, `buildPlacementPlans`,
   `validateConsistencyRules` or `prewarmRuleCaches`.**
4. **Nested Ciot field metadata is not exposed by the public `Schema` API.**
   `CiotSmallDataContainer` and its branch messages are non-dispatchable IE
   messages; `Schema.MessageByFullName` does not return them. The loaded rule
   steps are visible through `Schema.Rule`, but the actual loaded per-field
   bit coordinates (`fieldsByMessage`, `wireMeta`) are private. The new
   package-internal `TestCandidateDescriptorCiotLoadMetadataFidelity` test
   checks them as executable evidence, but the public API still does not expose
   them and no Lean theorem models them.
5. **No generic mapping theorem.** The model is hand-shaped for the Ciot
   structure; a generic Descriptor/rule interpreter and its Load-fidelity proof
   remain open.
6. **Counterexample #127 is unresolved.** The reserved DDX=3 vector is accepted
   by Runtime but rejected by Lean `LegalCiot`; see
   [ciot-instance-baseline-and-closure-20261226.md](ciot-instance-baseline-and-closure-20261226.md)
   and nas-codec #127 / ca-schemas #57.

## 5. T0 next obligations

- Define a Lean descriptor/rule snapshot for the fixed Ciot instance (or expose
  the loaded nested metadata through a reviewable internal API) and prove the
  relevant fields/rules are present with the required semantics.
- Prove the production Load path preserves those fields and rules; list any
  unsupported operations and fail-closed behavior.
- Only then connect T0 to the independent Ciot semantics and to T5.
