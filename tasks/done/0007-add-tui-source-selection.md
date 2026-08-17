# Task: Add TUI Source Selection

## Source

Idea: `ideas/0001-example-idea.md`
Analysis: `analysis/0001-source-helper-service-requirements.md`

## Goal

Add a terminal UI that lets the user select a configured source file.

## Scope

In: TUI list screen, keyboard selection, selected entry output to CLI flow.

Out: Editing entries in the TUI, multi-select, shell-specific advanced behavior.

## Implementation Notes

Keep selection state and filtering logic testable outside the terminal renderer.

## Acceptance Criteria

- [x] CLI opens a TUI listing configured source entries.
- [x] User can select one source entry.
- [x] User can cancel without changing selection.
- [x] Tests cover non-rendering selection logic.

## Verification

Run:

```sh
go test ./...
```

Manual check:

```sh
source-helper select
```

## Status

done
