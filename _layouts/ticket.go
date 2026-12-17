package main

import (
	"embed"
	"image"
	"image/color"
	"image/draw"
	"math"
	"math/rand/v2"
	"strconv"
	"sync"

	"github.com/nao1215/imaging"
)

//go:embed paper/*.jpg paper/*.png
var paperScans embed.FS

var ticketStock = sync.OnceValues(func() (*image.Gray, *image.Gray) {
	load := func(name string) *image.Gray {
		f, err := paperScans.Open("paper/" + name)
		check(err)
		defer f.Close()
		img, _, err := image.Decode(f)
		check(err)
		return img.(*image.Gray)
	}
	return load("folds.jpg"), load("tears.png")
})

func (m *network) service() service {
	if m.routes[m.red] == underground {
		return m.routes[m.green]
	}
	return m.routes[m.red]
}

func (m *network) ticket(l line, y float64) {
	// Print the type and the cut paper together before moving the ticket.
	id, err := strconv.ParseUint(m.accountID, 10, 64)
	check(err)
	paper := *m
	paper.random = rand.New(rand.NewPCG(id, m.accountBattles))
	paper.page = newPage(m.w, ticketHeight)
	// Bound the rise at the ends instead of the angle on wider cards.
	rise := math.Copysign(4+paper.rnd(5), paper.rnd(1)-.5)
	x, dy := paper.rnd(20)-10, paper.rnd(6)-3
	fold := paper.printTicket(l)
	// The shadow stays on the map as the paper lifts away from it.
	const pad = 8 * scale
	bounds := paper.dst.Bounds()
	bounds.Max.Y += 2 * pad
	shadow := image.NewRGBA(bounds)
	draw.DrawMask(shadow, paper.dst.Rect.Add(image.Pt(0, pad)), image.NewUniform(color.RGBA{3, 6, 10, 46}), image.Point{}, paper.dst, image.Point{}, draw.Src)
	bent := image.NewRGBA(bounds)
	paper.bend(bent, fold, pad)

	m.Push()
	m.Translate(x, y+dy)
	m.RotateAbout(math.Atan2(2*rise, m.w), m.w/2, ticketHeight/2)
	m.Scale(1./scale, 1./scale)
	m.DrawImage(imaging.Blur(shadow, 1.7*scale), scale, 2*scale-pad)
	m.DrawImage(bent, 0, -pad)
	m.Pop()
}

func (m *network) printTicket(l line) int {
	mode := m.service()
	const seam = 324.
	right := m.w - ticketMargin
	// The map shows through the perforations and the shadow follows the cut.
	m.DrawCircle(seam, 0, 12)
	m.DrawCircle(seam, ticketHeight, 12)
	for i := 0; i < 8; i++ {
		m.DrawRectangle(seam-2, 20+float64(i)*12, 4, 8)
	}
	if mode == tram {
		for i := 0; i < 11; i++ {
			m.DrawCircle(right, float64(i)*12+6, 3.5)
		}
		m.DrawCircle(ticketMargin, ticketHeight/2, 8)
	}
	m.Clip()
	m.InvertMask()
	m.Push()
	m.box(ticketMargin, 0, seam-ticketMargin, ticketHeight, 10, navy)
	m.rule(rgb(navy), seam-12, 0, 12, ticketHeight)
	switch mode {
	case ferry:
		m.poly(rgb(0xd4eaf7), seam, 0, right-23, 0, right, 23, right, ticketHeight, seam, ticketHeight)
		count := int((right-seam)/46 + .5)
		dx := (right - seam) / float64(count)
		for i, color := range []uint32{0x73b9d2, 0x277fa4} {
			m.SetColor(rgb(color))
			h := ticketHeight - 15 + float64(i)*8
			m.MoveTo(seam, h)
			for j := 0; j < count; j++ {
				x := seam + float64(j)*dx
				m.CubicTo(x+dx*.27, h-13, x+dx*.73, h+13, x+dx, h)
			}
			m.LineTo(right, ticketHeight)
			m.LineTo(seam, ticketHeight)
			m.Fill()
		}
	case tram:
		m.rule(rgb(0xcce7d7), seam, 0, right-seam, ticketHeight)
		for _, h := range []float64{10, ticketHeight - 15} {
			m.rule(rgb(0x417e70), seam, h, right-seam-12, 2)
			m.rule(rgb(0x417e70), seam, h+4, right-seam-12, 2)
		}
	case express:
		m.rule(rgb(0xf4e1be), seam, 0, right-seam, ticketHeight)
		m.rule(rgb(0xe68b36), seam, 0, right-seam, 14)
		m.rule(rgb(navy), seam, ticketHeight-16, right-seam, 16)
		for i := 0; i < 7; i++ {
			x := right - 16 - float64(i)*14
			m.poly(rgb(0xe68b36), x, ticketHeight-16, x+7, ticketHeight-16, x-5, ticketHeight, x-12, ticketHeight)
		}
	}
	fold := m.wear(seam, right)
	m.Translate(80, ticketHeight/2)
	m.Scale(.92, .92)
	m.emblem(mode, l.bandColor())
	m.Pop()
	m.score(l, 218, 51, 178, 56, stock, l.bandColor())
	dx := (right - seam - 32) / 4
	for i, k := range overview {
		m.value(l, k, seam+16+(float64(i)+.5)*dx, 54, dx, 30, navy)
	}
	return fold
}

