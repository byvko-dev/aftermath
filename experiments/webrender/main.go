// Command webrender renders Aftermath session stat cards with a warm headless
// Chromium pool and measures stats-in to encoded-image-out latency.
package main

import (
	"context"
	"encoding/base64"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/rs/zerolog"
)

func main() {
	zerolog.SetGlobalLevel(zerolog.WarnLevel)
	root := flag.String("root", ".", "aftermath repo root (for static/ and localization)")
	web := flag.String("web", "experiments/webrender/web", "design pages directory")
	bin := flag.String("chrome", os.Getenv("CHROME_BIN"), "chromium binary")
	gpu := flag.String("gpu", "metal", "metal | vulkan | gl | swiftshader")
	designs := flag.String("designs", "terrain", "comma-separated design pages (terrain is the current design; timing, phantom, pixel, bf, ps2 and the 1200 px pages bento, ticker, pipboy, receipt, glass, holo, shader, kinetic stay runnable as earlier looks and effect stress tests)")
	browsers := flag.Int("browsers", 1, "browser processes")
	tabs := flag.Int("tabs", 1, "warm tabs per design per browser")
	dpr := flag.Float64("dpr", 2, "device pixel ratio (when -width is 0)")
	width := flag.Int("width", 1200, "output width in pixels; sets each design's DPR, 0 to use -dpr")
	layout := flag.Int("layout", 0, "CSS layout width for fluid designs (0 = design default); fixed designs are scaled to -width")
	format := flag.String("format", "webp", "png | webp | jpeg")
	quality := flag.Int64("quality", 90, "webp/jpeg quality")
	n := flag.Int("n", 60, "timed renders per design (sequential)")
	conc := flag.String("conc", "1,2,4,8", "concurrency levels for the throughput sweep, empty to skip")
	out := flag.String("out", "", "write one image per design and payload here")
	probe := flag.Bool("probe", false, "print GPU and WebGPU status and exit")
	dump := flag.Bool("dump", false, "write sample payload JSON next to the pages and exit")
	fit := flag.Bool("fit", true, "resize viewport to the card before capture")
	vw := flag.Int64("vw", 1200, "initial viewport width (CSS px)")
	vh := flag.Int64("vh", 1000, "initial viewport height (CSS px)")
	prev := flag.Bool("preview", false, "with -out: also screenshot each s10/s3/c1 card in a mock Discord message at phone and desktop size")
	bd := flag.Bool("breakdown", false, "interleaved capture-cost breakdown per design, then exit")
	emit := flag.Bool("emit", false, "print a half-size JPEG of each design as base64 between markers")
	extra := flag.String("flags", "", "extra chromium flags, comma-separated")
	flag.Parse()

	var extraFlags []string
	if *extra != "" {
		extraFlags = strings.Split(*extra, ",")
	}

	base := serve(*web, filepath.Join(*root, "static"), *out)

	if *probe {
		runProbe(*bin, *gpu, extraFlags, base)
		return
	}

	payloads, err := sessionPayloads(*root)
	check(err)
	names := payloadNames
	if *dump {
		// Sample payloads let a design page preview itself in a normal browser (?sample=full).
		for _, name := range names {
			check(os.WriteFile(filepath.Join(*web, "sample-"+name+".json"), []byte(mustJSON(payloads[name])), 0o644))
		}
		return
	}

	ds := strings.Split(*designs, ",")
	e, err := newEngine(engineConfig{Binary: *bin, Browsers: *browsers, Tabs: *tabs, Designs: ds, BaseURL: base, DPR: *dpr, GPU: *gpu, Extra: extraFlags, Fit: *fit, VW: *vw, VH: *vh, Width: *width, Layout: *layout})
	check(err)
	defer e.close()
	total, per := e.memoryMB()
	fmt.Printf("cold start: %d browser(s) x %d design(s) x %d tab(s) warm in %v; RSS %.0f MB total %v\n",
		*browsers, len(ds), *tabs, e.ColdTime.Round(time.Millisecond), total, roundAll(per))

	ctx := context.Background()
	if *bd {
		for _, d := range ds {
			_, err := e.render(ctx, d, payloads["s10"], "jpeg", 90)
			check(err)
			breakdown(e, d, payloads["s10"], *n)
		}
		return
	}
	// First render per tab compiles shaders and fills caches; do it before timing.
	for _, d := range ds {
		for _, name := range names {
			r, err := e.render(ctx, d, payloads[name], *format, *quality)
			check(err)
			if *out != "" {
				check(os.MkdirAll(*out, 0o755))
				ext := *format
				if ext == "jpeg" {
					ext = "jpg"
				}
				check(os.WriteFile(filepath.Join(*out, fmt.Sprintf("%s-%s.%s", d, name, ext)), r.Image, 0o644))
			}
			fmt.Printf("first %-8s %-6s %4dx%-4d %6.0f KB  %v %s\n", d, name, r.Width, r.Height, float64(len(r.Image))/1024, r.Total.Round(time.Millisecond), r.Err)
		}
	}

	if *prev && *out != "" {
		ext := *format
		if ext == "jpeg" {
			ext = "jpg"
		}
		var files []string
		for _, d := range ds {
			for _, name := range []string{"s10", "s3", "c1"} {
				files = append(files, fmt.Sprintf("%s-%s.%s", d, name, ext))
			}
		}
		check(previews(e, base, *out, files))
	}
	if *emit {
		for _, d := range ds {
			for _, name := range []string{"s10", "c1"} {
				b, err := e.thumbnail(ctx, d, payloads[name])
				check(err)
				fmt.Printf("BEGIN-IMAGE %s-%s.jpg\n%s\nEND-IMAGE\n", d, name, base64.StdEncoding.EncodeToString(b))
			}
		}
	}

	scale := fmt.Sprintf("DPR %.1f", *dpr)
	if *width > 0 {
		scale = fmt.Sprintf("%d px wide", *width)
	}
	fmt.Printf("\nsequential, %d renders per design, payload 's10' (10 session tanks), %s q%d, %s\n", *n, *format, *quality, scale)
	fmt.Printf("%-8s %8s %8s %8s %8s %8s %8s %8s\n", "design", "p50", "p95", "max", "layout50", "capt50", "cpu/img", "KB")
	for _, d := range ds {
		var tot, lay, cap []time.Duration
		var kb float64
		cpu0 := e.cpuSeconds()
		for i := 0; i < *n; i++ {
			p := payloads["s10"]
			p.Frame = float64(i * 37 % 3000)
			r, err := e.render(ctx, d, p, *format, *quality)
			check(err)
			tot, lay, cap = append(tot, r.Total), append(lay, r.Layout), append(cap, r.Capture)
			kb = float64(len(r.Image)) / 1024
		}
		cpuMs := (e.cpuSeconds() - cpu0) * 1000 / float64(*n)
		fmt.Printf("%-8s %8v %8v %8v %8v %8v %6.0fms %8.0f\n", d, pct(tot, 50), pct(tot, 95), pct(tot, 100), pct(lay, 50), pct(cap, 50), cpuMs, kb)
	}

	if *conc == "" {
		return
	}
	fmt.Printf("\nthroughput, all designs mixed, %d browser(s) x %d tab(s) per design\n", *browsers, *tabs)
	fmt.Printf("%-5s %8s %8s %8s %8s %8s\n", "conc", "img/s", "p50", "p95", "max", "cpu/img")
	for _, cs := range strings.Split(*conc, ",") {
		var c int
		fmt.Sscan(cs, &c)
		var mu sync.Mutex
		var lat []time.Duration
		jobs := make(chan int)
		var wg sync.WaitGroup
		cpu0 := e.cpuSeconds()
		start := time.Now()
		for w := 0; w < c; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range jobs {
					p := payloads[names[i%len(names)]]
					p.Frame = float64(i * 53 % 3000)
					r, err := e.render(ctx, ds[i%len(ds)], p, *format, *quality)
					check(err)
					mu.Lock()
					lat = append(lat, r.Total)
					mu.Unlock()
				}
			}()
		}
		count := max(40, 12*c)
		for i := 0; i < count; i++ {
			jobs <- i
		}
		close(jobs)
		wg.Wait()
		el := time.Since(start)
		fmt.Printf("%-5d %8.1f %8v %8v %8v %6.0fms\n", c, float64(count)/el.Seconds(), pct(lat, 50), pct(lat, 95), pct(lat, 100), (e.cpuSeconds()-cpu0)*1000/float64(count))
	}
	total, per = e.memoryMB()
	fmt.Printf("RSS after sweep: %.0f MB total %v\n", total, roundAll(per))
}

