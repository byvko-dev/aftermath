package animated

import (
	_ "embed"
	"errors"
	"image"
	"math"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
)

type Mode string

const (
	// ModeIntro plays once: numbers count up, bars and the ring fill, light
	// sweeps across the glass, then the card holds on its final frame.
	ModeIntro Mode = "intro"
	// ModeLoop repeats seamlessly with final numbers on every frame.
	ModeLoop Mode = "loop"
)

type Format string

const (
	FormatWebP Format = "webp"
	FormatGIF  Format = "gif"
	FormatRaw  Format = "raw" // full frames for an external encoder
)

type Design string

const (
	DesignGlass Design = "glass" // frosted glass dashboard over an aurora
	DesignTower Design = "tower" // F1 timing tower
	DesignStory Design = "story" // Spotify Wrapped style beats
	DesignPixel Design = "pixel" // Terraria style pixel art
	DesignHUD   Design = "hud"   // Battlefield 3/4 style HUD
	DesignPS2   Design = "ps2"   // early PlayStation 2 menu
)

type Options struct {
	Design   Design
	Scale    float64 // pixels per layout unit
	Width    float64 // layout width in units; 0 uses the design's default
	FPS      int
	Seconds  float64
	Mode     Mode
	Backdrop bool // animate the aurora behind the glass
	// BackdropFPS steps the backdrop at a lower rate than FPS; frames in
	// between redraw only the effects. 0 moves it on every frame.
	BackdropFPS int
	Format      Format
	Quality     float32 // WebP quality
	Method      int     // WebP method 0..6
	// PosterSeconds holds the finished card before the intro plays.
	PosterSeconds float64
	// StepFPS is how often numbers and bars update. Below FPS, frames in
	// between only redraw the hero effects, which keeps them cheap to encode.
	StepFPS int
}

func (o Options) width(def float64) float64 {
	if o.Width > 0 {
		return o.Width
	}
	return def
}

func (o Options) stepRate() float64 { return float64(o.StepFPS) }

func (sc *scene) bgRate() float64 {
	if sc.o.BackdropFPS > 0 && sc.o.BackdropFPS < sc.o.FPS {
		return float64(sc.o.BackdropFPS)
	}
	return 0
}

type Result struct {
	Data          []byte
	Width, Height int
	Rendered      int // frames rendered
	Emitted       int // frames in the file after merging unchanged frames
	DirtyPixels   int // pixels encoded across all frames
	Frames        []*image.RGBA
	Delays        []int // ms, FormatRaw only
	Timings       map[string]time.Duration
}

// Renderer keeps warm state between requests: parsed font and one worker per
// core, each with its own frame buffer and font faces.
type Renderer struct {
	workers []*worker
}

// weight picks one of the Roboto cuts. Medium is the production default font;
// the rest ship with this package.
type weight int

const (
	wMedium weight = iota
	wRegular
	wBold
	wBlack
	wCond    // condensed bold, for names that run out of room
	wCondReg // condensed regular
	numWeights
)

//go:embed fonts/Roboto-Regular.ttf
var robotoRegular []byte

//go:embed fonts/Roboto-Bold.ttf
var robotoBold []byte

//go:embed fonts/Roboto-Black.ttf
var robotoBlack []byte

//go:embed fonts/RobotoCondensed-Bold.ttf
var robotoCondBold []byte

//go:embed fonts/RobotoCondensed-Regular.ttf
var robotoCond []byte

type faceKey struct {
	wt   weight
	size float64
}

type worker struct {
	fonts []*truetype.Font
	faces map[faceKey]font.Face
	buf   *image.RGBA
}

func (w *worker) face(size float64) font.Face { return w.faceW(wMedium, size) }

func (w *worker) faceW(wt weight, size float64) font.Face {
	k := faceKey{wt, size}
	f, ok := w.faces[k]
	if !ok {
		f = truetype.NewFace(w.fonts[wt], &truetype.Options{Size: size, Hinting: font.HintingNone})
		w.faces[k] = f
	}
	return f
}

