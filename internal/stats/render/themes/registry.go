package themes

import (
	"context"
	"errors"

	"github.com/cufee/aftermath/internal/constants"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/products"
	"github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	prepare "github.com/cufee/aftermath/internal/stats/prepare/replay/v1"
	"github.com/cufee/aftermath/internal/stats/render"
	replay "github.com/cufee/aftermath/internal/stats/render/replay/v1"
	"github.com/cufee/aftermath/internal/stats/render/themes/spring2026"
)

type Theme struct {
	ID        string
	ProductID string // empty for free themes
	// Renderer is nil when the theme cannot be drawn without a setting of the user.
	render.Renderer
	replay replay.Background

	Custom Customizable // nil for themes without settings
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

var All = []Theme{Default, Background, Spring}

func init() {
	if constants.RemoteRenderURL == "" {
		return
	}
	All = append(All, Winter(constants.RemoteRenderURL))
}

func Get(id string) (Theme, bool) {
	for _, theme := range All {
		if theme.ID == id {
			return theme, true
		}
	}
	return Theme{}, false
}

// Available returns the themes a user can know about: free, for sale, or already owned.
func Available(ctx context.Context, db database.Client, userID string) ([]Theme, error) {
	var available []Theme
	for _, theme := range All {
		product, _ := products.Get(theme.ProductID)
		if product.DiscordSKU == "" {
			err := theme.CheckAccess(ctx, db, userID)
			if errors.Is(err, ErrLocked) {
				continue
			}
			if err != nil {
				return nil, err
			}
		}
		available = append(available, theme)
	}
	return available, nil
}

var ErrLocked = errors.New("theme requires a product the user does not own")

// CheckAccess returns ErrLocked when the user does not own a paid theme.
func (t Theme) CheckAccess(ctx context.Context, db database.Client, userID string) error {
	if t.ProductID == "" {
		return nil
	}
	entitlements, err := db.GetUserEntitlements(ctx, userID)
	if err != nil {
		return err
	}
	if !entitlements.Owns(t.ProductID) {
		return ErrLocked
	}
	return nil
}

// Set saves the preference, also when the theme cannot be drawn yet because a setting is missing.
func (t Theme) Set(ctx context.Context, db database.Client, userID string) (missing Setting, err error) {
	if err := t.CheckAccess(ctx, db, userID); err != nil {
		return nil, err
	}
	if t.Renderer == nil {
		for _, setting := range t.Settings() {
			exists, err := db.HasUserContent(ctx, userID, setting.Key())
			if err != nil {
				return nil, err
			}
			if !exists {
				missing = setting
			}
		}
	}
	return missing, db.SetUserTheme(ctx, userID, &t.ID)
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
