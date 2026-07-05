package api

import "aeo-response-normalization-api-go/internal/domain"

type NormalizeRequestDTO struct {
	Text      string        `json:"text" validate:"required,notblank" example:"There are several strong options. [Acme Corp](https://acme.example.com) offers a free tier."`
	Format    string        `json:"format" validate:"required,oneof=plain_text markdown html mixed" example:"markdown"`
	Citations []CitationDTO `json:"citations,omitempty"`
}

type CitationDTO struct {
	Title     string `json:"title" example:"Acme Corp pricing"`
	URL       string `json:"url" example:"https://acme.example.com/pricing"`
	Publisher string `json:"publisher" example:"Acme Corp"`
}

type NormalizeResponseDTO struct {
	NormalizedText string        `json:"normalized_text" example:"There are several strong options. Acme Corp offers a free tier."`
	Citations      []CitationDTO `json:"citations"`
}

type ErrorDTO struct {
	Code    string `json:"code" example:"validation_error"`
	Message string `json:"message" example:"text is required"`
}

func (r NormalizeRequestDTO) toDomain() domain.NormalizeRequest {
	citations := make([]domain.Citation, 0, len(r.Citations))
	for _, item := range r.Citations {
		citations = append(citations, domain.Citation{Title: item.Title, URL: item.URL, Publisher: item.Publisher})
	}
	return domain.NormalizeRequest{Text: r.Text, Format: r.Format, Citations: citations}
}

func fromDomain(resp *domain.NormalizeResponse) NormalizeResponseDTO {
	if resp == nil {
		return NormalizeResponseDTO{Citations: []CitationDTO{}}
	}
	citations := make([]CitationDTO, 0, len(resp.Citations))
	for _, item := range resp.Citations {
		citations = append(citations, CitationDTO{Title: item.Title, URL: item.URL, Publisher: item.Publisher})
	}
	return NormalizeResponseDTO{NormalizedText: resp.NormalizedText, Citations: citations}
}
