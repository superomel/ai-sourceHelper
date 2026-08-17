# Risk Review: Source Helper Service

## Source

Idea: `ideas/0001-example-idea.md`
Analysis: `analysis/0001-source-helper-service-requirements.md`

## Main Risks

- Risk: Applying environment variables to the current shell is not possible by directly mutating the parent process.
- Likelihood: High.
- Impact: High.
- Mitigation: Implement a CLI command that prints shell-evaluable export statements and document usage such as `eval "$(source-helper apply)"`.

- Risk: Parsing shell source files unsafely can execute unintended commands.
- Likelihood: Medium.
- Impact: High.
- Mitigation: Start with strict env-file parsing instead of executing arbitrary source scripts.

- Risk: TUI behavior can become hard to test.
- Likelihood: Medium.
- Impact: Medium.
- Mitigation: Keep selection logic separate from terminal rendering and test it independently.

- Risk: gRPC/server setup can become too large for early tasks.
- Likelihood: Medium.
- Impact: Medium.
- Mitigation: Build in thin vertical slices: module skeleton, proto/API, storage, server, client, TUI, docs.

## Security / Privacy

Source files may contain secrets in environment variables. Logs must not print variable values by default. Documentation should warn users about secret-bearing source files.

## Reliability

The server should fail clearly when config or storage paths are invalid. The client should show useful errors when the server is unreachable.

## Compatibility

Initial shell output should target POSIX-compatible shells. Additional shell formats can be added later as separate tasks.

## Recommendation

Proceed with a minimal, file-backed v1 that avoids arbitrary script execution and uses shell-evaluable CLI output for session changes.

