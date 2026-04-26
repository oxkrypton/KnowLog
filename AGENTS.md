# Repository Guidelines

## Project Structure & Module Organization

KnowLog is a small Go command line tool. The executable entry point lives in `cmd/knowlog/main.go`. Command parsing and top-level CLI behavior live in `internal/cli/`. The agent wrapper implementation is in `internal/wrapper/`, including environment loading, session creation, and PTY process handling. Runtime session output is written to `.knowlog/sessions/` and should stay out of version control. Local configuration belongs in `.env`; use `.env.example` as the template.

## Build, Test, and Development Commands

- `go run ./cmd/knowlog` starts the interactive prompt.
- `go run ./cmd/knowlog hello` runs the sample command.
- `go run ./cmd/knowlog -version` prints the current CLI version.
- `go run ./cmd/knowlog wrapper -- -h` starts the configured agent binary and forwards arguments after `--`.
- `go test ./...` runs all Go tests.
- `go build ./cmd/knowlog` builds the CLI binary in the repository root.

Before running the wrapper command, set `AGENT_BIN_PATH=/path/to/agent` in `.env`.

## Coding Style & Naming Conventions

Use standard Go formatting. Run `gofmt` on changed `.go` files before committing. Keep package names short and lowercase, such as `cli` and `wrapper`. Export names only when they are needed outside the package. Prefer clear command and function names that describe user-visible behavior, for example `Run`, `createSession`, and `runWrappedProcess`.

## Testing Guidelines

There are no test files yet. Add tests beside the code they cover using Go’s normal `*_test.go` naming. Prefer table-driven tests for command parsing and wrapper argument handling. For CLI tests, call package functions directly and capture stdout/stderr with buffers rather than shelling out. Always run `go test ./...` before opening a pull request.

## Commit & Pull Request Guidelines

Recent commits use short imperative messages, such as `Add codex wrapper command` and `Add PTY agent wrapper with env-based binary path`. Follow that style: start with a verb, keep the subject concise, and describe one logical change.

Pull requests should explain what changed, how it was verified, and any user-facing command behavior affected. Include terminal output or screenshots only when they clarify the change. Do not include `.env`, built binaries, or `.knowlog/` session logs.
