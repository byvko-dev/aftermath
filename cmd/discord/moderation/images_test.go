package moderation

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"slices"
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/cufee/aftermath/cmd/discord/rest"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/stats/render/themes"
	"github.com/stretchr/testify/require"
)

type testDatabase struct {
	database.Client
	upload   models.UserContent
	requests []models.ModerationRequest
}

func (db *testDatabase) GetUserContent(_ context.Context, id string) (models.UserContent, error) {
	if id != db.upload.ID {
		return models.UserContent{}, database.ErrNotFound
	}
	return db.upload, nil
}

func (db *testDatabase) FindUserModerationRequests(_ context.Context, _ string, _ []string, status []models.ModerationStatus, _ time.Time) ([]models.ModerationRequest, error) {
	var found []models.ModerationRequest
	for _, request := range db.requests {
		if slices.Contains(status, request.ActionStatus) {
			found = append(found, request)
		}
	}
	return found, nil
}

func (db *testDatabase) CreateModerationRequest(_ context.Context, request models.ModerationRequest) (models.ModerationRequest, error) {
	request.ID, request.CreatedAt = "request", time.Now()
	db.requests = append(db.requests, request)
	return request, nil
}

func (db *testDatabase) UpdateModerationRequest(_ context.Context, request models.ModerationRequest) (models.ModerationRequest, error) {
	db.requests[len(db.requests)-1] = request
	return request, nil
}

type testMessenger struct {
	err   error
	sent  []discordgo.MessageSend
	files []rest.File
}

func (m *testMessenger) CreateMessage(_ context.Context, _ string, data discordgo.MessageSend, files []rest.File) (discordgo.Message, error) {
	if m.err == nil {
		m.sent, m.files = append(m.sent, data), append(m.files, files...)
	}
	return discordgo.Message{}, m.err
}

func TestSubmitImage(t *testing.T) {
	var file bytes.Buffer
	require.NoError(t, png.Encode(&file, image.NewNRGBA(image.Rect(0, 0, 8, 8))))
	setting := themes.Background.Settings()[0].(themes.ImageSetting)
	db := &testDatabase{upload: models.UserContent{ID: "upload", UserID: "user", Type: models.UserContentTypeInModeration, Value: file.Bytes()}}
	discord := &testMessenger{err: errors.New("discord is down")}
	submit := func(userID, uploadID string) error {
		_, err := SubmitImage(t.Context(), db, discord, userID, setting, uploadID, "a test")
		return err
	}

	require.True(t, database.IsNotFound(submit("someone else", "upload")))
	require.True(t, database.IsNotFound(submit("user", "replaced")))
	require.Empty(t, db.requests)

	// nobody would review it, so the user can try again
	require.ErrorIs(t, submit("user", "upload"), discord.err)
	require.Equal(t, models.ModerationStatusExpired, db.requests[0].ActionStatus)

	discord.err = nil
	require.NoError(t, submit("user", "upload"))
	require.Len(t, discord.sent, 1)
	require.Len(t, discord.files, 1)
	require.Equal(t, "upload", ContentID(db.requests[1]))
	require.Equal(t, string(setting.Key()), db.requests[1].ReferenceID)
	buttons := discord.sent[0].Components[0].(discordgo.ActionsRow).Components
	require.True(t, ApproveImageID.Matches(buttons[0].(discordgo.Button).CustomID))

	require.ErrorIs(t, submit("user", "upload"), themes.ErrUploadPending)
	require.Len(t, discord.sent, 1)
}
