// Command animated-proto renders animated session cards from the static test
// stats and reports end-to-end timings, including encoding.
package main

import (
	"bytes"
	"cmp"
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/cufee/aftermath/internal/localization"
	"github.com/cufee/aftermath/internal/render/assets"
	rc "github.com/cufee/aftermath/internal/render/common"
	render "github.com/cufee/aftermath/internal/render/v1"
	common "github.com/cufee/aftermath/internal/stats/client/common"
	client "github.com/cufee/aftermath/internal/stats/client/v2"
	"github.com/cufee/aftermath/internal/stats/prepare/session/v1"
	"github.com/cufee/aftermath/internal/stats/render/animated"
	"github.com/cufee/aftermath/tests"
	"golang.org/x/text/language"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	scale := flag.Float64("scale", 1.0, "pixels per layout unit")
	width := flag.Float64("width", 0, "layout width in units (0 = the design's default)")
	fps := flag.Int("fps", 30, "frames per second")
	poster := flag.Float64("poster", 0.8, "intro: seconds the finished card shows before the count-up")
	step := flag.Int("step", 15, "updates per second for numbers and bars (0 = every frame)")
	seconds := flag.Float64("seconds", 2.3, "duration")
	mode := flag.String("mode", "intro", "intro or loop")
	design := flag.String("design", "glass", "glass or tower")
	view := flag.String("view", "session", "session or career")
	tanks := flag.Int("tanks", 10, "tanks in the session, 0 to 10")
	backdrop := flag.Bool("backdrop", false, "animate the backdrop")
	bgfps := flag.Int("bgfps", 0, "backdrop updates per second (0 = every frame)")
	format := flag.String("format", "webp", "webp, gif, avif-svt, avif-aom, avif-vaapi, mp4-vt")
	quality := flag.Float64("q", 80, "WebP quality")
	method := flag.Int("method", 0, "WebP method")
	iters := flag.Int("iters", 30, "warm iterations")
	workers := flag.Int("workers", 0, "worker goroutines (default GOMAXPROCS)")
	out := flag.String("out", "", "write the last output to this file")
	root := flag.String("root", ".", "repository root with static/")
	prof := flag.String("cpuprofile", "", "write a CPU profile of the warm iterations")
	flag.Parse()

	processStart := time.Now()
	static := os.DirFS(*root)
	must(assets.LoadAssets(static, "static"))
	must(render.InitLoadedAssets())
	must(rc.InitLoadedAssets())
	must(localization.LoadAssets(static, "static/localization"))
	fontData, _ := assets.GetLoadedFontFace("default")
	assetsTime := time.Since(processStart)

	ctx := context.Background()
	prepStart := time.Now()
	in := cardsFor(ctx, animated.ViewKind(*view), *tanks)
	prepTime := time.Since(prepStart)

	opts := animated.Options{Design: animated.Design(*design), Width: *width, Scale: *scale, FPS: *fps, Seconds: *seconds, Mode: animated.Mode(*mode),
		Backdrop: *backdrop, BackdropFPS: *bgfps, Quality: float32(*quality), Method: *method, StepFPS: *step, PosterSeconds: *poster, Format: animated.FormatWebP}
	switch {
	case *format == "gif":
		opts.Format = animated.FormatGIF
	case *format != "webp":
		opts.Format = animated.FormatRaw
	}

	newStart := time.Now()
	r, err := animated.NewRenderer(fontData, *workers)
	must(err)
	newTime := time.Since(newStart)

	var cpuTimes []time.Duration
	cpuNow := func() time.Duration {
		var ru, ch syscall.Rusage
		syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
		syscall.Getrusage(syscall.RUSAGE_CHILDREN, &ch) // ffmpeg
		return time.Duration(ru.Utime.Nano() + ru.Stime.Nano() + ch.Utime.Nano() + ch.Stime.Nano())
	}
	run := func() ([]byte, *animated.Result, time.Duration) {
		cpu0 := cpuNow()
		defer func() { cpuTimes = append(cpuTimes, cpuNow()-cpu0) }()
		start := time.Now()
		res, err := r.Render(in, opts)
		must(err)
		data := res.Data
		if opts.Format == animated.FormatRaw {
			data = external(*format, res, *fps)
		}
		return data, res, time.Since(start)
	}

	_, _, cold := run()
	if *prof != "" {
		f, err := os.Create(*prof)
		must(err)
		must(pprof.StartCPUProfile(f))
		defer pprof.StopCPUProfile()
	}
	var times []time.Duration
	var data []byte
	var res *animated.Result
	for range *iters {
		var d time.Duration
		data, res, d = run()
		times = append(times, d)
	}
	slices.Sort(times)
	cpuTimes = cpuTimes[1:] // drop the cold run
	slices.Sort(cpuTimes)
	pct := func(p float64) time.Duration { return times[min(len(times)-1, int(float64(len(times))*p))] }
	ms := func(d time.Duration) string { return fmt.Sprintf("%.1f", float64(d.Microseconds())/1000) }

	fmt.Printf("design=%s view=%s tanks=%d format=%s mode=%s backdrop=%v poster=%.1fs %dx%d fps=%d seconds=%.2f rendered=%d emitted=%d dirty=%.1f%% workers=%d cpus=%d\n",
		*design, *view, *tanks, *format, *mode, *backdrop, *poster, res.Width, res.Height, *fps, *seconds, res.Rendered, res.Emitted,
		100*float64(res.DirtyPixels)/float64(res.Width*res.Height*res.Rendered), cmp.Or(*workers, runtime.GOMAXPROCS(0)), runtime.NumCPU())
	fmt.Printf("p50=%sms p95=%sms max=%sms bytes=%d (%.0f KiB)\n", ms(pct(0.5)), ms(pct(0.95)), ms(times[len(times)-1]), len(data), float64(len(data))/1024)
	fmt.Printf("cpu per animation: p50=%sms p95=%sms\n", ms(cpuTimes[len(cpuTimes)/2]), ms(cpuTimes[min(len(cpuTimes)-1, int(float64(len(cpuTimes))*0.95))]))
	fmt.Printf("cold: assets=%sms prepare(cards)=%sms renderer=%sms first=%sms\n", ms(assetsTime), ms(prepTime), ms(newTime), ms(cold))
	var parts []string
	for _, k := range []string{"layout", "base", "palette", "frames", "mux"} {
		if v, ok := res.Timings[k]; ok {
			parts = append(parts, k+"="+ms(v))
		}
	}
	fmt.Println("last run stages(ms):", strings.Join(parts, " "))
	if *out != "" {
		must(os.MkdirAll(filepath.Dir(*out), 0o755))
		must(os.WriteFile(*out, data, 0o644))
	}
}

