package main

import (
	"fmt"
	"image"
	"slices"

	c "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
)

var bands = []string{"Very Bad", "Bad", "Below Average", "Average", "Above Average", "Good", "Very Good", "Great", "Unicum", "Super Unicum"}

func drawReport(r report) image.Image {
	measure := sheet(1, 1)
	w := max(376, measure.width(-14, r.player)+36, measure.width(12, r.view)+measure.width(12, r.date)+52)
	tags := []c.Tag{c.TagBattles, c.TagWinrate, c.TagAvgDamage, c.TagWN8}
	labels := []string{"Battles", "WR", "DMG", "WN8"}
	var widths [4]int
	sum := 0
	for i, t := range tags {
		widths[i] = measure.width(12, labels[i])
		for _, l := range r.rows {
			widths[i] = max(widths[i], measure.width(14, l.values[t]))
		}
		sum += widths[i] + 14
	}
	for _, l := range r.rows {
		w = max(w, measure.width(14, l.name)+sum+32)
	}
	for _, l := range r.awards {
		w = max(w, measure.width(-14, l.name)+207)
	}
	m := sheet(w, 800)
	m.text(16, 16, 12, left, r.view)
	m.text(w-16, 16, 12, right, r.date)
	size := -17
	for m.width(size, r.player) > w-32 {
		size++
	}
	m.text(w/2, 42, size, center, r.player)
	lead := r.modes[0]
	v := lead.values
	score, metric, context := v[c.TagWN8], "WN8", "Tier "+v[c.TagAvgTier]
	if lead.name == "Rating" {
		score, metric, context = v[c.TagRankedRating], "Rating", "Dmg ratio "+v[c.TagDamageRatio]
	}
	size = -54
	for m.width(size, score) > w-228 {
		size++
	}
	m.text(w/2, 84, size, center, score)
	if lead.band != "" {
		metric += " · " + lead.band
	}
	m.text(w/2, 119, 13, center, metric)
	m.text(66, 88, 21, center, v[c.TagWinrate])
	m.text(66, 116, 12, center, "Win rate")
	m.text(w-66, 88, 21, center, v[c.TagAvgDamage])
	m.text(w-66, 116, 12, center, "Avg damage")
	detail := v[c.TagBattles] + " battles     ·     " + context
	if v[c.TagAccuracy] != "" {
		detail += "     ·     " + v[c.TagAccuracy] + " hits     ·     " + v[c.TagDamageRatio] + " dmg ratio"
	}
	m.text(w/2, 146, 12, center, detail)
	y := 164
	if len(r.rows) > 0 {
		x := w - 16
		var stops [4]int
		for i := 3; i >= 0; i-- {
			stops[i] = x
			m.text(x, y+9, 12, right, labels[i])
			x -= widths[i] + 14
		}
		if r.omitted > 0 {
			m.text(16, y+9, 12, left, fmt.Sprintf("Latest %d of %d", len(r.rows), len(r.rows)+r.omitted))
		}
		m.box(16, y+20, w-32, 1, 207)
		y += 24
		h := max(21, 32-len(r.rows)*2)
		for _, l := range r.rows {
			m.text(16, y+h/2, 14, left, l.name)
			for i, t := range tags {
				m.text(stops[i], y+h/2, 14, right, l.values[t])
			}
			if band := slices.Index(bands, l.band) + 1; band > 0 {
				m.box(w-12, y+h/2-6, 3, 12, uint8(230-20*band))
			}
			y += h
			if l.award != "" {
				m.text(16, y+5, 12, left, l.award)
				y += 16
			}
		}
		y += 8
	}
	for _, l := range r.awards {
		m.box(16, y, w-32, 1, 214)
		m.text(16, y+16, 12, left, l.award)
		m.text(16, y+34, -14, left, l.name)
		for i, k := range []int{0, 2, 3} {
			x := w - 16 - (2-i)*55
			m.text(x, y+16, 12, right, labels[k])
			m.text(x, y+34, 14, right, l.values[tags[k]])
		}
		y += 50
	}
	if len(r.modes) > 1 {
		rating := r.modes[1]
		v = rating.values
		m.box(0, y, w, 54, 242)
		m.text(16, y+17, 12, left, "Rating · "+rating.band)
		m.text(16, y+36, -18, left, v[c.TagRankedRating])
		for i, t := range []c.Tag{c.TagBattles, c.TagWinrate, c.TagAvgDamage, c.TagDamageRatio} {
			x := w - 16 - (3-i)*(w-120)/4
			m.text(x, y+17, 12, right, []string{"Battles", "WR", "DMG", "Ratio"}[i])
			m.text(x, y+36, 14, right, v[t])
		}
		y += 54
	}
	return m.Gray.SubImage(image.Rect(0, 0, w*scale, y*scale))
}
