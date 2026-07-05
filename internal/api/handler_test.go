package api

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"aeo-response-normalization-api-go/internal/domain"
	"aeo-response-normalization-api-go/internal/normalization"
	"aeo-response-normalization-api-go/internal/service"

	"github.com/stretchr/testify/require"
)

func testRouter(t *testing.T, logBuf *bytes.Buffer) http.Handler {
	t.Helper()
	validator, err := NewRequestValidator()
	require.NoError(t, err)
	logger := slog.New(slog.NewJSONHandler(logBuf, nil))
	factory := normalization.NewFactory()
	useCase := service.NewNormalizationService(factory)
	return NewRouter(NewHandler(useCase, validator, logger, 1024*1024, true), logger)
}

func postNormalize(t *testing.T, router http.Handler, body string) (int, NormalizeResponseDTO, domain.ValidationErrorResponse) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/normalize", strings.NewReader(body))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var ok NormalizeResponseDTO
	var validation domain.ValidationErrorResponse
	if rec.Code == http.StatusOK {
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &ok))
	} else {
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &validation))
	}
	return rec.Code, ok, validation
}

func TestPostNormalizePlainText(t *testing.T) {
	router := testRouter(t, &bytes.Buffer{})
	code, resp, _ := postNormalize(t, router, `{"text":" Alpha  \n\n\n Beta ","format":"plain_text"}`)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "Alpha\n\nBeta", resp.NormalizedText)
	require.Empty(t, resp.Citations)
}

func TestPostNormalizeMarkdown(t *testing.T) {
	router := testRouter(t, &bytes.Buffer{})
	code, resp, _ := postNormalize(t, router, `{"text":"Choose [Acme](https://acme.example.com).","format":"markdown"}`)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "Choose Acme.", resp.NormalizedText)
	require.Equal(t, []CitationDTO{{Title: "Acme", URL: "https://acme.example.com", Publisher: ""}}, resp.Citations)
}

func TestPostNormalizeHTML(t *testing.T) {
	router := testRouter(t, &bytes.Buffer{})
	code, resp, _ := postNormalize(t, router, `{"text":"<p>Visit <a href='https://example.com'>Example</a></p>","format":"html"}`)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "Visit Example", resp.NormalizedText)
	require.Equal(t, []CitationDTO{{Title: "Example", URL: "https://example.com", Publisher: ""}}, resp.Citations)
}

func TestPostNormalizeMixed(t *testing.T) {
	router := testRouter(t, &bytes.Buffer{})
	code, resp, _ := postNormalize(t, router, `{"text":"<p>Use **Acme** and <a href='https://example.com'>Example</a></p>","format":"mixed"}`)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "Use Acme and Example", resp.NormalizedText)
	require.Equal(t, "https://example.com", resp.Citations[0].URL)
}

func TestInvalidFormatRejected(t *testing.T) {
	router := testRouter(t, &bytes.Buffer{})
	code, _, validation := postNormalize(t, router, `{"text":"Alpha","format":"xml"}`)
	require.Equal(t, http.StatusBadRequest, code)
	require.Equal(t, domain.CodeValidationError, validation.Code)
	require.Equal(t, "format", validation.Fields[0].Field)
}

func TestEmptyAfterTrimTextRejected(t *testing.T) {
	router := testRouter(t, &bytes.Buffer{})
	code, _, validation := postNormalize(t, router, `{"text":"   ","format":"plain_text"}`)
	require.Equal(t, http.StatusBadRequest, code)
	require.Equal(t, domain.CodeValidationError, validation.Code)
	require.Equal(t, "text", validation.Fields[0].Field)
}

func TestTextNeverAppearsInLogs(t *testing.T) {
	var logs bytes.Buffer
	router := testRouter(t, &logs)
	secret := "UNIQUE_SECRET_TEXT_SHOULD_NOT_APPEAR"
	code, _, _ := postNormalize(t, router, `{"text":"`+secret+`","format":"plain_text"}`)
	require.Equal(t, http.StatusOK, code)
	require.NotContains(t, logs.String(), secret)
}

func TestHealthEndpointsAndRequestID(t *testing.T) {
	router := testRouter(t, &bytes.Buffer{})
	for _, path := range []string{"/health", "/ready", "/live"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("X-Request-ID", "test-request")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, "test-request", rec.Header().Get("X-Request-ID"))
	}
}

func TestRecoveryMiddleware(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	handler := RecoveryMiddleware(logger)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }))
	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req.WithContext(context.WithValue(req.Context(), requestIDKey{}, "recover-id")))
	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.Contains(t, logs.String(), "panic recovered")
}

type errorUseCase struct{}

func (errorUseCase) Normalize(context.Context, domain.NormalizeRequest) (*domain.NormalizeResponse, error) {
	return nil, domain.NewError(domain.CodeInternalError, "normalization failed", nil)
}

func TestInvalidJSONAndBodyLimit(t *testing.T) {
	validator, err := NewRequestValidator()
	require.NoError(t, err)
	logger := slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))
	h := NewHandler(errorUseCase{}, validator, logger, 8, true)

	rec := httptest.NewRecorder()
	h.Normalize(rec, httptest.NewRequest(http.MethodPost, "/api/v1/normalize", strings.NewReader(`{"text":`)))
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "invalid JSON request body")

	rec = httptest.NewRecorder()
	h.Normalize(rec, httptest.NewRequest(http.MethodPost, "/api/v1/normalize", strings.NewReader(`{"text":"too large","format":"plain_text"}`)))
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "request body too large")
}

func TestMultipleJSONBodiesRejected(t *testing.T) {
	router := testRouter(t, &bytes.Buffer{})
	code, _, validation := postNormalize(t, router, `{"text":"Alpha","format":"plain_text"}{}`)
	require.Equal(t, http.StatusBadRequest, code)
	require.Equal(t, "invalid request body", validation.Message)
}

func TestInternalErrorResponse(t *testing.T) {
	validator, err := NewRequestValidator()
	require.NoError(t, err)
	logger := slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))
	h := NewHandler(errorUseCase{}, validator, logger, 1024, true)
	rec := httptest.NewRecorder()
	h.Normalize(rec, httptest.NewRequest(http.MethodPost, "/api/v1/normalize", strings.NewReader(`{"text":"Alpha","format":"plain_text"}`)))
	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.Contains(t, rec.Body.String(), "normalization failed")
}

func TestReadyFalse(t *testing.T) {
	validator, err := NewRequestValidator()
	require.NoError(t, err)
	logger := slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))
	h := NewHandler(errorUseCase{}, validator, logger, 1024, false)
	rec := httptest.NewRecorder()
	h.Ready(rec, httptest.NewRequest(http.MethodGet, "/ready", nil))
	require.Equal(t, http.StatusServiceUnavailable, rec.Code)
}

func TestRequestIDFromEmptyContext(t *testing.T) {
	require.Empty(t, RequestIDFromContext(context.Background()))
}
