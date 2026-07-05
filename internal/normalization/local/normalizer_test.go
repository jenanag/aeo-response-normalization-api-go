package local

import (
	"context"
	"errors"
	"testing"

	"aeo-response-normalization-api-go/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestNormalizePlainTextCleansWhitespace(t *testing.T) {
	n := New()
	resp, err := n.Normalize(context.Background(), domain.NormalizeRequest{Text: "  Alpha  \n\n\n Beta  ", Format: domain.FormatPlainText})
	require.NoError(t, err)
	require.Equal(t, "Alpha\n\nBeta", resp.NormalizedText)
	require.Empty(t, resp.Citations)
}

func TestNormalizeMarkdownExtractsLinksAndImages(t *testing.T) {
	n := New()
	resp, err := n.Normalize(context.Background(), domain.NormalizeRequest{Text: "# Title\nUse [Acme](https://acme.example.com). ![Product diagram](image.png) ![logo.png](logo.png)", Format: domain.FormatMarkdown})
	require.NoError(t, err)
	require.Contains(t, resp.NormalizedText, "Title")
	require.Contains(t, resp.NormalizedText, "Use Acme. Product diagram")
	require.NotContains(t, resp.NormalizedText, "logo.png")
	require.Equal(t, []domain.Citation{{Title: "Acme", URL: "https://acme.example.com", Publisher: ""}}, resp.Citations)
}

func TestNormalizeHTMLExtractsVisibleTextEntitiesAndLinks(t *testing.T) {
	n := New()
	resp, err := n.Normalize(context.Background(), domain.NormalizeRequest{Text: `<div>Hello &amp; <strong>world</strong><script>hidden()</script><a href="https://example.com/path/">Example</a><img alt="Useful chart" src="x.png"></div>`, Format: domain.FormatHTML})
	require.NoError(t, err)
	require.Equal(t, "Hello & worldExampleUseful chart", resp.NormalizedText)
	require.Equal(t, []domain.Citation{{Title: "Example", URL: "https://example.com/path/", Publisher: ""}}, resp.Citations)
}

func TestNormalizeMixedParsesHTMLThenMarkdown(t *testing.T) {
	n := New()
	resp, err := n.Normalize(context.Background(), domain.NormalizeRequest{Text: `<p>Use **bold** and <a href="https://acme.example.com">[Acme](https://ignored.example.com)</a></p>`, Format: domain.FormatMixed})
	require.NoError(t, err)
	require.Equal(t, "Use bold and Acme", resp.NormalizedText)
	require.Len(t, resp.Citations, 1)
	require.Equal(t, "https://acme.example.com", resp.Citations[0].URL)
	require.Equal(t, "[Acme](https://ignored.example.com)", resp.Citations[0].Title)
}

func TestCitationMergingDeduplicatesAndCallerWins(t *testing.T) {
	n := New()
	resp, err := n.Normalize(context.Background(), domain.NormalizeRequest{
		Text:   `[Inline Acme](https://ACME.example.com/) and [Beta](https://beta.example.com)`,
		Format: domain.FormatMarkdown,
		Citations: []domain.Citation{
			{Title: "Acme Corp pricing", URL: "https://acme.example.com", Publisher: "Acme Corp"},
			{Title: "Missing URL", Publisher: "Dropped"},
		},
	})
	require.NoError(t, err)
	require.Equal(t, []domain.Citation{
		{Title: "Acme Corp pricing", URL: "https://acme.example.com", Publisher: "Acme Corp"},
		{Title: "Beta", URL: "https://beta.example.com", Publisher: ""},
	}, resp.Citations)
}

func TestMalformedHTMLBestEffortNoPanic(t *testing.T) {
	n := New()
	resp, err := n.Normalize(context.Background(), domain.NormalizeRequest{Text: `<div><a href="https://broken.example.com">Broken`, Format: domain.FormatHTML})
	require.NoError(t, err)
	require.Contains(t, resp.NormalizedText, "Broken")
	require.Equal(t, "https://broken.example.com", resp.Citations[0].URL)
}

func TestInvalidFormatValidationError(t *testing.T) {
	n := New()
	_, err := n.Normalize(context.Background(), domain.NormalizeRequest{Text: "Alpha", Format: "xml"})
	require.Error(t, err)
	require.Equal(t, domain.CodeValidationError, domain.ErrorCode(err))
}

func TestContextCancellation(t *testing.T) {
	n := New()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := n.Normalize(ctx, domain.NormalizeRequest{Text: "Alpha", Format: domain.FormatPlainText})
	require.True(t, errors.Is(err, context.Canceled))
}
