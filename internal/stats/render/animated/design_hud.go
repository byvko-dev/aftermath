package animated

import (
	"fmt"
	"image"
	"math"
	"strings"

	rc "github.com/cufee/aftermath/internal/render/common"
	pc "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
)

var hudTheme = theme{
	base: rgb{7, 12, 16},
	blobs: []blob{
		{0.2, 0.1, 0.5, 0.05, 0.04, 1, 1, rgb{20, 80, 95}},
		{0.9, 0.8, 0.5, 0.05, 0.05, 1, 1, rgb{110, 50, 10}},
	},
	glassKeep: 110, glassAdd: [3]int32{6, 15, 19}, rim: 0, sheen: 0,
}

var (
	hudOrange = rgb{255, 145, 30}
	hudCyan   = rgb{90, 220, 255}
	hudText   = rgb{215, 232, 238}
	hudMuted  = rgb{105, 140, 150}
)

// wn8Tiers are the upper bounds of the WN8 color tiers.
var wn8Tiers = []float64{300, 450, 650, 900, 1200, 1600, 2000, 2450, 2900}

// buildHUD is a Battlefield 3/4 style after-action report: a typed callsign,
// a rank bar toward the next WN8 tier, a radar whose blips are the tanks,
// kill-feed rows sliding in, and glitch bursts across the whole HUD.
func buildHUD(b *builder, v view) {
	b.theme = hudTheme
	const pad, gap, topH, blockH, rowH, rowGap, hlH = 24.0, 14.0, 60.0, 250.0, 50.0, 6.0, 86.0
	full := math.Max(b.o.width(1000), 600)
	W := full - 2*pad
	narrow := W < 820
	tanks := v.Tanks[:min(10, len(v.Tanks))]
	showHL := len(tanks) <= 4 && len(v.Highlights) > 0

	y := pad
	topY := y
	y += topH + gap
	rankY := y
	rankW := (W - gap) / 2
	radarX, radarY := pad+rankW+gap, rankY
	if narrow {
		rankW = W
		radarX, radarY = pad, rankY+blockH+gap
		y += blockH + gap
	}
	y += blockH + gap
	headY := y
	if len(tanks) > 0 {
		y += 24
	}
	rowsY := y
	y += float64(len(tanks)) * (rowH + rowGap)
	if len(tanks) > 0 {
		y += gap - rowGap
	}
	hlY := y
	if showHL {
		y += hlH + gap
	}
	b.scene.w, b.scene.h = b.px(full), b.px(y-gap+pad)
	intro := b.o.Mode == ModeIntro
	const countDur = 0.8

	// top bar: section tag, typed callsign, realm
	b.panel(b.rect(pad, topY, W, topH), 0)
	b.brackets(b.rect(pad, topY, W, topH), hudOrange)
	b.text("// "+strings.ToUpper(v.title())+" REPORT", pad+18, topY+24, 14, alignLeft, hudOrange)
	call := strings.ToUpper(v.Nickname)
	if v.ClanTag != "" {
		call = "[" + v.ClanTag + "] " + call
	}
	b.elems = append(b.elems, &typer{timed: timed{0.15, 0.5}, text: call, x: b.px(pad + 18), y: b.px(topY + 50),
		size: 24 * b.s, color: hudText, loop: !intro, period: b.period, face: 24 * b.s,
		box: image.Rect(b.px(pad+14), b.px(topY+26), b.px(pad+W-120), b.px(topY+58))})
	b.text(v.Realm+" SERVER", pad+W-18, topY+38, 14, alignRight, hudMuted)

	// rank: WN8, tier, progress toward the next tier
	rank := b.rect(pad, rankY, rankW, blockH)
	b.panel(rank, 0)
	b.brackets(rank, hudCyan)
	wn8, _ := find(v.Overview, pc.TagWN8)
	wc := wn8Color(wn8.N.Value)
	b.text("WN8 RATING", pad+20, rankY+30, 14, alignLeft, hudMuted)
	b.number(wn8.N, pad+18, rankY+92, 60, alignLeft, hudText, 0.3, countDur+0.2)
	b.text(strings.ToUpper(rc.GetWN8TierName(float32(wn8.N.Value))), pad+20, rankY+120, 18, alignLeft, wc)
	lo, hi, next := 0.0, wn8Tiers[0], ""
	for i, t := range wn8Tiers {
		if wn8.N.Value > t {
			lo = t
			if i+1 < len(wn8Tiers) {
				hi = wn8Tiers[i+1]
			} else {
				hi = 4000
			}
		}
	}
	if wn8.N.Value < 2900 {
		next = "NEXT: " + strings.ToUpper(rc.GetWN8TierName(float32(hi+1)))
	} else {
		next = "MAX TIER"
	}
	b.text(next, pad+rankW-20, rankY+120, 14, alignRight, hudMuted)
	b.bar(b.rect(pad+20, rankY+132, rankW-40, 6), (wn8.N.Value-lo)/math.Max(1, hi-lo), hudOrange, 0.3, countDur+0.4)
	ov := without(v.Overview, pc.TagWN8)
	for i, st := range ov[:min(4, len(ov))] {
		cw := (rankW - 40) / 4
		tx := pad + 20 + cw*(float64(i)+0.5)
		b.number(st.N, tx, rankY+200, 28, alignCenter, hudText, 0.4+0.06*float64(i), countDur)
		b.text(strings.ToUpper(st.Label), tx, rankY+226, 13, alignCenter, hudMuted)
		b.trend(st, tx-textWidthBase(b, strings.ToUpper(st.Label), 13)/2-10, rankY+221)
	}

	// radar: the tanks are blips, nearer the center the better their WN8
	radar := b.rect(radarX, radarY, rankW, blockH)
	b.panel(radar, 0)
	b.brackets(radar, hudCyan)
	rcx, rcy, rr := radarX+125, radarY+blockH/2, 100.0
	b.later(func(dst *image.RGBA) {
		for _, f := range []float64{1, 0.66, 0.33} {
			ringLine(dst, rcx*b.s, rcy*b.s, rr*f*b.s, 1.2*b.s, hudCyan, 0.35)
		}
		crossLine(dst, rcx*b.s, rcy*b.s, rr*b.s, hudCyan, 0.25)
	})
	rd := &radarSweep{cx: rcx * b.s, cy: rcy * b.s, r: rr * b.s, period: b.period, intro: intro}
	for i, t := range tanks {
		tw := t.get(pc.TagWN8).N.Value
		a := 2 * math.Pi * float64(i) / float64(len(tanks))
		d := (0.15 + 0.85*(1-math.Min(1, tw/4000))) * rr
		rd.blips = append(rd.blips, blip{x: (rcx + d*math.Sin(a)) * b.s, y: (rcy - d*math.Cos(a)) * b.s, a: a, c: wn8Color(tw)})
	}
	b.elems = append(b.elems, rd)
	if v.hasRating() {
		rx := radarX + rankW - 20
		r, _ := find(v.Rating, pc.TagRankedRating)
		b.text("RANKED", rx, radarY+34, 14, alignRight, hudMuted)
		b.number(r.N, rx, radarY+82, 40, alignRight, hudText, 0.5, countDur)
		b.text(strings.ToUpper(rc.GetRatingTierName(float32(r.N.Value))), rx, radarY+106, 16, alignRight, ratingColor(r.N.Value))
		for i, tag := range []pc.Tag{pc.TagBattles, pc.TagWinrate, pc.TagAvgDamage} {
			if s, ok := find(v.Rating, tag); ok {
				b.number(s.N, rx-70, radarY+150+float64(i)*32, 22, alignRight, hudText, 0.55, countDur)
				b.text(strings.ToUpper(s.Label), rx, radarY+150+float64(i)*32, 12, alignRight, hudMuted)
			}
		}
	} else {
		b.text("CONTACTS", radarX+rankW-20, radarY+34, 14, alignRight, hudMuted)
		b.text(fmt.Sprint(len(tanks)), radarX+rankW-20, radarY+82, 40, alignRight, hudText)
	}

	// kill-feed rows slide in from the right
	cols := []pc.Tag{pc.TagBattles, pc.TagWinrate, pc.TagAvgDamage, pc.TagWN8}
	if W < 700 {
		cols = cols[1:]
	}
	colX := func(k int) float64 { return pad + W - 20 - float64(len(cols)-1-k)*128 }
	if len(tanks) > 0 {
		b.text("VEHICLE", pad+50, headY+14, 13, alignLeft, hudMuted)
		for k, tag := range cols {
			b.text(map[pc.Tag]string{pc.TagBattles: "BATTLES", pc.TagWinrate: "WINRATE", pc.TagAvgDamage: "DAMAGE", pc.TagWN8: "WN8"}[tag], colX(k), headY+14, 13, alignRight, hudMuted)
		}
	}
	for i, t := range tanks {
		ry := rowsY + float64(i)*(rowH+rowGap)
		r := b.rect(pad, ry, W, rowH)
		layer := image.NewRGBA(r)
		tc := wn8Color(t.get(pc.TagWN8).N.Value)
		fillRounded(layer, r, r, 0, rgb{14, 26, 32}, rgb{10, 18, 22}, 0.9, 0.9)
		accent := b.rect(pad, ry, 6, rowH)
		fillRounded(layer, accent, accent, 0, tc, tc, 1, 1)
		drawText(layer, r, b.w.face(15*b.s), t.Tier, b.px(pad+20), b.px(ry+32), alignLeft, hudMuted.nrgba(1))
		drawText(layer, r, b.w.face(20*b.s), strings.ToUpper(t.Name), b.px(pad+50), b.px(ry+33), alignLeft, hudText.nrgba(1))
		start := 0.6 + 0.06*float64(i)
		sl := &wipe{timed: timed{start, 0.3}, layer: layer, color: hudOrange, slide: true}
		if intro {
			b.elems = append(b.elems, sl)
		} else {
			b.later(func(dst *image.RGBA) { sl.draw(b.w, dst, dst.Rect, math.Inf(1)) })
		}
		for k, tag := range cols {
			s := t.get(tag)
			c := hudText
			if tag == pc.TagWN8 {
				c = tc
			} else if tr := s.trend(); tr > 0 {
				c = rgb{120, 235, 140}
			} else if tr < 0 {
				c = rgb{255, 120, 100}
			}
			if e := b.number(s.N, colX(k), ry+35, 28, alignRight, c, start+0.15, countDur); e != nil {
				e.reveal = sl
			}
		}
	}

	// commendations when there are only a few tanks
	if showHL {
		hls := v.Highlights[:min(3, len(v.Highlights))]
		cw := (W - gap*float64(len(hls)-1)) / float64(len(hls))
		for i, h := range hls {
			hx := pad + float64(i)*(cw+gap)
			r := b.rect(hx, hlY, cw, hlH)
			b.panel(r, 0)
			b.brackets(r, hudOrange)
			b.text(strings.ToUpper(h.Label), hx+16, hlY+26, 13, alignLeft, hudOrange)
			b.text(strings.ToUpper(h.Name), hx+16, hlY+52, 18, alignLeft, hudText)
			hw := h.get(pc.TagWN8)
			b.number(hw.N, hx+cw-16, hlY+76, 26, alignRight, wn8Color(hw.N.Value), 0.8+0.1*float64(i), countDur)
		}
	}

	// scanlines over everything static
	b.later(func(dst *image.RGBA) {
		for yy := 0; yy < dst.Rect.Dy(); yy += max(3, b.px(4)) {
			row := dst.Pix[dst.PixOffset(0, yy):dst.PixOffset(dst.Rect.Dx(), yy)]
			for i := 0; i < len(row); i += 4 {
				a := uint32(row[i+3])
				na := a + (255-a)*20/255 // darken 8%
				row[i+3] = uint8(na)
			}
		}
	})
	b.finish()
	g := &glitch{w: b.scene.w, h: b.scene.h, scale: b.s}
	if intro {
		g.bursts = []float64{0.02, 1.45}
	} else {
		g.bursts = []float64{0.62 * b.period}
	}
	g.rate = math.Max(15, b.o.stepRate())
	b.elems = append(b.elems, g)
}

