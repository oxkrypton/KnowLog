# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

KnowLog is a Go CLI tool that wraps interactive terminal agents (e.g., codex, claude) inside a PTY, logging all terminal output to timestamped session directories. Dependencies: `github.com/creack/pty` (PTY management) and `golang.org/x/term` (raw mode).

## Build & Run

```bash
go run ./cmd/knowlog                        # interactive REPL (no args)
go run ./cmd/knowlog hello                  # one-shot command
go run ./cmd/knowlog -version               # prints "knowlog 0.1.0"
go run ./cmd/knowlog wrapper -- -h          # forwards args after -- to the agent binary
go build ./cmd/knowlog                      # outputs binary at ./knowlog
go test ./...                               # run all tests
```

The wrapper reads `AGENT_BIN_PATH` from `.env` (gitignored, template at `.env.example`). Add `AGENT_BIN_PATH=/path/to/agent` to `.env` before using `wrapper`.

## Architecture

### Entry point (`cmd/knowlog/main.go`)
Two modes:
- **No args**: drops into an interactive REPL (`knowlog> ` prompt). Reads lines from stdin, splits by whitespace, passes to `cli.Run()`. Exits on `exit`/`quit` or EOF.
- **With args**: calls `cli.Run(os.Args[1:], ...)` directly, one-shot execution.

### CLI routing (`internal/cli/cli.go`)
`cli.Run()` uses `flag.NewFlagSet` to parse `-version`/`-help`, then dispatches by subcommand:
- `hello` — prints a test message
- `wrapper` — delegates to `wrapper.Run(flags.Args()[1:], ...)`
- Unknown commands print to stderr, return exit code 1

### Wrapper flow (`internal/wrapper/`)

**`wrapper.go`** — orchestrator:
1. Reads `AGENT_BIN_PATH` from `.env` via `readAgentBinaryFromEnvFile()`
2. Creates a timestamped session dir under `.knowlog/sessions/` (format `20060102-150405`)
3. Normalizes args: strips leading `--` if present, passes remaining args to the agent binary
4. Writes metadata (binary path, args, start time) to `session.txt`
5. Calls `runWrappedProcess()` to spawn the agent inside a PTY
6. Writes exit metadata (finish time, duration, exit code) to `session.txt`

**`pty_runner.go`** — PTY process management:
- `runWrappedProcess()` spawns the agent binary via `exec.Command`, then:
  - Calls `enterRawMode()` to put stdin into raw mode (disables line buffering, echo)
  - Starts the process in a PTY via `pty.Start(cmd)` — agents that check `isatty()` see a real terminal
  - Syncs initial window size via `pty.InheritSize()`, then watches for `SIGWINCH` via `watchWindowSize()`
  - Two goroutines: stdin → PTY (user input forwarding), and PTY → stdout + terminalLog (tee output)
  - On `cmd.Wait()`, extracts exit code from `exec.ExitError`; tolerates `os.ErrClosed`/`syscall.EIO` from PTY close
- `buildAgentEnv()` ensures `TERM` is never empty or `dumb` — falls back to `xterm-256color` so agents render with full colors/interactivity
- `enterRawMode()` uses `term.MakeRaw()`; returns a restore function for deferred cleanup

**`session.go`** — Session struct:
- `Dir` — path like `.knowlog/sessions/20260101-120000`
- `TerminalLog` — `*os.File` for raw terminal output (`terminal.log`)
- `Meta` — `*os.File` for structured metadata (`session.txt`): binary, args, start/finish timestamps, duration, exit code, errors

**`env.go`** — Parses `.env` as `KEY=VALUE` lines, skipping comments. Returns the value for `AGENT_BIN_KEY`.

### Session directory layout
```
.knowlog/sessions/
└── 20260101-120000/
    ├── terminal.log    # full raw terminal output
    └── session.txt     # metadata (binary, args, timestamps, exit code)
```

## Coding Conventions

- Standard Go formatting (`gofmt` before commit)
- Package names: short, lowercase (`cli`, `wrapper`)
- Export only when needed outside the package
- Commit messages: short imperative style (e.g., "Add PTY agent wrapper with env-based binary path")
