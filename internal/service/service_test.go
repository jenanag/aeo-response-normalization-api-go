package service

import (
	"context"
	"testing"

	"aeo-response-normalization-api-go/internal/domain"

	"github.com/stretchr/testify/require"
)

type stubFactory struct{ normalizer domain.Normalizer }

func (f stubFactory) NewNormalizer() domain.Normalizer { return f.normalizer }

type stubNormalizer struct{}

func (stubNormalizer) Normalize(_ context.Context, req domain.NormalizeRequest) (*domain.NormalizeResponse, error) {
	return &domain.NormalizeResponse{NormalizedText: req.Text, Citations: req.Citations}, nil
}

func TestNormalizationServiceNormalize(t *testing.T) {
	svc := NewNormalizationService(stubFactory{normalizer: stubNormalizer{}})
	resp, err := svc.Normalize(context.Background(), domain.NormalizeRequest{Text: "Alpha", Format: domain.FormatPlainText, Citations: []domain.Citation{{Title: "A", URL: "https://example.com"}}})
	require.NoError(t, err)
	require.Equal(t, "Alpha", resp.NormalizedText)
	require.Len(t, resp.Citations, 1)
}