// brackets draws BF-style corner brackets around r.
func (b *builder) brackets(r image.Rectangle, c rgb) {
	l, t := b.px(16), max(2, b.px(2))
	b.later(func(dst *image.RGBA) {
		for _, corner := range [][4]int{
			{r.Min.X, r.Min.Y, 1, 1}, {r.Max.X, r.Min.Y, -1, 1}, {r.Min.X, r.Max.Y, 1, -1}, {r.Max.X, r.Max.Y, -1, -1},
		} {
			x, y, dx, dy := corner[0], corner[1], corner[2], corner[3]
			for i := 0; i < l; i++ {
				for j := 0; j < t; j++ {
					px, py := x+dx*i-min(dx, 0), y+dy*j-min(dy, 0)
					qx, qy := x+dx*j-min(dx, 0), y+dy*i-min(dy, 0)
					if (image.Point{px, py}).In(dst.Rect) {
						blendOver(dst, px, py, c, 0.95)
					}
					if (image.Point{qx, qy}).In(dst.Rect) {
						blendOver(dst, qx, qy, c, 0.95)
					}
				}
			}
		}
	})
}

func ringLine(dst *image.RGBA, cx, cy, r, w float64, c rgb, a float64) {
	area := image.Rect(int(cx-r-w), int(cy-r-w), int(cx+r+w)+1, int(cy+r+w)+1).Intersect(dst.Rect)
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			d := math.Abs(math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy) - r)
			if cov := clamp01(w/2 - d + 0.5); cov > 0 {
				blendOver(dst, x, y, c, a*cov)
			}
		}
	}
}

