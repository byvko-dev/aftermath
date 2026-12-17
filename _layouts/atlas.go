package main

import (
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"

	c "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	"golang.org/x/image/draw"
)

const (
	white  = 0xffffff
	black  = 0x090b0e
	cream  = 0xfff5d9
	bold   = "Helvetica Neue Bold"
	sans   = "Helvetica Neue"
	mono   = "Menlo Bold"
	book   = "Baskerville"
	fat    = "Impact"
	narrow = "DIN Condensed Bold"
	round  = "Arial Rounded MT Bold"
	heavy  = "Avenir Next Heavy"
	medium = "Avenir Next Medium"
	cond   = "Avenir Next Condensed Bold"
	tau    = 2 * math.Pi
	wn     = c.TagWN8
	dmg    = c.TagAvgDamage
	wr     = c.TagWinrate
	games  = c.TagBattles
	tier   = c.TagAvgTier
	rank   = c.TagRankedRating
)

var tankKeys = []c.Tag{games, wr, dmg, wn}
var regularKeys = []c.Tag{games, wr, dmg, tier}
var colnames = []string{"Battles", "Win rate", "Damage", "WN8"}

type poster struct {
	page
	report
	a, b        line
	score, band string
	random      *rand.Rand
}

func atlas(which []string) {
	r, _ := examples(5, "both")
	fmt.Println(r.modes, r.rows)
	themes := []func(*poster){chrome, keys, city, foam, quartz, steps, marbles, flaps,
		sumi, cutouts, comic, bauhaus, receipt, press, boarding, instant,
		vinyl, ridges, metro, mixer, blocks, spokes, braid, contours}
	for i, theme := range themes {
		id := fmt.Sprintf("%02d", i+1)
		if len(which) > 0 && !slices.Contains(which, id) {
			continue
		}
		p := &poster{report: r, a: r.modes[0], b: r.modes[1], score: r.modes[0].values[wn], band: "WN8  ·  " + r.modes[0].band, random: rand.New(rand.NewPCG(12, uint64(i+1)))}
		theme(p)
		w, h := p.dst.Rect.Dx()/scale, p.dst.Rect.Dy()/scale
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.CatmullRom.Scale(dst, dst.Rect, p.dst, p.dst.Rect, draw.Src, nil)
		file, err := os.Create(".amp/in/artifacts/study-" + id + ".jpg")
		check(err)
		check(jpeg.Encode(file, dst, &jpeg.Options{Quality: 94}))
		check(file.Close())
		fmt.Println(id, w, h)
	}
}

func (p *poster) start(w, h float64, col uint32) {
	p.page = newPage(w, h)
	p.SetColor(rgb(col))
	p.Clear()
}
func (p *poster) rnd(n float64) float64 { return p.random.Float64() * n }
func (p *poster) box(x, y, w, h, r float64, col uint32) {
	p.SetColor(rgb(col))
	p.DrawRoundedRectangle(x, y, w, h, r)
	p.Fill()
}
func (p *poster) oval(x, y, w, h float64, col uint32) {
	p.SetColor(rgb(col))
	p.DrawEllipse(x, y, w, h)
	p.Fill()
}
func (p *poster) dot(x, y, r float64, col uint32) { p.oval(x, y, r, r, col) }
func (p *poster) ring(x, y, r, t float64, col uint32) {
	p.SetColor(rgb(col))
	p.SetLineWidth(t * scale)
	p.DrawCircle(x, y, r)
	p.Stroke()
}
func (p *poster) path(t float64, col uint32, pts ...float64) {
	p.SetColor(rgb(col))
	p.SetLineWidth(t * scale)
	p.MoveTo(pts[0], pts[1])
	for i := 2; i < len(pts); i += 2 {
		p.LineTo(pts[i], pts[i+1])
	}
	p.Stroke()
}
func (p *poster) txt(face string, size float64, col uint32, x, y, align float64, s string) {
	p.text(font{face, size, 0}, rgb(col), x, y, align, s)
}
func (p *poster) fit(face string, size float64, col uint32, x, y, align, w float64, s string) {
	p.text(font{face, size, 0}.fit(s, w), rgb(col), x, y, align, s)
}
func (p *poster) id(face string, col uint32, x, y, w float64) {
	p.fit(face, 23, col, x, y, left, w*.57, p.player)
	p.fit(face, 16, col, x+w, y, right, w*.4, p.view+"   /   "+p.date)
}
func mix(a, b uint32, t float64) uint32 {
	t = max(0, min(1, t))
	var v uint32
	for i := 0; i < 24; i += 8 {
		v |= uint32(float64((a>>i)&255)*(1-t)+float64((b>>i)&255)*t) << i
	}
	return v
}
func dark(a uint32) bool { return ((a>>16)*3 + ((a>>8)&255)*6 + (a & 255)) < 1300 }
func (p *poster) fade(y, h, w float64, a, b uint32) {
	for i := 0.; i < h; i++ {
		p.rule(rgb(mix(a, b, i/h)), 0, y+i, w, 1.1)
	}
}
func (p *poster) grain(s int) {
	for i := 0; i < len(p.dst.Pix); i += 4 {
		if p.dst.Pix[i+3] != 255 {
			continue
		}
		v := p.random.IntN(2*s+1) - s
		for j := range 3 {
			p.dst.Pix[i+j] = uint8(max(0, min(255, int(p.dst.Pix[i+j])+v)))
		}
	}
}
func amount(l line, k c.Tag) float64 { v, _ := strconv.ParseFloat(l.values[k], 64); return v }
func (p *poster) peak(k c.Tag) float64 {
	v := 1.
	for _, l := range p.rows {
		v = max(v, amount(l, k))
	}
	return v
}

