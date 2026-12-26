package public

import (
	"github.com/cufee/aftermath/cmd/discord/commands"
	"github.com/cufee/aftermath/cmd/discord/commands/builder"
	"github.com/cufee/aftermath/cmd/discord/common"
	"github.com/cufee/aftermath/cmd/discord/middleware"
	"github.com/cufee/aftermath/internal/permissions"
	"github.com/cufee/aftermath/internal/stats/render/themes"
)

func init() {
	// custom backgrounds moved to the website, users still look for them here
	commands.LoadedPublic.Add(
		builder.NewCommand("fancy").
			Middleware(middleware.RequirePermissions(permissions.UseTextCommands)).
			Ephemeral().
			Handler(func(ctx common.Context) error {
				return ctx.Reply().Component(customizeButton(ctx, themes.Background)).Send("command_fancy_moved")
			}),
	)
}