func (m *network) wear(seam, right float64) int {
	folds, tears := ticketStock()
	w, h := m.dst.Rect.Dx(), m.dst.Rect.Dy()
	// Crop a continuous strip across the stub and body. Only the print
	// underneath the lettering is worn, so small digits keep their contrast.
	crop := int(float64(folds.Rect.Dx()) * (.7 + m.rnd(.3)))
	x0 := m.random.IntN(folds.Rect.Dx() - crop + 1)
	y0 := m.random.IntN(folds.Rect.Dy() - crop*h/w)
	flip := m.random.IntN(2) == 0
	columns := make([]int, w)
	for y := range h {
		row := folds.Pix[(y0+y*crop/w)*folds.Stride+x0:]
		for x := range w {
			u := x * crop / w
			if flip {
				u = crop - 1 - u
			}
			columns[x] += int(row[u])
			i := m.dst.PixOffset(x, y)
			if m.dst.Pix[i+3] != 255 {
				continue
			}
			light := (int(row[u]) - 127) / 9
			for c := range 3 {
				m.dst.Pix[i+c] = uint8(max(0, min(255, int(m.dst.Pix[i+c])+light)))
			}
		}
	}

	// Find one crease from the scan's strongest light-to-dark transition.
	fold, contrast := 0, -1
	for x := 100 * scale; x < w-100*scale; x++ {
		d := columns[x+4*scale] - columns[x-4*scale]
		if max(d, -d) > contrast {
			fold, contrast = x, max(d, -d)
		}
	}
	if m.random.IntN(4) != 0 {
		return fold
	}

	// Two photographed edges. Black is missing paper; the lighter rim is
	// exposed fibre and mid-grey leaves the stock unchanged.
	tw, th := tears.Rect.Dx(), tears.Rect.Dy()/2
	x0 = int((seam + 20 + m.rnd(right-seam-40-float64(tw)/scale)) * scale)
	y0 = m.random.IntN(2) * th
	bottom := m.random.IntN(2) == 0
	for y := range th {
		dy := y
		if bottom {
			dy = h - y - 1
		}
		for x := range tw {
			v := int(tears.GrayAt(x, y0+y).Y)
			i := m.dst.PixOffset(x0+x, dy)
			if v < 20 {
				clear(m.dst.Pix[i : i+4])
				continue
			}
			for c := range 3 {
				m.dst.Pix[i+c] = uint8(max(0, min(255, int(m.dst.Pix[i+c])+(v-128)/3)))
			}
		}
	}
	return fold
}

func (m *network) bend(dst *image.RGBA, fold, pad int) {
	w, h := m.dst.Rect.Dx(), m.dst.Rect.Dy()
	left := m.random.IntN(2) == 0
	lift := 4 + m.rnd(2)
	for x := range w {
		edge := w - x
		if left {
			edge = x
		}
		curl := min(1, max(0, 1-(float64(edge)/scale-ticketMargin)/125))
		ridge := math.Exp(-math.Abs(float64(x-fold)) / (42 * scale))
		offset := float64(pad) - scale*(lift*curl*curl+2*ridge)
		// Shift the entire printed column, including its transparent cuts.
		dy := int(offset)
		frac := int((offset - float64(dy)) * 256)
		i := dst.PixOffset(x, dy)
		var prev [4]int
		for y := range h {
			j := m.dst.PixOffset(x, y)
			for c := range 4 {
				v := int(m.dst.Pix[j+c])
				dst.Pix[i+c] = uint8((prev[c]*frac + v*(256-frac) + 128) >> 8)
				prev[c] = v
			}
			i += dst.Stride
		}
		for c := range 4 {
			dst.Pix[i+c] = uint8((prev[c]*frac + 128) >> 8)
		}
	}
}

func (m *network) emblem(mode service, ink uint32) {
	switch mode {
	case ferry:
		m.box(-9, -39, 18, 13, 2, ink)
		m.box(-27, -31, 54, 35, 4, ink)
		for _, x := range []float64{-21, -5, 11} {
			m.box(x, -24, 10, 10, 1, navy)
		}
		m.poly(rgb(navy), -31, 2, 0, -10, 31, 2, 31, 11, -31, 11)
		m.poly(rgb(ink), -39, 9, 0, -5, 39, 9, 29, 28, 15, 22, 0, 28, -15, 22, -29, 28)
		m.rule(rgb(navy), -2, 4, 4, 24)
		m.SetColor(rgb(ink))
		m.SetLineWidth(6 * scale)
		m.MoveTo(-39, 35)
		m.CubicTo(-22, 42, -22, 25, -8, 33)
		m.CubicTo(8, 42, 9, 25, 23, 33)
		m.QuadraticTo(31, 39, 39, 34)
		m.Stroke()
	case tram:
		m.path(4, ink, -18, -39, 18, -39)
		m.path(4, ink, -10, -19, 9, -29, -7, -39)
		m.box(-28, -22, 56, 53, 9, ink)
		m.box(-21, -12, 42, 21, 3, navy)
		m.rule(rgb(ink), -2, -13, 4, 23)
		m.dot(-15, 20, 4, navy)
		m.dot(15, 20, 4, navy)
		m.path(5, ink, -16, 29, -26, 41)
		m.path(5, ink, 16, 29, 26, 41)
	case express:
		m.SetColor(rgb(ink))
		m.MoveTo(-42, -24)
		m.LineTo(-8, -24)
		m.CubicTo(8, -24, 16, -13, 39, 5)
		m.QuadraticTo(54, 19, 30, 19)
		m.LineTo(-42, 19)
		m.Fill()
		m.poly(rgb(navy), -9, -17, 5, -17, 25, 0, 3, 0)
		m.rule(rgb(navy), -43, -11, 26, 10)
		m.rule(rgb(navy), -43, 6, 65, 5)
		m.rule(rgb(ink), -42, 25, 70, 5)
	}
}
