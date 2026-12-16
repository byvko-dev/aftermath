package main

import (
	"math"
	"strings"
)

// Orthographic depth buffer of swept spheres. Surface normals reflect a
// striped studio environment, with self-occlusion at the crossings.
func chrome(p *poster) {
	p.start(792, 704, 0x080913)
	p.id(medium, white, 34, 37, 724)
	const n = 400 * scale
	z := make([]float32, n*n)
	for i := range 1450 {
		t := tau * float64(i) / 1450
		x, y, h := scale*(199+54*(math.Sin(t)+2*math.Sin(2*t))), scale*(181+48*(math.Cos(t)-2*math.Cos(2*t))), scale*(120-68*math.Sin(3*t))
		r := float64(scale) * 35
		for j := int(y - r); j <= int(y+r); j++ {
			for k := int(x - r); k <= int(x+r); k++ {
				d := r*r - math.Pow(float64(j)-y, 2) - math.Pow(float64(k)-x, 2)
				if d > 0 {
					z[j*n+k] = max(z[j*n+k], float32(h+math.Sqrt(d)))
				}
			}
		}
	}
	for i, v := range z {
		if v == 0 {
			continue
		}
		a, b := float64(z[i+1]-z[i-1])/2, float64(z[i+n]-z[i-n])/2
		inv := 2 / (1 + a*a + b*b)
		u, t := a*inv, b*inv
		phase := t + .18*math.Sin(5*u) + .22*u
		col := mix(0x14103a, 0x9190ff, .4+.4*math.Cos(6*phase))
		col = mix(col, 0xee79fd, math.Pow(math.Abs(u), 5))
		col = mix(col, 0xb6faff, math.Pow(math.Max(0, -t), 4))
		col = mix(col, white, math.Exp(-38*math.Pow(phase-.54, 2))+math.Exp(-800*math.Pow(phase+.4, 2)))
		if phase < -.56 {
			col = mix(col, 0x080514, .8)
		}
		p.dst.SetRGBA(i%n, i/n+55*scale, rgba(col))
	}
	p.txt(bold, 102, white, 199, 442, middle, p.score)
	p.txt(medium, 21, 0xc9aaff, 199, 502, middle, p.band)
	p.metrics(p.a, regularKeys, 15, 554, 390, 24, bold, white, 0xb7badb)
	for i, l := range p.rows {
		y := 99 + float64(i)*106
		p.path(1, 0x353948, 430, y-25, 757, y-25)
		p.tile(l, 433, y, 322, medium, white, 0xb7badb)
	}
	p.box(27, 610, 738, 74, 37, 0xbfb8ff)
	p.rating(61, 635, 665, bold, black, 0x352e5a)
}
func keys(p *poster) {
	p.start(770, 650, 0x37322e)
	p.box(11, 10, 748, 624, 28, 0xd3c7b1)
	p.box(17, 12, 736, 610, 24, 0xefe4cb)
	key := func(x, y, w, h float64, cl uint32) {
		p.box(x-2, y, w+4, h+10, 14, 0x4b4038)
		p.box(x, y, w, h+6, 12, mix(cl, black, .36))
		p.box(x+2, y, w-4, h-2, 11, mix(cl, white, .42))
		p.box(x+6, y+3, w-12, h-9, 9, cl)
	}
	p.id(mono, black, 42, 42, 686)
	key(36, 76, 231, 145, 0xb2c2a0)
	p.txt(mono, 69, 0x222c1f, 151, 128, middle, p.score)
	p.txt(mono, 17, 0x222c1f, 151, 187, middle, p.band)
	for i := range regularKeys {
		x := 279 + float64(i)*116
		key(x, 76, 103, 145, 0x565354)
		p.metrics(p.a, regularKeys[i:i+1], x, 133, 103, 27, mono, white, cream)
	}
	for i, l := range p.rows {
		y := 252 + float64(i)*54
		key(36, y, 292, 39, 0xfff8e9)
		p.title(l, 51, y+17, 261, cond, black, 0x96452a)
		for j, k := range tankKeys {
			x := 341 + float64(j)*99
			cl := uint32(0xfff8e9)
			if j == 3 {
				cl = 0xff8752
			}
			key(x, y, 88, 39, cl)
			p.stat(font{mono, 18, 0}, rgb(black), x+41, y+17, middle, l, k, false)
			if i == 0 {
				p.txt(cond, 14, black, x+44, 239, middle, colnames[j])
			}
		}
	}
	key(36, 530, 682, 72, 0x343940)
	p.rating(61, 552, 633, bold, cream, 0xe4d6bd)
	p.grain(8)
}

