package main

import "math"

func pond(p *poster) {
	const ink = 0x162427
	const red = 0xc53917
	p.start(900, 820, 0xf5f1e6)
	for _, v := range [][2]float64{{430, 355}, {825, 70}, {-50, 625}} {
		for j := range 9 {
			p.ring(v[0], v[1], 125+float64(j*j)*3.3, 1, 0xdddacf)
		}
	}
	for i, v := range [][3]float64{{138, 150, -1.51}, {730, 196, 1.48}, {749, 485, -.3}, {417, 525, .86}, {214, 404, 1.44}} {
		p.place(v[0], v[1], v[2], func() {
			s := .72 + .38*p.volume(i)
			p.Scale(s, s)
			for _, d := range []float64{-1, 1} {
				for k := 0.; k < 28; k++ {
					p.curve(1.5, 0x73756f, 0, -37, d*(39+k), -50, d*(40+k), -6, d*26, 8)
					p.curve(1, ink, 2, 81, -24, 102, -33+d*k*.4, 135, 12+d*k, 165-k)
				}
			}
			for j := 96; j >= -86; j-- {
				u := float64(j)
				w := math.Sqrt(max(0, 1-math.Pow((u-5)/94, 2))) * (27 - u*.21)
				x := 15 * math.Sin(u/29)
				cl := uint32(ink)
				if i%2 == 0 {
					cl = 0xded6bc
				}
				if math.Sin(u/16) > 1-1.8*p.perf(i) || u < -55 {
					cl = red
				}
				p.oval(x, u, w, 4, cl)
				if j%7 == 0 {
					for k := -w * .76; k < w*.82; k += 8 {
						p.arc(x+k, u, 4, 0, 3.14, .65, mix(cl, cream, .31))
					}
				}
			}
			for _, d := range []float64{-1, 1} {
				p.dot(-13+d*21, -70, 4, ink)
				p.dot(-13+d*21, -71, 1.6, cream)
			}
		})
	}
	p.stamp(430, 49, 381, iowan, ink)
	p.leadScore(442, 333, 206, "Bodoni 72 Bold", ink)
	for i, v := range [][2]float64{{190, 253}, {745, 92}, {735, 317}, {586, 578}, {158, 554}} {
		p.note(i, v[0], v[1], 277, iowan, ink)
	}
	p.fit(iowan, 23, ink, 450, 715, middle, 728, p.summary())
	p.fit(medium, 19, red, 450, 772, middle, 800, p.league())
	p.grain(22)
}
func herbarium(p *poster) {
	const ink = 0x263c26
	const paper = 0xf4ecd5
	p.start(830, 930, paper)
	p.stamp(414, 42, 495, iowan, ink)
	for i, v := range [][2]float64{{346, 157}, {481, 256}, {339, 371}, {496, 489}, {347, 588}} {
		x, y := v[0], v[1]
		dir := math.Copysign(1, x-409)
		r := 34 + p.perf(i)*40
		p.curve(3, 0x425831, 417, 874, 380, 700, 445, y+117, x, y)
		for j := range 4 {
			p.place(x-dir*(26+float64(j)*6), y+74+float64(j)*29, dir*(.4+p.rnd(1.2)), func() { p.oval(0, 29, 9, 33, 0x526239); p.path(.8, 0xc3ae76, 0, 1, 0, 60) })
		}
		for j := range 42 {
			p.place(x, y, tau*float64(j)/42, func() {
				col := mix(0x9e3317, 0xeead1c, p.rnd(1))
				p.oval(0, r*.52, 7, r*(.35+p.rnd(.18)), col)
				p.path(.7, 0x9c3e19, 0, 5, 0, r*.82)
			})
		}
		p.dot(x, y, 19, ink)
		for range 90 {
			xx, yy := polar(x, y, p.rnd(18), p.rnd(tau))
			p.dot(xx, yy, 1.2, 0xffbb3b)
		}
		xx := 141.
		if dir > 0 {
			xx = 693
		}
		p.note(i, xx, y-17, 245, iowan, ink)
	}
	p.leadScore(651, 674, 195, "Didot Bold", ink)
	p.metrics(p.a, regularKeys, 465, 775, 345, 22, iowan, ink, ink)
	p.side(p.b, 158, 684, 251, iowan, ink, ink)
	p.grain(24)
}
func geode(p *poster) {
	p.start(885, 770, 0x0c0919)
	const ice = 0xeba8ff
	for j := 0; j < 246; j++ {
		f := float64(j) / 245
		col := mix(0x231047, 0xac65e5, .46+.33*math.Cos(f*45)+.15*math.Sin(f*207)+p.rnd(.13))
		if j%39 < 3 {
			col = 0xfac37f
		}
		if j > 226 {
			col = mix(col, 0x120d26, (f-.92)*14)
		}
		for k := range 441 {
			a := float64(k) * tau / 440
			r := (389 - 195*f) * (1 + .062*math.Sin(a*8+f*3) + .055*math.Sin(a*5-f*4) + .025*math.Cos(a*17) + p.rnd(.009))
			p.LineTo(14+r*math.Cos(a), 356+r*math.Sin(a)*.68)
		}
		p.SetLineWidth(7)
		p.SetColor(rgb(col))
		p.Stroke()
	}
	p.leadScore(102, 344, 153, iowan, white)
	p.id(iowan, white, 33, 41, 819)
	for i, l := range p.rows {
		y := 131 + float64(i)*116
		x := 480. - math.Abs(2-float64(i))*23
		d := x - 110 - 175*p.volume(i)
		p.path(1.5, 0xfacf97, d, y+10, x-53, y+10, x-20, y-3)
		p.dot(d, y+10, 5, cream)
		p.caption(i, x, y, 277, iowan, white)
		p.fit(iowan, 23, ice, 851, y, right, 78, l.band)
	}
	p.fit(pen, 20, cream, 440, 664, middle, 800, p.summary())
	p.fit(medium, 18, ice, 440, 722, middle, 804, p.league())
	p.grain(20)
}
func delta(p *poster) {
	p.start(920, 748, 0xf7e4c5)
	const clay = 0x812a17
	const ink = 0x3a1c13
	for j := 12; j >= 0; j-- {
		for i := range 5 {
			y := 109 + float64(i)*119
			w := 14 + 54*p.volume(i) + float64(j)*7
			col := mix(0xed9957, 0xf7e4c5, float64(j)/12)
			if j%2 == 0 {
				col = mix(col, clay, .28)
			}
			if j == 0 {
				col = 0x177b81
			}
			p.curve(w, col, -16, 316, 360, 316, 348, y, 582, y)
		}
	}
	for i := range 5 {
		y := 109 + float64(i)*119
		p.dot(582, y, 21, 0x177b81)
		p.dot(582, y, 12, cream)
		p.caption(i, 622, y-13, 267, bold, ink)
	}
	p.fit(heavy, 30, ink, 33, 44, left, 405, p.player)
	p.txt(medium, 17, ink, 35, 83, left, p.view+" / "+p.date)
	p.txt(fat, 87, ink, 31, 156, left, p.score)
	p.fit(bold, 21, clay, 37, 222, left, 194, p.band)
	for j := range 2 {
		p.metrics(p.a, regularKeys[j*2:j*2+2], 23, 504+float64(j)*83, 270, 29, bold, ink, clay)
	}
	p.rule(rgb(clay), 0, 658, 920, 90)
	p.rating(50, 689, 812, bold, cream, cream)
	p.grain(22)
}
func abyss(p *poster) {
	p.start(948, 826, black)
	p.fade(0, 826, 948, 0x072547, 0x020519)
	for range 1100 {
		p.dot(p.rnd(948), p.rnd(826), p.rnd(1.6), mix(0x072040, 0x70cfcd, p.rnd(.53)))
	}
	for i, v := range [][2]float64{{142, 157}, {482, 278}, {776, 131}, {229, 500}, {712, 508}} {
		x, y := v[0], v[1]
		r := 43 + 33*p.volume(i)
		col := []uint32{0x40e0de, 0xff6e9e, 0x8497ff, 0x835bff, 0x71ecee}[i]
		p.glow(x, y, r*2, col)
		for range 27 {
			u := p.rnd(r*1.66) - r*.83
			d := 80 + p.perf(i)*130
			for k := 0.; k < d; k += 2 {
				xx := x + u + math.Sin(u*.16+k/16)*6 + k*.24
				p.dot(xx, y+k, .7+p.rnd(.8), mix(col, 0x081430, .5+.5*k/d))
			}
		}
		for j := 0.; j < r; j++ {
			w := math.Sqrt(r*r - j*j)
			p.path(1.5, mix(0x132248, col, .16+.4*math.Cos(j/r*7)), x-w, y-j, x+w, y-j)
		}
		p.arc(x, y, r, math.Pi, tau, 2, col)
		for j := range 8 {
			p.oval(x-r+r*.25*(float64(j)+.5), y, r/8, 6, col)
		}
		p.note(i, x, y+27, 259, pen, white)
	}
	p.stamp(477, 42, 413, pen, white)
	p.leadScore(464, 489, 193, light, white)
	p.fit(medium, 19, 0x98fdfa, 471, 675, middle, 628, p.summary())
	p.fit(medium, 19, white, 473, 764, middle, 810, p.league())
}
func specimens(p *poster) {
	const ink = 0x31210e
	p.start(968, 784, 0xede6d3)
	p.stamp(481, 46, 437, "Baskerville Italic", ink)
	for i, v := range [][2]float64{{173, 171}, {794, 174}, {168, 471}, {483, 473}, {797, 471}} {
		x, y := v[0], v[1]
		cl := []uint32{0xe99913, 0x279891, 0x7c70bd, 0x4272b8, 0xad3526}[i]
		r := 74 + p.volume(i)*42
		for _, dir := range []float64{-1, 1} {
			p.place(x, y, 0, func() {
				p.Scale(dir, 1)
				for j := 0.; j < 177; j++ {
					a := j*.009 - .78
					d := r * (.65 + .31*math.Cos(4*a+1) + .13*math.Cos(9*a-1) + .022*math.Sin(67*a))
					xx, yy := polar(0, 0, d, a)
					p.path(2.3, ink, 0, 0, xx, yy)
					if int(j)%19 > 1 {
						p.path(2, mix(cl, cream, p.rnd(.3)), 1, 1, xx*.82, yy*.82)
					}
					if int(j)%12 == 0 {
						p.dot(xx*.9, yy*.9, 1.7, cream)
					}
				}
				p.oval(34, 32, 30, 36, ink)
				p.oval(34, 32, 25, 31, cl)
				p.dot(35, 39, 6+p.perf(i)*13, ink)
				p.dot(37, 38, 5, cream)
				p.curve(1, ink, 0, -13, 2, -31, 17, -44, 19, -32)
			})
		}
		p.oval(x, y, 5, 40, ink)
		p.note(i, x, y+99, 275, iowan, ink)
	}
	p.leadScore(485, 167, 210, "Didot", ink)
	p.metrics(p.a, regularKeys, 311, 268, 340, 21, iowan, ink, ink)
	p.fit(iowan, 21, ink, 484, 731, middle, 867, p.league())
	p.grain(30)
}
func timber(p *poster) {
	const ink = 0x321909
	p.start(877, 813, 0xf9e7c1)
	p.id(iowan, ink, 37, 42, 803)
	x, y := 259., 373.
	r := 111.
	var radii []float64
	for i := range 5 {
		r += 17 + 32*p.volume(i)
		radii = append(radii, r)
	}
	for j := int(r) + 12; j > 0; j-- {
		d := float64(j)
		col := mix(0xd57e38, 0xfcd78e, p.rnd(.79))
		if d > r {
			col = mix(ink, 0xa65522, p.rnd(.6))
		}
		for _, v := range radii {
			if math.Abs(v-d) < 1 {
				col = 0x863414
			}
		}
		for k := range 401 {
			a := float64(k) * tau / 400
			rad := d * (1 + .033*math.Sin(5*a+d*.022) + .019*math.Sin(9*a) + .008*math.Sin(23*a) + p.rnd(.005))
			p.LineTo(x+rad*math.Cos(a), y+rad*math.Sin(a))
		}
		p.SetLineWidth(5)
		p.SetColor(rgb(col))
		p.Stroke()
	}
	p.leadScore(x, y-20, 177, "American Typewriter Bold", ink)
	for i, rad := range radii {
		yy := 123 + float64(i)*127
		xx, ay := polar(x, y, rad-13, (float64(i)-2)*.48)
		p.path(2, ink, xx, ay, 598, yy, 620, yy)
		p.dot(xx, ay, 5, ink)
		p.caption(i, 634, yy, 222, iowan, ink)
	}
	p.fit(pen, 20, ink, 425, 702, middle, 770, p.summary())
	p.fit(iowan, 20, ink, 428, 766, middle, 792, p.league())
	p.grain(35)
}
func fireworks(p *poster) {
	p.start(931, 863, 0x0c0821)
	p.stamp(467, 42, 420, light, white)
	for i, v := range [][2]float64{{164, 150}, {739, 146}, {158, 477}, {476, 308}, {775, 477}} {
		x, y := v[0], v[1]
		col := []uint32{0xff6195, 0xffdd7a, 0x75eadd, 0xc79bff, 0xf48239}[i]
		r := 64 + 65*p.perf(i)
		p.glow(x, y, 76, col)
		for j := 0; j < int(55+85*p.volume(i)); j++ {
			a := p.rnd(tau)
			d := r * (.48 + p.rnd(.6))
			for u := .13; u < 1; u += .029 {
				xx, yy := polar(x, y, d*u, a)
				p.dot(xx, yy+u*u*27, p.rnd(1.6)+.4, mix(0x160e30, col, p.rnd(.55)+.45*u))
			}
		}
		p.dot(x, y, 7, white)
		p.note(i, x, y+r+40, 284, pen, white)
	}
	p.leadScore(466, 645, 200, light, white)
	p.fit(medium, 20, cream, 465, 733, middle, 810, p.summary())
	p.fit(medium, 19, 0xd7c9fd, 465, 799, middle, 815, p.league())
}
