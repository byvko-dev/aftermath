package client

import (
	"context"
	"time"

	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/external/wargaming"
	"github.com/cufee/aftermath/internal/log"
	rendercommon "github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/client/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	period "github.com/cufee/aftermath/internal/stats/prepare/period/v1"
	"github.com/cufee/aftermath/internal/stats/prepare/replay/v1"
	"github.com/cufee/aftermath/internal/stats/prepare/session/v1"
	"github.com/cufee/aftermath/internal/stats/render"
	"github.com/cufee/aftermath/internal/stats/render/themes"
	"golang.org/x/text/language"
)

var _ Client = &client{}

type client struct {
	fetchClient fetch.Client
	wargaming   wargaming.Client
	database    database.Client
	locale      language.Tag
}

type Client interface {
	PeriodCards(ctx context.Context, accountId string, from time.Time, opts ...common.RequestOption) (period.Cards, common.Metadata, error)
	PeriodImage(ctx context.Context, accountId string, from time.Time, opts ...common.RequestOption) (render.Image, common.Metadata, error)

	SessionCards(ctx context.Context, accountId string, from time.Time, opts ...common.RequestOption) (session.Cards, common.Metadata, error)
	SessionImage(ctx context.Context, accountId string, from time.Time, opts ...common.RequestOption) (render.Image, common.Metadata, error)
	EmptySessionCards(ctx context.Context, accountId string) (session.Cards, common.Metadata, error)

	ReplayCards(ctx context.Context, replayURL string, o ...common.RequestOption) (replay.Cards, common.Metadata, error)
	ReplayImage(ctx context.Context, replayURL string, o ...common.RequestOption) (render.Image, common.Metadata, error)
}

func NewClient(fetch fetch.Client, database database.Client, wargaming wargaming.Client, locale language.Tag) Client {
	return &client{fetch, wargaming, database, locale}
}

func (c *client) renderImage(ctx context.Context, accountID string, meta common.Metadata, o common.RequestOptions,
	draw func(render.Renderer, rendercommon.Options) (render.Image, error),
) (render.Image, common.Metadata, error) {
	opts := o.Options()
	stop := meta.Timer("themes#Select")
	theme, highlighted := themes.Select(ctx, c.database, accountID, opts.RequesterID)
	stop()
	options := opts.RenderOpts(c.locale)

	stop = meta.Timer("render#Image")
	image, err := draw(theme, options)
	meta.HighlightedTheme = err == nil && highlighted
	if err != nil && theme.ID != themes.Default.ID {
		log.Err(err).Str("theme", theme.ID).Msg("failed to render stats image, using default theme")
		image, err = draw(themes.Default, options)
	}
	stop()
	return image, meta, err
}
