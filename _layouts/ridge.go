package main

import (
	"image"
	"image/color"
	"math"
	"slices"
)

func compose(m canvas, height int, lead line, rows []line, style string) image.Image {
	w := m.Rect.Dx()
	img := image.NewRGBA(image.Rect(0, 0, w, height*scale))
	if style == "Light" {
		for y := range 176 * scale {
			for x := range w {
				u := float64(x) / float64(w)
				v := float64(y) / scale
				glow := func(cx, cy, rx, ry float64) float64 {
					return math.Exp(-math.Pow((u-cx)/rx, 2) - math.Pow((v-cy)/ry, 2))
				}
				blue := glow(.12, 93, .17, 40) + .36*glow(.35, 116, .32, 19) + .4*glow(.94, 82, .26, 33)
				hot := glow(.924, 102, .084, 15) + .7*glow(.924, 102, .21, 2) + .48*glow(.93, 100, .17, 30)
				img.SetRGBA(x, y, color.RGBA{uint8(min(235., 30*blue+155*hot)), uint8(79*blue + 68*hot), uint8(143*blue + 24*hot), 255})
			}
		}
	} else if style == "Ridge" {
		drawWaves(img, lead, rows)
	}
	for y := range height * scale {
		for x := range w {
			ink := int(255 - m.Pix[y*m.Stride+x])
			bg := img.RGBAAt(x, y)
			blend := func(base int, light uint8) uint8 { return uint8(min(255, base+ink+int(light)*(255-ink)/255)) }
			img.SetRGBA(x, y, color.RGBA{blend(10, bg.R), blend(14, bg.G), blend(20, bg.B), 255})
		}
	}
	return img
}

func drawWaves(img *image.RGBA, lead line, rows []line) {
	w := img.Rect.Dx()
	if len(rows) == 0 {
		rows = []line{lead}
	}
	for j := 0; j < 14; j++ {
		row := rows[j*len(rows)/14]
		amplitude := float64(1+slices.Index(bands, row.band))*2.4 + 13
		depth := float64(j)
		for x := range w {
			u := float64(x) / float64(w)
			t := u*100 + depth*.35
			crest := .64 + .14*math.Sin(t*.8) + .08*math.Cos(t*2.1) + .09*math.Cos(t*.39-depth*.21) + .05*math.Sin(t*4.2)
			peak := func(a, b float64) float64 { return math.Exp(-math.Pow((u-a)/b, 2)) }
			shape := peak(.12+.004*depth, .086) + .65*peak(.008, .06) + peak(.855-.003*depth, .083) + .72*peak(.98, .058)
			base := int((87 + depth*3.1) * scale)
			top := max(54*scale, base-int(amplitude*crest*shape*scale))
			fade := min(1., max(0., (math.Abs(.5-u)-.18)*10))
			if fade == 0 {
				continue
			}
			intensity := fade * (.35 + .65*math.Sin(math.Pi*(depth+1)/16))
			for y := top; y <= base; y++ {
				c := color.RGBA{0, 0, 0, 255}
				if y-top < scale {
					c = color.RGBA{10 + uint8(83*intensity), 14 + uint8(201*intensity), 20 + uint8(220*intensity), 255}
				}
				img.SetRGBA(x, y, c)
			}
		}
	}
}
