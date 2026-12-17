package metro

import (
	"embed"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"math/rand/v2"
	"sync"

	"github.com/nao1215/imaging"
)

//go:embed paper/*.jpg paper/*.png
var paperScans embed.FS

var ticketStock = sync.OnceValues(func() (*image.Gray, *image.Gray) {
	load := func(name string) *image.Gray {
		f, err := paperScans.Open("paper/" + name)
		if err != nil {
			panic(err)
		}
		defer f.Close()
		img, _, err := image.Decode(f)
		if err != nil {
			panic(err)
		}
		return img.(*image.Gray)
	}
	return load("folds.jpg"), load("tears.png")
})

func (m *network) ticket(y float64) {
	// Print the type and the cut paper together before moving the ticket.
	paper := *m
	paper.random = rand.New(rand.NewPCG(m.accountID, m.accountBattles))
	paper.page = newPage(m.w, ticketHeight)
	// Bound the rise at the ends instead of the angle on wider cards.
	rise := math.Copysign(4+paper.rnd(5), paper.rnd(1)-.5)
	x, dy := paper.rnd(20)-10, paper.rnd(6)-3
	fold := paper.printTicket(m.rating)
	// The shadow stays on the map as the paper lifts away from it.
	const pad = 8
	bounds := paper.dst.Bounds()
	bounds.Max.Y += 2 * pad
	shadow := image.NewRGBA(bounds)
	draw.DrawMask(shadow, paper.dst.Rect.Add(image.Pt(0, pad)), image.NewUniform(color.RGBA{3, 6, 10, 46}), image.Point{}, paper.dst, image.Point{}, draw.Src)
	bent := image.NewRGBA(bounds)
	paper.bend(bent, fold, pad)

	m.Push()
	m.Translate(x, y+dy)
	m.RotateAbout(math.Atan2(2*rise, m.w), m.w/2, ticketHeight/2)
	m.DrawImage(imaging.Blur(shadow, 1.7), 1, 2-pad)
	m.DrawImage(bent, 0, -pad)
	m.Pop()
}

func (m *network) printTicket(l line) int {
	mode := m.mode
	height := float64(m.dst.Rect.Dy())
	const seam = 324.
	right := m.w - ticketMargin
	// The map shows through the perforations and the shadow follows the cut.
	m.DrawCircle(seam, 0, 12)
	m.DrawCircle(seam, height, 12)
	for y := 20.; y < height-20; y += 12 {
		m.DrawRectangle(seam-2, y, 4, 8)
	}
	if mode == tram {
		for y := 6.; y < height; y += 12 {
			m.DrawCircle(right, y, 3.5)
		}
		m.DrawCircle(ticketMargin, height/2, 8)
	}
	m.Clip()
	m.InvertMask()
	m.Push()
	m.box(ticketMargin, 0, seam-ticketMargin, height, 10, navy)
	m.rule(rgb(navy), seam-12, 0, 12, height)
	switch mode {
	case ferry:
		m.poly(rgb(0xd4eaf7), seam, 0, right-23, 0, right, 23, right, height, seam, height)
		count := int((right-seam)/46 + .5)
		dx := (right - seam) / float64(count)
		for i, color := range []uint32{0x73b9d2, 0x277fa4} {
			m.SetColor(rgb(color))
			h := height - 15 + float64(i)*8
			m.MoveTo(seam, h)
			for j := 0; j < count; j++ {
				x := seam + float64(j)*dx
				m.CubicTo(x+dx*.27, h-13, x+dx*.73, h+13, x+dx, h)
			}
			m.LineTo(right, height)
			m.LineTo(seam, height)
			m.Fill()
		}
	case tram:
		m.rule(rgb(0xcce7d7), seam, 0, right-seam, height)
		for _, h := range []float64{10, height - 15} {
			m.rule(rgb(0x417e70), seam, h, right-seam-12, 2)
			m.rule(rgb(0x417e70), seam, h+4, right-seam-12, 2)
		}
	case express:
		m.rule(rgb(0xf4e1be), seam, 0, right-seam, height)
		m.rule(rgb(0xe68b36), seam, 0, right-seam, 14)
		m.rule(rgb(navy), seam, height-16, right-seam, 16)
		for i := 0; i < 7; i++ {
			x := right - 16 - float64(i)*14
			m.poly(rgb(0xe68b36), x, height-16, x+7, height-16, x-5, height, x-12, height)
		}
	}
	fold := m.wear(seam, right)
	m.Translate(80, height/2)
	m.Scale(.92, .92)
	m.emblem(mode, l.bandColor())
	m.Pop()

	if l.band == "" {
		m.text(bold, 28, stock, 218, 66, middle, 186, m.labels["overview_rating"])
	} else {
		m.score(l, rank, 218, 48, 186, 61, stock, l.bandColor())
	}

	keys := l.ratingMetrics()
	dx := (right - seam - 32) / float64(len(keys))
	for i, k := range keys {
		m.value(l, k, seam+16+(float64(i)+.5)*dx, 51, dx, 34)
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
	for x := 100; x < w-100; x++ {
		d := columns[x+4] - columns[x-4]
		if max(d, -d) > contrast {
			fold, contrast = x, max(d, -d)
		}
	}
	if m.random.IntN(4) != 0 {
		return fold
	}

	// Two textured cuts. Black is missing paper; the lighter rim is
	// exposed fibre and mid-grey leaves the stock unchanged.
	tw, th := tears.Rect.Dx(), tears.Rect.Dy()/2
	x0 = int(seam + 20 + m.rnd(right-seam-40-float64(tw)))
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
		curl := min(1, max(0, 1-(float64(edge)-ticketMargin)/125))
		ridge := math.Exp(-math.Abs(float64(x-fold)) / 42)
		offset := float64(pad) - (lift*curl*curl + 2*ridge)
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
		m.SetLineWidth(6)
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
