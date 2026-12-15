package animated

import (
	"image"
	"math"
	"strings"

	rc "github.com/cufee/aftermath/internal/render/common"
	pc "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

var ps2Theme = theme{
	base: rgb{4, 8, 34},
	blobs: []blob{
		{0.5, 0.0, 0.7, 0.03, 0.02, 1, 1, rgb{30, 70, 190}},
		{0.1, 0.9, 0.5, 0.04, 0.03, 1, 1, rgb{20, 40, 140}},
		{0.9, 0.6, 0.4, 0.03, 0.04, 1, 1, rgb{60, 30, 150}},
	},
	glassKeep: 120, glassAdd: [3]int32{10, 22, 60}, rim: 0.45, sheen: 0.16,
}

var (
	ps2Ice   = rgb{180, 225, 255}
	ps2Muted = rgb{120, 150, 210}
)

// buildPS2 is an early PlayStation 2 menu: chrome title with a lens flare,
// racing-game segmented stat meters, a tank list whose selection bar pulses
// and walks down the menu with a detail box that follows it, and button
// prompts along the bottom.
func buildPS2(b *builder, v view) {
	b.theme = ps2Theme
	const pad, gap, headH, footH = 24.0, 14.0, 118.0, 46.0
	full := math.Max(b.o.width(1000), 620)
	W := full - 2*pad
	tanks := v.Tanks[:min(10, len(v.Tanks))]
	narrow := W < 820 || len(tanks) == 0
	leftW := (W - gap) * 0.46
	if narrow {
		leftW = W
	}
	listX, listW := pad+leftW+gap, W-leftW-gap
	const rowH, rowGap, detailH = 42.0, 6.0, 96.0

	bodyY := pad + headH + gap
	leftH := 300.0
	// the rating and highlights stack under the status panel
	extraY := bodyY + leftH + gap
	ratingY := -1.0
	if v.hasRating() {
		ratingY = extraY
		extraY += 100 + gap
	}
	hlStart := extraY
	nHL := min(3, len(v.Highlights))
	extraY += float64(nHL) * (64 + gap)
	leftH = extraY - gap - bodyY
	listY := bodyY
	if narrow {
		listX, listW, listY = pad, W, bodyY+leftH+gap
	}
	listH := 0.0
	if len(tanks) > 0 {
		listH = float64(len(tanks))*(rowH+rowGap) + detailH
	}
	bodyH := math.Max(leftH, listH)
	if narrow {
		bodyH = leftH
		if listH > 0 {
			bodyH += gap + listH
		}
	}
	footY := bodyY + bodyH + gap
	b.scene.w, b.scene.h = b.px(full), b.px(footY+footH+pad)
	intro := b.o.Mode == ModeIntro
	const countDur = 0.9

	// header: chrome name, a flare sweeping across it, drifting cubes
	head := b.rect(pad, pad, W, headH)
	b.panel(head, 26)
	name := v.Nickname
	face := b.w.face(52 * b.s)
	nx, ny := b.px(pad+30), b.px(pad+70)
	b.later(func(dst *image.RGBA) { chromeText(dst, face, name, nx, ny) })
	sub := strings.ToUpper(v.title()) + " DATA"
	if v.ClanTag != "" {
		sub = "[" + v.ClanTag + "]  " + sub
	}
	b.text(sub, pad+32, pad+100, 17, alignLeft, ps2Ice)
	b.elems = append(b.elems, &flare{timed: timed{0.2, 1.1}, band: head, scale: b.s, loop: !intro, period: b.period})

	// status: big chrome WN8 and segmented meters
	left := b.rect(pad, bodyY, leftW, leftH)
	b.panel(left, 26)
	wn8, _ := find(v.Overview, pc.TagWN8)
	wc := wn8Color(wn8.N.Value)
	b.text("WN8", pad+28, bodyY+36, 16, alignLeft, ps2Muted)
	b.number(wn8.N, pad+26, bodyY+94, 60, alignLeft, rgb{235, 245, 255}, 0.2, countDur)
	b.text(rc.GetWN8TierName(float32(wn8.N.Value)), pad+leftW-28, bodyY+94, 18, alignRight, wc)
	meters := []struct {
		tag  pc.Tag
		frac func(float64) float64
	}{
		{pc.TagWN8, func(x float64) float64 { return x / 4000 }},
		{pc.TagWinrate, func(x float64) float64 { return x / 100 }},
		{pc.TagAvgDamage, func(x float64) float64 { return x / 4000 }},
		{pc.TagBattles, func(x float64) float64 { return math.Log10(x+1) / 4 }},
	}
	for i, m := range meters {
		s, ok := find(v.Overview, m.tag)
		if !ok {
			continue
		}
		my := bodyY + 130 + float64(i)*42
		label := strings.ToUpper(s.Label)
		if m.tag == pc.TagWN8 {
			label = "RATING"
		}
		b.text(label, pad+28, my+16, 15, alignLeft, ps2Muted)
		if m.tag != pc.TagWN8 {
			b.number(s.N, pad+leftW-28, my+18, 22, alignRight, rgb{235, 245, 255}, 0.3+0.1*float64(i), countDur)
		}
		c := ps2Ice
		if m.tag == pc.TagWN8 {
			c = wc
		}
		b.segments(b.rect(pad+28, my+26, leftW-56, 10), 20, m.frac(s.N.Value), c, 0.3+0.1*float64(i), countDur)
	}

	if ratingY >= 0 {
		rr, _ := find(v.Rating, pc.TagRankedRating)
		r := b.rect(pad, ratingY, leftW, 100)
		b.panel(r, 26)
		b.text(strings.ToUpper(v.RatingName), pad+28, ratingY+32, 15, alignLeft, ps2Muted)
		b.number(rr.N, pad+26, ratingY+80, 40, alignLeft, rgb{235, 245, 255}, 0.4, countDur)
		b.text(rc.GetRatingTierName(float32(rr.N.Value)), pad+leftW-28, ratingY+80, 18, alignRight, ratingColor(rr.N.Value))
	}
	for i, h := range v.Highlights[:nHL] {
		hy := hlStart + float64(i)*(64+gap)
		b.panel(b.rect(pad, hy, leftW, 64), 32)
		b.text(strings.ToUpper(h.Label), pad+28, hy+26, 13, alignLeft, ps2Muted)
		b.text(h.Name, pad+28, hy+50, 18, alignLeft, rgb{230, 240, 255})
		hw := h.get(pc.TagWN8)
		b.number(hw.N, pad+leftW-28, hy+44, 26, alignRight, wn8Color(hw.N.Value), 0.5+0.1*float64(i), countDur)
	}

	// menu: one pill per tank, a selection bar that walks the list
	var rows []image.Rectangle
	for i, t := range tanks {
		ry := listY + float64(i)*(rowH+rowGap)
		r := b.rect(listX, ry, listW, rowH)
		rows = append(rows, r)
		b.panel(r, rowH/2)
		tw := t.get(pc.TagWN8)
		b.text(t.Tier+"  "+t.Name, listX+44, ry+28, 19, alignLeft, rgb{230, 240, 255})
		b.text(tw.N.Final, listX+listW-24, ry+29, 22, alignRight, wn8Color(tw.N.Value))
	}
	if len(tanks) > 0 {
		dy := listY + float64(len(tanks))*(rowH+rowGap)
		detail := b.rect(listX, dy, listW, detailH-rowGap)
		b.panel(detail, 20)
		var details [][]stat
		for _, t := range tanks {
			details = append(details, without(t.Stats, pc.TagWN8))
		}
		cur := &menuCursor{rows: rows, details: details, box: detail, scale: b.s, loop: !intro, period: b.period}
		b.elems = append(b.elems, cur)
	}

	// footer: controller prompts and a blinking PRESS START
	b.panel(b.rect(pad, footY, W, footH), footH/2)
	type prompt struct {
		shape int
		c     rgb
		s     string
	}
	px := pad + 30
	for _, p := range []prompt{{0, rgb{120, 170, 255}, "SELECT"}, {1, rgb{255, 110, 140}, "BACK"}, {2, rgb{90, 230, 170}, "OPTIONS"}} {
		cx, cy, sh, col := px, footY+footH/2, p.shape, p.c
		b.later(func(dst *image.RGBA) { buttonGlyph(dst, cx*b.s, cy*b.s, 9*b.s, sh, col) })
		b.text(p.s, px+18, footY+footH/2+6, 15, alignLeft, ps2Ice)
		px += 40 + textWidthBase(b, p.s, 15)
	}
	b.elems = append(b.elems, &blinker{text: "PRESS START", x: b.px(pad + W - 30), y: b.px(footY + footH/2 + 7),
		size: 17 * b.s, color: rgb{255, 255, 255}, loop: !intro, period: b.period,
		box: image.Rect(b.px(pad+W-200), b.px(footY+8), b.px(pad+W-20), b.px(footY+footH-8))})
	b.finish()
}

// segments draws a racing-game meter of n blocks that fill one at a time.
func (b *builder) segments(r image.Rectangle, n int, frac float64, c rgb, start, dur float64) {
	frac = clamp01(frac)
	seg := &segBar{timed: timed{start, dur}, r: r, n: n, frac: frac, c: c, rate: b.o.stepRate()}
	b.later(func(dst *image.RGBA) {
		for i := range n {
			sr := seg.cell(i)
			fillRounded(dst, sr, sr, 0, rgb{40, 60, 120}, rgb{30, 45, 100}, 0.8, 0.8)
		}
		if b.o.Mode != ModeIntro {
			seg.draw(b.w, dst, dst.Rect, math.Inf(1))
		}
	})
	if b.o.Mode == ModeIntro {
		b.elems = append(b.elems, seg)
	}
}

type segBar struct {
	timed
	r    image.Rectangle
	n    int
	frac float64
	c    rgb
	rate float64
}

func (s *segBar) cell(i int) image.Rectangle {
	w := float64(s.r.Dx()) / float64(s.n)
	return image.Rect(s.r.Min.X+int(float64(i)*w), s.r.Min.Y, s.r.Min.X+int(float64(i+1)*w)-2, s.r.Max.Y)
}

func (s *segBar) lit(t float64) int {
	return int(math.Round(s.frac * easeOutCubic(progress(quant(t, s.rate), s.start, s.dur)) * float64(s.n)))
}

func (s *segBar) damage(t0, t1 float64) image.Rectangle {
	if s.lit(t0) != s.lit(t1) {
		return s.r
	}
	return image.Rectangle{}
}

func (s *segBar) draw(_ *worker, dst *image.RGBA, clip image.Rectangle, t float64) {
	for i := range s.lit(t) {
		r := s.cell(i).Intersect(clip)
		k := 0.6 + 0.4*float64(i)/float64(s.n)
		fillRounded(dst, r, s.cell(i), 0, s.c, rgb{s.c.r * k, s.c.g * k, s.c.b * k}, 1, 1)
	}
}

// chromeText fills text with a metallic gradient and a dark outline.
func chromeText(dst *image.RGBA, face font.Face, s string, x, y int) {
	w := textWidth(face, s)
	m := face.Metrics()
	asc, desc := m.Ascent.Ceil(), m.Descent.Ceil()
	r := image.Rect(x-3, y-asc-3, x+w+3, y+desc+3).Intersect(dst.Rect)
	mask := image.NewAlpha(r)
	d := font.Drawer{Dst: mask, Src: image.Opaque, Face: face, Dot: fixed.P(x, y)}
	d.DrawString(s)
	// outline: dilate the mask by two pixels and paint it dark first
	for py := r.Min.Y; py < r.Max.Y; py++ {
		for px := r.Min.X; px < r.Max.X; px++ {
			best := uint8(0)
			for oy := -2; oy <= 2; oy++ {
				for ox := -2; ox <= 2; ox++ {
					if q := (image.Point{px + ox, py + oy}); q.In(r) {
						best = max(best, mask.AlphaAt(q.X, q.Y).A)
					}
				}
			}
			if best > 0 {
				blendOver(dst, px, py, rgb{6, 12, 40}, float64(best)/255*0.9)
			}
		}
	}
	top, h := float64(y-asc), float64(asc+desc)
	stops := []struct {
		at float64
		c  rgb
	}{{0, rgb{255, 255, 255}}, {0.45, rgb{170, 210, 255}}, {0.5, rgb{40, 80, 160}}, {0.75, rgb{150, 200, 255}}, {1, rgb{255, 255, 255}}}
	for py := r.Min.Y; py < r.Max.Y; py++ {
		f := clamp01((float64(py) - top) / h)
		var c rgb
		for i := 1; i < len(stops); i++ {
			if f <= stops[i].at {
				k := (f - stops[i-1].at) / (stops[i].at - stops[i-1].at)
				a, z := stops[i-1].c, stops[i].c
				c = rgb{a.r + (z.r-a.r)*k, a.g + (z.g-a.g)*k, a.b + (z.b-a.b)*k}
				break
			}
		}
		for px := r.Min.X; px < r.Max.X; px++ {
			if a := mask.AlphaAt(px, py).A; a > 0 {
				blendOver(dst, px, py, c, float64(a)/255)
			}
		}
	}
}

// flare is a lens flare streaking across the header.
type flare struct {
	timed
	band   image.Rectangle
	scale  float64
	loop   bool
	period float64
}

func (f *flare) pos(t float64) (float64, bool) {
	start, dur := f.start, f.dur
	if f.loop {
		start, dur = 0.15*f.period, 0.4*f.period
	}
	p := progress(t, start, dur)
	if p <= 0 || p >= 1 || t > 1e8 {
		return 0, false
	}
	return float64(f.band.Min.X) + easeInOut(p)*float64(f.band.Dx()), true
}

func (f *flare) damage(t0, t1 float64) image.Rectangle {
	_, a := f.pos(t0)
	_, b := f.pos(t1)
	if a || b {
		return f.band
	}
	return image.Rectangle{}
}

func (f *flare) draw(_ *worker, dst *image.RGBA, clip image.Rectangle, t float64) {
	x, ok := f.pos(t)
	if !ok {
		return
	}
	c := f.band.Intersect(clip)
	cy := float64(f.band.Min.Y) + float64(f.band.Dy())*0.45
	// horizontal streak
	for y := c.Min.Y; y < c.Max.Y; y++ {
		dy := math.Abs(float64(y) - cy)
		if dy > 6*f.scale {
			continue
		}
		vy := 1 - dy/(6*f.scale)
		for px := c.Min.X; px < c.Max.X; px++ {
			dx := math.Abs(float64(px) - x)
			if a := vy * vy * math.Max(0, 1-dx/(260*f.scale)); a > 0 {
				addLight(dst, px, y, rgb{200, 230, 255}, 0.7*a)
			}
		}
	}
	glow(dst, c, x, cy, 40*f.scale, rgb{255, 255, 255}, 0.9)
	// ghost rings along the line to the center
	mid := float64(f.band.Min.X+f.band.Max.X) / 2
	for i, k := range []float64{0.4, 0.75, 1.3} {
		gx := x + (mid-x)*k
		glow(dst, c, gx, cy+float64(i-1)*8*f.scale, (14+float64(i)*10)*f.scale, rgb{120, 180, 255}, 0.25)
	}
}

// menuCursor walks the selection down the tank list; the detail box shows
// the selected tank.
type menuCursor struct {
	rows    []image.Rectangle
	details [][]stat
	box     image.Rectangle
	scale   float64
	loop    bool
	period  float64
}

func (m *menuCursor) sel(t float64) int {
	n := len(m.rows)
	if m.loop {
		return int(math.Floor(t/m.period*float64(n))) % n
	}
	if t > 1e8 {
		return 0
	}
	// intro: step down every 0.12 s from 0.5 s, then jump back to the top
	i := int((t - 0.5) / 0.12)
	if t < 0.5 || i >= n {
		return 0
	}
	return i
}

func (m *menuCursor) pulse(t float64) float64 {
	if !m.loop && t > 1e8 {
		return 0.3
	}
	return 0.3 + 0.12*math.Sin(2*math.Pi*t*math.Round(m.period*1.5)/m.period)
}

func (m *menuCursor) damage(t0, t1 float64) image.Rectangle {
	s0, s1 := m.sel(t0), m.sel(t1)
	r := image.Rectangle{}
	if s0 != s1 {
		r = m.rows[s0].Union(m.rows[s1]).Union(m.box)
	}
	if m.pulse(t0) != m.pulse(t1) {
		r = r.Union(m.rows[s1])
	}
	return r
}

func (m *menuCursor) draw(w *worker, dst *image.RGBA, clip image.Rectangle, t float64) {
	s := m.sel(t)
	r := m.rows[s]
	a := m.pulse(t)
	area := r.Intersect(clip)
	rad := float64(r.Dy()) / 2
	for y := area.Min.Y; y < area.Max.Y; y++ {
		v := 1 - math.Abs(float64(y-r.Min.Y)/float64(r.Dy())-0.4)*1.4
		for x := area.Min.X; x < area.Max.X; x++ {
			if cov := roundedCoverage(r, rad, x, y); cov > 0 {
				addLight(dst, x, y, rgb{120, 200, 255}, a*cov*math.Max(0.2, v))
			}
		}
	}
	// arrow cursor
	cx, cy := float64(r.Min.X)+20*m.scale, float64(r.Min.Y+r.Max.Y)/2
	for y := int(cy - 8*m.scale); y <= int(cy+8*m.scale); y++ {
		for x := int(cx - 6*m.scale); x <= int(cx+8*m.scale); x++ {
			if !(image.Point{x, y}).In(clip) {
				continue
			}
			if float64(x)-cx+6*m.scale <= (8*m.scale-math.Abs(float64(y)-cy))*14/8 {
				blendOver(dst, x, y, rgb{255, 255, 255}, 0.95)
			}
		}
	}
	// detail box
	if !m.box.Overlaps(clip) {
		return
	}
	st := m.details[s]
	cw := float64(m.box.Dx()) / float64(max(1, len(st)))
	for i, x := range st {
		tx := m.box.Min.X + int(cw*(float64(i)+0.5))
		drawText(dst, clip, w.face(28*m.scale), x.N.Final, tx, m.box.Min.Y+int(44*m.scale), alignCenter, rgb{235, 245, 255}.nrgba(1))
		drawText(dst, clip, w.face(14*m.scale), strings.ToUpper(x.Label), tx, m.box.Min.Y+int(70*m.scale), alignCenter, ps2Muted.nrgba(1))
	}
}

// blinker flashes PRESS START.
type blinker struct {
	text   string
	x, y   int
	size   float64
	color  rgb
	box    image.Rectangle
	loop   bool
	period float64
}

func (b *blinker) on(t float64) bool {
	if t > 1e8 {
		return true
	}
	if b.loop {
		return math.Mod(t/b.period*math.Round(b.period), 1) < 0.6
	}
	return t > 2.0 || math.Mod(t, 0.6) < 0.36
}

func (b *blinker) damage(t0, t1 float64) image.Rectangle {
	if b.on(t0) != b.on(t1) {
		return b.box
	}
	return image.Rectangle{}
}

func (b *blinker) draw(w *worker, dst *image.RGBA, clip image.Rectangle, t float64) {
	if b.on(t) {
		drawText(dst, clip, w.face(b.size), b.text, b.x, b.y, alignRight, b.color.nrgba(1))
	}
}

// buttonGlyph draws a controller face button: 0 cross, 1 circle, 2 triangle.
func buttonGlyph(dst *image.RGBA, cx, cy, r float64, shape int, c rgb) {
	ringLine(dst, cx, cy, r, 1.6*r/9, rgb{220, 230, 255}, 0.9)
	k := r * 0.5
	switch shape {
	case 0:
		for i := -k; i <= k; i += 0.5 {
			for _, p := range [][2]float64{{cx + i, cy + i}, {cx + i, cy - i}} {
				for o := -1.0; o <= 1; o++ {
					blendOver(dst, int(p[0]+o*0.5), int(p[1]), c, 0.9)
				}
			}
		}
	case 1:
		ringLine(dst, cx, cy, k, 1.8*r/9, c, 1)
	case 2:
		for i := 0.0; i <= 1; i += 0.02 {
			for _, e := range [][4]float64{{0, -k, -k, k * 0.8}, {0, -k, k, k * 0.8}, {-k, k * 0.8, k, k * 0.8}} {
				x := e[0] + (e[2]-e[0])*i
				y := e[1] + (e[3]-e[1])*i
				blendOver(dst, int(cx+x), int(cy+y), c, 1)
				blendOver(dst, int(cx+x)+1, int(cy+y), c, 0.6)
			}
		}
	}
}
