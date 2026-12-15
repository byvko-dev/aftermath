package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

type engineConfig struct {
	Binary   string   // chrome or chrome-headless-shell path
	Browsers int      // browser processes
	Tabs     int      // warm tabs per design per browser
	Designs  []string // page names served under baseURL
	BaseURL  string
	DPR      float64
	GPU      string // "metal", "vulkan", "gl", "swiftshader"
	Extra    []string
	Fit      bool // resize the viewport to the card before capture
	VW, VH   int64
	Width    int // if >0, pick each design's DPR so the image is this many pixels wide
	Layout   int // CSS layout width for fluid designs; 0 keeps each design's own width
}

type tab struct {
	ctx     context.Context
	browser int
	w, h    int64 // current viewport size
	dpr     float64
	fluid   bool // the design reflows to payload.Width; fixed designs are scaled instead
}

type engine struct {
	cfg      engineConfig
	pools    map[string]chan *tab
	cancels  []context.CancelFunc
	pids     []int
	ColdTime time.Duration
}

func gpuFlags(mode string) []chromedp.ExecAllocatorOption {
	common := []chromedp.ExecAllocatorOption{
		chromedp.Flag("enable-unsafe-webgpu", true),
		chromedp.Flag("ignore-gpu-blocklist", true),
		chromedp.Flag("enable-gpu-rasterization", true),
		chromedp.Flag("enable-zero-copy", true),
		chromedp.Flag("disable-gpu", false),
	}
	switch mode {
	case "metal":
		return append(common, chromedp.Flag("use-angle", "metal"))
	case "vulkan":
		return append(common,
			chromedp.Flag("use-angle", "vulkan"),
			chromedp.Flag("use-vulkan", "native"),
			chromedp.Flag("enable-features", "Vulkan,VulkanFromANGLE,DefaultANGLEVulkan,WebGPUService"),
		)
	case "gl":
		return append(common, chromedp.Flag("use-angle", "gl"), chromedp.Flag("use-gl", "angle"))
	case "gl-egl":
		return append(common, chromedp.Flag("use-angle", "gl-egl"), chromedp.Flag("use-gl", "angle"))
	case "swiftshader":
		return []chromedp.ExecAllocatorOption{
			chromedp.Flag("use-angle", "swiftshader"),
			chromedp.Flag("enable-unsafe-swiftshader", true),
			chromedp.Flag("enable-unsafe-webgpu", true),
		}
	}
	return common
}

func newEngine(cfg engineConfig) (*engine, error) {
	start := time.Now()
	e := &engine{cfg: cfg, pools: map[string]chan *tab{}}
	for _, d := range cfg.Designs {
		e.pools[d] = make(chan *tab, cfg.Browsers*cfg.Tabs)
	}
	for b := 0; b < cfg.Browsers; b++ {
		opts := []chromedp.ExecAllocatorOption{
			chromedp.ExecPath(cfg.Binary),
			chromedp.NoFirstRun,
			chromedp.NoDefaultBrowserCheck,
			chromedp.Headless,
			chromedp.Flag("hide-scrollbars", true),
			chromedp.Flag("mute-audio", true),
			chromedp.Flag("disable-background-timer-throttling", true),
			chromedp.Flag("disable-renderer-backgrounding", true),
			chromedp.Flag("disable-backgrounding-occluded-windows", true),
			chromedp.Flag("disable-extensions", true),
			chromedp.Flag("font-render-hinting", "none"),
			chromedp.Flag("force-color-profile", "srgb"),
			chromedp.WindowSize(1400, 2400),
		}
		opts = append(opts, gpuFlags(cfg.GPU)...)
		for _, x := range cfg.Extra {
			k, v, ok := strings.Cut(strings.TrimPrefix(x, "--"), "=")
			if ok {
				opts = append(opts, chromedp.Flag(k, v))
			} else {
				opts = append(opts, chromedp.Flag(k, true))
			}
		}
		allocCtx, cancelAlloc := chromedp.NewExecAllocator(context.Background(), opts...)
		browserCtx, cancelBrowser := chromedp.NewContext(allocCtx)
		e.cancels = append(e.cancels, cancelBrowser, cancelAlloc)
		if err := chromedp.Run(browserCtx); err != nil {
			return nil, fmt.Errorf("start browser: %w", err)
		}
		if p := chromedp.FromContext(browserCtx).Browser.Process(); p != nil {
			e.pids = append(e.pids, p.Pid)
		}
		for _, d := range cfg.Designs {
			for t := 0; t < cfg.Tabs; t++ {
				tabCtx, cancel := chromedp.NewContext(browserCtx)
				e.cancels = append(e.cancels, cancel)
				err := chromedp.Run(tabCtx,
					emulation.SetDeviceMetricsOverride(cfg.VW, cfg.VH, cfg.DPR, false),
					emulation.SetDefaultBackgroundColorOverride().WithColor(nil),
					chromedp.Navigate(pageURL(cfg.BaseURL, d)),
					chromedp.Poll(`window.ready === true`, nil, chromedp.WithPollingTimeout(20*time.Second)),
				)
				if err != nil {
					return nil, fmt.Errorf("warm %s: %w", d, err)
				}
				tb := &tab{ctx: tabCtx, browser: b, w: cfg.VW, h: cfg.VH, dpr: cfg.DPR}
				if cfg.Width > 0 {
					// Two paths to a requested width: fluid designs lay out at cfg.Layout CSS px,
					// fixed compositions keep their own width and are scaled by the DPR.
					var info struct {
						W     float64
						Fluid bool
					}
					if err := chromedp.Run(tabCtx, chromedp.Evaluate(`({W: document.getElementById('card').offsetWidth, Fluid: !!window.fluid})`, &info)); err != nil {
						return nil, err
					}
					tb.fluid = info.Fluid
					cssW := info.W
					if tb.fluid && cfg.Layout > 0 {
						cssW = float64(cfg.Layout)
					}
					tb.dpr = float64(cfg.Width) / cssW
					// Re-render once at the new scale so canvases resize before timing.
					err = chromedp.Run(tabCtx, emulation.SetDeviceMetricsOverride(cfg.VW, cfg.VH, tb.dpr, false),
						chromedp.Evaluate(fmt.Sprintf(`fetch('sample-s10.json').then(r => r.json()).then(p => window.render({...p, width: %d}))`, cfg.Layout), nil, awaitPromise))
					if err != nil {
						return nil, fmt.Errorf("rescale %s: %w", d, err)
					}
				}
				e.pools[d] <- tb
			}
		}
	}
	e.ColdTime = time.Since(start)
	return e, nil
}

