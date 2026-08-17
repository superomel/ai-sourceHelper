# Task: Define Source Config Model

## Source

Idea: `ideas/0001-example-idea.md`
Analysis: `analysis/0001-source-helper-service-requirements.md`

## Goal

Define the core data model for source-file entries and local configuration.

## Scope

In: Source entry type, server config type, client config type, validation for file paths and required fields.

Out: Persistent storage implementation, gRPC handlers, TUI screens.

## Implementation Notes

Represent a source entry with an ID or name and a filesystem path. Define minimal server config with listen address and storage path. Define minimal client config with server address.

## Acceptance Criteria

- [ ] Source entries can be validated.
- [ ] Server config can be validated.
- [ ] Client config can be validated.
- [ ] Tests cover valid and invalid model/config cases.

## Verification

Run:

```sh
go test ./...
```

## Status

done
