package animated

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strings"

	rc "github.com/cufee/aftermath/internal/render/common"
	pc "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
)

var towerTheme = theme{
	base: rgb{9, 9, 13},
	blobs: []blob{
		{0.05, 0.05, 0.45, 0.05, 0.04, 1, 1, rgb{150, 20, 40}},
		{0.95, 0.95, 0.55, 0.04, 0.05, 1, 1, rgb{70, 30, 140}},
	},
	glassKeep: 60, glassAdd: [3]int32{16, 17, 23}, rim: 0.16, sheen: 0.04,
}

// F1 sector colors: session best, better than the reference, worse.
var (
	sectorBest   = rgb{160, 60, 255}
	sectorBetter = rgb{30, 175, 85}
	sectorWorse  = rgb{215, 170, 30}
)

// buildTower ranks the tanks by WN8 like an F1 timing tower. Each stat is a
// sector cell: purple for the best tank in that column, green when it beat
// its reference (career in the session view, the player's overall numbers in
// the career view), yellow when it fell short. Rows wipe in one by one.
func buildTower(b *builder, v view) {
	b.theme = towerTheme
	const pad, gap = 24.0, 14.0
	const headerH, overH, colsH, rowH, rowGap, hlH, legendH = 64.0, 150.0, 30.0, 62.0, 6.0, 110.0, 34.0
	// the tower stretches with the card; under 720 it drops the battles sector
	full := math.Max(b.o.width(1000), 600)
	W := full - 2*pad
	first := 0
	if W < 700 {
		first = 1
	}
	cells := 4 - first
	cellW := math.Max(96, math.Min(150, (W-380)/float64(cells)-7))
	tanks := slices.Clone(v.Tanks[:min(10, len(v.Tanks))])
	slices.SortStableFunc(tanks, func(a, c tank) int {
		return int(c.get(pc.TagWN8).N.Value - a.get(pc.TagWN8).N.Value)
	})
	showHL := len(tanks) <= 4 && len(v.Highlights) > 0

	y := pad
	headerY := y
	y += headerH + gap
	overY := y
	y += overH + gap
	colsY, rowsY := y, y+colsH
	if len(tanks) > 0 {
		y = rowsY + float64(len(tanks))*(rowH+rowGap) + gap
	}
	hlY := y
	if showHL {
		y += hlH + gap
	}
	legendY := y
	minH := 0.0
	if len(tanks) > 0 {
		y += legendH
		minH = 560
	}
	b.scene.w, b.scene.h = b.px(full), b.px(math.Max(y+pad-gap, minH))

	intro := b.o.Mode == ModeIntro
	const countDur = 0.8
	wn8, _ := find(v.Overview, pc.TagWN8)
	wc := wn8Color(wn8.N.Value)

	// header: a colored tab with the view's name, then the player
	b.panel(b.rect(pad, headerY, W, headerH), 10)
	tab := b.rect(pad, headerY, 190, headerH)
	b.later(func(dst *image.RGBA) { slant(dst, tab, 22*b.s, wc) })
	b.text(strings.ToUpper(v.title()), pad+86, headerY+42, 22, alignCenter, rgb{12, 12, 16})
	name := v.Nickname
	if v.ClanTag != "" {
		name += "  [" + v.ClanTag + "]"
	}
	b.text(name, pad+214, headerY+43, 28, alignLeft, white)
	if W >= 760 {
		b.text(v.Realm, pad+W-20, headerY+42, 18, alignRight, muted)
	}

	// overview lower third
	b.panel(b.rect(pad, overY, W, overH), 10)
	stripe := b.rect(pad, overY, 8, overH)
	b.later(func(dst *image.RGBA) { fillRounded(dst, stripe, stripe, 0, wc, wc, 1, 1) })
	b.text("WN8", pad+36, overY+40, 18, alignLeft, muted)
	b.number(wn8.N, pad+34, overY+102, 64, alignLeft, white, 0.1, countDur+0.2)
	b.text(rc.GetWN8TierName(float32(wn8.N.Value)), pad+36, overY+132, 18, alignLeft, wc)
	b.trend(wn8, pad+90, overY+34)
	ov := without(v.Overview, pc.TagWN8)
	room := W - 290
	if v.hasRating() {
		room -= 150
	}
	shown := max(1, min(len(ov), 4, int(room/115)))
	for i, st := range ov[:shown] {
		tx := pad + 290 + room/float64(shown)*(float64(i)+0.5)
		b.number(st.N, tx, overY+88, 32, alignCenter, white, 0.15+0.05*float64(i), countDur)
		b.text(st.Label, tx, overY+116, 16, alignCenter, muted)
		b.trend(st, tx-textWidthBase(b, st.Label, 16)/2-12, overY+110)
	}
	if v.hasRating() {
		rr, _ := find(v.Rating, pc.TagRankedRating)
		rx := pad + W - 24
		b.text(v.RatingName, rx, overY+40, 16, alignRight, muted)
		b.number(rr.N, rx, overY+88, 32, alignRight, white, 0.35, countDur)
		b.text(rc.GetRatingTierName(float32(rr.N.Value)), rx, overY+116, 16, alignRight, ratingColor(rr.N.Value))
	}
	b.elems = append(b.elems, &pulse{cx: (pad + 110) * b.s, cy: (overY + 80) * b.s, radius: 90 * b.s, color: wc,
		land: 0.1 + (countDur+0.2)*0.75, loop: !intro, period: b.period})

	// tower
	cellX := func(k int) float64 { return pad + W - float64(4-k)*(cellW+7) }
	if len(tanks) > 0 {
		b.text("POS", pad+30, colsY+20, 15, alignCenter, muted)
		b.text("TANK", pad+76, colsY+20, 15, alignLeft, muted)
		for k, l := range []string{"BATTLES", "WINRATE", "DAMAGE", "WN8"}[first:] {
			b.text(l, cellX(k+first)+cellW/2, colsY+20, 15, alignCenter, muted)
		}
	}
	// best value per column decides the purple cells
	best := make([]float64, 4)
	for _, t := range tanks {
		for k, s := range t.Stats[:min(4, len(t.Stats))] {
			best[k] = math.Max(best[k], s.N.Value)
		}
	}
	for k := range best { // a tie for best is nobody's purple sector
		ties := 0
		for _, t := range tanks {
			if k < len(t.Stats) && t.Stats[k].N.Value == best[k] {
				ties++
			}
		}
		if ties > 1 {
			best[k] = math.Inf(1)
		}
	}
	scan := make([]uint8, b.scene.w*b.scene.h)
	for i, t := range tanks {
		ry := rowsY + float64(i)*(rowH+rowGap)
		r := b.rect(pad, ry, W, rowH)
		for yy := r.Min.Y; yy < r.Max.Y; yy++ {
			for xx := r.Min.X; xx < r.Max.X; xx++ {
				scan[yy*b.scene.w+xx] = 255
			}
		}
		layer := image.NewRGBA(r)
		tc := wn8Color(t.get(pc.TagWN8).N.Value)
		fillRounded(layer, r, r, 10*b.s, rgb{26, 27, 34}, rgb{18, 19, 25}, 0.94, 0.94)
		pos := b.rect(pad, ry, 60, rowH)
		slant(layer, pos, 14*b.s, tc)
		drawText(layer, r, b.w.face(28*b.s), fmt.Sprint(i+1), b.px(pad+28), b.px(ry+42), alignCenter, rgb{12, 12, 16}.nrgba(1))
		drawText(layer, r, b.w.face(16*b.s), t.Tier, b.px(pad+76), b.px(ry+39), alignLeft, muted.nrgba(1))
		drawText(layer, r, b.w.face(22*b.s), t.Name, b.px(pad+76)+textWidth(b.w.face(16*b.s), t.Tier)+b.px(10), b.px(ry+40), alignLeft, white.nrgba(1))
		start := 0.3 + 0.07*float64(i)
		w := &wipe{timed: timed{start, 0.35}, layer: layer, color: tc}
		var cells []func()
		for k, s := range t.Stats[:min(4, len(t.Stats))] {
			if k < first {
				continue
			}
			cell := b.rect(cellX(k), ry+8, cellW, rowH-16)
			sc, txt := sectorColor(s, best[k], len(tanks))
			fillRounded(layer, cell, cell, 8*b.s, sc, rgb{sc.r * 0.8, sc.g * 0.8, sc.b * 0.8}, 0.9, 0.9)
			cx := cellX(k) + cellW/2
			cells = append(cells, func() {
				if e := b.number(s.N, cx, ry+42, 28, alignCenter, txt, start+0.1, countDur); e != nil {
					e.reveal = w
				}
			})
		}
		if intro {
			b.elems = append(b.elems, w)
		} else {
			b.later(func(dst *image.RGBA) { w.draw(b.w, dst, dst.Rect, math.Inf(1)) })
		}
		for _, c := range cells {
			c() // numbers draw over the row
		}
	}

	// with only a few tanks, the highlights fill the space below
	if showHL {
		hls := v.Highlights[:min(3, len(v.Highlights))]
		cw := (W - gap*float64(len(hls)-1)) / float64(len(hls))
		for i, h := range hls {
			hx := pad + float64(i)*(cw+gap)
			b.panel(b.rect(hx, hlY, cw, hlH), 10)
			b.text(strings.ToUpper(h.Label), hx+20, hlY+30, 15, alignLeft, muted)
			b.text(h.Name, hx+20, hlY+62, 20, alignLeft, white)
			hw := h.get(pc.TagWN8)
			b.number(hw.N, hx+20, hlY+98, 30, alignLeft, wn8Color(hw.N.Value), 0.5+0.1*float64(i), countDur)
			b.text("WN8", hx+cw-20, hlY+98, 15, alignRight, muted)
		}
	}

	// legend
	if len(tanks) == 0 {
		b.finish()
		return
	}
	ref := "career"
	if v.Kind == ViewCareer {
		ref = "overall"
	}
	lx := pad
	for _, l := range []struct {
		c rgb
		s string
	}{{sectorBest, "Best tank"}, {sectorBetter, "Better than " + ref}, {sectorWorse, "Below " + ref}} {
		sw := b.rect(lx, legendY+8, 18, 18)
		c := l.c
		b.later(func(dst *image.RGBA) { fillRounded(dst, sw, sw, 4*b.s, c, c, 1, 1) })
		b.text(l.s, lx+28, legendY+24, 16, alignLeft, muted)
		lx += 28 + textWidthBase(b, l.s, 16) + 30
	}

	b.finish()
	// a timing scan runs down the tower
	sw := &sweep{vertical: true, w: b.scene.w, h: b.scene.h, width: 36 * b.s, slope: 0.08, strength: 0.22, mask: scan}
	if intro {
		sw.timed = timed{0.4 + 0.07*float64(len(tanks)) + 0.3, 0.7}
	} else {
		sw.timed = timed{0.05 * b.period, 0.5 * b.period}
	}
	b.elems = append(b.elems, sw)
}

// sectorColor picks the cell color and a readable text color for it.
func sectorColor(s stat, best float64, n int) (rgb, rgb) {
	switch {
	case n > 1 && s.N.Numeric && s.N.Value == best && s.Tag != pc.TagBattles:
		return sectorBest, white
	case s.trend() > 0:
		return sectorBetter, white
	case s.trend() < 0:
		return sectorWorse, rgb{20, 18, 10}
	}
	return rgb{48, 50, 60}, white
}

// slant fills a parallelogram whose right edge leans by lean pixels.
func slant(dst *image.RGBA, r image.Rectangle, lean float64, c rgb) {
	area := r.Intersect(dst.Rect)
	for y := area.Min.Y; y < area.Max.Y; y++ {
		t := float64(y-r.Min.Y) / float64(r.Dy())
		edge := float64(r.Max.X) - lean*t
		for x := area.Min.X; x < area.Max.X; x++ {
			if cov := clamp01(edge - float64(x)); cov > 0 {
				blendOver(dst, x, y, c, cov)
			}
		}
	}
}
