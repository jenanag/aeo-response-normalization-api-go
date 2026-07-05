# Contributing

This service normalizes raw answer-engine text and citations with deterministic local parsing. Do not add LLM calls, provider selection, model selection, API key handling, retries, caching, URL fetching, or calls to other internal services.

## Development rules

- Keep the clean architecture shape: HTTP/API layer → service layer → `domain.Normalizer` interface → local implementation.
- Preserve the public request fields: `text`, `format`, and optional `citations`.
- Preserve the response fields: `normalized_text` and `citations`.
- Keep the error model limited to `validation_error` and `internal_error`.
- Never log the request `text` field.
- Use `golang.org/x/net/html` for HTML parsing and `github.com/yuin/goldmark` for Markdown parsing; avoid regex-only markup stripping.

## Checks

Run before submitting changes:

```bash
make fmt
make test
make swagger
make lint
```

Swagger output must not contain `provider`, `model`, `api_key`, or `debug` fields.

