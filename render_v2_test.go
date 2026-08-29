package main

import (
	"context"
	"image"
	"io"
	"testing"
	"time"

	renderCommon "github.com/cufee/aftermath/internal/render/common"
	common "github.com/cufee/aftermath/internal/stats/client/common"
	client "github.com/cufee/aftermath/internal/stats/client/v2"
	"github.com/cufee/aftermath/internal/stats/frame"
	prepareCommon "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	prepare "github.com/cufee/aftermath/internal/stats/prepare/session/v1"
	renderSession "github.com/cufee/aftermath/internal/stats/render/session/v2"
	"github.com/cufee/aftermath/internal/stats/render/themes/spring2026"
	"github.com/cufee/aftermath/tests"
	"github.com/cufee/aftermath/tests/env"
	"github.com/nao1215/imaging"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"

	_ "github.com/joho/godotenv/autoload"
)

func TestRenderPeriodV2(t *testing.T) {
	env.LoadTestEnv(t)
	stats := client.NewClient(tests.StaticTestingFetch(), tests.StaticTestingDatabase(), nil, language.English)

	t.Run("render period image for small nickname", func(t *testing.T) {
		image, _, err := stats.PeriodImage(context.Background(), tests.DefaultAccountNAShort, time.Now(), common.WithWN8())
		assert.NoError(t, err, "failed to render a period image")
		assert.NotNil(t, image, "image is nil")
		saveTestImage(t, "period", "full_small.png", image.PNG)
	})

	t.Run("render period image for large nickname", func(t *testing.T) {
		image, _, err := stats.PeriodImage(context.Background(), tests.DefaultAccountNA, time.Now(), common.WithBackgroundURL(bgImage, bgIsCustom), common.WithWN8())
		assert.NoError(t, err, "failed to render a session image")
		assert.NotNil(t, image, "image is nil")
		saveTestImage(t, "period", "full_large.png", image.PNG)
	})

	t.Run("render period image with large name no highlights", func(t *testing.T) {
		image, _, err := stats.PeriodImage(context.Background(), tests.DefaultAccountNA, time.Now(), common.WithBackgroundURL(bgImage, bgIsCustom), common.WithVehicleIDs("0"), common.WithWN8())
		assert.NoError(t, err, "failed to render a session image")
		assert.NotNil(t, image, "image is nil")
		saveTestImage(t, "period", "single_large.png", image.PNG)
	})

	t.Run("render period image with small name and no highlights", func(t *testing.T) {
		image, _, err := stats.PeriodImage(context.Background(), tests.DefaultAccountNAShort, time.Now(), common.WithBackgroundURL(bgImage, bgIsCustom), common.WithVehicleIDs("0"), common.WithWN8())
		assert.NoError(t, err, "failed to render a session image")
		assert.NotNil(t, image, "image is nil")
		saveTestImage(t, "period", "single_small.png", image.PNG)
	})

	t.Run("render period image with no vehicles", func(t *testing.T) {
		image, _, err := stats.PeriodImage(context.Background(), tests.DefaultAccountNAShort, time.Now(), common.WithBackgroundURL(bgImage, bgIsCustom), common.WithVehicleIDs("-"), common.WithWN8())
		assert.NoError(t, err, "failed to render a session image")
		assert.NotNil(t, image, "image is nil")
		saveTestImage(t, "period", "none_small.png", image.PNG)
	})
}

