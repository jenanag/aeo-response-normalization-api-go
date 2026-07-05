package service

import (
	"context"

	"aeo-response-normalization-api-go/internal/domain"
)

type NormalizerFactory interface {
	NewNormalizer() domain.Normalizer
}

type NormalizationService struct {
	factory NormalizerFactory
}

func NewNormalizationService(factory NormalizerFactory) *NormalizationService {
	return &NormalizationService{factory: factory}
}

func (s *NormalizationService) Normalize(ctx context.Context, req domain.NormalizeRequest) (*domain.NormalizeResponse, error) {
	return s.factory.NewNormalizer().Normalize(ctx, req)
}
