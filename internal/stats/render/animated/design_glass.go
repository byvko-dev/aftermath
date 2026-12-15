package animated

import (
	"image"
	"math"
	"strconv"
	"strings"

	rc "github.com/cufee/aftermath/internal/render/common"
	pc "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
)

// glassTheme keeps the backdrop to two dark hues and dims it hard under the
// plates, so color on the card only ever means something: WN8 tier, or better
// and worse than career.
var glassTheme = theme{
	base: rgb{6, 8, 16},
	blobs: []blob{
		{0.10, 0.10, 0.55, 0.10, 0.08, 1, 1, rgb{20, 120, 130}},
		{0.90, 0.35, 0.60, 0.08, 0.10, 1, 2, rgb{80, 40, 170}},
		{0.40, 0.95, 0.55, 0.12, 0.06, 2, 1, rgb{30, 60, 160}},
	},
	glassKeep: 90, glassAdd: [3]int32{14, 16, 26}, rim: 0.20, sheen: 0.05,
}

var (
	label = rgb{150, 158, 180} // captions
	faint = rgb{105, 112, 135} // column heads, career values
)

// buildGlass lays out a phone-first card that answers one question at a
// glance: how did this session go compared with the player's usual? One
// headline (WN8 and its gap to career), one strip of supporting stats, one
// list of tanks. On a phone the whole card is read at about 400 px wide, so
// every number is at least 28 units on the 1000 unit canvas. From 1400 units
// the list moves into a second column.
func buildGlass(b *builder, v view) {
	b.theme = glassTheme
	const pad, gap, in = 36.0, 16.0, 28.0
	W := math.Max(b.o.width(1000), 600)
	wide := W >= 1400
	colW := W - 2*pad
	leftW := colW
	if wide {
		leftW = math.Min(640, (colW-gap)/2)
	}
	listX, listW := pad, colW
	if wide {
		listX, listW = pad+leftW+gap, colW-leftW-gap
	}

	tanks := v.Tanks[:min(10, len(v.Tanks))]
	more := len(v.Tanks) - len(tanks)
	session := v.Kind == ViewSession

	// heights first, so the canvas fits the content
	const headerH, heroH, cellH, listHeadH, footH = 100.0, 270.0, 150.0, 64.0, 52.0
	// a narrow list stacks each row on two lines instead of dropping columns
	rowH := 72.0
	if listW < 760 {
		rowH = 108
	}
	cells := stripCells(v)
	perRow := max(2, min(len(cells), int(leftW/220)))
	stripH := cellH * math.Ceil(float64(len(cells))/float64(perRow))
	y := pad
	headerY := y
	y += headerH
	heroY := y
	y += heroH + gap
	stripY := y
	y += stripH + gap
	listY := y
	if wide {
		listY = heroY
	}
	listH := 0.0
	switch {
	case len(tanks) == 1:
		listH = 220
	case len(tanks) > 1:
		listH = listHeadH + float64(len(tanks))*rowH + 12
		if more > 0 {
			listH += footH
		}
	}
	bottom := y - gap
	if listH > 0 {
		bottom = math.Max(bottom, listY+listH)
	}
	b.scene.w, b.scene.h = b.px(W), b.px(bottom+pad)

	const countDur = 0.9

	// header: whose card and what it covers; no plate, no numbers
	kind := strings.ToUpper(v.title())
	if v.Realm != "" {
		kind += "  ·  " + v.Realm
	}
	b.textW(wBold, kind, pad+4, headerY+22, 22, alignLeft, label)
	b.textW(wBold, v.Nickname, pad, headerY+76, 52, alignLeft, white)
	if v.ClanTag != "" {
		nw := textWidthW(b, wBold, v.Nickname, 52)
		b.textW(wRegular, "["+v.ClanTag+"]", pad+nw+14, headerY+76, 36, alignLeft, faint)
	}

	// hero: session WN8 against career, or career WN8 against the next tier
	b.panel(b.rect(pad, heroY, leftW, heroH), 28)
	wn8, _ := find(v.Overview, pc.TagWN8)
	wc := wn8Color(wn8.N.Value)
	x0, x1 := pad+in, pad+leftW-in
	b.textW(wRegular, "WN8", x0, heroY+50, 28, alignLeft, label)
	// the headline shrinks on narrow cards so the gap beside it still fits
	b.numberW(wBlack, wn8.N, x0-4, heroY+172, math.Min(128, (x1-x0)/4.6), alignLeft, white, 0.1, countDur+0.1)
	b.textW(wBold, rc.GetWN8TierName(float32(wn8.N.Value)), x0, heroY+214, 30, alignLeft, wc)
	ref := wn8.Ref.Value
	if session && wn8.delta() != "" {
		b.textW(wRegular, "vs career", x1, heroY+50, 28, alignRight, label)
		b.textW(wBold, wn8.delta(), x1, heroY+150, 64, alignRight, wn8.deltaColor())
		b.textW(wRegular, "career "+wn8.Ref.Final, x1, heroY+196, 30, alignRight, faint)
	} else if next, name, ok := nextWN8Tier(wn8.N.Value); ok && wn8.N.Numeric {
		ref = next
		b.textW(wRegular, "to "+name, x1, heroY+50, 28, alignRight, label)
		b.textW(wBold, itoa(next-wn8.N.Value), x1, heroY+150, 64, alignRight, wn8Color(next))
	}
	scale := math.Max(3000, math.Max(wn8.N.Value, ref)*1.12)
	b.bullet(x0, heroY+238, x1-x0, 10, wn8.N.Value/scale, ref/scale, wc, 0.1, countDur+0.1)
	b.elems = append(b.elems, &pulse{cx: (x0 + 150) * b.s, cy: (heroY + 130) * b.s, radius: 190 * b.s, color: wc,
		land: 0.1 + countDur*0.8, loop: b.o.Mode != ModeIntro, period: b.period})

	// strip: the stats that explain the headline, each with its own gap
	b.panel(b.rect(pad, stripY, leftW, stripH), 28)
	cw := leftW / float64(perRow)
	for i, c := range cells {
		cx := pad + cw*float64(i%perRow)
		cy := stripY + cellH*float64(i/perRow)
		if i%perRow > 0 {
			b.hair(cx, cy+28, 1, cellH-56)
		}
		if i >= perRow && i%perRow == 0 {
			b.hair(pad+in, cy, leftW-2*in, 1)
		}
		b.textW(wRegular, c.label, cx+in, cy+46, 24, alignLeft, label)
		b.numberW(wBold, c.s.N, cx+in, cy+102, 48, alignLeft, white, b.next(), countDur)
		b.textW(wMedium, c.sub, cx+in, cy+136, 28, alignLeft, c.subColor)
	}

	switch {
	case len(tanks) == 1:
		vehicleReport(b, v, tanks[0], listX, listY, listW, countDur)
	case len(tanks) > 1:
		tankList(b, v, tanks, more, listX, listY, listW, listH, rowH, countDur)
	}

	b.finish()
	// light crosses only the headline plate: it marks the result, and a
	// sweep over the whole card would double what every frame has to encode
	b.sweep(90, 0.3, 0.16)
	b.elems[len(b.elems)-1].(*sweep).clip = b.rect(pad, heroY, leftW, heroH)
}

