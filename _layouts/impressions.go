package main

import (
	"fmt"
	"math"
	"strings"
)

func film(p *poster) {
	const amber = 0xff993d
	const night = 0x180f0d
	p.start(1124, 814, night)
	p.id(mono, amber, 38, 47, 1048)
	for i, l := range p.rows {
		q := p.paper(351, 239)
		q.box(0, 0, 351, 239, 0, black)
		for j := range 12 {
			x := float64(j)*29 + 4
			q.box(x, 4, 15, 10, 1, cream)
			q.box(x, 225, 15, 10, 1, cream)
		}
		for x := 0.; x < 331; x += 2 {
			a := x * .046
			col := mix(0x220707, []uint32{0xff5c17, 0x71e5c1, 0xffc31c, 0xb780ff, 0xfc6074}[i], .32+p.rnd(.32)+.22*math.Cos(a))
			q.box(x+10, 24, 2, 187, 0, col)
		}
		q.box(10, 125, 332, 87, 0, 0x0e0c13)
		q.fit(fat, 84, cream, 26, 75, left, 189, l.values[wn])
		q.txt(mono, 17, cream, 306, 94, right, "WN8")
		q.title(l, 26, 145, 290, cond, white, amber)
		q.fit(mono, 17, cream, 26, 190, left, 291, l.values[games]+" btl  "+val(l, wr)+"  "+val(l, dmg)+" dmg")
		if i < 3 {
			p.mount(q, 207+float64(i)*351, 332-float64(i)*42, -.12)
		} else {
			p.mount(q, 242+float64(i-3)*351, 608-float64(i-3)*42, -.12)
		}
	}
	p.fit(mono, 21, cream, 45, 121, left, 604, p.summary())
	p.leadScore(932, 550, 239, narrow, amber)
	p.fit(mono, 19, cream, 565, 766, middle, 866, p.league())
	p.grain(36)
}
func zine(p *poster) {
	const pink = 0xff476b
	const paper = 0xe8e3cf
	p.start(915, 859, black)
	p.id(heavy, paper, 38, 38, 835)
	q := p.paper(650, 230)
	q.text(font{fat, 218, .17}.fit(p.score, 500), rgb(paper), 325, 116, middle, p.score)
	p.mount(q, 292, 181, -.09)
	p.fit(fat, 34, pink, 857, 163, right, 259, strings.ToUpper(p.band))
	p.fit(bold, 20, paper, 855, 253, right, 304, p.summary())
	for i, l := range p.rows {
		q := p.paper(853, 93)
		c := uint32(paper)
		if l.award != "" {
			c = pink
		}
		q.box(0, 11, 849, 69, 0, c)
		for x := 0.; x < 848; x += 5 {
			q.box(x, 4+p.rnd(10), 6, 65+p.rnd(17), 0, c)
		}
		q.fit(fat, 43, black, 19, 43, left, 451, strings.ToUpper(l.name))
		q.fit(mono, 16, black, 823, 38, right, 334, details(l))
		q.fit(bold, 15, black, 823, 61, right, 318, l.award)
		p.mount(q, 456, 363+float64(i)*91, []float64{-.031, .012, -.007, .026, -.018}[i])
	}
	p.fit(bold, 21, cream, 457, 812, middle, 800, p.league())
	p.grain(47)
}
func watch(p *poster) {
	const dial = 0x151d21
	const gold = 0xeca964
	p.start(945, 886, 0x070c10)
	x, y := 470., 424.
	for j := 0.; j < 31; j++ {
		p.ring(x, y, 403-j, 1.6, mix(0x172027, 0xa3adb2, .43+.35*math.Sin(j*.79)+p.rnd(.21)))
	}
	p.dot(x, y, 373, dial)
	for j := range 240 {
		a := tau * float64(j) / 240
		r := 358.
		t := 1.
		if j%10 == 0 {
			r = 341
			t = 4
		}
		u, v := polar(x, y, r, a)
		xx, yy := polar(x, y, 366, a)
		p.path(t, cream, u, v, xx, yy)
	}
	for i, v := range [][2]float64{{468, 199}, {262, 364}, {673, 364}, {325, 599}, {611, 599}} {
		x, y := v[0], v[1]
		p.arc(x, y, 78, 3.23, 6.2, 5, 0x34464c)
		a := 3.23 + 2.97*p.perf(i)
		p.arc(x, y, 78, 3.23, a, 5, gold)
		u, v := polar(x, y, 78, a)
		p.dot(u, v, 7, cream)
		p.note(i, x, y+16, 210, cond, cream)
	}
	p.leadScore(469, 407, 166, narrow, gold)
	p.fit(pen, 18, white, 473, 485, middle, 440, p.summary())
	p.fit(medium, 17, cream, 470, 695, middle, 369, p.league())
	p.fit(bold, 19, cream, 23, 27, left, 263, p.player)
	p.txt(medium, 15, cream, 917, 27, right, p.view+" / "+p.date)
	p.grain(7)
}
func glass(p *poster) {
	const lead = 0x100e1b
	p.start(1000, 869, lead)
	p.stamp(501, 39, 495, "Copperplate", cream)
	for i, l := range p.rows {
		x := 106 + 197*float64(i)
		y := 311 + math.Abs(float64(i)-2)*69
		r := 92.
		c := []uint32{0x9946c2, 0x089dba, 0xdd6130, 0x1169ae, 0xbd2558}[i]
		p.arc(x, y, r, math.Pi, tau, 4, cream)
		p.path(3, cream, x-r, y, x-r, 719, x+r, 719, x+r, y)
		for j := range 28 {
			a := tau * float64(j) / 28
			d := 21 + 51*p.perf(i)
			p.place(x, y, a, func() {
				p.poly(rgb(mix(c, 0xffde66, p.rnd(.66))), 0, -d, -8, -65, 0, -87, 8, -65)
				p.poly(rgb(mix(c, cream, p.rnd(.32))), 0, 0, 6, -45, 0, -d, -6, -45)
			})
		}
		p.dot(x, y, 17, cream)
		for j := range 8 {
			u := x - 86 + float64(j)*22
			p.box(u, y+93, 17, 616-y, 0, mix(lead, c, .25+p.rnd(.24)))
		}
		p.chip(l, x, 545, 161, cond, cream, white)
	}
	p.leadScore(502, 139, 196, "Baskerville Bold", cream)
	p.fit(pen, 21, cream, 503, 764, middle, 874, p.summary())
	p.fit(iowan, 21, cream, 503, 823, middle, 889, p.league())
	p.grain(22)
}
func phosphor(p *poster) {
	const ink = 0x6ff7a7
	const bg = 0x021712
	p.start(962, 808, bg)
	p.id(mono, ink, 41, 42, 879)
	p.leadScore(179, 148, 243, mono, ink)
	p.fit(mono, 19, ink, 641, 132, middle, 530, p.summary())
	height := func(u, v float64) float64 {
		z := 0.
		for i := range 5 {
			a := u - 60 - float64(i)*134
			b := v - 91 - 43*math.Cos(float64(i)*3.14)
			z += p.perf(i) * 119 * math.Exp(-(a*a+b*b)/2344)
		}
		return z
	}
	for j := 0.; j < 230; j += 8 {
		for k := 0.; k < 670; k += 8 {
			x := 40 + k + j*.85
			y := 355 + j - height(k, j)
			yy := 355 + j - height(k+8, j)
			p.poly(rgb(bg), x, y, x+8, yy, x+14.8, yy+11, x+6.8, y+11)
			p.path(.9, 0x2aa26b, x, y, x+8, yy)
			p.path(.8, ink, x, y, x+6.8, 363+j-height(k, j+8))
		}
	}
	for i := range 5 {
		u := 60 + 134*float64(i)
		v := 91 + 43*math.Cos(float64(i)*3.14)
		x, y := 40+u+.85*v, 355+v-height(u, v)
		xx := 149 + 164*float64(i)
		yy := 620.
		if i%2 == 1 {
			yy = 221
			xx += 68
		}
		p.path(1.5, ink, x, y, xx, yy+12)
		p.dot(x, y, 6, white)
		p.box(xx-133, yy-18, 266, 76, 0, bg)
		p.note(i, xx, yy, 251, mono, ink)
	}
	p.fit(mono, 20, ink, 479, 752, middle, 901, p.league())
	for y := 0.; y < 808; y += 4 {
		p.SetRGBA(0, 0, 0, .22)
		p.DrawRectangle(0, y, 962, 1)
		p.Fill()
	}
}
func swell(p *poster) {
	const ink = 0x0e3054
	const paper = 0xf4e5bc
	p.start(993, 807, paper)
	p.id(iowan, ink, 38, 43, 914)
	p.dot(772, 212, 107, 0xca402a)
	p.leadScore(771, 202, 155, "Baskerville Bold", paper)
	for i := range 5 {
		x := 145 + 96*float64(i)
		y := 156 + 121*float64(i)
		r := 39 + p.perf(i)*29
		p.curve(r*1.9, ink, -60, y+178, x-130, y+188, x-197, y, x, y)
		p.arc(x, y, r, math.Pi, 6.23, 9, ink)
		for j := range 31 {
			d := float64(j) * r / 33
			cl := mix(ink, 0x4e96a6, p.rnd(1))
			if j%6 == 0 {
				cl = paper
			}
			p.curve(2, cl, -61, y+183+d, x-121, y+180+d, x-189+d, y-d, x, y-d)
			p.arc(x, y, d, 4.69, 6.04, 2, cl)
		}
		for range 100 {
			a := p.rnd(2) + 4.3
			xx, yy := polar(x, y, r+p.rnd(18)-6, a)
			p.dot(xx, yy, 1+p.rnd(8), paper)
			p.ring(xx, yy, p.rnd(5), .7, ink)
		}
		p.caption(i, x+148, y-19, 280, iowan, ink)
	}
	p.rule(rgb(ink), 0, 705, 993, 102)
	p.fit(pen, 20, paper, 490, 731, middle, 846, p.summary())
	p.fit(iowan, 21, paper, 491, 775, middle, 893, p.league())
	p.grain(29)
}
func scorebook(p *poster) {
	const paper = 0xfff8e7
	const ink = 0x1d1722
	p.start(984, 745, paper)
	p.stamp(487, 51, 570, "Baskerville Italic", ink)
	p.leadScore(182, 152, 198, "Bodoni 72 Bold", ink)
	p.fit(iowan, 23, ink, 634, 163, middle, 596, p.summary())
	for j := range 5 {
		y := 303 + float64(j)*34
		p.path(1.8, ink, 41, y, 942, y)
	}
	for i, l := range p.rows {
		x := 126 + 181*float64(i)
		y := 439 - math.Round(p.perf(i)*8)*17
		cl := uint32(ink)
		if l.award != "" {
			cl = 0xb03521
		}
		p.place(x, y, -.5, func() { p.oval(0, 0, 23, 14, cl) })
		p.path(4, cl, x+18, y-6, x+18, y-81)
		for j := range int(p.volume(i) * 3) {
			p.curve(6, cl, x+18, y-78+float64(j)*11, x+20, y-73, x+46, y-74, x+39, y-47)
		}
		p.fit(cond, 21, ink, x, 485, middle, 167, l.name)
		p.txt(iowan, 30, ink, x, 528, middle, val(l, wn))
		p.txt(medium, 15, ink, x, 552, middle, "WN8")
		p.fit(medium, 17, ink, x, 589, middle, 166, l.values[games]+" btl  "+val(l, wr))
		p.txt(medium, 17, ink, x, 615, middle, val(l, dmg)+" dmg")
		p.fit(cond, 16, cl, x, 639, middle, 157, l.award)
	}
	p.path(3, ink, 41, 303, 41, 440)
	p.path(3, ink, 927, 303, 927, 440)
	p.path(9, ink, 943, 303, 943, 440)
	p.fit(iowan, 21, ink, 485, 696, middle, 871, p.league())
	p.grain(14)
}
func stickers(p *poster) {
	p.start(964, 829, 0x272626)
	for j := range 16 {
		y := float64(j) * 55
		p.path(1.5, 0x353334, 0, y, 964, y)
	}
	for _, x := range []float64{17, 947} {
		p.path(17, 0x97938b, x, 0, x, 830)
		for j := range 11 {
			p.dot(x, 15+float64(j)*79, 5, black)
		}
	}
	p.id(heavy, cream, 46, 41, 862)
	p.glow(458, 357, 267, 0x624ee1)
	for j := range 24 {
		a := tau * float64(j) / 24
		p.place(480, 359, a, func() {
			p.poly(rgb(white), -32, -117, 0, -176, 32, -117)
			p.poly(rgb(0x5f44e4), -26, -116, 0, -164, 26, -116)
		})
	}
	p.dot(480, 359, 126, 0x5f44e4)
	p.leadScore(479, 344, 211, fat, cream)
	for i, v := range [][3]float64{{219, 167, -.14}, {689, 140, .1}, {201, 464, .19}, {767, 433, -.18}, {505, 594, -.04}} {
		q := p.paper(331, 126)
		col := []uint32{0xdff442, 0xff745b, 0x66eac1, 0xffade0, 0x98ccff}[i]
		q.box(1, 1, 329, 124, 43, white)
		q.box(8, 8, 315, 110, 37, col)
		q.fit(fat, 28, black, 165, 38, middle, 285, strings.ToUpper(p.rows[i].name))
		q.fit(pen, 17, black, 165, 71, middle, 292, details(p.rows[i]))
		q.fit(cond, 17, black, 165, 94, middle, 277, fmt.Sprintf("%02d   %s", i+1, p.rows[i].award))
		p.mount(q, v[0], v[1], v[2])
	}
	p.fit(heavy, 21, cream, 481, 705, middle, 801, p.summary())
	p.fit(medium, 19, cream, 481, 775, middle, 841, p.league())
	p.grain(21)
}
