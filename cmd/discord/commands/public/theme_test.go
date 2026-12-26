package public

import (
	"testing"

	"github.com/cufee/aftermath/cmd/discord/common"
	"github.com/cufee/aftermath/internal/stats/render/themes"
	"github.com/stretchr/testify/require"
)

type localizedContext struct {
	common.Context
	names map[string]string
}

func (c localizedContext) Localize(key string) string { return c.names[key] }

func TestThemeChoices(t *testing.T) {
	ctx := localizedContext{names: map[string]string{"command_theme_select_option_theme_choice_spring2026_name": "Sakura Flutter"}}
	available := []themes.Theme{themes.Default, themes.Spring}

	for typed, want := range map[string][]any{
		"":         {themes.Default.ID, themes.Spring.ID},
		" sakura ": {themes.Spring.ID},
		"unknown":  {themes.Default.ID, themes.Spring.ID},
	} {
		var got []any
		for _, choice := range themeChoices(ctx, available, typed) {
			got = append(got, choice.Value)
		}
		require.Equal(t, want, got, typed)
	}
}
