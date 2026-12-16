package main

import "math"

func sumi(p *poster) {
	const ink = 0x1a262a
	const fog = 0xf5f0e3
	p.start(780, 736, fog)
	p.dot(177, 221, 122, 0xcb3928)
	for i := range 6 {
		d := float64(i)
		cl := mix(fog, ink, .14+d*.164)
		p.MoveTo(0, 580)
		for x := 0.; x < 360; x += 2 {
			y := 375 + 36*d + 43*math.Sin(x/68+3*d) + 18*math.Sin(x/28+d) + p.rnd(9)
			p.LineTo(x, y)
		}
		p.LineTo(360, 604)
		p.LineTo(0, 604)
		p.SetColor(rgb(cl))
		p.Fill()
	}
	for range 110 {
		x := p.rnd(360)
		h := p.rnd(98)
		p.poly(rgb(ink), x-7, 604, x, 599-h, x+6, 604)
	}
	p.txt(book, 99, white, 176, 196, middle, p.score)
	p.txt(book, 22, white, 176, 269, middle, p.band)
	p.id(book, ink, 35, 40, 708)
	p.rule(rgb(ink), 0, 598, 780, 138)
	p.metrics(p.a, regularKeys, 15, 625, 750, 29, book, white, cream)
	p.rating(37, 683, 704, book, white, cream)
	for i, l := range p.rows {
		y := 92 + float64(i)*103
		p.box(385, y-6, 10, 30, 0, 0xb93920)
		p.tile(l, 411, y, 330, book, ink, 0x704037)
	}
	p.grain(24)
}
func (p *poster) petals(x, y, r float64, n int, cl uint32) {
	for i := range n {
		p.Push()
		p.Translate(x, y)
		p.Rotate(tau * float64(i) / float64(n))
		p.oval(0, r*.44, r*1.68/float64(n), r*(.44+p.rnd(.14)), cl)
		p.Pop()
	}
}
func cutouts(p *poster) {
	const ink = 0x172959
	const sand = 0xffecd1
	p.start(840, 765, sand)
	p.petals(26, 24, 156, 11, 0xfd5430)
	p.petals(865, 327, 120, 8, 0x2b944f)
	p.petals(-38, 659, 104, 12, 0xffac38)
	p.txt(bold, 24, ink, 425, 39, middle, p.player)
	p.txt(medium, 17, ink, 425, 70, middle, p.view+"   /   "+p.date)
	p.petals(234, 263, 179, 13, 0x213bce)
	p.dot(234, 263, 101, 0x213bce)
	p.txt(heavy, 78, sand, 234, 247, middle, p.score)
	p.txt(medium, 18, sand, 234, 305, middle, p.band)
	for i, l := range p.rows {
		x := 440.
		y := 128 + float64(i)*120
		if i > 2 {
			x = 107
			y = 479 + float64(i-3)*121
		}
		if i == 4 {
			x = 450
			y = 487
		}
		if i == 3 {
			x = 100
		}
		p.tile(l, x, y, 301, bold, ink, 0x72482d)
	}
	p.box(423, 594, 379, 140, 60, 0xfac133)
	p.txt(heavy, 37, ink, 463, 635, left, p.b.values[rank])
	p.txt(bold, 17, ink, 756, 636, right, "Rating · "+p.b.band)
	p.metrics(p.b, overview, 439, 682, 347, 21, bold, ink, ink)
	p.metrics(p.a, regularKeys, 61, 670, 345, 24, bold, ink, ink)
	p.grain(13)
}
func comic(p *poster) {
	p.start(812, 705, black)
	p.poly(rgb(0xf94934), 9, 9, 466, 9, 384, 309, 9, 348)
	for y := 18.; y < 324; y += 12 {
		for x := 17.; x < 450-.27*y && y < 341-.093*x; x += 12 {
			p.dot(x, y, 3, 0xc42f28)
		}
	}
	for i := range 18 {
		a := tau * float64(i) / 18
		pt := func(t, r float64) (float64, float64) { return 213 + r*math.Cos(t), 175 + r*.73*math.Sin(t) }
		x, y := pt(a, 207+p.rnd(38))
		a1, b := pt(a-.25, 96)
		u, v := pt(a+.25, 96)
		p.poly(rgb(0xffe143), x, y, a1, b, 213, 175, u, v)
	}
	p.dot(210, 175, 103, 0xffe143)
	for j := 10.; j >= 0; j-- {
		ink := uint32(black)
		if j == 0 {
			ink = white
		}
		p.text(font{fat, 117, .23}.fit(p.score, 307), rgb(ink), 220-j, 158+j, middle, p.score)
	}
	p.box(94, 223, 224, 41, 0, black)
	p.txt(heavy, 19, white, 206, 243, middle, p.band)
	p.poly(rgb(0x57d9ff), 478, 9, 803, 9, 803, 268, 396, 309)
	p.fit(heavy, 24, black, 626, 53, middle, 310, p.player)
	p.txt(cond, 18, black, 626, 87, middle, p.view+"   /   "+p.date)
	for j := range 2 {
		p.metrics(p.a, regularKeys[2*j:2*j+2], 469-26*float64(j), 143+float64(j)*74, 321, 32, heavy, black, black)
	}
	p.poly(rgb(0xfffcf1), 9, 360, 803, 280, 803, 602, 9, 602)
	p.ledger(33, 335, 750, 49, cond, black, 0xa6221f)
	p.box(9, 612, 794, 83, 0, 0xffdf27)
	p.rating(41, 638, 729, heavy, black, black)
	p.grain(15)
}
func bauhaus(p *poster) {
	const base = 0xf3eada
	const blue = 0x1d47ae
	p.start(806, 722, base)
	p.rule(rgb(black), 0, 0, 86, 722)
	p.id(bold, black, 117, 41, 656)
	p.dot(264, 240, 150, 0xe33820)
	p.txt(bold, 105, black, 263, 221, middle, p.score)
	p.txt(bold, 22, black, 266, 302, middle, p.band)
	p.box(112, 410, 304, 276, 0, blue)
	p.side(p.b, 264, 452, 272, bold, white, white)
	for i := range regularKeys {
		y := 75 + float64(i)*178
		p.dot(43, y, 39, 0xffcc27)
		p.metrics(p.a, regularKeys[i:i+1], 0, y-6, 86, 21, bold, black, black)
	}
	for i, l := range p.rows {
		y := 112 + float64(i)*124
		p.tile(l, 461, y, 310, bold, black, blue)
		p.path(3, black, 460, y+90, 774, y+90)
	}
	p.grain(12)
}
func receipt(p *poster) {
	const sheet = 0xfffdf1
	p.start(690, 839, 0x6144ca)
	p.box(47, 42, 616, 790, 0, 0x362475)
	p.box(33, 23, 616, 782, 0, sheet)
	for x := 33.; x < 648; x += 11 {
		p.poly(rgb(sheet), x, 24, x+5, 16, x+11, 24)
		p.poly(rgb(sheet), x, 804, x+5, 811, x+11, 804)
	}
	p.txt(mono, 26, black, 342, 67, middle, p.player)
	p.txt(mono, 17, black, 342, 101, middle, p.view+" / "+p.date)
	p.txt(mono, 88, black, 342, 171, middle, p.score)
	p.txt(mono, 19, black, 342, 228, middle, p.band)
	for _, y := range []float64{258, 345, 647} {
		for x := 59.; x < 618; x += 15 {
			p.path(2, black, x, y, x+6, y)
		}
	}
	p.metrics(p.a, regularKeys, 66, 291, 554, 27, mono, black, black)
	p.ledger(62, 370, 562, 51, mono, black, black)
	p.rating(65, 680, 554, mono, black, black)
	for x := 158.; x < 520; {
		w := 1 + p.rnd(5)
		p.rule(rgb(black), x, 736, w, 41)
		x += w + 1 + p.rnd(4)
	}
	p.grain(28)
}
func press(p *poster) {
	const pink = 0xf4d7bd
	const ink = 0x241d19
	p.start(842, 672, pink)
	p.fit("Baskerville Bold", 63, ink, 421, 56, middle, 762, p.player)
	p.path(4, ink, 28, 108, 814, 108)
	p.path(1, ink, 28, 114, 814, 114)
	p.txt(book, 20, ink, 420, 135, middle, p.view+"     •     "+p.date)
	p.path(1, ink, 28, 155, 814, 155)
	p.fit("Bodoni 72 Bold", 130, ink, 185, 231, middle, 299, p.score)
	p.txt("Baskerville Italic", 29, ink, 187, 311, middle, p.band)
	for i := range 2 {
		p.metrics(p.a, regularKeys[2*i:2*i+2], 30, 372+float64(i)*89, 314, 38, book, ink, ink)
	}
	p.path(1, ink, 363, 174, 363, 544)
	p.ledger(380, 188, 436, 63, book, ink, 0x80412e)
	p.path(4, ink, 28, 557, 814, 557)
	p.rating(49, 598, 739, book, ink, ink)
	p.path(1, ink, 28, 647, 814, 647)
	p.grain(24)
}
func boarding(p *poster) {
	const ink = 0x0b4151
	const bg = 0x073943
	const sky = 0x68ddd6
	p.start(888, 599, bg)
	p.box(24, 27, 840, 545, 24, 0xf7faf2)
	p.box(24, 27, 840, 79, 24, sky)
	p.box(24, 71, 840, 35, 0, sky)
	p.id(bold, ink, 51, 65, 784)
	for y := 37.; y < 566; y += 13 {
		p.path(1, ink, 639, y, 639, y+6)
	}
	for _, y := range []float64{27, 572} {
		p.dot(639, y, 18, bg)
	}
	p.txt(narrow, 96, ink, 48, 179, left, p.score)
	p.txt(medium, 18, ink, 49, 242, left, p.band)
	for i := range 2 {
		p.metrics(p.a, regularKeys[2*i:2*i+2], 343, 147+float64(i)*64, 265, 28, bold, ink, ink)
	}
	p.path(1, ink, 52, 274, 609, 274)
	p.ledger(49, 300, 560, 48, cond, ink, 0x247571)
	p.side(p.b, 749, 197, 188, narrow, ink, ink)
	for y := 433.; y < 531; {
		h := 1 + p.rnd(5)
		p.rule(rgb(ink), 674, y, 151, h)
		y += h + 2 + p.rnd(3)
	}
}
func instant(p *poster) {
	const ink = 0x383330
	const base = 0xfff9ea
	p.start(882, 830, 0x9c674b)
	for i := range 12000 {
		p.dot(p.rnd(882), p.rnd(830), p.rnd(2), []uint32{0x825038, 0xb88259, 0xa46e49}[i%3])
	}
	p.box(24, 24, 834, 120, 1, base)
	p.txt("Marker Felt", 49, ink, 50, 66, left, p.score)
	p.txt(cond, 18, ink, 50, 115, left, p.band)
	p.id("Marker Felt", ink, 258, 51, 570)
	p.metrics(p.a, regularKeys, 247, 94, 593, 24, bold, ink, ink)
	for i, l := range p.rows {
		x := 26 + 282*float64(i%3)
		y := 168 + 276*float64(i/3) + float64(i%2)*11
		if i > 2 {
			x += 132
		}
		p.box(x+5, y+7, 264, 248, 1, 0x664737)
		p.box(x, y, 264, 248, 1, base)
		cl := []uint32{0xec9066, 0x66bdb8, 0xffc672, 0x9387be, 0x7096be}[i]
		p.box(x+10, y+11, 244, 123, 0, cl)
		p.dot(x+61+p.rnd(130), y+64, 37, 0xfff0be)
		for j := range 3 {
			for k := 0.; k < 244; k++ {
				h := 49 + 12*math.Sin(k/40+float64(i+j*3)) + 6*math.Cos(k/14) + p.rnd(5) - float64(j)*14
				p.rule(rgb(mix(cl, 0x0e2238, .3+.3*float64(j))), x+10+k, y+134-h, 1.2, h)
			}
		}
		p.dot(x+132, y+9, 8, 0x8d210e)
		p.dot(x+130, y+6, 6, 0xff4b28)
		p.tile(l, x+16, y+159, 232, "Marker Felt", ink, 0x6e4a39)
	}
	p.box(36, 733, 810, 76, 0, base)
	p.rating(65, 757, 748, "Marker Felt", ink, ink)
	p.grain(19)
}