func NewRenderer(fontData []byte, workers int) (*Renderer, error) {
	fonts := make([]*truetype.Font, numWeights)
	for i, data := range [][]byte{fontData, robotoRegular, robotoBold, robotoBlack, robotoCondBold, robotoCond} {
		f, err := truetype.Parse(data)
		if err != nil {
			return nil, err
		}
		fonts[i] = f
	}
	if workers <= 0 {
		workers = runtime.GOMAXPROCS(0)
	}
	r := &Renderer{}
	for range workers {
		r.workers = append(r.workers, &worker{fonts: fonts, faces: map[faceKey]font.Face{}})
	}
	return r, nil
}

// parallel runs fn(worker, i) for i in [0, n) across the worker pool.
func (r *Renderer) parallel(n int, fn func(w *worker, i int) error) error {
	var next atomic.Int64
	var wg sync.WaitGroup
	var firstErr error
	var once sync.Once
	for _, w := range r.workers {
		wg.Add(1)
		go func(w *worker) {
			defer wg.Done()
			for {
				i := int(next.Add(1)) - 1
				if i >= n {
					return
				}
				if err := fn(w, i); err != nil {
					once.Do(func() { firstErr = err })
					return
				}
			}
		}(w)
	}
	wg.Wait()
	return firstErr
}

type encoded struct {
	rect  image.Rectangle
	data  []byte
	frame *image.RGBA
}

