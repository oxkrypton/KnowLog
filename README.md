# KnowLog

Basic Go command line tool scaffold.

## Run

```bash
go run ./cmd/knowlog
go run ./cmd/knowlog hello
go run ./cmd/knowlog -version
go run ./cmd/knowlog wrapper
```

## Agent wrapper

```bash
go run ./cmd/knowlog wrapper
go run ./cmd/knowlog wrapper -- -h
```

Set the real Agent binary path in `.env`:

```bash
AGENT_BIN_PATH=/path/to/agent
```

Wrapper sessions are saved under `.knowlog/sessions/`.
