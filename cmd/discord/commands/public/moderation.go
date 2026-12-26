package public

import (
	"fmt"
	"time"

	"github.com/cufee/aftermath/cmd/discord/commands"
	"github.com/cufee/aftermath/cmd/discord/commands/builder"
	"github.com/cufee/aftermath/cmd/discord/common"
	"github.com/cufee/aftermath/cmd/discord/middleware"
	"github.com/cufee/aftermath/cmd/discord/moderation"
	"github.com/cufee/aftermath/internal/constants"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/log"
	"github.com/cufee/aftermath/internal/permissions"
	"github.com/cufee/aftermath/internal/stats/render/themes"
)

const (
	actionApprove = "approve"
	actionDecline = "decline"
	actionBan     = "feature-ban"
)

func init() {
	commands.LoadedPublic.Add(
		builder.NewCommand("moderation_image_action_button").
			Middleware(middleware.RequirePermissions(permissions.ContentModerator, permissions.UseTextCommands)).
			ComponentType(func(customID string) bool {
				return moderation.ApproveImageID.Matches(customID) || moderation.DeclineImageID.Matches(customID) || moderation.BanUploaderID.Matches(customID)
			}).
			Handler(func(ctx common.Context) error {
				data, ok := ctx.ComponentData()
				if !ok {
					return ctx.Reply().Hint("no action was performed").Send("Failed to get component data")
				}

				var messageID string
				if ctx.RawInteraction().Message != nil {
					messageID = ctx.RawInteraction().Message.ID
				}
				if messageID == "" {
					return ctx.Reply().Hint("no action was performed").Send("Failed to get message id")
				}

				var action string
				switch {
				case moderation.ApproveImageID.Matches(data.CustomID):
					action = actionApprove
				case moderation.DeclineImageID.Matches(data.CustomID):
					action = actionDecline
				case moderation.BanUploaderID.Matches(data.CustomID):
					action = actionBan
				}
				requestID := common.ComponentArg(data.CustomID, 0)
				if requestID == "" {
					return ctx.Reply().Hint("no action was performed").Send("Invalid request id extracted from custom id")
				}

				// get the request
				request, err := ctx.Core().Database().GetModerationRequest(ctx.Ctx(), requestID)
				if err != nil {
					return ctx.Reply().Hint("no action was performed").Send("Failed to get a request", err.Error())
				}
				if request.ActionStatus != models.ModerationStatusSubmitted {
					return ctx.Reply().Hint("no action was performed").Send("This moderation request was already reviewed", "result: "+string(request.ActionStatus), fmt.Sprintf("moderator: <@%s>", *request.ModeratorID))
				}
				contentID := moderation.ContentID(request)
				if contentID == "" {
					return ctx.Reply().Hint("no action was performed").Send("Failed to get content id from request")
				}

				// get user content
				// - the user may have replaced the image, the request can still be declined
				content, err := ctx.Core().Database().GetUserContent(ctx.Ctx(), contentID)
				if err != nil && (action == actionApprove || !database.IsNotFound(err)) {
					return ctx.Reply().Hint("no action was performed").Send("Failed to get the submitted content")
				}

				_, setting, ok := themes.FindSetting(models.UserContentType(request.ReferenceID))
				if !ok {
					return ctx.Reply().Hint("no action was performed").Send("The theme this image is for does not exist anymore")
				}

				// update the request / issue actions
				var directMessageContent string
				var publish *models.UserContent
				var restriction *models.UserRestriction
				switch action {
				default:
					return ctx.Reply().Hint("no action was performed").Send("Invalid action")
				case actionApprove:
					request.ActionStatus = models.ModerationStatusApproved

					// replace the current image
					content.Meta["moderation_request"] = request.ID
					content.Type = setting.Key()
					content.Meta["moderation_request_approved_time"] = time.Now()
					content.Meta["moderation_request_approved"] = true
					publish = &content

					directMessageContent = textApproved.key(setting.Key())

				case actionBan:
					banExpiresAt := time.Now().Add(constants.DefaultFeatureBanDuration)
					// issue a feature ban
					restriction = &models.UserRestriction{
						UserID:           request.RequestorID,
						Type:             models.RestrictionTypePartial,
						Restriction:      permissions.CreatePersonalContent.Add(permissions.UpdatePersonalContent),
						PublicReason:     "Uploading inappropriate content. This restriction cannot be appealed.",
						ModeratorComment: "moderator issued a feature ban using an action button",
						ExpiresAt:        banExpiresAt,
					}
					restriction.AddEvent(ctx.User().ID, "restriction created", "restriction issued from an image review message")
					directMessageContent = fmt.Sprintf(ctx.Localize("fancy_moderation_request_declined_and_banned_fmt"), banExpiresAt.Unix())
					request.ModeratorComment = "moderator chose to issue a feature ban"
					fallthrough
				case actionDecline:
					request.ActionStatus = models.ModerationStatusDeclined
					if directMessageContent == "" {
						directMessageContent = textDeclined.key(setting.Key())
					}
				}

				// update moderation request
				id := ctx.User().ID
				request.ModeratorID = &id
				err = ctx.Core().Database().ResolveModerationRequest(ctx.Ctx(), request, contentID, publish, restriction)
				if database.IsNotFound(err) {
					return ctx.Reply().Hint("no action was performed").Send("This moderation request was already reviewed or the image was replaced")
				}
				if err != nil {
					return ctx.Reply().Hint("no action was performed").Send("Failed to update request", err.Error())
				}

				// send a DM
				var replyHint string
				dmChan, err := ctx.CreateDMChannel(ctx.Ctx(), request.RequestorID)
				if err != nil {
					log.Err(err).Msg("failed to create a DM channel")
					replyHint = "failed to dm the user, this does not cancel the action."
				} else {
					_, err := ctx.CreateMessage(ctx.Ctx(), dmChan.ID, ctx.Reply().Text(directMessageContent))
					if err != nil {
						log.Err(err).Msg("failed to send a DM")
						replyHint = "failed to dm the user, this does not cancel the action."
					}
				}

				reply := ctx.
					Reply().
					Component(nil).
					Format("## Moderation Request (Actioned)\n*%s*\n**User:** <@%s>\n**Action:** %s\n**Moderator:** <@%s>", request.ReferenceID, request.RequestorID, action, ctx.User().ID)
				if action == actionBan {
					reply = reply.File(nil, "") // remove the attachment
				}

				_, err = ctx.UpdateMessage(ctx.Ctx(), ctx.RawInteraction().ChannelID, messageID, reply)
				if err != nil {
					return ctx.Reply().Send("Failed to update request message", err.Error())
				}

				return ctx.Reply().Hint(replyHint).Send("request actioned")
			}),
	)

}
