package metro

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

func (l line) stopColor(k c.Tag) uint32 {
	if k != games {
		switch l.delta[k] {
		case 1:
			return green
		case -1:
			return red
		}
	}
	return slate
}

// Rating is the main route when there are no regular battles. Use its
// service emblem as the first station instead of attaching a second card.
func (m *network) ratingRoute() {
	m.begin(m.header + 252)
	y := m.header + 169
	m.routePath(0, y+32, 250, y+32, 282, y, m.w-56, y, m.w+12, y+68)
	m.strokeRoute(slate)
	m.dot(148, y+32, 36, stock)
	m.dot(148, y+32, 31, navy)
	m.Push()
	m.Translate(148, y+32)
	m.Scale(.48, .48)
	m.emblem(m.mode, m.rating.bandColor())
	m.Pop()
	if m.rating.band == "" {
		m.text(bold, 34, navy, 148, y-65, middle, 238, m.labels["overview_rating"])
	} else {
		m.score(m.rating, rank, 148, y-90, 234, 75, navy, navy)
	}
	keys := m.rating.ratingMetrics()
	dx := (m.w - 341) / float64(len(keys))
	for i, k := range keys {
		x := 299 + (float64(i)+.5)*dx
		m.value(m.rating, k, x, y-93, dx-8, 40)
		m.stop(x, y, m.rating.stopColor(k))
	}
}

// Keep the numbers in one line per vehicle. The name and figures meet at
// their station, so even a very wide label has an unambiguous reading order.
func (m *network) interchange(x float64) {
	rated := len(m.rating.values) > 0
	upper, lower := []c.Tag{games, tier}, []c.Tag{wr, dmg}
	if m.regular.values[c.TagAccuracy] != "" {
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
			y += 26
		}
	}
	footer := y + 24
	bottom := footer
	if rated {
		bottom += ticketHeight + ticketMargin
	}
	m.begin(bottom)
	m.junction(x, base, footer, bottom)
	if rated {
		m.ticket(footer)
	}
	m.score(m.regular, wn, (x-20)/2, m.header+88, x-84, 110, navy, navy)
	dx := (m.w - x - 68) / float64(len(lower))
	for j, k := range lower {
		cx := x + 47 + dx*(float64(j)+.5)
		m.value(m.regular, upper[j], cx, base-185, dx-5, 40)
		m.value(m.regular, k, cx, base-89, dx-5, 40)
		m.stop(cx, base, m.regular.stopColor(k))
	}
	if len(stops) == 0 {
		return
	}
	w := m.w - x - 85
	m.columns(x+64, w, base+64, nil)
	for i, l := range m.vehicles {
		cy := stops[i]
		if l.award != "" {
			m.text(caption, labelSize, muted, x-77, cy+27, right, x-102, l.award)
		}
		d := l.direction()
		sx := x + float64(d+1)*trackPitch/2
		ink := l.bandColor()
		if d == 0 {
			m.box(x-16, cy-16, trackPitch+32, 32, 16, navy)
			m.box(x-10, cy-10, trackPitch+20, 20, 10, stock)
			m.dot(sx, cy, 10.5, ink)
			m.dot(sx, cy, 5, stock)
		} else {
			m.stop(sx, cy, ink)
		}
		m.text(bold, nameSize, navy, x-77, cy, right, x-102, l.name)
		if l.vehicleTier != "" {
			m.box(x-65, cy-15, 36, 30, 6, navy)
			m.text(bold, 23, stock, x-47, cy, middle, 28, l.vehicleTier)
		}
		m.columns(x+64, w, cy, &l)
	}
}

func (m *network) junction(x, y, footer, bottom float64) {
	const step = trackPitch / math.Sqrt2
	gx := x - 6
	overviewX := gx - 14
	m.routePath(overviewX, m.header, overviewX, y-2*step-14, gx+2*step, y, m.w, y)
	m.strokeRoute(slate)
	m.stop(overviewX, m.header+88, m.regular.bandColor())
	if len(m.vehicles) == 0 {
		return
	}

	// Both bends share their arc centers. Changing only the radius keeps
	// the distance between tracks constant all the way around each bend.
	const inner = 32.
	const outer = inner + trackPitch
	const diagonal = outer / math.Sqrt2
	for i, ink := range []uint32{red, green} {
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
	}
	m.path(8, navy, gx-step, y+step, gx+step, y-step)
	for _, offset := range []float64{-step, 0, step} {
		m.dot(gx+offset, y-offset, 15, navy)
		m.dot(gx+offset, y-offset, 8.5, stock)
	}
}
