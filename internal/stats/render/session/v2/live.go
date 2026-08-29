package session

import (
	"errors"
	"image"
	"image/color"
	"image/draw"

	"github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/frame"
	prepare "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	"github.com/cufee/aftermath/internal/stats/prepare/session/v1"
	"github.com/cufee/facepaint"
	"github.com/cufee/facepaint/style"
)

const (
	liveVehicleCardsLimit = 10
	liveMinCardWidth      = 660.0
	liveAccentBarWidth    = 6.0
	liveResultTintAlpha   = 30
	liveAccentBarAlpha    = 180
	liveWN8IconHeight     = 24.0
)

var liveVehicleTags = []prepare.Tag{prepare.TagAvgDamage, prepare.TagFrags, prepare.TagSpotted, prepare.TagDamageRatio, prepare.TagWN8}

var (
	liveVictoryColor = color.NRGBA{R: 163, G: 235, B: 177, A: 255}
	liveDefeatColor  = color.NRGBA{R: 219, G: 154, B: 156, A: 255}
)

type liveVehicleCardStyle struct {
	card           style.Style
	leftColumn     style.Style
	identityColumn style.Style
	rightColumn    style.Style
	statsRow       style.Style
	statCell       style.Style
	title          style.Style
	context        style.Style
	value          style.Style
	label          style.Style
}

func newLiveVehicleCardStyle(theme common.Theme, compact bool) liveVehicleCardStyle {
	paddingX, paddingY, columnGap := 20.0, 12.0, 24.0
	if compact {
		paddingX, paddingY, columnGap = 15.0, 10.0, 20.0
	}

	card := common.ApplyTheme(style.Style{
		Direction:      style.DirectionHorizontal,
		AlignItems:     style.AlignItemsCenter,
		JustifyContent: style.JustifyContentSpaceBetween,
		GrowHorizontal: true,
		Gap:            columnGap,
		MinWidth:       liveMinCardWidth,
		PaddingLeft:    paddingX + liveAccentBarWidth,
		PaddingRight:   paddingX,
		PaddingTop:     paddingY,
		PaddingBottom:  paddingY,
	}, theme.Card)

	return liveVehicleCardStyle{
		card: card,
		leftColumn: style.Style{
			Direction:      style.DirectionHorizontal,
			AlignItems:     style.AlignItemsCenter,
			GrowHorizontal: true,
			Gap:            12,
		},
		identityColumn: style.Style{
			Direction: style.DirectionVertical,
			Gap:       2,
		},
		rightColumn: style.Style{
			Direction:  style.DirectionVertical,
			AlignItems: style.AlignItemsEnd,
			Gap:        0,
		},
		statsRow: style.Style{
			Direction:  style.DirectionHorizontal,
			AlignItems: style.AlignItemsCenter,
			Gap:        15,
		},
		statCell: style.Style{
			AlignItems:     style.AlignItemsCenter,
			JustifyContent: style.JustifyContentCenter,
		},
		title:   common.ApplyTheme(style.Style{Font: common.FontWithSize(20)}, theme.TextPrimary()),
		context: common.ApplyTheme(style.Style{Font: common.FontWithSize(15)}, theme.TextAlt()),
		value:   common.ApplyTheme(style.Style{Font: common.FontWithSize(28)}, theme.TextPrimary()),
		label:   common.ApplyTheme(style.Style{Font: common.FontWithSize(15)}, theme.TextAlt()),
	}
}

type liveCardDims struct {
	width  float64
	height float64
}

func LiveCardsToImage(cards []session.LiveCard, opts ...common.Option) (image.Image, error) {
	o := common.DefaultOptions()
	for _, apply := range opts {
		apply(&o)
	}
	if o.Background == nil {
		common.WithBackgroundURL(common.DefaultBackgroundURL, false)(&o)
	}

	block, err := generateLiveCards(cards, o)
	if err != nil {
		return nil, err
	}

	return block.Render()
}

