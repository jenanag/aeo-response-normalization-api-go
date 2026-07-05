package normalization

import (
	"context"
	"testing"

	"aeo-response-normalization-api-go/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestFactoryReturnsLocalNormalizer(t *testing.T) {
	factory := NewFactory()
	normalizer := factory.NewNormalizer()
	require.NotNil(t, normalizer)
	resp, err := normalizer.Normalize(context.Background(), domain.NormalizeRequest{Text: " Alpha ", Format: domain.FormatPlainText})
	require.NoError(t, err)
	require.Equal(t, "Alpha", resp.NormalizedText)
}
