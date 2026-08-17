# QA Record: Env Apply Output

## Source

Task: `tasks/done/0008-add-env-apply-output.md`
Implementation: `implementation/0005-env-apply-output.md`
Review: `reviews/0005-env-apply-output-review.md`
Pull Request:

## Tested Scope

- Automated parser, CLI, server, store, and TUI tests.
- CLI/server builds.
- Real local server with `apply`.
- Shell `eval` usage.
- Invalid source-file parsing without secret-value leakage.

## Commands Run

```sh
env GOCACHE=/tmp/ai-sourcehelper-go-cache go test ./...
env GOCACHE=/tmp/ai-sourcehelper-go-cache go build -buildvcs=false ./cmd/source-helper
env GOCACHE=/tmp/ai-sourcehelper-go-cache go build -buildvcs=false ./cmd/source-helper-server
env GOCACHE=/tmp/ai-sourcehelper-go-cache go run -buildvcs=false ./cmd/source-helper-server -listen 127.0.0.1:50057 -storage /tmp/ai-sourcehelper-qa-apply-sources.json
env GOCACHE=/tmp/ai-sourcehelper-go-cache go run -buildvcs=false ./cmd/source-helper --server 127.0.0.1:50057 add --id qa --name QA --path /tmp/ai-sourcehelper-apply.env
env GOCACHE=/tmp/ai-sourcehelper-go-cache go run -buildvcs=false ./cmd/source-helper --server 127.0.0.1:50057 apply qa
eval "$(env GOCACHE=/tmp/ai-sourcehelper-go-cache go run -buildvcs=false ./cmd/source-helper --server 127.0.0.1:50057 apply qa)"
env GOCACHE=/tmp/ai-sourcehelper-go-cache go run -buildvcs=false ./cmd/source-helper --server 127.0.0.1:50057 apply bad
```

## Results

- Automated tests passed.
- Both commands built successfully.
- `apply qa` emitted:

```sh
export APP_ENV='qa'
export MESSAGE='hello world'
export QUOTE='it'\''s-ok'
```

- `eval "$(source-helper apply qa)"` set `APP_ENV`, `MESSAGE`, and `QUOTE` correctly in the shell command.
- Invalid input returned `parse source file: line 1: unquoted value contains whitespace` and did not print the secret value.

## Issues

- Loopback server/client QA required elevated execution in this sandbox because normal socket operations were blocked.
- Plain `go build` still requires `-buildvcs=false` here because `.git/` is constrained in this workspace.
- PR creation and `ready-to-merge` labeling are blocked until GitHub CLI authentication is restored.

## Decision

Pass locally.

## PR Merge Readiness

Review approved: yes
QA passed: yes
Apply `ready-to-merge`: no

