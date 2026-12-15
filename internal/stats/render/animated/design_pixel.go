package animated

import (
	"image"
	"math"
	"strings"
	"sync"

	rc "github.com/cufee/aftermath/internal/render/common"
	pc "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
)

// buildPixel draws the card as Terraria-style pixel art: a night sky with a
// tank rolling over the hills, and inventory-blue panels over dirt. The art
// is drawn at a quarter of the output size and scaled up with hard edges;
// frames are diffed at art resolution, so damage is exact.
func buildPixel(b *builder, v view) {
	const k = 4 // output units per art pixel
	aw := int(math.Max(160, b.o.width(1000)) / k)
	p := &pixelArt{v: v, aw: aw, scale: max(1, int(math.Round(k*b.s))), intro: b.o.Mode == ModeIntro,
		period: b.period, rate: b.o.stepRate(), introEnd: 2.2}
	p.layout()
	b.scene.w, b.scene.h = p.aw*p.scale, p.ah*p.scale
	b.scene.align = 4 * p.scale // keep each art pixel on whole codec blocks
	b.finish()
	p.static = p.drawStatic()
	b.elems = append(b.elems, p)
}

type pixelNum struct {
	n          number
	x, y, size int
	al         align
	c          rgb
	start      float64
}

type pixelArt struct {
	v              view
	aw, ah, scale  int
	intro          bool
	period, rate   float64
	introEnd       float64
	skyH           int
	static         *image.RGBA // panels and labels over the dirt, sky left transparent
	nums           []pixelNum
	pops           []pixelNum // floating "+value" popups when numbers land
	sparkX, sparkY int
	panels         []image.Rectangle
	labels         []func(dst *image.RGBA)
	stars          [][3]int
	pool           sync.Pool
	wn8c           rgb
}

var (
	pxPanel   = rgb{52, 70, 140}
	pxBorder  = rgb{120, 150, 230}
	pxOutline = rgb{16, 20, 44}
	pxShadow  = rgb{10, 10, 18}
	pxText    = rgb{250, 250, 250}
	pxMuted   = rgb{170, 185, 230}
	pxGold    = rgb{255, 214, 70}
)

