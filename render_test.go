package main

import (
	"bytes"
	"context"
	"os"
	"slices"
	"testing"

	"github.com/cufee/aftermath/internal/localization"
	"github.com/cufee/aftermath/internal/stats/render/themes"

	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/aftermath/internal/stats/prepare/common/v1"

	prepare "github.com/cufee/aftermath/internal/stats/prepare/replay/v1"
	"github.com/cufee/aftermath/internal/stats/render"

	"github.com/cufee/aftermath/tests"
	"github.com/cufee/aftermath/tests/env"
	"github.com/matryer/is"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"

	_ "github.com/joho/godotenv/autoload"
)

func init() {
	loadStaticAssets(static)
	level, _ := zerolog.ParseLevel(os.Getenv("LOG_LEVEL"))
	zerolog.SetGlobalLevel(level)
}

func saveTestImage(t *testing.T, dir, filename string, image render.Image) {
	t.Helper()
	assert.NoError(t, os.MkdirAll("tmp/"+dir, 0o755), "failed to create directory")
	assert.NoError(t, os.WriteFile("tmp/"+dir+"/"+filename, image.Data, 0o644), "failed to save an image")
}

func TestRenderReplay(t *testing.T) {
	is := is.New(t)

	env.LoadTestEnv(t)
	db := tests.StaticTestingDatabase()
	wg, _ := wargamingClientsFromEnv(tests.NewNoopObserver())

	printer, err := localization.NewPrinter("stats", language.English)
	is.NoErr(err)

	fetch, err := fetch.NewMultiSourceClient(wg, tests.StaticTestingFetch(), db)
	is.NoErr(err)

	replayFiles := []string{"replay_defeat.wotbreplay", "replay_victory.wotbreplay", "replay_draw.wotbreplay", "replay_rating.wotbreplay"}
	for _, name := range replayFiles {
		t.Run("render replay image from "+name, func(t *testing.T) {
			is := is.New(t)

			file, err := os.ReadFile("tests/" + name)
			is.NoErr(err)

			replay, err := fetch.Replay(context.Background(), bytes.NewReader(file), int64(len(file)))
			is.NoErr(err)

			var vehicles []string
			for _, player := range append(replay.Teams.Allies, replay.Teams.Enemies...) {
				if id := player.VehicleID; !slices.Contains(vehicles, id) {
					vehicles = append(vehicles, id)
				}
			}

			glossary, err := db.GetVehicles(context.Background(), vehicles)
			is.NoErr(err)

			gameModeNames, err := db.GetGameModeNames(context.Background(), replay.GameMode.String())
			is.NoErr(err)

			{
				cards, err := prepare.NewCards(replay, glossary, gameModeNames, common.WithPrinter(printer, language.English))
				is.NoErr(err)

				image, err := themes.Default.Replay(replay, cards, printer)
				is.NoErr(err)
				saveTestImage(t, "replay", name+".png", image)
			}
		})
	}
}
