# Ciot loaded-metadata test ↔ Lean snapshot mapping (2026-12-26)

This maps the executable T0 assertions in
`TestCandidateDescriptorCiotLoadMetadataFidelity` to the Lean snapshot
constants/theorems. It is a review aid, not a `Load`-fidelity proof.

| Loaded-metadata test assertion | Lean snapshot / theorem | Status |
|---|---|---|
| `CiotSmallDataContainer` IE value min 2 / max 255 | Ciot model `LegalCiot` value bounds; no dedicated descriptor snapshot field | model-level only |
| `data_type` bit octet 1, MSB 8, width 3 | `ciotDescriptorSnapshot.dataType` / `ciot_descriptor_snapshot_coordinates` | snapshot |
| oneof branch conditional presence + discriminator source `data_type` | `ciot_condition_bindings_snapshot` (three bindings, biconditional, both scope, enum values) | snapshot |
| container/CP/SMS/location layout target + step order | `ciot_layout_snapshots` | snapshot |
| shared discriminator oneof step | `ciot_layout_snapshots` + `ciotDescriptorSnapshot` | snapshot |
| DDX bit octet 1, MSB 5, width 2 | `ciotDescriptorSnapshot.cpDdx` / `locationDdx` | snapshot |
| PDU session identity bit octet 1, MSB 3, width 3 | `ciotDescriptorSnapshot.pduSessionIdentity` | snapshot |
| SMS spare bits bit octet 1, MSB 5, width 5 | `ciotDescriptorSnapshot.smsSpareBits` | snapshot |
| location spare bits bit octet 1, MSB 3, width 3 | `ciotDescriptorSnapshot.locationSpareBits` | snapshot |
| location length field bit octet 2, MSB 8, width 8 | `ciotDescriptorSnapshot.additionalInformationLength` | snapshot |
| CP/SMS payload value bounds 1..254 | Ciot model `LegalCiot`; no dedicated snapshot field | model-level only |
| location additional/payload value bounds 0..253 | Ciot model `LegalCiot`; no dedicated snapshot field | model-level only |
| additional-information length derivation rule/fields | `ciot_length_derivation_snapshot` | snapshot |
| occurrence metadata: IEI 111, width 8, format 5, category 4, presence 2, length indicator 1, value min 2/max 255, condition rule | loaded metadata output only; no Lean occurrence snapshot | missing in Lean snapshot |

Important limits:

- The Lean snapshot constants are aligned to the loaded metadata test by hand;
  no theorem yet proves that Go `Load` produces them.
- The test asserts package-internal loaded metadata (`ieMeta`, `wireMeta`,
  `fieldsByMessage`, `fieldByName`), not only public API behavior.
- This mapping does not prove generic Load fidelity or Go ↔ Lean refinement.
