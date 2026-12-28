# Alternate IEI / FieldReference / Consistency / Delegated — consumer trace

Fixed source snapshot: `d8a460dd18ba28580d982c0eba4e633198c044b9`, PR #38 integration branch before this audit's documentation commits.

## Scope and result

31 fields across six Proto messages:
- NasAlternateIei (4) and NasAlternateIeiRule (5);
- NasFieldReference (2);
- NasConsistencyRule (4) and NasSequencePairing (6);
- NasDelegatedRule (10).

Current trace:
- 21 fields have production Runtime consumers;
- 1 field (`NasConsistencyRule.note`) is not copied to Runtime;
- 9 fields are converted/stored but no production consumer was found:
  - `NasAlternateIei.spec_ref`;
  - eight `NasDelegatedRule` fields other than `boundary` and `boundary_known`.

The CSV contains field numbers, source lines, converter lines, internal members and consumer paths.

## Alternate IEI and references

- Alternate IEI value and width are used by `alternate_iei.go`, Decode and Encode to recognize/emit alternate IEI framing.
- The AlternateIEIRule primary/alternate IEI, width, message type and message name are consumed by message dispatch and alternate-IEI resolution.
- `NasAlternateIei.spec_ref` is copied to `AlternateIEI.SpecRef` but no Runtime read was found; currently it is traceability metadata.
- `NasFieldReference.message/field` are used across rule validation, reference resolution, consistency checks, layout and codec execution.

## Consistency

- `NasConsistencyRule.kind`, `fields` and `sequence_pairing` are consumed by consistency validation/execution and rule reference checks.
- `NasSequencePairing` fields are used by the sequence-pairing checks in `consistency.go`, including list field, discriminator, first/second value sets and one-to-one/adjacent flags.
- `NasConsistencyRule.note` is not copied to Runtime.

## Delegated rule: explicit unsupported boundary

- `message.go:696-710` checks that a delegated rule has a payload, requires `BoundaryKnown`, and accepts only a known boundary enum.
- The other eight fields (`specification`, `clause`, `table`, `fixed_octets`, `variant_octets`, `value_domain_delegated`, `boundary_spec_ref`, `note`) are converted but no production read was found.
- More importantly, Decode and Encode both reject `layoutStepDelegatedPayload` with `ErrDelegationRequired` (`decode.go:1607-1609`, `encode.go:1260-1262`). Therefore the presence of DelegatedRule metadata must not be presented as delegated payload execution support. The current implementation fails closed.

The boundary enum and BoundaryKnown are only part of the guard; they do not make the delegated layout step executable. Fixed/variant octet details and value-domain delegation remain unconsumed. This should remain an explicit unsupported capability unless a separate implementation decision authorizes the actual delegated semantics.

## Next

Continue with RuleDefinition, Message/IE/Wire/Envelope/File metadata. Then consolidate the full field matrix into an independent Descriptor AST/WF definition and ensure unsupported constructs are rejected explicitly rather than silently treated as implemented.
