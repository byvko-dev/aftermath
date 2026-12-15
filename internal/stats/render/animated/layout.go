package animated

import (
	"fmt"
	"image"
	"math"
	"sync"

	rc "github.com/cufee/aftermath/internal/render/common"
	pc "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
)

var (
	white = rgb{240, 244, 255}
	muted = rgb{150, 160, 188}
)

// scene is one request's card: static layers composed once, plus the moving
// elements drawn per frame.
type scene struct {
	w, h    int
	s       float64
	o       Options
	period  float64
	mask    []uint8     // glass coverage per pixel
	overlay *image.RGBA // static premultiplied layer above the glass
	base    *image.RGBA // backdrop + glass + overlay, when the backdrop is still
	elems   []element
}

type builder struct {
	*scene
	w      *worker
	order  int
	panels []panelSpec
	ops    []func(dst *image.RGBA) // content drawn over the cached chrome
}

type panelSpec struct {
	r      image.Rectangle
	radius float64
}

// chrome is the glass mask plus panel sheen and rims. It depends only on the
// layout, so it is cached across requests.
type chrome struct {
	mask    []uint8
	overlay *image.RGBA
}

var chromeCache sync.Map

func (b *builder) later(op func(dst *image.RGBA)) { b.ops = append(b.ops, op) }

func (b *builder) finish() {
	key := fmt.Sprint(b.scene.w, b.scene.h, b.panels)
	c, ok := chromeCache.Load(key)
	if !ok {
		ch := &chrome{mask: make([]uint8, b.scene.w*b.scene.h), overlay: image.NewRGBA(image.Rect(0, 0, b.scene.w, b.scene.h))}
		for _, p := range b.panels {
			b.drawPanel(ch, p.r, p.radius*b.s)
		}
		c, _ = chromeCache.LoadOrStore(key, ch)
	}
	ch := c.(*chrome)
	b.mask = ch.mask
	b.overlay = getRGBA(b.scene.w, b.scene.h)
	copy(b.overlay.Pix, ch.overlay.Pix)
	for _, op := range b.ops {
		op(b.overlay)
	}
}

func (b *builder) px(v float64) int { return int(math.Round(v * b.s)) }
func (b *builder) rect(x, y, w, h float64) image.Rectangle {
	return image.Rect(b.px(x), b.px(y), b.px(x+w), b.px(y+h))
}

func (b *builder) panel(r image.Rectangle, radius float64) {
	b.panels = append(b.panels, panelSpec{r, radius})
}

func (b *builder) drawPanel(ch *chrome, r image.Rectangle, rad float64) {
	w := b.scene.w
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if c := uint8(255 * roundedCoverage(r, rad, x, y)); c > ch.mask[y*w+x] {
				ch.mask[y*w+x] = c
			}
		}
	}
	// sheen at the top and a rim that catches light from above
	fillRounded(ch.overlay, r, r, rad, rgb{255, 255, 255}, rgb{255, 255, 255}, 0.08, 0)
	strokeRounded(ch.overlay, r, rad, math.Max(1, b.s), 0.30, 0.06)
}

func (b *builder) text(s string, x, y, size float64, al align, c rgb) {
	face := b.w.face(size * b.s)
	b.later(func(dst *image.RGBA) { drawText(dst, dst.Rect, face, s, b.px(x), b.px(y), al, c.nrgba(1)) })
}

// number shows a stat value: counting up in the intro, static in the loop.
func (b *builder) number(n number, x, y, size float64, al align, c rgb, start, dur float64) {
	if b.o.Mode != ModeIntro || !n.Numeric {
		b.text(n.Final, x, y, size, al, c)
		return
	}
	face := b.w.face(size * b.s)
	tw := textWidth(face, n.Final)
	x0 := b.px(x)
	switch al {
	case alignCenter:
		x0 -= tw / 2
	case alignRight:
		x0 -= tw
	}
	pad := b.px(4)
	box := image.Rect(x0-pad, b.px(y-size*0.85), x0+tw+pad, b.px(y+size*0.25))
	b.elems = append(b.elems, &countUp{timed{start, dur}, b.o.stepRate(), n, size * b.s, b.px(x), b.px(y), al, c, box})
}

