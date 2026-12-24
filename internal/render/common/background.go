package common

import (
	"cmp"
	"image"
	"image/color"
	"math"
	"math/rand"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/cufee/aftermath/internal/stats/frame"
	"github.com/fogleman/gg"
	"github.com/nao1215/imaging"
)

var DefaultBackgroundBlur float64 = 5
var GlassEffectBackgroundBlur float64 = DefaultBackgroundBlur * 5

var globalLogoCacheMx sync.Mutex
var globalLogoCache = make(map[color.Color]image.Image)

type vehicleWN8 struct {
	id      string
	wn8     frame.Value
	sortKey int
}

func AddWN8BackgroundBranding(background image.Image, vehicles map[string]frame.VehicleStatsFrame, patternSeed int) image.Image {
	var values []vehicleWN8
	for _, vehicle := range vehicles {
		if wn8 := vehicle.WN8(); !frame.InvalidValue.Equals(wn8) {
			values = append(values, vehicleWN8{vehicle.VehicleID, wn8, int(vehicle.LastBattleTime.Unix())})
		}
	}
	slices.SortFunc(values, func(a, b vehicleWN8) int {
		return cmp.Or(b.sortKey-a.sortKey, strings.Compare(a.id, b.id))
	})
	if len(values) >= 10 {
		values = values[:9]
	}

	var accentColors []color.Color
	for _, value := range values {
		c := GetWN8Colors(value.wn8.Float()).Background
		if _, _, _, a := c.RGBA(); a > 0 {
			accentColors = append(accentColors, c)
		}
	}

	if patternSeed == 0 {
		patternSeed = int(time.Now().Unix())
	}

	return AddDefaultBrandedOverlay(background, accentColors, patternSeed, 0.5)
}

func AddDefaultBrandedOverlay(background image.Image, colors []color.Color, seed int, colorChance float32) image.Image {
	if len(colors) < 1 {
		colors = DefaultLogoColorOptions
	}
	colors = slices.Clone(colors)

	source := rand.NewSource(int64(seed))
	r := rand.New(source)
	for i := range colors {
		if r.Float32() > colorChance {
			colors[i] = TextSecondary
		}
	}

	size := 15
	overlay := NewBrandedBackground(background.Bounds().Dx()*2, background.Bounds().Dy()*2, size, -size/2, colors, seed)
	return imaging.OverlayCenter(background, overlay, 0.5)
}

func NewBrandedBackground(width, height, logoSize, padding int, colors []color.Color, hashSeed int) image.Image {
	// 1/3 of the image should be left for logos
	rows := max((height-padding*2)/3/logoSize, 2)
	cols := max((width-padding*2)/3/logoSize, 2)
	// the rest is gaps
	xGapsTotal := width - padding*2 - (cols)*logoSize
	yGapsTotal := height - padding*2 - (rows)*logoSize
	xGap := xGapsTotal / (cols - 1)
	yGap := yGapsTotal / (rows - 1)

	localLogoCache := make(map[color.Color]image.Image)
	getLogo := func(color color.Color) image.Image {
		if img := localLogoCache[color]; img != nil {
			return img
		}

		globalLogoCacheMx.Lock()
		logo, ok := globalLogoCache[color]
		if !ok {
			logo = AftermathLogo(color, SmallLogoOptions())
			globalLogoCache[color] = logo
		}
		globalLogoCacheMx.Unlock()
		logo = imaging.Fill(logo, logoSize, logoSize, imaging.Center, imaging.Lanczos)
		localLogoCache[color] = logo // mx is already locked inside the caller
		return logo
	}

	type cell struct {
		logo image.Image
		x, y int
	}
	cells := make([]cell, cols*rows)
	var mx sync.Mutex
	var wg sync.WaitGroup

	for c := range cols {
		for r := range rows {
			wg.Go(func() {
				posX := float64(padding + c*(logoSize+xGap))
				posY := float64(padding + r*(logoSize+yGap))
				rnd := rand.New(rand.NewSource(cellHash(hashSeed, c, r)))

				if n := rnd.Float32(); n < 0.5 {
					return
				}

				clr := pickColor(colors, rnd)
				scale := pickScaleFactor(rnd)
				rotation := pickRotationRad(rnd)

				mx.Lock()
				logo := getLogo(clr)
				mx.Unlock()

				logoAdjusted := imaging.New(logoSize, logoSize, color.Transparent)
				logoAdjusted = imaging.PasteCenter(logoAdjusted, logo)
				logoAdjusted = imaging.Rotate(logoAdjusted, rotation, color.Transparent)
				logoAdjusted = imaging.Resize(logoAdjusted, int(float64(logoSize)*scale), int(float64(logoSize)*scale), imaging.Linear)

				xJ, yJ := pickPositionJitter(rnd, xGap, yGap)
				posX += xJ
				posY += yJ

				cells[c*rows+r] = cell{logoAdjusted, int(posX), int(posY)}
			})
		}
	}
	wg.Wait()

	// logos can overlap, a fixed order keeps the pattern the same for the same seed
	ctx := gg.NewContext(width, height)
	for _, cell := range cells {
		if cell.logo != nil {
			ctx.DrawImage(cell.logo, cell.x, cell.y)
		}
	}
	return ctx.Image()
}

// cellHash produces a well-distributed hash from a seed and grid coordinates
// using splitmix-style bit mixing to decorrelate neighboring cells.
func cellHash(seed, col, row int) int64 {
	h := int64(seed) ^ (int64(col)*2654435761 + int64(row)*340573321)
	h ^= h >> 16
	h *= 0x45d9f3b
	h ^= h >> 16
	h *= 0x45d9f3b
	h ^= h >> 16
	return h
}

func pickColor(colors []color.Color, r *rand.Rand) color.Color {
	if len(colors) < 1 {
		return color.White
	}

	index := r.Intn(len(colors))
	return colors[index]
}

// pickScaleFactor function that generates a scale factor clamped between 0.8 and 1.2, influenced by image size
func pickScaleFactor(r *rand.Rand) float64 {
	// Clamp the scale factor between 0.5 and 1.5
	scaleFactor := 0.5 + (r.Float64())
	return scaleFactor
}

func pickPositionJitter(r *rand.Rand, xGap, yGap int) (float64, float64) {
	const jitterFraction = 0.5
	xJitter := (r.Float64() - 0.5) * float64(xGap) * jitterFraction
	yJitter := (r.Float64() - 0.5) * float64(yGap) * jitterFraction
	return xJitter, yJitter
}

func pickRotationRad(r *rand.Rand) float64 {
	// Clamp the rotation angle between -2.5π and 2.5π radians
	rotationRad := -2.5*math.Pi + (r.Float64() * (5 * math.Pi))
	return rotationRad
}

func BlurWithMask(content image.Image, mask *image.Alpha, blur, maskBlur float64) (image.Image, error) {
	ctx := gg.NewContext(content.Bounds().Dx(), content.Bounds().Dy())
	err := ctx.SetMask(mask)
	if err != nil {
		return nil, err
	}
	ctx.DrawImage(imaging.Blur(content, maskBlur), 0, 0)

	content = imaging.Blur(content, blur)
	content = imaging.OverlayCenter(content, ctx.Image(), 1) // paste masked content on top of content
	return content, nil
}