// external pipes raw frames into ffmpeg; process start-up is part of the cost.
func external(format string, res *animated.Result, fps int) []byte {
	// unchanged frames were merged; repeat them so a constant-rate encoder sees real time
	var pre, args []string
	switch format {
	case "avif-svt":
		args = []string{"-c:v", "libsvtav1", "-preset", "12", "-crf", "35", "-pix_fmt", "yuv420p", "-f", "avif"}
	case "avif-aom":
		args = []string{"-c:v", "libaom-av1", "-cpu-used", "8", "-usage", "realtime", "-crf", "35", "-pix_fmt", "yuv420p", "-f", "avif"}
	case "avif-vaapi":
		pre = []string{"-vaapi_device", "/dev/dri/renderD128"}
		args = []string{"-vf", "format=nv12,hwupload", "-c:v", "av1_vaapi", "-f", "avif"}
	case "mp4-vaapi":
		pre = []string{"-vaapi_device", "/dev/dri/renderD128"}
		args = []string{"-vf", "format=nv12,hwupload", "-c:v", "h264_vaapi", "-movflags", "frag_keyframe+empty_moov", "-f", "mp4"}
	case "mp4-vt":
		args = []string{"-c:v", "h264_videotoolbox", "-b:v", "4M", "-pix_fmt", "yuv420p", "-movflags", "frag_keyframe+empty_moov", "-f", "mp4"}
	default:
		panic("unknown format " + format)
	}
	ff := os.Getenv("FFMPEG")
	if ff == "" {
		ff = "ffmpeg"
	}
	in := append([]string{"-hide_banner", "-loglevel", "error"}, pre...)
	in = append(in, "-f", "rawvideo", "-pix_fmt", "rgba",
		"-s", fmt.Sprintf("%dx%d", res.Width, res.Height), "-r", fmt.Sprint(fps), "-i", "pipe:0")
	// the AVIF muxer needs a seekable output
	tmp, err := os.CreateTemp("", "anim-*")
	must(err)
	tmp.Close()
	defer os.Remove(tmp.Name())
	cmd := exec.Command(ff, append(append(in, args...), "-y", tmp.Name())...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	w, err := cmd.StdinPipe()
	must(err)
	must(cmd.Start())
	frameMS := 1000 / fps
	for i, f := range res.Frames {
		for n := 0; n < max(1, res.Delays[i]/frameMS); n++ {
			w.Write(f.Pix)
		}
	}
	w.Close()
	if err := cmd.Wait(); err != nil {
		panic(fmt.Sprint(err, stderr.String()))
	}
	data, err := os.ReadFile(tmp.Name())
	must(err)
	return data
}

// cardsFor prepares cards from the static test stats. The session holds the
// first n of the mock's ten tanks; the career view shows the most played.
func cardsFor(ctx context.Context, kind animated.ViewKind, n int) animated.Input {
	db := tests.StaticTestingDatabase()
	stats := client.NewClient(tests.StaticTestingFetch(), db, nil, language.English)
	ids := []string{"-"} // no tanks
	if n > 0 {
		ids = nil
		for i := range n {
			ids = append(ids, fmt.Sprint(i))
		}
	}
	req := []common.RequestOption{common.WithWN8()}
	filter := req
	if n < 10 { // the mock has ten tanks, and only an unfiltered request has rating battles
		filter = append(req, common.WithVehicleIDs(ids...))
	}
	_, meta, err := stats.SessionCards(ctx, tests.DefaultAccountNA, time.Now(), filter...)
	must(err)
	sess, career := meta.Stats["session"], meta.Stats["career"]
	if kind == animated.ViewCareer {
		sess = career
	}
	var vids []string
	for id := range sess.RegularBattles.Vehicles {
		vids = append(vids, id)
	}
	glossary, err := db.GetVehicles(ctx, vids)
	must(err)
	printer, err := localization.NewPrinterWithFallback("stats", language.English, language.English)
	must(err)
	// prepared without a vehicle filter so a single tank still gets its row
	cards, err := session.NewCards(sess, career, glossary, common.RequestOptions(req).Options().PrepareOpts(printer, language.English)...)
	must(err)
	if kind == animated.ViewCareer && len(cards.Unrated.Vehicles) > n {
		cards.Unrated.Vehicles = cards.Unrated.Vehicles[:n]
	}
	acc := sess.Account
	return animated.Input{Kind: kind, Nickname: acc.Nickname, ClanTag: acc.ClanTag, Realm: strings.ToUpper(string(acc.Realm)), Cards: cards}
}
