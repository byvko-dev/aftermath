// Package moderation asks moderators to review what users upload.
package moderation

import (
	"bytes"
	"context"
	"fmt"

	"github.com/bwmarrin/discordgo"
	"github.com/cufee/aftermath/cmd/discord/common"
	"github.com/cufee/aftermath/cmd/discord/rest"
	"github.com/cufee/aftermath/internal/constants"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/log"
	"github.com/cufee/aftermath/internal/logic"
	"github.com/cufee/aftermath/internal/stats/render/themes"
	"github.com/nao1215/imaging"
)

// Buttons of a review. The argument is the id of the moderation request.
const (
	ApproveImageID common.ComponentID = "moderation_image_approve_button"
	DeclineImageID common.ComponentID = "moderation_image_decline_button"
	BanUploaderID  common.ComponentID = "moderation_image_feature_ban_button"
)

// contentID is where a request keeps the id of the submitted content.
const contentID = "content"

// ContentID returns the id of the content a request is about.
func ContentID(request models.ModerationRequest) string {
	id, _ := request.Data[contentID].(string)
	return id
}

type Messenger interface {
	CreateMessage(ctx context.Context, channelID string, data discordgo.MessageSend, files []rest.File) (discordgo.Message, error)
}

// SubmitImage asks moderators to review an upload for a theme setting. The origin tells them where it was submitted.
// It returns the errors of themes.CheckUpload, and a not found error when the upload was replaced.
func SubmitImage(ctx context.Context, db database.Client, discord Messenger, userID string, setting themes.ImageSetting, uploadID, origin string) (models.ModerationRequest, error) {
	if err := themes.CheckUpload(ctx, db, userID, setting); err != nil {
		return models.ModerationRequest{}, err
	}
	upload, err := themes.GetUpload(ctx, db, userID, uploadID)
	if err != nil {
		return models.ModerationRequest{}, err
	}
	img, err := logic.UserContentToImage(upload)
	if err != nil {
		return models.ModerationRequest{}, err
	}
	var file bytes.Buffer
	if err := imaging.Encode(&file, imaging.Fit(img, 1000, 1000, imaging.Lanczos), imaging.PNG); err != nil {
		return models.ModerationRequest{}, err
	}

	request, err := db.CreateModerationRequest(ctx, models.ModerationRequest{
		RequestorID:    userID,
		ReferenceID:    string(setting.Key()),
		RequestContext: "image submitted from " + origin,
		ActionStatus:   models.ModerationStatusSubmitted,
		Data:           map[string]any{contentID: upload.ID},
	})
	if err != nil {
		return models.ModerationRequest{}, err
	}
	_, err = discord.CreateMessage(ctx, constants.DiscordContentModerationChannelID, imageReview(request), []rest.File{{Data: file.Bytes(), Name: request.ReferenceID + ".png"}})
	if err != nil {
		// nobody will review it, the user should be able to try again
		request.ActionStatus = models.ModerationStatusExpired
		if _, err := db.UpdateModerationRequest(context.WithoutCancel(ctx), request); err != nil {
			log.Err(err).Str("request", request.ID).Msg("failed to expire a moderation request")
		}
		return models.ModerationRequest{}, fmt.Errorf("failed to send an image to moderators: %w", err)
	}
	return request, nil
}

func imageReview(request models.ModerationRequest) discordgo.MessageSend {
	return discordgo.MessageSend{
		Content: fmt.Sprintf("## New Moderation Request\n### *%s*\n**ID**: `%s`\n**User:** <@%s>\nPlease review the attached image and use the buttons below to take an action.\n- We should not allow any kind of NSFW or suggestive content - this includes an intent. If there is something ever remotely sus, decline it.\n- Some users will upload NSFW content or attempt to scribble over the image to bypass the filer. In such cases, we should issue a permanent feature ban.\n*A feature ban will disable all content uploading features of the user for %s.*",
			request.ReferenceID, request.ID, request.RequestorID, constants.DefaultFeatureBanDuration.String()),
		Components: []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Style: discordgo.SuccessButton, Label: "Approved", CustomID: ApproveImageID.With(request.ID)},
			discordgo.Button{Style: discordgo.PrimaryButton, Label: "Decline", CustomID: DeclineImageID.With(request.ID)},
			discordgo.Button{Style: discordgo.DangerButton, Label: "Feature Ban", CustomID: BanUploaderID.With(request.ID)},
		}}},
	}
}