type cell struct {
	label    string
	s        stat
	sub      string
	subColor rgb
}

// stripCells picks the supporting stats: winrate and damage with their gap
// to career, battles, then rating if the player played any, else tier.
func stripCells(v view) []cell {
	var out []cell
	for _, tag := range []pc.Tag{pc.TagWinrate, pc.TagAvgDamage, pc.TagBattles} {
		if s, ok := find(v.Overview, tag); ok {
			out = append(out, cell{s.Label, s, s.delta(), s.deltaColor()})
		}
	}
	if v.hasRating() {
		r, _ := find(v.Rating, pc.TagRankedRating)
		out = append(out, cell{"Rating", r, rc.GetRatingTierName(float32(r.N.Value)), ratingColor(r.N.Value)})
	} else if s, ok := find(v.Overview, pc.TagAvgTier); ok {
		out = append(out, cell{"Avg tier", s, "", label})
	}
	return out
}

// tankList is one plate of rows, best read top to bottom: name, battles,
// winrate, the WN8 gap and WN8. A bar under each name compares the tanks with
// each other, with a tick at the reference.
func tankList(b *builder, v view, tanks []tank, more int, x, y, w, h, rowH, countDur float64) {
	const in = 28.0
	compact := rowH > 72
	b.panel(b.rect(x, y, w, h), 28)
	R := x + w - in
	showDamage := w >= 1050
	cols := []struct {
		tag  pc.Tag
		head string
		x    float64
	}{
		{pc.TagWN8, "WN8", R},
		{"delta", "VS CAREER", R - 118},
		{pc.TagWinrate, "WINRATE", R - 250},
		{pc.TagBattles, "BATTLES", R - 380},
	}
	if v.Kind == ViewCareer {
		cols[1].head = "VS AVG"
	}
	if showDamage {
		cols = append(cols, struct {
			tag  pc.Tag
			head string
			x    float64
		}{pc.TagAvgDamage, "DAMAGE", R - 500})
	}
	nameR := cols[len(cols)-1].x - 120
	b.textW(wBold, "Tanks", x+in, y+44, 28, alignLeft, white)
	for _, c := range cols {
		if !compact {
			b.textW(wMedium, c.head, c.x, y+42, 20, alignRight, faint)
		}
	}

	scale := 1.0
	for _, t := range tanks {
		s := t.get(pc.TagWN8)
		scale = math.Max(scale, math.Max(s.N.Value, s.Ref.Value))
	}
	scale *= 1.05
	for i, t := range tanks {
		ry := y + 64 + float64(i)*rowH
		if i > 0 {
			b.hair(x+in, ry, w-2*in, 1)
		}
		base := ry + 42
		start := b.next()
		nx := x + in
		b.chip(t.Tier, nx, base, 22, faint, 0.08)
		nx += 50
		hl := v.highlightOf(t)
		hlW := 0.0
		if hl != "" {
			hlW = textWidthW(b, wBold, strings.ToUpper(hl), 20) + 34
		}
		if compact {
			nameR = R - 140
		}
		name, wt := fitName(b, t.Name, 30, nameR-nx-hlW)
		b.textW(wt, name, nx, base, 30, alignLeft, white)
		if hl != "" {
			b.chip(strings.ToUpper(hl), nx+textWidthW(b, wt, name, 30)+12, base-3, 20, rgb{255, 214, 110}, 0.14)
		}
		s := t.get(pc.TagWN8)
		b.bullet(nx, ry+56, nameR-nx, 4, s.N.Value/scale, s.Ref.Value/scale, wn8Color(s.N.Value), start, countDur)
		if compact {
			b.numberW(wBold, s.N, R, base+2, 38, alignRight, wn8Color(s.N.Value), start, countDur)
			b.textW(wRegular, t.get(pc.TagBattles).N.Final+" battles  ·  "+t.get(pc.TagWinrate).N.Final, nx, ry+94, 26, alignLeft, label)
			b.textW(wMedium, s.delta(), R, ry+94, 28, alignRight, s.deltaColor())
			continue
		}
		for _, c := range cols {
			switch c.tag {
			case pc.TagWN8:
				b.numberW(wBold, s.N, c.x, base+2, 38, alignRight, wn8Color(s.N.Value), start, countDur)
			case "delta":
				b.textW(wMedium, s.delta(), c.x, base, 28, alignRight, s.deltaColor())
			default:
				b.numberW(wRegular, t.get(c.tag).N, c.x, base, 28, alignRight, white, start, countDur)
			}
		}
	}
	if more > 0 {
		fy := y + 64 + float64(len(tanks))*rowH
		b.hair(x+in, fy, w-2*in, 1)
		b.textW(wRegular, "+ "+itoa(float64(more))+" more tanks", x+in, fy+38, 26, alignLeft, label)
	}
}

