package main

import (
	"image"
	"math"
	"math/rand/v2"
	"strings"

	c "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
)

var (
	carbon = rgb(0x181818)
	paper  = rgb(0xfff9e9)
	red    = rgb(0xf53b1a)
	small  = font{"Avenir Next Condensed Bold", 15, 0}
	driver = font{"Avenir Next Condensed Bold", 20, 0}
	timing = font{"DIN Alternate Bold", 21, 0}
)

// A stretched chequered flag separates the number plate from the timing strip.
func (p page) flag(x, y, h float64) {
	for i := 0; i < int(h*scale); i++ {
		t := float64(i) / (scale * h)
		a := x - 73*t + 9*math.Sin(6*t)
		dx := 17 + 4*math.Cos(8*t)
		phase := 9*t + .35*math.Sin(11*t)
		for j := 0; j < 4; j++ {
			for k := 0; k < int(dx*scale); k++ {
				u := float64(j) + float64(k)/(dx*scale)
				fill := paper
				if (j+int(math.Floor(phase+.15*u+.17*math.Sin(2*u+6*t))))%2 == 0 {
					fill = carbon
				}
				p.dst.Set(int((a+dx*u)*scale), int(y*scale)+i, fill)
			}
		}
	}
}

func apex(r report) image.Image {
	a := r.modes[0]
	score, kind, context := a.lead()
	tags := []c.Tag{c.TagBattles, c.TagWinrate, c.TagAvgDamage, c.TagWN8}
	cols := []float64{61, 88, 76, 80}
	title := font{"Avenir Next Condensed Demi-Bold", 19, 0}
	nameWidth := 0.
	for _, l := range r.rows {
		nameWidth = max(nameWidth, title.width(l.name))
		for i, k := range tags {
			cols[i] = max(cols[i], timing.width(l.values[k])+24)
		}
	}
	date := font{"DIN Alternate Bold", 15, 0}
	infoWidth := max(small.width(strings.ToUpper(r.view)), date.width(r.date))
	w := max(550., nameWidth+42+cols[0]+cols[1]+cols[2]+cols[3], driver.width(r.player)+infoWidth+106)
	for _, l := range r.awards {
		w = max(w, title.width(l.name)+273)
	}
	hero := 166.
	if len(r.rows) == 0 {
		hero = 194
	}
	y := 48 + hero
	extras := []c.Tag{c.TagBattles, context}
	if a.values[c.TagAccuracy] != "" {
		extras = append(extras, c.TagAccuracy, c.TagDamageRatio)
	}
	if len(extras) > 2 {
		y += 58
	}
	pitch := max(30., 46-float64(len(r.rows))*1.6)
	h := y + float64(len(r.awards))*77
	if len(extras) == 2 {
		h += 36
	}
	if len(r.rows) > 0 {
		h += 44 + pitch*float64(len(r.rows))
		for _, l := range r.rows {
			if l.award != "" {
				h += 15
			}
		}
	}
	if len(r.modes) > 1 {
		h += 78
	}
	p := newPage(w, h)
	p.SetColor(paper)
	p.Clear()
	for i := range 3 {
		x := 20 + float64(i)*9
		p.poly(red, x, 34, x+9, 14, x+15, 14, x+6, 34)
	}
	p.text(driver, carbon, 63, 24, left, r.player)
	p.text(small, carbon, w-20, 16, right, strings.ToUpper(r.view))
	p.text(date, rgb(0x605d57), w-20, 33, right, r.date)
	p.rule(red, 0, 48, w, hero)
	split := w - 224
	p.poly(carbon, split+30, 48, w, 48, w, 48+hero, split-43, 48+hero)
	p.flag(split, 48, hero)
	n := font{"Impact", hero * .71, .23}.fit(score, split-78)
	x := 24 + (split-90-n.width(score))/2
	cy := 48 + hero*.425
	for i := 8.; i > 0; i-- {
		p.text(n, carbon, x-i, cy+i, left, score)
	}
	p.text(n, paper, x, cy, left, score)
	cap := strings.ToUpper(kind + "    /    " + a.band)
	if a.band == "" {
		cap = strings.ToUpper(kind)
	}
	p.text(font{"Avenir Next Condensed Heavy", 19, .2}.fit(cap, split-100), carbon, x+n.width(score)/2-9, 48+hero*.86, middle, cap)
	for i, k := range []c.Tag{c.TagWinrate, c.TagAvgDamage} {
		xx := w - 82 - float64(i)*30
		yy := 48 + hero*(.24+.42*float64(i))
		p.stat(font{"DIN Condensed Bold", 43, .12}, paper, xx, yy, middle, a, k, true)
		p.text(small, paper, xx, yy+27, middle, strings.ToUpper(labels[k]))
	}
	if len(extras) == 2 {
		p.poly(carbon, 0, y, w, y, w, y+36, 0, y+36)
		for i, k := range extras {
			xx := w * (.25 + .5*float64(i))
			p.text(small, paper, xx-6, y+18, right, strings.ToUpper(labels[k]))
			p.stat(timing, paper, xx+6, y+18, left, a, k, true)
		}
		y += 36
	} else {
		for i, k := range extras {
			xx := w * (.5 + float64(i)) / 4
			p.text(small, carbon, xx, y-15, middle, strings.ToUpper(labels[k]))
			p.stat(timing, carbon, xx, y-38, middle, a, k, false)
		}
	}
	if len(r.rows) > 0 {
		var stops [4]float64
		edge := w - 8
		for i := 3; i >= 0; i-- {
			stops[i] = edge - cols[i]/2
			edge -= cols[i]
			p.text(small, carbon, stops[i], y+21, middle, strings.ToUpper(labels[tags[i]]))
		}
		p.rule(carbon, 20, y+34, w-40, 2)
		y += 36
		for i, l := range r.rows {
			rh := pitch
			if l.award != "" {
				rh += 15
			}
			mid := y + rh/2
			if i > 0 {
				p.rule(rgb(0xc4bdaf), 20, y, w-40, .9)
			}
			ty := mid
			if l.award != "" {
				ty -= 8
				p.text(font{"Avenir Next Condensed Heavy", 14, .2}, rgb(0xc02a10), 20, ty+18, left, strings.ToUpper(l.award))
			}
			p.text(title, carbon, 20, ty, left, l.name)
			for j, k := range tags {
				f, ink := timing, carbon
				if k == c.TagWN8 {
					x := stops[j]
					p.poly(carbon, x-34, mid+12, x-25, mid-12, x+35, mid-12, x+26, mid+12)
					p.poly(l.mark, x-34, mid+12, x-25, mid-12, x-19, mid-12, x-28, mid+12)
					f, ink = font{"DIN Alternate Bold", 19, .15}, paper
				}
				p.stat(f, ink, stops[j], mid, middle, l, k, k == c.TagWN8)
			}
			y += rh
		}
		y += 8
	}
	for _, l := range r.awards {
		p.rule(carbon, 20, y, w-40, 1.5)
		p.text(font{"Avenir Next Condensed Heavy", 16, .2}, rgb(0xc02a10), 20, y+24, left, strings.ToUpper(l.award))
		p.text(title, carbon, 20, y+49, left, l.name)
		for i, k := range []c.Tag{c.TagBattles, c.TagAvgDamage, c.TagWN8} {
			xx := w - 202 + float64(i)*72
			p.text(small, carbon, xx, y+25, middle, strings.ToUpper(labels[k]))
			p.text(timing, carbon, xx, y+49, middle, l.values[k])
		}
		y += 77
	}
	if len(r.modes) > 1 {
		l := r.modes[1]
		p.rule(carbon, 0, y, w, 78)
		p.poly(red, 0, y, 168, y, 136, y+78, 0, y+78)
		p.text(font{"Impact", 39, .23}, paper, 75, y+28, middle, l.values[c.TagRankedRating])
		p.text(small, carbon, 70, y+60, middle, strings.ToUpper("Rating / "+l.band))
		for i, k := range overview {
			xx := 166 + (w-174)*(.5+float64(i))/4
			p.stat(timing, paper, xx, y+30, middle, l, k, true)
			p.text(small, rgb(0xcec9c1), xx, y+55, middle, strings.ToUpper(labels[k]))
		}
	}
	// Fine ink grain on the three flat inks.
	noise := rand.New(rand.NewPCG(79, 54))
	for i := 0; i < len(p.dst.Pix); i += 4 {
		v := noise.IntN(21) - 10
		for j := range 3 {
			p.dst.Pix[i+j] = uint8(max(0, min(255, int(p.dst.Pix[i+j])+v)))
		}
	}
	return p.dst
}
