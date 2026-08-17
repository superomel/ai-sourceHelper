# Implementation Record: Env Apply Output

## Task

`tasks/done/0008-add-env-apply-output.md`

## Branch

`task-0008-add-env-apply-output`

## Pull Request

URL:

PR creation is blocked because GitHub CLI authentication is invalid in this workspace.

## Summary

Implemented strict env-file parsing and POSIX export rendering for `source-helper apply`. The CLI now fetches a source entry from the gRPC server, reads the configured file path, parses supported assignments without executing the file, and emits shell-compatible `export` statements.

## Files Changed

- `internal/envfile/envfile.go`
- `internal/envfile/envfile_test.go`
- `internal/cli/cli.go`
- `internal/cli/cli_test.go`
- `tasks/done/0008-add-env-apply-output.md`

## Verification

Passed:

```sh
env GOCACHE=/tmp/ai-sourcehelper-go-cache go test ./...
env GOCACHE=/tmp/ai-sourcehelper-go-cache go build -buildvcs=false ./cmd/source-helper
env GOCACHE=/tmp/ai-sourcehelper-go-cache go build -buildvcs=false ./cmd/source-helper-server
```

Manual QA passed with a real local server and `eval "$(source-helper apply qa)"` behavior.

