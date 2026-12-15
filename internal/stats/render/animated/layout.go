package animated

import (
	"fmt"
	"image"
	"math"
	"sync"
)

var (
	white = rgb{240, 244, 255}
	muted = rgb{150, 160, 188}
)

// scene is one request's card: static layers composed once, plus the moving
// elements drawn per frame.
type scene struct {
	w, h    int
	s       float64
	o       Options
	period  float64
	mask    []uint8     // glass coverage per pixel
	overlay *image.RGBA // static premultiplied layer above the glass
	base    *image.RGBA // backdrop + glass + overlay, when the backdrop is still
	elems   []element
	theme   theme
	align   int // damage rectangles snap to this grid when set
}

type builder struct {
	*scene
	w      *worker
	order  int
	panels []panelSpec
	ops    []func(dst *image.RGBA) // content drawn over the cached chrome
}

type panelSpec struct {
	r      image.Rectangle
	radius float64
}

// chrome is the glass mask plus panel sheen and rims. It depends only on the
// layout, so it is cached across requests.
type chrome struct {
	mask    []uint8
	overlay *image.RGBA
}

var chromeCache sync.Map

func (b *builder) later(op func(dst *image.RGBA)) { b.ops = append(b.ops, op) }

func (b *builder) finish() {
	key := fmt.Sprint(b.scene.w, b.scene.h, b.theme.rim, b.theme.sheen, b.panels)
	c, ok := chromeCache.Load(key)
	if !ok {
		ch := &chrome{mask: make([]uint8, b.scene.w*b.scene.h), overlay: image.NewRGBA(image.Rect(0, 0, b.scene.w, b.scene.h))}
		for _, p := range b.panels {
			b.drawPanel(ch, p.r, p.radius*b.s)
		}
		c, _ = chromeCache.LoadOrStore(key, ch)
	}
	ch := c.(*chrome)
	b.mask = ch.mask
	b.overlay = getRGBA(b.scene.w, b.scene.h)
	copy(b.overlay.Pix, ch.overlay.Pix)
	for _, op := range b.ops {
		op(b.overlay)
	}
}

func (b *builder) px(v float64) int { return int(math.Round(v * b.s)) }
func (b *builder) rect(x, y, w, h float64) image.Rectangle {
	return image.Rect(b.px(x), b.px(y), b.px(x+w), b.px(y+h))
}

func (b *builder) panel(r image.Rectangle, radius float64) {
	b.panels = append(b.panels, panelSpec{r, radius})
}

func (b *builder) drawPanel(ch *chrome, r image.Rectangle, rad float64) {
	w := b.scene.w
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if c := uint8(255 * roundedCoverage(r, rad, x, y)); c > ch.mask[y*w+x] {
				ch.mask[y*w+x] = c
			}
		}
	}
	// sheen at the top and a rim that catches light from above
	fillRounded(ch.overlay, r, r, rad, rgb{255, 255, 255}, rgb{255, 255, 255}, b.theme.sheen, 0)
	strokeRounded(ch.overlay, r, rad, math.Max(1, b.s), b.theme.rim, b.theme.rim/5)
}

func (b *builder) text(s string, x, y, size float64, al align, c rgb) {
	b.textW(wMedium, s, x, y, size, al, c)
}

func (b *builder) textW(wt weight, s string, x, y, size float64, al align, c rgb) {
	face := b.w.faceW(wt, size*b.s)
	b.later(func(dst *image.RGBA) { drawText(dst, dst.Rect, face, s, b.px(x), b.px(y), al, c.nrgba(1)) })
}

// number shows a stat value: counting up in the intro, static in the loop.
func (b *builder) number(n number, x, y, size float64, al align, c rgb, start, dur float64) *countUp {
	return b.numberW(wMedium, n, x, y, size, al, c, start, dur)
}

func (b *builder) numberW(wt weight, n number, x, y, size float64, al align, c rgb, start, dur float64) *countUp {
	if b.o.Mode != ModeIntro || !n.Numeric {
		b.textW(wt, n.Final, x, y, size, al, c)
		return nil
	}
	face := b.w.faceW(wt, size*b.s)
	tw := textWidth(face, n.Final)
	x0 := b.px(x)
	switch al {
	case alignCenter:
		x0 -= tw / 2
	case alignRight:
		x0 -= tw
	}
	pad := b.px(4)
	box := image.Rect(x0-pad, b.px(y-size*0.85), x0+tw+pad, b.px(y+size*0.25))
	e := &countUp{timed: timed{start, dur}, rate: b.o.stepRate(), n: n, wt: wt, size: size * b.s, x: b.px(x), y: b.px(y), al: al, color: c, box: box}
	b.elems = append(b.elems, e)
	return e
}

func (b *builder) bar(r image.Rectangle, frac float64, c rgb, start, dur float64) {
	frac = math.Max(0, math.Min(1, frac))
	e := &bar{timed{start, dur}, b.o.stepRate(), r, frac, c}
	b.later(func(dst *image.RGBA) {
		fillRounded(dst, r, r, float64(r.Dy())/2, rgb{255, 255, 255}, rgb{255, 255, 255}, 0.10, 0.10)
		if b.o.Mode != ModeIntro {
			e.draw(b.w, dst, dst.Rect, math.Inf(1))
		}
	})
	if b.o.Mode == ModeIntro {
		b.elems = append(b.elems, e)
	}
}

// next staggers start times top to bottom.
func (b *builder) next() float64 {
	b.order++
	return 0.12 + 0.025*float64(b.order)
}

