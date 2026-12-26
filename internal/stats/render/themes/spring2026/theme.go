package spring2026

import (
	"image"
	"image/color"

	"github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/aftermath/internal/stats/render"
	"github.com/nao1215/imaging"
)

func Theme() render.Cards {
	return render.Cards{
		Background: func(size image.Point, _ fetch.AccountStatsOverPeriod) []image.Image {
			bg := imaging.Fill(backgroundImage, size.X, size.Y, imaging.Center, imaging.Lanczos)
			return []image.Image{bg, vignette(bg.Bounds())}
		},
		Foreground: makeForegroundOverlay(processedPetals),
		Style: common.CardStyle{
			FramePadding:  15,
			CardBlur:      10,
			CardColor:     color.NRGBA{30, 10, 20, 180},
			ClanTagColor:  color.NRGBA{60, 25, 40, 120},
			TextPrimary:   color.NRGBA{255, 240, 245, 255},
			TextSecondary: color.NRGBA{220, 190, 200, 255},
			TextAlt:       color.NRGBA{170, 140, 155, 255},
		},
	}
}
