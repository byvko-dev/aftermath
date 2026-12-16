package main

import c "github.com/cufee/aftermath/internal/stats/prepare/common/v1"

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
	groups := [][]c.Tag{{wr, dmg}, {games, tier}}
	if m.a.name == "Rating" {
		groups[1][1] = c.TagDamageRatio
	} else if m.a.values[c.TagAccuracy] != "" {
		groups[0] = append(groups[0], c.TagAccuracy)
		groups[1] = append(groups[1], c.TagDamageRatio)
	}
	x := max(382., m.nameWidth+69)
	m.measure(x + max(513, m.valuesWidth+91))
	top, base := m.header+56, m.header+260
	y := base + 12
	pitch := max(45., 82-5*float64(len(m.vehicles)))
	var stops []float64
	if len(m.vehicles) > 0 {
		y += 67
	}
	for _, l := range m.vehicles {
		h := pitch
		if l.award != "" {
			h += 22
		}
		stops = append(stops, y+h/2)
		y += h
	}
	bottom := y + 24
	if m.b.name != "" {
		bottom += 126
	}
	m.begin(bottom)
	const gap = 40
	east := m.w - 35
	dx := (east - 12 - x - gap) / float64(len(groups[0]))
	m.rail(goldLine, x+gap+dx/2, top, east-50, top, east, top+50, east, base-50, east-50, base, 0, base)
	m.score(m.a, x/2, top+77, x-84, 100, navy, navy)
	if len(stops) > 0 {
		m.rail(redLine, x, m.header, x, y+24)
		m.rail(greenLine, x+gap, m.header, x+gap, y+24)
		m.transfer(x, x+gap, base)
		m.dot(x+gap/2, base, 9, m.a.bandColor())
		m.dot(x, base+58, 16, redLine)
		m.dot(x+gap, base+58, 16, greenLine)
		m.chevron(x, base+58, -1, stock)
		m.chevron(x+gap, base+58, 1, stock)
	}
	for i, keys := range groups {
		cy, sy := top, top+45
		if i == 1 {
			cy, sy = base, base-73
		}
		for j, k := range keys {
			cx := x + gap + dx*(float64(j)+.5)
			m.stop(cx, cy)
			m.value(m.a, k, cx, sy, dx-5, 35, navy)
		}
	}
	if m.b.name != "" {
		m.rule(rgb(navy), 0, y+24, m.w, 126)
		m.score(m.b, 114, y+71, 190, 57, stock, 0xbee6e3)
		dx := (m.w - 238) / 4
		for i, k := range overview {
			m.value(m.b, k, 218+(float64(i)+.5)*dx, y+74, dx, 29, stock)
		}
	}
	if len(stops) == 0 {
		return
	}
	w := m.w - x - 91
	m.columns(x+60, w, base+58, nil)
	for i, l := range m.vehicles {
		cy, ty := stops[i], stops[i]
		if l.award != "" {
			ty -= 13
			m.text(legend, rgb(muted), x-35, ty+28, right, l.award)
		}
		d := l.direction()
		sx := x + float64(d+1)*gap/2
		if d == 0 {
			m.transfer(x, x+gap, cy)
		} else {
			m.stop(sx, cy)
		}
		m.dot(sx, cy, 8.5, l.bandColor())
		m.text(station, rgb(navy), x-35, ty, right, l.name)
		m.columns(x+60, w, cy, &l)
	}
}