func generateLiveCards(cards []session.LiveCard, opts common.Options) (*facepaint.Block, error) {
	if len(cards) == 0 {
		return nil, errors.New("live session has no vehicle cards")
	}
	if len(cards) > liveVehicleCardsLimit {
		cards = cards[:liveVehicleCardsLimit]
	}

	multipleCards := len(cards) > 1
	liveStyle := newLiveVehicleCardStyle(opts.Theme, multipleCards)

	blockWidths := make(map[prepare.Tag]float64)
	for _, card := range cards {
		for _, block := range liveVehicleBlocks(card.VehicleCard) {
			blockWidths[block.Tag] = max(blockWidths[block.Tag],
				facepaint.MeasureStringWidth(block.Value().String(), liveStyle.value.Font),
				facepaint.MeasureStringWidth(block.Label, liveStyle.label.Font),
			)
		}
	}

	buildCards := func(dims *liveCardDims) []*facepaint.Block {
		rendered := make([]*facepaint.Block, 0, len(cards))
		for _, card := range cards {
			rendered = append(rendered, newLiveVehicleCard(liveStyle, card, blockWidths, dims, opts))
		}
		return rendered
	}

	renderedCards := buildCards(nil)
	var maxCardWidth, maxCardHeight int
	for _, card := range renderedCards {
		maxCardWidth = max(maxCardWidth, card.Dimensions().Width)
		maxCardHeight = max(maxCardHeight, card.Dimensions().Height)
	}

	dims := &liveCardDims{width: float64(maxCardWidth), height: float64(maxCardHeight)}
	liveStyle.card.Height = dims.height
	renderedCards = buildCards(dims)

	return facepaint.NewBlocksContent(style.NewStyle(style.Parent(style.Style{
		Direction:  style.DirectionVertical,
		AlignItems: style.AlignItemsCenter,
		Gap:        5,
	})), renderedCards...), nil
}

func newLiveVehicleCard(liveStyle liveVehicleCardStyle, card session.LiveCard, blockWidths map[prepare.Tag]float64, dims *liveCardDims, opts common.Options) *facepaint.Block {
	data := card.VehicleCard
	blocks := liveVehicleBlocks(data)
	statsRow := func(render func(prepare.StatsBlock[session.BlockData, string]) *facepaint.Block) *facepaint.Block {
		stats := make([]*facepaint.Block, 0, len(blocks))
		for _, block := range blocks {
			stats = append(stats, facepaint.NewBlocksContent(
				style.NewStyle(style.Parent(liveStyle.statCell), style.SetWidth(blockWidths[block.Tag])),
				render(block),
			))
		}
		return facepaint.NewBlocksContent(liveStyle.statsRow.Options(), stats...)
	}

	contextText := data.Meta
	if resultLabel := card.Result.Label(); resultLabel != "" {
		if contextText != "" {
			contextText += "  ·  "
		}
		contextText += opts.Printer(resultLabel)
	}

	leftColumn := facepaint.NewBlocksContent(liveStyle.leftColumn.Options(),
		newVehicleWN8IconContent(data, liveWN8IconHeight),
		facepaint.NewBlocksContent(liveStyle.identityColumn.Options(),
			facepaint.MustNewTextContent(liveStyle.title.Options(), data.Title),
			facepaint.MustNewTextContent(liveStyle.context.Options(), contextText),
		),
	)
	rightColumn := facepaint.NewBlocksContent(liveStyle.rightColumn.Options(),
		statsRow(newLiveBattleValue(liveStyle)),
		statsRow(func(block prepare.StatsBlock[session.BlockData, string]) *facepaint.Block {
			return facepaint.MustNewTextContent(liveStyle.label.Options(), block.Label)
		}),
	)

	children := make([]*facepaint.Block, 0, 4)
	if dims != nil {
		children = append(children, newLiveResultLayers(liveStyle.card, card.Result, dims)...)
	}
	children = append(children, leftColumn, rightColumn)

	cardBlock := facepaint.NewBlocksContent(liveStyle.card.Options(), children...)
	if dims == nil || opts.Background == nil {
		return cardBlock
	}

	backgroundStyle := style.NewStyle(common.CardsBackgroundStyleForTheme(opts.Theme).Spread()...).Computed()
	backgroundStyle.Width = dims.width
	backgroundStyle.Height = dims.height
	copyBorderRadius(&backgroundStyle, liveStyle.card)

	return facepaint.NewBlocksContent(style.NewStyle(style.Parent(style.Style{
		GrowHorizontal: true,
		Height:         dims.height,
	})),
		facepaint.MustNewImageContent(backgroundStyle.Options(), opts.Background),
		cardBlock,
	)
}

