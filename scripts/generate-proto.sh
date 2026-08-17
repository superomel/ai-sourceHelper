#!/usr/bin/env sh
set -eu

protoc \
  --go_out=. \
  --go_opt=module=github.com/superomel/ai-sourcehelper \
  --go-grpc_out=. \
  --go-grpc_opt=module=github.com/superomel/ai-sourcehelper \
  proto/sourcehelper/v1/source.proto