func (r *Renderer) build(in Input, o Options) *scene {
	v := newView(in)
	n := math.Round(o.Seconds * float64(o.FPS))
	sc := &scene{s: o.Scale, o: o, period: n / float64(o.FPS), theme: auroraTheme}
	b := &builder{scene: sc, w: r.workers[0]}
	switch o.Design {
	case DesignTower:
		buildTower(b, v)
	case DesignStory:
		buildStory(b, v)
	case DesignPixel:
		buildPixel(b, v)
	case DesignHUD:
		buildHUD(b, v)
	case DesignPS2:
		buildPS2(b, v)
	default:
		buildGlass(b, v)
	}
	return sc
}

// theme is the backdrop and how strongly panels frost it.
type theme struct {
	base       rgb
	blobs      []blob
	glassKeep  int32    // share of the backdrop kept under a panel, of 256
	glassAdd   [3]int32 // tint added under a panel
	rim, sheen float64
}

type blob struct {
	x, y, r, ax, ay float64
	kx, ky          float64
	c               rgb
}

var auroraTheme = theme{
	base: rgb{8, 10, 22},
	blobs: []blob{
		{0.15, 0.20, 0.45, 0.10, 0.08, 1, 1, rgb{20, 170, 160}},
		{0.80, 0.25, 0.50, 0.08, 0.10, 1, 2, rgb{110, 50, 220}},
		{0.55, 0.85, 0.55, 0.12, 0.06, 2, 1, rgb{210, 40, 130}},
		{0.30, 0.75, 0.40, 0.09, 0.09, 1, 1, rgb{30, 80, 240}},
		{0.95, 0.90, 0.35, 0.06, 0.08, 1, 1, rgb{240, 120, 40}},
	},
	glassKeep: 150, glassAdd: [3]int32{18, 21, 32}, rim: 0.30, sheen: 0.08,
}

// field is the aurora backdrop at low resolution, upsampled while composing.
type field struct {
	gw, gh int
	cell   float64
	rgb    []int32 // 8.8 fixed point
}

func (sc *scene) field(t float64) *field {
	cell := 16.0
	f := &field{gw: int(float64(sc.w)/cell) + 2, gh: int(float64(sc.h)/cell) + 2, cell: cell}
	f.rgb = make([]int32, f.gw*f.gh*3)
	ph := 2 * math.Pi * t / sc.period
	aspect := float64(sc.w) / float64(sc.h)
	for gy := 0; gy < f.gh; gy++ {
		v := (float64(gy) * cell) / float64(sc.h)
		for gx := 0; gx < f.gw; gx++ {
			u := (float64(gx) * cell) / float64(sc.w)
			c := sc.theme.base
			for i, bl := range sc.theme.blobs {
				bx := bl.x + bl.ax*math.Sin(ph*bl.kx+float64(i))
				by := bl.y + bl.ay*math.Cos(ph*bl.ky+float64(i)*1.7)
				dx, dy := (u-bx)*aspect, v-by
				k := math.Exp(-(dx*dx + dy*dy) / (bl.r * bl.r * 0.35))
				c.r += bl.c.r * k * 0.55
				c.g += bl.c.g * k * 0.55
				c.b += bl.c.b * k * 0.55
			}
			vig := 1 - 0.35*((u-0.5)*(u-0.5)+(v-0.5)*(v-0.5))*2
			i := (gy*f.gw + gx) * 3
			f.rgb[i] = int32(math.Min(255, c.r*vig) * 256)
			f.rgb[i+1] = int32(math.Min(255, c.g*vig) * 256)
			f.rgb[i+2] = int32(math.Min(255, c.b*vig) * 256)
		}
	}
	return f
}

// compose writes backdrop, frosted glass and the static overlay into rect.
func (sc *scene) compose(dst *image.RGBA, rect image.Rectangle, f *field) {
	inv := 1 / f.cell
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		fy := (float64(y) + 0.5) * inv
		gy := int(fy)
		wy := int32((fy - float64(gy)) * 256)
		r0 := f.rgb[gy*f.gw*3:]
		r1 := f.rgb[(gy+1)*f.gw*3:]
		drow := dst.Pix[dst.PixOffset(0, y):]
		orow := sc.overlay.Pix[sc.overlay.PixOffset(0, y):]
		mrow := sc.mask[y*sc.w:]
		for x := rect.Min.X; x < rect.Max.X; x++ {
			fx := (float64(x) + 0.5) * inv
			gx := int(fx)
			wx := int32((fx - float64(gx)) * 256)
			i := gx * 3
			var c [3]int32
			for k := 0; k < 3; k++ {
				top := (r0[i+k]*(256-wx) + r0[i+3+k]*wx) >> 8
				bot := (r1[i+k]*(256-wx) + r1[i+3+k]*wx) >> 8
				c[k] = (top*(256-wy) + bot*wy) >> 16
			}
			if m := int32(mrow[x]); m > 0 {
				// frosted glass: darken, lift toward a cool milky tint
				keep, add := sc.theme.glassKeep, sc.theme.glassAdd
				g := [3]int32{c[0]*keep>>8 + add[0], c[1]*keep>>8 + add[1], c[2]*keep>>8 + add[2]}
				for k := 0; k < 3; k++ {
					c[k] += (g[k] - c[k]) * m >> 8
				}
			}
			o := orow[x*4 : x*4+4 : x*4+4]
			ia := 255 - int32(o[3])
			p := drow[x*4 : x*4+4 : x*4+4]
			p[0] = uint8(int32(o[0]) + c[0]*ia/255)
			p[1] = uint8(int32(o[1]) + c[1]*ia/255)
			p[2] = uint8(int32(o[2]) + c[2]*ia/255)
			p[3] = 255
		}
	}
}