func newLiveResultLayers(cardStyle style.Style, result session.BattleResult, dims *liveCardDims) []*facepaint.Block {
	resultColor := liveResultColor(result)
	if resultColor == nil {
		return nil
	}

	tintColor := color.NRGBAModel.Convert(resultColor).(color.NRGBA)
	tintColor.A = liveResultTintAlpha
	tintStyle := liveCardLayerStyle(cardStyle, dims)
	tintStyle.BackgroundColor = tintColor
	copyBorderRadius(&tintStyle, cardStyle)

	accentColor := color.NRGBAModel.Convert(resultColor).(color.NRGBA)
	accentColor.A = liveAccentBarAlpha
	accentStyle := liveCardLayerStyle(cardStyle, dims)
	copyBorderRadius(&accentStyle, cardStyle)
	accentImage := image.NewNRGBA(image.Rect(0, 0, int(dims.width), int(dims.height)))
	draw.Draw(
		accentImage,
		image.Rect(0, 0, int(liveAccentBarWidth), int(dims.height)),
		image.NewUniform(accentColor),
		image.Point{},
		draw.Src,
	)

	return []*facepaint.Block{
		facepaint.NewEmptyContent(tintStyle.Options()),
		facepaint.MustNewImageContent(accentStyle.Options(), accentImage),
	}
}

func liveCardLayerStyle(cardStyle style.Style, dims *liveCardDims) style.Style {
	return style.Style{
		Position: style.PositionAbsolute,
		Left:     -cardStyle.PaddingLeft,
		Top:      -cardStyle.PaddingTop,
		Width:    dims.width,
		Height:   dims.height,
	}
}

func copyBorderRadius(target *style.Style, source style.Style) {
	target.BorderRadiusTopLeft = source.BorderRadiusTopLeft
	target.BorderRadiusTopRight = source.BorderRadiusTopRight
	target.BorderRadiusBottomLeft = source.BorderRadiusBottomLeft
	target.BorderRadiusBottomRight = source.BorderRadiusBottomRight
}

func liveResultColor(result session.BattleResult) color.Color {
	switch result {
	case session.BattleResultVictory:
		return liveVictoryColor
	case session.BattleResultDefeat:
		return liveDefeatColor
	default:
		return nil
	}
}

func liveVehicleBlocks(data session.VehicleCard) []prepare.StatsBlock[session.BlockData, string] {
	blocksByTag := make(map[prepare.Tag]prepare.StatsBlock[session.BlockData, string], len(data.Blocks))
	for _, block := range data.Blocks {
		blocksByTag[block.Tag] = block
	}

	blocks := make([]prepare.StatsBlock[session.BlockData, string], 0, len(liveVehicleTags))
	for _, tag := range liveVehicleTags {
		if block, ok := blocksByTag[tag]; ok {
			blocks = append(blocks, block)
		}
	}
	return blocks
}

func newLiveBattleValue(liveStyle liveVehicleCardStyle) func(prepare.StatsBlock[session.BlockData, string]) *facepaint.Block {
	return func(block prepare.StatsBlock[session.BlockData, string]) *facepaint.Block {
		value := block.Value()
		valueText := value.String()
		if block.Tag == prepare.TagSpotted {
			valueText = frame.ValueInt(value.Float()).String()
		}
		if block.Tag == prepare.TagFrags {
			return facepaint.MustNewTextContent(liveStyle.value.Options(), valueText)
		}
		return facepaint.NewBlocksContent(style.NewStyle(),
			newComparisonIndicator(value, block.Data.Career(), 5),
			facepaint.MustNewTextContent(liveStyle.value.Options(), valueText),
		)
	}
}