func (b *builder) bar(r image.Rectangle, frac float64, c rgb, start, dur float64) {
	frac = math.Max(0, math.Min(1, frac))
	e := &bar{timed{start, dur}, b.o.stepRate(), r, frac, c}
	b.later(func(dst *image.RGBA) {
		fillRounded(dst, r, r, float64(r.Dy())/2, rgb{255, 255, 255}, rgb{255, 255, 255}, 0.10, 0.10)
		if b.o.Mode != ModeIntro {
			e.draw(b.w, dst, dst.Rect, math.Inf(1))
		}
	})
	if b.o.Mode == ModeIntro {
		b.elems = append(b.elems, e)
	}
}

// next staggers start times top to bottom.
func (b *builder) next() float64 {
	b.order++
	return 0.12 + 0.025*float64(b.order)
}

func (r *Renderer) build(in Input, o Options) *scene {
	w, h := int(math.Round(1000*o.Scale)), int(math.Round(610*o.Scale))
	n := math.Round(o.Seconds * float64(o.FPS))
	sc := &scene{w: w, h: h, s: o.Scale, o: o, period: n / float64(o.FPS)}
	b := &builder{scene: sc, w: r.workers[0]}
	intro := o.Mode == ModeIntro
	const countDur = 0.9

	// header
	hdr := b.rect(20, 20, 470, 56)
	b.panel(hdr, 16)
	x := 40.0
	if in.ClanTag != "" {
		tw := float64(textWidth(b.w.face(14*b.s), in.ClanTag))/b.s + 20
		pill := b.rect(34, 32, tw, 32)
		b.later(func(dst *image.RGBA) {
			fillRounded(dst, pill, pill, 16*b.s, rgb{255, 255, 255}, rgb{255, 255, 255}, 0.12, 0.08)
		})
		b.text(in.ClanTag, 34+tw/2, 53, 14, alignCenter, muted)
		x = 34 + tw + 14
	}
	b.text(in.Nickname, x, 56, 22, alignLeft, white)
	b.text(in.Realm+" · Session", 474, 54, 13, alignRight, muted)

	// hero: WN8 ring and the regular battles overview
	hero := b.rect(20, 88, 470, 232)
	b.panel(hero, 22)
	unrated := overviewStats(in.Cards.Unrated.Overview)
	wn8, _ := find(unrated, pc.TagWN8)
	wc := wn8Color(wn8.N.Value)
	cx, cy, rad := 140.0, 204.0, 86.0
	track := &gauge{cx: cx * b.s, cy: cy * b.s, radius: rad * b.s, thick: 9 * b.s, frac: 1, color: rgb{44, 50, 70}}
	b.later(func(dst *image.RGBA) { track.draw(b.w, dst, dst.Rect, math.Inf(1)) })
	ring := &gauge{timed: timed{0.1, countDur + 0.1}, cx: cx * b.s, cy: cy * b.s, radius: rad * b.s, thick: 9 * b.s,
		frac: math.Min(1, wn8.N.Value/4000), color: wc, period: sc.period}
	if intro {
		b.elems = append(b.elems, ring)
	} else {
		b.later(func(dst *image.RGBA) { ring.draw(b.w, dst, dst.Rect, math.Inf(1)) })
		b.elems = append(b.elems, &gauge{cx: ring.cx, cy: ring.cy, radius: ring.radius, thick: ring.thick, loop: true, period: sc.period})
	}
	b.text("WN8", cx, cy-32, 13, alignCenter, muted)
	b.number(wn8.N, cx, cy+14, 42, alignCenter, white, 0.1, countDur+0.1)
	b.text(rc.GetWN8TierName(float32(wn8.N.Value)), cx, cy+40, 13, alignCenter, wc)

	tiles := without(unrated, pc.TagWN8)
	for i, st := range tiles[:min(4, len(tiles))] {
		tx := 316.0 + float64(i%2)*112
		ty := 88 + 92 + float64(i/2)*96
		start := b.next()
		b.number(st.N, tx, ty, 30, alignCenter, white, start, countDur)
		b.text(st.Label, tx, ty+22, 13, alignCenter, muted)
		if st.Tag == pc.TagWinrate {
			b.bar(b.rect(tx-38, ty+31, 76, 4), st.N.Value/100, rgb{120, 220, 160}, start, countDur)
		}
	}

	// sparks off the ring and a glow around the hero number
	heroGlow := &pulse{cx: cx * b.s, cy: (cy + 4) * b.s, radius: 70 * b.s, color: wc, land: 0.1 + countDur*0.75, loop: !intro, period: sc.period}
	b.elems = append(b.elems, heroGlow)
	em := newSparks(b.rect(22, 90, 2*rad+80, 228), cx*b.s, cy*b.s, rad*b.s, wc, b.s, sc.period, 34)
	if intro {
		em.from, em.to = heroGlow.land-0.15, math.Min(o.Seconds-0.1, heroGlow.land+0.8)
	}
	b.elems = append(b.elems, em)

	// rating battles
	rp := b.rect(20, 332, 470, 120)
	b.panel(rp, 22)
	rating := overviewStats(in.Cards.Rating.Overview)
	rr, _ := find(rating, pc.TagRankedRating)
	rcol := ratingColor(rr.N.Value)
	b.text(in.Cards.Rating.Overview.Title, 40, 358, 13, alignLeft, muted)
	b.number(rr.N, 40, 404, 34, alignLeft, white, b.next(), countDur)
	b.text(rc.GetRatingTierName(float32(rr.N.Value)), 40, 428, 14, alignLeft, rcol)
	for i, st := range without(rating, pc.TagRankedRating) {
		if i >= 4 {
			break
		}
		tx := 235.0 + float64(i)*70
		b.number(st.N, tx, 400, 20, alignCenter, white, b.next(), countDur)
		b.text(st.Label, tx, 420, 11, alignCenter, muted)
	}

	// highlights
	for i, card := range in.Cards.Unrated.Highlights {
		if i >= 3 {
			break
		}
		hx := 20 + float64(i)*160
		b.panel(b.rect(hx, 464, 150, 126), 18)
		b.text(card.Meta, hx+14, 488, 11, alignLeft, muted)
		b.text(card.Title, hx+14, 508, 14, alignLeft, white)
		st := blockStats(card.Blocks)
		hw, _ := find(st, pc.TagWN8)
		b.number(hw.N, hx+14, 548, 26, alignLeft, wn8Color(hw.N.Value), b.next(), countDur)
		b.text("WN8", hx+136, 548, 11, alignRight, muted)
		bt, _ := find(st, pc.TagBattles)
		dm, _ := find(st, pc.TagAvgDamage)
		b.text(bt.N.Final+" battles · "+dm.N.Final+" dmg", hx+14, 574, 11, alignLeft, muted)
	}

	// vehicles
	vs := in.Cards.Unrated.Vehicles
	for i, card := range vs[:min(7, len(vs))] {
		vy := 20 + float64(i)*80
		b.panel(b.rect(506, vy, 474, 70), 18)
		b.text(card.Meta+"  "+card.Title, 524, vy+24, 15, alignLeft, white)
		st := blockStats(card.Blocks)
		vw, _ := find(st, pc.TagWN8)
		vc := wn8Color(vw.N.Value)
		start := b.next()
		for k, s := range st[:min(4, len(st))] {
			c := white
			if s.Tag == pc.TagWN8 {
				c = vc
			}
			b.number(s.N, 506+59.25*float64(2*k+1), vy+52, 20, alignCenter, c, start, countDur)
		}
		b.bar(b.rect(524, vy+61, 438, 3), vw.N.Value/4000, vc, start, countDur)
	}
	for k, l := range []string{"Battles", "Winrate", "Damage", "WN8"} {
		b.text(l, 506+59.25*float64(2*k+1), 596, 12, alignCenter, muted)
	}

	b.finish()

	// light across all the glass, drawn last so it brightens the text too
	sw := &sweep{w: w, h: h, width: 70 * b.s, slope: 0.25, strength: 0.24, mask: sc.mask}
	if intro {
		sw.timed = timed{1.5, 0.75}
	} else {
		sw.timed = timed{0.1 * sc.period, 0.45 * sc.period}
	}
	b.elems = append(b.elems, sw)
	return sc
}