// vehicleReport replaces the list when only one tank was played: there is
// nothing to rank, so the tank gets the same treatment as the overview.
func vehicleReport(b *builder, v view, t tank, x, y, w, countDur float64) {
	const in = 28.0
	b.panel(b.rect(x, y, w, 220), 28)
	b.chip(t.Tier, x+in, y+56, 24, faint, 0.08)
	name, wt := fitName(b, t.Name, 40, w-2*in-60)
	b.textW(wt, name, x+in+56, y+58, 40, alignLeft, white)
	order := []pc.Tag{pc.TagWN8, pc.TagWinrate, pc.TagAvgDamage, pc.TagBattles}
	cw := (w - 2*in) / float64(len(order))
	for i, tag := range order {
		s := t.get(tag)
		cx := x + in + cw*float64(i)
		c := white
		if tag == pc.TagWN8 {
			c = wn8Color(s.N.Value)
		}
		b.textW(wRegular, s.Label, cx, y+110, 24, alignLeft, label)
		b.numberW(wBold, s.N, cx, y+162, 44, alignLeft, c, b.next(), countDur)
		b.textW(wMedium, s.delta(), cx, y+198, 28, alignLeft, s.deltaColor())
	}
}

// fitName returns the name in Medium, or condensed when that does not fit,
// cut with an ellipsis as a last resort.
func fitName(b *builder, name string, size, room float64) (string, weight) {
	if textWidthW(b, wMedium, name, size) <= room {
		return name, wMedium
	}
	r := []rune(name)
	for len(r) > 1 && textWidthW(b, wCond, string(r)+"…", size) > room && textWidthW(b, wCond, string(r), size) > room {
		r = r[:len(r)-1]
	}
	if len(r) == len([]rune(name)) {
		return name, wCond
	}
	return strings.TrimSpace(string(r)) + "…", wCond
}

