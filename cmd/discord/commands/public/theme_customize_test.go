package public

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/cufee/aftermath/cmd/discord/commands"
	"github.com/cufee/aftermath/cmd/discord/commands/builder"
	"github.com/cufee/aftermath/internal/localization"
	"github.com/cufee/aftermath/internal/stats/render/themes"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/language"
)

// A new theme or setting needs its texts in every language.
func TestSettingTexts(t *testing.T) {
	require.NoError(t, localization.LoadAssets(os.DirFS("../../../../static/localization"), "."))
	all := []themes.Theme{themes.Winter("http://render")}
	for _, theme := range append(all, themes.All...) {
		for _, setting := range theme.Settings() {
			if _, ok := setting.(themes.ImageSetting); !ok {
				continue
			}
			for _, locale := range []language.Tag{language.English, language.Polish, language.BrazilianPortuguese} {
				localize, err := localization.NewPrinter("discord", locale)
				require.NoError(t, err)
				for _, text := range imageSettingTexts {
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
