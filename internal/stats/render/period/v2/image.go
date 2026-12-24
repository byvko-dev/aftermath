package period

import (
	"image"
	"strconv"

	"github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/aftermath/internal/stats/prepare/period/v1"
)

func CardsToImage(stats fetch.AccountStatsOverPeriod, cards period.Cards, opts ...common.Option) (image.Image, error) {
	o := common.DefaultOptions()
	for _, apply := range opts {
		apply(&o)
	}

	block, err := generateCards(stats, cards, o)
	if err != nil {
		return nil, err
	}

	rendered, err := block.Render()
	if err != nil {
		return nil, err
	}

	if o.Theme.ForegroundOverlay != nil {
		seed, _ := strconv.Atoi(stats.Account.ID)
		rendered = o.Theme.ForegroundOverlay(rendered, rendered.Bounds(), seed)
	}

	return rendered, nil
}
