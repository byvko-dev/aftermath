package main

import (
	"image"
	"math"

	c "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
)

type network struct {
	poster
	design                              string
	bg, ink, sub, local, express, rated uint32
	w, header                           float64
	vehicles                            []line
}

func transit(r report, design string) image.Image {
	m := network{design: design, bg: 0xf9f6ec, ink: 0x102337, sub: 0x465462, local: 0xef4023, express: 0xffb000, rated: 0x008e80}
	if design == "confluence" {
		m.bg, m.ink, m.sub = 0x0d1626, 0xfff9e8, 0xb2c3d4
		m.local, m.express, m.rated = 0x7296c2, 0xffc654, 0x65ded0
	} else if design == "links" {
		m.bg, m.ink, m.sub = 0xf5f4f1, 0x161824, 0x505463
		m.local, m.express, m.rated = 0x2856df, 0xe73353, 0x078577
	}
	m.report, m.a = r, r.modes[0]
	if len(r.modes) > 1 {
		m.b = r.modes[1]
	}
	m.vehicles = append(append([]line{}, r.rows...), r.awards...)
	if (design == "confluence" && len(m.vehicles) > 0) || (design == "express" && len(m.rows) >= 4 && len(m.vehicles) <= 6) {
		m.split()
	} else {
		m.through()
	}
	return m.dst
}

var (
	identity = font{bold, 24, 0}
	legend   = font{bold, 17, 0}
	station  = font{bold, 23, 0}
	figure   = font{"DIN Alternate Bold", 25, 0}
)

func (m *network) measure(width float64) {
	m.header = 56
	m.w = max(width, identity.width(m.player)+48, legend.width(m.date)+legend.width(m.view)+64)
	if identity.width(m.player)+legend.width(m.date)+legend.width(m.view)+84 > m.w {
		m.header = 85
	}
}

func (m *network) begin(height float64) {
	m.start(m.w, height, m.bg)
	y, x := m.header/2, m.w-legend.width(m.date)-41
	ink, sub := m.ink, m.sub
	if m.design == "express" {
		m.rule(rgb(m.ink), 0, 0, m.w, m.header)
		ink, sub = m.bg, 0xc2d1de
	}
	if m.header > 56 {
		y = 26
	}
	m.text(identity, rgb(ink), 23, y, left, m.player)
	if m.header > 56 {
		m.text(legend, rgb(ink), 23, 60, left, m.view)
	} else {
		m.text(legend, rgb(ink), x, y, right, m.view)
	}
	m.text(legend, rgb(sub), m.w-23, m.header-y, right, m.date)
}

// Round a bend without changing where the straight portions meet a station.
func (m *network) rail(width float64, ink uint32, xy ...float64) {
	m.SetColor(rgb(ink))
	m.SetLineWidth(width * scale)
	m.MoveTo(xy[0], xy[1])
	for i := 2; i < len(xy)-2; i += 2 {
		x, y := xy[i], xy[i+1]
		ax, ay := xy[i-2]-x, xy[i-1]-y
		bx, by := xy[i+2]-x, xy[i+3]-y
		a, b := math.Hypot(ax, ay), math.Hypot(bx, by)
		if a == 0 || b == 0 {
			continue
		}
		r := min(13, a/2, b/2)
		m.LineTo(x+r*ax/a, y+r*ay/a)
		m.QuadraticTo(x, y, x+r*bx/b, y+r*by/b)
	}
	m.LineTo(xy[len(xy)-2], xy[len(xy)-1])
	m.Stroke()
}

func (m *network) stop(x, y, r float64, inside uint32) {
	m.dot(x, y, r, m.ink)
	m.dot(x, y, r*.68, m.bg)
	if inside != m.bg {
		m.dot(x, y, r*.46, inside)
	}
}

func (m *network) bandColor(l line) uint32 {
	if l.mark == nil || l.band == "" {
		return m.sub
	}
	r, g, b, _ := l.mark.RGBA()
	return (r>>8)<<16 | (g>>8)<<8 | b>>8
}

func (m *network) leadScore(l line, x, y, w, size float64) {
	s, kind, _ := l.lead()
	label := kind
	if l.band != "" {
		label += "  ·  " + l.band
	}
	f := font{heavy, size, 0}.fit(s, w)
	m.text(f, rgb(m.ink), x, y, middle, s)
	m.fit(bold, min(23, max(17, size*.32)), m.ink, x, y+size*.55+7, middle, w, label)
}

