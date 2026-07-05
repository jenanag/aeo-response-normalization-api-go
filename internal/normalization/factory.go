package normalization

import (
	"aeo-response-normalization-api-go/internal/domain"
	"aeo-response-normalization-api-go/internal/normalization/local"
)

type Factory struct {
	normalizer domain.Normalizer
}

func NewFactory() *Factory {
	return &Factory{normalizer: local.New()}
}

func (f *Factory) NewNormalizer() domain.Normalizer {
	return f.normalizer
}
