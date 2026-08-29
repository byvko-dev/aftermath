package session

import (
	"image/color"

	"github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/frame"
	prepare "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	"github.com/cufee/aftermath/internal/stats/prepare/session/v1"
	"github.com/cufee/facepaint"
	"github.com/cufee/facepaint/style"
)

func newVehicleCard(vStyle vehicleCardStyle, data session.VehicleCard, blockWidth map[prepare.Tag]float64) *facepaint.Block {
	title := facepaint.NewBlocksContent(vStyle.titleWrapper,
		facepaint.MustNewTextContent(vStyle.titleText(), data.Meta+" "+data.Title),
		newVehicleWN8Icon(vStyle, data),
	)

	var statsBlocks []*facepaint.Block
	for _, block := range data.Blocks {
		statsBlocks = append(statsBlocks, newVehicleBlockValue(vStyle, block, blockWidth))
	}

	return facepaint.NewBlocksContent(vStyle.card,
		title,
		facepaint.NewBlocksContent(vStyle.stats, statsBlocks...),
	)
}

func newVehicleBlockValue(vStyle vehicleCardStyle, block prepare.StatsBlock[session.BlockData, string], blockWidth map[prepare.Tag]float64) *facepaint.Block {
	switch block.Tag {
	default:
		return facepaint.NewBlocksContent(vStyle.valueWrapper(blockWidth[block.Tag]).Options(),
			facepaint.NewBlocksContent(style.NewStyle(),
				newComparisonIndicator(block.Data.Session(), block.Data.Career(), 4),
				facepaint.MustNewTextContent(vStyle.value().Options(), block.Value().String()),
			),
		)

	case prepare.TagBattles:
		return facepaint.NewBlocksContent(vStyle.valueWrapper(blockWidth[block.Tag]).Options(),
			facepaint.MustNewTextContent(vStyle.value().Options(), block.Value().String()),
		)
	}
}

func newComparisonIndicator(value, comparison frame.Value, bottom float64) *facepaint.Block {
	var indicatorColor color.Color = color.Transparent
	valueFloat := value.Float()
	comparisonFloat := comparison.Float()
	if valueFloat != frame.InvalidValue.Float() && comparisonFloat != frame.InvalidValue.Float() {
		switch {
		case valueFloat > comparisonFloat:
			indicatorColor = color.NRGBA{163, 235, 177, 255}
		case valueFloat < comparisonFloat:
			indicatorColor = color.NRGBA{219, 154, 156, 255}
		}
	}

	return facepaint.NewEmptyContent(style.NewStyle(style.Parent(style.Style{
		Position:                style.PositionAbsolute,
		BackgroundColor:         indicatorColor,
		MinWidth:                12,
		Height:                  3,
		BorderRadiusTopLeft:     1.5,
		BorderRadiusTopRight:    1.5,
		BorderRadiusBottomLeft:  1.5,
		BorderRadiusBottomRight: 1.5,
		Left:                    1,
		Bottom:                  bottom,
	})))
}

func newVehicleLegendCard(vStyle vehicleCardStyle, legendPillText *style.Style, data session.VehicleCard, blockWidth map[prepare.Tag]float64) *facepaint.Block {
	var legendBlocks []*facepaint.Block
	for _, block := range data.Blocks {
		legendBlocks = append(legendBlocks,
			facepaint.NewBlocksContent(newVehicleLegendPill(blockWidth[block.Tag]),
				facepaint.MustNewTextContent(legendPillText.Options(), block.Label),
			),
		)
	}

	return facepaint.NewBlocksContent(newVehicleLegendPillWrapper(),
		facepaint.NewBlocksContent(vStyle.stats, legendBlocks...),
	)
}

func newVehicleWN8Icon(vStyle vehicleCardStyle, data session.VehicleCard) *facepaint.Block {
	return facepaint.NewBlocksContent(vStyle.titleIconWrapper, newVehicleWN8IconContent(data, vehicleIconSizeWN8))
}

func newVehicleWN8IconContent(data session.VehicleCard, height float64) *facepaint.Block {
	logoOptions := common.TinyLogoOptions()
	for _, block := range data.Blocks {
		if block.Tag != prepare.TagWN8 {
			continue
		}
		ratingColors := common.GetWN8Colors(block.Value().Float())
		if block.Value().Float() <= 0 {
			ratingColors.Background = common.TextAlt
		}
		return facepaint.MustNewImageContent(
			style.NewStyle(style.SetHeight(height)),
			common.AftermathLogo(ratingColors.Background, logoOptions),
		)
	}
	width := height * float64(logoOptions.Width()) / float64(logoOptions.Height())
	return facepaint.NewEmptyContent(style.NewStyle(style.SetWidth(width), style.SetHeight(height)))
}