func (m *network) metric(l line, tag c.Tag, x, y, dx, size float64) {
	m.stat(font{bold, size, 0}.fit(l.values[tag], dx-15), rgb(m.ink), x, y, middle, l, tag, dark(m.bg))
	m.fit(bold, 18, m.sub, x, y+size*.45+13, middle, dx-6, labels[tag])
}

func (m *network) grid(l line, x, y, w, dy, size float64) {
	_, _, last := l.lead()
	for i, k := range []c.Tag{wr, dmg, games, last} {
		m.metric(l, k, x+w*(.25+float64(i%2)*.5), y+float64(i/2)*dy, w/2, size)
	}
}

// All rows share one set of column labels. Leave the win-rate column vacant
// on a highlight outside the ten recent vehicles: the cards don't supply it.
func (m *network) columns(x, w float64, y float64, l *line) {
	for i, k := range tankKeys {
		if k == wr && len(m.rows) == 0 {
			continue
		}
		xx := x + w*[]float64{.095, .355, .645, .894}[i]
		if len(m.rows) == 0 {
			xx = x + w*[]float64{.135, 0, .5, .86}[i]
		}
		if l == nil {
			m.text(legend, rgb(m.sub), xx, y, middle, labels[k])
			continue
		}
		if v := l.values[k]; v != "" {
			f := figure
			if k == wn && m.design != "confluence" && l.band != "" {
				m.dot(xx-f.width(v)/2-9, y, 5.5, m.bandColor(*l))
			}
			m.stat(f, rgb(m.ink), xx, y, middle, *l, k, dark(m.bg))
		}
	}
}

func (m *network) rowWidth() float64 {
	w := 334.
	for _, l := range m.vehicles {
		for j, k := range tankKeys {
			w = max(w, (figure.width(l.values[k])+20)/[]float64{.205, .275, .26, .225}[j])
		}
	}
	return w
}

func (m *network) award(l line, x, y float64) {
	if l.award == "" {
		return
	}
	col := m.sub
	if m.design == "confluence" {
		col = m.express
	}
	m.txt(bold, 17, col, x, y, left, l.award)
}

func (m *network) split() {
	night := m.design == "confluence"
	first := 382.
	if night {
		first = 451
	}
	w := m.rowWidth()
	for _, l := range m.vehicles {
		w = max(w, station.width(l.name)+5)
	}
	m.measure(first + w + 24)
	pitch := max(62., min(111., 458/float64(len(m.vehicles))))
	space := 0.
	for _, l := range m.vehicles {
		if l.award != "" {
			space += 22
		}
	}
	depth := max(300., float64(len(m.vehicles))*pitch+space)
	if len(m.rows) == 0 {
		depth = max(368., depth)
	}
	if !night && m.b.name != "" {
		depth = max(505., depth)
	}
	pitch = (depth - space) / float64(len(m.vehicles))
	bottom := m.header + depth + 63
	h := bottom
	if night && m.b.name != "" {
		h += 111
	}
	m.begin(h)
	x := first - 30
	w = m.w - first - 24
	y := m.header + 51.
	if pitch < 145 {
		m.columns(first, w, m.header+32, nil)
	}
	var stops []float64
	for _, l := range m.vehicles {
		mid := y + pitch/2
		stops = append(stops, mid)
		if pitch >= 145 {
			m.text(station, rgb(m.ink), first, mid-34, left, l.name)
			m.columns(first, w, mid+5, &l)
			m.columns(first, w, mid+33, nil)
		} else {
			m.text(station, rgb(m.ink), first, mid-15, left, l.name)
			m.columns(first, w, mid+14, &l)
		}
		y += pitch
		if l.award != "" {
			ay := mid + 39
			if pitch >= 145 {
				ay = mid - 64
			}
			m.award(l, first, ay)
			y += 22
		}
	}
	if night {
		cy := (stops[0] + stops[len(stops)-1]) / 2
		m.fan(280, cy, x, stops)
		m.leadScore(m.a, 133, cy-19, 224, 92)
		m.metric(m.a, games, 75, cy-131, 128, 29)
		m.metric(m.a, tier, 203, cy-131, 128, 29)
		m.metric(m.a, wr, 75, cy+92, 128, 31)
		m.metric(m.a, dmg, 203, cy+92, 128, 31)
		if len(m.rows) == 0 {
			m.metric(m.a, c.TagAccuracy, 75, cy+161, 128, 27)
			m.metric(m.a, c.TagDamageRatio, 203, cy+161, 128, 27)
		}
		if m.b.name != "" {
			m.ratingStrip(bottom)
		}
	} else {
		top := m.header + 55
		m.expressLine(272, top, x, stops)
		m.leadScore(m.a, 133, top+3, 215, 92)
		m.grid(m.a, 12, top+114, 260, 68, 30)
		if m.b.name != "" {
			cy := bottom - 204
			m.poly(rgb(m.ink), 0, cy-56, 245, cy-56, 283, cy-18, 283, bottom, 0, bottom)
			sign := *m
			sign.ink, sign.bg, sign.sub = m.bg, m.ink, 0xafdbd5
			sign.leadScore(m.b, 139, cy, 230, 63)
			sign.grid(m.b, 9, cy+85, 260, 62, 27)
		}
	}
}

