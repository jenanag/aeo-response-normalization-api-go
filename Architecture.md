# Architecture

AEO Response Normalization API is a stateless, CPU-bound transformation service. It converts answer-engine output from `plain_text`, `markdown`, `html`, or `mixed` into plain text and a cleaned citation list.

It makes no LLM calls and no network calls. There is no provider selection, model selection, API key handling, debug provider payload, retry, cache, or URL validation.

## Dependency graph

```text
cmd/server -> api -> service -> domain.Normalizer <- normalization/local
config ----^                                 ^
                                           normalization factory
```

The shape still follows the AEO service template: HTTP/config/middleware remain separate from the service layer, the service depends on the `domain.Normalizer` interface, and a factory supplies the implementation. The implementation is local parsing logic instead of a remote adapter.

## Request lifecycle

1. API receives `POST /api/v1/normalize`.
2. Body size is capped by `MAX_REQUEST_BODY_BYTES`.
3. JSON is decoded strictly and validated.
4. The service calls the local `Normalizer` with the request context.
5. The normalizer strips markup, extracts inline links, cleans whitespace, drops malformed citation entries, and merges/deduplicates citations.
6. API returns `normalized_text` and `citations`.

## Parsing strategy

- `plain_text`: trims trailing/running whitespace and collapses excessive blank lines only.
- `markdown`: parsed with Goldmark; formatting syntax is removed while text remains. Markdown links become citations. Meaningful image alt text remains inline; filename-like alt text is dropped.
- `html`: parsed with `golang.org/x/net/html`; visible text is retained, entities are decoded by the parser, `<script>` and `<style>` content is skipped, anchors become citations, and meaningful image alt text remains inline.
- `mixed`: HTML is parsed first, then Markdown is applied to the remaining visible text. This ordering prevents Markdown parsing from corrupting HTML tags or attributes, while still stripping Markdown found in visible text.

## Citation merge rules

Citations are deduplicated by lower-cased URL with trailing slashes ignored. Caller-provided citations are added first and win over inline-discovered duplicates for `title` and `publisher`. Citations missing `url` are dropped silently.

## Errors

Only two application error codes exist:

- `validation_error` → HTTP 400.
- `internal_error` → HTTP 500.

Malformed HTML is parsed best-effort and should not be returned as an error.

## Security/redaction

The primary `text` input is never logged. There is no `api_key` field in this service.

## Statelessness

There is no persistence, cache, mutable global cross-request state, retry state, or outbound dependency. Each request is handled independently.
