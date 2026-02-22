# llmuserbenchmark.com

Website + API + CLI for benchmarking local LLMs and comparing results on a public leaderboard.

## Project layout

- `website/`: static landing page + leaderboard frontend + install script.
- `api/`: Go API server backed by SQLite.
- `cli/`: Go CLI benchmark tool (`llm-bench`).

## Local run (API + website)

```bash
docker compose up --build
```

Then open `http://localhost:8082`.

## Run API directly

```bash
SEED_ON_START=true go run ./api/main.go
curl http://localhost:3001/api/stats
```

## Build CLI

```bash
go build -o llm-bench ./cli/main.go
./llm-bench --duration 1m --endpoint http://localhost:11434 --model llama3.2
```

## Release binaries

Push a tag like `v0.1.0`. The GitHub Actions workflow builds:

- `llm-bench-darwin-arm64`
- `llm-bench-darwin-amd64`

and uploads them to the release.
