# Rule registry compatibility

## What `rules_registry_version` means

The public contract defines `NasFileMetadata.rules_registry_version` as the
generation of the embedded rule registry. It changes when rules are added,
removed, renamed or re-kinded. It is **not** an engine-capability version and
does not promise that every rule in that generation is executable.

The engine therefore treats two questions separately:

1. **Registry acceptance** — can this build decode the registry's rule
   vocabulary and payload shapes?
2. **Rule execution** — does this build implement the rule kind, layout step,
   condition operand and readiness class that a requested operation needs?

The first question is answered by `Load`; the second is answered fail-closed by
Decode/Encode when a rule is reached.

## Supported generations

This build accepts registry version **8 only**. Version 1 has no compatibility
path and is rejected with `UNSUPPORTED_REGISTRY_VERSION`, as is any unknown
generation. The `nascodec.v1` Protobuf options namespace is a separate concept:
its `v1` names the contract package, not a registry generation.

The full v8 registry used by the CA full 5GMM + 5GSM DescriptorSet declares:

| Kind | Rules | Readiness summary |
|---|---:|---|
| CONDITIONAL | 380 | 122 executable, 258 semantic-only |
| ELEMENT_LAYOUT | 205 | 203 executable, 1 delegated, 1 incomplete |
| DELEGATED_STRUCTURE | 115 | 113 delegated, 2 incomplete |
| LENGTH_DERIVATION | 82 | executable metadata |
| COUNT | 28 | executable metadata |
| PLACEMENT | 10 | executable metadata (interpreter not implemented) |
| ALTERNATE_IEI | 8 | executable metadata (interpreter not implemented) |
| LENGTH_WIDTH | 3 | 2 executable, 1 partial (type 1 NONE case fails closed) |
| CONSISTENCY | 2 | executable (MUTUAL_EXCLUSION, SEQUENCE_PAIRING) |
| **Total** | **833** | |

The registry supports the nine rule kinds. All 833 v8 payloads are decoded by
`Load`; unsupported execution is not the same as unsupported registry structure.
The rule-level implementation audit is in
[rule-coverage-matrix.md](rule-coverage-matrix.md).

## Native registry gate

`rules_registry_version` is checked against the engine's native supported
generation during `Load`. There is no caller-controlled version list and no
compatibility override. This build accepts registry version 8 and rejects
versions 1, 5, 6, or any other unimplemented generation with
`UNSUPPORTED_REGISTRY_VERSION`.

The retained NewNAS example is a source fixture that declares its true source
generation 6. It is an extracted eight-rule subset, not a complete generation-6
registry and not a formal v8 registry. Its expected outcome is
`UNSUPPORTED_REGISTRY_VERSION` at Load; NewNAS Decode/Encode is `NOT_RUN`.

## What Load validates for the v8 full registry

- The descriptor sets a consistent schema version (`2.4.0`) and rule registry
  version (`8`).
- Every embedded rule is converted into the typed engine rule representation.
  An unknown rule kind is rejected at Load even when the rule is not referenced.
- Every rule identifier referenced from field/message metadata resolves and has
  the expected kind, including nested element-layout references and layout-cycle
  detection.
- Explicit message/field references in rule payloads (condition bindings,
  operands, count/length/consistency/placement fields, and element-layout step
  fields) are resolved against the descriptor's message graph. Contextual field
  references that omit the message are checked when a message applies the rule.
- Length-derivation `length_width_rule_id` dependencies are read from the
  descriptor and resolved against registered `LENGTH_WIDTH` rules.
- The full descriptor's 833 rules are all decoded. 819 rule ids are directly
  referenced by field/message metadata; following rule-to-rule references reaches
  all 833.
- Consistency payloads receive additional structural validation: kind/payload
  agreement, field references, the repeated-message list field, discriminator
  existence/type, First/Second value domain and parameter conflicts.
- Known but unimplemented rule kinds (`PLACEMENT`, `ALTERNATE_IEI`, consistency
  kinds other than `MUTUAL_EXCLUSION`/`SEQUENCE_PAIRING`) remain loaded and stay
  fail-closed when an operation needs them. `INCOMPLETE` rules are never
  executed.

The full-descriptor acceptance run is:

```sh
NAS_CODEC_FULL_DESCRIPTOR=/path/to/nas_schema.descriptor.pb \
  go test -count=1 -run '^TestFullDescriptor' -v .
```

The test asserts the descriptor's declared schema version `2.4.0`,
native registry version `8`, 833 rules, 58 messages (57 dispatchable and one
non-dispatchable envelope wrapper), 233 fixed-header fields and 71 mandatory
imperative fields (45 V and 26 LV/LV-E). The descriptor itself is not copied
into this repository; no digest identity is required by the codec.

## Compatibility statement

The public `nascodec.v1` Protobuf contract was not changed. Registry v8 is
accepted natively; callers cannot override the engine's supported generation.
Registry v1 is **not** supported by any compatibility path.
