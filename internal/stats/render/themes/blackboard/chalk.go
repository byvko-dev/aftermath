package blackboard

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"github.com/nao1215/imaging"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// Hagoromo pastel school chalk palette.
var (
	chalkWhite    = color.NRGBA{246, 242, 232, 255}
	chalkSoft     = color.NRGBA{220, 232, 224, 255}
	chalkMuted    = color.NRGBA{202, 218, 208, 255}
	chalkYellow   = color.NRGBA{248, 224, 138, 255}
	chalkBlue     = color.NRGBA{162, 214, 244, 255}
	chalkRule     = color.NRGBA{230, 236, 226, 168}
	chalkRuleSoft = color.NRGBA{212, 224, 216, 98}
)

type textAlign int

const (
	alignLeft textAlign = iota
	alignCenter
	alignRight
)

type textBox struct {
	X, Y, W, H int
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func clampU8(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func hash2(x, y int, seed uint64) float64 {
	h := uint64(int64(x)*374761393+int64(y)*668265263) ^ (seed * 1442695040888963407)
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h&0xffffff) / float64(0x1000000)
}

func smoothNoise(x, y float64, seed uint64) float64 {
	xi := int(math.Floor(x))
	yi := int(math.Floor(y))
	xf := x - float64(xi)
	yf := y - float64(yi)
	u := xf * xf * (3 - 2*xf)
	v := yf * yf * (3 - 2*yf)
	n00 := hash2(xi, yi, seed)
	n10 := hash2(xi+1, yi, seed)
	n01 := hash2(xi, yi+1, seed)
	n11 := hash2(xi+1, yi+1, seed)
	return lerp(lerp(n00, n10, u), lerp(n01, n11, u), v)
}

// chalkTextureMap returns a tactile limestone slate-tooth opacity multiplier in [0, 1]
// applied over flat solid colors (bold fonts and solid icons) for real powdery chalk texture.
func chalkTextureMap(x, y int, seed uint64) float64 {
	fx, fy := float64(x), float64(y)
	micro := hash2(x, y, seed+53)
	med := smoothNoise(fx*0.28, fy*0.28, seed+61)
	u := fx*0.82 + fy*0.57
	v := -fx*0.57 + fy*0.82
	drag := smoothNoise(u*0.14, v*0.48, seed+79)

	tex := 0.44*micro + 0.34*med + 0.22*drag
	if micro < 0.14 && med < 0.45 {
		tex *= 0.62
	}
	return clamp01(tex)
}

func pastelChalkTint(c color.Color) color.NRGBA {
	if c == nil {
		return chalkWhite
	}
	r, g, b, _ := c.RGBA()
	fr := float64(r)/257.0*0.72 + 246.0*0.28
	fg := float64(g)/257.0*0.72 + 242.0*0.28
	fb := float64(b)/257.0*0.72 + 230.0*0.28
	return color.NRGBA{clampU8(fr), clampU8(fg), clampU8(fb), 255}
}

func measureText(face font.Face, s string) (w, asc, desc float64) {
	adv := font.MeasureString(face, s)
	m := face.Metrics()
	return float64(adv) / 64.0, float64(m.Ascent) / 64.0, float64(m.Descent) / 64.0
}

func blendPixelOver(dst *image.NRGBA, x, y int, c color.NRGBA, a float64) {
	if !image.Pt(x, y).In(dst.Bounds()) || a <= 0 {
		return
	}
	alpha := clamp01(a) * (float64(c.A) / 255.0)
	cur := dst.NRGBAAt(x, y)
	da := float64(cur.A) / 255.0
	outA := alpha + da*(1-alpha)
	if outA <= 0 {
		return
	}
	inv := 1.0 - alpha
	r := (float64(c.R)*alpha + float64(cur.R)*da*inv) / outA
	g := (float64(c.G)*alpha + float64(cur.G)*da*inv) / outA
	b := (float64(c.B)*alpha + float64(cur.B)*da*inv) / outA
	dst.SetNRGBA(x, y, color.NRGBA{clampU8(r), clampU8(g), clampU8(b), clampU8(outA * 255)})
}

func drawChalkText(dst *image.NRGBA, face font.Face, fontSize float64, s string, x, baselineY float64, col color.NRGBA, align textAlign, grainStrength float64, seed uint64) textBox {
	if s == "" {
		return textBox{}
	}
	tw, asc, desc := measureText(face, s)
	startX := x
	if align == alignCenter {
		startX = x - tw/2.0
	} else if align == alignRight {
		startX = x - tw
	}

	pad := 4
	bw := int(math.Ceil(tw)) + pad*2 + 4
	bh := int(math.Ceil(asc+desc)) + pad*2 + 4
	if bw <= 0 || bh <= 0 {
		return textBox{}
	}

	mask := image.NewAlpha(image.Rect(0, 0, bw, bh))
	d := &font.Drawer{
		Dst:  mask,
		Src:  image.Opaque,
		Face: face,
		Dot:  fixed.P(pad, pad+int(math.Ceil(asc))),
	}
	d.DrawString(s)

	ox := int(math.Round(startX)) - pad
	oy := int(math.Round(baselineY-asc)) - pad

	effGrain := 0.0
	if fontSize >= 20 && grainStrength > 0 {
		effGrain = grainStrength * (0.55 + 0.45*clamp01((fontSize-20.0)/18.0))
	} else if fontSize >= 22 {
		effGrain = 0.22
	}
	doHalo := fontSize >= 24 && col.A > 180 && (int(col.R)+int(col.G)+int(col.B)) > 360
	wDst, hDst := dst.Bounds().Dx(), dst.Bounds().Dy()

	for my := 0; my < bh; my++ {
		dy := oy + my
		if dy < 0 || dy >= hDst {
			continue
		}
		for mx := 0; mx < bw; mx++ {
			dx := ox + mx
			if dx < 0 || dx >= wDst {
				continue
			}
			a := float64(mask.AlphaAt(mx, my).A) / 255.0
			if a == 0 {
				if doHalo {
					var nb uint8
					if mx > 0 && mask.AlphaAt(mx-1, my).A > nb {
						nb = mask.AlphaAt(mx-1, my).A
					}
					if mx+1 < bw && mask.AlphaAt(mx+1, my).A > nb {
						nb = mask.AlphaAt(mx+1, my).A
					}
					if my > 0 && mask.AlphaAt(mx, my-1).A > nb {
						nb = mask.AlphaAt(mx, my-1).A
					}
					if my+1 < bh && mask.AlphaAt(mx, my+1).A > nb {
						nb = mask.AlphaAt(mx, my+1).A
					}
					if nb > 105 {
						hn := hash2(dx, dy, seed+71)
						if hn > 0.42 {
							blendPixelOver(dst, dx, dy, col, 0.09*hn)
						}
					}
				}
				continue
			}
			if effGrain > 0 {
				tex := chalkTextureMap(dx, dy, seed)
				mod := (1.0 - effGrain) + effGrain*(0.42+0.74*tex)
				if a < 0.85 {
					mod *= (0.78 + 0.34*tex)
				}
				a = clamp01(a * mod)
			}
			blendPixelOver(dst, dx, dy, col, a)
		}
	}

	return textBox{
		X: int(math.Round(startX)),
		Y: int(math.Round(baselineY - asc)),
		W: int(math.Ceil(tw)),
		H: int(math.Ceil(asc + desc)),
	}
}

func drawChalkLine(dst *image.NRGBA, x0, y0, x1, y1 float64, col color.NRGBA, width float64, seed uint64) {
	length := math.Hypot(x1-x0, y1-y0)
	if length < 0.5 {
		return
	}
	steps := int(math.Ceil(length * 1.4))
	nx, ny := -(y1-y0)/length, (x1-x0)/length
	halfW := width / 2.0
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		wobble := (smoothNoise(t*length*0.04, float64(seed%97)*0.3, seed+3) - 0.5) * 0.9
		px := lerp(x0, x1, t) + nx*wobble
		py := lerp(y0, y1, t) + ny*wobble
		pressure := 0.78 + 0.28*smoothNoise(t*length*0.09, 1.3, seed+11)
		if t < 0.03 {
			pressure *= t / 0.03
		} else if t > 0.97 {
			pressure *= (1 - t) / 0.03
		}
		rad := int(math.Ceil(halfW + 1.0))
		ix, iy := int(math.Round(px)), int(math.Round(py))
		for dy := -rad; dy <= rad; dy++ {
			for dx := -rad; dx <= rad; dx++ {
				dist := math.Hypot(float64(ix+dx)-px, float64(iy+dy)-py)
				if dist > halfW+0.9 {
					continue
				}
				cov := clamp01((halfW + 0.9 - dist) / 1.15)
				tooth := 0.58 + 0.55*hash2(ix+dx, iy+dy, seed+19)
				blendPixelOver(dst, ix+dx, iy+dy, col, cov*pressure*tooth*0.72)
			}
		}
	}
}

