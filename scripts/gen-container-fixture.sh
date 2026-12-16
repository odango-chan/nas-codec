#!/usr/bin/env bash
# Regenerate the committed synthetic container fixture descriptor set.
#
# The descriptor is committed so `go test ./...` and CI do not need protoc.
# Run this script only when testdata/schema/container.proto changes.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
protoc_bin="${PROTOC:-protoc}"

"${protoc_bin}" \
  -I "${root}/contracts" \
  -I "${root}" \
  --include_imports \
  --descriptor_set_out="${root}/testdata/schema/container.descriptor.pb" \
  "${root}/testdata/schema/container.proto"

echo "generated ${root}/testdata/schema/container.descriptor.pb"
