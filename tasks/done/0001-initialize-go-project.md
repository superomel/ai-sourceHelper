# Task: Initialize Go Project

## Source

Idea: `ideas/0001-example-idea.md`
Analysis: `analysis/0001-source-helper-service-requirements.md`

## Goal

Create the initial Go module and command layout for the source-helper server and CLI.

## Scope

In: Go module setup, server command placeholder, CLI command placeholder, package directories, basic build/test wiring.

Out: gRPC implementation, TUI implementation, storage behavior, systemd files, Docker image.

## Implementation Notes

Create a single Go module. Add separate command entrypoints for the server and client, using names like `cmd/source-helper-server` and `cmd/source-helper`. Keep early commands minimal but buildable.

## Acceptance Criteria

- [ ] `go test ./...` runs successfully.
- [ ] The server command builds.
- [ ] The CLI command builds.
- [ ] The command layout clearly separates server and client entrypoints.

## Verification

Run:

```sh
go test ./...
go build ./cmd/source-helper-server
go build ./cmd/source-helper
```

## Status

done