func drawChalkDoubleLine(dst *image.NRGBA, x0, y, x1 float64, col color.NRGBA, seed uint64) {
	drawChalkLine(dst, x0, y, x1, y, col, 2.2, seed)
	soft := color.NRGBA{col.R, col.G, col.B, clampU8(float64(col.A) * 0.55)}
	drawChalkLine(dst, x0+4, y+4.2, x1-4, y+4.2, soft, 1.2, seed+5)
}

func drawChalkDashedLine(dst *image.NRGBA, x0, y, x1 float64, col color.NRGBA, dashLen, gapLen, width float64, seed uint64) {
	x := x0
	idx := uint64(0)
	for x < x1 {
		end := math.Min(x+dashLen, x1)
		drawChalkLine(dst, x, y, end, y, col, width, seed+idx*7)
		x = end + gapLen
		idx++
	}
}

func drawChalkRect(dst *image.NRGBA, x, y, w, h float64, col color.NRGBA, width float64, seed uint64) {
	drawChalkLine(dst, x, y, x+w, y, col, width, seed+1)
	drawChalkLine(dst, x+w, y, x+w, y+h, col, width, seed+2)
	drawChalkLine(dst, x+w, y+h, x, y+h, col, width, seed+3)
	drawChalkLine(dst, x, y+h, x, y, col, width, seed+4)
}