func (m *network) expressLine(sx, sy, x float64, stops []float64) {
	gap := 32.
	if len(m.rows) > 0 {
		bend := min(57., x-sx, stops[0]-sy)
		m.rail(16, m.local, sx, sy, x-bend, sy, x, sy+bend, x, stops[len(m.rows)-1])
	} else {
		gap = 0
	}
	for i := len(stops) - 1; i >= 0; i-- {
		if m.vehicles[i].award != "" {
			if x-gap-sx <= 50 {
				m.rail(12, m.express, sx, sy, sx, sy+19, x-gap, sy+19+x-gap-sx, x-gap, stops[i])
			} else {
				m.rail(12, m.express, sx, sy, sx+18, sy+18, x-gap-48, sy+18, x-gap, sy+66, x-gap, stops[i])
			}
			break
		}
	}
	m.stop(sx, sy, 17, m.bandColor(m.a))
	for i, y := range stops {
		if i >= len(m.rows) {
			m.stop(x-gap, y, 14, m.express)
		} else if m.vehicles[i].award != "" {
			m.path(27, m.ink, x-gap, y, x, y)
			m.path(17, m.bg, x-gap, y, x, y)
			m.dot(x-gap, y, 5, m.express)
			m.dot(x, y, 5, m.local)
		} else {
			m.stop(x, y, 12, m.bg)
		}
	}
}

// One track per vehicle. Bundle them in time order to avoid crossings.
// Width represents battle count; the hue is the actual WN8 band.
func (m *network) fan(sx, cy, x float64, stops []float64) {
	var widths []float64
	peak, total := 1., 0.
	for _, l := range m.vehicles {
		peak = max(peak, amount(l, games))
	}
	maxWidth := min(18., (x-sx-53)/math.Ceil(float64(len(stops))/2)-6)
	for _, l := range m.vehicles {
		w := max(4., maxWidth*amount(l, games)/peak)
		widths = append(widths, w)
		total += w + 7
	}
	y := cy - total/2
	// A heavy pair of neighbouring routes needs more space at the turn
	// than two thin ones, even when they share a band.
	lanes := make([]float64, len(stops))
	for _, dir := range []int{1, -1} {
		edge := sx + 37
		for i := 0; i < (len(stops)+1)/2; i++ {
			j := i
			if dir < 0 {
				j = len(stops) - 1 - i
			}
			lanes[j] = edge + widths[j]/2
			edge += widths[j] + 6
		}
	}
	for i, end := range stops {
		l := m.vehicles[i]
		width := widths[i]
		y += (width + 7) / 2
		col := m.bandColor(l)
		sign := math.Copysign(1, end-y)
		lane := lanes[i]
		d := min(41., lane-sx-7, x-lane-13)
		if l.band != "" {
			if math.Abs(end-y) <= 2*d {
				d = math.Abs(end-y) / 2
				m.rail(width, col, sx, y, lane-d, y, lane+d, end, x, end)
			} else {
				m.rail(width, col, sx, y, lane-d, y, lane, y+sign*d, lane, end-sign*d, lane+d, end, x, end)
			}
		}
		r := 12.
		if l.award != "" {
			r = 16
			m.dot(x, end, r+4, m.express)
		}
		m.stop(x, end, r, col)
		y += (width + 7) / 2
	}
	m.path(36, m.ink, sx, cy-total/2+9, sx, cy+total/2-9)
	m.path(26, m.bg, sx, cy-total/2+9, sx, cy+total/2-9)
	m.dot(sx, cy, 9, m.bandColor(m.a))
}

