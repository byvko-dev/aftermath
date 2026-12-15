package main

import (
	"fmt"
	c "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	"image"
	"slices"
	"strings"
)

var columns = []c.Tag{c.TagBattles, c.TagWinrate, c.TagAvgDamage, c.TagWN8}
var captions = map[c.Tag]string{c.TagBattles: "Battles", c.TagWinrate: "Win rate", c.TagAvgDamage: "Avg dmg", c.TagWN8: "WN8", c.TagAvgTier: "Avg tier", c.TagDamageRatio: "Dmg ratio", c.TagAccuracy: "Accuracy"}

func drawReport(r report, pair bool) image.Image {
	measure := sheet(1, 1)
	w := max(364, measure.width(-14, r.player)+24, measure.width(-12, r.view)+measure.width(12, r.date)+36)
	var widths [4]int
	sum := 0
	for i, t := range columns {
		widths[i] = measure.width(11, captions[t]) + 10
		for _, l := range r.rows {
			widths[i] = max(widths[i], measure.width(-14, l.values[t])+10)
		}
		sum += widths[i]
	}
	for _, l := range r.rows {
		name := measure.width(-13, l.name)
		if pair && len(r.rows) > 1 {
			w = max(w, 2*max(name+14, sum)+22)
		} else {
			w = max(w, name+sum+32)
		}
	}
	for _, l := range r.awards {
		w = max(w, measure.width(-14, l.name)+192)
	}
	m := sheet(w, 800)
	size := -17
	for measure.width(size, r.player) > w-24 {
		size++
	}
	m.text(12, 16, size, left, r.player)
	m.text(12, 35, -12, left, r.view)
	m.text(w-12, 35, 12, right, r.date)
	y := 48
	if pair {
		y = m.panels(r.modes, w, y)
	} else {
		for _, l := range r.modes {
			y = m.strip(l, w, y)
		}
	}
	if len(r.rows) > 0 {
		if pair && len(r.rows) > 1 {
			half := (w - 22) / 2
			m.numbers(8, y+10, half, widths, line{})
			m.numbers(14+half, y+10, half, widths, line{})
			y += 20
			for i, l := range r.rows {
				x := 8 + i%2*(half+6)
				if i%2 == 0 && i == len(r.rows)-1 {
					m.box(x, y, w-16, 29, 242)
					m.text(x+6, y+14, -13, left, l.name)
					m.numbers(14+half, y+14, half, widths, l)
					y += 33
					break
				}
				m.box(x, y, half, 41, 242)
				m.text(x+6, y+10, -13, left, l.name)
				m.numbers(x, y+28, half, widths, l)
				if i%2 == 1 || i == len(r.rows)-1 {
					y += 45
				}
			}
		} else {
			m.text(12, y+12, -12, left, "Recent tanks")
			m.numbers(w-8-sum, y+12, sum, widths, line{})
			y += 23
			for i, l := range r.rows {
				h := 21
				if len(r.rows) < 7 {
					h = 29
				}
				nameY := y + h/2
				if l.award != "" {
					h = 34
					nameY = y + 10
				}
				if i%2 == 0 {
					m.box(6, y, w-12, h, 243)
				}
				m.text(12, nameY, -13, left, l.name)
				if l.award != "" {
					m.text(12, y+25, 12, left, l.award)
				}
				m.numbers(w-8-sum, y+h/2, sum, widths, l)
				y += h
			}
		}
		if r.omitted > 0 {
			m.text(12, y+10, 12, left, fmt.Sprintf("%d more tanks included in totals", r.omitted))
			y += 20
		}
		if pair && len(r.rows) > 1 {
			for _, l := range r.rows {
				if l.award != "" {
					m.text(12, y+11, 12, left, l.award)
					m.text(w-12, y+11, -12, right, l.name)
					y += 18
				}
			}
		}
	}
	for _, l := range r.awards {
		y += 4
		m.box(8, y, w-16, 48, 242)
		m.text(14, y+14, 12, left, l.award)
		m.text(14, y+32, -14, left, l.name)
		for i, t := range []c.Tag{c.TagBattles, c.TagAvgDamage, c.TagWN8} {
			x := w - 124 + 54*i
			m.text(x, y+14, 11, right, captions[t])
			m.text(x, y+32, -15, right, l.values[t])
		}
		y += 48
	}
	if strings.HasPrefix(r.view, "Session") && len(r.rows) > 0 {
		m.text(12, y+14, 11, left, "↑ ↓ vs prior career")
		m.text(w-12, y+14, 11, right, "Bar = WN8 band")
		y += 20
	}
	return m.Gray.SubImage(image.Rect(0, 0, w*scale, (y+8)*scale))
}

