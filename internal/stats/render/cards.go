package render

import (
	"context"
	"image"

	"github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	period "github.com/cufee/aftermath/internal/stats/render/period/v2"
	session "github.com/cufee/aftermath/internal/stats/render/session/v2"
	"github.com/cufee/facepaint"
	"github.com/cufee/facepaint/style"
)

// Cards renders a local card layout with the theme's artwork.
type Cards struct {
	Style      common.CardStyle
	Background func(size image.Point, stats fetch.AccountStatsOverPeriod) []image.Image
	Blur       float64
	Foreground func(image.Image, string) image.Image
}

func (t Cards) Period(_ context.Context, data Period) (Image, error) {
	cards, err := period.Layout(data.Stats, data.Cards, t.Style, data.Options)
	if err != nil {
		return Image{}, err
	}
	return t.draw(cards, data.Stats, data.Options)
}

func (t Cards) Session(_ context.Context, data Session) (Image, error) {
	cards := session.Layout(data.Stats, data.Career, data.Cards, t.Style)
	return t.draw(cards, data.Stats, data.Options)
}

func (t Cards) draw(cards *facepaint.Block, stats fetch.AccountStatsOverPeriod, opts common.Options) (Image, error) {
	if t.Background != nil {
		size := cards.Dimensions()
		bgStyle := style.NewStyle(
			style.SetBorderRadius(common.BorderRadius2XL),
			style.SetFilter(&facepaint.Blur{Sigma: t.Blur}),
			style.SetPosition(style.PositionAbsolute),
			style.SetZIndex(-99),
		)
		var layers []*facepaint.Block
		for _, img := range t.Background(image.Pt(size.Width, size.Height), stats) {
			layers = append(layers, facepaint.MustNewImageContent(bgStyle, img))
		}
		cards = facepaint.NewBlocksContent(style.NewStyle(), append(layers, cards)...)
	}

	footer := common.NewFooterBlock(stats.PeriodStart, stats.PeriodEnd, t.Style, opts)
	frame := common.FinalFrameStyle(t.Style)
	img, err := facepaint.NewBlocksContent(style.NewStyle(style.Parent(frame)), cards, footer).Render()
	if err != nil {
		return Image{}, err
	}
	if t.Foreground != nil {
		img = t.Foreground(img, stats.Account.ID)
	}
	return EncodePNG(img)
}
