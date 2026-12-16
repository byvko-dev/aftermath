package main

import c "github.com/cufee/aftermath/internal/stats/prepare/common/v1"

// Keep the numbers in one line per vehicle. The name and figures meet at
// their station, so even a very wide label has an unambiguous reading order.
func (m *network) interchange(fromTop bool) {
	groups := [][]c.Tag{{wr, dmg}, {games, tier}}
	if m.a.name == "Rating" {
		groups[1][1] = c.TagDamageRatio
	} else if m.a.values[c.TagAccuracy] != "" {
		groups[0] = append(groups[0], c.TagAccuracy)
		groups[1] = append(groups[1], c.TagDamageRatio)
	}
	x := max(382., m.nameWidth+69)
	m.measure(x + max(78+float64(len(groups[0]))*145, m.valuesWidth+91))
	top, base := m.header+56, m.header+260
	y := base + 26
	pitch := max(45., 82-5*float64(len(m.vehicles)))
	var stops []float64
	if len(m.vehicles) > 0 {
		y += 45
	}
	lastAward := 0.
	for _, l := range m.vehicles {
		h := pitch
		if l.award != "" {
			h += 22
			lastAward = y + h/2
		}
		stops = append(stops, y+h/2)
		y += h
	}
	bottom := y + 24
	if m.b.name != "" {
		bottom += 126
	}
	m.begin(bottom)
	// Both runs continue beyond the crop. Leave the return bend on the east.
	east := m.w - 35
	entry := []float64{0, top}
	if fromTop {
		entry = []float64{x - 111, m.header, x - 111, top - 35, x - 76, top}
	}
	m.rail(redLine, append(entry, east-50, top, east, top+50, east, base-50, east-50, base, 0, base)...)
	m.score(m.a, x/2, top+77, x-84, 100, navy, 0xc93624)
	if len(m.rows) > 0 {
		m.rail(blueLine, x, m.header, x, stops[len(m.rows)-1])
		m.transfer(x, x, top)
		m.transfer(x, x, base)
	}
	dx := (east - 12 - x) / float64(len(groups[0]))
	if lastAward > 0 {
		m.rail(goldLine, m.w, base+25, x+67, base+25, x+26, base+66, x+26, lastAward)
	}
	for i, keys := range groups {
		cy, sy := top, top+45
		if i == 1 {
			cy, sy = base, base-73
		}
		for j, k := range keys {
			cx := x + dx*(float64(j)+.5)
			if i == 1 && lastAward > 0 {
				m.box(cx-15, cy-15, 30, 55, 15, navy)
				m.box(cx-9.5, cy-9.5, 19, 44, 9.5, stock)
			} else {
				m.stop(cx, cy)
			}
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
	m.columns(x+60, w, base+60, nil)
	for i, l := range m.vehicles {
		cy, ty := stops[i], stops[i]
		if l.award != "" {
			ty -= 13
			m.text(legend, rgb(muted), x-35, ty+28, right, l.award)
			if i >= len(m.rows) {
				m.stop(x+26, cy)
			} else {
				m.transfer(x, x+26, cy)
			}
		} else {
			m.stop(x, cy)
		}
		m.text(station, rgb(navy), x-35, ty, right, l.name)
		m.columns(x+60, w, cy, &l)
	}
}
