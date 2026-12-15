package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

// previews screenshots each rendered card inside web/discord.html, a mock
// Discord message, at phone and desktop size, so a review sees the card at the
// size people see it. Images are read from outDir through the /out/ route.
func previews(e *engine, base, outDir string, files []string) error {
	ctx, cancel := chromedp.NewContext(e.anyTab())
	defer cancel()
	for _, f := range files {
		for _, mode := range []struct {
			name string
			w    int64
		}{{"phone", 390}, {"desktop", 640}} {
			var shot []byte
			err := chromedp.Run(ctx,
				emulation.SetDeviceMetricsOverride(mode.w, 900, 2, mode.name == "phone"),
				chromedp.Navigate(fmt.Sprintf("%s/discord.html?mode=%s&img=/out/%s", base, mode.name, f)),
				chromedp.Poll(`window.ready === true`, nil),
				chromedp.ActionFunc(func(ctx context.Context) error {
					var h float64
					if err := chromedp.Evaluate(`document.body.scrollHeight`, &h).Do(ctx); err != nil {
						return err
					}
					b, err := page.CaptureScreenshot().WithFormat(page.CaptureScreenshotFormatJpeg).WithQuality(88).
						WithClip(&page.Viewport{Width: float64(mode.w), Height: h, Scale: 1}).Do(ctx)
					shot = b
					return err
				}),
			)
			if err != nil {
				return err
			}
			name := filepath.Join(outDir, "preview", fmt.Sprintf("%s.%s.jpg", f[:len(f)-len(filepath.Ext(f))], mode.name))
			if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(name, shot, 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

// anyTab returns some warm tab's context to derive a new tab from.
func (e *engine) anyTab() context.Context {
	for _, pool := range e.pools {
		t := <-pool
		pool <- t
		return t.ctx
	}
	return context.Background()
}
