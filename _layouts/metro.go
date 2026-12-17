package main

import (
	"image"
	"math"

	c "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
)

const (
	stock     = 0xf9f7ee
	navy      = 0x10283c
	muted     = 0x435768
	redLine   = 0xf04329
	greenLine = 0x00964d
	goldLine  = 0xffb400
	blueLine  = 0x2269c2
	gauge     = 14
)

var (
	identity = font{bold, 25, 0}
	legend   = font{bold, 18, 0}
	station  = font{bold, 24, 0}
	figure   = font{"DIN Alternate Bold", 26, 0}
)

type network struct {
	poster
	w, header, nameWidth, valuesWidth float64
	vehicles                          []line
	wnWidth                           float64
	parallel                          bool
}

func transit(r report, design string) image.Image {
	m := network{vehicles: append(append([]line{}, r.rows...), r.awards...), header: 66, valuesWidth: 354}
	m.report, m.a = r, r.modes[0]
	if len(r.modes) > 1 {
		m.b = r.modes[1]
	}
	for _, l := range m.vehicles {
		m.nameWidth = max(m.nameWidth, station.width(l.name))
		m.wnWidth = max(m.wnWidth, figure.width(l.values[wn]))
		for i, k := range tankKeys {
			m.valuesWidth = max(m.valuesWidth, (figure.width(l.values[k])+25)/[]float64{.21, .28, .26, .23}[i])
		}
	}
	if design == "crossrail" {
		m.crossrail()
	} else {
		m.parallel = true
		m.interchange(design == "split")
	}
	return m.dst
}

func (m *network) measure(width float64) {
	m.w = max(width, identity.width(m.player)+64, legend.width(m.date)+legend.width(m.view)+86)
	if identity.width(m.player)+legend.width(m.date)+legend.width(m.view)+112 > m.w {
		m.header = 96
	}
}

func (m *network) begin(height float64) {
	m.start(m.w, height, stock)
	y := 33.
	m.rule(rgb(navy), 0, 0, m.w, m.header)
	m.text(identity, rgb(stock), 31, y, left, m.player)
	if m.header > 66 {
		y = 69
		m.text(legend, rgb(stock), 31, y, left, m.view)
	} else {
		m.text(legend, rgb(stock), m.w-52-legend.width(m.date), y, right, m.view)
	}
	m.text(legend, rgb(0xc9d7e2), m.w-31, y, right, m.date)
}

// Take the corners off the 45-degree turns, keeping the stations on straights.
func (m *network) rail(ink uint32, xy ...float64) {
	m.SetColor(rgb(ink))
	m.SetLineCapButt()
	m.SetLineWidth(gauge * scale)
	m.MoveTo(xy[0], xy[1])
	for i := 2; i < len(xy)-2; i += 2 {
		x, y := xy[i], xy[i+1]
		ax, ay := xy[i-2]-x, xy[i-1]-y
		bx, by := xy[i+2]-x, xy[i+3]-y
		a, b := math.Hypot(ax, ay), math.Hypot(bx, by)
		if a == 0 || b == 0 {
			continue
		}
		r := min(18, a/2, b/2)
		m.LineTo(x+r*ax/a, y+r*ay/a)
		m.QuadraticTo(x, y, x+r*bx/b, y+r*by/b)
	}
	m.LineTo(xy[len(xy)-2], xy[len(xy)-1])
	m.Stroke()
}

func (m *network) stop(x, y float64, fill uint32) {
	m.dot(x, y, 14, navy)
	m.stationRing(x, y, fill)
}

func (m *network) stationRing(x, y float64, fill uint32) {
	m.dot(x, y, 10.5, fill)
	m.dot(x, y, 5, stock)
}

func (m *network) transfer(start, end, y float64) {
	m.box(start-16, y-16, end-start+32, 32, 16, navy)
	m.box(start-10, y-10, end-start+20, 20, 10, stock)
}

func (m *network) score(l line, x, y, w, size float64, ink, caption uint32) {
	s, kind, _ := l.lead()
	if l.band != "" {
		kind += "  ·  " + l.band
	}
	f := font{heavy, size, 0}.fit(s, w)
	m.text(f, rgb(ink), x, y, middle, s)
	m.fit(bold, min(24, max(19, size*.28)), caption, x, y+f.size*.51+13, middle, w, kind)
}

func (m *network) value(l line, k c.Tag, x, y, w, size float64, ink uint32) {
	f := font{bold, size, 0}.fit(l.values[k], w-20)
	m.number(l, k, x, y, f, ink)
	caption := uint32(muted)
	if ink == stock {
		caption = 0xbee6e3
	}
	m.fit(sans, 20, caption, x, y+size*.47+13, middle, w-6, labels[k])
}

func (l line) bandColor() uint32 {
	if l.band == "" || l.mark == nil {
		return stock
	}
	r, g, b, _ := l.mark.RGBA()
	return (r>>8)<<16 | (g>>8)<<8 | b>>8
}

