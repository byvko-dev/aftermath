package main

import (
	"math"

	c "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
)

const trackPitch = 40.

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
	upper, lower := []c.Tag{games, tier}, []c.Tag{wr, dmg}
	if m.a.name == "Rating" {
		upper[1] = c.TagDamageRatio
	} else if m.a.values[c.TagAccuracy] != "" {
		upper = append(upper, c.TagAccuracy)
		lower = append(lower, c.TagDamageRatio)
	}
	x := max(382., m.nameWidth+69)
	m.measure(x + max(513, m.valuesWidth+91))
	base := m.header + 244
	y := base + 10
	pitch := max(45., 82-5*float64(len(m.vehicles)))
	var stops []float64
	if len(m.vehicles) > 0 {
		y += 89
	}
	for _, l := range m.vehicles {
		h := pitch
		if l.award != "" {
			h += 22
		}
		stops = append(stops, y+h/2)
		y += h
	}
	if len(stops) > 0 {
		y += 42
	}
	footer := y + 24
	bottom := footer
	if m.b.name != "" {
		bottom += 126
	}
	m.begin(bottom)
	m.junction(x, base, footer)
	m.score(m.a, x/2, m.header+91, x-84, 100, navy, navy)
	dx := (m.w - x - 68) / float64(len(lower))
	figures := m.a
	figures.delta = nil // The stations below these values carry their comparisons.
	for j, k := range lower {
		cx := x + 47 + dx*(float64(j)+.5)
		m.value(m.a, upper[j], cx, base-180, dx-5, 35, navy)
		m.value(figures, k, cx, base-84, dx-5, 35, navy)
		ink := uint32(blueLine)
		switch m.a.delta[k] {
		case 1:
			ink = greenLine
		case -1:
			ink = redLine
		}
		m.stop(cx, base, ink)
	}
	if m.b.name != "" {
		m.rule(rgb(navy), 0, footer, m.w, 126)
		m.score(m.b, 114, footer+47, 190, 57, stock, 0xbee6e3)
		dx := (m.w - 238) / 4
		for i, k := range overview {
			m.value(m.b, k, 218+(float64(i)+.5)*dx, footer+50, dx, 29, stock)
		}
	}
	if len(stops) == 0 {
		return
	}
	w := m.w - x - 91
	m.columns(x+60, w, base+67, nil)
	for i, l := range m.vehicles {
		cy, ty := stops[i], stops[i]
		if l.award != "" {
			ty -= 13
			m.text(legend, rgb(muted), x-35, ty+28, right, l.award)
		}
		d := l.direction()
		sx := x + float64(d+1)*trackPitch/2
		if d == 0 {
			m.transfer(x, x+trackPitch, cy)
			m.stationRing(sx, cy, l.bandColor())
		} else {
			m.stop(sx, cy, l.bandColor())
		}
		m.text(station, rgb(navy), x-35, ty, right, l.name)
		m.columns(x+60, w, cy, &l)
	}
}

func (m *network) junction(x, y, footer float64) {
	const step = trackPitch / math.Sqrt2
	gx := x - 6
	bx, by := gx+step, y-step
	m.rail(blueLine, bx-step-14, m.header, bx-step-14, by-step-14, bx+step, y, m.w, y)
	if len(m.vehicles) == 0 {
		m.stop(bx, by, m.a.bandColor())
		return
	}

	// Both bends share their arc centers. Changing only the radius keeps
	// the distance between tracks constant all the way around each bend.
	const inner = 32.
	const outer = inner + trackPitch
	const diagonal = outer / math.Sqrt2
	for i, ink := range []uint32{redLine, greenLine} {
		offset := float64(i) * trackPitch
		r := inner + offset
		m.SetColor(rgb(ink))
		m.MoveTo(0, y-28+diagonal-r)
		m.DrawArc(gx-28-diagonal, y-28+diagonal, r, -math.Pi/2, -math.Pi/4)
		m.DrawArc(x-inner, y+x-inner-gx+2*diagonal, r, -math.Pi/4, 0)
		m.LineTo(x+offset, footer)
		m.Stroke()
	}
	m.Push()
	m.RotateAbout(-math.Pi/4, gx, y)
	m.box(gx-trackPitch-22, y-22, 2*trackPitch+44, 44, 22, navy)
	m.box(gx-trackPitch-16, y-16, 2*trackPitch+32, 32, 16, stock)
	m.Pop()
	m.stationRing(bx, by, m.a.bandColor())
	for i, ink := range []uint32{redLine, greenLine} {
		d := float64(i*2 - 1)
		u := float64(1-i) * step
		m.dot(gx-u, y+u, 13, ink)
		m.chevron(gx-u, y+u, d, stock)
		sx := x + float64(i)*trackPitch
		m.dot(sx, footer-42, 16, ink)
		m.chevron(sx, footer-42, d, stock)
	}
}
