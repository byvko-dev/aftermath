package public

import (
	"errors"
	"strings"

	"github.com/bwmarrin/discordgo"
	"github.com/cufee/aftermath/cmd/discord/commands"
	"github.com/cufee/aftermath/cmd/discord/commands/builder"
	"github.com/cufee/aftermath/cmd/discord/common"
	"github.com/cufee/aftermath/cmd/discord/middleware"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/permissions"
	"github.com/cufee/aftermath/internal/products"
	"github.com/cufee/aftermath/internal/stats/render/themes"
)

func buildThemeChoices() []builder.OptionChoice {
	var choices []builder.OptionChoice
	for _, theme := range themes.All {
		choices = append(choices, builder.NewChoice(theme.ID, theme.ID))
	}
	return choices
}

func themeListString(ctx common.Context, currentID string) string {
	var lines []string
	for _, theme := range themes.All {
		name := ctx.Localize("command_theme_select_option_theme_choice_" + theme.ID + "_name")
		if name == "" {
			name = theme.ID
		}
		mark := "⬡ "
		if theme.ID == currentID {
			mark = "⬢ "
		}
		lines = append(lines, mark+name)
	}
	return strings.Join(lines, "\n")
}

func init() {
	commands.LoadedPublic.Add(
		builder.NewCommand("theme").
			Middleware(middleware.RequirePermissions(permissions.UseTextCommands)).
			Ephemeral().
			Params(builder.SetNameKey("command_theme_name"), builder.SetDescKey("command_theme_description")).
			Options(
				builder.NewOption("select", discordgo.ApplicationCommandOptionSubCommand).
					Params(builder.SetNameKey("command_theme_option_select_name"), builder.SetDescKey("command_theme_option_select_description")).
					Options(
						builder.NewOption("theme", discordgo.ApplicationCommandOptionString).
							Choices(buildThemeChoices()...).
							Required(),
					),
				builder.NewOption("clear", discordgo.ApplicationCommandOptionSubCommand).
					Params(builder.SetNameKey("command_theme_option_clear_name"), builder.SetDescKey("command_theme_option_clear_description")),
			).
			Handler(func(ctx common.Context) error {
				subcommand, subOptions, _ := ctx.Options().Subcommand()
				db, userID := ctx.Core().Database(), ctx.User().ID
				switch subcommand {
				case "clear":
					if err := db.SetUserTheme(ctx.Ctx(), userID, nil); err != nil {
						return ctx.Err(err, common.ApplicationError)
					}
					return ctx.Reply().Format("command_theme_current_fmt", themeListString(ctx, "")).Send()

				case "select":
					selected, _ := common.GetOption[string](subOptions, "theme")
					theme, ok := themes.Get(selected)
					if !ok {
						return ctx.Reply().IsError(common.UserError).Send("command_theme_not_found")
					}

					hint, err := theme.Set(ctx.Ctx(), db, userID)
					if errors.Is(err, themes.ErrLocked) {
						reply := ctx.Reply().IsError(common.UserError)
						if product, ok := products.Get(theme.ProductID); ok && product.DiscordSKU != "" {
							button := common.PremiumButton{SKUID: product.DiscordSKU}
							reply = reply.Component(discordgo.ActionsRow{Components: []discordgo.MessageComponent{button}})
						}
						return reply.Send("command_theme_locked")
					}
					if err != nil {
						return ctx.Err(err, common.ApplicationError)
					}
					reply := ctx.Reply().Format("command_theme_current_fmt", themeListString(ctx, theme.ID)).Hint(hint)
					if theme.ProductID != "" {
						if _, verified := ctx.User().Connection(models.ConnectionTypeWargaming, new(true), nil); !verified {
							reply = reply.Text("command_theme_verify_account")
						}
					}
					return reply.Send()
				default:
					return ctx.Reply().IsError(common.UserError).Send("command_theme_not_found")
				}
			}),
	)
}
