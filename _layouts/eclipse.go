package main

import (
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"strings"

	c "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
)

var (
	ivory   = rgb(0xfff6df)
	gold    = rgb(0xefd09b)
	brass   = rgb(0x9a805e)
	mist    = rgb(0xc2d0e1)
	serif   = font{"Baskerville", 28, 0}
	caption = font{"Avenir Next Medium", 14, 0}
	vessel  = font{"Avenir Next Demi-Bold", 17, 0}
	figures = font{"Avenir Next Medium", 18, 0}
)

func (p page) star(x, y, r float64) {
	for i := 0; i < 4; i++ {
		p.Push()
		p.Translate(x, y)
		p.Rotate(float64(i) * math.Pi / 2)
		p.poly(gold, -.17*r, 0, 0, -r, .17*r, 0)
		p.Pop()
	}
}

// The disc masks the corona. Varying the radial falloff with angle makes
// fine rays between the long flares without placing light behind the score.
func (p page) sky(x, y, r float64) {
	rng := rand.New(rand.NewPCG(122, 717))
	byteOf := func(n float64) uint8 { return uint8(max(0, min(255, n))) }
	for j := range p.dst.Rect.Dy() {
		for i := range p.dst.Rect.Dx() {
			u, v := (float64(i)/scale-x)/r, (float64(j)/scale-y)/r
			d := math.Sqrt(u*u + v*v)
			n := rng.Float64()*8 - 4
			b := .14 + .55*math.Exp(-.4*d*d) + .075*math.Sin(u+v)
			t := 0.
			if d < 1 {
				b = .06 + .3*math.Pow(d, 6) + .11*v*v
			} else if d < 2.1 {
				a := math.Atan2(v, u)
				k := d - 1
				rays := .62 + .16*math.Sin(21*a+3*k) + .16*math.Cos(49*a-7*k) + .09*math.Cos(177*a) + .11*math.Sin(331*a)
				hot := math.Exp(-5 * (1 + math.Cos(a-.61)))
				t = (.8 + 1.75*hot) * (.34*math.Exp(-k*6)*rays + .37*math.Exp(-k*28) + .75*math.Exp(-k*145))
				b += .3 * rays * math.Exp(-k*2)
			}
			p.dst.SetRGBA(i, j, color.RGBA{byteOf(5 + 15*b + 288*t + n), byteOf(10 + 39*b + 176*t + n), byteOf(21 + 71*b + 72*t + n), 255})
		}
	}
	w, h := float64(p.dst.Rect.Dx())/scale, float64(p.dst.Rect.Dy())/scale
	for range int(w * h / 370) {
		xx, yy := rng.Float64()*w, rng.Float64()*h
		d := math.Hypot(xx-x, yy-y) / r
		if d < 1 {
			continue
		}
		alpha := .11
		if d < 1.7 {
			alpha = .65
		}
		p.SetRGBA(1, .93, .76, alpha*rng.Float64())
		p.DrawCircle(xx, yy, .18+.84*rng.Float64())
		p.Fill()
	}
	for _, rr := range []float64{1., 1.09, 1.26} {
		p.SetColor(brass)
		p.SetLineWidth(.7)
		if rr == 1 {
			p.SetColor(gold)
			p.SetLineWidth(1.25)
		}
		p.DrawCircle(x, y, r*rr)
		p.Stroke()
	}
	for i := range 120 {
		a := float64(i) * math.Pi / 60
		sn, cs := math.Sincos(a)
		outer := 1.15
		if i%5 == 0 {
			outer = 1.225
		}
		p.SetColor(brass)
		p.DrawLine(x+cs*r*1.09, y+sn*r*1.09, x+cs*r*outer, y+sn*r*outer)
		p.Stroke()
		if i%30 == 0 {
			p.star(x+cs*r*1.26, y+sn*r*1.26, 9)
		}
	}
	p.star(x-r*.82, y-r*.572, 19)
	p.star(x+r*1.03, y+r*.72, 6)
	p.SetColor(brass)
	p.SetLineWidth(.85)
	p.DrawRectangle(9, 9, w-18, h-18)
	p.Stroke()
	for _, xx := range []float64{9, w - 9} {
		for _, yy := range []float64{9, h - 9} {
			p.star(xx, yy, 8)
		}
	}
}

