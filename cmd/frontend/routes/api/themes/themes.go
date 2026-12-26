// Package themes changes the theme of a user and its settings.
package themes

import (
	"errors"
	"net/http"
	"slices"

	"github.com/a-h/templ"
	"github.com/cufee/aftermath/cmd/discord/moderation"
	"github.com/cufee/aftermath/cmd/frontend/handler"
	pages "github.com/cufee/aftermath/cmd/frontend/routes/app/themes"
	"github.com/cufee/aftermath/internal/constants"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/external/images"
	"github.com/cufee/aftermath/internal/log"
	"github.com/cufee/aftermath/internal/permissions"
	"github.com/cufee/aftermath/internal/stats/render"
	"github.com/cufee/aftermath/internal/stats/render/themes"
	"golang.org/x/text/language"
)

// Select changes the theme of a user, an empty one lets Aftermath choose.
var Select handler.Endpoint = func(ctx *handler.Context) error {
	user, err := ctx.SessionUser()
	if err != nil {
		return ctx.Redirect("/login", http.StatusTemporaryRedirect)
	}
	id, err := ctx.Form("theme")
	if err != nil {
		return ctx.Err(err, "invalid form data")
	}
	if id == "" {
		if err := ctx.Database().SetUserTheme(ctx.Context, user.ID, nil); err != nil {
			log.Err(err).Str("user", user.ID).Msg("failed to clear a theme")
			return ctx.Error("failed to save your theme")
		}
		return nil
	}

	theme, ok := themes.Get(id)
	if !ok {
		return ctx.Error("theme not found")
	}
	missing, err := theme.Set(ctx.Context, ctx.Database(), user.ID)
	if errors.Is(err, themes.ErrLocked) {
		return ctx.Error("you do not own this theme")
	}
	if err != nil {
		log.Err(err).Str("user", user.ID).Str("theme", theme.ID).Msg("failed to set a theme")
		return ctx.Error("failed to save your theme")
	}
	if missing != nil {
		return ctx.Redirect(pages.ConfigurePath(theme), http.StatusTemporaryRedirect)
	}
	return nil
}

// Card draws an example with the settings of the user. It can include an upload that was not approved yet.
var Card handler.Endpoint = func(ctx *handler.Context) error {
	user, theme, ok := pages.Open(ctx)
	if !ok {
		return nil
	}
	ctx.SetHeader("Cache-Control", "private, no-store")

	unsaved := make(themes.Values)
	if id := ctx.Query("upload"); id != "" {
		setting, ok := findSetting[themes.ImageSetting](theme, ctx.Query("setting"))
		if !ok {
			ctx.SetStatus(http.StatusNotFound)
			return nil
		}
		upload, err := themes.GetUpload(ctx.Context, ctx.Database(), user.ID, id)
		if err != nil {
			ctx.SetStatus(http.StatusNotFound)
			return nil
		}
		unsaved[setting.Key()] = upload.Value
	}

	example, err := render.ExampleSession(nickname(ctx, user), language.English)
	if err != nil {
		log.Err(err).Msg("failed to create an example session")
		ctx.SetStatus(http.StatusInternalServerError)
		return nil
	}
	image, err := theme.Preview(ctx.Context, ctx.Database(), user.ID, unsaved, example)
	if errors.Is(err, themes.ErrIncomplete) {
		return ctx.Redirect(pages.PicturePath(theme), http.StatusTemporaryRedirect)
	}
	if err != nil {
		log.Err(err).Str("user", user.ID).Str("theme", theme.ID).Msg("failed to draw a theme preview")
		ctx.SetStatus(http.StatusServiceUnavailable)
		return nil
	}
	return ctx.Data("image/"+image.Ext, image.Data)
}

// nickname is the name of the default account of a user.
func nickname(ctx *handler.Context, user *models.User) string {
	if connection, ok := user.Connection(models.ConnectionTypeWargaming, nil, new(true)); ok {
		if account, err := ctx.Database().GetAccountByID(ctx.Context, connection.ReferenceID); err == nil {
			return account.Nickname
		}
	}
	return constants.FrontendAppName
}

func findSetting[T themes.Setting](theme themes.Theme, key string) (T, bool) {
	for _, setting := range theme.Settings() {
		if typed, ok := setting.(T); ok && string(setting.Key()) == key {
			return typed, true
		}
	}
	var none T
	return none, false
}