func drawChalkOval(dst *image.NRGBA, cx, cy, rx, ry float64, col color.NRGBA, width float64, seed uint64) {
	const segs = 28
	var px, py float64
	for i := 0; i <= segs; i++ {
		ang := float64(i) / float64(segs) * 2 * math.Pi
		jit := 1.0 + (smoothNoise(math.Cos(ang)*2.0, math.Sin(ang)*2.0, seed)-0.5)*0.08
		nx := cx + math.Cos(ang)*rx*jit
		ny := cy + math.Sin(ang)*ry*jit
		if i > 0 {
			drawChalkLine(dst, px, py, nx, ny, col, width, seed+uint64(i))
		}
		px, py = nx, ny
	}
}

func drawChalkStar(dst *image.NRGBA, cx, cy, r float64, col color.NRGBA, seed uint64) {
	var pts [10][2]float64
	for i := 0; i < 10; i++ {
		ang := -math.Pi/2 + float64(i)*math.Pi/5.0
		rad := r
		if i%2 == 1 {
			rad = r * 0.44
		}
		pts[i] = [2]float64{cx + math.Cos(ang)*rad, cy + math.Sin(ang)*rad}
	}
	for i := 0; i < 10; i++ {
		p0, p1 := pts[i], pts[(i+1)%10]
		drawChalkLine(dst, p0[0], p0[1], p1[0], p1[1], col, 1.5, seed+uint64(i))
	}
}

