package themes

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/cufee/aftermath/internal/database/models"
)

type testSetting string

func (s testSetting) Key() models.UserContentType { return models.UserContentType(s) }

func TestUploadLimit(t *testing.T) {
	now := time.Now()
	request := func(setting testSetting, status models.ModerationStatus, age time.Duration) models.ModerationRequest {
		return models.ModerationRequest{ReferenceID: string(setting), ActionStatus: status, CreatedAt: now.Add(-age)}
	}
	approved, submitted := models.ModerationStatusApproved, models.ModerationStatusSubmitted

	for name, tc := range map[string]struct {
		requests []models.ModerationRequest
		expected error
	}{
		"nothing yet":            {},
		"another image pending":  {requests: []models.ModerationRequest{request("other", submitted, 30*time.Hour)}, expected: ErrUploadPending},
		"another image approved": {requests: []models.ModerationRequest{request("other", approved, time.Hour)}},
		"a day ago":              {requests: []models.ModerationRequest{request("image", approved, 25*time.Hour)}},
		"latest request counts": {
			requests: []models.ModerationRequest{request("image", approved, 2*time.Hour), request("image", approved, 20*time.Hour)},
			expected: UploadTooSoonError{RetryAt: now.Add(22 * time.Hour)},
		},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.expected, uploadLimit(tc.requests, testSetting("image"), now))
		})
	}
}
