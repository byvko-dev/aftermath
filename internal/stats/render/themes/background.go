package themes

import (
	"context"
	"image"

	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/logic"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/aftermath/internal/stats/render"
	"github.com/nao1215/imaging"
)

var background = Theme{
	ID:       models.BackgroundThemeID,
	personal: loadBackground,
	setupHint: func(ctx context.Context, db database.Client, userID string) (string, error) {
		exists, err := db.HasUserContent(ctx, userID, models.UserContentTypePersonalBackground)
		if err != nil || exists {
			return "", err
		}
		return "command_theme_background_missing", nil
	},
}

func loadBackground(ctx context.Context, db database.Client, userID string) (Theme, error) {
	content, err := db.GetUserContentByType(ctx, userID, models.UserContentTypePersonalBackground)
	if err != nil {
		return Theme{}, err
	}
	img, err := logic.UserContentToImage(content)
	if err != nil {
		return Theme{}, err
	}

	return Theme{
		ID: models.BackgroundThemeID,
		Renderer: render.Cards{
			Style: classicStyle,
			Blur:  5,
			Background: func(size image.Point, _ fetch.AccountStatsOverPeriod) []image.Image {
				return []image.Image{imaging.Fill(img, size.X, size.Y, imaging.Center, imaging.Lanczos)}
			},
		},
		replay: func(image.Rectangle, fetch.Replay) image.Image { return img },
	}, nil
}