type renderResult struct {
	Image      []byte
	Width      int
	Height     int
	Wait       time.Duration // waiting for a free tab
	Layout     time.Duration // render() in page: DOM, fonts, GPU draw
	Capture    time.Duration // captureScreenshot: composite + readback + encode
	Total      time.Duration
	Format     string
	Err        string
}

type rect struct {
	X, Y, W, H float64
	Err        string // a page reports GPU init failures here instead of failing
}

// render pushes stats JSON into a warm tab and captures the card element.
func (e *engine) render(ctx context.Context, design string, data payload, format string, quality int64) (renderResult, error) {
	var res renderResult
	start := time.Now()
	t := <-e.pools[design]
	defer func() { e.pools[design] <- t }()
	res.Wait = time.Since(start)
	if t.fluid && e.cfg.Layout > 0 {
		data.Width = float64(e.cfg.Layout)
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return res, err
	}

	l0 := time.Now()
	var r rect
	err = chromedp.Run(t.ctx, chromedp.Evaluate("window.render("+string(raw)+")", &r, func(p *runtime.EvaluateParams) *runtime.EvaluateParams {
		return p.WithAwaitPromise(true)
	}))
	if err != nil {
		return res, fmt.Errorf("render: %w", err)
	}
	// Shrink the viewport to the card so the compositor only draws and reads back
	// the pixels we keep. Only resize when the size changes.
	if e.cfg.Fit {
		w, h := int64(r.X+r.W), int64(r.Y+r.H)
		if w != t.w || h != t.h {
			if err := chromedp.Run(t.ctx, emulation.SetDeviceMetricsOverride(w, h, t.dpr, false)); err != nil {
				return res, err
			}
			t.w, t.h = w, h
		}
	}
	res.Layout = time.Since(l0)

	c0 := time.Now()
	shot := page.CaptureScreenshot().
		WithFormat(page.CaptureScreenshotFormat(format)).
		WithClip(&page.Viewport{X: r.X, Y: r.Y, Width: r.W, Height: r.H, Scale: 1}).
		WithOptimizeForSpeed(true).
		WithFromSurface(true)
	if format != "png" {
		shot = shot.WithQuality(quality)
	}
	err = chromedp.Run(t.ctx, chromedp.ActionFunc(func(ctx context.Context) error {
		b, err := shot.Do(ctx)
		res.Image = b
		return err
	}))
	if err != nil {
		return res, fmt.Errorf("capture: %w", err)
	}
	res.Capture = time.Since(c0)
	res.Total = time.Since(start)
	res.Width, res.Height = int(r.W*t.dpr+.5), int(r.H*t.dpr+.5)
	res.Format = format
	res.Err = r.Err
	return res, nil
}

