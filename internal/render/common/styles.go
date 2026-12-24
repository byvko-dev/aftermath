package common

import (
	"image/color"

	"github.com/cufee/facepaint"
	"github.com/cufee/facepaint/style"
)

type CardStyle struct {
	FramePadding, CardBlur              float64
	CardColor, ClanTagColor             color.Color
	TextPrimary, TextSecondary, TextAlt color.Color
}

func (t CardStyle) Card(layout style.Style) style.Style {
	layout.BackgroundColor = t.CardColor
	layout.Backdrop = []style.Effect{&facepaint.Blur{Sigma: t.CardBlur}}
	style.SetBorderRadius(BorderRadiusLG)(&layout)
	return layout
}

var (
	CardPaddingX = 35.0
	CardPaddingY = 30.0
)

// HighlightCardStyle defines the styles for a highlight/vehicle card with title and stats.
type HighlightCardStyle struct {
	Card         style.Style
	TitleWrapper style.Style
	TitleLabel   func() *style.Style
	TitleVehicle func() *style.Style
	StatsWrapper style.Style
	Stats        style.Style
	BlockValue   func() *style.Style
	BlockLabel   func() *style.Style
}

func NewHighlightCardStyle(theme CardStyle) HighlightCardStyle {
	return HighlightCardStyle{
		Card: theme.Card(style.Style{
			Direction:  style.DirectionHorizontal,
			AlignItems: style.AlignItemsCenter,

			GrowHorizontal: true,
			Gap:            20,

			PaddingLeft:   CardPaddingX / 1.5,
			PaddingRight:  CardPaddingX / 1.5,
			PaddingTop:    CardPaddingY / 1.5,
			PaddingBottom: CardPaddingY / 1.5,
		}),
		TitleWrapper: style.Style{
			GrowHorizontal: true,
			Direction:      style.DirectionVertical,
		},
		TitleLabel: func() *style.Style {
			return &style.Style{Font: FontSmall(), Color: theme.TextSecondary}
		},
		TitleVehicle: func() *style.Style {
			return &style.Style{Font: FontMedium(), Color: theme.TextPrimary}
		},
		Stats: style.Style{
			Direction:      style.DirectionVertical,
			AlignItems:     style.AlignItemsCenter,
			JustifyContent: style.JustifyContentCenter,
		},
		StatsWrapper: style.Style{
			Direction:  style.DirectionHorizontal,
			AlignItems: style.AlignItemsCenter,
			Gap:        10,
		},
		BlockValue: func() *style.Style {
			return &style.Style{Font: FontMedium(), Color: theme.TextPrimary}
		},
		BlockLabel: func() *style.Style {
			return &style.Style{Font: FontSmall(), Color: theme.TextAlt}
		},
	}
}

// PlayerNameWrapperStyle returns the style for the player name header card, themed.
func PlayerNameWrapperStyle(theme CardStyle) style.Style {
	return theme.Card(style.Style{
		Direction:  style.DirectionHorizontal,
		AlignItems: style.AlignItemsCenter,

		PaddingLeft:   5,
		PaddingRight:  5,
		PaddingTop:    5,
		PaddingBottom: 5,

		Height: 50,

		GrowHorizontal: true,
		Gap:            20,
	})
}

// ClanTagCardStyle returns the style for the clan tag pill, themed.
func ClanTagCardStyle(theme CardStyle) style.Style {
	s := style.Style{
		Direction:      style.DirectionHorizontal,
		AlignItems:     style.AlignItemsCenter,
		JustifyContent: style.JustifyContentSpaceAround,

		GrowVertical: true,

		PaddingLeft:     12,
		PaddingRight:    12,
		PaddingTop:      10,
		PaddingBottom:   10,
		BackgroundColor: theme.ClanTagColor,
	}
	style.SetBorderRadius(BorderRadiusMD)(&s)
	return s
}

// FooterPillStyle returns the style for a footer text pill, themed.
func FooterPillStyle(theme CardStyle) style.Style {
	s := style.Style{
		PaddingLeft:     10,
		PaddingRight:    10,
		PaddingTop:      5,
		PaddingBottom:   5,
		BackgroundColor: theme.CardColor,
		Color:           theme.TextAlt,
		Font:            FontSmall(),
	}
	style.SetBorderRadius(BorderRadiusSM)(&s)
	return s
}

// PlayerNameTextStyle returns the text style for the player name.
func PlayerNameTextStyle(theme CardStyle) style.Style {
	return style.Style{Font: FontMedium(), Color: theme.TextPrimary}
}

// ClanTagTextStyle returns the text style for the clan tag.
func ClanTagTextStyle(theme CardStyle) style.Style {
	return style.Style{Font: FontSmall(), Color: theme.TextSecondary}
}

func FinalFrameStyle(theme CardStyle) style.Style {
	s := style.Style{
		Direction:  style.DirectionVertical,
		AlignItems: style.AlignItemsCenter,
		Gap:        5,
	}
	style.SetPadding(theme.FramePadding)(&s)
	return s
}

// Pure layout styles that have no theme dependency.
var (
	PlayerNameCardLayout = style.Style{
		Direction:      style.DirectionHorizontal,
		AlignItems:     style.AlignItemsCenter,
		JustifyContent: style.JustifyContentSpaceAround,

		GrowHorizontal: true,
	}

	FooterWrapperLayout = style.Style{
		Direction:  style.DirectionHorizontal,
		AlignItems: style.AlignItemsCenter,
		Gap:        5,
	}
)
