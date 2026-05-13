# go-url-shortener

A tiny Go HTTP URL-shortener used as a fixture for testing PR review bots and
GitHub App installation flows.

## Run

```bash
go run .
# Listening on :8080
```

## Endpoints

| Method | Path       | Body                            | Response             |
|--------|------------|---------------------------------|----------------------|
| POST   | `/shorten` | `{ "url": "https://...", "ttl_seconds": 0 }` | `{ "code": "xxxxxxx" }` |
| GET    | `/r/:code` | —                               | `302` to stored URL  |
| GET    | `/stats`   | —                               | `{ "hits": n, "misses": n, "live": n }` |
| GET    | `/health`  | —                               | `ok`                 |

`ttl_seconds` is optional; `0` (or omitted) means no expiry.

## Test

```bash
go test ./...
```

## Layout

- `main.go` — HTTP handlers and bootstrap.
- `internal/shortener/` — code generation + sentinel errors.
- `internal/store/` — pluggable `Store` interface with an in-memory impl.