func TestRenderSessionV2(t *testing.T) {
	env.LoadTestEnv(t)
	stats := client.NewClient(tests.StaticTestingFetch(), tests.StaticTestingDatabase(), nil, language.English)

	t.Run("render session image for small nickname", func(t *testing.T) {
		image, _, err := stats.SessionImage(context.Background(), tests.DefaultAccountNAShort, time.Now(), common.WithWN8())
		assert.NoError(t, err, "failed to render a session image")
		assert.NotNil(t, image, "image is nil")
		saveTestImage(t, "session", "full_small.png", image.PNG)
	})

	t.Run("render session image for large nickname", func(t *testing.T) {
		image, _, err := stats.SessionImage(context.Background(), tests.DefaultAccountNA, time.Now(), common.WithBackgroundURL(bgImage, bgIsCustom), common.WithWN8())
		assert.NoError(t, err, "failed to render a session image")
		assert.NotNil(t, image, "image is nil")
		saveTestImage(t, "session", "full_large.png", image.PNG)
	})

	t.Run("render session image for large nickname and no vehicles", func(t *testing.T) {
		image, _, err := stats.SessionImage(context.Background(), tests.DefaultAccountNA, time.Now(), common.WithBackgroundURL(bgImage, bgIsCustom), common.WithVehicleIDs("-"), common.WithWN8())
		assert.NoError(t, err, "failed to render a session image")
		assert.NotNil(t, image, "image is nil")
		saveTestImage(t, "session", "0_large.png", image.PNG)
	})

	t.Run("render session image for large nickname and 1 vehicle", func(t *testing.T) {
		image, _, err := stats.SessionImage(context.Background(), tests.DefaultAccountNA, time.Now(), common.WithBackgroundURL(bgImage, bgIsCustom), common.WithVehicleIDs("1"), common.WithWN8())
		assert.NoError(t, err, "failed to render a session image")
		assert.NotNil(t, image, "image is nil")
		saveTestImage(t, "session", "1_large.png", image.PNG)
	})

	t.Run("render session image for large nickname and 3 vehicles", func(t *testing.T) {
		image, _, err := stats.SessionImage(context.Background(), tests.DefaultAccountNA, time.Now(), common.WithBackgroundURL(bgImage, bgIsCustom), common.WithVehicleIDs("1", "2", "3"), common.WithWN8())
		assert.NoError(t, err, "failed to render a session image")
		assert.NotNil(t, image, "image is nil")
		saveTestImage(t, "session", "3_large.png", image.PNG)
	})

	t.Run("render session image for large nickname and 5 vehicles", func(t *testing.T) {
		image, _, err := stats.SessionImage(context.Background(), tests.DefaultAccountNA, time.Now(), common.WithBackgroundURL(bgImage, bgIsCustom), common.WithVehicleIDs("1", "2", "3", "4", "5"), common.WithWN8())
		assert.NoError(t, err, "failed to render a session image")
		assert.NotNil(t, image, "image is nil")
		saveTestImage(t, "session", "5_large.png", image.PNG)
	})
}

func TestRenderSessionV2Spring2026(t *testing.T) {
	env.LoadTestEnv(t)
	stats := client.NewClient(tests.StaticTestingFetch(), tests.StaticTestingDatabase(), nil, language.English)

	theme := spring2026.Theme()

	t.Run("render session image for large nickname", func(t *testing.T) {
		image, _, err := stats.SessionImage(context.Background(), tests.DefaultAccountNA, time.Now(),
			common.WithTheme(theme), common.WithWN8(),
		)
		assert.NoError(t, err, "failed to render a session image")
		assert.NotNil(t, image, "image is nil")
		saveTestImage(t, "session-spring2026", "full_large.png", image.PNG)
	})

	t.Run("render session image for small nickname", func(t *testing.T) {
		image, _, err := stats.SessionImage(context.Background(), tests.DefaultAccountNAShort, time.Now(),
			common.WithTheme(theme), common.WithWN8(),
		)
		assert.NoError(t, err, "failed to render a session image")
		assert.NotNil(t, image, "image is nil")
		saveTestImage(t, "session-spring2026", "full_small.png", image.PNG)
	})
}

func TestRenderPeriodV2Spring2026(t *testing.T) {
	env.LoadTestEnv(t)
	stats := client.NewClient(tests.StaticTestingFetch(), tests.StaticTestingDatabase(), nil, language.English)

	theme := spring2026.Theme()

	t.Run("render period image for large nickname", func(t *testing.T) {
		image, _, err := stats.PeriodImage(context.Background(), tests.DefaultAccountNA, time.Now(),
			common.WithTheme(theme), common.WithWN8(),
		)
		assert.NoError(t, err, "failed to render a period image")
		assert.NotNil(t, image, "image is nil")
		saveTestImage(t, "period-spring2026", "full_large.png", image.PNG)
	})

	t.Run("render period image for small nickname", func(t *testing.T) {
		image, _, err := stats.PeriodImage(context.Background(), tests.DefaultAccountNAShort, time.Now(),
			common.WithTheme(theme), common.WithWN8(),
		)
		assert.NoError(t, err, "failed to render a period image")
		assert.NotNil(t, image, "image is nil")
		saveTestImage(t, "period-spring2026", "full_small.png", image.PNG)
	})
}

