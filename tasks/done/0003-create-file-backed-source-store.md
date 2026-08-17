# Task: Create File-Backed Source Store

## Source

Idea: `ideas/0001-example-idea.md`
Analysis: `analysis/0001-source-helper-service-requirements.md`

## Goal

Implement local file-backed persistence for source-file entries.

## Scope

In: Add, list, get, remove, and persist source entries.

Out: gRPC API, TUI editing, shell env parsing.

## Implementation Notes

Use a simple structured file format such as JSON for v1. Keep the storage package independent from the server transport so it can be tested without gRPC.

## Acceptance Criteria

- [ ] Entries can be added and listed.
- [ ] Entries can be retrieved by ID or name.
- [ ] Entries can be removed.
- [ ] Data persists across store reloads.
- [ ] Tests cover persistence and missing-file behavior.

## Verification

Run:

```sh
go test ./...
```

## Status

done
