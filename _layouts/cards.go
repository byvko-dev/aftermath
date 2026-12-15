package main

import (
	"fmt"
	"image"
	"slices"

	c "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
)

func cards(r report) image.Image {
	measure := sheet(1, 1)
	half := 244
	for _, l := range r.rows {
		half = max(half, measure.width(15, l.name)+44)
	}
	for _, l := range r.awards {
		half = max(half, (measure.width(-17, l.name)+254)/2)
	}
	half = max(half, (measure.width(-16, r.player)+48)/2)
	width := half*2 + 44
	m := sheet(width, 1250)
	m.box(0, 0, width, 1250, 242)
	m.text(width/2, 27, -16, center, r.player)
	y := 54
	for i, l := range r.modes {
		x, w := 16, half
		if i == 1 {
			x += half + 12
		}
		if len(r.modes) == 1 {
			w = width - 32
		}
		v := l.values
		score, label, context := v[c.TagWN8], "WN8", "Tier "+v[c.TagAvgTier]
		if l.name == "Rating" {
			score, label, context = v[c.TagRankedRating], "Rating", "Ratio "+v[c.TagDamageRatio]
		}
		if l.band != "" {
			label += " · " + l.band
		}
		m.box(x, y, w, 158, 255)
		size := -42
		if i > 0 {
			size = 30
		}
		m.text(x+w/2, y+34, size, center, score)
		m.text(x+w/2, y+64, 14, center, label)
		m.text(x+17, y+100, 19, left, v[c.TagWinrate])
		m.text(x+w-17, y+100, 19, right, v[c.TagAvgDamage]+" dmg")
		m.text(x+17, y+133, 14, left, v[c.TagBattles]+" battles")
		m.text(x+w-17, y+133, 14, right, context)
	}
	y += 170
	v := r.modes[0].values
	if v[c.TagAccuracy] != "" {
		m.text(width/2, y+13, 16, center, v[c.TagAccuracy]+" accuracy      ·      "+v[c.TagDamageRatio]+" damage ratio")
		y += 42
	}
	tags := []c.Tag{c.TagBattles, c.TagWinrate, c.TagAvgDamage, c.TagWN8}
	positions := []int{6, 32, 63, 90}
	if len(r.rows) > 0 {
		for i := 0; i < len(r.rows); i += 2 {
			pair := r.rows[i:min(i+2, len(r.rows))]
			h := 66
			for _, l := range pair {
				if l.award != "" {
					h = 89
				}
			}
			for j, l := range pair {
				x, w := 16+j*(half+12), half
				if len(pair) == 1 {
					w = width - 32
				}
				m.box(x, y, w, h, 255)
				m.text(x+14, y+19, 15, left, l.name)
				if band := slices.Index(bands, l.band) + 1; band > 0 {
					m.box(x+w-18, y+13, 5, 12, uint8(227-20*band))
				}
				if l.award != "" {
					m.text(x+14, y+40, 13, left, l.award)
				}
				for k, t := range tags {
					m.text(x+14+(w-28)*positions[k]/100, y+h-19, 16, center, l.values[t])
				}
			}
			y += h + 11
		}
		count := 2
		if len(r.rows)%2 == 1 {
			count = 1
		}
		for j := range count {
			x, w := 16+j*(half+12), half
			if count == 1 {
				w = width - 32
			}
			for k, t := range []string{"Battles", "WR", "DMG", "WN8"} {
				m.text(x+14+(w-28)*positions[k]/100, y+6, 13, center, t)
			}
		}
		y += 31
	}
	for _, l := range r.awards {
		m.box(16, y, width-32, 74, 255)
		m.text(32, y+22, 14, left, l.award)
		m.text(32, y+49, -17, left, l.name)
		for i, t := range []c.Tag{c.TagBattles, c.TagAvgDamage, c.TagWN8} {
			x := width - 182 + i*62
			m.text(x, y+23, 13, center, []string{"Battles", "DMG", "WN8"}[i])
			m.text(x, y+49, 17, center, l.values[t])
		}
		y += 85
	}
	if r.omitted > 0 {
		r.view += fmt.Sprintf(" · %d of %d", len(r.rows), len(r.rows)+r.omitted)
	}
	m.text(18, y+14, 14, left, r.view)
	m.text(width-18, y+14, 14, right, r.date)
	return compose(m, y+39, r.modes[0], r.rows, "Cards")
}
