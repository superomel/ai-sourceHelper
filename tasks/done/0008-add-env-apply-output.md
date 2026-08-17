# Task: Add Env Apply Output

## Source

Idea: `ideas/0001-example-idea.md`
Analysis: `analysis/0001-source-helper-service-requirements.md`

## Goal

Allow the CLI to emit shell-compatible commands for applying environment variables from the selected source file to the current shell session.

## Scope

In: Strict env-file parser, POSIX shell export output, documentation for `eval "$(source-helper apply ...)"`.

Out: Executing arbitrary shell scripts, direct parent-shell mutation, non-POSIX shell formats.

## Implementation Notes

Parse environment assignments without executing the source file. Do not log secret values by default.

## Acceptance Criteria

- [x] CLI can parse supported env assignments from a selected source file.
- [x] CLI emits POSIX-compatible export statements.
- [x] Invalid lines produce clear errors.
- [x] Tests cover parsing, quoting, invalid input, and secret-safe logging behavior.

## Verification

Run:

```sh
go test ./...
```

Manual check:

```sh
eval "$(source-helper apply <entry>)"
```

## Status

done

## Branch

task-0008-add-env-apply-output

## Pull Request

URL:
Ready to merge: no
