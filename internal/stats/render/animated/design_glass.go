package animated

import (
	"image"
	"math"

	rc "github.com/cufee/aftermath/internal/render/common"
	pc "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
)

// buildGlass lays out the frosted glass dashboard: player, WN8 ring and
// rating on the left, one row per tank on the right. Highlights go into
// whichever column is shorter, so 0 to 10 tanks all give a balanced card.
func buildGlass(b *builder, v view) {
	const pad, gap, leftX = 24.0, 14.0, 24.0
	// columns share whatever width the card gets; below 860 it is one column
	W := math.Max(b.o.width(1000), 420+2*pad)
	leftW := math.Max(420, math.Min(520, (W-2*pad-gap)/2))
	rightX, rightW := leftX+leftW+gap, W-2*pad-gap-leftW
	narrow := W < 860
	if narrow {
		leftW = W - 2*pad
	}
	const headerH, heroH, ratingH, hlH, rowH, legendH = 70.0, 262.0, 140.0, 96.0, 80.0, 30.0

	// stack the columns first to learn the card's height
	leftY, rightY := pad, pad
	headerY := leftY
	leftY += headerH + gap
	heroY := leftY
	leftY += heroH + gap
	ratingY := -1.0
	if v.hasRating() {
		ratingY = leftY
		leftY += ratingH + gap
	}
	tanks := v.Tanks[:min(10, len(v.Tanks))]
	rowsH := float64(len(tanks)) * (rowH + 10)
	if len(tanks) > 0 {
		rowsH += legendH + gap
	}
	// with only a few tanks a second column would be mostly empty, so the
	// card becomes one narrow column instead
	single := narrow || rowsH < (leftY-pad)*0.6
	rowsX, rowsW := rightX, rightW
	if single {
		rowsX, rowsW, rightY = leftX, leftW, leftY
	}
	rowsY := rightY
	rightY += float64(len(tanks)) * (rowH + 10)
	legendY := rightY
	if len(tanks) > 0 {
		rightY += legendH + gap
	}
	type placed struct {
		t    tank
		x, y float64
		w    float64
	}
	var hls []placed
	for _, h := range v.Highlights[:min(3, len(v.Highlights))] {
		if leftY <= rightY && !single {
			hls = append(hls, placed{h, leftX, leftY, leftW})
			leftY += hlH + gap
		} else {
			hls = append(hls, placed{h, rowsX, rightY, rowsW})
			rightY += hlH + gap
		}
	}
	height := math.Max(leftY, rightY) - gap + pad
	width := W
	if single {
		width = leftX + math.Min(leftW, W-2*pad) + pad
		if !narrow { // few tanks: a narrow card of the left column's width
			width = leftX + leftW + pad
		}
	} else {
		height = math.Max(height, 610)
	}
	b.scene.w, b.scene.h = b.px(width), b.px(height)

	const countDur = 0.9

	// header
	b.panel(b.rect(leftX, headerY, leftW, headerH), 18)
	x := leftX + 18
	if v.ClanTag != "" {
		tw := float64(textWidth(b.w.face(16*b.s), v.ClanTag))/b.s + 24
		pill := b.rect(leftX+14, headerY+17, tw, 36)
		b.later(func(dst *image.RGBA) {
			fillRounded(dst, pill, pill, 18*b.s, rgb{255, 255, 255}, rgb{255, 255, 255}, 0.12, 0.08)
		})
		b.text(v.ClanTag, leftX+14+tw/2, headerY+41, 16, alignCenter, muted)
		x = leftX + 14 + tw + 14
	}
	b.text(v.Nickname, x, headerY+45, 28, alignLeft, white)
	b.text(v.title(), leftX+leftW-18, headerY+44, 18, alignRight, muted)

	// hero: WN8 ring and the regular battles overview
	hero := b.rect(leftX, heroY, leftW, heroH)
	b.panel(hero, 24)
	wn8, _ := find(v.Overview, pc.TagWN8)
	wc := wn8Color(wn8.N.Value)
	cx, cy, rad := leftX+118, heroY+heroH/2, 96.0
	b.ring(cx, cy, rad, 11, math.Min(1, wn8.N.Value/4000), wc, 0.1, countDur+0.1)
	b.text("WN8", cx, cy-38, 16, alignCenter, muted)
	b.number(wn8.N, cx, cy+20, 56, alignCenter, white, 0.1, countDur+0.1)
	b.text(rc.GetWN8TierName(float32(wn8.N.Value)), cx, cy+48, 16, alignCenter, wc)
	b.trend(wn8, cx-textWidthBase(b, "WN8", 16)/2-12, cy-44)

	tiles := without(v.Overview, pc.TagWN8)
	for i, st := range tiles[:min(4, len(tiles))] {
		zone := leftW - 235
		tx := leftX + 235 + zone*(0.25+0.5*float64(i%2))
		ty := heroY + 104 + float64(i/2)*104
		start := b.next()
		b.number(st.N, tx, ty, 30, alignCenter, white, start, countDur)
		b.text(st.Label, tx, ty+26, 16, alignCenter, muted)
		b.trend(st, tx-textWidthBase(b, st.Label, 16)/2-12, ty+20)
		if st.Tag == pc.TagWinrate {
			b.bar(b.rect(tx-40, ty+36, 80, 4), st.N.Value/100, better, start, countDur)
		}
	}
	b.heroEffects(b.rect(leftX+2, heroY+2, 2*rad+60, heroH-4), cx, cy+2, rad, wc, 0.1+countDur*0.75)

	// rating battles
	if ratingY >= 0 {
		b.panel(b.rect(leftX, ratingY, leftW, ratingH), 24)
		rr, _ := find(v.Rating, pc.TagRankedRating)
		b.text(v.RatingName, leftX+20, ratingY+32, 16, alignLeft, muted)
		b.number(rr.N, leftX+20, ratingY+88, 44, alignLeft, white, b.next(), countDur)
		b.text(rc.GetRatingTierName(float32(rr.N.Value)), leftX+20, ratingY+118, 16, alignLeft, ratingColor(rr.N.Value))
		var rs []stat
		for _, tag := range []pc.Tag{pc.TagBattles, pc.TagWinrate, pc.TagAvgDamage} {
			if s, ok := find(v.Rating, tag); ok {
				rs = append(rs, s)
			}
		}
		for i, st := range rs {
			tx := leftX + 160 + (leftW-160)*(1+2*float64(i))/6
			b.number(st.N, tx, ratingY+84, 28, alignCenter, white, b.next(), countDur)
			b.text(st.Label, tx, ratingY+110, 15, alignCenter, muted)
			b.trend(st, tx-textWidthBase(b, st.Label, 15)/2-11, ratingY+105)
		}
	}

	// highlights
	for _, h := range hls {
		b.panel(b.rect(h.x, h.y, h.w, hlH), 20)
		b.text(h.t.Label, h.x+20, h.y+30, 15, alignLeft, muted)
		b.text(h.t.Name, h.x+20, h.y+62, 19, alignLeft, white)
		hw := h.t.get(pc.TagWN8)
		b.number(hw.N, h.x+h.w-20, h.y+62, 32, alignRight, wn8Color(hw.N.Value), b.next(), countDur)
		b.text("WN8", h.x+h.w-20, h.y+84, 14, alignRight, muted)
		bt, dm := h.t.get(pc.TagBattles), h.t.get(pc.TagAvgDamage)
		b.text(bt.N.Final+" battles · "+dm.N.Final+" damage", h.x+20, h.y+84, 15, alignLeft, muted)
	}

	// tank rows
	col := func(k int) float64 { return rowsX + rowsW/8*float64(2*k+1) }
	for i, t := range tanks {
		ry := rowsY + float64(i)*(rowH+10)
		b.panel(b.rect(rowsX, ry, rowsW, rowH), 20)
		b.text(t.Tier+"  "+t.Name, rowsX+20, ry+27, 18, alignLeft, white)
		tw := t.get(pc.TagWN8)
		start := b.next()
		for k, s := range t.Stats[:min(4, len(t.Stats))] {
			c := white
			if s.Tag == pc.TagWN8 {
				c = wn8Color(s.N.Value)
			}
			b.number(s.N, col(k), ry+62, 28, alignCenter, c, start, countDur)
			b.trend(s, col(k)-textWidthBase(b, s.N.Final, 28)/2-13, ry+53)
		}
		b.bar(b.rect(rowsX+20, ry+rowH-8, rowsW-40, 3), tw.N.Value/4000, wn8Color(tw.N.Value), start, countDur)
	}
	if len(tanks) > 0 {
		for k, l := range []string{"Battles", "Winrate", "Damage", "WN8"} {
			b.text(l, col(k), legendY+22, 16, alignCenter, muted)
		}
	}

	b.finish()
	b.sweep(70, 0.25, 0.24)
}

