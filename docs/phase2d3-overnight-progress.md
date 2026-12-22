# Phase 2-D.3 overnight progress

## Identity

- Repository: `odango-chan/nas-codec`
- Base: PR #11 head `034b5deb6a8263b6fd5fcf183771c6faf89a39e2`
  (PR #11 is unmerged; this work is stacked on it)
- Branch: `feat/phase2d3-generic-codec-overnight-20261222`
- Worktree:
  `C:\Users\z00587616\Documents\ConnectionAgent\_phase2d3-20261222\nas-codec`
- Formal schema: `odango-chan/ca-schemas` commit
  `707d8132b5e28478589402410ceaae26f230e263`, schema `2.2.0`, registry v5
- Formal DescriptorSet SHA-256:
  `0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6`
- Local formal descriptor:
  `C:\Users\z00587616\Documents\ConnectionAgent\_phase2d2b-20261222\descriptor\nas_schema.descriptor.pb`
  (size 1,241,029 bytes)

## Current checkpoint

- Stage: **Phase 2-D.3-A (Message / Repeated FIELD)** implementation and tests
  complete; pending commit and push at the time this file was written.
- Last committed baseline: `034b5de` (PR #11).
- Draft PR: not created yet; create it after the first push.

### Completed

- New generic message/repeated layout FIELD interpreter in
  `layout_nested.go`, integrated into `encode.go` and `decode.go`:
  - singular message FIELD from its child element layout, contract-fixed value
    size, or declared length source;
  - repeated message FIELD from the element layout or fixed child structure;
  - repeated scalar FIELD using the declared per-element width or bit
    coordinates;
  - self-delimiting child layouts, parent/ancestor scope isolation, per
    repeated-instance child scope, zero-length count-delimited elements,
    no-progress rejection, element-count safety cap and layout-depth guard;
  - open-ended child layouts accepted only as the terminal value; non-terminal
    open-ended children fail with `UNSUPPORTED_RULE`;
  - recursive `LENGTH_FIELD` -> message value framing removed a shadowed value
    bug, and named-field length rules accept a message-typed measured field
    because the declared boundary is enforced on the child.
- New original synthetic fixture:
  - `testdata/schema/phase2d3a.proto`
  - `testdata/schema/phase2d3a.descriptor.pb`
  - `scripts/gen-phase2d3a-fixture.sh`
  - `phase2d3a_test.go`: composite round trips, embedded length, open
    boundaries, missing required child, truncation, count mismatch and
    derived count/length cases.
- New formal tests:
  - `phase2d3a_real_test.go`:
    `TestPhase2D3AFormalMessageFieldLayouts` (PagingRestriction and SOR
    location validity direct layout execution) and
    `TestPhase2D3AFormalPayloadContainerEventNotification` (public wire
    Encode/Decode/re-Encode through `DlNasTransport`).
- `phase2d2b_inventory_test.go` model and counts updated to the new engine
  capability: 30 of 64 conditional blocks and 5 of 35 complete layouts.
- `.github/workflows/go.yml` regenerates the Phase 2-D.3-A fixture and requires
  the two new formal tests.
- `docs/rule-coverage-matrix.md` records the Phase 2-D.3-A update:
  `SUPPORTED 391 / PARTIAL 421 / UNSUPPORTED 18 / SCHEMA_INCOMPLETE 3`.
  Promoted rules:
  `R-5GMM-PAYLOAD-CONTAINER-EVENT-LAYOUT`,
  `R-5GMM-PAYLOAD-CONTAINER-EVENT-INDICATOR-LAYOUT`,
  `R-5GMM-PAYLOAD-CONTAINER-EVENT-INDICATOR-LENGTH`,
  `R-5GMM-PAYLOAD-CONTAINER-EVENT-COUNT`.

### Tests executed

Local, `GOWORK=off`:

- `go build ./...` - PASS
- `go vet ./...` - PASS
- `go test -count=1 ./...` (no formal descriptor) - PASS
- `go test -count=1 ./...` (with formal descriptor) - PASS
- `go test -count=1 -race ./...` (no formal descriptor) - PASS
- `go test -count=1 -race ./...` (with formal descriptor) - PASS

### Unresolved / next

1. Commit and push the Phase 2-D.3-A work; create the cumulative Draft PR.
2. Phase 2-D.3-B: bytes layout FIELD steps with bit coordinates (octet-aligned
   and fixed-width first).
3. Phase 2-D.3-C: Length/Count derivation for Length of scalar/message/nested
   layout/conditional block/multi-field, cross-field lengths, dynamic width and
   count consistency (including `R-COUNT-QOSRULE-PACKET-FILTERS`).
4. Phase 2-D.4: IPHC self-referential conditional Decode ordering.
5. Phase 2-D.5: one-of variant without length, discriminator octet,
   length-width NONE and delegated payload.
6. Real NAS corpus regression and final report.

## Recovery

```powershell
Set-Location C:\Users\z00587616\Documents\ConnectionAgent\_phase2d3-20261222\nas-codec
git status --short
git log --oneline -5
$env:GOWORK = "off"
$env:NAS_CODEC_FULL_DESCRIPTOR = "C:\Users\z00587616\Documents\ConnectionAgent\_phase2d2b-20261222\descriptor\nas_schema.descriptor.pb"
$env:CA_NAS_DESCRIPTOR = $env:NAS_CODEC_FULL_DESCRIPTOR
go test -count=1 ./...
```