func (p *pixelArt) layout() {
	v := p.v
	aw := p.aw
	p.skyH = 46
	y := p.skyH + 4
	wn8, _ := find(v.Overview, pc.TagWN8)
	p.wn8c = wn8Color(wn8.N.Value)
	countDur := 0.9
	order := 0
	next := func() float64 { order++; return 0.15 + 0.04*float64(order) }

	label := func(s string, x, y int, al align, c rgb) {
		p.labels = append(p.labels, func(dst *image.RGBA) { pixelText(dst, s, x, y, 1, al, c, pxShadow) })
	}
	num := func(n number, x, y, size int, al align, c rgb, start float64) {
		p.nums = append(p.nums, pixelNum{n, x, y, size, al, c, start})
	}

	// overview and stats side by side, or stacked when narrow
	half := (aw - 12) / 2
	stacked := aw < 220
	ovW := half
	if stacked {
		ovW = aw - 8
	}
	ov := image.Rect(4, y, 4+ovW, y+60)
	p.panels = append(p.panels, ov)
	label("WN8", ov.Min.X+6, ov.Min.Y+6, alignLeft, pxMuted)
	num(wn8.N, ov.Min.X+6, ov.Min.Y+18, 2, alignLeft, p.wn8c, 0.1)
	label(rc.GetWN8TierName(float32(wn8.N.Value)), ov.Min.X+6, ov.Min.Y+40, alignLeft, p.wn8c)
	p.sparkX, p.sparkY = ov.Min.X+6+pixelWidth(wn8.N.Final, 2)/2, ov.Min.Y+25
	p.pops = append(p.pops, pixelNum{n: number{Final: "+" + wn8.N.Final}, x: p.sparkX, y: ov.Min.Y + 10, al: alignCenter, c: pxGold, start: 0.1 + countDur})

	st := image.Rect(ov.Max.X+4, y, aw-4, y+60)
	if stacked {
		y += 64
		st = image.Rect(4, y, aw-4, y+60)
	}
	p.panels = append(p.panels, st)
	ovs := without(v.Overview, pc.TagWN8)
	for i, s := range ovs[:min(4, len(ovs))] {
		ly := st.Min.Y + 6 + i*13
		label(strings.ToUpper(s.Label), st.Min.X+6, ly, alignLeft, pxMuted)
		num(s.N, st.Max.X-6, ly, 1, alignRight, pxText, next())
	}
	y = st.Max.Y + 4

	if v.hasRating() {
		r := image.Rect(4, y, aw-4, y+20)
		p.panels = append(p.panels, r)
		rr, _ := find(v.Rating, pc.TagRankedRating)
		label("RATING", r.Min.X+6, r.Min.Y+7, alignLeft, pxMuted)
		num(rr.N, r.Min.X+48, r.Min.Y+7, 1, alignLeft, pxText, next())
		label(rc.GetRatingTierName(float32(rr.N.Value)), r.Min.X+80, r.Min.Y+7, alignLeft, ratingColor(rr.N.Value))
		if wr, ok := find(v.Rating, pc.TagWinrate); ok && aw >= 220 {
			num(wr.N, r.Max.X-6, r.Min.Y+7, 1, alignRight, pxText, next())
		}
		y = r.Max.Y + 4
	}

	tanks := v.Tanks[:min(10, len(v.Tanks))]
	if len(tanks) > 0 {
		r := image.Rect(4, y, aw-4, y+20+len(tanks)*13)
		p.panels = append(p.panels, r)
		// columns from the right: WN8, damage, winrate, battles if it fits
		cols := []struct {
			tag   pc.Tag
			label string
			w     int
		}{{pc.TagWN8, "WN8", 26}, {pc.TagAvgDamage, "DMG", 28}, {pc.TagWinrate, "WR", 38}, {pc.TagBattles, "BTL", 22}}
		if aw < 230 {
			cols = cols[:3]
		}
		right := r.Max.X - 6
		nameMax := right
		edges := make([]int, len(cols))
		for i, c := range cols {
			edges[i] = right
			label(c.label, right, r.Min.Y+5, alignRight, pxMuted)
			right -= c.w + 6
			nameMax = right
		}
		label("TANK", r.Min.X+6, r.Min.Y+5, alignLeft, pxMuted)
		for i, t := range tanks {
			ry := r.Min.Y + 17 + i*13
			name := strings.TrimSpace(t.Tier + " " + t.Name)
			for pixelWidth(name, 1) > nameMax-(r.Min.X+6)-4 && len(name) > 1 {
				name = name[:len(name)-1]
			}
			label(name, r.Min.X+6, ry, alignLeft, pxText)
			start := next()
			for ci, c := range cols {
				s := t.get(c.tag)
				col := pxText
				if c.tag == pc.TagWN8 {
					col = wn8Color(s.N.Value)
				} else if tr := s.trend(); tr > 0 {
					col = rgb{120, 240, 120}
				} else if tr < 0 {
					col = rgb{255, 120, 110}
				}
				num(s.N, edges[ci], ry, 1, alignRight, col, start)
			}
		}
		y = r.Max.Y + 4
	}
	if len(tanks) <= 4 {
		for _, h := range v.Highlights[:min(3, len(v.Highlights))] {
			r := image.Rect(4, y, aw-4, y+20)
			p.panels = append(p.panels, r)
			hw := h.get(pc.TagWN8)
			label(strings.ToUpper(h.Label), r.Min.X+6, r.Min.Y+7, alignLeft, pxGold)
			num(hw.N, r.Max.X-6, r.Min.Y+7, 1, alignRight, wn8Color(hw.N.Value), next())
			y = r.Max.Y + 4
		}
	}
	p.ah = y + 4

	// stars at fixed spots, each with its own twinkle phase
	seed := uint32(7)
	for range aw / 8 {
		seed = seed*1664525 + 1013904223
		x := int(seed>>8) % aw
		seed = seed*1664525 + 1013904223
		y := int(seed>>8) % (p.skyH - 22)
		seed = seed*1664525 + 1013904223
		p.stars = append(p.stars, [3]int{x, y, int(seed>>8) % 100})
	}
}

// drawStatic draws the dirt, panels and labels once per request.
func (p *pixelArt) drawStatic() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, p.aw, p.ah))
	for y := p.skyH; y < p.ah; y++ {
		for x := 0; x < p.aw; x++ {
			c := rgb{58, 38, 26}
			h := (uint32(x/3)*73856093 ^ uint32(y/3)*19349663) % 23
			switch {
			case h == 0:
				c = rgb{88, 88, 96} // stone
			case h < 4:
				c = rgb{70, 46, 32}
			}
			set(img, x, y, c)
		}
	}
	for _, r := range p.panels {
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				c := pxPanel
				switch {
				case x == r.Min.X || x == r.Max.X-1 || y == r.Min.Y || y == r.Max.Y-1:
					c = pxOutline
				case x == r.Min.X+1 || x == r.Max.X-2 || y == r.Min.Y+1 || y == r.Max.Y-2:
					c = pxBorder
				}
				set(img, x, y, c)
			}
		}
	}
	for _, l := range p.labels {
		l(img)
	}
	return img
}