// drawChalkChevron renders a readable 11x7px pastel chalk chevron (^ up or v down).
func drawChalkChevron(dst *image.NRGBA, x, cy float64, dir int) {
	if dir == 0 {
		return
	}
	col := color.NRGBA{144, 238, 174, 248}
	if dir < 0 {
		col = color.NRGBA{248, 148, 142, 248}
	}
	const hw, hh, stroke = 5.2, 3.2, 2.25
	seed := uint64(int(x)*13 + int(cy)*29 + dir*7)
	if dir > 0 {
		drawChalkLine(dst, x-hw, cy+hh, x, cy-hh, col, stroke, seed)
		drawChalkLine(dst, x, cy-hh, x+hw, cy+hh, col, stroke, seed+1)
	} else {
		drawChalkLine(dst, x-hw, cy-hh, x, cy+hh, col, stroke, seed)
		drawChalkLine(dst, x, cy+hh, x+hw, cy-hh, col, stroke, seed+1)
	}
}

func drawCenteredImg(dst *image.NRGBA, src image.Image, cx, cy float64) {
	if src == nil {
		return
	}
	b := src.Bounds()
	x0 := int(math.Round(cx)) - b.Dx()/2
	y0 := int(math.Round(cy)) - b.Dy()/2
	draw.Draw(dst, image.Rect(x0, y0, x0+b.Dx(), y0+b.Dy()), src, b.Min, draw.Over)
}

// drawTintedChalkMask renders a white-alpha glyph mask (such as 日直) in flat chalk color + chalk texture map.
func drawTintedChalkMask(dst *image.NRGBA, mask image.Image, cx, cy float64, col color.NRGBA, targetH int, seed uint64) {
	if mask == nil || targetH <= 0 {
		return
	}
	fit := imaging.Resize(mask, 0, targetH, imaging.Lanczos)
	fb := fit.Bounds()
	x0 := int(math.Round(cx)) - fb.Dx()/2
	y0 := int(math.Round(cy)) - fb.Dy()/2
	for y := 0; y < fb.Dy(); y++ {
		for x := 0; x < fb.Dx(); x++ {
			_, _, _, a := fit.At(fb.Min.X+x, fb.Min.Y+y).RGBA()
			if a < 1024 {
				continue
			}
			fa := float64(a) / 65535.0
			tex := chalkTextureMap(x0+x, y0+y, seed)
			eff := clamp01(fa * (0.70 + 0.42*tex))
			blendPixelOver(dst, x0+x, y0+y, col, eff)
		}
	}
}

