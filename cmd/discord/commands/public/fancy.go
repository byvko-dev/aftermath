package public

import (
	"github.com/cufee/aftermath/cmd/discord/commands"
	"github.com/cufee/aftermath/cmd/discord/commands/builder"
	"github.com/cufee/aftermath/cmd/discord/common"
	"github.com/cufee/aftermath/cmd/discord/middleware"
	"github.com/cufee/aftermath/internal/permissions"
)

func init() {
	// custom backgrounds moved to /theme customize, users still look for them here
	commands.LoadedPublic.Add(
		builder.NewCommand("fancy").
			Middleware(middleware.RequirePermissions(permissions.UseTextCommands)).
			Ephemeral().
			Handler(func(ctx common.Context) error {
				return ctx.Reply().Format("command_fancy_moved_fmt", ctx.Localize("command_theme_select_option_theme_choice_background_name")).Send()
			}),
	)
}
