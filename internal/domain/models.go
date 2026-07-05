package domain

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

const (
	FormatPlainText = "plain_text"
	FormatMarkdown  = "markdown"
	FormatHTML      = "html"
	FormatMixed     = "mixed"

	CodeValidationError = "validation_error"
	CodeInternalError   = "internal_error"
)

// NormalizeRequest is the domain request for deterministic answer text normalization.
type NormalizeRequest struct {
	Text      string     `json:"text" validate:"required"`
	Format    string     `json:"format" validate:"required"`
	Citations []Citation `json:"citations,omitempty"`
}

type Citation struct {
	Title     string `json:"title"`
	URL       string `json:"url"`
	Publisher string `json:"publisher"`
}

type NormalizeResponse struct {
	NormalizedText string     `json:"normalized_text"`
	Citations      []Citation `json:"citations"`
}

type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationErrorResponse struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Fields  []FieldError `json:"fields,omitempty"`
}

type AppError struct {
	Code    string
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e == nil {
		return ""
	}
	if e.Err != nil {
		return fmt.Sprintf("%s: %s", e.Code, e.Err.Error())
	}
	return e.Code + ": " + e.Message
}

func (e *AppError) Unwrap() error { return e.Err }

func NewError(code, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

func HTTPStatusForCode(code string) int {
	if code == CodeValidationError {
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}

func ErrorCode(err error) string {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return CodeInternalError
}

type Normalizer interface {
	Normalize(ctx context.Context, req NormalizeRequest) (*NormalizeResponse, error)
}

type NormalizerFactory interface {
	NewNormalizer() Normalizer
}
