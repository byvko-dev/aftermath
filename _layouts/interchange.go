package main

import (
	"math"

	c "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
)

const (
	trackPitch   = 40.
	ticketHeight = 132.
	ticketMargin = 22.
)

// Use the first metric that actually moved against this tank's baseline.
func (l line) direction() int {
	for _, k := range []c.Tag{wn, dmg, wr} {
		if l.delta[k] != 0 {
			return l.delta[k]
		}
	}
	return 0
}

// Keep the numbers in one line per vehicle. The name and figures meet at
// their station, so even a very wide label has an unambiguous reading order.
func (m *network) interchange() {
	x := max(382., m.nameWidth+109)
	m.measure(x + max(513, m.valuesWidth+91))
	if m.a.name == "Rating" {
		m.begin(m.header + ticketHeight + 2*ticketMargin)
		m.ticket(m.a, m.header+ticketMargin)
		return
	}
	upper, lower := []c.Tag{games, tier}, []c.Tag{wr, dmg}
	if m.a.values[c.TagAccuracy] != "" {
		upper = append(upper, c.TagAccuracy)
		lower = append(lower, c.TagDamageRatio)
	}
	base := m.header + 244
	y := base + 10
	pitch := max(45., 82-5*float64(len(m.vehicles)))
	var stops []float64
	if len(m.vehicles) > 0 {
		y += 89
	}
	for _, l := range m.vehicles {
		stops = append(stops, y+pitch/2)
		y += pitch
		if l.award != "" {
			y += 22
		}
	}
	footer := y + 24
	bottom := footer
	if m.b.name != "" {
		bottom += ticketHeight + ticketMargin
	}
	m.begin(bottom)
	if m.design != "plain" {
		m.backer()
	}
	m.junction(x, base, footer, bottom)
	if m.b.name != "" {
		m.ticket(m.b, footer)
	}
	m.score(m.a, (x-20)/2, m.header+91, x-84, 100, navy, navy)
	dx := (m.w - x - 68) / float64(len(lower))
	for j, k := range lower {
		cx := x + 47 + dx*(float64(j)+.5)
		m.value(m.a, upper[j], cx, base-180, dx-5, 35, navy)
		m.value(m.a, k, cx, base-84, dx-5, 35, navy)
		ink := m.overview
		switch m.a.delta[k] {
		case 1:
			ink = m.green
		case -1:
			ink = m.red
		}
		m.stop(cx, base, ink)
	}
	if len(stops) == 0 {
		return
	}
	w := m.w - x - 91
	m.columns(x+60, w, base+67, nil)
	for i, l := range m.vehicles {
		cy := stops[i]
		if l.award != "" {
			m.text(legend, rgb(muted), x-77, cy+28, right, l.award)
		}
		d := l.direction()
		sx := x + float64(d+1)*trackPitch/2
		ink := l.bandColor()
		if m.design == "numbers" {
			ink = navy
		}
		if d == 0 {
			m.transfer(x, x+trackPitch, cy)
			if m.design != "numbers" {
				m.stationRing(sx, cy, ink)
			}
		} else {
			m.stop(sx, cy, ink)
		}
		m.text(station, rgb(navy), x-77, cy, right, l.name)
		if l.vehicleTier != "" {
			m.box(x-64, cy-14, 34, 28, 6, navy)
			m.txt(bold, 20, stock, x-47, cy, middle, l.vehicleTier)
		}
		m.columns(x+60, w, cy, &l)
	}
}

func (m *network) junction(x, y, footer, bottom float64) {
	const step = trackPitch / math.Sqrt2
	gx := x - 6
	overviewX := gx - 14
	m.rail(m.overview, overviewX, m.header, overviewX, y-2*step-14, gx+2*step, y, m.w, y)
	m.stop(overviewX, m.header+91, m.a.bandColor())
	if len(m.vehicles) == 0 {
		return
	}

	// Both bends share their arc centers. Changing only the radius keeps
	// the distance between tracks constant all the way around each bend.
	const inner = 32.
	const outer = inner + trackPitch
	const diagonal = outer / math.Sqrt2
	for i, ink := range []uint32{m.red, m.green} {
		offset := float64(i) * trackPitch
		r := inner + offset
		entry := y - 28 + diagonal - r
		// Start a full ferry dash at the edge without shifting the pattern
		// above the ticket when ranked battles are present.
		if bottom > footer {
			m.MoveTo(x+offset, bottom)
			m.LineTo(x+offset, footer)
		}
		m.MoveTo(x+offset, footer)
		m.DrawArc(x-inner, y+x-inner-gx+2*diagonal, r, 0, -math.Pi/4)
		m.DrawArc(gx-28-diagonal, y-28+diagonal, r, -math.Pi/4, -math.Pi/2)
		m.LineTo(0, entry)
		m.strokeRoute(ink)
		if m.design == "signs" {
			m.dot(42, entry, 16, ink)
			m.rule(rgb(stock), 32, entry-2, 20, 4)
			if ink == m.green {
				m.rule(rgb(stock), 40, entry-10, 4, 20)
			}
		}
	}
	m.path(8, navy, gx-step, y+step, gx+step, y-step)
	for _, offset := range []float64{-step, 0, step} {
		m.dot(gx+offset, y-offset, 15, navy)
		m.dot(gx+offset, y-offset, 8.5, stock)
	}
}
