package main

import (
	"fmt"
	"math"
)

func vinyl(p *poster) {
	const lime = 0xd1f730
	p.start(841, 686, 0xefefe4)
	p.id(heavy, black, 26, 31, 789)
	p.dot(176, 284, 222, black)
	for i := range 65 {
		p.ring(176, 284, 105+float64(i)*1.74, .55, 0x494949)
	}
	for _, angle := range []float64{-.87, 2.27} {
		for i := -36; i < 36; i++ {
			a := angle + float64(i)*.006
			p.SetRGBA(1, 1, 1, .18-.005*math.Abs(float64(i)))
			p.MoveTo(176, 284)
			p.LineTo(176+218*math.Cos(a), 284+218*math.Sin(a))
			p.LineTo(176+218*math.Cos(a+.006), 284+218*math.Sin(a+.006))
			p.Fill()
		}
	}
	p.dot(176, 284, 104, lime)
	p.dot(176, 284, 7, black)
	p.txt(bold, 69, black, 176, 242, middle, p.score)
	p.fit(bold, 18, black, 176, 321, middle, 174, p.band)
	p.metrics(p.a, regularKeys, 10, 539, 392, 25, bold, black, black)
	for i, l := range p.rows {
		y := 88 + float64(i)*106
		p.txt(mono, 14, black, 422, y, left, fmt.Sprintf("A%d", i+1))
		p.tile(l, 466, y, 338, bold, black, 0x51483c)
		p.path(1, black, 424, y+84, 808, y+84)
	}
	p.rule(rgb(black), 0, 601, 841, 85)
	p.rating(34, 627, 771, bold, lime, white)
}
func ridges(p *poster) {
	p.start(858, 764, 0x020304)
	p.id(sans, white, 35, 37, 788)
	p.txt("Helvetica Neue Light", 110, white, 31, 124, left, p.score)
	p.txt(medium, 18, white, 40, 202, left, p.band)
	p.metrics(p.a, regularKeys, 332, 114, 489, 28, sans, white, 0xaaaaaa)
	for i := range 41 {
		y := 245 + float64(i)*5.2
		p.MoveTo(0, y)
		for x := 0.; x < 860; x += 1.8 {
			j := min(4, int(x/172))
			u := x - 86 - 172*float64(j)
			a := float64(i) * .25
			h := 22 + 105*amount(p.rows[j], wn)/p.peak(wn)
			h *= math.Exp(-math.Pow((a-5)/3, 2)) * math.Exp(-math.Pow((u+13*math.Sin(a))/39, 2))
			h *= .81 + .13*math.Cos(u*.14+a) + .1*math.Sin(u*.28-a) + p.rnd(.07)
			p.LineTo(x, y-h)
		}
		p.LineTo(862, 466)
		p.LineTo(-2, 466)
		p.SetColor(rgb(0x020304))
		p.FillPreserve()
		p.SetColor(rgb(mix(0x545b6a, white, float64(i)/35)))
		p.SetLineWidth(3.6)
		p.Stroke()
	}
	for i, l := range p.rows {
		p.chip(l, 85+float64(i)*172, 481, 152, cond, white, 0xb1bdc8)
	}
	p.path(1, white, 27, 677, 831, 677)
	p.rating(32, 708, 797, sans, white, 0xb1bdc8)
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
func mixer(p *poster) {
	p.start(897, 707, 0x232625)
	p.box(21, 20, 855, 170, 12, 0x101311)
	p.id(mono, 0xbbea7f, 44, 51, 811)
	p.txt(mono, 73, 0xd9ff91, 40, 117, left, p.score)
	p.fit(mono, 18, 0xbbea7f, 277, 117, left, 192, p.band)
	p.metrics(p.a, regularKeys, 486, 109, 368, 25, mono, 0xd9ff91, 0xbbea7f)
	for i, l := range p.rows {
		x := 100 + float64(i)*174
		p.box(x-79, 209, 158, 385, 6, 0x373a38)
		p.box(x-4, 235, 8, 157, 4, black)
		for j := range 17 {
			y := 240 + float64(j)*9
			cl := uint32(0x222422)
			if amount(l, wn)/p.peak(wn) >= 1-float64(j)/17 {
				cl = 0x76ec93
				if j < 5 {
					cl = 0xffbd50
				}
				if j < 2 {
					cl = 0xff634c
				}
			}
			p.box(x+37, y, 15, 6, 1, cl)
			p.path(1, 0xa7a7a0, x-39, y, x-18, y)
		}
		y := 382 - 142*amount(l, wn)/p.peak(wn)
		p.box(x-25, y-14, 50, 36, 5, black)
		p.box(x-25, y-17, 50, 30, 4, 0xe0decf)
		p.path(4, black, x-24, y, x+24, y)
		p.chip(l, x, 419, 143, cond, white, 0xeec487)
	}
	p.rating(43, 634, 811, mono, white, 0xffc46a)
}
func blocks(p *poster) {
	const ink = 0x251722
	p.start(816, 685, ink)
	p.id(bold, white, 26, 31, 762)
	p.box(12, 65, 302, 303, 8, 0xef6848)
	p.txt(heavy, 90, ink, 164, 160, middle, p.score)
	p.txt(bold, 21, ink, 164, 224, middle, p.band)
	p.metrics(p.a, regularKeys, 18, 295, 293, 19, bold, ink, ink)
	for i, l := range p.rows {
		var x, y, w, h float64
		if i < 2 {
			x = 322 + 244*float64(i)
			y = 65
			w = 236
			h = 145
		} else if i == 2 {
			x = 322
			y = 219
			w = 480
			h = 149
		} else if i == 3 {
			x = 12
			y = 376
			w = 310
			h = 199
		} else {
			x = 331
			y = 376
			w = 471
			h = 199
		}
		cl := []uint32{0xedbded, 0x9f8dfa, 0xe5dfc0, 0xffcd41, 0xabe5ad}[i]
		p.box(x, y, w, h, 8, cl)
		if i < 2 {
			p.tile(l, x+13, y+39, w-26, bold, ink, 0x59385a)
		} else {
			p.title(l, x+20, y+30, w-38, bold, ink, ink)
			p.stat(font{bold, 53, 0}.fit(l.values[wn], w-202), rgb(ink), x+19, y+h-60, left, l, wn, false)
			p.txt(bold, 15, ink, x+21, y+h-23, left, "WN8")
			p.SetColor(l.mark)
			p.DrawCircle(x+77, y+h-23, 5)
			p.Fill()
			for j, k := range tankKeys[:3] {
				yy := y + h - 85 + float64(j)*30
				p.txt(medium, 16, ink, x+w-161, yy, left, labels[k])
				p.stat(font{bold, 19, 0}, rgb(ink), x+w-22, yy, right, l, k, false)
			}
		}
	}
	p.rating(35, 617, 742, bold, white, 0xedbded)
}
func spokes(p *poster) {
	const bg = 0x112922
	p.start(820, 786, bg)
	p.id(medium, white, 36, 39, 748)
	x, y := 410., 359.
	a := -math.Pi / 2
	for i, l := range p.rows {
		b := a + tau*amount(l, games)/amount(p.a, games)
		col := []uint32{0xe1e471, 0xa3bdf9, 0xf29866, 0xefb1d4, 0x58c9a6}[i]
		p.SetColor(rgb(col))
		p.SetLineWidth(25 * scale)
		p.SetLineCapButt()
		p.DrawArc(x, y, 125, a+.02, b-.02)
		p.Stroke()
		a = b
		xx := []float64{311, 559, 481, 48, 38}[i]
		yy := []float64{100, 226, 544, 540, 236}[i]
		p.dot(xx-12, yy, 6, col)
		p.tile(l, xx, yy, 232, medium, white, col)
	}
	p.txt(bold, 75, white, x, y-17, middle, p.score)
	p.txt(medium, 18, cream, x, y+38, middle, p.band)
	p.metrics(p.a, regularKeys, 183, 653, 454, 24, bold, white, 0x9addc4)
	p.path(1, 0x466e60, 32, 705, 788, 705)
	p.rating(42, 733, 736, bold, white, 0x9addc4)
}
func braid(p *poster) {
	p.start(795, 729, 0xf1f3ff)
	const ink = 0x202058
	p.id(medium, ink, 35, 39, 725)
	for y := 0.; y < 628; y += 4 {
		a := y / 37
		v := 53 * math.Cos(a)
		cl := mix(0xee5a96, 0x3938d8, .5+.5*math.Sin(a))
		p.path(1.5, cl, 337+v, y+76, 337-v, y+76)
		p.dot(337+v, y+76, 5+2*math.Sin(a), 0x3b40d8)
		p.dot(337-v, y+76, 5-2*math.Sin(a), 0xec458c)
	}
	p.side(p.a, 145, 151, 242, "Avenir Next Demi-Bold", ink, 0x3740bb)
	p.side(p.b, 145, 459, 242, "Avenir Next Demi-Bold", ink, 0xd82c66)
	for i, l := range p.rows {
		y := 127 + float64(i)*119
		p.tile(l, 430, y, 319, medium, ink, 0x454b9e)
		p.path(2, 0xb3badc, 430, y+88, 752, y+88)
	}
}
func contours(p *poster) {
	const sea = 0x103c39
	const ink = 0xfcebb6
	p.start(866, 796, sea)
	p.id(medium, ink, 35, 32, 796)
	for i, pos := range [][2]float64{{217, 175}, {645, 170}, {211, 388}, {657, 409}, {247, 603}, {633, 605}} {
		x, y := pos[0], pos[1]
		phase := float64(i) * 2
		for j := range 13 {
			f := 1 - float64(j)*.026
			for k := 0; k <= 240; k++ {
				a := float64(k) * tau / 240
				r := f * (1 + .065*math.Sin(a*7+phase) + .05*math.Cos(a*3+phase) + .03*math.Sin(a*11+f*4))
				p.LineTo(x+205*r*math.Cos(a), y+101*r*math.Sin(a))
			}
			p.SetColor(rgb(mix(0x246560, 0x08312e, 1-f)))
			p.FillPreserve()
			p.SetColor(rgb(mix(0x488675, 0x265850, 1-f)))
			p.SetLineWidth(2.1)
			p.Stroke()
		}
		if i == 0 {
			p.txt(book, 84, ink, x, y-14, middle, p.score)
			p.txt(medium, 18, ink, x, y+37, middle, p.band)
		} else {
			p.tile(p.rows[i-1], x-133, y-29, 266, medium, white, ink)
		}
	}
	p.rule(rgb(ink), 0, 702, 866, 94)
	p.metrics(p.a, regularKeys, 10, 732, 337, 21, bold, sea, sea)
	p.path(1, sea, 367, 716, 367, 779)
	p.rating(388, 732, 462, bold, sea, sea)
	p.grain(12)
}