func crossLine(dst *image.RGBA, cx, cy, r float64, c rgb, a float64) {
	for i := int(cx - r); i <= int(cx+r); i++ {
		blendOver(dst, i, int(cy), c, a)
	}
	for i := int(cy - r); i <= int(cy+r); i++ {
		blendOver(dst, int(cx), i, c, a)
	}
}

// typer types text in with a block cursor that keeps blinking.
type typer struct {
	timed
	text       string
	x, y       int
	size, face float64
	color      rgb
	box        image.Rectangle
	loop       bool
	period     float64
}

func (t *typer) state(tm float64) (int, bool) {
	n := len([]rune(t.text))
	shown := n
	if !t.loop {
		shown = int(math.Round(progress(tm, t.start, t.dur) * float64(n)))
	}
	if tm > 1e8 {
		return n, false
	}
	// blink twice a second; in the loop, a whole number of blinks per period
	rate := 4.0
	if t.loop {
		rate = math.Round(t.period*4) / t.period
	}
	cursor := int(math.Floor(tm*rate))%2 == 0
	if !t.loop && tm > t.start+t.dur+1.0 {
		cursor = false
	}
	return shown, cursor
}

func (t *typer) damage(t0, t1 float64) image.Rectangle {
	n0, c0 := t.state(t0)
	n1, c1 := t.state(t1)
	if n0 != n1 || c0 != c1 {
		return t.box
	}
	return image.Rectangle{}
}