// renderSolidChalkIcon fills a solid icon silhouette with flat Hagoromo pastel chalk color
// modulated by chalkTextureMap (preserving gentle internal facet contrast on rating badges).
func renderSolidChalkIcon(src image.Image, tint color.NRGBA, targetSize int, tiny bool, seed uint64) *image.NRGBA {
	if src == nil || targetSize <= 0 {
		return image.NewNRGBA(image.Rect(0, 0, 1, 1))
	}
	pad := 3
	if tiny {
		pad = 2
	}
	fit := imaging.Fit(src, targetSize, targetSize, imaging.Lanczos)
	fb := fit.Bounds()
	fw, fh := fb.Dx(), fb.Dy()
	outW, outH := fw+pad*2, fh+pad*2
	out := image.NewNRGBA(image.Rect(0, 0, outW, outH))

	alphaGrid := make([]float64, fw*fh)
	lumGrid := make([]float64, fw*fh)
	var lumSum, lumCnt float64
	for y := 0; y < fh; y++ {
		for x := 0; x < fw; x++ {
			r, g, b, a := fit.At(fb.Min.X+x, fb.Min.Y+y).RGBA()
			fa := float64(a) / 65535.0
			alphaGrid[y*fw+x] = fa
			if fa > 0.15 {
				fr := clamp01((float64(r) / 65535.0) / fa)
				fg := clamp01((float64(g) / 65535.0) / fa)
				fbVal := clamp01((float64(b) / 65535.0) / fa)
				l := 0.299*fr + 0.587*fg + 0.114*fbVal
				lumGrid[y*fw+x] = l
				lumSum += l
				lumCnt++
			}
		}
	}
	meanLum := 0.55
	if lumCnt > 0 {
		meanLum = lumSum / lumCnt
	}

	atA := func(x, y int) float64 {
		if x < 0 || x >= fw || y < 0 || y >= fh {
			return 0
		}
		return alphaGrid[y*fw+x]
	}

	brightTint := color.NRGBA{
		clampU8(float64(tint.R)*0.68 + 248.0*0.32),
		clampU8(float64(tint.G)*0.68 + 245.0*0.32),
		clampU8(float64(tint.B)*0.68 + 236.0*0.32),
		255,
	}

	if tiny {
		for y := 0; y < fh; y++ {
			for x := 0; x < fw; x++ {
				a := atA(x, y)
				if a < 0.08 {
					continue
				}
				tex := chalkTextureMap(x+pad, y+pad, seed+17)
				out.SetNRGBA(x+pad, y+pad, color.NRGBA{tint.R, tint.G, tint.B, clampU8(clamp01(a*(0.76+0.34*tex)) * 255)})
			}
		}
		return out
	}

	for oy := 0; oy < outH; oy++ {
		y := oy - pad
		for ox := 0; ox < outW; ox++ {
			x := ox - pad
			a := atA(x, y)
			if a < 0.05 {
				nb := math.Max(math.Max(atA(x-1, y), atA(x+1, y)), math.Max(atA(x, y-1), atA(x, y+1)))
				if nb > 0.40 {
					hn := hash2(ox, oy, seed+97)
					if hn > 0.48 {
						out.SetNRGBA(ox, oy, color.NRGBA{tint.R, tint.G, tint.B, clampU8(0.11 * hn * 255)})
					}
				}
				continue
			}

			tex := chalkTextureMap(ox, oy, seed+53)
			chalkAlpha := a * (0.64 + 0.46*tex)
			if a < 0.85 {
				chalkAlpha *= (0.75 + 0.38*tex)
			}

			rel := (lumGrid[y*fw+x] - meanLum) * 1.45
			col := tint
			if rel > 0.04 {
				t := clamp01(rel * 1.35)
				col = color.NRGBA{
					clampU8(lerp(float64(tint.R), float64(brightTint.R), t)),
					clampU8(lerp(float64(tint.G), float64(brightTint.G), t)),
					clampU8(lerp(float64(tint.B), float64(brightTint.B), t)),
					255,
				}
			} else if rel < -0.05 {
				shade := clamp01(1.0 + rel*0.65)
				chalkAlpha *= (0.72 + 0.28*shade)
			}

			out.SetNRGBA(ox, oy, color.NRGBA{col.R, col.G, col.B, clampU8(clamp01(chalkAlpha) * 255)})
		}
	}
	return out
}

func drawClockHand(dst *image.NRGBA, x0, y0, x1, y1, halfW float64, col color.NRGBA) {
	dx, dy := x1-x0, y1-y0
	segLen2 := dx*dx + dy*dy
	if segLen2 < 1e-6 {
		return
	}
	b := dst.Bounds()
	minX := max(b.Min.X, int(math.Floor(math.Min(x0, x1)-halfW-3)))
	maxX := min(b.Max.X-1, int(math.Ceil(math.Max(x0, x1)+halfW+3)))
	minY := max(b.Min.Y, int(math.Floor(math.Min(y0, y1)-halfW-3)))
	maxY := min(b.Max.Y-1, int(math.Ceil(math.Max(y0, y1)+halfW+3)))
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px, py := float64(x)+0.5-x0, float64(y)+0.5-y0
			t := clamp01((px*dx + py*dy) / segLen2)
			dist := math.Hypot(px-t*dx, py-t*dy)
			w := halfW * (1.0 - 0.18*t)
			cov := clamp01(0.5 + (w-dist)/1.15)
			if cov <= 0 {
				continue
			}
			a := (float64(col.A) / 255.0) * cov
			dc := dst.NRGBAAt(x, y)
			dst.SetNRGBA(x, y, color.NRGBA{
				clampU8(float64(dc.R)*(1-a) + float64(col.R)*a),
				clampU8(float64(dc.G)*(1-a) + float64(col.G)*a),
				clampU8(float64(dc.B)*(1-a) + float64(col.B)*a),
				255,
			})
		}
	}
}