// field is the aurora backdrop at low resolution, upsampled while composing.
type field struct {
	gw, gh int
	cell   float64
	rgb    []int32 // 8.8 fixed point
}

var blobs = []struct {
	x, y, r, ax, ay float64
	kx, ky          float64
	c               rgb
}{
	{0.15, 0.20, 0.45, 0.10, 0.08, 1, 1, rgb{20, 170, 160}},
	{0.80, 0.25, 0.50, 0.08, 0.10, 1, 2, rgb{110, 50, 220}},
	{0.55, 0.85, 0.55, 0.12, 0.06, 2, 1, rgb{210, 40, 130}},
	{0.30, 0.75, 0.40, 0.09, 0.09, 1, 1, rgb{30, 80, 240}},
	{0.95, 0.90, 0.35, 0.06, 0.08, 1, 1, rgb{240, 120, 40}},
}

func (sc *scene) field(t float64) *field {
	cell := 16.0
	f := &field{gw: int(float64(sc.w)/cell) + 2, gh: int(float64(sc.h)/cell) + 2, cell: cell}
	f.rgb = make([]int32, f.gw*f.gh*3)
	ph := 2 * math.Pi * t / sc.period
	aspect := float64(sc.w) / float64(sc.h)
	for gy := 0; gy < f.gh; gy++ {
		v := (float64(gy) * cell) / float64(sc.h)
		for gx := 0; gx < f.gw; gx++ {
			u := (float64(gx) * cell) / float64(sc.w)
			c := rgb{8, 10, 22}
			for i, bl := range blobs {
				bx := bl.x + bl.ax*math.Sin(ph*bl.kx+float64(i))
				by := bl.y + bl.ay*math.Cos(ph*bl.ky+float64(i)*1.7)
				dx, dy := (u-bx)*aspect, v-by
				k := math.Exp(-(dx*dx + dy*dy) / (bl.r * bl.r * 0.35))
				c.r += bl.c.r * k * 0.55
				c.g += bl.c.g * k * 0.55
				c.b += bl.c.b * k * 0.55
			}
			vig := 1 - 0.35*((u-0.5)*(u-0.5)+(v-0.5)*(v-0.5))*2
			i := (gy*f.gw + gx) * 3
			f.rgb[i] = int32(math.Min(255, c.r*vig) * 256)
			f.rgb[i+1] = int32(math.Min(255, c.g*vig) * 256)
			f.rgb[i+2] = int32(math.Min(255, c.b*vig) * 256)
		}
	}
	return f
}

