package main

import (
	"math"
	"slices"
	"sort"
)

func floors(p *poster) {
	const ink = 0x102433
	p.start(885, 884, 0xe5eeee)
	p.id(mono, ink, 36, 44, 813)
	for i := 4; i >= 0; i-- {
		y := 168 + float64(i)*123
		c := []uint32{0xc3deeb, 0xafd397, 0x69b679, 0xf1c276, 0xb88c60}[i]
		h := 10 + p.volume(i)*23
		p.poly(rgb(mix(c, black, .24)), 56, y, 251, y+60, 251, y+60+h, 56, y+h)
		p.poly(rgb(mix(c, black, .53)), 251, y+60, 442, y, 442, y+h, 251, y+60+h)
		p.poly(rgb(c), 56, y, 251, y-60, 442, y, 251, y+60)
		for j := 0; j < 42; j++ {
			x := 117 + p.rnd(251)
			yy := y - 24 + float64(j)*1.2
			if math.Abs(x-251)*.31+math.Abs(yy-y) > 52 {
				continue
			}
			p.oval(x-9, yy, 15, 4, mix(c, ink, .23))
			t := 12 + p.rnd(12) + p.perf(i)*29
			p.path(3, ink, x, yy, x, yy-t)
			for k := range 3 {
				tip := yy - t + float64(k)*7
				w := 6 + float64(k)*2
				p.poly(rgb(mix(c, 0x003b28, .7)), x, tip, x-w, tip+t*.42, x+w, tip+t*.42)
				p.poly(rgb(mix(c, ink, .44)), x, tip, x-w, tip+t*.42, x, tip+t*.42)
			}
		}
		p.path(1, ink, 434, y+h/2, 488, y+h/2)
		p.dot(434, y+h/2, 4, ink)
		p.tile(p.rows[i], 509, y-18, 329, pen, ink, 0x345669)
	}
	p.leadScore(170, 791, 166, mono, ink)
	p.fit(mono, 18, ink, 575, 774, middle, 546, p.summary())
	p.fit(mono, 18, ink, 575, 827, middle, 546, p.league())
	p.grain(9)
}
func circuit(p *poster) {
	const bg = 0x070b12
	p.start(994, 814, bg)
	p.id(pen, white, 38, 40, 916)
	for j := 25; j >= 0; j-- {
		cl := mix(bg, 0xc82411, math.Exp(-float64(j)*.19))
		w := 11 + float64(j)*2
		if j == 0 {
			cl = 0xffcf88
			w = 3
		}
		p.curve(w, cl, 143, 232, 158, 100, 442, 90, 552, 186)
		p.curve(w, cl, 552, 186, 725, 345, 861, 103, 899, 251)
		p.curve(w, cl, 899, 251, 948, 416, 783, 689, 645, 603)
		p.curve(w, cl, 645, 603, 433, 469, 281, 688, 170, 588)
		p.curve(w, cl, 170, 588, 42, 472, 125, 381, 143, 232)
	}
	for i, v := range [][4]float64{{143, 232, 176, 191}, {552, 186, 550, 93}, {899, 251, 610, 315}, {645, 603, 643, 654}, {170, 588, 153, 667}} {
		x, y := v[0], v[1]
		p.dot(x, y, 12+9*p.perf(i), 0xff4a21)
		p.dot(x, y, 7, white)
		p.caption(i, v[2], v[3], 259, pen, white)
	}
	p.text(font{fat, 130, .18}, rgb(white), 351, 352, middle, p.score)
	p.txt(bold, 21, 0xff6733, 351, 437, middle, p.band)
	p.metrics(p.a, regularKeys, 245, 491, 489, 27, pen, white, 0xb2bfc9)
	p.fit(medium, 19, white, 492, 768, middle, 923, p.league())
}
func metro(p *poster) {
	const paper = 0xf7f5ed
	const ink = 0x122639
	p.start(848, 788, paper)
	p.rule(rgb(ink), 0, 0, 848, 73)
	p.id(bold, white, 31, 37, 786)
	p.path(22, 0xef402c, 351, 73, 351, 157, 430, 236, 430, 621, 536, 727, 858, 727)
	p.path(15, 0x009980, 155, 800, 155, 664, 430, 389, 430, 163, 520, 73)
	p.path(16, 0xffb800, -10, 465, 391, 465, 430, 504, 430, 803)
	p.fit(heavy, 91, ink, 48, 168, left, 269, p.score)
	p.txt(bold, 23, 0xd42c24, 49, 236, left, p.band)
	p.box(30, 276, 314, 171, 9, paper)
	for i := range 2 {
		p.metrics(p.a, regularKeys[2*i:2*i+2], 30, 307+float64(i)*78, 307, 32, bold, ink, ink)
	}
	for i, l := range p.rows {
		y := 157 + float64(i)*116
		x := 430.
		if i == 0 {
			x = 351
		}
		p.dot(x, y, 18, ink)
		p.dot(x, y, 11, paper)
		p.tile(l, 486, y-24, 311, bold, ink, 0x535d61)
	}
	p.box(28, 491, 311, 279, 18, ink)
	p.side(p.b, 181, 549, 273, bold, white, 0xa6e6d6)
}
func cargo(p *poster) {
	const ink = 0x132435
	p.start(1000, 761, 0xffedc3)
	p.fade(0, 550, 1000, 0x92d3db, 0xffedc3)
	p.id(heavy, ink, 33, 42, 934)
	p.path(17, ink, 774, 471, 774, 124, 841, 124, 841, 476)
	p.path(10, ink, 371, 193, 957, 193, 821, 98, 535, 193)
	p.path(3, ink, 427, 193, 427, 273, 601, 273, 601, 193)
	p.box(407, 251, 213, 20, 0, ink)
	p.txt(fat, 143, ink, 43, 164, left, p.score)
	p.fit(bold, 22, ink, 47, 247, left, 286, p.band)
	for i, l := range p.rows {
		x := 54 + float64(i%3)*301
		y := 421.
		if i > 2 {
			y = 302
			x = 355 + float64(i-3)*301
		}
		col := []uint32{0x95502b, 0x055254, 0x384f79, 0xa52d1b, 0x1d6666}[i]
		p.box(x, y, 298, 117, 2, col)
		for k := 0; k < 16; k++ {
			u := x + 8 + float64(k)*18.7
			p.path(7, mix(col, black, .18), u, y+6, u, y+111)
			p.path(1, mix(col, white, .19), u+4, y+6, u+4, y+111)
		}
		p.tile(l, x+19, y+30, 258, cond, white, cream)
	}
	p.poly(rgb(ink), 13, 540, 990, 540, 902, 654, 63, 654)
	p.fit(heavy, 23, white, 479, 588, middle, 784, p.summary())
	p.rule(rgb(0x067082), 0, 641, 1000, 120)
	for range 140 {
		xx := p.rnd(1000)
		p.path(2, 0x69bbb6, xx, 641+p.rnd(21), xx+21, 650)
	}
	p.fit(pen, 20, cream, 499, 708, middle, 948, p.league())
	p.grain(17)
}
func mine(p *poster) {
	p.start(886, 908, 0x190f24)
	p.fade(0, 197, 886, 0x493972, 0xf37e51)
	p.dot(701, 141, 59, 0xffcc75)
	p.stamp(210, 48, 395, pen, cream)
	for j := range 3 {
		for x := 0.; x < 890; x += 5 {
			y := 132 + float64(j)*26 + 14*math.Sin(x/41+float64(j)) + p.rnd(11)
			p.box(x, y, 6, 84, 0, []uint32{0x99506d, 0x43223e, 0x190f24}[j])
		}
	}
	for i, v := range [][2]float64{{197, 299}, {656, 342}, {207, 509}, {659, 624}, {212, 738}} {
		x, y := v[0], v[1]
		c := []uint32{0x98fce2, 0xf58646, 0xdac0ff, 0x55efc7, 0x8cbaff}[i]
		p.glow(x, y-32, 79, c)
		for j := -3; j < 4; j++ {
			p.place(x+float64(j)*8, y-22, float64(j)*.27, func() {
				h := 14 + (p.rnd(22)+p.perf(i)*38)*(1-math.Abs(float64(j))*.14)
				p.poly(rgb(c), -6, 0, -8, -h, 0, -h-11, 7, -h, 8, 0)
				p.poly(rgb(mix(c, black, .49)), 0, 0, 0, -h-11, 7, -h, 8, 0)
			})
		}
		p.path(4, c, x-65, y-21, x+65, y-21)
		p.note(i, x, y+13, 311, pen, white)
	}
	for _, x := range []float64{405, 445} {
		p.path(4, 0xa5734c, x, 158, x, 813)
	}
	for j := range 35 {
		y := 166 + float64(j)*19
		p.path(3, 0xc39a70, 405, y, 445, y)
	}
	p.leadScore(625, 452, 187, heavy, cream)
	p.fit(pen, 19, cream, 672, 777, middle, 385, p.summary())
	p.fit(medium, 20, cream, 445, 862, middle, 813, p.league())
}
func saturn(p *poster) {
	p.start(998, 833, 0x03050c)
	for range 1800 {
		p.dot(p.rnd(998), p.rnd(833), p.rnd(1.5), mix(black, white, p.rnd(.73)))
	}
	rings := func(a float64) {
		p.place(284, 355, -.47, func() {
			p.Scale(1, .205)
			for j := 255.; j < 463; j += 1.2 {
				if j > 367 && j < 385 || j > 422 && j < 426 {
					continue
				}
				p.arc(0, 0, j, a, a+math.Pi, 1.8, mix(0x1c1d26, 0xf5dbb9, p.rnd(.65)+.16*math.Cos(j/29)))
			}
		})
	}
	rings(math.Pi)
	for y := -224.; y <= 224; y += .65 {
		w := math.Sqrt(224*224 - y*y)
		base := mix(0x995049, 0xeee5c8, .58+.15*math.Cos(y/4)+.16*math.Sin(y/21)+p.rnd(.13))
		for x := -w; x < w; x += 1.3 {
			l := .8 - x/390 - y/368 - .47*math.Pow(x/225, 2)
			p.box(284+x, 355+y, 1.55, .97, 0, mix(0x0b101a, base, l))
		}
	}
	rings(0)
	p.leadScore(235, 257, 207, "Didot Bold", black)
	p.id(light, cream, 50, 43, 889)
	for i, v := range [][2]float64{{583, 111}, {698, 230}, {624, 376}, {551, 530}, {445, 639}} {
		x, y := v[0], v[1]
		r := 10 + 23*p.volume(i)
		p.dot(x, y, r, cream)
		p.dot(x+4, y+4, r-2, 0x25232b)
		p.caption(i, x+44, y-7, 246, light, white)
	}
	p.metrics(p.a, regularKeys, 32, 652, 363, 23, pen, white, cream)
	p.fit(light, 21, cream, 501, 773, middle, 863, p.league())
}
func patchbay(p *poster) {
	p.start(884, 781, 0x262321)
	p.id(mono, cream, 38, 37, 808)
	p.leadScore(172, 141, 229, mono, 0xffad42)
	p.metrics(p.a, regularKeys, 350, 138, 500, 29, mono, cream, cream)
	order := []int{0, 1, 2, 3, 4}
	sort.Slice(order, func(i, j int) bool { return p.perf(order[i]) > p.perf(order[j]) })
	for i, l := range p.rows {
		y := 278 + float64(i)*79
		yy := 278 + float64(slices.Index(order, i))*79
		cl := []uint32{0xf67d36, 0x85ce97, 0xd097e5, 0xe2c544, 0x68c9ee}[i]
		p.title(l, 37, y, 251, cond, cream, cl)
		for _, v := range [][2]float64{{315, y}, {578, yy}} {
			p.ring(v[0], v[1], 17, 6, 0x94918b)
			p.dot(v[0], v[1], 13, black)
		}
		for j := 0; j < 3; j++ {
			h := float64(2-j) * 3
			p.curve(8+h, []uint32{black, cl, mix(cl, white, .3)}[j], 315, y+h, 327, y+121, 557, yy+102, 578, yy+h)
		}
	}
	for j, i := range order {
		l := p.rows[i]
		y := 278 + float64(j)*79
		p.txt(mono, 23, white, 613, y-9, left, val(l, wn)+" WN8")
		p.fit(medium, 17, cream, 613, y+18, left, 248, l.values[games]+" btl   "+val(l, wr)+"   "+val(l, dmg)+" dmg")
	}
	p.fit(mono, 19, cream, 442, 729, middle, 809, p.league())
	p.grain(11)
}
func chart(p *poster) {
	const ink = 0x45371d
	const sea = 0xd8d6b4
	p.start(953, 829, sea)
	for j := range 23 {
		a := float64(j) * tau / 23
		x, y := polar(457, 391, 807, a)
		p.path(.65, 0xb8aa80, 457, 391, x, y)
		x, y = polar(851, 107, 1134, a)
		p.path(.55, 0xb4a779, 851, 107, x, y)
	}
	for i, v := range [][2]float64{{166, 184}, {631, 138}, {795, 389}, {536, 545}, {169, 478}} {
		x, y := v[0], v[1]
		r := 62 + 47*p.volume(i)
		for j := 0; j < 6; j++ {
			for k := range 321 {
				a := float64(k) * tau / 320
				d := r*(1+.22*math.Sin(a*5+float64(i))+.067*math.Sin(a*12)+p.rnd(.068)) - float64(j)*6
				xx, yy := polar(x, y, d, a)
				p.LineTo(xx, yy)
			}
			p.SetColor(rgb([]uint32{0xb6c8ac, 0x96b4a0, 0x867849, 0xfde0a2, 0xd4b368, 0xb49c53}[j]))
			p.Fill()
		}
		for range 9 {
			u := p.rnd(52) - 26
			v := p.rnd(32) - 16
			p.poly(rgb(ink), x+u-6, y+v, x+u, y+v-18, x+u+8, y+v)
		}
		p.note(i, x, y+r+27, 275, "Baskerville Italic", ink)
	}
	for i := range 16 {
		a := float64(i) * tau / 16
		p.place(427, 345, a, func() {
			r := 124.
			if i%2 == 1 {
				r = 103
			}
			p.poly(rgb(ink), -17, -60, 0, -r, 17, -60)
			p.poly(rgb(cream), 0, -60, 0, -r, 17, -60)
		})
	}
	p.dot(427, 345, 83, cream)
	p.ring(427, 345, 83, 2, ink)
	p.leadScore(427, 333, 134, "Baskerville Bold", ink)
	p.stamp(310, 41, 496, iowan, ink)
	p.fit(iowan, 21, ink, 219, 726, middle, 406, p.summary())
	p.fit(iowan, 21, ink, 467, 782, middle, 801, p.league())
	p.grain(35)
}