func serve(web, static, out string) string {
	mux := http.NewServeMux()
	if out != "" {
		mux.Handle("/out/", http.StripPrefix("/out/", http.FileServer(http.Dir(out))))
	}
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(static))))
	mux.Handle("/", http.FileServer(http.Dir(web)))
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	check(err)
	go http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "max-age=3600")
		mux.ServeHTTP(w, r)
	}))
	return "http://" + ln.Addr().String()
}

func runProbe(bin, gpu string, extra []string, base string) {
	e, err := newEngine(engineConfig{Binary: bin, Browsers: 1, Tabs: 1, Designs: []string{"probe"}, BaseURL: base, DPR: 1, GPU: gpu, Extra: extra, VW: 800, VH: 600})
	check(err)
	defer e.close()
	t := <-e.pools["probe"]
	var info string
	check(chromedp.Run(t.ctx, chromedp.Evaluate(`window.probe()`, &info, awaitPromise)))
	fmt.Println(info)
	var feat string
	check(chromedp.Run(t.ctx,
		chromedp.Navigate("chrome://gpu"),
		chromedp.Sleep(1500*time.Millisecond),
		chromedp.Evaluate(`(() => { const root = document.querySelector('info-view')?.shadowRoot; const ul = root?.querySelector('.feature-status-list'); return ul ? ul.innerText : 'no feature list' })()`, &feat),
	))
	fmt.Println("chrome://gpu feature status:\n" + feat)
}

func pct(d []time.Duration, p int) time.Duration {
	s := slices.Clone(d)
	slices.Sort(s)
	i := (len(s) - 1) * p / 100
	return s[i].Round(100 * time.Microsecond)
}

func roundAll(v []float64) []int {
	out := make([]int, len(v))
	for i, x := range v {
		out[i] = int(x)
	}
	return out
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