func (t *typer) draw(w *worker, dst *image.RGBA, clip image.Rectangle, tm float64) {
	n, cursor := t.state(tm)
	s := string([]rune(t.text)[:n])
	face := w.face(t.face)
	drawText(dst, clip, face, s, t.x, t.y, alignLeft, t.color.nrgba(1))
	if cursor {
		cx := t.x + textWidth(face, s) + int(t.size*0.15)
		r := image.Rect(cx, t.y-int(t.size*0.75), cx+int(t.size*0.5), t.y+int(t.size*0.08)).Intersect(clip)
		fillRounded(dst, r, r, 0, hudOrange, hudOrange, 0.9, 0.9)
	}
}

type blip struct {
	x, y, a float64
	c       rgb
}

// radarSweep turns a beam around the radar; blips flare as it passes.
type radarSweep struct {
	cx, cy, r float64
	blips     []blip
	period    float64
	intro     bool
}

func (s *radarSweep) box() image.Rectangle {
	e := s.r + 8
	return image.Rect(int(s.cx-e), int(s.cy-e), int(s.cx+e)+1, int(s.cy+e)+1)
}

func (s *radarSweep) angle(t float64) (float64, bool) {
	if s.intro {
		if t > 1e8 || t > 2.0 {
			return 0, false
		}
		return 2 * math.Pi * easeInOut(math.Min(1, t/2.0)), true
	}
	return 2 * math.Pi * math.Mod(t/s.period, 1), true
}

