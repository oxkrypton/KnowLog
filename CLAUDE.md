# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

KnowLog is a small Go CLI tool. The current codebase contains the command entry point and basic CLI routing only.

## Build & Run

```bash
go run ./cmd/knowlog                        # interactive REPL (no args)
go run ./cmd/knowlog hello                  # one-shot command
go run ./cmd/knowlog -version               # prints "knowlog 0.1.0"
go build ./cmd/knowlog                      # outputs binary at ./knowlog
go test ./...                               # run all tests
```

## Architecture

### Entry point (`cmd/knowlog/main.go`)

Two modes:
- **No args**: drops into an interactive REPL (`knowlog> ` prompt). Reads lines from stdin, splits by whitespace, passes to `cli.Run()`. Exits on `exit`/`quit` or EOF.
- **With args**: calls `cli.Run(os.Args[1:], ...)` directly, one-shot execution.

### CLI routing (`internal/cli/cli.go`)

`cli.Run()` uses `flag.NewFlagSet` to parse `-version`/`-help`, then dispatches by subcommand:
- `hello` — prints a test message
- Unknown commands print to stderr and return exit code 1

## Coding Conventions

- Standard Go formatting (`gofmt` before commit)
- Package names: short, lowercase (`cli`)
- Export only when needed outside the package
- Commit messages: short imperative style