func placeLiveClock(dst *image.NRGBA, clockImg image.Image, dstX, dstY int, hour, minute int, handCol color.NRGBA) {
	cb := clockImg.Bounds()
	w, h := dst.Bounds().Dx(), dst.Bounds().Dy()
	for y := 0; y < cb.Dy(); y++ {
		ty := dstY + y
		if ty < 0 || ty >= h {
			continue
		}
		for x := 0; x < cb.Dx(); x++ {
			tx := dstX + x
			if tx < 0 || tx >= w {
				continue
			}
			sc := color.NRGBAModel.Convert(clockImg.At(cb.Min.X+x, cb.Min.Y+y)).(color.NRGBA)
			if sc.A == 0 {
				continue
			}
			a := float64(sc.A) / 255.0
			dc := dst.NRGBAAt(tx, ty)
			dst.SetNRGBA(tx, ty, color.NRGBA{
				clampU8(float64(dc.R)*(1-a) + float64(sc.R)*a),
				clampU8(float64(dc.G)*(1-a) + float64(sc.G)*a),
				clampU8(float64(dc.B)*(1-a) + float64(sc.B)*a),
				255,
			})
		}
	}

	minAngle := (float64(minute) / 60.0) * 2.0 * math.Pi
	hrAngle := ((float64(hour%12) + float64(minute)/60.0) / 12.0) * 2.0 * math.Pi
	cx := float64(dstX) + clockDialCX
	cy := float64(dstY) + clockDialCY

	hrTipX := cx + math.Sin(hrAngle)*clockDialRX*0.54
	hrTipY := cy - math.Cos(hrAngle)*clockDialRY*0.54
	hrTailX := cx - math.Sin(hrAngle)*clockDialRX*0.14
	hrTailY := cy + math.Cos(hrAngle)*clockDialRY*0.14

	minTipX := cx + math.Sin(minAngle)*clockDialRX*0.79
	minTipY := cy - math.Cos(minAngle)*clockDialRY*0.79
	minTailX := cx - math.Sin(minAngle)*clockDialRX*0.17
	minTailY := cy + math.Cos(minAngle)*clockDialRY*0.17

	shadCol := color.NRGBA{handCol.R, handCol.G, handCol.B, 85}
	drawClockHand(dst, hrTailX+1.2, hrTailY+1.4, hrTipX+1.2, hrTipY+1.4, 2.2, shadCol)
	drawClockHand(dst, minTailX+1.2, minTailY+1.4, minTipX+1.2, minTipY+1.4, 1.6, shadCol)
	drawClockHand(dst, hrTailX, hrTailY, hrTipX, hrTipY, 2.1, handCol)
	drawClockHand(dst, minTailX, minTailY, minTipX, minTipY, 1.5, handCol)

	for py := int(cy) - 5; py <= int(cy)+5; py++ {
		for px := int(cx) - 5; px <= int(cx)+5; px++ {
			if px < 0 || px >= w || py < 0 || py >= h {
				continue
			}
			cov := clamp01(0.5 + (3.0-math.Hypot(float64(px)+0.5-cx, float64(py)+0.5-cy))/1.1)
			if cov <= 0 {
				continue
			}
			a := 0.96 * cov
			dc := dst.NRGBAAt(px, py)
			dst.SetNRGBA(px, py, color.NRGBA{
				clampU8(float64(dc.R)*(1-a) + float64(handCol.R)*a),
				clampU8(float64(dc.G)*(1-a) + float64(handCol.G)*a),
				clampU8(float64(dc.B)*(1-a) + float64(handCol.B)*a),
				255,
			})
		}
	}
}
