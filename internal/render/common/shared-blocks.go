package common

import (
	"time"

	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/facepaint"
	"github.com/cufee/facepaint/style"
)

func NewPlayerNameBlock(account models.Account, theme CardStyle) *facepaint.Block {
	var blocks []*facepaint.Block

	var clanTagBlock *facepaint.Block
	if account.ClanTag != "" {
		textStl := ClanTagTextStyle(theme)
		cardStl := ClanTagCardStyle(theme)
		clanTagBlock = facepaint.NewBlocksContent(cardStl.Options(), facepaint.MustNewTextContent(textStl.Options(), account.ClanTag))
		blocks = append(blocks, clanTagBlock)
	}

	nameStl := PlayerNameTextStyle(theme)
	blocks = append(blocks, facepaint.NewBlocksContent(PlayerNameCardLayout.Options(),
		facepaint.MustNewTextContent(nameStl.Options(), account.Nickname),
	))

	if clanTagBlock != nil {
		size := clanTagBlock.Dimensions()
		stl := style.Style{
			Width:  float64(size.Width),
			Height: 1,
		}
		blocks = append(blocks, facepaint.NewEmptyContent(stl.Options()))
	}

	wrapperStl := PlayerNameWrapperStyle(theme)
	return facepaint.NewBlocksContent(wrapperStl.Options(), blocks...)
}

func NewFooterBlock(periodStart, periodEnd time.Time, theme CardStyle, opts Options) *facepaint.Block {
	stl := FooterPillStyle(theme)
	var footer []*facepaint.Block
	for _, text := range opts.FooterText {
		footer = append(footer, facepaint.MustNewTextContent(stl.Options(), text))
	}

	footer = append(footer, facepaint.MustNewTextContent(stl.Options(), FormatPeriod(periodStart, periodEnd)))

	return facepaint.NewBlocksContent(FooterWrapperLayout.Options(), footer...)
}

func FormatPeriod(start, end time.Time) string {
	const layout = "Jan 2, 2006"
	to := end.Format(layout)
	if start.IsZero() || start.Format(layout) == to {
		return to
	}
	if start.Year() == end.Year() {
		return start.Format("Jan 2") + " - " + to
	}
	return start.Format(layout) + " - " + to
}
