package public

import (
	"cmp"
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/cufee/aftermath/cmd/discord/commands"
	"github.com/cufee/aftermath/cmd/discord/commands/builder"
	"github.com/cufee/aftermath/cmd/discord/common"
	"github.com/cufee/aftermath/cmd/discord/middleware"
	"github.com/cufee/aftermath/cmd/discord/moderation"
	"github.com/cufee/aftermath/internal/constants"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/external/images"
	"github.com/cufee/aftermath/internal/log"
	"github.com/cufee/aftermath/internal/permissions"
	"github.com/cufee/aftermath/internal/stats/render"
	"github.com/cufee/aftermath/internal/stats/render/themes"
)

// uploadedImageURL is empty when the command was sent without an image.
func uploadedImageURL(ctx common.Context) string {
	file, _ := ctx.Options().Value(optionFile).(string)
	if data, ok := ctx.CommandData(); ok && data.Resolved != nil {
		if attachment, ok := data.Resolved.Attachments[file]; ok {
			return attachment.URL
		}
	}
	link, _ := ctx.Options().Value(optionLink).(string)
	return link
}

// uploadSetting replies with a preview the user can submit for moderation.
func uploadSetting(ctx common.Context, theme themes.Theme, setting themes.ImageSetting, imageURL string) error {
	if !ctx.User().HasPermission(permissions.CreatePersonalContent, permissions.UpdatePersonalContent) {
		return ctx.Reply().Send("common_error_command_missing_permissions")
	}
	if err := themes.CheckUpload(ctx.Ctx(), ctx.Core().Database(), ctx.User().ID, setting); err != nil {
		return submitError(ctx, setting, err)
	}

	link, err := url.Parse(imageURL)
	if err != nil {
		return uploadError(ctx, "fancy_errors_invalid_link")
	}
	downloadCtx, cancel := context.WithTimeout(ctx.Ctx(), time.Second)
	defer cancel()
	file, err := images.SafeLoadFromURL(downloadCtx, link, constants.ImageUploadMaxSize)
	switch {
	case errors.Is(err, images.ErrUnsupportedImageFormat):
		return uploadError(ctx, "fancy_errors_invalid_format")
	case errors.Is(err, images.ErrInvalidImage):
		return uploadError(ctx, "fancy_errors_invalid_image")
	case err != nil:
		return ctx.Err(err, common.ApplicationError)
	}
	value, err := setting.Prepare(file)
	if err != nil {
		return uploadError(ctx, "fancy_errors_invalid_image")
	}

	example, err := render.ExampleSession(cmp.Or(ctx.Member().GlobalName, ctx.Member().Username), ctx.Locale())
	if err != nil {
		return ctx.Err(err, common.ApplicationError)
	}
	preview, err := theme.Preview(ctx.Ctx(), ctx.Core().Database(), ctx.User().ID, themes.Values{setting.Key(): value}, example)
	if err != nil {
		return ctx.Err(err, common.ApplicationError)
	}

	uploadID, err := themes.SaveUpload(ctx.Ctx(), ctx.Core().Database(), ctx.User().ID, value)
	if err != nil {
		return ctx.Err(err, common.ApplicationError)
	}

	buttons := discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		discordgo.Button{
			Style: discordgo.SecondaryButton,
			Label: ctx.Localize("buttons_submit"),
			Emoji: &discordgo.ComponentEmoji{
				ID:       "1264733320713867365",
				Name:     "check",
				Animated: true,
			},
			CustomID: submitSettingID.With(string(setting.Key()), uploadID),
		},
		common.ButtonJoinPrimaryGuild(ctx.Localize("buttons_have_a_question_question")),
	}}
	err = ctx.Reply().
		File(preview.Data, "preview."+preview.Ext).
		Component(buttons).
		Hint(textPreviewHint.key(setting.Key())).
		Send(textPreview.key(setting.Key()))
	if err != nil {
		return ctx.Err(err, common.ApplicationError)
	}

	go func() {
		time.Sleep(time.Minute * 1)
		c, cancel := context.WithTimeout(context.Background(), time.Second*5)
		defer cancel()
		if err := ctx.DeleteResponse(c); err != nil {
			log.Err(err).Msg("failed to delete an interaction response")
		}
	}()
	return nil
}

func uploadError(ctx common.Context, key string) error {
	return uploadErrorReply(ctx).Send(key)
}

func uploadErrorReply(ctx common.Context) common.Reply {
	return ctx.Reply().IsError(common.UserError).Component(discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		common.ButtonJoinPrimaryGuild(ctx.Localize("buttons_have_a_question_question")),
	}})
}

// submitError tells the user why an image cannot be sent to moderators.
func submitError(ctx common.Context, setting themes.Setting, err error) error {
	var tooSoon themes.UploadTooSoonError
	switch {
	case errors.Is(err, themes.ErrUploadPending):
		return uploadError(ctx, "fancy_errors_pending_request_exists")
	case errors.As(err, &tooSoon):
		return uploadErrorReply(ctx).Format(textTimeoutFormat.key(setting.Key()), tooSoon.RetryAt.Unix()).Send()
	case database.IsNotFound(err):
		return ctx.Reply().IsError(common.UserError).Send("fancy_errors_preview_expired")
	default:
		return ctx.Err(err, common.ApplicationError)
	}
}

func init() {
	commands.LoadedPublic.Add(
		builder.NewCommand("theme_setting_submit_button").
			Ephemeral().
			Middleware(middleware.RequirePermissions(permissions.CreatePersonalContent, permissions.UseTextCommands)).
			ComponentType(submitSettingID.Matches).
			Handler(func(ctx common.Context) error {
				theme, setting, _ := pressedSetting(ctx)
				imageSetting, ok := setting.(themes.ImageSetting)
				if !ok {
					return ctx.Error("button does not belong to an image setting", common.ApplicationError)
				}
				if ok, err := requireTheme(ctx, theme); !ok {
					return err
				}

				data, _ := ctx.ComponentData()
				request, err := moderation.SubmitImage(ctx.Ctx(), ctx.Core().Database(), ctx.Rest(), ctx.User().ID, imageSetting, common.ComponentArg(data.CustomID, 1), "/theme customize")
				if err != nil {
					return submitError(ctx, setting, err)
				}
				return ctx.Reply().Hint(request.ID).Send("fancy_submitted_msg")
			}),
	)
}
