# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

A URL shortener backend in Go using Fiber v3, PostgreSQL (via pgx/pgxpool), and Redis. A secondary Python toolchain (`agent.py`, `index_codebase.py`) is an experimental LangGraph + RAG agent that indexes this Go codebase into Chroma and generates code changes — it is a dev tool, not part of the deployed service.

## Commands

```bash
# Start Postgres + Redis
docker-compose up -d

# Run the server (entrypoint is cmd/main.go, NOT cmd/server/main.go as the README states)
go run cmd/main.go

# Build
go build -o bin/server cmd/main.go

# Standard Go tooling
go vet ./...
gofmt -l .
go test ./...        # no tests exist yet; the repo has none as of this writing
```

Config is read from environment variables (see `.env.example`); a `.env` file is present but **not auto-loaded** — export vars yourself or run via a tool that loads `.env`. Defaults in `internal/config/config.go` match `docker-compose.yml`, so `go run cmd/main.go` works against the Docker services with no env set.

### Python agent tooling (optional)
```bash
# venv-langgraph holds the LangGraph deps; venv is a separate/older env
python index_codebase.py   # (re)build ./chroma_db from all **/*.go files
python agent.py            # run the RAG agent (needs ANTHROPIC_API_KEY)
```

## Architecture

Strict three-layer flow, one package per layer:

```
Handler (Fiber)  →  Service (business logic)  →  Storage (Postgres + Redis)
internal/handler    internal/service             internal/storage
```

Dependencies are constructed and wired in `cmd/main.go` (manual DI — no framework). `Config` is passed by value into the storage constructors.

- **Storage** (`internal/storage`): `PostgresRepo` (pgxpool) is the source of truth; `RedisRepo` is the cache. `NewPostgresRepo` also runs `CREATE TABLE IF NOT EXISTS urls (...)` on startup — **there are no migration files; the schema lives inline in `postgresstorage.go`.** Change that DDL to change the schema.
- **Service** (`internal/service/urlservice.go`): owns the caching + retry logic.
  - *Shorten*: generates a random Base62 code, checks Postgres for collision, retries up to 5× on collision (relies on `pgx.ErrNoRows` to detect "free"), writes to Postgres, then warms Redis with a 24h TTL.
  - *Redirect (GetOriginalURL)*: **Redis-first**. On hit, click increments fire in a background goroutine; on miss, reads Postgres, re-warms Redis, increments in background.
- **Handler** (`internal/handler/urlhandler.go`): binds/validates JSON with `go-playground/validator`, builds the short URL host from `c.Hostname()` + the port stashed in `c.Locals("port")` by middleware in `main.go`.

### Things that will bite you

- **Module path is misspelled: `gitgub.com/rikiisworking/url-shortener`** (note "gitgub"). All internal imports use this exact string — match it; do not "fix" it in isolation.
- **Click-count storage is split and inconsistent.** Redis increments key `shortCode:clicks` (`RedisRepo.IncrementClick`) while the cached URL lives under key `shortCode`. Postgres increments the `click_count` column. Nothing reconciles the two, and no endpoint reads clicks back yet.
- **`model.URL` carries `gorm:"..."` struct tags but GORM is not used** — persistence is hand-written pgx SQL. The tags are vestigial; ignore them when reasoning about DB behavior.
- Redirect uses Fiber's default `c.Redirect().To()` (302), despite the README saying 301.
- Routing order in `main.go`: `GET /:shortCode` is a catch-all registered last, so any new top-level GET route must be added before it.

## Architecture Rules
- Strictly follow **Handler → Service → Storage** separation.
- Use **Fiber** for HTTP and middleware.
- Use **pgx** directly for PostgreSQL (no ORM).
- Use **Redis** for caching (cache-first) and rate limiting.
- Short codes use Base62 with collision retry in `internal/util`.

## Rate Limiting Requirements
- Implement using Redis (fixed window or sliding window).
- Keep logic in Service layer when possible.
- Use Fiber middleware for the HTTP layer.
- Make limit configurable via environment variable.

## Coding Standards
- Keep functions small and focused.
- Prefer explicit error handling.
- Add tests for new middleware and service logic.
- Always check related files before making changes.
