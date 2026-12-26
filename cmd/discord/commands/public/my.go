package public

import (
	"strings"

	"github.com/bwmarrin/discordgo"
	"github.com/cufee/aftermath/cmd/discord/commands"
	"github.com/cufee/aftermath/cmd/discord/commands/builder"
	"github.com/cufee/aftermath/cmd/discord/common"
	"github.com/cufee/aftermath/cmd/discord/middleware"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/permissions"
)

func init() {
	commands.LoadedPublic.Add(
		builder.NewCommand("my").
			Middleware(middleware.RequirePermissions(permissions.UseTextCommands, permissions.UseImageCommands)).
			Params(builder.SetNameKey("command_my_name"), builder.SetDescKey("command_my_description")).
			Options(
				builder.NewOption("career", discordgo.ApplicationCommandOptionSubCommand).
					Params(builder.SetNameKey("command_my_career_name"), builder.SetDescKey("command_my_career_description")).
					Options(
						commands.DaysOption,
						commands.VehicleOption,
						builder.NewOption("account", discordgo.ApplicationCommandOptionString).
							Params(builder.SetNameKey("command_option_my_account_name"), builder.SetDescKey("command_option_my_account_description")).
							Autocomplete(),
					),
				builder.NewOption("session", discordgo.ApplicationCommandOptionSubCommand).
					Params(builder.SetNameKey("command_my_session_name"), builder.SetDescKey("command_my_session_description")).
					Options(
						commands.DaysOption,
						commands.VehicleOption,
						builder.NewOption("account", discordgo.ApplicationCommandOptionString).
							Params(builder.SetNameKey("command_option_my_account_name"), builder.SetDescKey("command_option_my_account_description")).
							Autocomplete(),
					),
			).
			Handler(func(ctx common.Context) error {
				subcommand, subOptions, _ := ctx.Options().Subcommand()
				opts := statsOptions{StatsOptions: commands.GetDefaultStatsOptions(subOptions), RequesterID: ctx.User().ID}
				value, _ := subOptions.Value("account").(string)
				parts := strings.Split(value, "#")
				if len(parts) == 4 && parts[0] == "valid" {
					opts.AccountID = parts[1]
				} else {
					defaultAccount, hasDefaultAccount := ctx.User().Connection(models.ConnectionTypeWargaming, nil, new(true))
					if !hasDefaultAccount {
						return ctx.Reply().IsError(common.UserError).Send("my_error_no_account_linked")
					}
					opts.AccountID = defaultAccount.ReferenceID
				}

				return opts.sendImage(ctx, subcommand, "")
			}),
	)
}