func (p page) divider(x, y, w float64) {
	p.rule(brass, x, y, w/2-10, .7)
	p.rule(brass, x+w/2+10, y, w/2-10, .7)
	p.star(x+w/2, y, 6)
}
func (p page) reading(l line, k c.Tag, x, y, size float64) {
	p.stat(font{serif.face, size, 0}, ivory, x, y, middle, l, k, true)
	p.text(caption, mist, x, y+size*.48+9, middle, labels[k])
}

func eclipse(r report) image.Image {
	a := r.modes[0]
	score, kind, context := a.lead()
	split := len(r.rows) >= 4
	tall := len(r.rows) >= 7 && len(r.modes) > 1
	leftWidth := 275.
	listWidth := 268.
	pitch := max(54., 84-3*float64(len(r.rows)))
	rowHeight := 0.
	for _, l := range r.rows {
		listWidth = max(listWidth, vessel.width(l.name)+36)
		rowHeight += pitch
		if l.award != "" {
			rowHeight += 19
		}
	}
	info := r.view + "   ·   " + r.date
	w := max(516., vessel.width(r.player)+56, caption.width(info)+56)
	for _, l := range r.awards {
		w = max(w, vessel.width(l.name)+276)
	}
	centerX, centerY, radius := w/2, 199., 83.
	bottom := 322.
	// Standouts older than the ten recent rows can use the space that
	// rating normally occupies, without extending the whole image.
	sideAwards := split && len(r.modes) == 1 && len(r.awards) > 0
	if split {
		if sideAwards {
			for _, l := range r.awards {
				leftWidth = max(leftWidth, vessel.width(l.name)+56)
			}
		}
		w = max(w, leftWidth+listWidth+32)
		leftWidth = w - listWidth - 32
		bottom = 82 + max(370., rowHeight+28)
		centerX, centerY = leftWidth/2+3, 207
		if tall {
			radius = min(88, (bottom-415)/2.6)
			centerY = 100 + radius*1.32
		}
		if sideAwards {
			bottom = max(bottom, 448+float64(len(r.awards))*111)
		}
	} else if len(r.rows) > 0 {
		bottom += 98 * float64(len(r.rows))
		for _, l := range r.rows {
			if l.award != "" {
				bottom += 23
			}
		}
	}
	h := bottom + float64(len(r.awards))*86 + 24
	if sideAwards {
		h = bottom + 24
	}
	if len(r.modes) > 1 && !tall {
		h += 88
	}
	p := newPage(w, h)
	p.sky(centerX, centerY, radius)
	p.text(font{"Baskerville Semi-Bold", 23, 0}.fit(r.player, w-54), ivory, w/2, 35, middle, r.player)
	p.text(caption, gold, w/2, 61, middle, info)
	p.text(caption, gold, centerX, centerY-radius*.48, middle, strings.ToUpper(kind))
	p.text(font{"Baskerville", radius * .85, 0}.fit(score, radius*1.62), ivory, centerX, centerY, middle, score)
	p.text(font{"Baskerville Italic", 19, 0}.fit(a.band, radius*1.48), gold, centerX, centerY+radius*.51, middle, a.band)
	if split {
		top := centerY + radius*1.32 + 23
		for i, k := range []c.Tag{c.TagWinrate, c.TagAvgDamage, c.TagBattles, context} {
			size := 31.
			if i > 1 {
				size = 25
			}
			p.reading(a, k, centerX+(float64(i%2)-.5)*leftWidth*.44, top+float64(i/2)*66, size)
		}
		if tall {
			y := (top + 105 + bottom - 170) / 2
			p.divider(30, y, leftWidth-52)
			l := r.modes[1]
			p.text(serif, ivory, centerX, y+31, middle, l.values[c.TagRankedRating])
			p.text(caption, gold, centerX, y+55, middle, "Rating  ·  "+l.band)
			for i, k := range overview {
				p.reading(l, k, centerX+(float64(i%2)-.5)*leftWidth*.44, y+88+float64(i/2)*52, 23)
			}
		}
		if sideAwards {
			for i, l := range r.awards {
				y := 448 + float64(i)*111
				p.divider(30, y, leftWidth-52)
				p.text(font{"Baskerville Italic", 18, 0}, gold, centerX, y+21, middle, l.award)
				p.text(vessel, ivory, centerX, y+45, middle, l.name)
				for j, k := range []c.Tag{c.TagBattles, c.TagAvgDamage, c.TagWN8} {
					p.reading(l, k, centerX+float64(j-1)*78, y+72, 22)
				}
			}
			r.awards = nil
		}
		x := leftWidth
		y := 88 + (bottom-88-rowHeight-26)/2
		cols := []c.Tag{c.TagBattles, c.TagWinrate, c.TagAvgDamage, c.TagWN8}
		stops := []float64{.1, .36, .64, .895}
		for i, k := range cols {
			p.text(caption, mist, x+listWidth*stops[i], y, middle, labels[k])
		}
		y += 16
		for _, l := range r.rows {
			p.rule(rgb(0x485165), x, y, listWidth, .75)
			off := (pitch - 23) / 2
			p.text(vessel, ivory, x, y+off, left, l.name)
			p.SetColor(l.mark)
			p.DrawCircle(x+listWidth-6, y+off, 5)
			p.Fill()
			if l.award != "" {
				y += 19
				p.text(font{"Baskerville Italic", 17, 0}, gold, x, y+off, left, l.award)
			}
			for i, k := range cols {
				p.stat(figures, mist, x+listWidth*stops[i], y+off+24, middle, l, k, true)
			}
			y += pitch
		}
	} else {
		for i, k := range []c.Tag{c.TagWinrate, c.TagAvgDamage, c.TagBattles, context, c.TagAccuracy, c.TagDamageRatio} {
			if i > 3 && a.values[c.TagAccuracy] == "" {
				break
			}
			size := 25.
			if i < 2 {
				size = 32
			}
			y := 146. + float64(i/2)*65
			if a.values[c.TagAccuracy] != "" {
				y -= 28
			}
			p.reading(a, k, centerX+(float64(i%2)-.5)*(w/2+82), y, size)
		}
		y := 322.
		for _, l := range r.rows {
			p.divider(32, y, w-64)
			if l.award != "" {
				p.text(font{"Baskerville Italic", 18, 0}, gold, w/2, y+23, middle, l.award)
				y += 23
			}
			p.text(vessel, gold, w/2, y+23, middle, l.name)
			for j, k := range []c.Tag{c.TagBattles, c.TagWinrate, c.TagAvgDamage, c.TagWN8} {
				p.reading(l, k, 32+(w-64)*(float64(j)+.5)/4, y+53, 24)
			}
			p.SetColor(l.mark)
			p.DrawCircle(w/2+vessel.width(l.name)/2+14, y+23, 5)
			p.Fill()
			y += 98
		}
	}
	y := bottom
	for _, l := range r.awards {
		p.divider(32, y, w-64)
		p.text(font{"Baskerville Italic", 19, 0}, gold, 32, y+29, left, l.award)
		p.text(vessel, ivory, 32, y+56, left, l.name)
		for i, k := range []c.Tag{c.TagBattles, c.TagAvgDamage, c.TagWN8} {
			p.reading(l, k, w-221+float64(i)*78, y+33, 23)
		}
		y += 86
	}
	if len(r.modes) > 1 && !tall {
		l := r.modes[1]
		p.divider(32, y, w-64)
		p.text(serif, ivory, 94, y+36, middle, l.values[c.TagRankedRating])
		p.text(caption, gold, 94, y+61, middle, "Rating  ·  "+l.band)
		for i, k := range overview {
			p.reading(l, k, 169+(w-193)*(.5+float64(i))/4, y+36, 23)
		}
	}
	return p.dst
}
