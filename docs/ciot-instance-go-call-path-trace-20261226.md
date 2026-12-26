# CiotSmallDataContainer — T5 Go call-path trace (2026-12-26)

This is the first T5 source-path trace for the fixed Ciot baseline. It follows
the production `Schema.Decode` / `Schema.Encode` entries to the layout code that
handles the Ciot value. It is **not** a Go ↔ Lean refinement proof.

## 1. Decode path (production functions)

| Step | Function | Source line |
|---|---|---|
| public entry | `Schema.Decode` | `decode.go:34` |
| shared decode implementation | `decode` | `decode.go:42` |
| structural parse session | `beginParse` | `decode.go:94` |
| EPD / message-type dispatch | EPD group lookup; selector byte | `decode.go:98-112` |
| optional IE occurrence | `readIEFraming`; `validateValueOctets` | `decode.go:190`, `decode.go:194` |
| Ciot value | `decodeMessageValue` | `decode.go:626` |
| value layout selection | `decodeLayout` | `decode.go:1035` |
| layout step loop | `decodeLayoutSteps` / `decodeLayoutStepsMode` | `decode.go:1134`, `decode.go:1138` |
| oneof/shared discriminator | `decodeOneofVariant` | `layout_oneof.go:634` |
| explicit discriminator | `decodeLayoutDiscriminator` | `layout_oneof.go:490` |
| layout state | `layoutDecoder` | `decode.go:1102` |

`layoutDecoder` tracks `data`, `cursor`, `baseOctet`, `maxEnd`, `limit`,
`declaredEnds`, `namedLengths`, `pendingCounts`, `pendingOneofDiscriminators`
and `sharedOneofs`. For the Ciot path, the relevant states are the shared first
octet, the branch oneof selection, and the location additional-information
length/limit.

## 2. Encode path (production functions)

| Step | Function | Source line |
|---|---|---|
| public entry | `Schema.Encode` | `encode.go:20` |
| shared encode implementation | `encode` | `encode.go:27` |
| message-internal condition validation | `validateMessageConditions` | `encode.go:52` |
| header / mandatory part | `encodeHeader`, `encodeMandatoryPart` | `encode.go:57`, `encode.go:62` |
| IE occurrence loop | `ieFields` loop; `encodeIEOccurrence` | `encode.go:68`, `encode.go:100` |
| Ciot value | `encodeMessageValue` | `encode.go:443` |
| value layout | `encodeLayout` | `encode.go:858` |
| layout step loop | `encodeLayoutSteps` / `encodeLayoutStepsMode` | `encode.go:909`, `encode.go:913` |
| oneof/shared discriminator | `encodeOneofVariant` | `layout_oneof.go:355` |
| explicit discriminator | `encodeLayoutDiscriminator` | `layout_oneof.go:296` |
| layout state | `layoutEncoder` | `encode.go:779` |

`layoutEncoder` tracks `data`, `cursor`, `baseOctet`, `maxEnd`,
`pendingLengths`, `capturedLengths`, `writtenOneofDiscriminators` and
`sharedOneofs`. The Ciot value length is checked at
`encodeIEOccurrence` (`validateValueOctets`, `encode.go:112`) after the layout
has produced the value bytes.

## 3. State/model correspondence candidates (not proved)

| Lean model item | Go production item | Status |
|---|---|---|
| `CiotMessage` variants | dynamicpb `CiotSmallDataContainer` / branch messages | shape matches in tests; no Lean refinement |
| `LegalCiot` length bounds | Schema value bounds and `validateValueOctets` | mostly tested; DDX=3 mismatch #127; no proof |
| `encodeCiot` first-octet arithmetic | loaded layout steps + bit coordinates; PR #128 snapshot | field projections proved in Lean; no Go correspondence |
| `decodeCiot` branch selection | `decodeOneofVariant` / `decodeLayoutDiscriminator` | test vectors pass; no state proof |
| `decodeCiot` cursor/boundary | `layoutDecoder.cursor` / `maxEnd` / `limit` | not modeled in Lean |
| `encodeCiot` cursor/length | `layoutEncoder.cursor` / pending lengths | not modeled in Lean |
| Runtime error code | `TRUNCATED`, `ONEOF_SELECTION`, `INVALID_LENGTH`, `VALUE_RANGE` | negative tests pass; no Lean error-class theorem |

## 4. Test support already present

- `TestCandidateDescriptorCiotLoadMetadataFidelity`: fixed loaded Ciot field/rule
  metadata.
- `TestCandidateDescriptorCiotFieldLevelEvidence`: independent CP/SMS/location
  field inputs and expected full wires.
- `TestCandidateDescriptorCiotNegativeEvidence`: six decode negative vectors and
  zero-length location boundary.
- `TestCandidateDescriptorCiotEncodeNegativeEvidence`: three Encode negative
  paths.
- `TestCandidateDescriptorCiotLayoutStateEvidence`: direct production
  `decodeLayout` cursor consumption for CP/SMS/location values.
- `TestCandidateDescriptorCiotEncodeLayoutStateEvidence`: direct production
  `encodeLayout` value bytes for CP/SMS/location fields.
- `TestCIoTSharedDiscriminator`: four production vectors including the currently
  unresolved reserved DDX=3 vector.

## 5. T5 missing obligations

1. Define a Lean state relation for the production `layoutDecoder` /
   `layoutEncoder` state and the Ciot model's position/boundary state.
2. Prove the production `Schema.Decode` path refines `decodeCiot` for the fixed
   Ciot case, including shared first octet, oneof selection, variable lengths,
   parent value boundary, cursor movement, trailing check and errors.
3. Prove the production `Schema.Encode` path refines `encodeCiot`, including
   field presence, length derivation, shared-octet writing, value bounds and
   errors.
4. Map Runtime error codes to the independent failure classes and prove no
   successful/error divergence.
5. Cover integer bounds and termination/resource limits; current tests do not
   replace these obligations.
