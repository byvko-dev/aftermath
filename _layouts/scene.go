package main

import (
	c "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	"math"
	"strings"
)

const pen = "Avenir Next Demi-Bold"
const iowan = "Iowan Old Style"
const light = "Helvetica Neue Light"

func val(l line, k c.Tag) string {
	return l.values[k] + map[int]string{-1: "↓", 1: "↑"}[l.delta[k]]
}
func details(l line) string {
	return l.values[games] + " btl   " + val(l, wr) + "   " + val(l, dmg) + " dmg   " + val(l, wn) + " wn8"
}
func (p *poster) note(i int, x, y, w float64, face string, ink uint32) {
	l := p.rows[i]
	p.fit(face, 24, ink, x, y, middle, w, l.name)
	p.fit(medium, 17, ink, x, y+26, middle, w, details(l))
	p.fit(cond, 16, ink, x, y+47, middle, w, l.award)
}
func (p *poster) summary() string {
	return p.a.values[games] + " battles    " + val(p.a, wr) + " WR    " + val(p.a, dmg) + " dmg    " + val(p.a, tier) + " tier"
}
func (p *poster) league() string {
	return p.b.band + "   " + p.b.values[rank] + " rating     /     " + p.b.values[games] + " battles    " + val(p.b, wr) + " WR    " + val(p.b, dmg) + " dmg    " + p.b.values[overview[3]] + " DR"
}
func (p *poster) stamp(x, y, w float64, face string, ink uint32) {
	p.fit(face, 26, ink, x, y, middle, w, p.player)
	p.fit(medium, 16, ink, x, y+29, middle, w, p.view+"    /    "+p.date)
}
func (p *poster) leadScore(x, y, w float64, face string, ink uint32) {
	p.fit(face, w*.43, ink, x, y, middle, w, p.score)
	p.fit(pen, 19, ink, x, y+w*.26, middle, w, p.band)
}
func (p *poster) perf(i int) float64   { return amount(p.rows[i], wn) / p.peak(wn) }
func (p *poster) volume(i int) float64 { return amount(p.rows[i], games) / p.peak(games) }
func (p *poster) arc(x, y, r, a, b, t float64, ink uint32) {
	p.SetColor(rgb(ink))
	p.SetLineWidth(t * scale)
	p.DrawArc(x, y, r, a, b)
	p.Stroke()
}
func (p *poster) curve(t float64, ink uint32, xy ...float64) {
	p.SetColor(rgb(ink))
	p.SetLineWidth(t * scale)
	p.MoveTo(xy[0], xy[1])
	p.CubicTo(xy[2], xy[3], xy[4], xy[5], xy[6], xy[7])
	p.Stroke()
}
func (p *poster) place(x, y, a float64, fn func()) {
	p.Push()
	p.Translate(x, y)
	p.Rotate(a)
	fn()
	p.Pop()
}
func (p *poster) paper(w, h float64) *poster { q := *p; q.page = newPage(w, h); return &q }
func (p *poster) mount(q *poster, x, y, a float64) {
	p.place(x, y, a, func() { p.Scale(1./scale, 1./scale); p.DrawImageAnchored(q.dst, 0, 0, .5, .5) })
}
func (p *poster) glow(x, y, r float64, col uint32) {
	for i := range 30 {
		p.SetRGBA255(int(col>>16), int(col>>8&255), int(col&255), 3+i)
		p.DrawCircle(x, y, r*(1-float64(i)/30))
		p.Fill()
	}
}
func (p *poster) caption(i int, x, y, w float64, face string, ink uint32) {
	l := p.rows[i]
	p.fit(face, 24, ink, x, y, left, w, l.name)
	p.fit(medium, 17, ink, x, y+25, left, w, details(l))
	p.fit(cond, 15, ink, x, y+45, left, w, strings.ToUpper(l.award))
}
func polar(x, y, r, a float64) (float64, float64) { return x + r*math.Cos(a), y + r*math.Sin(a) }
