package public

import (
	"strings"

	"github.com/cufee/aftermath/cmd/discord/commands"
	"github.com/cufee/aftermath/cmd/discord/commands/builder"
	"github.com/cufee/aftermath/cmd/discord/common"
	"github.com/cufee/aftermath/cmd/discord/middleware"
	"github.com/cufee/aftermath/internal/log"
	"github.com/cufee/aftermath/internal/permissions"
)

func init() {
	commands.LoadedPublic.Add(
		builder.NewCommand("refresh_stats_from_button").
			Middleware(middleware.RequirePermissions(permissions.UseImageCommands, permissions.UseTextCommands)).
			ComponentType(func(customID string) bool {
				return strings.HasPrefix(customID, "refresh_stats_from_button#") ||
					// legacy buttons
					strings.HasPrefix(customID, "refresh_stats_from_button_") ||
					strings.HasPrefix(customID, "session_refresh_")
			}).
			Handler(func(ctx common.Context) error {
				data, ok := ctx.ComponentData()
				if !ok {
					log.Error().Msg("failed to get component data on interaction command")
					return ctx.Reply().IsError(common.UserError).Send("stats_refresh_interaction_error_expired")
				}
				interactionID := strings.TrimPrefix(data.CustomID, "refresh_stats_from_button#")
				if interactionID == "" {
					log.Error().Str("id", data.CustomID).Msg("failed to get interaction id from custom id")
					return ctx.Reply().IsError(common.UserError).Send("stats_refresh_interaction_error_expired")
				}

				interaction, err := ctx.Core().Database().GetDiscordInteraction(ctx.Ctx(), interactionID)
				if err != nil {
					return ctx.Reply().IsError(common.UserError).Send("stats_refresh_interaction_error_expired")
				}

				opts, err := statsOptionsFromInteraction(interaction)
				if err != nil {
					log.Warn().Err(err).Msg("failed to decode stats options for a refresh button")
					return ctx.Reply().IsError(common.UserError).Send("stats_refresh_interaction_error_expired")
				}

				return opts.sendImage(ctx, interaction.EventID, "")
			}),
	)
}
