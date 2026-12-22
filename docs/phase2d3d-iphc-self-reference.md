# Phase 2-D.4: IPHC Self-Referential Conditional Decode Ordering

Phase 2-D.4 documents and implements the Decode ordering for a conditional
block whose presence rule reads fields that the block itself produces. The
formal instance is the IP header compression configuration layout, whose
`additional_context_parameters_type` and
`additional_context_parameters_container` fields are paired by a presence
condition:

- type is present while the container is present;
- container is present while the type is present.

Before this phase, Decode evaluated that condition before the block body, saw
both fields absent and skipped the block. The true-branch wire then failed with
`TRAILING_OCTETS`. Encode already worked and is unchanged.

## Commit

- Phase 2-D.4 implementation commit: `cfc0f36`.
- Base for the change: `0903457` (Phase 2-D.3-C documentation commit).

## Documented Decode order

For a conditional block whose body is terminal in the current element sequence:

1. Evaluate the block condition with the fields already available.
2. If the condition is true, decode the block body normally.
3. If the condition is false but the element still has octets, and the rule
   references a field produced inside this block, decode the block body bounded
   by the element end.
4. Re-evaluate the condition with the decoded fields. If it is still false,
   fail closed with `CONDITION_VIOLATION`.
5. If no element octets remain, skip the block. The shared field-level
   condition walker still rejects a block whose condition requires fields that
   are absent.

The fallback is not a heuristic for arbitrary missing conditions. It requires
both:

- the block to be terminal in its sequence and the enclosing sequence to be
  terminal in the element; and
- the block rule to have a binding on a field inside that block whose expression
  reads a field inside the same block.

The detection walks the closed condition expression tree (operand, all-of,
any-of, not) and honors the binding scope for Decode. Non-terminal
self-referential blocks keep the pre-existing fail-closed ordering because a
later layout step could own the remaining octets.

This is a generic interpreter rule. There is no IPHC message-name or rule-ID
branch in the implementation.

## Formal wire evidence

Through the real `PduSessionModificationCommand` message:

| Case | Expected wire | Result |
|---|---|---|
| additional parameters absent | `2e0000cb6603001234` | Encode + Decode + re-Encode pass |
| additional parameters present | `2e0000cb660600123401a1b2` | Encode + Decode + re-Encode pass |

The block-present case now decodes the
`additional_context_parameters_type = 1` and
`additional_context_parameters_container = a1b2` fields, and re-Encoding the
decoded message reproduces the original wire.

Test: `phase2d2b_real_test.go`,
`TestPhase2D2BFormalConditionalBlockWire`,
subtests `IP_header_compression_configuration_layout` /
`additional parameters absent` and `additional parameters present`.

## Coverage change

- `R-IPHC-CONFIGURATION-LAYOUT`: PARTIAL → SUPPORTED, because both branches are
  now wire-verified in Encode and Decode.
- Rule counts: `SUPPORTED 400 / PARTIAL 412 / UNSUPPORTED 18 /
  SCHEMA_INCOMPLETE 3`.
- Element-layout counts: 8 Supported, 196 Partial, 1 INCOMPLETE.

The `R-IPHC-ADDITIONAL-PARAMETERS` condition rule was already Supported; it is
now executed on both directions of the public wire path.

## Verification commands and results

Local, `GOWORK=off`:

- `go build ./...` - PASS
- `go vet ./...` - PASS
- `go test -count=1 ./...` (no formal descriptor) - PASS
- `go test -count=1 ./...` (with formal descriptor) - PASS
- `go test -count=1 -race ./...` (no formal descriptor) - PASS
- `go test -count=1 -race ./...` (with formal descriptor) - PASS

## Remaining work

1. Phase 2-D.5: one-of variant without a length, discriminator octet,
   length-width `NONE` and delegated payload.
2. Real NAS corpus regression.
3. Final independent review, PR update and final report.
