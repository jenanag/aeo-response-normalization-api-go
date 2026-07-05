package local

import (
	"context"
	"regexp"
	"strings"

	"aeo-response-normalization-api-go/internal/domain"

	"github.com/yuin/goldmark"
	gast "github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
	"golang.org/x/net/html"
)

type Normalizer struct {
	markdown goldmark.Markdown
}

func New() *Normalizer {
	return &Normalizer{markdown: goldmark.New(goldmark.WithExtensions(extension.GFM))}
}

func (n *Normalizer) Normalize(ctx context.Context, req domain.NormalizeRequest) (*domain.NormalizeResponse, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	var normalized string
	var inline []domain.Citation
	switch req.Format {
	case domain.FormatPlainText:
		normalized = cleanupWhitespace(req.Text)
	case domain.FormatMarkdown:
		normalized, inline = n.normalizeMarkdown(req.Text)
	case domain.FormatHTML:
		normalized, inline = normalizeHTML(req.Text)
	case domain.FormatMixed:
		htmlText, htmlCitations := n.normalizeHTMLForMixed(req.Text)
		markdownText, markdownCitations := n.normalizeMarkdown(htmlText)
		normalized = markdownText
		inline = append(htmlCitations, markdownCitations...)
	default:
		return nil, domain.NewError(domain.CodeValidationError, "format must be one of plain_text, markdown, html, mixed", nil)
	}

	return &domain.NormalizeResponse{
		NormalizedText: normalized,
		Citations:      mergeCitations(req.Citations, inline),
	}, nil
}

func (n *Normalizer) normalizeMarkdown(input string) (string, []domain.Citation) {
	source := []byte(input)
	doc := n.markdown.Parser().Parse(text.NewReader(source))
	var b strings.Builder
	citations := make([]domain.Citation, 0)
	renderMarkdownNode(doc, source, &b, &citations)
	return cleanupWhitespace(b.String()), citations
}

func renderMarkdownNode(node gast.Node, source []byte, b *strings.Builder, citations *[]domain.Citation) {
	switch n := node.(type) {
	case *gast.Text:
		b.Write(n.Segment.Value(source))
		if n.HardLineBreak() || n.SoftLineBreak() {
			b.WriteByte('\n')
		}
		return
	case *gast.String:
		b.Write(n.Value)
		return
	case *gast.Link:
		title := cleanInlineText(markdownPlainText(n, source))
		*citations = append(*citations, domain.Citation{Title: title, URL: string(n.Destination)})
		renderMarkdownChildren(n, source, b, citations)
		return
	case *gast.Image:
		alt := cleanInlineText(markdownPlainText(n, source))
		if meaningfulAltText(alt) {
			b.WriteString(alt)
		}
		return
	}

	renderMarkdownChildren(node, source, b, citations)
	if isMarkdownBlock(node) {
		b.WriteByte('\n')
	}
}

func renderMarkdownChildren(node gast.Node, source []byte, b *strings.Builder, citations *[]domain.Citation) {
	for child := node.FirstChild(); child != nil; child = child.NextSibling() {
		renderMarkdownNode(child, source, b, citations)
	}
}

func isMarkdownBlock(node gast.Node) bool {
	switch node.Kind() {
	case gast.KindParagraph, gast.KindHeading, gast.KindListItem, gast.KindList, gast.KindBlockquote, gast.KindCodeBlock, gast.KindFencedCodeBlock, gast.KindThematicBreak:
		return true
	default:
		return node.Type() == gast.TypeBlock
	}
}

func markdownPlainText(node gast.Node, source []byte) string {
	var b strings.Builder
	var walk func(gast.Node)
	walk = func(n gast.Node) {
		switch typed := n.(type) {
		case *gast.Text:
			b.Write(typed.Segment.Value(source))
			if typed.HardLineBreak() || typed.SoftLineBreak() {
				b.WriteByte(' ')
			}
		case *gast.String:
			b.Write(typed.Value)
		}
		for child := n.FirstChild(); child != nil; child = child.NextSibling() {
			walk(child)
		}
	}
	walk(node)
	return b.String()
}

func normalizeHTML(input string) (string, []domain.Citation) {
	doc, err := html.Parse(strings.NewReader(input))
	if err != nil {
		return cleanupWhitespace(input), nil
	}
	var b strings.Builder
	citations := make([]domain.Citation, 0)
	renderHTMLNode(doc, &b, &citations)
	return cleanupWhitespace(b.String()), citations
}

func renderHTMLNode(node *html.Node, b *strings.Builder, citations *[]domain.Citation) {
	if node.Type == html.ElementNode {
		name := strings.ToLower(node.Data)
		if name == "script" || name == "style" {
			return
		}
		if name == "a" {
			if href := htmlAttr(node, "href"); strings.TrimSpace(href) != "" {
				*citations = append(*citations, domain.Citation{Title: cleanInlineText(htmlPlainText(node)), URL: href})
			}
		}
		if name == "img" {
			alt := cleanInlineText(htmlAttr(node, "alt"))
			if meaningfulAltText(alt) {
				b.WriteString(alt)
			}
			return
		}
		if name == "br" {
			b.WriteByte('\n')
		}
	}

	if node.Type == html.TextNode {
		b.WriteString(node.Data)
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		renderHTMLNode(child, b, citations)
	}
	if node.Type == html.ElementNode && isHTMLBlock(node.Data) {
		b.WriteByte('\n')
	}
}