func city(p *poster) {
	p.start(850, 672, 0x19153e)
	p.fade(0, 380, 850, 0x161342, 0xff848d)
	p.dot(626, 269, 112, 0xffdfa7)
	p.id(bold, white, 33, 35, 784)
	p.txt(narrow, 116, white, 38, 121, left, p.score)
	p.txt(bold, 21, white, 40, 188, left, p.band)
	p.metrics(p.a, regularKeys, 283, 91, 518, 30, bold, white, white)
	for x := 0.; x < 850; x += 15 {
		p.rule(rgb(0x664582), x, 380-p.rnd(120), 16, 180)
	}
	for i, l := range p.rows {
		x := 85 + 170*float64(i)
		y := 380 - 145*amount(l, wn)/p.peak(wn)
		p.poly(rgb(0x172253), x-58, y, x, y+24, x, 418, x-58, 418)
		p.poly(rgb(0x312866), x, y+24, x+58, y, x+58, 418, x, 418)
		p.poly(rgb(0x98edff), x-58, y, x, y-24, x+58, y, x, y+24)
		for j := -5; j <= 5; j++ {
			for k := y + 33 - math.Abs(float64(j))*4; k < 418; k += 11 {
				cl := uint32(0x5748a2)
				if p.rnd(1) > .51 {
					cl = 0x5deaff
				}
				p.rule(rgb(cl), x+float64(j)*10-3, k, 6, 5)
			}
		}
	}
	p.rule(rgb(0x141537), 0, 416, 850, 256)
	for i, l := range p.rows {
		p.chip(l, 85+170*float64(i), 435, 151, cond, white, 0xbab7ff)
	}
	p.rule(rgb(0x2e2c5d), 0, 610, 850, 62)
	p.rating(40, 630, 770, bold, white, 0xffd2cb)
}

// Shade the blurred edge of a glyph mask as a soft inflated surface.
func foam(p *poster) {
	p.start(714, 656, 0xffb6d8)
	p.id(round, 0x4b1b46, 32, 32, 650)
	f := font{heavy, 183, 0}.fit(p.score, 465)
	m := f.mask(p.score)
	w, h := m.Rect.Dx(), m.Rect.Dy()
	x0, y0 := int(250*scale)-w/2, 146*scale-h/2
	for t := 16; t >= 0; t-- {
		p.text(f, rgb(0xa62d76), 250+float64(t)*.4, 146+float64(t), middle, p.score)
	}
	for j := range h {
		for i := range w {
			if m.AlphaAt(i, j).A < 100 {
				continue
			}
			light := .45
			for k := 1; k < 60; k += 3 {
				light += (float64(m.AlphaAt(i+k, j+k).A) - float64(m.AlphaAt(i-k, j-k).A)) / 8200
			}
			col := mix(0xdc1b77, 0xff98cb, light)
			if light > .91 {
				col = mix(col, 0xffefea, math.Sin((light-.91)*18))
			}
			p.dst.SetRGBA(x0+i, y0+j, rgba(col))
		}
	}
	p.txt(round, 21, 0x63235b, 252, 249, middle, p.band)
	p.box(498, 66, 196, 197, 48, 0xffed89)
	for i := range 2 {
		p.metrics(p.a, regularKeys[i*2:i*2+2], 502, 118+float64(i)*76, 188, 23, round, 0x612755, 0x612755)
	}
	for i, l := range p.rows {
		x := 21. + float64(i%2)*345
		y := 282. + float64(i/2)*120
		cl := []uint32{0x9bebcd, 0xffecf8, 0xe3d4ff, 0xb8e5ff, 0xffeb91}[i]
		p.box(x, y+4, 329, 110, 30, 0x612755)
		p.box(x, y, 329, 110, 30, cl)
		p.tile(l, x+20, y+26, 287, round, 0x47144e, 0x773468)
	}
	p.box(366, 522, 329, 114, 30, 0x56204c)
	p.txt(round, 30, white, 389, 550, left, p.b.values[rank])
	p.txt(round, 17, 0xffdf8d, 666, 550, right, "Rating · "+p.b.band)
	p.metrics(p.b, overview, 377, 586, 305, 20, round, white, white)
}

