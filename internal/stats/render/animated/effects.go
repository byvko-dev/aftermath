package animated

import (
	"image"
	"math"
)

// An element is one moving part of the card. damage reports the pixels that
// may differ between two instants, which drives both what a frame redraws
// and the sub-rectangle the encoder stores.
type element interface {
	damage(t0, t1 float64) image.Rectangle
	draw(w *worker, dst *image.RGBA, clip image.Rectangle, t float64)
}

func progress(t, start, dur float64) float64 {
	return math.Max(0, math.Min(1, (t-start)/dur))
}

// quant snaps t to a slower update rate; 0 keeps every frame.
func quant(t, rate float64) float64 {
	if rate <= 0 {
		return t
	}
	return math.Floor(t*rate+1e-6) / rate
}

func easeOutExpo(x float64) float64 {
	if x >= 1 {
		return 1
	}
	return 1 - math.Pow(2, -10*x)
}

func easeOutCubic(x float64) float64 { return 1 - math.Pow(1-x, 3) }

// timed elements change only while their animation runs.
type timed struct{ start, dur float64 }

func (tm timed) changes(t0, t1 float64) bool {
	return t1 >= tm.start && t0 <= tm.start+tm.dur
}

// countUp draws a number rolling from zero to its final value.
type countUp struct {
	timed
	rate   float64 // updates per second
	reveal *wipe   // hidden until this wipe uncovers it
	n      number
	wt     weight
	size   float64
	x, y   int // baseline anchor
	al     align
	color  rgb
	box    image.Rectangle
}

func (c *countUp) damage(t0, t1 float64) image.Rectangle {
	if c.n.Numeric && c.changes(t0, t1) && quant(t0, c.rate) != quant(t1, c.rate) {
		return c.box
	}
	return image.Rectangle{}
}

func (c *countUp) draw(w *worker, dst *image.RGBA, clip image.Rectangle, t float64) {
	if !c.box.Overlaps(clip) {
		return
	}
	if c.reveal != nil {
		clip.Max.X = min(clip.Max.X, c.reveal.edge(t))
		if clip.Empty() {
			return
		}
	}
	p := easeOutExpo(progress(quant(t, c.rate), c.start, c.dur))
	drawText(dst, clip, w.faceW(c.wt, c.size), c.n.at(p), c.x, c.y, c.al, c.color.nrgba(1))
}

// bar fills a rounded track from the left, with a bright head while moving.
type bar struct {
	timed
	rate  float64
	r     image.Rectangle
	frac  float64
	color rgb
}

func (b *bar) damage(t0, t1 float64) image.Rectangle {
	if b.changes(t0, t1) && quant(t0, b.rate) != quant(t1, b.rate) {
		return b.r.Inset(-int(float64(b.r.Dy()) * 2))
	}
	return image.Rectangle{}
}

func (b *bar) draw(w *worker, dst *image.RGBA, clip image.Rectangle, t float64) {
	p := easeOutCubic(progress(quant(t, b.rate), b.start, b.dur))
	fill := b.r
	fill.Max.X = b.r.Min.X + int(math.Round(float64(b.r.Dx())*b.frac*p))
	if fill.Dx() <= 0 {
		return
	}
	rad := float64(b.r.Dy()) / 2
	fillRounded(dst, clip, fill, rad, b.color, rgb{b.color.r * 0.7, b.color.g * 0.7, b.color.b * 0.7}, 1, 1)
	if p > 0 && p < 1 {
		glow(dst, clip, float64(fill.Max.X), float64(fill.Min.Y)+rad, rad*5, b.color, 0.9*(1-p))
	}
}

// pulse is a soft light behind the hero number: a flash when it lands in the
// intro, a slow breathing glow in the loop.
type pulse struct {
	cx, cy, radius float64
	color          rgb
	land           float64 // intro: when the number lands
	loop           bool
	period         float64
}

func (p *pulse) box() image.Rectangle {
	return image.Rect(int(p.cx-p.radius), int(p.cy-p.radius), int(p.cx+p.radius)+1, int(p.cy+p.radius)+1)
}

func (p *pulse) strength(t float64) float64 {
	if p.loop {
		return 0.22 + 0.12*math.Sin(2*math.Pi*t/p.period)
	}
	if t < p.land {
		return 0
	}
	return 0.55 * math.Exp(-(t-p.land)*4) * math.Max(0, 1-(t-p.land)/1.2)
}

func (p *pulse) damage(t0, t1 float64) image.Rectangle {
	if p.strength(t0) != p.strength(t1) {
		return p.box()
	}
	return image.Rectangle{}
}

func (p *pulse) draw(w *worker, dst *image.RGBA, clip image.Rectangle, t float64) {
	if s := p.strength(t); s > 0 {
		glow(dst, clip, p.cx, p.cy, p.radius, p.color, s)
	}
}

// sweep is a diagonal band of light that crosses every glass panel.
type sweep struct {
	timed
	vertical bool // move down instead of across
	w, h     int
	width    float64 // band half-width
	slope    float64 // x shift per row
	strength float64
	mask     []uint8
	clip     image.Rectangle // limits the light to one area when set
}

