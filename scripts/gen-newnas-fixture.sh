#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SCHEMA_DIR="$ROOT/examples/newnas/schema"
PROTOC_BIN="protoc"
OUTPUT="$SCHEMA_DIR/newnas.descriptor.pb"
if [[ $# -gt 0 ]]; then
  OUTPUT="$1"
fi

if ! command -v "$PROTOC_BIN" >/dev/null 2>&1; then
  echo "protoc not found; install libprotoc 37.0 and add it to PATH" >&2
  exit 1
fi

VERSION="$("$PROTOC_BIN" --version)"
if [[ "$VERSION" != "libprotoc 37.0" ]]; then
  echo "protoc version mismatch: got '$VERSION', require 'libprotoc 37.0'" >&2
  exit 1
fi

INCLUDE_DIR="$(printenv PROTOC_INCLUDE 2>/dev/null || true)"
if [[ -z "$INCLUDE_DIR" ]]; then
  PROTOC_PATH="$(command -v "$PROTOC_BIN")"
  PROTOC_ROOT="$(cd "$(dirname "$PROTOC_PATH")/.." && pwd)"
  INCLUDE_DIR="$PROTOC_ROOT/include"
fi

if [[ ! -f "$INCLUDE_DIR/google/protobuf/descriptor.proto" ]]; then
  echo "google/protobuf/descriptor.proto not found under $INCLUDE_DIR" >&2
  exit 1
fi

mkdir -p "$(dirname "$OUTPUT")"
"$PROTOC_BIN" \
  --proto_path="$SCHEMA_DIR" \
  --proto_path="$ROOT/contracts" \
  --proto_path="$INCLUDE_DIR" \
  --include_imports \
  --descriptor_set_out="$OUTPUT" \
  nas_newnas_common.proto \
  nas_newnas_rules.proto \
  nas_newnas.proto

echo "Generated NewNAS descriptor: $OUTPUT"
