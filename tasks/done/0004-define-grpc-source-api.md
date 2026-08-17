# Task: Define gRPC Source API

## Source

Idea: `ideas/0001-example-idea.md`
Analysis: `analysis/0001-source-helper-service-requirements.md`

## Goal

Define the gRPC API used by the CLI to manage and select source-file entries.

## Scope

In: Protobuf service definition, generated Go code setup, list/get/add/remove RPCs.

Out: Full server implementation, TUI implementation, shell env application.

## Implementation Notes

Create a service definition for source entries. Keep RPCs aligned with the file-backed store operations.

## Acceptance Criteria

- [ ] Protobuf definitions exist for source entries and basic source management RPCs.
- [ ] Go code generation is documented or scripted.
- [ ] Generated code is available to server and client packages.
- [ ] Tests or compile checks confirm generated interfaces build.

## Verification

Run the documented generation command, then:

```sh
go test ./...
```

## Status

done
