package public

import (
	"bytes"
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
	"github.com/cufee/aftermath/internal/constants"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/external/images"
	"github.com/cufee/aftermath/internal/log"
	"github.com/cufee/aftermath/internal/logic"
	"github.com/cufee/aftermath/internal/permissions"
	"github.com/cufee/aftermath/internal/stats/render"
	"github.com/cufee/aftermath/internal/stats/render/themes"
	"github.com/nao1215/imaging"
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
	if ok, err := requireNoRecentUpload(ctx, setting); !ok {
		return err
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
	preview, err := theme.Preview(ctx.Ctx(), ctx.Core().Database(), ctx.User().ID, setting, value, example)
	if err != nil {
		return ctx.Err(err, common.ApplicationError)
	}

	// each upload gets a new id, a moderator should only approve the image they were shown
	submission, err := ctx.Core().Database().ReplaceUserContent(ctx.Ctx(), models.UserContent{
		Type:        models.UserContentTypeInModeration,
		UserID:      ctx.User().ID,
		ReferenceID: ctx.User().ID,
		Value:       value,
	})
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
			CustomID: submitSettingID.With(string(setting.Key()), submission.ID),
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

// requireNoRecentUpload replies when the user has to wait before they can upload this image.
func requireNoRecentUpload(ctx common.Context, setting themes.Setting) (bool, error) {
	requests, err := ctx.Core().Database().FindUserModerationRequests(ctx.Ctx(), ctx.User().ID, nil,
		[]models.ModerationStatus{models.ModerationStatusSubmitted, models.ModerationStatusApproved, models.ModerationStatusDeclined},
		time.Now().Add(-72*time.Hour))
	if err != nil && !database.IsNotFound(err) {
		return false, ctx.Err(err, common.ApplicationError)
	}
	pending, retryAt := uploadLimit(requests, setting, time.Now())
	if pending {
		return false, uploadError(ctx, "fancy_errors_pending_request_exists")
	}
	if !retryAt.IsZero() {
		return false, uploadErrorReply(ctx).Format(textTimeoutFormat.key(setting.Key()), retryAt.Unix()).Send()
	}
	return true, nil
}

// uploadLimit allows one image in review, a new upload replaces the submitted one, and one request a day for each setting.
func uploadLimit(requests []models.ModerationRequest, setting themes.Setting, now time.Time) (pending bool, retryAt time.Time) {
	for _, request := range requests {
		if request.ActionStatus == models.ModerationStatusSubmitted {
			return true, time.Time{}
		}
		next := request.CreatedAt.Add(24 * time.Hour)
		if request.ReferenceID == string(setting.Key()) && next.After(now) && next.After(retryAt) {
			retryAt = next
		}
	}
	return false, retryAt
}

func init() {
	commands.LoadedPublic.Add(
		builder.NewCommand("theme_setting_submit_button").
			Ephemeral().
			Middleware(middleware.RequirePermissions(permissions.CreatePersonalContent, permissions.UseTextCommands)).
			ComponentType(submitSettingID.Matches).
			Handler(func(ctx common.Context) error {
				theme, setting, ok := pressedSetting(ctx)
				if !ok {
					return ctx.Error("button does not belong to a theme setting", common.ApplicationError)
				}
				if ok, err := requireTheme(ctx, theme); !ok {
					return err
				}
				if ok, err := requireNoRecentUpload(ctx, setting); !ok {
					return err
				}

				data, _ := ctx.ComponentData()
				submission, err := ctx.Core().Database().GetUserContent(ctx.Ctx(), common.ComponentArg(data.CustomID, 1))
				if database.IsNotFound(err) {
					return ctx.Reply().IsError(common.UserError).Send("fancy_errors_preview_expired")
				}
				if err != nil {
					return ctx.Err(err, common.ApplicationError)
				}
				img, err := logic.UserContentToImage(submission)
				if err != nil {
					return ctx.Err(err, common.ApplicationError)
				}
				var file bytes.Buffer
				if err := imaging.Encode(&file, imaging.Fit(img, 1000, 1000, imaging.Lanczos), imaging.PNG); err != nil {
					return ctx.Err(err, common.ApplicationError)
				}

				request, err := ctx.Core().Database().CreateModerationRequest(ctx.Ctx(), models.ModerationRequest{
					RequestorID:    ctx.User().ID,
					ReferenceID:    string(setting.Key()),
					RequestContext: "image submitted from /theme customize",
					ActionStatus:   models.ModerationStatusSubmitted,
					Data:           map[string]any{moderationContentID: submission.ID},
				})
				if err != nil {
					return ctx.Err(err, common.ApplicationError)
				}
				if _, err = ctx.CreateMessage(ctx.Ctx(), constants.DiscordContentModerationChannelID, moderationMessage(ctx, request, file.Bytes())); err != nil {
					return ctx.Err(err, common.ApplicationError)
				}
				return ctx.Reply().Hint(request.ID).Send("fancy_submitted_msg")
			}),
	)
}
