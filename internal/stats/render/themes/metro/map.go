package metro

import (
	"errors"
	"image"
	"image/color"
	"math"
	"math/rand/v2"

	c "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	"github.com/fogleman/gg"
)

const (
	stock     = 0xf9f7ee
	navy      = 0x10283c
	muted     = 0x394f61
	gauge     = 14
	nameSize  = 29
	rowSize   = 31
	labelSize = 23
)

type network struct {
	page
	*typecase
	accountID, accountBattles uint64
	player, view, date        string
	regular, rating           line
	vehicles                  []line
	labels                    map[c.Tag]string
	hasRegular                bool
	random                    *rand.Rand
	mode                      service
	routes                    map[uint32]service
	w, header                 float64
}

func (m *network) render() (image.Image, error) {
	if m.hasRegular && len(m.regular.values) == 0 {
		return nil, errors.New("metro: no overview cards")
	}
	m.typecase = &typecase{}
	x := 382.
	for _, v := range m.vehicles {
		x = max(x, math.Ceil(m.shape(bold, nameSize, v.name).width())+104)
	}
	// Give long names room without shrinking the entire card in Discord.
	x = min(x, 493)
	m.w = x + 522
	if !m.hasRegular {
		m.w = 1024
	}
	m.header = 66
	if m.shape(bold, 30, m.player).width()+m.shape(bold, labelSize, m.view).width()+m.shape(caption, labelSize, m.date).width()+112 > m.w {
		m.header = 100
	}
	switch {
	case m.hasRegular:
		m.interchange(x)
	case len(m.rating.values) > 0:
		m.ratingRoute()
	default:
		m.terminus()
	}
	return m.dst, nil
}

func (m *network) begin(height float64) {
	m.page = newPage(m.w, height)
	m.SetColor(rgb(stock))
	m.Clear()
	m.backer()
	m.rule(rgb(navy), 0, 0, m.w, m.header)
	y := 33.
	dateWidth := m.shape(caption, labelSize, m.date).width()
	viewEnd := m.w - 51 - dateWidth
	playerWidth := viewEnd - 62 - m.shape(bold, labelSize, m.view).width()
	if m.header > 66 {
		playerWidth = m.w - 60
		y = 74
		m.text(bold, labelSize, stock, 30, y, left, viewEnd-30, m.view)
	} else {
		m.text(bold, labelSize, stock, viewEnd, y, right, viewEnd-30, m.view)
	}
	m.text(bold, 30, stock, 30, 32, left, playerWidth, m.player)
	m.text(caption, labelSize, 0xd2dfeb, m.w-30, y, right, m.w/2, m.date)
}

// Keep the regular map's scale. A single neutral stop distinguishes an
// empty period from a bad result, and the route varies only by account.
func (m *network) terminus() {
	m.begin(m.header + 294)
	y := m.header + 147
	x := 145 + m.rnd(130)
	turn := 50 + m.rnd(48)
	direction := []float64{-1, 1}[m.random.IntN(2)]
	m.routePath(0, y+direction*turn, x-turn-42, y+direction*turn, x-42, y, x, y)
	m.strokeRoute(slate)
	m.stop(x, y, slate)
	label := m.labels["no_battles"]
	width := min(m.shape(bold, rowSize, label).width(), m.w-x-80)
	// Knock out the backer behind the label as on a printed map.
	m.rule(rgb(stock), x+22, y-19, width+20, 38)
	m.text(bold, rowSize, navy, x+32, y, left, width, label)
}

func (m *network) score(l line, k c.Tag, x, y, w float64, size int, ink, label uint32) {
	kind := m.labels[k]
	if l.band != "" {
		kind += "  ·  " + l.band
	}
	m.text(heavy, size, ink, x, y, middle, w, l.values[k])
	m.text(bold, min(28, size/3+3), label, x, y+float64(size)*.48+15, middle, w, kind)
}

func (m *network) value(l line, k c.Tag, x, y, w float64, size int) {
	m.text(bold, size, navy, x, y, middle, w-8, l.values[k])
	m.text(caption, 24, muted, x, y+float64(size)*.45+16, middle, w-8, m.labels[k])
}

func (m *network) columns(x, w, y float64, row *line) {
	// Leave more room for the percent sign and six-digit battle counts.
	edges := [...]float64{0, .21, .50, .75, 1}
	for i, k := range []c.Tag{wn, wr, dmg, games} {
		start, end := edges[i], edges[i+1]
		cx, width := x+w*(start+end)/2, w*(end-start)-9
		if row == nil {
			m.text(bold, labelSize, muted, cx, y, middle, width, m.labels[k])
		} else {
			m.text(bold, rowSize, navy, cx, y, middle, width, row.values[k])
		}
	}
}

type page struct {
	*gg.Context
	dst *image.RGBA
}

func newPage(w, h float64) page {
	dst := image.NewRGBA(image.Rect(0, 0, int(w), int(h)))
	return page{gg.NewContextForRGBA(dst), dst}
}

func rgb(n uint32) color.RGBA            { return color.RGBA{uint8(n >> 16), uint8(n >> 8), uint8(n), 255} }
func (m *network) rnd(n float64) float64 { return m.random.Float64() * n }
func (p page) rule(ink color.RGBA, x, y, w, h float64) {
	p.SetColor(ink)
	p.DrawRectangle(x, y, w, h)
	p.Fill()
}
func (p page) box(x, y, w, h, r float64, ink uint32) {
	p.SetColor(rgb(ink))
	p.DrawRoundedRectangle(x, y, w, h, r)
	p.Fill()
}
func (p page) dot(x, y, r float64, ink uint32) {
	p.SetColor(rgb(ink))
	p.DrawCircle(x, y, r)
	p.Fill()
}
func (p page) poly(ink color.RGBA, pts ...float64) {
	p.SetColor(ink)
	p.MoveTo(pts[0], pts[1])
	for i := 2; i < len(pts); i += 2 {
		p.LineTo(pts[i], pts[i+1])
	}
	p.ClosePath()
	p.Fill()
}
func (p page) path(width float64, ink uint32, pts ...float64) {
	p.SetColor(rgb(ink))
	p.SetLineWidth(width)
	p.MoveTo(pts[0], pts[1])
	for i := 2; i < len(pts); i += 2 {
		p.LineTo(pts[i], pts[i+1])
	}
	p.Stroke()
}

// Round the 45-degree turns while keeping stations on straight sections.
func (p page) routePath(xy ...float64) {
	p.MoveTo(xy[0], xy[1])
	for i := 2; i < len(xy)-2; i += 2 {
		x, y := xy[i], xy[i+1]
		ax, ay := xy[i-2]-x, xy[i-1]-y
		bx, by := xy[i+2]-x, xy[i+3]-y
		a, b := math.Hypot(ax, ay), math.Hypot(bx, by)
		r := min(18, a/2, b/2)
		p.LineTo(x+r*ax/a, y+r*ay/a)
		p.QuadraticTo(x, y, x+r*bx/b, y+r*by/b)
	}
	p.LineTo(xy[len(xy)-2], xy[len(xy)-1])
}

func (p page) stop(x, y float64, fill uint32) {
	if fill == stock {
		fill = navy
	}
	p.dot(x, y, 19, stock)
	p.dot(x, y, 15, fill)
	p.dot(x, y, 7.5, stock)
}
