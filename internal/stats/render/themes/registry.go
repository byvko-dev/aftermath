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
	"github.com/cufee/aftermath/internal/stats/render/remote"
	replay "github.com/cufee/aftermath/internal/stats/render/replay/v1"
	"github.com/cufee/aftermath/internal/stats/render/themes/spring2026"
	renderv1 "github.com/cufee/aftermath/proto/aftermath/render/v1"
	winterv1 "github.com/cufee/aftermath/proto/aftermath/render/winter/v1"
)

type Theme struct {
	ID        string
	ProductID string // empty for free themes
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

func init() {
	if constants.RemoteRenderURL == "" {
		return
	}
	All = append(All, Theme{
		ID:        "winter",
		ProductID: products.WinterTheme,
		Renderer: remote.New(constants.RemoteRenderURL, &renderv1.Options{
			Theme: &renderv1.Options_Winter{Winter: &winterv1.Theme{}},
		}),
	})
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
			err := theme.checkAccess(ctx, db, userID)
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

func (t Theme) checkAccess(ctx context.Context, db database.Client, userID string) error {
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

// Set saves the preference even when the user still needs to set up the theme.
func (t Theme) Set(ctx context.Context, db database.Client, userID string) (hint string, err error) {
	if err := t.checkAccess(ctx, db, userID); err != nil {
		return "", err
	}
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