func (m canvas) numbers(x, y, w int, widths [4]int, l line) {
	extra := w
	for _, n := range widths {
		extra -= n
	}
	for i, t := range columns {
		x += widths[i] + extra/4
		if l.values == nil {
			m.text(x-5, y, 11, right, captions[t])
			continue
		}
		m.text(x-5, y, -14, right, l.values[t])
		if t == c.TagWN8 && l.band != "" {
			band := 1 + slices.Index([]string{"Very Bad", "Bad", "Below Average", "Average", "Above Average", "Good", "Very Good", "Great", "Unicum", "Super Unicum"}, l.band)
			m.box(x-35, y+8, 30, 2, 203)
			m.box(x-35, y+8, 3*band, 2, 52)
		}
	}
}

func (l line) heading() (string, string, c.Tag) {
	if l.name == "Rating" {
		return "Rating", l.values[c.TagRankedRating], c.TagDamageRatio
	}
	return "WN8", l.values[c.TagWN8], c.TagAvgTier
}

func (m canvas) strip(l line, w, y int) int {
	label, value, last := l.heading()
	m.box(8, y, w-16, 47, 235)
	m.text(15, y+15, -23, left, value)
	m.text(15+m.width(-23, value)+5, y+16, 11, left, label)
	m.text(15, y+35, 12, left, l.band)
	for i, t := range []c.Tag{c.TagBattles, c.TagWinrate, c.TagAvgDamage, last} {
		x := w - 15 - (3-i)*(w-110)/4
		m.text(x, y+15, -15, right, l.values[t])
		m.text(x, y+35, 11, right, captions[t])
	}
	y += 50
	if l.values[c.TagAccuracy] != "" {
		m.text(15, y+10, 13, left, "Accuracy   "+l.values[c.TagAccuracy])
		m.text(w-15, y+10, 13, right, "Damage ratio   "+l.values[c.TagDamageRatio])
		y += 25
	}
	return y
}

func (m canvas) panels(modes []line, w, y int) int {
	width := (w-10)/len(modes) - 6
	height := 93
	for i, l := range modes {
		x := 8 + i*(width+6)
		label, value, last := l.heading()
		m.box(x, y, width, height, 235)
		m.text(x+8, y+12, -12, left, label)
		m.text(x+width-8, y+12, 12, right, l.band)
		m.text(x+8, y+35, -25, left, value)
		m.text(x+width-8, y+35, 13, right, l.values[c.TagBattles]+" battles")
		for j, t := range []c.Tag{c.TagWinrate, c.TagAvgDamage, last} {
			mid := x + (2*j+1)*width/6
			m.text(mid, y+62, -14, center, l.values[t])
			m.text(mid, y+80, 11, center, captions[t])
		}
	}
	if modes[0].values[c.TagAccuracy] != "" {
		m.text(15, y+height+14, 13, left, "Regular accuracy   "+modes[0].values[c.TagAccuracy])
		m.text(w-15, y+height+14, 13, right, "Regular dmg ratio   "+modes[0].values[c.TagDamageRatio])
		height += 25
	}
	return y + height + 4
}