func (s *radarSweep) damage(t0, t1 float64) image.Rectangle {
	a0, ok0 := s.angle(t0)
	a1, ok1 := s.angle(t1)
	if ok0 != ok1 || a0 != a1 {
		return s.box()
	}
	return image.Rectangle{}
}

func (s *radarSweep) draw(w *worker, dst *image.RGBA, clip image.Rectangle, t float64) {
	area := s.box().Intersect(clip)
	head, on := s.angle(t)
	if on && !area.Empty() {
		for y := area.Min.Y; y < area.Max.Y; y++ {
			dy := float64(y) + 0.5 - s.cy
			for x := area.Min.X; x < area.Max.X; x++ {
				dx := float64(x) + 0.5 - s.cx
				d := math.Sqrt(dx*dx + dy*dy)
				if d > s.r {
					continue
				}
				ang := math.Atan2(dx, -dy)
				if ang < 0 {
					ang += 2 * math.Pi
				}
				behind := math.Mod(head-ang+4*math.Pi, 2*math.Pi)
				if behind < 1.2 {
					f := 1 - behind/1.2
					addLight(dst, x, y, hudCyan, 0.35*f*f)
				}
			}
		}
	}
	for _, b := range s.blips {
		flare := 0.0
		if on {
			behind := math.Mod(head-b.a+4*math.Pi, 2*math.Pi)
			flare = math.Max(0, 1-behind/2.5)
		}
		if !on {
			flare = 0.4
		}
		glow(dst, clip, b.x, b.y, 10*s.r/100, b.c, 0.4+0.6*flare)
		glow(dst, clip, b.x, b.y, 3*s.r/100, rgb{255, 255, 255}, 0.5+0.5*flare)
	}
}

// glitch shifts slices of the frame sideways and splits color channels for
// a few frames per burst, like a HUD taking EMP damage.
type glitch struct {
	w, h   int
	scale  float64
	bursts []float64
	rate   float64
}

const glitchLen = 0.2

func (g *glitch) seed(t float64) (int, bool) {
	for i, b := range g.bursts {
		if t >= b && t < b+glitchLen {
			return i*100 + int((t-b)*g.rate), true
		}
	}
	return 0, false
}

func (g *glitch) damage(t0, t1 float64) image.Rectangle {
	s0, on0 := g.seed(t0)
	s1, on1 := g.seed(t1)
	if on0 != on1 || (on1 && s0 != s1) {
		return image.Rect(0, 0, g.w, g.h)
	}
	return image.Rectangle{}
}

func (g *glitch) draw(_ *worker, dst *image.RGBA, clip image.Rectangle, t float64) {
	s, on := g.seed(t)
	if !on {
		return
	}
	rnd := uint32(s*2654435761 + 1)
	next := func(n int) int {
		rnd ^= rnd << 13
		rnd ^= rnd >> 17
		rnd ^= rnd << 5
		return int(rnd % uint32(max(1, n)))
	}
	split := int(4 * g.scale)
	row := make([]uint8, dst.Rect.Dx()*4)
	for range 9 {
		y0 := next(g.h)
		hgt := int(float64(4+next(28)) * g.scale)
		shift := int(float64(next(60)-30) * g.scale)
		for y := max(y0, clip.Min.Y); y < min(y0+hgt, clip.Max.Y); y++ {
			line := dst.Pix[dst.PixOffset(0, y):dst.PixOffset(g.w, y)]
			copy(row, line)
			for x := clip.Min.X; x < clip.Max.X; x++ {
				sr := min(g.w-1, max(0, x-shift-split))
				sb := min(g.w-1, max(0, x-shift+split))
				sg := min(g.w-1, max(0, x-shift))
				line[x*4] = row[sr*4]
				line[x*4+1] = row[sg*4+1]
				line[x*4+2] = min(255, row[sb*4+2]+30)
			}
		}
	}
}
