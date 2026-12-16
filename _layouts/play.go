package main

import (
	"fmt"
	"math"
	"strings"
)

func islands(p *poster) {
	const ink = 0x251e47
	p.start(946, 815, ink)
	p.fade(0, 815, 946, 0x382875, 0xd58597)
	for range 180 {
		p.box(p.rnd(943), p.rnd(490), 3, 3, 0, 0xffd5ae)
	}
	for x := 0.; x < 950; x += 8 {
		y := 622 + 8*math.Floor(math.Sin(x/50)*7+math.Cos(x/29)*4+p.rnd(2))
		p.box(x, y, 8, 301, 0, 0x643e77)
		p.box(x, 691+p.rnd(42), 8, 150, 0, ink)
	}
	p.id(mono, cream, 34, 36, 876)
	p.dot(474, 187, 109, 0xffcf88)
	p.leadScore(474, 180, 189, mono, ink)
	for i, v := range [][2]float64{{164, 246}, {776, 233}, {204, 529}, {476, 436}, {748, 540}} {
		x, y := v[0], v[1]
		for j := -14; j < 14; j++ {
			xx := x + float64(j)*8
			h := 8 * math.Ceil(p.rnd(4)+(14-math.Abs(float64(j)))*.55)
			p.box(xx, y, 8, h, 0, ink)
			p.box(xx, y, 8, 6+math.Floor(p.rnd(4))*4, 0, 0x9c5272)
			p.box(xx, y-7, 8, 9, 0, 0x99e88f)
		}
		p.note(i, x, y-78, 260, mono, white)
		for j := range int(2 + 5*p.perf(i)) {
			xx := x + float64(j)*19 - 55
			p.box(xx, y-120, 12, 18, 2, 0xffaa39)
			p.box(xx+2, y-118, 4, 11, 0, cream)
		}
		p.box(x+90, y-43, 4, 36, 0, cream)
		p.box(x+94, y-43, 22, 15, 0, 0xff5374)
	}
	p.fit(mono, 19, cream, 473, 679, middle, 730, p.summary())
	p.fit(mono, 19, cream, 472, 764, middle, 880, p.league())
}
func pinball(p *poster) {
	const bg = 0x210d38
	const pink = 0xff4a8b
	const blue = 0x56f1f1
	p.start(834, 924, bg)
	p.id(narrow, cream, 50, 37, 734)
	for _, d := range []float64{-1, 1} {
		p.place(417, 0, 0, func() {
			p.Scale(d, 1)
			p.path(12, pink, 80, 85, 264, 85, 387, 208, 387, 635, 220, 802)
			p.path(3, blue, 80, 68, 267, 68, 403, 204, 403, 645, 242, 804)
			for j := range 9 {
				p.dot(358, 243+float64(j)*43, 6, cream)
			}
			p.path(34, 0x5d1d68, 210, 765, 52, 822)
			p.path(25, blue, 210, 758, 52, 815)
			p.dot(211, 758, 9, bg)
		})
	}
	for i, v := range [][2]float64{{212, 225}, {622, 225}, {417, 369}, {220, 541}, {612, 541}} {
		x, y := v[0], v[1]
		c := uint32(pink)
		if i%2 == 0 {
			c = blue
		}
		p.glow(x, y, 118, c)
		p.ring(x, y, 63, 9, c)
		p.arc(x, y, 78, -math.Pi*.5, tau*p.perf(i)-math.Pi*.5, 4, cream)
		p.dot(x, y, 52, bg)
		l := p.rows[i]
		p.fit(narrow, 47, cream, x, y-4, middle, 83, val(l, wn))
		p.txt(cond, 14, c, x, y+26, middle, "WN8")
		p.fit(bold, 21, white, x, y+106, middle, 268, l.name)
		p.fit(medium, 17, cream, x, y+132, middle, 252, l.values[games]+" btl   "+val(l, wr)+"   "+val(l, dmg)+" dmg")
		p.txt(cond, 16, c, x, y+155, middle, l.award)
	}
	p.leadScore(417, 133, 208, fat, 0xffdd56)
	p.fit(pen, 20, white, 417, 734, middle, 554, p.summary())
	p.fit(medium, 19, cream, 417, 872, middle, 752, p.league())
}
func lanterns(p *poster) {
	const bg = 0x170f1a
	p.start(944, 877, bg)
	p.fade(0, 775, 944, 0x0c0d1a, 0x411621)
	for range 330 {
		p.dot(p.rnd(944), p.rnd(846), p.rnd(2), 0x96562b)
	}
	p.curve(6, black, -20, 27, 296, 183, 649, 182, 955, 31)
	for i, l := range p.rows {
		x := 104 + 184*float64(i)
		y := 269 + math.Sin(float64(i)*.79)*134
		r := 86 + p.volume(i)*51
		p.path(4, black, x, 0, x, y)
		p.glow(x, y, 185, 0xdc3922)
		p.box(x-33, y-r-15, 66, 2*r+30, 3, black)
		for u := -r; u <= r; u++ {
			w := 72 * math.Pow(1-math.Pow(u/r, 2), .28)
			c := mix(0xb0210f, 0xffc96c, 1-math.Abs(u/r))
			if int(u)%11 == 0 {
				c = 0x991b12
			}
			p.path(1.7, c, x-w, y+u, x+w, y+u)
		}
		for j, d := range l.values[wn] {
			p.txt("Kaiti SC Bold", 46, black, x, y+(float64(j)-float64(len(l.values[wn])-1)/2)*41, middle, string(d))
		}
		p.txt(pen, 13, cream, x, y+r+7, middle, "WN8")
		p.fit(cond, 20, cream, x, y+r+43, middle, 171, l.name)
		p.fit(pen, 17, white, x, y+r+69, middle, 158, l.values[games]+" btl   "+val(l, wr))
		p.txt(pen, 16, white, x, y+r+92, middle, val(l, dmg)+" dmg")
		p.fit(cond, 16, 0xffbe68, x, y+r+116, middle, 160, l.award)
	}
	p.stamp(472, 43, 425, iowan, cream)
	p.leadScore(469, 209, 199, "Kaiti SC Bold", cream)
	p.fit(pen, 21, cream, 472, 727, middle, 790, p.summary())
	p.fit(iowan, 23, cream, 472, 822, middle, 853, p.league())
	p.grain(16)
}
func felt(p *poster) {
	p.start(980, 713, 0x3b1912)
	p.box(16, 16, 948, 681, 33, 0x0a4337)
	p.box(45, 45, 890, 623, 21, 0x136455)
	for _, x := range []float64{45, 490, 935} {
		for _, y := range []float64{44, 669} {
			p.dot(x, y, 34, 0x9a6a42)
			p.dot(x, y, 30, black)
		}
	}
	for i, v := range [][2]float64{{119, 214}, {556, 116}, {892, 238}, {864, 490}, {153, 491}} {
		x, y := v[0], v[1]
		c := []uint32{0xffb308, 0x165dda, 0xd42415, 0x752e93, 0xf05207}[i]
		r := 30 + p.volume(i)*17
		p.dot(x+6, y+9, r, 0x093b34)
		for j := r; j > 0; j-- {
			p.dot(x-(r-j)*.27, y-(r-j)*.34, j, mix(black, c, 1.8-j/r*1.34))
		}
		p.dot(x, y, r*.59, cream)
		p.fit(bold, 22, black, x, y, middle, r*.97, strings.Fields(p.rows[i].name)[0])
		p.oval(x-r*.41, y-r*.66, 8, 4, white)
		xx := x + 62
		if i == 2 || i == 3 {
			xx = x - 319
		}
		p.caption(i, xx, y-15, 251, pen, white)
	}
	p.stamp(267, 101, 345, pen, white)
	p.leadScore(467, 317, 215, "Bodoni 72 Bold", cream)
	p.fit(medium, 19, white, 475, 404, middle, 573, p.summary())
	p.fit(medium, 19, cream, 489, 596, middle, 810, p.league())
	p.poly(rgb(0xe2bd7b), 0, 390, 0, 408, 308, 321, 308, 317)
	p.grain(27)
}
func stitch(p *poster) {
	const ink = 0x86222a
	const blue = 0x23496b
	p.start(842, 812, 0xf2e6c5)
	for x := 0.; x < 842; x += 3 {
		p.path(.45, 0xd4bea6, x, 0, x, 812)
		p.path(.45, 0xd7c4a9, 0, x, 842, x)
	}
	cross := func(x, y float64, c uint32) { p.path(2.5, c, x-3, y-3, x+3, y+3); p.path(2.5, c, x-3, y+3, x+3, y-3) }
	for x := 0; x < 105; x++ {
		for y := 0; y < 8; y++ {
			if abs := int(math.Abs(float64(x%14) - 7)); abs == y || abs == 7-y || y == 3 && x%7 == 0 {
				for _, b := range []float64{11, 745} {
					cross(5+float64(x*8), b+float64(y*8), ink)
				}
			}
		}
	}
	p.id("American Typewriter Bold", blue, 41, 110, 759)
	m := font{heavy, 132, 0}.mask(p.score)
	for y := 0; y < m.Rect.Dy(); y += 20 {
		for x := 0; x < m.Rect.Dx(); x += 20 {
			if m.AlphaAt(x, y).A > 100 {
				cross(224+float64(x-m.Rect.Dx()/2)/3, 225+float64(y-m.Rect.Dy()/2)/3, ink)
			}
		}
	}
	p.txt(pen, 19, ink, 223, 326, middle, p.band)
	p.metrics(p.a, regularKeys, 441, 215, 357, 25, iowan, blue, blue)
	for i, l := range p.rows {
		y := 385 + float64(i)*57
		p.title(l, 51, y, 257, iowan, blue, ink)
		for j := range int(2 + 15*p.volume(i)) {
			cross(335+float64(j)*8, y, ink)
		}
		p.fit(pen, 19, blue, 792, y, right, 300, details(l))
	}
	p.fit(iowan, 21, ink, 420, 689, middle, 751, p.league())
	p.grain(26)
}
func library(p *poster) {
	p.start(917, 776, 0x271611)
	p.stamp(453, 48, 521, "Didot Bold", cream)
	p.leadScore(241, 156, 222, "Didot Bold", cream)
	p.metrics(p.a, regularKeys, 423, 151, 430, 28, iowan, cream, cream)
	y := 239.
	for i, l := range p.rows {
		h := 49 + 48*p.volume(i)
		w := 655 + 183*p.perf(i)
		q := p.paper(w, h+9)
		c := []uint32{0x1e5961, 0xa84529, 0x4f2d4a, 0x283757, 0x185448}[i]
		q.box(0, 0, w, h+8, 7, black)
		for j := 0.; j < h; j++ {
			q.box(0, j, w, 1.4, 0, mix(mix(c, black, math.Pow(j/h, 4)*.76), cream, .22*math.Exp(-math.Pow((j/h-.12)*16, 2))))
		}
		for _, s := range []float64{29, 37, w - 93, w - 88, w - 21} {
			q.path(2, 0xc29353, s, 3, s, h-3)
		}
		q.title(l, 57, h/2, 238, "Baskerville Bold", cream, cream)
		q.fit(iowan, 19, cream, w-108, h/2, right, w-423, details(l))
		q.txt(iowan, 21, cream, w-54, h/2, middle, fmt.Sprintf("%02d", i+1))
		p.mount(q, 441+p.rnd(33), y+h/2, 0)
		y += h + 6
	}
	p.box(0, y, 917, 10, 0, 0xa67242)
	p.fit(iowan, 22, cream, 458, 727, middle, 820, p.league())
	p.grain(20)
}
func hand(p *poster) {
	p.start(1050, 762, 0x063a35)
	p.id(iowan, cream, 53, 44, 940)
	p.leadScore(526, 145, 268, "Bodoni 72 Bold", cream)
	p.fit(pen, 21, cream, 528, 262, middle, 880, p.summary())
	for i, l := range p.rows {
		q := p.paper(188, 317)
		col := uint32(0x141917)
		if l.delta[wn] < 0 {
			col = 0xaf231b
		}
		q.box(3, 6, 184, 309, 10, 0x032720)
		q.box(0, 0, 182, 308, 10, 0xfff8e4)
		q.txt(iowan, 21, col, 13, 24, left, strings.Fields(l.name)[0])
		q.fit(cond, 22, black, 91, 67, middle, 169, l.name)
		q.fit(cond, 16, col, 91, 91, middle, 167, l.award)
		q.txt("Didot Bold", 46, col, 91, 146, middle, l.values[wn])
		q.txt(bold, 15, col, 91, 180, middle, "WN8")
		q.fit(pen, 18, black, 91, 227, middle, 169, l.values[games]+" btl   "+val(l, wr))
		q.txt(pen, 18, black, 91, 254, middle, val(l, dmg)+" dmg")
		q.poly(rgb(col), 156, 267, 165, 282, 156, 297, 147, 282)
		a := float64(i - 2)
		p.mount(q, 526+a*191, 447+a*a*15, a*.127)
	}
	p.fit(iowan, 23, cream, 525, 718, middle, 915, p.league())
	p.grain(27)
}
func mobile(p *poster) {
	p.start(937, 832, 0xedece3)
	const ink = 0x1b2728
	p.path(3, ink, 464, 0, 464, 101, 206, 172, 206, 275)
	p.path(3, ink, 464, 101, 720, 109, 720, 199)
	p.path(3, ink, 569, 106, 569, 374, 520, 385, 520, 512)
	p.path(3, ink, 569, 374, 794, 404, 794, 541)
	p.path(3, ink, 206, 275, 146, 323, 146, 355)
	p.path(3, ink, 206, 275, 329, 227, 329, 540)
	for i, v := range [][2]float64{{146, 360}, {329, 550}, {520, 525}, {794, 550}, {720, 199}} {
		x, y := v[0], v[1]
		cl := []uint32{0x1d398d, 0x111213, 0xd53b15, 0xf5b804, 0x00887b}[i]
		r := 45 + 56*p.volume(i)
		if i == 4 {
			p.path(2, ink, 720, 110, 720, y)
		}
		p.place(x, y, .4-float64(i)*.22, func() { p.oval(0, 0, r, 44, cl) })
		c := uint32(white)
		if i == 3 {
			c = black
		}
		p.fit(bold, 27, c, x, y, middle, 91, p.rows[i].values[games]+" btl")
		xx := x
		if i == 1 {
			xx = 298
		}
		if i == 2 {
			xx = 538
		}
		p.note(i, xx, y+81, 226, bold, ink)
	}
	p.stamp(219, 49, 394, bold, ink)
	p.leadScore(449, 219, 180, heavy, ink)
	p.fit(bold, 21, ink, 470, 715, middle, 746, p.summary())
	p.fit(medium, 21, ink, 470, 780, middle, 836, p.league())
	p.grain(19)
}
