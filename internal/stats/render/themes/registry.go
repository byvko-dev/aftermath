package themes

import (
	"context"

	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	prepare "github.com/cufee/aftermath/internal/stats/prepare/replay/v1"
	"github.com/cufee/aftermath/internal/stats/render"
	replay "github.com/cufee/aftermath/internal/stats/render/replay/v1"
	"github.com/cufee/aftermath/internal/stats/render/themes/spring2026"
)

type Theme struct {
	ID string
	render.Renderer
	replay replay.Background

	// Personal themes need an account link and the user's own content.
	personal  func(context.Context, database.Client, string) (Theme, error)
	setupHint func(context.Context, database.Client, string) (string, error)
}

var classicStyle = common.CardStyle{
	CardBlur:      20,
	CardColor:     common.DefaultCardColor,
	ClanTagColor:  common.ClanTagBackgroundColor,
	TextPrimary:   common.TextPrimary,
	TextSecondary: common.TextSecondary,
	TextAlt:       common.TextAlt,
}

var Spring = Theme{ID: "spring2026", Renderer: spring2026.Theme()}

var All = []Theme{Default, background, Spring}

func Get(id string) (Theme, bool) {
	for _, theme := range All {
		if theme.ID == id {
			return theme, true
		}
	}
	return Theme{}, false
}

// Set saves the preference even when the user still needs to set up the theme.
func (t Theme) Set(ctx context.Context, db database.Client, userID string) (hint string, err error) {
	if t.setupHint != nil {
		hint, err = t.setupHint(ctx, db, userID)
		if err != nil {
			return "", err
		}
	}
	return hint, db.SetUserTheme(ctx, userID, &t.ID)
}

// Replay uses the default layout when a theme only provides career and session cards.
func (t Theme) Replay(stats fetch.Replay, cards prepare.Cards, printer func(string) string) (render.Image, error) {
	if t.replay == nil {
		t = Default
	}
	img, err := replay.CardsToImage(stats, cards, t.replay, printer)
	if err != nil {
		return render.Image{}, err
	}
	return render.EncodePNG(img)
}
