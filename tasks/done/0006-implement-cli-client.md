# Task: Implement CLI Client

## Source

Idea: `ideas/0001-example-idea.md`
Analysis: `analysis/0001-source-helper-service-requirements.md`

## Goal

Implement a CLI client that connects to the gRPC server and manages source-file entries.

## Scope

In: Client config loading, server connection, list/add/remove commands, clear error output.

Out: TUI selection, shell env application.

## Implementation Notes

This task should move to `tasks/ready/` after the gRPC API and server runtime are available.

## Acceptance Criteria

- [x] CLI can connect to a configured server.
- [x] CLI can list source entries.
- [x] CLI can add source entries.
- [x] CLI can remove source entries.
- [x] Tests cover command behavior with a test server or mocked client.

## Verification

Run:

```sh
go test ./...
```

## Status

done
