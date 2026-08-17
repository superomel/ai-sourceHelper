# Implementation Record: Server Runtime

## Task

`tasks/done/0005-implement-server-runtime.md`

## Summary

Implemented the gRPC server runtime for source-helper. The server command now loads listen/storage config from flags, validates config, creates a file-backed source store, starts a gRPC server, and handles interrupt/SIGTERM shutdown.

## Files Changed

- `cmd/source-helper-server/main.go`
- `internal/server/service.go`
- `internal/server/runtime.go`
- `internal/server/service_test.go`
- `tasks/done/0005-implement-server-runtime.md`

## Verification

Passed:

```sh
env GOCACHE=/tmp/ai-sourcehelper-go-cache go test ./...
env GOCACHE=/tmp/ai-sourcehelper-go-cache go build -buildvcs=false ./cmd/source-helper-server
env GOCACHE=/tmp/ai-sourcehelper-go-cache go build -buildvcs=false ./cmd/source-helper
```

Plain `go build` still requires `-buildvcs=false` in this workspace because `.git/` exists but is empty/read-only.