// memoryMB sums memory of every process in each browser's tree: PSS on Linux
// (shared pages split fairly), RSS elsewhere (an upper bound).
func (e *engine) memoryMB() (total float64, perBrowser []float64) {
	out, err := exec.Command("ps", "-Ao", "pid=,ppid=,rss=").Output()
	if err != nil {
		return 0, nil
	}
	children := map[int][]int{}
	rss := map[int]float64{}
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) != 3 {
			continue
		}
		pid, _ := strconv.Atoi(f[0])
		ppid, _ := strconv.Atoi(f[1])
		kb, _ := strconv.ParseFloat(f[2], 64)
		children[ppid] = append(children[ppid], pid)
		rss[pid] = kb / 1024
		if pss, ok := linuxPSS(pid); ok {
			rss[pid] = pss
		}
	}
	for _, root := range e.pids {
		sum := 0.0
		stack := []int{root}
		for len(stack) > 0 {
			p := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			sum += rss[p]
			stack = append(stack, children[p]...)
		}
		perBrowser = append(perBrowser, sum)
		total += sum
	}
	return total, perBrowser
}

func (e *engine) close() {
	for i := len(e.cancels) - 1; i >= 0; i-- {
		e.cancels[i]()
	}
}

func awaitPromise(p *runtime.EvaluateParams) *runtime.EvaluateParams { return p.WithAwaitPromise(true) }

// pageURL maps a design spec like "glass?nofx" to its page and query.
func pageURL(base, design string) string {
	name, query, _ := strings.Cut(design, "?")
	if query != "" {
		query = "?" + query
	}
	return base + "/" + name + ".html" + query
}

func linuxPSS(pid int) (float64, bool) {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/smaps_rollup", pid))
	if err != nil {
		return 0, false
	}
	for _, line := range strings.Split(string(b), "\n") {
		if f := strings.Fields(line); len(f) >= 2 && f[0] == "Pss:" {
			kb, _ := strconv.ParseFloat(f[1], 64)
			return kb / 1024, true
		}
	}
	return 0, false
}

// thumbnail renders a design at half the configured scale as a small JPEG.
func (e *engine) thumbnail(ctx context.Context, design string, data payload) ([]byte, error) {
	t := <-e.pools[design]
	defer func() { e.pools[design] <- t }()
	var r rect
	if err := chromedp.Run(t.ctx, chromedp.Evaluate("window.render("+mustJSON(data)+")", &r, awaitPromise)); err != nil {
		return nil, err
	}
	var out []byte
	err := chromedp.Run(t.ctx, chromedp.ActionFunc(func(ctx context.Context) error {
		b, err := page.CaptureScreenshot().WithFormat(page.CaptureScreenshotFormatJpeg).WithQuality(70).
			WithClip(&page.Viewport{X: r.X, Y: r.Y, Width: r.W, Height: r.H, Scale: 0.5}).WithFromSurface(true).Do(ctx)
		out = b
		return err
	}))
	return out, err
}

// cpuSeconds is CPU time used so far by every browser tree (and on Linux, by
// the whole container via cgroup v2, which also counts this process).
func (e *engine) cpuSeconds() float64 {
	if b, err := os.ReadFile("/sys/fs/cgroup/cpu.stat"); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if f := strings.Fields(line); len(f) == 2 && f[0] == "usage_usec" {
				us, _ := strconv.ParseFloat(f[1], 64)
				return us / 1e6
			}
		}
	}
	out, err := exec.Command("ps", "-Ao", "pid=,ppid=,time=").Output()
	if err != nil {
		return 0
	}
	children := map[int][]int{}
	cpu := map[int]float64{}
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) != 3 {
			continue
		}
		pid, _ := strconv.Atoi(f[0])
		ppid, _ := strconv.Atoi(f[1])
		children[ppid] = append(children[ppid], pid)
		cpu[pid] = parseCPUTime(f[2])
	}
	total := 0.0
	for _, root := range e.pids {
		stack := []int{root}
		for len(stack) > 0 {
			p := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			total += cpu[p]
			stack = append(stack, children[p]...)
		}
	}
	return total
}

// parseCPUTime reads ps TIME values such as "1:02.35", "01:02:03" or "2-01:02:03".
func parseCPUTime(s string) float64 {
	days := 0.0
	if d, rest, ok := strings.Cut(s, "-"); ok {
		days, _ = strconv.ParseFloat(d, 64)
		s = rest
	}
	total := 0.0
	for _, part := range strings.Split(s, ":") {
		v, _ := strconv.ParseFloat(part, 64)
		total = total*60 + v
	}
	return days*86400 + total
}
