package main

import (
	"image"
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/facepaint/style"
	"github.com/fogleman/gg"
)

func dusk(right bool) common.Theme {
	t := common.DefaultTheme()
	zero := 0.0
	t.BackgroundBlur = &zero
	t.Background = image.NewRGBA(image.Rect(0, 0, 2, 2))
	t.BackgroundOverlay = func(bounds image.Rectangle, seed int) image.Image { return landscape(bounds, seed, right) }
	t.Card = t.Card.Chain(func(s *style.Style) { s.BackgroundColor = color.NRGBA{9, 14, 35, 222}; s.Backdrop = nil })
	t.ClanTag = t.ClanTag.Chain(func(s *style.Style) { s.BackgroundColor = color.NRGBA{73, 86, 132, 120} })
	t.TextAlt = func() style.StyleOptions {
		return style.NewStyle(func(s *style.Style) { s.Color = color.NRGBA{175, 185, 213, 255} })
	}
	t.TextSecondary = func() style.StyleOptions {
		return style.NewStyle(func(s *style.Style) { s.Color = color.NRGBA{216, 224, 246, 255} })
	}
	return t
}

func landscape(bounds image.Rectangle, seed int, right bool) image.Image {
	w, h := float64(bounds.Dx()), float64(bounds.Dy())
	ctx := gg.NewContext(bounds.Dx(), bounds.Dy())
	rng := rand.New(rand.NewPCG(uint64(seed), 73))
	sky := gg.NewLinearGradient(0, 0, 0, h)
	sky.AddColorStop(0, color.RGBA{17, 28, 60, 255})
	sky.AddColorStop(.46, color.RGBA{56, 71, 124, 255})
	sky.AddColorStop(.69, color.RGBA{137, 99, 144, 255})
	sky.AddColorStop(.86, color.RGBA{255, 155, 125, 255})
	sky.AddColorStop(1, color.RGBA{250, 204, 152, 255})
	ctx.SetFillStyle(sky)
	ctx.DrawRectangle(0, 0, w, h)
	ctx.Fill()
	sun, horizon, radius := .265*w, .87*h, .043*h
	if right {
		// Leave the shared legend clear even with five vehicle cards above it.
		sun, horizon, radius = .76*w, .893*h, .031*h
	}
	glow := gg.NewRadialGradient(sun, horizon, 0, sun, horizon, .31*w)
	glow.AddColorStop(0, color.NRGBA{255, 215, 152, 225})
	glow.AddColorStop(1, color.NRGBA{255, 142, 121, 0})
	ctx.SetFillStyle(glow)
	ctx.DrawRectangle(0, 0, w, h)
	ctx.Fill()
	for range 110 {
		ctx.SetRGBA(1, 1, 1, .15+.5*rng.Float64())
		ctx.DrawCircle(w*rng.Float64(), h*.73*rng.Float64(), .6+rng.Float64())
		ctx.Fill()
	}
	ctx.SetHexColor("#fff3cb")
	ctx.DrawCircle(sun, horizon-.007*h, radius)
	ctx.Fill()
	for range 28 {
		ctx.SetRGBA(1, .84, .76, .05+.19*rng.Float64())
		ctx.DrawEllipse(w*rng.Float64(), (.73+.15*rng.Float64())*h, (.015+.1*rng.Float64())*w, 1+rng.Float64()*2)
		ctx.Fill()
	}
	// Overlapping silhouettes keep the view continuous through the gutters.
	for i, hex := range []string{"#a96279", "#734e73", "#48395e", "#282747", "#111930"} {
		ctx.SetHexColor(hex)
		d := float64(i)
		for x := 0.; x < w; x += 2 {
			u := x / w
			v := .89 + d*.023 - .08*math.Abs(u-sun/w) + .021*math.Sin(18*u+d*4) + .01*math.Cos(39*u-2*d) + .003*math.Cos(144*u+d)
			y := v*h + rng.Float64()*3
			ctx.DrawRectangle(x, y, 2, h-y)
			if i >= 3 && rng.Float64() < .36 {
				size := (4 + rng.Float64()*15) * (d - 2)
				ctx.MoveTo(x-size*.21, y+4)
				ctx.LineTo(x, y-size)
				ctx.LineTo(x+size*.21, y+4)
				ctx.ClosePath()
			}
		}
		ctx.Fill()
	}
	return ctx.Image()
}
