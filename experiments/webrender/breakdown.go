package main

import (
	"context"
	"fmt"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

// breakdown interleaves capture variants on one warm tab, so a busy machine
// adds the same noise to each: frame only (1x1 clip, nothing to encode),
// then full-size JPEG, PNG and WebP.
func breakdown(e *engine, design string, p payload, n int) {
	variants := []struct {
		name   string
		format string
		tiny   bool
	}{{"frame-only", "jpeg", true}, {"jpeg q90", "jpeg", false}, {"png", "png", false}, {"webp q90", "webp", false}}
	lat := make([][]time.Duration, len(variants))
	sizes := make([]int, len(variants))
	t := <-e.pools[design]
	defer func() { e.pools[design] <- t }()
	for i := 0; i < n; i++ {
		for vi, v := range variants {
			p.Frame = float64(i * 41 % 3000)
			var r rect
			start := time.Now()
			check(chromedp.Run(t.ctx, chromedp.Evaluate("window.render("+mustJSON(p)+")", &r, awaitPromise)))
			clip := &page.Viewport{X: r.X, Y: r.Y, Width: r.W, Height: r.H, Scale: 1}
			if v.tiny {
				clip.Width, clip.Height = 1, 1
			}
			shot := page.CaptureScreenshot().WithFormat(page.CaptureScreenshotFormat(v.format)).WithClip(clip).WithOptimizeForSpeed(true).WithFromSurface(true)
			if v.format != "png" {
				shot = shot.WithQuality(90)
			}
			check(chromedp.Run(t.ctx, chromedp.ActionFunc(func(ctx context.Context) error {
				b, err := shot.Do(ctx)
				sizes[vi] = len(b)
				return err
			})))
			lat[vi] = append(lat[vi], time.Since(start))
		}
	}
	fmt.Printf("\nbreakdown %s (%d rounds, interleaved)\n%-11s %9s %9s %8s\n", design, n, "variant", "p50", "p95", "KB")
	for vi, v := range variants {
		fmt.Printf("%-11s %9v %9v %8.0f\n", v.name, pct(lat[vi], 50), pct(lat[vi], 95), float64(sizes[vi])/1024)
	}
}