func set(img *image.RGBA, x, y int, c rgb) {
	if (image.Point{x, y}).In(img.Rect) {
		i := img.PixOffset(x, y)
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = uint8(c.r), uint8(c.g), uint8(c.b), 255
	}
}

// clock maps frame time to scene time; the intro settles at introEnd.
func (p *pixelArt) clock(t float64) float64 {
	if p.intro {
		return math.Min(t, p.introEnd)
	}
	return t
}

// art draws the frame at time t into dst at art resolution.
func (p *pixelArt) art(dst *image.RGBA, t float64) {
	t = p.clock(t)
	ph := t / p.period
	if p.intro {
		ph = t / p.introEnd * 0.5
	}
	// sky gradient
	for y := 0; y < p.skyH; y++ {
		f := float64(y) / float64(p.skyH)
		c := rgb{12 + 30*f, 16 + 30*f, 50 + 60*f}
		for x := 0; x < p.aw; x++ {
			set(dst, x, y, c)
		}
	}
	for _, s := range p.stars {
		tw := math.Sin(2*math.Pi*(ph*2+float64(s[2])/100)) > 0.3
		c := rgb{140, 150, 200}
		if tw {
			c = rgb{255, 255, 230}
			set(dst, s[0]-1, s[1], rgb{90, 100, 160})
			set(dst, s[0]+1, s[1], rgb{90, 100, 160})
		}
		set(dst, s[0], s[1], c)
	}
	// moon
	mx, my := p.aw-30, 8
	for y := -5; y <= 5; y++ {
		for x := -5; x <= 5; x++ {
			if x*x+y*y <= 25 && (x-2)*(x-2)+(y+1)*(y+1) > 16 {
				set(dst, mx+x, my+y, rgb{250, 240, 200})
			}
		}
	}
	// drifting clouds, a whole number of laps per period
	for i := range 3 {
		cx := int(math.Mod(float64(i)*float64(p.aw)/3+ph*float64(p.aw+40), float64(p.aw+40))) - 20
		cy := 10 + i*7
		for y := -3; y <= 3; y++ {
			for x := -10; x <= 10; x++ {
				if float64(x*x)/100+float64(y*y)/9 <= 1 {
					set(dst, cx+x, cy+y, rgb{70, 80, 130})
				}
			}
		}
	}
	// hills and grass
	for x := 0; x < p.aw; x++ {
		hill := p.skyH - 14 + int(4*math.Sin(float64(x)/13)+3*math.Sin(float64(x)/7+1))
		for y := hill; y < p.skyH-6; y++ {
			set(dst, x, y, rgb{30, 60, 50})
		}
		for y := p.skyH - 6; y < p.skyH; y++ {
			c := rgb{60, 150, 50}
			if y > p.skyH-4 {
				c = rgb{58, 38, 26}
			}
			set(dst, x, y, c)
		}
	}
	// the tank rolls across: one lap per period, or in and parked for the intro
	tx := int(math.Mod(ph*float64(p.aw+30), float64(p.aw+30))) - 20
	if p.intro {
		tx = int(easeOutCubic(math.Min(1, t/1.6))*float64(p.aw-60)) - 20
	}
	drawTank(dst, tx, p.skyH-14, int(t*12)%2)

	// panels and labels
	for y := p.skyH; y < p.ah; y++ {
		copy(dst.Pix[dst.PixOffset(0, y):dst.PixOffset(p.aw, y)], p.static.Pix[p.static.PixOffset(0, y):p.static.PixOffset(p.aw, y)])
	}
	// names and title on the sky
	title := p.v.Nickname
	pixelText(dst, title, 6, 6, 2, alignLeft, pxText, pxShadow)
	tag := strings.ToUpper(p.v.title())
	if p.v.ClanTag != "" && p.aw >= 220 {
		tag = "[" + p.v.ClanTag + "] " + tag
	}
	pixelText(dst, tag, 7, 23, 1, alignLeft, pxGold, pxShadow)

	tq := quant(t, p.rate)
	for _, n := range p.nums {
		v := n.n.at(easeOutExpo(progress(tq, n.start, 0.9)))
		if !p.intro {
			v = n.n.Final
		}
		pixelText(dst, v, n.x, n.y, n.size, n.al, n.c, pxShadow)
	}
	if !p.intro {
		// a sparkle circles the WN8 number in the loop
		a := 2 * math.Pi * ph
		sparkle(dst, p.sparkX+int(26*math.Cos(a)), p.sparkY+int(9*math.Sin(a)), pxGold)
		return
	}
	for _, pop := range p.pops {
		f := progress(t, pop.start, 0.7)
		if f > 0 && f < 1 {
			pixelText(dst, pop.n.Final, pop.x, pop.y-int(f*10), 1, pop.al, pop.c, pxShadow)
		}
	}
	if f := progress(t, 0.9, 0.8); f > 0 && f < 1 {
		for i := range 6 {
			a := float64(i) * math.Pi / 3
			r := 6 + f*16
			sparkle(dst, p.sparkX+int(r*math.Cos(a)*1.6), p.sparkY+int(r*math.Sin(a)), pxGold)
		}
	}
}

