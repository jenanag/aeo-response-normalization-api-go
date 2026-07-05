package domain

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAppErrorHelpers(t *testing.T) {
	base := errors.New("boom")
	err := NewError(CodeValidationError, "bad input", base)
	require.Contains(t, err.Error(), CodeValidationError)
	require.True(t, errors.Is(err, base))
	require.Equal(t, CodeValidationError, ErrorCode(err))
	require.Equal(t, http.StatusBadRequest, HTTPStatusForCode(CodeValidationError))
}

func TestInternalErrorDefaults(t *testing.T) {
	require.Equal(t, CodeInternalError, ErrorCode(errors.New("plain")))
	require.Equal(t, http.StatusInternalServerError, HTTPStatusForCode(CodeInternalError))
	var nilErr *AppError
	require.Empty(t, nilErr.Error())
}
