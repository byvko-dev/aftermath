package animated

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// Small, allocation-free raster primitives on premultiplied *image.RGBA.
// Everything takes a clip rectangle so a frame only touches its damage.

type rgb struct{ r, g, b float64 }

func (c rgb) nrgba(a float64) color.RGBA {
	a = math.Max(0, math.Min(1, a))
	return color.RGBA{uint8(c.r * a), uint8(c.g * a), uint8(c.b * a), uint8(255 * a)}
}

func fromColor(c color.Color) rgb {
	r, g, b, _ := color.NRGBAModel.Convert(c).RGBA()
	return rgb{float64(r >> 8), float64(g >> 8), float64(b >> 8)}
}

// roundedCoverage returns the anti-aliased coverage (0..1) of point (x+.5,y+.5)
// inside a rounded rectangle.
func roundedCoverage(r image.Rectangle, radius float64, x, y int) float64 {
	px, py := float64(x)+0.5, float64(y)+0.5
	x0, y0, x1, y1 := float64(r.Min.X), float64(r.Min.Y), float64(r.Max.X), float64(r.Max.Y)
	// away from the corners only the straight edges matter
	if px >= x0+radius && px <= x1-radius {
		return clamp01(min(py-y0, y1-py) + 0.5)
	}
	if py >= y0+radius && py <= y1-radius {
		return clamp01(min(px-x0, x1-px) + 0.5)
	}
	cx := math.Max(x0+radius, math.Min(px, x1-radius))
	cy := math.Max(y0+radius, math.Min(py, y1-radius))
	d := math.Hypot(px-cx, py-cy) - radius
	if px < x0 || px > x1 || py < y0 || py > y1 {
		d = math.Max(d, 0.5)
	}
	return math.Max(0, math.Min(1, 0.5-d))
}

// fillRounded blends a vertical gradient into dst through a rounded-rect mask.
func fillRounded(dst *image.RGBA, clip, r image.Rectangle, radius float64, top, bottom rgb, aTop, aBottom float64) {
	area := r.Intersect(clip)
	for y := area.Min.Y; y < area.Max.Y; y++ {
		t := float64(y-r.Min.Y) / float64(max(1, r.Dy()-1))
		c := rgb{top.r + (bottom.r-top.r)*t, top.g + (bottom.g-top.g)*t, top.b + (bottom.b-top.b)*t}
		a := aTop + (aBottom-aTop)*t
		for x := area.Min.X; x < area.Max.X; x++ {
			cov := roundedCoverage(r, radius, x, y)
			if cov <= 0 {
				continue
			}
			blendOver(dst, x, y, c, a*cov)
		}
	}
}

// strokeRounded draws a rim of the given width inside the rounded rect.
func strokeRounded(dst *image.RGBA, r image.Rectangle, radius, width float64, top, bottom float64) {
	inner := image.Rect(r.Min.X+int(width), r.Min.Y+int(width), r.Max.X-int(width), r.Max.Y-int(width))
	edge := int(math.Ceil(radius + width + 1))
	for y := r.Min.Y; y < r.Max.Y; y++ {
		t := float64(y-r.Min.Y) / float64(max(1, r.Dy()-1))
		a := top + (bottom-top)*t
		nearRow := y < r.Min.Y+edge || y >= r.Max.Y-edge
		for x := r.Min.X; x < r.Max.X; x++ {
			if !nearRow && x == r.Min.X+edge && r.Max.X-edge > x {
				x = r.Max.X - edge // skip the interior of the row
			}
			cov := roundedCoverage(r, radius, x, y) - roundedCoverage(inner, math.Max(0, radius-width), x, y)
			if cov > 0 {
				blendOver(dst, x, y, rgb{255, 255, 255}, a*cov)
			}
		}
	}
}

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func blendOver(dst *image.RGBA, x, y int, c rgb, a float64) {
	i := dst.PixOffset(x, y)
	p := dst.Pix[i : i+4 : i+4]
	ia := 1 - a
	p[0] = uint8(c.r*a + float64(p[0])*ia)
	p[1] = uint8(c.g*a + float64(p[1])*ia)
	p[2] = uint8(c.b*a + float64(p[2])*ia)
	p[3] = uint8(255*a + float64(p[3])*ia)
}

func addLight(dst *image.RGBA, x, y int, c rgb, a float64) {
	i := dst.PixOffset(x, y)
	p := dst.Pix[i : i+4 : i+4]
	p[0] = uint8(math.Min(255, float64(p[0])+c.r*a))
	p[1] = uint8(math.Min(255, float64(p[1])+c.g*a))
	p[2] = uint8(math.Min(255, float64(p[2])+c.b*a))
}

// glow adds a soft radial light; cheap enough to draw per frame.
func glow(dst *image.RGBA, clip image.Rectangle, cx, cy, radius float64, c rgb, a float64) {
	r := image.Rect(int(cx-radius), int(cy-radius), int(cx+radius)+1, int(cy+radius)+1).Intersect(clip)
	inv := 1 / (radius * radius)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		dy := float64(y) + 0.5 - cy
		for x := r.Min.X; x < r.Max.X; x++ {
			dx := float64(x) + 0.5 - cx
			d := (dx*dx + dy*dy) * inv
			if d >= 1 {
				continue
			}
			f := 1 - d
			addLight(dst, x, y, c, a*f*f*f)
		}
	}
}

// triangle fills a small arrowhead centered at cx, cy pointing up or down.
func triangle(dst *image.RGBA, cx, cy, h float64, up bool, c rgb) {
	r := image.Rect(int(cx-h)-1, int(cy-h)-1, int(cx+h)+2, int(cy+h)+2).Intersect(dst.Rect)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			hits := 0
			for sy := 0; sy < 4; sy++ {
				for sx := 0; sx < 4; sx++ {
					px := float64(x) + (float64(sx)+0.5)/4 - cx
					py := float64(y) + (float64(sy)+0.5)/4 - cy
					if !up {
						py = -py
					}
					// apex at -h*0.8, base at +h*0.8, half-width h at the base
					v := (py + h*0.8) / (1.6 * h)
					if v >= 0 && v <= 1 && math.Abs(px) <= v*h {
						hits++
					}
				}
			}
			if hits > 0 {
				blendOver(dst, x, y, c, float64(hits)/16)
			}
		}
	}
}

type align int

const (
	alignLeft align = iota
	alignCenter
	alignRight
)

func textWidth(face font.Face, s string) int {
	return font.MeasureString(face, s).Ceil()
}

// drawText draws s with its baseline at y. Returns the drawn bounds.
func drawText(dst *image.RGBA, clip image.Rectangle, face font.Face, s string, x, y int, al align, c color.RGBA) {
	w := textWidth(face, s)
	switch al {
	case alignCenter:
		x -= w / 2
	case alignRight:
		x -= w
	}
	sub := dst.SubImage(clip).(*image.RGBA)
	d := font.Drawer{Dst: sub, Src: image.NewUniform(c), Face: face, Dot: fixed.P(x, y)}
	d.DrawString(s)
}

func copyRect(dst, src *image.RGBA, r image.Rectangle) {
	draw.Draw(dst, r, src, r.Min, draw.Src)
}
