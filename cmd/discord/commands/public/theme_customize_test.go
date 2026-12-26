package public

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cufee/aftermath/cmd/discord/commands"
	"github.com/cufee/aftermath/cmd/discord/commands/builder"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/localization"
	"github.com/cufee/aftermath/internal/stats/render/themes"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/language"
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
		pending  bool
		retryIn  time.Duration
	}{
		"nothing yet":            {},
		"another image pending":  {requests: []models.ModerationRequest{request("other", submitted, 30*time.Hour)}, pending: true},
		"another image approved": {requests: []models.ModerationRequest{request("other", approved, time.Hour)}},
		"a day ago":              {requests: []models.ModerationRequest{request("image", approved, 25*time.Hour)}},
		"latest request counts": {
			requests: []models.ModerationRequest{request("image", approved, 2*time.Hour), request("image", approved, 20*time.Hour)},
			retryIn:  22 * time.Hour,
		},
	} {
		t.Run(name, func(t *testing.T) {
			pending, retryAt := uploadLimit(tc.requests, testSetting("image"), now)
			require.Equal(t, tc.pending, pending)
			if tc.retryIn == 0 {
				require.Zero(t, retryAt)
			} else {
				require.Equal(t, now.Add(tc.retryIn), retryAt)
			}
		})
	}
}

// A new theme or setting needs its texts in every language.
func TestSettingTexts(t *testing.T) {
	require.NoError(t, localization.LoadAssets(os.DirFS("../../../../static/localization"), "."))
	all := []themes.Theme{themes.Winter("http://render")}
	for _, theme := range append(all, themes.All...) {
		for _, setting := range theme.Settings() {
			texts := imageSettingTexts
			if _, ok := setting.(themes.ChoiceSetting); ok {
				texts = choiceSettingTexts
			}
			for _, locale := range []language.Tag{language.English, language.Polish, language.BrazilianPortuguese} {
				localize, err := localization.NewPrinter("discord", locale)
				require.NoError(t, err)
				for _, text := range texts {
					key := text.key(setting.Key())
					require.NotEqual(t, key, localize(key), locale)
					require.NotEmpty(t, localize(key), locale)
				}
			}
		}
	}
}

// Discord shows commands and their options to everyone, also to users who cannot have a theme.
func TestPaidThemesStayHidden(t *testing.T) {
	for _, command := range commands.LoadedPublic.Compose() {
		if command.Type != builder.CommandTypeChat {
			continue
		}
		data, err := json.Marshal(command)
		require.NoError(t, err)
		for _, word := range []string{"winter", "snowstorm", "camo"} {
			require.NotContains(t, strings.ToLower(string(data)), word, command.Name)
		}
	}
}

func TestMenuOptions(t *testing.T) {
	options := menuOptions([]themes.Choice{{Value: "a", Name: "First"}, {Value: "b", Name: "Second"}}, "b")
	require.Equal(t, "First", options[0].Label)
	require.False(t, options[0].Default)
	require.Equal(t, "b", options[1].Value)
	require.True(t, options[1].Default)
	require.Len(t, menuOptions(make([]themes.Choice, 40), ""), 25)
}