func quartz(p *poster) {
	p.start(738, 724, 0x120e1c)
	p.id(book, cream, 38, 35, 662)
	for i, l := range p.rows {
		y := 122 + float64(i)*127
		x := 340.
		d := 42 + 69*amount(l, wn)/p.peak(wn)
		for j := -1; j <= 1; j++ {
			a := float64(j)
			xx := x - a*10
			yy := y + a*14
			tip := xx - d*(1-.4*math.Abs(a))
			p.poly(rgb(0x8850a9), xx, yy-20, tip, yy+15*a, xx-24, yy+21, xx+10, yy+9)
			p.poly(rgb(0xead6ff), xx, yy-20, tip, yy+a*15, xx-29, yy-1)
			p.poly(rgb(0x512c72), xx-29, yy-1, xx-24, yy+21, xx+10, yy+9)
			p.path(1, white, tip, yy+a*15, xx, yy-20)
		}
		p.tile(l, 383, y-29, 319, book, white, 0xd6b6ee)
	}
	p.side(p.a, 124, 159, 201, book, cream, 0xd9b4fc)
	p.divider(41, 395, 164)
	p.side(p.b, 124, 455, 201, book, cream, 0xd9b4fc)
}
func steps(p *poster) {
	p.start(842, 701, 0xe8e9e1)
	p.id(bold, black, 35, 36, 769)
	p.txt(fat, 112, 0x173bce, 40, 134, left, p.score)
	p.txt(bold, 21, black, 41, 209, left, p.band)
	p.metrics(p.a, regularKeys, 320, 112, 481, 33, bold, black, black)
	for i, l := range p.rows {
		x := 21 + float64(i)*160
		y := 375 - float64(i)*41
		cl := mix(0x152576, 0x4b77ff, float64(i)/4)
		p.poly(rgb(0x9ecaff), x, y, x+44, y-25, x+204, y-25, x+160, y)
		p.poly(rgb(0x0a1852), x+160, y, x+204, y-25, x+204, 577, x+160, 577)
		p.rule(rgb(cl), x, y, 160, 577-y)
		p.chip(l, x+80, y+23, 139, cond, white, 0xe3efff)
	}
	p.box(21, 599, 799, 80, 0, 0xd8ff46)
	p.rating(43, 627, 736, bold, black, black)
}
func marbles(p *poster) {
	p.start(814, 770, 0xfff2df)
	p.id(round, black, 31, 36, 752)
	ball := func(x, y, r float64, cl uint32) {
		p.oval(x+12, y+r*.82, r*.95, r*.24, 0xd1bbaa)
		for j := -int(r * scale); j <= int(r*scale); j++ {
			for i := -int(r * scale); i <= int(r*scale); i++ {
				u, v := float64(i)/r/scale, float64(j)/r/scale
				z := math.Sqrt(1 - u*u - v*v)
				if math.IsNaN(z) {
					continue
				}
				light := .55*z - .5*u - .5*v
				col := mix(mix(cl, 0x290d42, .6), cl, light+.22)
				col = mix(col, white, .42*math.Pow(1-z, 2)+.24*math.Pow(max(light, 0), 4)+.9*math.Exp(-65*((u+.32)*(u+.32)+(v+.51)*(v+.51))))
				p.dst.SetRGBA(int(x*scale)+i, int(y*scale)+j, rgba(col))
			}
		}
	}
	ball(405, 323, 137, 0x2049ff)
	p.txt(round, 86, white, 405, 313, middle, p.score)
	p.txt(round, 19, white, 405, 376, middle, p.band)
	for i, l := range p.rows {
		x := 33.
		y := 141 + float64(i/2)*202
		bx := x + 111
		if i%2 == 1 {
			x = 556
			bx = 677
		}
		if i == 4 {
			x = 295
			bx = 405
			y = 570
		}
		ball(bx, y-51, 14+amount(l, wn)/p.peak(wn)*15, []uint32{0xff6734, 0x10ada5, 0xf2a600, 0xb370fe, 0xff668e}[i])
		p.tile(l, x, y, 227, round, black, 0x745744)
	}
	p.metrics(p.a, regularKeys, 190, 87, 430, 24, round, black, black)
	p.rating(58, 702, 698, round, black, 0x785955)
}
func flaps(p *poster) {
	p.start(810, 620, 0x191d22)
	p.rule(rgb(0xffc43b), 0, 0, 810, 56)
	p.id(mono, black, 32, 28, 745)
	for i, s := range p.score {
		x := 36 + float64(i)*79
		p.box(x, 84, 73, 106, 5, 0x32373d)
		p.txt(narrow, 114, white, x+36, 137, middle, string(s))
		p.path(3, black, x, 137, x+73, 137)
	}
	p.txt(mono, 18, 0xffc43b, 36, 215, left, strings.ToUpper(p.band))
	for i := range 2 {
		p.metrics(p.a, regularKeys[i*2:i*2+2], 383, 104+float64(i)*75, 387, 33, mono, white, 0xe7c25d)
	}
	for i := range 5 {
		y := 265 + float64(i)*51
		for _, v := range [][2]float64{{26, 330}, {362, 99}, {467, 107}, {580, 99}, {685, 99}} {
			p.box(v[0], y, v[1], 46, 4, 0x30343b)
			p.path(1, 0x191a21, v[0], y+23, v[0]+v[1], y+23)
		}
	}
	p.ledger(40, 246, 724, 51, mono, white, 0xffcc54)
	p.rating(39, 555, 730, mono, 0xffcc54, 0xedeeee)
}