// compose writes backdrop, frosted glass and the static overlay into rect.
func (sc *scene) compose(dst *image.RGBA, rect image.Rectangle, f *field) {
	inv := 1 / f.cell
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		fy := (float64(y) + 0.5) * inv
		gy := int(fy)
		wy := int32((fy - float64(gy)) * 256)
		r0 := f.rgb[gy*f.gw*3:]
		r1 := f.rgb[(gy+1)*f.gw*3:]
		drow := dst.Pix[dst.PixOffset(0, y):]
		orow := sc.overlay.Pix[sc.overlay.PixOffset(0, y):]
		mrow := sc.mask[y*sc.w:]
		for x := rect.Min.X; x < rect.Max.X; x++ {
			fx := (float64(x) + 0.5) * inv
			gx := int(fx)
			wx := int32((fx - float64(gx)) * 256)
			i := gx * 3
			var c [3]int32
			for k := 0; k < 3; k++ {
				top := (r0[i+k]*(256-wx) + r0[i+3+k]*wx) >> 8
				bot := (r1[i+k]*(256-wx) + r1[i+3+k]*wx) >> 8
				c[k] = (top*(256-wy) + bot*wy) >> 16
			}
			if m := int32(mrow[x]); m > 0 {
				// frosted glass: darken, lift toward a cool milky tint
				g := [3]int32{c[0]*150>>8 + 18, c[1]*150>>8 + 21, c[2]*150>>8 + 32}
				for k := 0; k < 3; k++ {
					c[k] += (g[k] - c[k]) * m >> 8
				}
			}
			o := orow[x*4 : x*4+4 : x*4+4]
			ia := 255 - int32(o[3])
			p := drow[x*4 : x*4+4 : x*4+4]
			p[0] = uint8(int32(o[0]) + c[0]*ia/255)
			p[1] = uint8(int32(o[1]) + c[1]*ia/255)
			p[2] = uint8(int32(o[2]) + c[2]*ia/255)
			p[3] = 255
		}
	}
}