func TestRenderLiveSessionV2(t *testing.T) {
	image, err := renderSession.LiveCardsToImage(nil)
	assert.Error(t, err)
	assert.Nil(t, image)

	for _, tc := range []struct {
		name     string
		opts     []renderCommon.Option
		cards    []prepare.LiveCard
		filename string
	}{
		{
			name: "one victory, default background",
			cards: liveTestCards(
				liveTestVehicle("X", "M-V-Yoh", prepare.BattleResultVictory, 2895, 1884, 2, 3, 1.2, 2.07, 1.35, 2250, 1657),
			),
			filename: "live_default.png",
		},
		{
			name: "one victory, default theme background",
			opts: []renderCommon.Option{renderCommon.WithTheme(spring2026.Theme())},
			cards: liveTestCards(
				liveTestVehicle("X", "M-V-Yoh", prepare.BattleResultVictory, 2895, 1884, 2, 3, 1.2, 2.07, 1.35, 2250, 1657),
			),
			filename: "live_1.png",
		},
		{
			name: "one defeat, default theme background",
			opts: []renderCommon.Option{renderCommon.WithTheme(spring2026.Theme())},
			cards: liveTestCards(
				liveTestVehicle("VIII", "Progetto 46", prepare.BattleResultDefeat, 620, 987, 0, 1, 0.9, 0.28, 0.89, 412, 1522),
			),
			filename: "live_defeat.png",
		},
		{
			name: "three battles, newest first, default theme background",
			opts: []renderCommon.Option{renderCommon.WithTheme(spring2026.Theme())},
			cards: liveTestCards(
				liveTestVehicle("X", "M-V-Yoh", prepare.BattleResultVictory, 2895, 1884, 2, 3, 1.2, 2.07, 1.35, 2250, 1657),
				liveTestVehicle("X", "T-100 LT", prepare.BattleResultDefeat, 980, 1670, 0, 4, 2.1, 1.09, 1.42, 1187, 1735),
				liveTestVehicle("VIII", "Progetto 46", prepare.BattleResultVictory, 1350, 1796, 3, 2, 1.4, 1.23, 1.16, 1608, 1522),
			),
			filename: "live_3.png",
		},
		{
			name: "one victory, custom background",
			opts: []renderCommon.Option{renderCommon.WithBackground(liveTestBackground(t), true)},
			cards: liveTestCards(
				liveTestVehicle("X", "M-V-Yoh", prepare.BattleResultVictory, 2895, 1884, 2, 3, 1.2, 2.07, 1.35, 2250, 1657),
			),
			filename: "live_1_custom.png",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := append([]renderCommon.Option{renderCommon.WithPrinter(liveTestPrinter)}, tc.opts...)
			image, err := renderSession.LiveCardsToImage(tc.cards, opts...)
			assert.NoError(t, err, "failed to render a live session image")
			assert.NotNil(t, image, "image is nil")
			saveTestImage(t, "session", tc.filename, func(w io.Writer) error {
				return imaging.Encode(w, image, imaging.PNG)
			})
		})
	}
}

func liveTestCards(vehicles ...prepare.LiveCard) []prepare.LiveCard {
	return vehicles
}

func liveTestVehicle(tier, name string, result prepare.BattleResult, damage, careerDamage float32, kills int, spots, careerSpots, damageRatio, careerDamageRatio, wn8, careerWN8 float32) prepare.LiveCard {
	return prepare.LiveCard{
		VehicleCard: prepare.VehicleCard{
			Meta:  tier,
			Title: name,
			Blocks: []prepareCommon.StatsBlock[prepare.BlockData, string]{
				{
					Tag:   prepareCommon.TagAvgDamage,
					Label: "Damage",
					V:     frame.ValueInt(damage),
					Data:  prepare.BlockData{S: frame.ValueInt(damage), C: frame.ValueInt(careerDamage)},
				},
				{
					Tag:   prepareCommon.TagFrags,
					Label: "Kills",
					V:     frame.ValueInt(kills),
					Data:  prepare.BlockData{S: frame.ValueInt(kills), C: frame.InvalidValue},
				},
				{
					Tag:   prepareCommon.TagSpotted,
					Label: "Spots",
					V:     frame.ValueFloatDecimal(spots),
					Data:  prepare.BlockData{S: frame.ValueFloatDecimal(spots), C: frame.ValueFloatDecimal(careerSpots)},
				},
				{
					Tag:   prepareCommon.TagDamageRatio,
					Label: "Dmg. Ratio",
					V:     frame.ValueFloatDecimal(damageRatio),
					Data:  prepare.BlockData{S: frame.ValueFloatDecimal(damageRatio), C: frame.ValueFloatDecimal(careerDamageRatio)},
				},
				{
					Tag:   prepareCommon.TagWN8,
					Label: "WN8",
					V:     frame.ValueInt(wn8),
					Data:  prepare.BlockData{S: frame.ValueInt(wn8), C: frame.ValueInt(careerWN8)},
				},
			},
		},
		Result: result,
	}
}

func liveTestBackground(t *testing.T) image.Image {
	t.Helper()
	background, err := imaging.Open("static/images/backgrounds/bg-light.jpg", imaging.AutoOrientation(true))
	assert.NoError(t, err, "failed to load the custom test background")
	return background
}

func liveTestPrinter(key string) string {
	switch key {
	case "label_victory":
		return "Victory"
	case "label_defeat":
		return "Defeat"
	default:
		return key
	}
}
