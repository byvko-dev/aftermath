package themes

import (
	"cmp"
	"image"
	"image/color"
	"math"
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/cufee/aftermath/internal/render/assets"
	"github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/aftermath/internal/stats/frame"
	"github.com/cufee/aftermath/internal/stats/render"
	"github.com/fogleman/gg"
	"github.com/nao1215/imaging"
)

var Default = Theme{
	ID:       "default",
	Renderer: render.Cards{Style: classicStyle, Blur: 5, Background: defaultBackground},
	replay:   defaultReplayBackground,
}

func defaultReplayBackground(bounds image.Rectangle, replay fetch.Replay) image.Image {
	bg, ok := assets.GetLoadedImage("bg-default")
	if !ok {
		return nil
	}
	var colors []color.Color
	c := common.GetWN8Colors(replay.Protagonist.Performance.WN8().Float()).Background
	if _, _, _, a := c.RGBA(); a > 0 {
		colors = append(colors, c)
	}
	bg = imaging.Resize(bg, bounds.Dx(), bounds.Dy(), imaging.Gaussian)
	return brandedOverlay(bg, colors, replay.Protagonist.ID, 0.35)
}

const logoSize = 15

var defaultLogoColors = []color.Color{color.NRGBA{50, 50, 50, 180}, color.NRGBA{200, 200, 200, 180}}

var logoMu sync.Mutex
var logos = make(map[color.Color]image.Image)

type vehicleWN8 struct {
	id      string
	wn8     frame.Value
	sortKey int
}

func defaultBackground(size image.Point, stats fetch.AccountStatsOverPeriod) []image.Image {
	bg, ok := assets.GetLoadedImage("bg-default")
	if !ok {
		return nil
	}
	bg = imaging.Fill(bg, size.X, size.Y, imaging.Center, imaging.Lanczos)
	var values []vehicleWN8
	for _, vehicle := range stats.RegularBattles.Vehicles {
		if wn8 := vehicle.WN8(); !frame.InvalidValue.Equals(wn8) {
			values = append(values, vehicleWN8{vehicle.VehicleID, wn8, int(vehicle.LastBattleTime.Unix())})
		}
	}
	slices.SortFunc(values, func(a, b vehicleWN8) int {
		return cmp.Or(b.sortKey-a.sortKey, strings.Compare(a.id, b.id))
	})
	values = values[:min(len(values), 9)]

	var accentColors []color.Color
	for _, value := range values {
		c := common.GetWN8Colors(value.wn8.Float()).Background
		if _, _, _, a := c.RGBA(); a > 0 {
			accentColors = append(accentColors, c)
		}
	}

	return []image.Image{brandedOverlay(bg, accentColors, stats.Account.ID, 0.5)}
}

func brandedOverlay(background image.Image, colors []color.Color, accountID string, colorChance float32) image.Image {
	seed, _ := strconv.Atoi(accountID)
	if seed == 0 {
		seed = int(time.Now().Unix())
	}
	if len(colors) == 0 {
		colors = defaultLogoColors
	}
	rng := rand.New(rand.NewSource(int64(seed)))
	palette := make([]image.Image, len(colors))
	logoMu.Lock()
	for i, c := range colors {
		if rng.Float32() > colorChance {
			c = common.TextSecondary
		}
		if logos[c] == nil {
			logo := common.AftermathLogo(c, common.SmallLogoOptions())
			logos[c] = imaging.Fill(logo, logoSize, logoSize, imaging.Center, imaging.Lanczos)
		}
		palette[i] = logos[c]
	}
	logoMu.Unlock()

	const padding = -logoSize / 2
	width, height := background.Bounds().Dx()*2, background.Bounds().Dy()*2
	// 1/3 of the image should be left for logos
	rows := max((height-padding*2)/3/logoSize, 2)
	cols := max((width-padding*2)/3/logoSize, 2)
	// the rest is gaps
	xGapsTotal := width - padding*2 - (cols)*logoSize
	yGapsTotal := height - padding*2 - (rows)*logoSize
	xGap := xGapsTotal / (cols - 1)
	yGap := yGapsTotal / (rows - 1)

	type cell struct {
		logo image.Image
		x, y int
	}
	cells := make([]cell, cols*rows)
	var wg sync.WaitGroup

	for c := range cols {
		for r := range rows {
			wg.Go(func() {
				posX := float64(padding + c*(logoSize+xGap))
				posY := float64(padding + r*(logoSize+yGap))
				rnd := rand.New(rand.NewSource(cellHash(seed, c, r)))

				if rnd.Float32() < 0.5 {
					return
				}

				logo := palette[rnd.Intn(len(palette))]
				scale := 0.5 + rnd.Float64()
				rotation := -2.5*math.Pi + rnd.Float64()*(5*math.Pi)
				logoAdjusted := imaging.New(logoSize, logoSize, color.Transparent)
				logoAdjusted = imaging.PasteCenter(logoAdjusted, logo)
				logoAdjusted = imaging.Rotate(logoAdjusted, rotation, color.Transparent)
				logoAdjusted = imaging.Resize(logoAdjusted, int(float64(logoSize)*scale), int(float64(logoSize)*scale), imaging.Linear)

				posX += (rnd.Float64() - 0.5) * float64(xGap) * 0.5
				posY += (rnd.Float64() - 0.5) * float64(yGap) * 0.5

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
	return imaging.OverlayCenter(background, ctx.Image(), 0.5)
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
