package period

import (
	"errors"

	"github.com/cufee/aftermath/internal/log"
	"github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	prepare "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	"github.com/cufee/aftermath/internal/stats/prepare/period/v1"
	"github.com/cufee/facepaint"
	"github.com/cufee/facepaint/style"
)

func Layout(stats fetch.AccountStatsOverPeriod, cards period.Cards, theme common.CardStyle, opts common.Options) (*facepaint.Block, error) {
	if len(cards.Overview.Blocks) == 0 && len(cards.Highlights) == 0 {
		log.Error().Msg("player cards slice is 0 length, this should not happen")
		return nil, errors.New("no cards provided")
	}

	hlStyle := common.NewHighlightCardStyle(theme)
	styledUnratedOverviewCard := newUnratedOverviewCardStyle(theme)
	styledRatingOverviewCard := newRatingOverviewCardStyle(theme)

	var (
		shouldRenderUnratedOverview = stats.RegularBattles.Battles > 0 || stats.RatingBattles.Battles < 1
		shouldRenderRatingOverview  = cards.Rating.Meta && stats.RatingBattles.Battles > 0 && opts.VehicleIDs == nil
		highlightCardsCount         = 3
	)
	if shouldRenderRatingOverview {
		highlightCardsCount = 1
	}
	if len(opts.VehicleIDs) == 1 {
		highlightCardsCount = 0
	}

	var maxWidthOverviewBlock = make(map[string]float64)

	if shouldRenderUnratedOverview {
		for _, column := range cards.Overview.Blocks {
			for _, block := range column.Blocks {
				key := string(block.Data.Flavor)
				blockStyle := styledUnratedOverviewCard.styleBlock(block)
				switch block.Tag {
				case prepare.TagWN8:
					block.Label = common.GetWN8TierName(block.Value().Float())
					maxWidthOverviewBlock[key] = max(maxWidthOverviewBlock[key], iconSizeWN8)
				}
				maxWidthOverviewBlock[key] = max(maxWidthOverviewBlock[key],
					facepaint.MeasureStringWidth(block.Label, blockStyle.label.Font),
					facepaint.MeasureStringWidth(block.Value().String(), blockStyle.value.Font),
				)
			}
		}
	}

	if shouldRenderRatingOverview {
		for _, column := range cards.Rating.Blocks {
			for _, block := range column.Blocks {
				key := string(block.Data.Flavor)
				blockStyle := styledRatingOverviewCard.styleBlock(block)
				switch block.Tag {
				case prepare.TagRankedRating:
					block.Label = common.GetRatingTierName(block.Value().Float())
					maxWidthOverviewBlock[key] = max(maxWidthOverviewBlock[key], iconSizeRating)
				}
				maxWidthOverviewBlock[key] = max(maxWidthOverviewBlock[key],
					facepaint.MeasureStringWidth(block.Label, blockStyle.label.Font),
					facepaint.MeasureStringWidth(block.Value().String(), blockStyle.value.Font),
				)
			}
		}
	}

	var highlightBlockWidth = make(map[prepare.Tag]float64)
	for i, highlight := range cards.Highlights {
		if i >= highlightCardsCount {
			break
		}

		for _, block := range highlight.Blocks {
			highlightBlockWidth[block.Tag] = max(highlightBlockWidth[block.Tag],
				facepaint.MeasureStringWidth(block.Label, hlStyle.BlockLabel().Font),
				facepaint.MeasureStringWidth(block.Value().String(), hlStyle.BlockValue().Font),
			)
		}
	}
	var statsCards []*facepaint.Block

	statsCards = append(statsCards, common.NewPlayerNameBlock(stats.Account, theme))

	if shouldRenderUnratedOverview {
		if card := newUnratedOverviewCard(styledUnratedOverviewCard, cards.Overview, maxWidthOverviewBlock); card != nil {
			statsCards = append(statsCards, card)
		}
	}

	if shouldRenderRatingOverview {
		if card := newRatingOverviewCard(styledRatingOverviewCard, cards.Rating, maxWidthOverviewBlock); card != nil {
			statsCards = append(statsCards, card)
		}
	}

	for i, card := range cards.Highlights {
		if i >= highlightCardsCount {
			break
		}

		statsCards = append(statsCards, newHighlightCard(hlStyle, card, highlightBlockWidth))
	}

	return facepaint.NewBlocksContent(style.NewStyle(style.Parent(styledCardsFrame)), statsCards...), nil
}
