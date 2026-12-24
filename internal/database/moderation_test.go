package database

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/cufee/aftermath/internal/database/gen/public/table"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/matryer/is"
)

func TestModerationRequest(t *testing.T) {
	client := MustTestClient(t)
	is := is.New(t)

	client.db.Exec(fmt.Sprintf("DELETE FROM %s;", table.ModerationRequest.TableName()))
	defer client.db.Exec(fmt.Sprintf("DELETE FROM %s;", table.ModerationRequest.TableName()))

	user, err := client.GetOrCreateUserByID(context.Background(), "user-TestModerationRequest")
	is.NoErr(err)

	defer client.db.Exec(fmt.Sprintf("DELETE FROM %s WHERE id = '%s';", table.User.TableName(), user.ID))

	t.Run("fund user moderation request", func(t *testing.T) {
		is := is.New(t)

		localUser, err := client.GetOrCreateUserByID(context.Background(), "user-TestModerationRequest-1")
		is.NoErr(err)

		defer client.db.Exec(fmt.Sprintf("DELETE FROM %s WHERE id = '%s';", table.User.TableName(), localUser.ID))

		data1 := models.ModerationRequest{
			ReferenceID:    "ref-2",
			RequestorID:    user.ID,
			RequestContext: "context-2",
			ActionStatus:   models.ModerationStatusSubmitted,
		}
		data2 := models.ModerationRequest{
			ReferenceID:    "ref-3",
			RequestorID:    localUser.ID,
			RequestContext: "context-3",
			ActionStatus:   models.ModerationStatusSubmitted,
		}

		_, err = client.CreateModerationRequest(context.Background(), data1)
		is.NoErr(err)
		_, err = client.CreateModerationRequest(context.Background(), data2)
		is.NoErr(err)
		{
			found, err := client.FindUserModerationRequests(context.Background(), localUser.ID, nil, nil, time.Now().Add(time.Hour*-24))
			is.NoErr(err)
			is.True(len(found) == 1)
			is.True(found[0].RequestorID == localUser.ID)
		}
	})

	t.Run("create and get a moderation request", func(t *testing.T) {
		is := is.New(t)

		data := models.ModerationRequest{
			ReferenceID:    "ref-1",
			RequestorID:    user.ID,
			RequestContext: "context-1",
			ActionStatus:   models.ModerationStatusSubmitted,
		}
		inserted, err := client.CreateModerationRequest(context.Background(), data)
		is.NoErr(err)
		is.True(inserted.RequestorID == user.ID)

		{
			found, err := client.GetModerationRequest(context.Background(), inserted.ID)
			is.NoErr(err)
			is.True(found.ID == inserted.ID)
		}
		{
			found, err := client.FindUserModerationRequests(context.Background(), user.ID, nil, nil, time.Now().Add(-time.Hour))
			is.NoErr(err)
			is.True(len(found) > 0)
		}
	})
	t.Run("update a moderation request", func(t *testing.T) {
		is := is.New(t)

		data := models.ModerationRequest{
			ReferenceID:    "ref-4",
			RequestorID:    user.ID,
			RequestContext: "context-4",
			ActionStatus:   models.ModerationStatusSubmitted,
		}
		inserted, err := client.CreateModerationRequest(context.Background(), data)
		is.NoErr(err)
		is.True(inserted.RequestorID == user.ID)
		{
			inserted.ActionStatus = models.ModerationStatusDeclined
			inserted.ModeratorComment = "comment-4"
			inserted.ModeratorID = &user.ID
			updated, err := client.UpdateModerationRequest(context.Background(), inserted)
			is.NoErr(err)
			is.True(updated.ActionStatus == inserted.ActionStatus)
			is.True(updated.ActionStatus != data.ActionStatus)
			is.True(updated.ModeratorComment == inserted.ModeratorComment)
			is.True(*updated.ModeratorID == *inserted.ModeratorID)
		}
	})
	t.Run("resolve a moderation request", func(t *testing.T) {
		is := is.New(t)
		ctx := context.Background()
		defer client.db.Exec(fmt.Sprintf("DELETE FROM %s WHERE user_id = '%s';", table.UserContent.TableName(), user.ID))

		submission, err := client.ReplaceUserContent(ctx, models.UserContent{Type: models.UserContentTypeInModeration, UserID: user.ID, ReferenceID: user.ID, Value: []byte("new")})
		is.NoErr(err)
		request, err := client.CreateModerationRequest(ctx, models.ModerationRequest{ReferenceID: "ref-4", RequestorID: user.ID, ActionStatus: models.ModerationStatusSubmitted})
		is.NoErr(err)

		approved, declined := request, request
		approved.ActionStatus, approved.ModeratorID = models.ModerationStatusApproved, &user.ID
		declined.ActionStatus = models.ModerationStatusDeclined
		publish := submission
		publish.Type = models.UserContentTypePersonalBackground

		preference, err := client.ReplaceUserContent(ctx, models.UserContent{
			Type: models.UserContentTypeThemePreference, UserID: user.ID, ReferenceID: user.ID,
			Value: []byte("spring2026"), Meta: map[string]any{"setting": "keep"},
		})
		is.NoErr(err)

		// two moderators can review the same request, only the first decision is saved
		is.NoErr(client.ResolveModerationRequest(ctx, declined, submission.ID, nil, nil))
		err = client.ResolveModerationRequest(ctx, approved, submission.ID, &publish, nil)
		is.True(IsNotFound(err))
		_, err = client.GetUserContentByType(ctx, user.ID, models.UserContentTypePersonalBackground)
		is.True(IsNotFound(err))
		_, err = client.GetUserContent(ctx, submission.ID)
		is.True(IsNotFound(err))

		request, err = client.CreateModerationRequest(ctx, models.ModerationRequest{ReferenceID: "ref-5", RequestorID: user.ID, ActionStatus: models.ModerationStatusSubmitted})
		is.NoErr(err)
		request.ActionStatus, request.ModeratorID = models.ModerationStatusApproved, &user.ID
		is.True(IsNotFound(client.ResolveModerationRequest(ctx, request, submission.ID, &publish, nil))) // declined in another request
		unchanged, err := client.GetUserContent(ctx, preference.ID)
		is.NoErr(err)
		is.Equal(string(unchanged.Value), "spring2026")

		submission, err = client.ReplaceUserContent(ctx, submission)
		is.NoErr(err)
		is.NoErr(client.ResolveModerationRequest(ctx, request, submission.ID, &publish, nil))
		published, err := client.GetUserContentByType(ctx, user.ID, models.UserContentTypePersonalBackground)
		is.NoErr(err)
		is.Equal(string(published.Value), "new")
		selected, err := client.GetUserContent(ctx, preference.ID)
		is.NoErr(err)
		is.Equal(string(selected.Value), models.BackgroundThemeID)
		is.Equal(selected.Meta["setting"], "keep")

		// Choosing a different theme keeps the approved upload.
		is.NoErr(client.SetUserTheme(ctx, user.ID, new("default")))
		selected, err = client.GetUserContent(ctx, preference.ID)
		is.NoErr(err)
		is.Equal(string(selected.Value), "default")
		is.Equal(selected.Meta["setting"], "keep")
		is.NoErr(client.SetUserTheme(ctx, user.ID, nil))
		_, err = client.GetUserContentByType(ctx, user.ID, models.UserContentTypeThemePreference)
		is.True(IsNotFound(err))
		_, err = client.GetUserContent(ctx, published.ID)
		is.NoErr(err)
		saved, err := client.GetModerationRequest(ctx, request.ID)
		is.NoErr(err)
		is.Equal(saved.ActionStatus, models.ModerationStatusApproved)
		is.Equal(*saved.ModeratorID, user.ID)
	})
}