// SaveChoice saves one of the choices of a setting.
var SaveChoice handler.Partial = func(ctx *handler.Context) (templ.Component, error) {
	user, theme, ok := pages.Open(ctx)
	if !ok {
		return nil, nil
	}
	setting, ok := findSetting[themes.ChoiceSetting](theme, ctx.Path("setting"))
	if !ok {
		return nil, ctx.Error("setting not found")
	}
	value, err := ctx.Form("value")
	if err != nil {
		return nil, ctx.Err(err, "invalid form data")
	}
	choices, err := setting.Choices(ctx.Context)
	if err != nil {
		log.Err(err).Str("setting", string(setting.Key())).Msg("failed to get choices of a setting")
		return nil, ctx.Error("failed to save your choice")
	}
	if !slices.ContainsFunc(choices, func(c themes.Choice) bool { return c.Value == value }) {
		return nil, ctx.Error("choice not found")
	}
	if err := themes.SaveValue(ctx.Context, ctx.Database(), user.ID, setting, []byte(value)); err != nil {
		log.Err(err).Str("user", user.ID).Str("setting", string(setting.Key())).Msg("failed to save a choice")
		return nil, ctx.Error("failed to save your choice")
	}
	return pages.Preview(theme), nil
}

// changeImage responds with the state of an image setting after change was called.
// Mistakes of the user are shown next to the setting.
func changeImage(ctx *handler.Context, change func(*models.User, themes.ImageSetting) (uploadID string, err error)) (templ.Component, error) {
	user, theme, ok := pages.Open(ctx)
	if !ok {
		return nil, nil
	}
	setting, ok := findSetting[themes.ImageSetting](theme, ctx.Path("setting"))
	if !ok {
		return nil, ctx.Error("setting not found")
	}

	uploadID, changeErr := change(user, setting)
	image, err := pages.NewImage(ctx, user, theme, setting)
	if err != nil {
		log.Err(err).Str("user", user.ID).Str("setting", string(setting.Key())).Msg("failed to load an image setting")
		return nil, ctx.Error("failed to load your image")
	}
	image.UploadID = uploadID

	var tooSoon themes.UploadTooSoonError
	limited := errors.Is(changeErr, themes.ErrUploadPending) || errors.As(changeErr, &tooSoon)
	if changeErr != nil && !limited { // the setting always says when the next upload is possible
		image.Error, ok = pages.UploadErrorText(changeErr)
		if !ok {
			log.Err(changeErr).Str("user", user.ID).Str("setting", string(setting.Key())).Msg("failed to change an image setting")
			return nil, ctx.Error("failed to save your image")
		}
	}
	return pages.ImageResponse(image), nil
}

var errNotAllowed = errors.New("user does not have permission to change images")

// UploadImage keeps an image until the user submits it.
var UploadImage handler.Partial = func(ctx *handler.Context) (templ.Component, error) {
	return changeImage(ctx, func(user *models.User, setting themes.ImageSetting) (string, error) {
		if !user.HasPermission(permissions.CreatePersonalContent, permissions.UpdatePersonalContent) {
			return "", errNotAllowed
		}
		if err := themes.CheckUpload(ctx.Context, ctx.Database(), user.ID, setting); err != nil {
			return "", err
		}
		file, err := ctx.File("image", constants.ImageUploadMaxSize)
		if err != nil {
			return "", err
		}
		if err := images.Check(file); err != nil {
			return "", err
		}
		value, err := setting.Prepare(file)
		if err != nil {
			return "", errors.Join(images.ErrInvalidImage, err)
		}
		return themes.SaveUpload(ctx.Context, ctx.Database(), user.ID, value)
	})
}

// SubmitImage asks moderators to review the last upload.
func SubmitImage(discord moderation.Messenger) handler.Partial {
	return func(ctx *handler.Context) (templ.Component, error) {
		return changeImage(ctx, func(user *models.User, setting themes.ImageSetting) (string, error) {
			if !user.HasPermission(permissions.CreatePersonalContent) {
				return "", errNotAllowed
			}
			upload, err := ctx.Form("upload")
			if err != nil {
				return "", err
			}
			_, err = moderation.SubmitImage(ctx.Context, ctx.Database(), discord, user.ID, setting, upload, "the website")
			return "", err
		})
	}
}

// RemoveImage removes the approved image.
var RemoveImage handler.Partial = func(ctx *handler.Context) (templ.Component, error) {
	return changeImage(ctx, func(user *models.User, setting themes.ImageSetting) (string, error) {
		if !user.HasPermission(permissions.RemovePersonalContent) {
			return "", errNotAllowed
		}
		_, err := ctx.Database().DeleteUserContent(ctx.Context, user.ID, setting.Key())
		return "", err
	})
}
