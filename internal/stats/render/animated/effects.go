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
	drawText(dst, clip, w.face(c.size), c.n.at(p), c.x, c.y, c.al, c.color.nrgba(1))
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

// gauge is the ring around the hero rating: it fills like the bars in the
// intro, and in the loop a comet of light orbits it.
type gauge struct {
	timed
	cx, cy, radius, thick float64
	frac                  float64
	color                 rgb
	loop                  bool
	period                float64
}

func (g *gauge) box() image.Rectangle {
	e := g.radius + g.thick*3
	return image.Rect(int(g.cx-e), int(g.cy-e), int(g.cx+e)+1, int(g.cy+e)+1)
}

func (g *gauge) damage(t0, t1 float64) image.Rectangle {
	if g.loop || g.changes(t0, t1) {
		return g.box()
	}
	return image.Rectangle{}
}

func (g *gauge) draw(w *worker, dst *image.RGBA, clip image.Rectangle, t float64) {
	area := g.box().Intersect(clip)
	if area.Empty() {
		return
	}
	end := 2 * math.Pi * g.frac
	if !g.loop {
		end *= easeOutCubic(progress(t, g.start, g.dur))
	}
	head := 2 * math.Pi * math.Mod(t/g.period, 1)
	half := g.thick / 2
	for y := area.Min.Y; y < area.Max.Y; y++ {
		dy := float64(y) + 0.5 - g.cy
		for x := area.Min.X; x < area.Max.X; x++ {
			dx := float64(x) + 0.5 - g.cx
			d := math.Sqrt(dx*dx + dy*dy)
			radial := half - math.Abs(d-g.radius) + 0.5
			if radial <= -g.thick*2 {
				continue
			}
			ang := math.Atan2(dx, -dy)
			if ang < 0 {
				ang += 2 * math.Pi
			}
			if !g.loop && radial > 0 && end > 0 {
				cov := math.Min(1, radial) * math.Max(0, math.Min(1, (end-ang)*d+0.5))
				if cov > 0 {
					k := 0.55 + 0.45*ang/(2*math.Pi)
					blendOver(dst, x, y, rgb{g.color.r * k, g.color.g * k, g.color.b * k}, cov)
				}
			}
			if g.loop {
				// light trailing behind the orbiting head, plus a halo around the ring
				behind := math.Mod(head-ang+4*math.Pi, 2*math.Pi)
				trail := math.Max(0, 1-behind/1.4)
				halo := math.Max(0, 1-math.Abs(d-g.radius)/(g.thick*2))
				if a := trail * trail * halo * halo; a > 0 {
					addLight(dst, x, y, rgb{255, 255, 255}, 0.75*a)
				}
			}
		}
	}
	if !g.loop && end > 0 && end < 2*math.Pi*g.frac {
		hx, hy := g.cx+g.radius*math.Sin(end), g.cy-g.radius*math.Cos(end)
		glow(dst, clip, hx, hy, g.thick*3, g.color, 0.9)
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

// sparks fly off the hero ring, leaving the number in the middle readable.
// Each one advances a whole number of cycles per period, so loops are seamless.
type sparks struct {
	area           image.Rectangle // clip, usually the hero panel
	cx, cy, radius float64
	color          rgb
	period         float64
	from, to       float64 // active window; equal means always on
	particles      []spark
}

type spark struct{ angle, phase, speed, size, travel, swirl float64 }

func newSparks(area image.Rectangle, cx, cy, radius float64, color rgb, scale, period float64, n int) *sparks {
	e := &sparks{area: area, cx: cx, cy: cy, radius: radius, color: color, period: period}
	seed := uint32(2166136261)
	rnd := func() float64 {
		seed ^= seed << 13
		seed ^= seed >> 17
		seed ^= seed << 5
		return float64(seed%10000) / 10000
	}
	for range n {
		e.particles = append(e.particles, spark{
			angle:  rnd() * 2 * math.Pi,
			phase:  rnd(),
			speed:  float64(1 + int(rnd()*2)),
			size:   (1.2 + rnd()*2.2) * scale,
			travel: (14 + rnd()*34) * scale,
			swirl:  0.15 + rnd()*0.35,
		})
	}
	return e
}

func (e *sparks) envelope(t float64) float64 {
	if e.from == e.to {
		return 1
	}
	return progress(t, e.from, 0.15) * (1 - progress(t, e.to-0.4, 0.4))
}

func (e *sparks) damage(t0, t1 float64) image.Rectangle {
	if e.envelope(t0) > 0 || e.envelope(t1) > 0 {
		return e.area
	}
	return image.Rectangle{}
}

func (e *sparks) draw(w *worker, dst *image.RGBA, clip image.Rectangle, t float64) {
	env := e.envelope(t)
	if env <= 0 {
		return
	}
	c := e.area.Intersect(clip)
	for _, p := range e.particles {
		ph := math.Mod(p.phase+p.speed*t/e.period, 1)
		ang := p.angle + p.swirl*ph
		r := e.radius + ph*p.travel
		x := e.cx + r*math.Sin(ang)
		y := e.cy - r*math.Cos(ang) - ph*p.travel*0.4
		a := math.Sin(math.Pi*math.Sqrt(ph)) * env
		glow(dst, c, x, y, p.size*3.5, e.color, 0.8*a)
		glow(dst, c, x, y, p.size*1.2, rgb{255, 255, 255}, 0.9*a)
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
}

func (s *sweep) center(t float64) (float64, bool) {
	p := (t - s.start) / s.dur
	if p < 0 || p > 1 {
		return 0, false
	}
	p = 0.5 - 0.5*math.Cos(math.Pi*p) // ease in and out
	along, across := s.dims()
	span := float64(along) + float64(across)*s.slope + 2*s.width
	return -s.width + p*span, true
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
	if s.vertical {
		return image.Rect(0, lo, s.w, hi).Intersect(image.Rect(0, 0, s.w, s.h))
	}
	return image.Rect(lo, 0, hi, s.h).Intersect(image.Rect(0, 0, s.w, s.h))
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