func textWidthBase(b *builder, s string, size float64) float64 {
	return float64(textWidth(b.w.face(size*b.s), s)) / b.s
}

// ring adds the gauge: filling in the intro, a comet orbiting in the loop.
func (b *builder) ring(cx, cy, rad, thick, frac float64, c rgb, start, dur float64) {
	track := &gauge{cx: cx * b.s, cy: cy * b.s, radius: rad * b.s, thick: thick * b.s, frac: 1, color: rgb{44, 50, 70}}
	b.later(func(dst *image.RGBA) { track.draw(b.w, dst, dst.Rect, math.Inf(1)) })
	g := &gauge{timed: timed{start, dur}, cx: track.cx, cy: track.cy, radius: track.radius, thick: track.thick,
		frac: frac, color: c, period: b.period}
	if b.o.Mode == ModeIntro {
		b.elems = append(b.elems, g)
		return
	}
	b.later(func(dst *image.RGBA) { g.draw(b.w, dst, dst.Rect, math.Inf(1)) })
	b.elems = append(b.elems, &gauge{cx: g.cx, cy: g.cy, radius: g.radius, thick: g.thick, loop: true, period: b.period})
}

// heroEffects adds the glow behind the headline number and sparks off the ring.
func (b *builder) heroEffects(area image.Rectangle, cx, cy, rad float64, c rgb, land float64) {
	intro := b.o.Mode == ModeIntro
	b.elems = append(b.elems, &pulse{cx: cx * b.s, cy: cy * b.s, radius: rad * 0.8 * b.s, color: c, land: land, loop: !intro, period: b.period})
	sp := newSparks(area, cx*b.s, cy*b.s, rad*b.s, c, b.s, b.period, 34)
	if intro {
		sp.from, sp.to = land-0.15, math.Min(b.o.Seconds-0.1, land+0.8)
	}
	b.elems = append(b.elems, sp)
}

// sweep adds the band of light that crosses every panel; call after finish.
func (b *builder) sweep(width, slope, strength float64) {
	sw := &sweep{w: b.scene.w, h: b.scene.h, width: width * b.s, slope: slope, strength: strength, mask: b.mask}
	if b.o.Mode == ModeIntro {
		sw.timed = timed{1.5, 0.75}
	} else {
		sw.timed = timed{0.1 * b.period, 0.45 * b.period}
	}
	b.elems = append(b.elems, sw)
}

// trend marks a value that beat (up, green) or missed (down, red) its
// reference; x, y is the triangle's center.
func (b *builder) trend(s stat, x, y float64) {
	t := s.trend()
	if t == 0 {
		return
	}
	c, size := better, 6.0
	if t < 0 {
		c = worse
	}
	cx, cy, h := x*b.s, y*b.s, size*b.s
	b.later(func(dst *image.RGBA) { triangle(dst, cx, cy, h, t > 0, c) })
}
