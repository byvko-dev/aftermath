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
func (m *network) interchange(split bool) {
	groups := [][]c.Tag{{wr, dmg}, {games, tier}}
	if m.a.name == "Rating" {
		groups[1][1] = c.TagDamageRatio
	} else if m.a.values[c.TagAccuracy] != "" {
		groups[0] = append(groups[0], c.TagAccuracy)
		groups[1] = append(groups[1], c.TagDamageRatio)
	}
	x := max(382., m.nameWidth+69)
	m.measure(x + max(513, m.valuesWidth+91))
	mid, base := m.header+149, m.header+240
	if split {
		base += 38
	}
	y := base + 32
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
	center := x + gap/2
	dx := (m.w - center - 48) / float64(len(groups[0]))
	if split {
		top, bottom := mid-94, mid+107
		m.rail(blueLine, x, m.header, x, bottom-45, x+45, bottom, m.w, bottom)
		m.rail(goldLine, x/2, top, m.w-35, top, m.w+10, top-45)
		m.stop(x/2, top, m.a.bandColor())
		m.score(m.a, x/2, mid-12, x-84, 100, navy, navy)
		for j, k := range groups[0] {
			cx := center + 27 + dx*(float64(j)+.5)
			m.stop(cx, top, goldLine)
			m.stop(cx, bottom, blueLine)
			m.value(m.a, k, cx, top+45, dx-5, 35, navy)
			m.value(m.a, groups[1][j], cx, bottom-73, dx-5, 35, navy)
		}
	} else {
		m.rail(goldLine, center, m.header, center, mid-34, center+34, mid, m.w, mid)
		m.stop(center, mid-75, m.a.bandColor())
		m.score(m.a, center/2, mid-24, center-84, 100, navy, navy)
		for j, k := range groups[0] {
			cx := center + 27 + dx*(float64(j)+.5)
			m.stop(cx-18, mid, goldLine)
			m.stop(cx+18, mid, goldLine)
			m.value(m.a, k, cx, mid-75, dx-5, 35, navy)
			m.value(m.a, groups[1][j], cx, mid+46, dx-5, 35, navy)
		}
	}
	if len(stops) > 0 {
		m.rail(greenLine, 0, base, x-8, base, x+gap, base+48, x+gap, y+24)
		m.rail(redLine, 0, base+28, x-36, base+28, x, base+64, x, y+24)
		m.dot(x, base+78, 16, redLine)
		m.dot(x+gap, base+78, 16, greenLine)
		m.chevron(x, base+78, -1, stock)
		m.chevron(x+gap, base+78, 1, stock)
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
	m.columns(x+60, w, base+78, nil)
	for i, l := range m.vehicles {
		cy, ty := stops[i], stops[i]
		if l.award != "" {
			ty -= 13
			m.text(legend, rgb(muted), x-35, ty+28, right, l.award)
		}
		d := l.direction()
		sx := x + float64(d+1)*gap/2
		if (!split && l.award != "") || d == 0 {
			m.transfer(x, x+gap, cy)
			m.stationRing(sx, cy, l.bandColor())
		} else {
			m.stop(sx, cy, l.bandColor())
		}
		m.text(station, rgb(navy), x-35, ty, right, l.name)
		m.columns(x+60, w, cy, &l)
	}
}
