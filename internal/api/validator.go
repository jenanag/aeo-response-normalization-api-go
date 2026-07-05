package api

import (
	"fmt"
	"strings"

	"aeo-response-normalization-api-go/internal/domain"

	"github.com/go-playground/validator/v10"
)

type RequestValidator struct {
	validator *validator.Validate
}

func NewRequestValidator() (*RequestValidator, error) {
	v := validator.New(validator.WithRequiredStructEnabled())
	if err := v.RegisterValidation("notblank", func(fl validator.FieldLevel) bool {
		return strings.TrimSpace(fl.Field().String()) != ""
	}); err != nil {
		return nil, err
	}
	return &RequestValidator{validator: v}, nil
}

func (rv *RequestValidator) Validate(req NormalizeRequestDTO) []domain.FieldError {
	if err := rv.validator.Struct(req); err != nil {
		var fields []domain.FieldError
		for _, fieldErr := range err.(validator.ValidationErrors) {
			field := jsonFieldName(fieldErr.StructField())
			fields = append(fields, domain.FieldError{Field: field, Message: validationFieldMessage(field, fieldErr)})
		}
		return fields
	}
	return nil
}

func jsonFieldName(structField string) string {
	var b strings.Builder
	for i, r := range structField {
		if i > 0 && r >= 'A' && r <= 'Z' {
			b.WriteByte('_')
		}
		b.WriteRune(r)
	}
	return strings.ToLower(b.String())
}

func validationFieldMessage(field string, err validator.FieldError) string {
	switch err.Tag() {
	case "required", "notblank":
		return fmt.Sprintf("%s is required", field)
	case "oneof":
		return fmt.Sprintf("%s must be one of plain_text, markdown, html, mixed", field)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}
