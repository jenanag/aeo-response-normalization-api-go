package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"aeo-response-normalization-api-go/internal/domain"
)

type UseCase interface {
	Normalize(ctx context.Context, req domain.NormalizeRequest) (*domain.NormalizeResponse, error)
}

type Handler struct {
	service      UseCase
	validator    *RequestValidator
	logger       *slog.Logger
	maxBodyBytes int64
	ready        bool
}

func NewHandler(svc UseCase, validator *RequestValidator, logger *slog.Logger, maxBodyBytes int64, ready bool) *Handler {
	return &Handler{service: svc, validator: validator, logger: logger, maxBodyBytes: maxBodyBytes, ready: ready}
}

// Normalize godoc
// @Summary Normalize answer text
// @Description Convert raw answer-engine text and citations, in any supported source format, into a single normalized plain-text shape.
// @Tags normalization
// @Accept json
// @Produce json
// @Param request body NormalizeRequestDTO true "Request"
// @Success 200 {object} NormalizeResponseDTO
// @Failure 400 {object} domain.ValidationErrorResponse
// @Failure 500 {object} domain.ErrorResponse
// @Router /api/v1/normalize [post]
func (h *Handler) Normalize(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	var dto NormalizeRequestDTO
	requestID := RequestIDFromContext(r.Context())

	limited := http.MaxBytesReader(w, r.Body, h.maxBodyBytes)
	decoder := json.NewDecoder(limited)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&dto); err != nil {
		h.logger.ErrorContext(r.Context(), "response normalization failed", "request_id", requestID, "citation_count", 0, "duration_ms", time.Since(started).Milliseconds(), "error_type", domain.CodeValidationError)
		writeValidationError(w, http.StatusBadRequest, validationDecodeMessage(err), nil)
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		h.logger.ErrorContext(r.Context(), "response normalization failed", "request_id", requestID, "citation_count", 0, "duration_ms", time.Since(started).Milliseconds(), "error_type", domain.CodeValidationError)
		writeValidationError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	if fields := h.validator.Validate(dto); len(fields) > 0 {
		h.logAndWriteValidationError(w, r, started, fields)
		return
	}

	resp, err := h.service.Normalize(r.Context(), dto.toDomain())
	if err != nil {
		h.handleError(w, r, err, started, 0)
		return
	}

	citationCount := len(resp.Citations)
	h.logger.InfoContext(r.Context(), "response normalization completed", "request_id", requestID, "format", dto.Format, "citation_count", citationCount, "duration_ms", time.Since(started).Milliseconds())
	writeJSON(w, http.StatusOK, fromDomain(resp))
}

// Live godoc
// @Summary Liveness check
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Router /live [get]
func (h *Handler) Live(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Ready godoc
// @Summary Readiness check
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 503 {object} domain.ErrorResponse
// @Router /ready [get]
func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	if !h.ready {
		writeJSON(w, http.StatusServiceUnavailable, domain.ErrorResponse{Code: domain.CodeInternalError, Message: "service not ready"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

// Health godoc
// @Summary Health check
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}

func validationDecodeMessage(err error) string {
	if strings.Contains(err.Error(), "http: request body too large") {
		return "request body too large"
	}
	return "invalid JSON request body"
}

func (h *Handler) logAndWriteValidationError(w http.ResponseWriter, r *http.Request, started time.Time, fields []domain.FieldError) {
	message := "validation failed"
	if len(fields) > 0 {
		message = fields[0].Message
	}
	h.logger.ErrorContext(r.Context(), "response normalization failed", "request_id", RequestIDFromContext(r.Context()), "citation_count", 0, "duration_ms", time.Since(started).Milliseconds(), "error_type", domain.CodeValidationError)
	writeValidationError(w, http.StatusBadRequest, message, fields)
}

func writeValidationError(w http.ResponseWriter, status int, message string, fields []domain.FieldError) {
	writeJSON(w, status, domain.ValidationErrorResponse{Code: domain.CodeValidationError, Message: message, Fields: fields})
}

func (h *Handler) handleError(w http.ResponseWriter, r *http.Request, err error, started time.Time, citationCount int) {
	code := domain.ErrorCode(err)
	h.logger.ErrorContext(r.Context(), "response normalization failed", "request_id", RequestIDFromContext(r.Context()), "citation_count", citationCount, "duration_ms", time.Since(started).Milliseconds(), "error_type", code)
	writeAppError(w, err)
}

func writeAppError(w http.ResponseWriter, err error) {
	code := domain.ErrorCode(err)
	message := defaultMessage(code)
	var appErr *domain.AppError
	if errors.As(err, &appErr) && appErr.Message != "" {
		message = appErr.Message
	}
	writeJSON(w, domain.HTTPStatusForCode(code), domain.ErrorResponse{Code: code, Message: message})
}

func defaultMessage(code string) string {
	if code == domain.CodeValidationError {
		return "validation failed"
	}
	return "internal server error"
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
