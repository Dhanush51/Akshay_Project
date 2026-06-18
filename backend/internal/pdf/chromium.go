package pdf

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/akshay/obe-backend/internal/domain"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

// ChromiumRenderer renders a PaperDocument to PDF using headless Chromium,
// which provides HarfBuzz-quality complex-script shaping for Kannada/Hindi.
// It implements domain.PDFRenderer.
type ChromiumRenderer struct {
	execPath string
	timeout  time.Duration
}

// NewChromiumRenderer builds a renderer. An empty execPath lets chromedp
// auto-detect the browser binary.
func NewChromiumRenderer(execPath string) *ChromiumRenderer {
	return &ChromiumRenderer{execPath: execPath, timeout: 45 * time.Second}
}

// Render produces PDF bytes for the document.
func (r *ChromiumRenderer) Render(ctx context.Context, doc domain.PaperDocument) ([]byte, error) {
	html, err := buildHTML(doc)
	if err != nil {
		return nil, fmt.Errorf("build html: %w", err)
	}

	// Write to a temp file and navigate via file:// — avoids data-URL size
	// limits and keeps all assets (fonts are inlined) self-contained.
	tmp, err := os.CreateTemp("", "paper-*.html")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(html); err != nil {
		tmp.Close()
		return nil, err
	}
	tmp.Close()

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.NoSandbox,
		chromedp.DisableGPU,
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("font-render-hinting", "none"),
	)
	if r.execPath != "" {
		opts = append(opts, chromedp.ExecPath(r.execPath))
	}

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx, opts...)
	defer cancelAlloc()
	browserCtx, cancelBrowser := chromedp.NewContext(allocCtx)
	defer cancelBrowser()
	runCtx, cancelRun := context.WithTimeout(browserCtx, r.timeout)
	defer cancelRun()

	fileURL := "file://" + filepath.ToSlash(tmp.Name())
	var pdfBytes []byte
	err = chromedp.Run(runCtx,
		chromedp.Navigate(fileURL),
		// Block until embedded webfonts have loaded so the first paint is shaped.
		chromedp.ActionFunc(func(ctx context.Context) error {
			var ready bool
			return chromedp.Evaluate(`document.fonts.ready.then(() => true)`, &ready,
				func(p *runtime.EvaluateParams) *runtime.EvaluateParams { return p.WithAwaitPromise(true) },
			).Do(ctx)
		}),
		chromedp.ActionFunc(func(ctx context.Context) error {
			var err error
			pdfBytes, _, err = page.PrintToPDF().
				WithPrintBackground(true).
				WithPreferCSSPageSize(true).
				Do(ctx)
			return err
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("chromium render: %w", err)
	}
	return pdfBytes, nil
}
