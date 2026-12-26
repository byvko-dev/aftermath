package themes

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
)

// ErrUploadPending means that a moderator did not review the last image of the user yet.
var ErrUploadPending = errors.New("user already has an image in review")

// UploadTooSoonError means that the user already sent an image for the same setting today.
type UploadTooSoonError struct{ RetryAt time.Time }

func (e UploadTooSoonError) Error() string {
	return fmt.Sprintf("user can upload another image at %s", e.RetryAt.Format(time.RFC3339))
}

// CheckUpload returns ErrUploadPending or an UploadTooSoonError when the user has to wait.
func CheckUpload(ctx context.Context, db database.Client, userID string, setting Setting) error {
	requests, err := db.FindUserModerationRequests(ctx, userID, nil,
		[]models.ModerationStatus{models.ModerationStatusSubmitted, models.ModerationStatusApproved, models.ModerationStatusDeclined},
		time.Now().Add(-72*time.Hour))
	if err != nil && !database.IsNotFound(err) {
		return err
	}
	return uploadLimit(requests, setting, time.Now())
}

// uploadLimit allows one image in review, a new upload replaces the submitted one, and one request a day for each setting.
func uploadLimit(requests []models.ModerationRequest, setting Setting, now time.Time) error {
	var retryAt time.Time
	for _, request := range requests {
		if request.ActionStatus == models.ModerationStatusSubmitted {
			return ErrUploadPending
		}
		next := request.CreatedAt.Add(24 * time.Hour)
		if request.ReferenceID == string(setting.Key()) && next.After(now) && next.After(retryAt) {
			retryAt = next
		}
	}
	if !retryAt.IsZero() {
		return UploadTooSoonError{RetryAt: retryAt}
	}
	return nil
}

// SaveUpload keeps a prepared image until the user submits it for review.
// Each upload gets a new id, a moderator should only approve the image they were shown.
func SaveUpload(ctx context.Context, db database.Client, userID string, value []byte) (id string, err error) {
	upload, err := db.ReplaceUserContent(ctx, models.UserContent{
		Type:        models.UserContentTypeInModeration,
		UserID:      userID,
		ReferenceID: userID,
		Value:       value,
	})
	return upload.ID, err
}

// GetUpload returns a not found error for uploads of other users and the ones that were replaced since.
func GetUpload(ctx context.Context, db database.Client, userID, id string) (models.UserContent, error) {
	upload, err := db.GetUserContent(ctx, id)
	if err != nil {
		return models.UserContent{}, err
	}
	if upload.UserID != userID || upload.Type != models.UserContentTypeInModeration {
		return models.UserContent{}, database.ErrNotFound
	}
	return upload, nil
}