func sparkle(dst *image.RGBA, x, y int, c rgb) {
	set(dst, x, y, rgb{255, 255, 255})
	for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		set(dst, x+d[0], y+d[1], c)
	}
}

// drawTank is a generic 20x9 pixel tank; frame toggles the tread pattern.
func drawTank(dst *image.RGBA, x, y, frame int) {
	sprite := []string{
		"..........######....",
		"....##########......",
		"...###########......",
		"..ooooooooooooooo...",
		".oooooooooooooooooo.",
		"ttttttttttttttttttt.",
		"t.t.t.t.t.t.t.t.t.t.",
		".ttttttttttttttttt..",
	}
	for row, line := range sprite {
		for col, ch := range line {
			var c rgb
			switch ch {
			case '#':
				c = rgb{110, 130, 70}
			case 'o':
				c = rgb{80, 100, 50}
			case 't':
				c = rgb{40, 40, 40}
				if row == 6 && (col+frame)%2 == 0 {
					c = rgb{90, 90, 90}
				}
			default:
				continue
			}
			set(dst, x+col, y+row, c)
		}
	}
	for i := range 6 { // barrel
		set(dst, x+14+i, y, rgb{70, 85, 45})
	}
}

func (p *pixelArt) buf() *image.RGBA {
	if b, ok := p.pool.Get().(*image.RGBA); ok {
		return b
	}
	return image.NewRGBA(image.Rect(0, 0, p.aw, p.ah))
}

func (p *pixelArt) damage(t0, t1 float64) image.Rectangle {
	a, b := p.buf(), p.buf()
	defer p.pool.Put(a)
	defer p.pool.Put(b)
	p.art(a, t0)
	p.art(b, t1)
	r := image.Rectangle{}
	for y := 0; y < p.ah; y++ {
		ra, rb := a.Pix[y*a.Stride:(y+1)*a.Stride], b.Pix[y*b.Stride:(y+1)*b.Stride]
		if string(ra) == string(rb) {
			continue
		}
		x0, x1 := 0, p.aw
		for x0 < p.aw && string(ra[x0*4:x0*4+4]) == string(rb[x0*4:x0*4+4]) {
			x0++
		}
		for x1 > x0 && string(ra[x1*4-4:x1*4]) == string(rb[x1*4-4:x1*4]) {
			x1--
		}
		r = r.Union(image.Rect(x0, y, x1, y+1))
	}
	return image.Rect(r.Min.X*p.scale, r.Min.Y*p.scale, r.Max.X*p.scale, r.Max.Y*p.scale)
}

func (p *pixelArt) draw(_ *worker, dst *image.RGBA, clip image.Rectangle, t float64) {
	a := p.buf()
	defer p.pool.Put(a)
	p.art(a, t)
	row := make([]uint8, clip.Dx()*4)
	for y := clip.Min.Y; y < clip.Max.Y; y++ {
		ay := y / p.scale
		if y == clip.Min.Y || ay != (y-1)/p.scale {
			src := a.Pix[a.PixOffset(0, ay):]
			for x := clip.Min.X; x < clip.Max.X; x++ {
				ax := x / p.scale
				copy(row[(x-clip.Min.X)*4:], src[ax*4:ax*4+4])
			}
		}
		copy(dst.Pix[dst.PixOffset(clip.Min.X, y):], row)
	}
}