func itoa(v float64) string { return strconv.Itoa(int(math.Round(v))) }

func textWidthBase(b *builder, s string, size float64) float64 {
	return textWidthW(b, wMedium, s, size)
}

func textWidthW(b *builder, wt weight, s string, size float64) float64 {
	return float64(textWidth(b.w.faceW(wt, size*b.s), s)) / b.s
}

// hair is a one unit divider on a plate.
func (b *builder) hair(x, y, w, h float64) {
	r := b.rect(x, y, w, h)
	if r.Dx() == 0 {
		r.Max.X++
	}
	if r.Dy() == 0 {
		r.Max.Y++
	}
	b.later(func(dst *image.RGBA) { fillRounded(dst, r, r, 0, white, white, 0.08, 0.08) })
}

// chip is a small label on its own plate; y is the text baseline.
func (b *builder) chip(s string, x, y, size float64, c rgb, alpha float64) {
	tw := textWidthW(b, wBold, s, size)
	r := b.rect(x, y-size*1.05, tw+size*0.9, size*1.45)
	b.later(func(dst *image.RGBA) {
		fillRounded(dst, r, r, 6*b.s, c, c, alpha, alpha)
	})
	b.textW(wBold, s, x+size*0.45, y, size, alignLeft, c)
}

// bullet is a bar with a tick at the reference: the fill is this value, the
// tick is what it is compared with.
func (b *builder) bullet(x, y, w, h, frac, ref float64, c rgb, start, dur float64) {
	b.bar(b.rect(x, y, w, h), frac, c, start, dur)
	if ref <= 0 {
		return
	}
	tx := x + w*math.Min(1, ref)
	tick := b.rect(tx-1.5, y-h*0.8, 3, h*2.6)
	b.later(func(dst *image.RGBA) { fillRounded(dst, tick, tick, 1.5*b.s, white, white, 0.85, 0.85) })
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