// Shared units keep the five vehicles and their awards comparable across studies.
func (p *poster) metrics(l line, keys []c.Tag, x, y, w, size float64, face string, ink, sub uint32) {
	dx := w / float64(len(keys))
	for j, k := range keys {
		xx := x + dx*(float64(j)+.5)
		p.stat(font{face, size, 0}.fit(l.values[k], dx-15), rgb(ink), xx, y, middle, l, k, !dark(ink))
		p.fit(medium, 16, sub, xx, y+size*.43+13, middle, dx-6, labels[k])
	}
}
func (p *poster) rating(x, y, w float64, face string, ink, sub uint32) {
	p.txt(face, 32, ink, x, y, left, p.b.values[rank])
	p.fit(medium, 16, sub, x, y+27, left, w*.24, "Rating · "+p.b.band)
	p.metrics(p.b, overview, x+w*.26, y, w*.74, 23, face, ink, sub)
}
func (p *poster) side(l line, x, y, w float64, face string, ink, sub uint32) {
	keys := regularKeys
	label, score := p.band, p.score
	if l.name == "Rating" {
		keys = overview
		label = "Rating  ·  " + l.band
		score = l.values[rank]
	}
	p.fit(face, 76, ink, x, y, middle, w, score)
	p.txt(medium, 18, sub, x, y+49, middle, label)
	for j := range 2 {
		p.metrics(l, keys[2*j:2*j+2], x-w/2, y+104+float64(j)*76, w, 28, face, ink, sub)
	}
}
func (p *poster) title(l line, x, y, w float64, face string, ink, accent uint32) {
	if l.award != "" {
		p.fit(cond, 15, accent, x, y+14, left, w, l.award)
		y -= 8
	}
	p.fit(face, 21, ink, x, y, left, w, l.name)
}
func (p *poster) strip(l line, x, y, w float64, face string, ink, sub uint32) {
	p.title(l, x, y, w*.43-12, face, ink, sub)
	for j, k := range tankKeys {
		xx := x + w*(.49+.145*float64(j))
		p.stat(font{face, 21, 0}.fit(l.values[k], w*.144-14), rgb(ink), xx, y, middle, l, k, !dark(ink))
	}
	p.SetColor(l.mark)
	p.DrawCircle(x+w-2, y, 4)
	p.Fill()
}
func (p *poster) ledger(x, y, w, dy float64, face string, ink, sub uint32) {
	for j, s := range colnames {
		p.fit(medium, 16, sub, x+w*(.49+.145*float64(j)), y, middle, w*.145-6, s)
	}
	for i, l := range p.rows {
		p.strip(l, x, y+dy*(float64(i)+.82), w, face, ink, sub)
	}
}
func (p *poster) tile(l line, x, y, w float64, face string, ink, sub uint32) {
	p.title(l, x, y, w-16, face, ink, sub)
	p.SetColor(l.mark)
	p.DrawCircle(x+w-5, y, 5)
	p.Fill()
	p.metrics(l, tankKeys, x-5, y+40, w+10, 21, face, ink, sub)
}
func (p *poster) tileRow(x, y, w, dy float64, face string, ink, sub uint32) {
	for i, l := range p.rows {
		p.tile(l, x, y+dy*float64(i), w, face, ink, sub)
	}
}
func (p *poster) chip(l line, x, y, w float64, face string, ink, sub uint32) {
	p.fit(face, 19, ink, x, y, middle, w, l.name)
	p.fit(cond, 15, sub, x, y+21, middle, w, l.award)
	p.stat(font{face, 31, 0}, rgb(ink), x, y+50, middle, l, wn, !dark(ink))
	p.txt(medium, 14, sub, x, y+72, middle, "WN8")
	p.SetColor(l.mark)
	p.DrawCircle(x-31, y+72, 4)
	p.Fill()
	for j, k := range tankKeys[:3] {
		yy := y + 101 + float64(j)*27
		p.txt(medium, 15, sub, x-w/2, yy, left, []string{"Btl", "WR", "Dmg"}[j])
		p.stat(font{face, 19, 0}.fit(l.values[k], w-43), rgb(ink), x+w/2-7, yy, right, l, k, !dark(ink))
	}
}
func rgba(v uint32) color.RGBA { return color.RGBA{byte(v >> 16), byte(v >> 8), byte(v), 255} }
