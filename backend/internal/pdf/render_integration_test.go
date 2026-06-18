package pdf

import (
	"bytes"
	"context"
	"os"
	"testing"
	"time"

	"github.com/akshay/obe-backend/internal/domain"
)

// chromePath resolves a browser for the integration test, or skips.
func chromePath(t *testing.T) string {
	if p := os.Getenv("CHROME_PATH"); p != "" {
		return p
	}
	for _, p := range []string{"/usr/bin/chromium", "/usr/bin/chromium-browser", "/usr/bin/google-chrome"} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	t.Skip("no chromium binary available; skipping render integration test")
	return ""
}

func sampleDoc() domain.PaperDocument {
	return domain.PaperDocument{
		Title:           "ಸಂಕಲನಾತ್ಮಕ ಮೌಲ್ಯಮಾಪನ",
		InstitutionName: "ವಂಜರಕಟ್ಟೆ ಸರ್ಕಾರಿ ಪ್ರೌಢ ಶಾಲೆ",
		Subject:         "ವಿಷಯ: MATHEMATICS",
		Grade:           "ತರಗತಿ: Class 10",
		TimeLabel:       "ಸಮಯ: 1 ಗಂಟೆ",
		MarksLabel:      "ಅಂಕಗಳು: 25",
		Language:        "kn",
		BloomSummary:    "Bloom: [Understanding: 3]",
		Sections: []domain.PaperSection{
			{Roman: "I", Title: "ಬಹು ಆಯ್ಕೆ ಪ್ರಶ್ನೆಗಳು", MarksLabel: "2x1=2", Items: []domain.PaperItem{
				{Number: 1, Text: "ಒಂದು ರೇಖೀಯ ಸಮೀಕರಣದ ಘಾತಾಂಕವು ___________ ಆಗಿರುತ್ತದೆ."},
				{Number: 2, Text: "√144 ರ ಮೌಲ್ಯ ಎಷ್ಟು?"},
			}},
			{Roman: "II", Title: "लघु उत्तरीय प्रश्न (Hindi)", MarksLabel: "1x2=2", Items: []domain.PaperItem{
				{Number: 3, Text: "द्विघात समीकरण x² − 5x + 6 = 0 के मूल ज्ञात कीजिए।"},
			}},
		},
	}
}

func TestChromiumRenderAndEncrypt(t *testing.T) {
	path := chromePath(t)
	r := NewChromiumRenderer(path)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	raw, err := r.Render(ctx, sampleDoc())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !bytes.HasPrefix(raw, []byte("%PDF")) {
		t.Fatalf("output is not a PDF (prefix %q)", raw[:min(8, len(raw))])
	}
	if len(raw) < 5000 {
		t.Fatalf("suspiciously small PDF: %d bytes", len(raw))
	}

	enc := NewEncryptor()
	protected, err := enc.Protect(raw, "teacher2024", "principal-admin-2024")
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	if !bytes.HasPrefix(protected, []byte("%PDF")) {
		t.Fatalf("encrypted output is not a PDF")
	}

	// Persist for visual inspection when an output dir is provided.
	if out := os.Getenv("PDF_TEST_OUT"); out != "" {
		_ = os.WriteFile(out+"/go_paper.pdf", raw, 0o644)
		_ = os.WriteFile(out+"/go_paper_protected.pdf", protected, 0o644)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
