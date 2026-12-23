package period

import (
	"image"
	"strconv"

	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/aftermath/internal/stats/prepare/period/v1"
)

type customPeriodRenderer interface {
	RenderPeriod(stats fetch.AccountStatsOverPeriod, cards period.Cards, subs []models.UserSubscription, opts common.Options) (image.Image, error)
}

func CardsToImage(stats fetch.AccountStatsOverPeriod, cards period.Cards, subs []models.UserSubscription, opts ...common.Option) (image.Image, error) {
	o := common.DefaultOptions()
	for _, apply := range opts {
		apply(&o)
	}

	if r, ok := o.Theme.CustomRenderer.(customPeriodRenderer); ok {
		return r.RenderPeriod(stats, cards, subs, o)
	}

	block, err := generateCards(stats, cards, subs, o)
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