func htmlPlainText(node *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			name := strings.ToLower(n.Data)
			if name == "script" || name == "style" {
				return
			}
		}
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		if n.Type == html.ElementNode && n.Data == "img" {
			if alt := htmlAttr(n, "alt"); alt != "" {
				b.WriteString(alt)
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(node)
	return b.String()
}

func htmlAttr(node *html.Node, key string) string {
	for _, attr := range node.Attr {
		if strings.EqualFold(attr.Key, key) {
			return strings.TrimSpace(attr.Val)
		}
	}
	return ""
}

func isHTMLBlock(name string) bool {
	switch strings.ToLower(name) {
	case "address", "article", "aside", "blockquote", "div", "dl", "dt", "dd", "figcaption", "figure", "footer", "form", "h1", "h2", "h3", "h4", "h5", "h6", "header", "hr", "li", "main", "nav", "ol", "p", "pre", "section", "table", "tbody", "td", "tfoot", "th", "thead", "tr", "ul":
		return true
	default:
		return false
	}
}

func mergeCitations(caller, inline []domain.Citation) []domain.Citation {
	merged := make([]domain.Citation, 0, len(caller)+len(inline))
	seen := make(map[string]int)
	add := func(c domain.Citation, overwrite bool) {
		c.Title = strings.TrimSpace(c.Title)
		c.URL = strings.TrimSpace(c.URL)
		c.Publisher = strings.TrimSpace(c.Publisher)
		if c.URL == "" {
			return
		}
		key := normalizeCitationURL(c.URL)
		if key == "" {
			return
		}
		if idx, ok := seen[key]; ok {
			if overwrite {
				merged[idx] = c
			}
			return
		}
		seen[key] = len(merged)
		merged = append(merged, c)
	}
	for _, c := range caller {
		add(c, true)
	}
	for _, c := range inline {
		add(c, false)
	}
	return merged
}

func normalizeCitationURL(raw string) string {
	value := strings.TrimSpace(strings.ToLower(raw))
	value = strings.TrimRight(value, "/")
	return value
}

var filenameAltRe = regexp.MustCompile(`(?i)^[\w\-. ]+\.(png|jpe?g|gif|webp|svg|bmp|ico)$`)

func meaningfulAltText(alt string) bool {
	alt = strings.TrimSpace(alt)
	if alt == "" {
		return false
	}
	if filenameAltRe.MatchString(alt) {
		return false
	}
	return true
}

func cleanupWhitespace(input string) string {
	input = strings.ReplaceAll(input, "\r\n", "\n")
	input = strings.ReplaceAll(input, "\r", "\n")
	lines := strings.Split(input, "\n")
	out := make([]string, 0, len(lines))
	blank := false
	for _, line := range lines {
		line = cleanInlineText(line)
		if line == "" {
			if !blank && len(out) > 0 {
				out = append(out, "")
				blank = true
			}
			continue
		}
		out = append(out, line)
		blank = false
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func cleanInlineText(input string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(input)), " ")
}

func (n *Normalizer) normalizeHTMLForMixed(input string) (string, []domain.Citation) {
	doc, err := html.Parse(strings.NewReader(input))
	if err != nil {
		return cleanupWhitespace(input), nil
	}
	var b strings.Builder
	citations := make([]domain.Citation, 0)
	renderHTMLNodeForMixed(n, doc, &b, &citations)
	return cleanupWhitespace(b.String()), citations
}

func renderHTMLNodeForMixed(n *Normalizer, node *html.Node, b *strings.Builder, citations *[]domain.Citation) {
	if node.Type == html.ElementNode {
		name := strings.ToLower(node.Data)
		if name == "script" || name == "style" {
			return
		}
		if name == "a" {
			plainTitle := cleanInlineText(htmlPlainText(node))
			if href := htmlAttr(node, "href"); strings.TrimSpace(href) != "" {
				*citations = append(*citations, domain.Citation{Title: plainTitle, URL: href})
			}
			visible, _ := n.normalizeMarkdown(plainTitle)
			b.WriteString(visible)
			return
		}
		if name == "img" {
			alt := cleanInlineText(htmlAttr(node, "alt"))
			if meaningfulAltText(alt) {
				b.WriteString(alt)
			}
			return
		}
		if name == "br" {
			b.WriteByte('\n')
		}
	}

	if node.Type == html.TextNode {
		b.WriteString(node.Data)
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		renderHTMLNodeForMixed(n, child, b, citations)
	}
	if node.Type == html.ElementNode && isHTMLBlock(node.Data) {
		b.WriteByte('\n')
	}
}
