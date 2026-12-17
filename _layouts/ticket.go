package main

// The patterned member of the red/green pair issues the ticket. Never
// choose it from the winning track: a change in score isn't a new journey.
func (m *network) ticket(l line, y float64) {
	mode := m.routes[m.red]
	if mode == underground {
		mode = m.routes[m.green]
	}
	const seam = 324.
	right := m.w - ticketMargin
	m.Push()
	m.Translate(0, y)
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
		for i := 0; i < 11; i++ {
			m.dot(right, float64(i)*12+6, 3.5, stock)
		}
		m.dot(ticketMargin, ticketHeight/2, 8, stock)
	case express:
		m.rule(rgb(0xf4e1be), seam, 0, right-seam, ticketHeight)
		m.rule(rgb(0xe68b36), seam, 0, right-seam, 14)
		m.rule(rgb(navy), seam, ticketHeight-16, right-seam, 16)
		for i := 0; i < 7; i++ {
			x := right - 16 - float64(i)*14
			m.poly(rgb(0xe68b36), x, ticketHeight-16, x+7, ticketHeight-16, x-5, ticketHeight, x-12, ticketHeight)
		}
	}
	m.dot(seam, 0, 12, stock)
	m.dot(seam, ticketHeight, 12, stock)
	for i := 0; i < 8; i++ {
		m.rule(rgb(stock), seam-2, 20+float64(i)*12, 4, 8)
	}
	m.Translate(80, ticketHeight/2)
	m.Scale(.92, .92)
	m.emblem(mode, l.bandColor())
	m.Pop()
	m.score(l, 218, y+51, 178, 56, stock, l.bandColor())
	dx := (right - seam - 32) / 4
	for i, k := range overview {
		m.value(l, k, seam+16+(float64(i)+.5)*dx, y+54, dx, 30, navy)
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
