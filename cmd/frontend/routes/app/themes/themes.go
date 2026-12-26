// Package themes has the pages where users pick a theme and make it their own.
package themes

import (
	"errors"
	"net/http"

	"github.com/cufee/aftermath/cmd/frontend/handler"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/localization"
	"github.com/cufee/aftermath/internal/log"
	"github.com/cufee/aftermath/internal/products"
	"github.com/cufee/aftermath/internal/stats/render/themes"
	"golang.org/x/text/language"
)

const (
	pagePath = "/app/themes"
	apiPath  = "/api/s/themes"

	// every theme has a picture there, and every choice of a setting
	picturesPath = "/assets/themes"
)

func ConfigurePath(theme themes.Theme) string {
	return pagePath + "/" + theme.ID
}

// PicturePath is an example of a theme, for users who cannot see it with their own settings yet.
func PicturePath(theme themes.Theme) string {
	return picturesPath + "/" + theme.ID + ".webp"
}

func settingPath(theme themes.Theme, setting themes.Setting) string {
	return apiPath + "/" + theme.ID + "/settings/" + string(setting.Key())
}

// Open returns the user and the theme from the address.
// It already responded when the user cannot have this theme.
func Open(ctx *handler.Context) (*models.User, themes.Theme, bool) {
	user, err := ctx.SessionUser(database.WithConnections())
	if err != nil {
		ctx.Redirect("/login", http.StatusTemporaryRedirect)
		return nil, themes.Theme{}, false
	}
	theme, ok := themes.Get(ctx.Path("theme"))
	if !ok {
		ctx.Redirect(pagePath, http.StatusTemporaryRedirect)
		return nil, themes.Theme{}, false
	}
	err = theme.CheckAccess(ctx.Context, ctx.Database(), user.ID)
	if errors.Is(err, themes.ErrLocked) {
		path, _ := productPath(theme)
		ctx.Redirect(path, http.StatusTemporaryRedirect)
		return nil, themes.Theme{}, false
	}
	if err != nil {
		log.Err(err).Str("user", user.ID).Str("theme", theme.ID).Msg("failed to check access to a theme")
		ctx.Error("failed to load your themes")
		return nil, themes.Theme{}, false
	}
	return user, theme, true
}

// productPath is where a user can get a theme, or the list of themes when it is not for sale.
func productPath(theme themes.Theme) (path string, forSale bool) {
	product, ok := products.Get(theme.ProductID)
	if !ok || product.DiscordSKU == "" {
		return pagePath, false
	}
	return "/shop/" + product.Slug, true
}

func selectedTheme(ctx *handler.Context, userID string) (string, error) {
	preference, err := ctx.Database().GetUserContentByType(ctx.Context, userID, models.UserContentTypeThemePreference)
	if database.IsNotFound(err) {
		return "", nil
	}
	return string(preference.Value), err
}

// themeNames returns names shared with the bot.
func themeNames() (func(themes.Theme) string, error) {
	localize, err := localization.NewPrinterWithFallback("discord", language.English, language.English)
	return func(theme themes.Theme) string {
		return localize("command_theme_select_option_theme_choice_" + theme.ID + "_name")
	}, err
}

// settingText is one of the texts every setting has.
type settingText string

const (
	textTitle settingText = "title"
	textHint  settingText = "hint" // of images only
)

func (t settingText) key(setting themes.Setting) string {
	return "theme_setting_" + string(setting.Key()) + "_" + string(t)
}

func settingTexts(setting themes.Setting) (func(settingText) string, error) {
	localize, err := localization.NewPrinterWithFallback("website", language.English, language.English)
	return func(text settingText) string { return localize(text.key(setting)) }, err
}
