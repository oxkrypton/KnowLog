# KnowLog

Basic Go command line tool scaffold.

## Run

```bash
go run ./cmd/knowlog
go run ./cmd/knowlog hello
go run ./cmd/knowlog -version
go run ./cmd/knowlog wrapper
```

## Codex wrapper

```bash
go run ./cmd/knowlog wrapper
go run ./cmd/knowlog wrapper -- -h
```

Set the real Codex binary path in `.env`:

```bash
KNOWLOG_CODEX_BIN=/path/to/real/codex
```

Wrapper sessions are saved under `.knowlog/sessions/`.
