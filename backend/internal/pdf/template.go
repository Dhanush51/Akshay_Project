// Package pdf renders printable question papers. Kannada/Hindi are handled by
// rendering HTML through a real text-shaping engine (headless Chromium) with
// embedded Noto Indic fonts, then encrypting the result with role passwords.
package pdf

import (
	"embed"
	"encoding/base64"
	"html/template"
	"strings"

	"github.com/akshay/obe-backend/internal/domain"
)

//go:embed assets/fonts/*.woff2 assets/paper.tmpl.html
var assets embed.FS

// fontFace describes one embedded @font-face declaration.
type fontFace struct {
	family string
	weight int
	file   string
}

var fontFaces = []fontFace{
	{"NotoSans", 400, "assets/fonts/NotoSans-400.woff2"},
	{"NotoSans", 700, "assets/fonts/NotoSans-700.woff2"},
	{"NotoKannada", 400, "assets/fonts/NotoSansKannada-400.woff2"},
	{"NotoKannada", 700, "assets/fonts/NotoSansKannada-700.woff2"},
	{"NotoDevanagari", 400, "assets/fonts/NotoSansDevanagari-400.woff2"},
	{"NotoDevanagari", 700, "assets/fonts/NotoSansDevanagari-700.woff2"},
}

// builtFontCSS is computed once: the combined @font-face block. The body font
// stack lists all three families so Chromium auto-selects the right glyph per
// character (Latin, Kannada, Devanagari) — no manual per-run script tagging.
var builtFontCSS = buildFontCSS()

func buildFontCSS() template.CSS {
	var b strings.Builder
	for _, f := range fontFaces {
		data, err := assets.ReadFile(f.file)
		if err != nil {
			continue
		}
		enc := base64.StdEncoding.EncodeToString(data)
		b.WriteString("@font-face{font-family:'")
		b.WriteString(f.family)
		b.WriteString("';font-style:normal;font-weight:")
		b.WriteString(itoa(f.weight))
		b.WriteString(";src:url(data:font/woff2;base64,")
		b.WriteString(enc)
		b.WriteString(") format('woff2');}\n")
	}
	return template.CSS(b.String())
}

func itoa(i int) string {
	if i == 700 {
		return "700"
	}
	return "400"
}

var paperTemplate = template.Must(
	template.New("paper").Parse(mustRead("assets/paper.tmpl.html")),
)

func mustRead(name string) string {
	b, err := assets.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// templateData is the model passed to the HTML template.
type templateData struct {
	FontCSS template.CSS
	Doc     domain.PaperDocument
}

// buildHTML renders the document into a self-contained HTML string.
func buildHTML(doc domain.PaperDocument) (string, error) {
	var sb strings.Builder
	if err := paperTemplate.Execute(&sb, templateData{FontCSS: builtFontCSS, Doc: doc}); err != nil {
		return "", err
	}
	return sb.String(), nil
}