func (s *sweep) center(t float64) (float64, bool) {
	p := (t - s.start) / s.dur
	if p < 0 || p > 1 {
		return 0, false
	}
	p = 0.5 - 0.5*math.Cos(math.Pi*p) // ease in and out
	along, across := s.dims()
	origin := 0.0
	if !s.clip.Empty() { // cross the clip area in the full duration
		along, across = s.clip.Dx(), s.clip.Dy()
		origin = float64(s.clip.Min.X) + float64(s.clip.Min.Y)*s.slope
		if s.vertical {
			along, across = across, along
			origin = float64(s.clip.Min.Y) + float64(s.clip.Min.X)*s.slope
		}
	}
	span := float64(along) + float64(across)*s.slope + 2*s.width
	return origin - s.width + p*span, true
}

// dims returns the canvas length along the motion and across it.
func (s *sweep) dims() (int, int) {
	if s.vertical {
		return s.h, s.w
	}
	return s.w, s.h
}

func (s *sweep) band(c float64) image.Rectangle {
	_, across := s.dims()
	lo, hi := int(c-s.width-float64(across)*s.slope)-1, int(c+s.width)+2
	area := image.Rect(0, 0, s.w, s.h)
	if !s.clip.Empty() {
		area = s.clip
	}
	if s.vertical {
		return image.Rect(0, lo, s.w, hi).Intersect(area)
	}
	return image.Rect(lo, 0, hi, s.h).Intersect(area)
}

func (s *sweep) damage(t0, t1 float64) image.Rectangle {
	var r image.Rectangle
	if c, ok := s.center(t0); ok {
		r = r.Union(s.band(c))
	}
	if c, ok := s.center(t1); ok {
		r = r.Union(s.band(c))
	}
	return r
}

func (s *sweep) draw(w *worker, dst *image.RGBA, clip image.Rectangle, t float64) {
	c, ok := s.center(t)
	if !ok {
		return
	}
	area := s.band(c).Intersect(clip)
	for y := area.Min.Y; y < area.Max.Y; y++ {
		row := s.mask[y*s.w:]
		for x := area.Min.X; x < area.Max.X; x++ {
			m := row[x]
			if m == 0 {
				continue
			}
			u := float64(x) + float64(y)*s.slope - c
			if s.vertical {
				u = float64(y) + float64(x)*s.slope - c
			}
			d := math.Abs(u) / s.width
			if d >= 1 {
				continue
			}
			f := (1 - d) * (1 - d)
			if d < 0.12 { // thin bright core
				f += 0.6 * (1 - d/0.12)
			}
			addLight(dst, x, y, rgb{255, 255, 255}, s.strength*f*float64(m)/255)
		}
	}
}

// wipe uncovers a pre-drawn layer from left to right with a bright edge.
type wipe struct {
	timed
	layer *image.RGBA // drawn at its own bounds
	color rgb
	slide bool // slide the whole layer in from the right instead
}

func (w *wipe) edge(t float64) int {
	r := w.layer.Rect
	if w.slide {
		if progress(t, w.start, w.dur) < 1 {
			return r.Min.X
		}
		return r.Max.X
	}
	return r.Min.X + int(math.Round(easeOutCubic(progress(t, w.start, w.dur))*float64(r.Dx())))
}

func (w *wipe) damage(t0, t1 float64) image.Rectangle {
	if w.changes(t0, t1) {
		return w.layer.Rect.Inset(-4)
	}
	return image.Rectangle{}
}

func (w *wipe) draw(_ *worker, dst *image.RGBA, clip image.Rectangle, t float64) {
	area := w.layer.Rect.Intersect(clip)
	shift := 0
	e := w.edge(t)
	if w.slide {
		p := easeOutCubic(progress(t, w.start, w.dur))
		shift = int(math.Round((1 - p) * float64(w.layer.Rect.Dx())))
		area.Min.X = max(area.Min.X, w.layer.Rect.Min.X+shift)
	} else {
		area.Max.X = min(area.Max.X, e)
	}
	for y := area.Min.Y; y < area.Max.Y; y++ {
		src := w.layer.Pix[w.layer.PixOffset(area.Min.X-shift, y):]
		d := dst.Pix[dst.PixOffset(area.Min.X, y):]
		for i := 0; i < area.Dx()*4; i += 4 {
			ia := 255 - uint32(src[i+3])
			d[i] = uint8(uint32(src[i]) + uint32(d[i])*ia/255)
			d[i+1] = uint8(uint32(src[i+1]) + uint32(d[i+1])*ia/255)
			d[i+2] = uint8(uint32(src[i+2]) + uint32(d[i+2])*ia/255)
		}
	}
	if p := progress(t, w.start, w.dur); p > 0 && p < 1 && !w.slide {
		r := w.layer.Rect
		for y := r.Min.Y; y < r.Max.Y; y += 3 {
			glow(dst, clip, float64(e), float64(y), 6, w.color, 0.5*(1-p))
		}
	}
}
