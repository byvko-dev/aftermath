package client

import (
	"context"
	"slices"

	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/localization"
	"github.com/cufee/aftermath/internal/stats/client/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	prepare "github.com/cufee/aftermath/internal/stats/prepare/replay/v1"
	"github.com/cufee/aftermath/internal/stats/render"
	"github.com/cufee/aftermath/internal/stats/render/themes"
	"golang.org/x/text/language"
)

func (r *client) ReplayCards(ctx context.Context, replayURL string, o ...common.RequestOption) (prepare.Cards, common.Metadata, error) {
	opts := common.RequestOptions(o).Options()

	meta := common.Metadata{Stats: make(map[string]fetch.AccountStatsOverPeriod)}

	printer, err := localization.NewPrinterWithFallback("stats", r.locale, language.English)
	if err != nil {
		return prepare.Cards{}, meta, err
	}

	stop := meta.Timer("fetchClient#PeriodStats")
	replay, err := r.fetchClient.ReplayRemote(ctx, replayURL)
	stop()
	if err != nil {
		return prepare.Cards{}, meta, err
	}
	meta.Replay = replay

	stop = meta.Timer("prepare#GetVehicles")
	var vehicles []string
	for _, player := range append(replay.Teams.Allies, replay.Teams.Enemies...) {
		if id := player.VehicleID; !slices.Contains(vehicles, id) {
			vehicles = append(vehicles, id)
		}
	}

	glossary, err := r.database.GetVehicles(ctx, vehicles)
	if err != nil {
		return prepare.Cards{}, meta, err
	}
	stop()

	gameModeNames, err := r.database.GetGameModeNames(ctx, replay.GameMode.String())
	if err != nil && !database.IsNotFound(err) {
		return prepare.Cards{}, meta, err
	}

	stop = meta.Timer("prepare#NewCards")
	cards, err := prepare.NewCards(replay, glossary, gameModeNames, opts.PrepareOpts(printer, r.locale)...)
	stop()

	return cards, meta, err
}

func (r *client) ReplayImage(ctx context.Context, replayURL string, o ...common.RequestOption) (render.Image, common.Metadata, error) {
	cards, meta, err := r.ReplayCards(ctx, replayURL, o...)
	if err != nil {
		return render.Image{}, meta, err
	}

	printer, err := localization.NewPrinterWithFallback("stats", r.locale, language.English)
	if err != nil {
		return render.Image{}, meta, err
	}

	// Replays use the protagonist's theme and have their own layout.
	theme, _ := themes.Select(ctx, r.database, meta.Replay.Protagonist.ID, "")
	stop := meta.Timer("render#Replay")
	image, err := theme.Replay(meta.Replay, cards, printer)
	stop()
	return image, meta, err
}
