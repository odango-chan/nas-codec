#!/usr/bin/env bash
# Regenerate the committed Phase 2-C wire fixture descriptor set.
#
# The descriptor is committed so `go test ./...` and CI run without protoc.
# Run this script only when testdata/schema/wire.proto changes.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
protoc_bin="${PROTOC:-protoc}"
output="${1:-${root}/testdata/schema/wire.descriptor.pb}"
mkdir -p "$(dirname "${output}")"

"${protoc_bin}" \
  -I "${root}/contracts" \
  -I "${root}" \
  --include_imports \
  --descriptor_set_out="${output}" \
  "${root}/testdata/schema/wire.proto"

echo "generated ${output}"
