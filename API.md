# API

## POST `/api/v1/normalize`

Convert raw answer-engine text and citations into plain text plus a cleaned citation list.

### Request

```json
{
  "text": "There are several strong options. [Acme Corp](https://acme.example.com) offers a free tier.",
  "format": "markdown",
  "citations": [
    { "title": "Acme Corp pricing", "url": "https://acme.example.com/pricing", "publisher": "Acme Corp" }
  ]
}
```

Fields:

| Field | Required | Description |
| --- | --- | --- |
| `text` | yes | Raw answer text from answer retrieval. Must be non-empty after trimming. |
| `format` | yes | One of `plain_text`, `markdown`, `html`, `mixed`. |
| `citations` | no | Raw citations to clean and merge with inline links. Entries missing `url` are dropped. |

There are deliberately no `provider`, `model`, `api_key`, or `debug` fields.

### Response

```json
{
  "normalized_text": "There are several strong options. Acme Corp offers a free tier.",
  "citations": [
    { "title": "Acme Corp pricing", "url": "https://acme.example.com/pricing", "publisher": "Acme Corp" },
    { "title": "Acme Corp", "url": "https://acme.example.com", "publisher": "" }
  ]
}
```

`normalized_text` is always plain text. `citations` contains caller-provided valid citations plus Markdown/HTML inline links, deduplicated by case-insensitive URL while ignoring trailing slashes. Caller-provided citation metadata wins on duplicates.

## Errors

### Validation error

HTTP 400:

```json
{
  "code": "validation_error",
  "message": "format must be one of plain_text, markdown, html, mixed",
  "fields": [
    { "field": "format", "message": "format must be one of plain_text, markdown, html, mixed" }
  ]
}
```

### Internal error

HTTP 500:

```json
{
  "code": "internal_error",
  "message": "internal server error"
}
```

Malformed HTML or malformed individual citation entries are handled best-effort and are not validation errors.

## Health

```json
GET /live   -> 200 {"status":"ok"}
GET /ready  -> 200 {"status":"ready"}
GET /health -> 200 {"status":"healthy"}
```

If not ready:

```json
{"code":"internal_error","message":"service not ready"}
```
