# AGENTS.md

This file provides repository guidance for AI coding agents working in this codebase.

## Overview

`vbasedata` v2 (module `github.com/aveyuan/vbasedata/v2`) is a Go library of reusable infrastructure component wrappers organized into independent subpackages so callers only compile and link the dependencies they actually use. There is no `main` package.

## Commands

```bash
go build ./...        # build all subpackages
go vet ./...          # static checks
go test ./...         # run all unit tests
go test -race ./...   # run tests with race detector
go test ./gormx -run TestNew_SQLite -v
```

### Tests requiring external services

Integration tests are gated on `VB_RUN_INTEGRATION=1` (via `internal/testenv`) and `t.Skip()` by default, so `go test ./...` passes with no external infra:

- **MySQL / Postgres auto-create** (`gormx/gorm_auto_create_test.go`): set `VB_RUN_INTEGRATION=1` and `VB_TEST_MYSQL_*` / `VB_TEST_PG_*` (or configure `.env` at repo root).
- **Redis & Redis cache** (`redisx/redis_test.go`, `cache/redis/redis_test.go`): set `VB_RUN_INTEGRATION=1` and `VB_TEST_REDIS_*`.
- **Email** (`email/email_test.go`): set `VB_RUN_INTEGRATION=1` and `VB_TEST_SMTP_*` for real SMTP delivery; validation tests run locally.
- **SQLite** (`gormx`), **captcha** (`captcha`), **LRU** (`cache/lru`), **pond** (`pond`), and **idgen** (`idgen`) run with no external dependencies.

## Architecture & conventions

Each subpackage exposes a `New` constructor and a `Config` struct, and **does not mutate caller-provided `*Config` structs**.

1. **Connection-style constructors return `(client, cleanup func(), error)`.** `gormx.New` and `redisx.New` ping on startup (with 5s timeout) and return a `func()` that closes the pool and logs.
2. **Lightweight components** (`cache/lru.New`, `cache/redis.New`, `captcha.New`, `email.New`, `pond.New`, `idgen.New`) return the component directly (`pond.Pool` exposes `Stop()`).
3. Logging uses stdlib `log/slog`; constructors tolerate `nil` loggers and fall back to `slog.Default()`.

### Subpackage map

- `config/` — plain config structs (`App`, `Http`, `Grpc`) with zero external dependencies.
- `gormx/` — GORM wrapper for `mysql` / `pg` (`postgres`) / `sqlite`, with auto database creation, libpq-escaped PG DSN, Ping timeout, `Maxidletime`, `TablePrefix`, and SQLite WAL / `:memory:` single-conn protection.
- `redisx/` — `go-redis/v9` UniversalClient wrapper supporting single-node, cluster, sentinel, ACL `Username`, `DialTimeout`, and `TLS`.
- `cache/` — `Cache` interface only, with zero external dependencies.
- `cache/lru/` — in-process expiring LRU cache (`lru.New`, `golang-lru/v2/expirable`) implementing `cache.Cache`, with no Redis dependency.
- `cache/redis/` — Redis cache (`redis.New`, `go-redis/v9`, Lua-based atomic `GetDel` + `Incr`, optional prefix/timeout/logger) implementing `cache.Cache`, with no LRU dependency.
- `captcha/` — math captcha over `base64Captcha` (`Generate` never returns the answer).
- `email/` — SMTP wrapper over `wneessen/go-mail` with `SendMsgContext`, timeout, `From` (legacy `Form` fallback), and `ToList`/`Cc`/`Bcc`.
- `pond/` — worker pool wrapper over `github.com/alitto/pond/v2` with panic recovery logging, `SubmitErr`, and bounded `Stop`.
- `idgen/` — snowflake ID generator over `yitter/idgenerator-go` with auto bit expansion and `NewWithConfig`.
- `internal/testenv/` — shared integration-test gating and `.env` loader.

## Notes for editing

- Comments and log messages are in Chinese — match the surrounding style.
- Keep subpackages decoupled: avoid introducing unnecessary cross-package dependencies.
