package public

import (
	"testing"

	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/json"
	stats "github.com/cufee/aftermath/internal/stats/client/common"
	"github.com/stretchr/testify/require"
)

func TestStatsRefreshKeepsOriginalRequester(t *testing.T) {
	interaction := models.DiscordInteraction{
		Type:   models.InteractionTypeComponent,
		UserID: "original",
		Meta:   map[string]any{"stats_options": `{"AccountID":"123","TankID":"42","ThemeID":"removed"}`},
	}
	// A legacy button only has the original requester on the interaction.
	opts, err := statsOptionsFromInteraction(interaction)
	require.NoError(t, err)
	require.Equal(t, "original", opts.RequesterID)

	raw, err := json.Marshal(opts)
	require.NoError(t, err)
	interaction.UserID = "another"
	interaction.Meta["stats_options"] = string(raw)
	refreshed, err := statsOptionsFromInteraction(interaction)
	require.NoError(t, err)
	require.Equal(t, "123", refreshed.AccountID)
	req := stats.RequestOptions(refreshed.requestOptions(nil)).Options()
	require.Equal(t, "original", req.RequesterID)
	require.Equal(t, []string{"42"}, req.VehicleIDs)
}
