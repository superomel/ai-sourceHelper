# Task: Implement Server Runtime

## Source

Idea: `ideas/0001-example-idea.md`
Analysis: `analysis/0001-source-helper-service-requirements.md`

## Goal

Implement the gRPC server process backed by the local source-entry store.

## Scope

In: Config loading, listener setup, gRPC service implementation, graceful shutdown, basic logging.

Out: systemd unit, Docker image, TUI client.

## Implementation Notes

This task should move to `tasks/ready/` after the model, store, and protobuf API tasks are complete.

## Acceptance Criteria

- [x] Server starts on configured address.
- [x] Server exposes source-entry RPCs.
- [x] Server returns useful errors for invalid config and storage failures.
- [x] Tests cover service behavior against the store.

## Verification

Run:

```sh
go test ./...
```

## Status

done