func (m *network) ratingStrip(y float64) {
	m.rail(9, m.rated, 100, y+13, m.w-14-(m.w-204)/8, y+13)
	m.stop(100, y+13, 12, m.rated)
	m.leadScore(m.b, 100, y+54, 178, 44)
	for i, k := range overview {
		dx := (m.w - 204) / 4
		x := 190 + (float64(i)+.5)*dx
		m.stop(x, y+13, 9, m.bg)
		m.metric(m.b, k, x, y+55, dx, 27)
	}
}

func (m *network) through() {
	keys := []c.Tag{wr, dmg, games, tier}
	if m.a.name == "Rating" {
		keys = overview
	} else {
		if m.design == "links" {
			keys = []c.Tag{wr, tier, games, dmg}
		}
		if m.a.values[c.TagAccuracy] != "" {
			keys = []c.Tag{keys[0], keys[1], c.TagAccuracy, c.TagDamageRatio, keys[2], keys[3]}
		}
	}
	nameW := 225.
	if m.design == "links" && len(m.vehicles) > 0 {
		nameW = 287
	}
	for _, l := range m.vehicles {
		nameW = max(nameW, station.width(l.name))
	}
	m.measure(max(668, 24+nameW+112+m.rowWidth()+24))
	base := m.header + 161
	if len(keys) == 6 {
		base += 57
	}
	pitch := max(35., 69-3.5*float64(len(m.vehicles)))
	var stops []float64
	y := base
	if len(m.vehicles) > 0 {
		y += 76
	}
	for _, l := range m.vehicles {
		rh := pitch
		if l.award != "" {
			rh += 20
		}
		stops = append(stops, y+rh/2)
		y += rh
	}
	y += 22
	h := y
	if m.b.name != "" {
		h += 111
	}
	m.begin(h)
	x := 24 + nameW + 83
	m.leadScore(m.a, 145, (m.header+base)/2-20, 246, 99)
	for i, k := range keys {
		dx := (m.w - 303) / 2
		xx := 283 + dx*(float64(i%2)+.5)
		if m.design == "links" && len(stops) > 0 && i%2 == 0 {
			xx = x - 41
		}
		m.metric(m.a, k, xx, m.header+32+float64(i/2)*65, dx, 32)
	}
	if m.b.name != "" {
		m.ratingStrip(y)
	}
	if len(stops) == 0 {
		return
	}
	m.columns(x+29, m.w-x-53, base+55, nil)
	for i, l := range m.vehicles {
		cy := stops[i]
		ty := cy
		if l.award != "" {
			ty -= 11
			m.award(l, 24, ty+24)
		}
		m.text(station, rgb(m.ink), 24, ty, left, l.name)
		m.columns(x+29, m.w-x-53, cy, &l)
	}
	if m.design == "links" && len(m.rows) != 1 {
		m.links(base, x, stops)
	} else {
		m.expressLine(145, base, x, stops)
	}
}

func (m *network) links(base, x float64, stops []float64) {
	if len(m.rows) > 1 {
		m.rail(9, m.ink, x, stops[0], x, stops[len(m.rows)-1])
	}
	type transfer struct {
		lane, y float64
		col     uint32
	}
	var joins []transfer
	for i, l := range m.vehicles {
		if l.award == "" {
			m.stop(x, stops[i], 12, m.bg)
			continue
		}
		origin, col, offset := 145., m.local, 61.
		switch l.award {
		case "Favorite Tank":
			origin, col, offset = x-41, 0xff9900, 41
		case "Best Performance":
			origin, col, offset = 283+(m.w-303)*.75, m.express, 21
		}
		lane := x - offset
		if origin == lane {
			m.rail(13, col, origin, base, lane, stops[i])
		} else {
			turn := math.Copysign(41, lane-origin)
			m.rail(13, col, origin, base, lane-turn, base, lane, base+41, lane, stops[i])
		}
		m.stop(origin, base, 14, col)
		joins = append(joins, transfer{lane, stops[i], col})
	}
	for _, j := range joins {
		m.path(26, m.ink, j.lane, j.y, x, j.y)
		m.path(17, m.bg, j.lane, j.y, x, j.y)
		m.dot(j.lane, j.y, 6, j.col)
		m.dot(x, j.y, 4, m.ink)
	}
}
