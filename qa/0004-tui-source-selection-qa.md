# QA Record: TUI Source Selection

## Source

Task: `tasks/done/0007-add-tui-source-selection.md`
Implementation: `implementation/0004-tui-source-selection.md`
Review: `reviews/0004-tui-source-selection-review.md`

## Tested Scope

- Automated test suite after TUI changes.
- CLI/server builds.
- Real local server with CLI `select`.
- Scripted keyboard selection and cancellation.

## Commands Run

```sh
env GOCACHE=/tmp/ai-sourcehelper-go-cache go test ./...
env GOCACHE=/tmp/ai-sourcehelper-go-cache go build -buildvcs=false ./cmd/source-helper
env GOCACHE=/tmp/ai-sourcehelper-go-cache go build -buildvcs=false ./cmd/source-helper-server
env GOCACHE=/tmp/ai-sourcehelper-go-cache go run -buildvcs=false ./cmd/source-helper-server -listen 127.0.0.1:50056 -storage /tmp/ai-sourcehelper-qa-tui-sources.json
env GOCACHE=/tmp/ai-sourcehelper-go-cache go run -buildvcs=false ./cmd/source-helper --server 127.0.0.1:50056 add --id alpha --name Alpha --path /tmp/alpha.env
env GOCACHE=/tmp/ai-sourcehelper-go-cache go run -buildvcs=false ./cmd/source-helper --server 127.0.0.1:50056 add --id beta --name Beta --path /tmp/beta.env
env GOCACHE=/tmp/ai-sourcehelper-go-cache go run -buildvcs=false ./cmd/source-helper --server 127.0.0.1:50056 select
```

## Results

- Automated tests passed.
- Both commands built successfully.
- `select` rendered Alpha and Beta entries.
- Input `j` followed by Enter selected `Beta (beta): /tmp/beta.env`.
- Input `q` canceled selection and printed `Selection canceled.`

## Issues

- Loopback server/client QA required elevated execution in this sandbox because normal socket operations were blocked.
- Plain `go build` still requires `-buildvcs=false` here because `.git/` exists but is empty/read-only.

## Decision

Pass.

