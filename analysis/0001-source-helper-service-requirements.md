# Requirements Analysis: Source Helper Service

## Source Idea

`ideas/0001-example-idea.md`

## Goal

Build a Go-based source helper with a long-running gRPC server and a CLI client that opens a terminal UI for selecting source-file configurations, then helps apply environment variables from the selected source file to the current shell session.

## Users / Audience

Developers or shell users who maintain many source files or scripts and want one tool to organize, select, and apply them consistently.

## Requirements

- Provide a Go server process that can run locally and expose a gRPC API on a configured port.
- Provide a Go CLI client that connects to the server.
- Provide a TUI in the CLI for browsing and selecting configured source files.
- Store source-file entries as filesystem paths.
- Allow selecting one source file for the current shell session.
- Allow applying environment variables from a selected source file to the current shell session.
- Include tests for implementation tasks.
- Include systemd service documentation.
- Include Docker documentation for running the server in a container while listening on a port.
- Include user-facing How-To documentation.

## Non-Goals

- Do not build remote multi-user synchronization in v1.
- Do not implement a graphical desktop UI in v1.
- Do not support arbitrary script execution beyond environment-variable application in v1.
- Do not implement shell-specific integrations for every shell before the core CLI/server flow exists.

## Assumptions

- The project will be a single Go module with separate server and CLI commands.
- The server owns persisted source-file entries.
- The client requests data and selections through gRPC.
- For v1, a source file is treated as a text file containing shell-style environment assignments.
- Because a child process cannot directly mutate its parent shell, the CLI will provide shell-evaluable output for applying environment variables to the current session.
- Initial shell support will target POSIX-compatible shells unless a later idea expands this.
- Configuration storage can start as a local file-based store and evolve later.

## Open Questions

- What exact server config fields are required beyond listen address and storage path?
- What exact client config fields are required beyond server address?
- Which shells must be supported first?
- Should source files be parsed strictly as `KEY=value` env files or more permissively as shell snippets?
- Should the TUI support editing entries, or only selecting existing entries in v1?

## Acceptance Criteria

- [ ] The repository has a Go server command with a gRPC API for managing source-file entries.
- [ ] The repository has a Go CLI command that connects to the server.
- [ ] The CLI can open a TUI and select a configured source file.
- [ ] Source-file entries can be stored and retrieved by filesystem path.
- [ ] The CLI can emit shell-compatible output for applying selected environment variables to the current shell session.
- [ ] Server configuration and client configuration behavior are documented.
- [ ] Tests cover core source-entry storage, env parsing, and gRPC/client behavior.
- [ ] Documentation explains local, systemd, and Docker usage.