func (r *Renderer) Render(in Input, o Options) (*Result, error) {
	if o.FPS <= 0 || o.Seconds <= 0 || o.Scale <= 0 {
		return nil, errors.New("invalid options")
	}
	timings := map[string]time.Duration{}
	start := time.Now()
	sc := r.build(in, o)
	timings["layout"] = time.Since(start)

	mark := time.Now()
	if !o.Backdrop {
		// the static part of every frame, composed once
		sc.base = getRGBA(sc.w, sc.h)
		field := sc.field(0)
		rows := 16
		r.parallel((sc.h+rows-1)/rows, func(w *worker, i int) error {
			sc.compose(sc.base, image.Rect(0, i*rows, sc.w, min(sc.h, (i+1)*rows)), field)
			return nil
		})
	}
	timings["base"] = time.Since(mark)

	// in the intro, a poster of the finished card comes first, so a paused
	// or not-yet-hovered image still shows the whole session
	poster := 0.0
	if o.Mode == ModeIntro {
		poster = o.PosterSeconds
	}
	n := int(math.Round((o.Seconds + poster) * float64(o.FPS)))
	const final = 1e9 // a time after every animation has settled
	inPoster := func(f int) bool { return float64(f)/float64(o.FPS) < poster }
	at := func(f int) float64 {
		if inPoster(f) {
			return final
		}
		return float64(f)/float64(o.FPS) - poster
	}
	full := image.Rect(0, 0, sc.w, sc.h)

	var pal *gifPalette
	if o.Format == FormatGIF {
		mark = time.Now()
		w := r.workers[0]
		w.ensure(sc.w, sc.h)
		settled := at(n - 1)
		if o.Mode == ModeIntro {
			settled = final
		}
		sc.renderFrame(w, full, settled)
		pal = buildGIFPalette(w.buf)
		timings["palette"] = time.Since(mark)
	}

	mark = time.Now()
	out := make([]encoded, n)
	var dirty atomic.Int64
	err := r.parallel(n, func(w *worker, f int) error {
		w.ensure(sc.w, sc.h)
		rect := full
		bgMoved := o.Backdrop && quant(at(f-1), sc.bgRate()) != quant(at(f), sc.bgRate())
		if f > 0 && !bgMoved && inPoster(f-1) == inPoster(f) && o.Format != FormatRaw {
			rect = image.Rectangle{}
			for _, e := range sc.elems {
				rect = rect.Union(e.damage(at(f-1), at(f)).Intersect(full))
			}
			if rect.Empty() {
				return nil // identical to the previous frame
			}
		}
		if a := sc.align; a > 1 {
			rect = image.Rect(rect.Min.X/a*a, rect.Min.Y/a*a, (rect.Max.X+a-1)/a*a, (rect.Max.Y+a-1)/a*a).Intersect(full)
		}
		if o.Format == FormatWebP {
			// ANMF offsets are stored halved
			rect.Min.X &^= 1
			rect.Min.Y &^= 1
		}
		sc.renderFrame(w, rect, at(f))
		dirty.Add(int64(rect.Dx() * rect.Dy()))
		switch o.Format {
		case FormatWebP:
			chunk, err := encodeWebPRect(w.buf, rect, o.Quality, o.Method)
			if err != nil {
				return err
			}
			out[f] = encoded{rect: rect, data: chunk}
		case FormatGIF:
			out[f] = encoded{rect: rect, data: encodeGIFRect(w.buf, rect, pal, 0)}
		case FormatRaw:
			fr := image.NewRGBA(full)
			copy(fr.Pix, w.buf.Pix)
			out[f] = encoded{rect: rect, frame: fr}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	timings["frames"] = time.Since(mark)

	mark = time.Now()
	res := &Result{Width: sc.w, Height: sc.h, Rendered: n, DirtyPixels: int(dirty.Load()), Timings: timings}
	loops := 0
	if o.Mode == ModeIntro {
		loops = 1
	}
	// frame f lasts until f+1; unchanged frames extend the previous one
	unit := 1000.0
	if o.Format == FormatGIF {
		unit = 100
	}
	edge := func(f int) int { return int(math.Round(float64(f) * unit / float64(o.FPS))) }
	type kept struct {
		e   encoded
		dur int
	}
	var frames []kept
	for f, e := range out {
		d := edge(f+1) - edge(f)
		if e.data == nil && e.frame == nil {
			frames[len(frames)-1].dur += d
			continue
		}
		frames = append(frames, kept{e, d})
	}
	res.Emitted = len(frames)
	switch o.Format {
	case FormatWebP:
		var wf []webpFrame
		for _, k := range frames {
			wf = append(wf, webpFrame{rect: k.e.rect, duration: k.dur, chunk: k.e.data})
		}
		res.Data = muxAnimatedWebP(sc.w, sc.h, loops, wf)
	case FormatGIF:
		var gf [][]byte
		for _, k := range frames {
			b := k.e.data
			b[4], b[5] = byte(k.dur), byte(k.dur>>8) // patch the delay into the GCE
			gf = append(gf, b)
		}
		res.Data = muxGIF(sc.w, sc.h, loops, pal, gf)
	case FormatRaw:
		for _, k := range frames {
			res.Frames = append(res.Frames, k.e.frame)
			res.Delays = append(res.Delays, k.dur)
		}
	}
	timings["mux"] = time.Since(mark)
	putRGBA(sc.overlay)
	if sc.base != nil {
		putRGBA(sc.base)
	}
	timings["total"] = time.Since(start)
	return res, nil
}

var rgbaPool sync.Pool

// getRGBA returns a frame-sized buffer; callers overwrite every pixel.
func getRGBA(w, h int) *image.RGBA {
	if v, ok := rgbaPool.Get().(*image.RGBA); ok && v.Rect.Dx() == w && v.Rect.Dy() == h {
		return v
	}
	return image.NewRGBA(image.Rect(0, 0, w, h))
}

func putRGBA(img *image.RGBA) { rgbaPool.Put(img) }

func (w *worker) ensure(width, height int) {
	if w.buf == nil || w.buf.Rect.Dx() != width || w.buf.Rect.Dy() != height {
		w.buf = image.NewRGBA(image.Rect(0, 0, width, height))
	}
}

// renderFrame draws the frame at time t, but only inside rect.
func (sc *scene) renderFrame(w *worker, rect image.Rectangle, t float64) {
	if sc.base != nil {
		copyRect(w.buf, sc.base, rect)
	} else {
		sc.compose(w.buf, rect, sc.field(quant(t, sc.bgRate())))
	}
	for _, e := range sc.elems {
		e.draw(w, w.buf, rect, t)
	}
}
