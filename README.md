# AEO Response Normalization API

Stateless internal microservice for normalizing raw answer-engine text and citations into one common plain-text shape.

This service is intentionally different from the LLM-backed AEO services: it makes no LLM calls, no outbound network calls, and has no `provider`, `model`, `api_key`, or `debug` request/response fields. Normalization is a deterministic, in-process parsing task.

## Architecture

- `cmd/server`: application wiring, HTTP server, dependency injection.
- `internal/api`: Chi routes, handlers, request validation, JSON serialization, Swagger annotations, request ID and panic recovery middleware.
- `internal/service`: use-case layer that calls the `domain.Normalizer` interface.
- `internal/normalization`: factory for the local normalizer implementation.
- `internal/normalization/local`: deterministic Markdown/HTML/plain-text parser and citation merger.
- `internal/domain`: models, interfaces, and the trimmed typed error model.
- `internal/config`: environment configuration.

The normalizer uses `golang.org/x/net/html` for HTML and `github.com/yuin/goldmark` for Markdown. It does not fetch URLs or validate citation reachability.

## API

- `POST /api/v1/normalize`
- `GET /live` → `{"status":"ok"}`
- `GET /ready` → `{"status":"ready"}`
- `GET /health` → `{"status":"healthy"}`
- `GET /swagger/index.html`

Request fields:

- `text` required, non-empty after trimming.
- `format` required: `plain_text`, `markdown`, `html`, or `mixed`.
- `citations` optional array of `{ "title", "url", "publisher" }` entries. Entries missing `url` are dropped during normalization.

Response fields:

- `normalized_text`: plain text suitable for downstream text-analysis services.
- `citations`: caller-provided citations plus inline Markdown/HTML links, deduplicated by normalized URL.

## Mixed format behavior

For `mixed`, HTML is parsed first, then Markdown is stripped from the visible text. This avoids reinterpreting Markdown-looking text inside HTML attributes or tags while still cleaning Markdown that remains in visible content.

## Run locally

```bash
go mod download
go run ./cmd/server
```

## Test, lint, build

```bash
make fmt
make test
make lint
make build
```

## Swagger

```bash
make swagger
```

Swagger UI is available at `/swagger/index.html` when the server runs.

## Docker

```bash
docker compose up --build
```