func (m *network) number(l line, k c.Tag, x, y float64, f font, ink uint32) {
	d := float64(l.delta[k])
	if m.parallel && k == wn {
		d = 0 // The stop already identifies this direction.
	}
	half := f.width(l.values[k]) / 2
	if d != 0 {
		x -= 11
		if k == wn {
			x += m.wnWidth/2 - half
		}
	}
	m.text(f, rgb(ink), x, y, middle, l.values[k])
	// The band's color stays visible even when there's no personal comparison.
	if k == wn && !m.parallel && l.bandColor() != stock {
		ink = l.bandColor()
		if !dark(ink) {
			ink = mix(ink, 0, .22)
		}
		if d == 0 {
			m.box(x-half, y+13, 2*half, 5, 2, ink)
		}
	}
	if d != 0 {
		if m.parallel {
			ink = redLine
			if d > 0 {
				ink = greenLine
			}
		}
		m.chevron(x+half+14, y, d, ink)
	}
}

func (m *network) chevron(x, y, d float64, ink uint32) {
	m.poly(rgb(ink), x-8, y+6*d, x-8, y-d, x, y-9*d, x+8, y-d, x+8, y+6*d, x, y-2*d)
}

// A highlight outside the recent list has no win rate in the prepared card.
func (m *network) columns(x, w, y float64, l *line) {
	for i, k := range tankKeys {
		xx := x + w*[]float64{.09, .36, .65, .90}[i]
		if len(m.rows) == 0 {
			if k == wr {
				continue
			}
			xx = x + w*[]float64{.15, 0, .50, .85}[i]
		}
		if l == nil {
			m.text(legend, rgb(muted), xx, y, middle, labels[k])
		} else if l.values[k] != "" {
			m.number(*l, k, xx, y, figure, navy)
		}
	}
}

// The trunk visits tanks in recency order. The two cross-town services run
// from their overview metrics to the corresponding winner, when one qualifies.
func (m *network) crossrail() {
	const x, first = 464., 503.
	m.measure(first + max(m.nameWidth, m.valuesWidth) + 34)
	n := len(m.vehicles)
	var stops []float64
	var performance, favorite float64
	extra := 0.
	for _, l := range m.vehicles[:n-1] {
		if l.award != "" {
			extra += 29
		}
	}
	pitch := max(73., (514-extra)/float64(n-1))
	start := m.header + 100
	y := start
	for _, l := range m.vehicles {
		stops = append(stops, y)
		switch l.award {
		case "Best Performance":
			performance = y
		case "Favorite Tank":
			favorite = y
		}
		y += pitch
		if l.award != "" {
			y += 29
		}
	}
	end := stops[n-1]
	bottom := end + 119
	m.begin(bottom)
	shift := min(86., pitch-40)
	if m.vehicles[0].award != "" || m.vehicles[1].award != "" {
		shift = 0
	}
	track := []float64{x - shift, m.header}
	if shift > 0 {
		track = append(track, x-shift, start+20, x, start+20+shift)
	}
	m.rail(redLine, append(track, x, end+29, x+62, end+91, m.w, end+91)...)
	m.score(m.a, 179, m.header+87, 286, 108, navy, 0xc93624)
	// Route the earlier destination on the upper pair to avoid a crossing.
	space := bottom - 255 - m.header
	if m.b.name == "" {
		space = bottom - m.header
	}
	upper, lower := m.header+204+(space-478)*.31, m.header+337+(space-478)*.67
	lanes := map[string]float64{"Best Performance": x - 29, "Favorite Tank": x - 29, "Biggest Impact": x}
	near, far := "Best Performance", "Favorite Tank"
	if favorite > 0 && performance > 0 {
		if favorite < performance {
			near, far = far, near
		}
		if min(favorite, performance) > lower+26 {
			lanes[far] = x - 58
		}
		if max(favorite, performance) < upper-26 {
			lanes[near] = x - 58
		}
	}
	if favorite > 0 && favorite < performance {
		upper, lower = lower, upper
	}
	m.branch(greenLine, wr, dmg, upper, performance, lanes["Best Performance"])
	m.branch(goldLine, tier, games, lower, favorite, lanes["Favorite Tank"])
	if m.b.name != "" {
		y := bottom - 265
		m.poly(rgb(navy), 0, y, 288, y, 351, y+63, 351, bottom, 0, bottom)
		m.score(m.b, 172, y+53, 271, 67, stock, 0xbee6e3)
		for i, k := range []c.Tag{wr, dmg, games, c.TagDamageRatio} {
			m.value(m.b, k, 93+float64(i%2)*163, y+145+float64(i/2)*66, 155, 31, stock)
		}
	}
	w := m.w - first - 34
	m.columns(first, w, m.header+37, nil)
	for i, l := range m.vehicles {
		y := stops[i]
		sx := x
		if i == 0 {
			sx -= shift
		}
		if l.award == "" {
			m.stop(sx, y, stock)
		} else {
			lane := lanes[l.award]
			m.transfer(lane, x, y)
			if lane == x {
				m.dot(x, y, 6, redLine)
			}
			m.text(legend, rgb(muted), first, y+44, left, l.award)
		}
		m.text(station, rgb(navy), first, y-15, left, l.name)
		m.columns(first, w, y+16, &l)
	}
}

func (m *network) branch(col uint32, a, b c.Tag, y, end, lane float64) {
	if end == 0 {
		m.rail(col, 0, y, 266, y)
	} else {
		d := min(lane-326, math.Abs(end-y))
		m.rail(col, 0, y, lane-d, y, lane, y+math.Copysign(d, end-y), lane, end)
	}
	for i, k := range []c.Tag{a, b} {
		cx := 94. + float64(i)*172
		m.stop(cx, y, stock)
		m.value(m.a, k, cx, y+42, 156, 35, navy)
	}
}
