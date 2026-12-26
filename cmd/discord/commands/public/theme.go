package public

import (
	"cmp"
	"errors"
	"slices"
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

// Options of /theme.
const (
	optionTheme = "theme"
	optionFile  = "file"
	optionLink  = "link"
)

func themeName(ctx common.Context, theme themes.Theme) string {
	return cmp.Or(ctx.Localize("command_theme_select_option_theme_choice_"+theme.ID+"_name"), theme.ID)
}

func themeListString(ctx common.Context, available []themes.Theme, currentID string) string {
	var lines []string
	for _, theme := range available {
		mark := "⬡ "
		if theme.ID == currentID {
			mark = "⬢ "
		}
		lines = append(lines, mark+themeName(ctx, theme))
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
						builder.NewOption(optionTheme, discordgo.ApplicationCommandOptionString).
							Autocomplete(). // the choices depend on the user
							Required(),
					),
				builder.NewOption("customize", discordgo.ApplicationCommandOptionSubCommand).
					Params(builder.SetNameKey("command_theme_option_customize_name"), builder.SetDescKey("command_theme_option_customize_description")).
					Options(
						builder.NewOption(optionTheme, discordgo.ApplicationCommandOptionString).
							Autocomplete().
							Required(),
						builder.NewOption(optionFile, discordgo.ApplicationCommandOptionAttachment),
						builder.NewOption(optionLink, discordgo.ApplicationCommandOptionString),
					),
				builder.NewOption("clear", discordgo.ApplicationCommandOptionSubCommand).
					Params(builder.SetNameKey("command_theme_option_clear_name"), builder.SetDescKey("command_theme_option_clear_description")),
			).
			Handler(func(ctx common.Context) error {
				subcommand, _, _ := ctx.Options().Subcommand()
				db, userID := ctx.Core().Database(), ctx.User().ID
				available, err := themes.Available(ctx.Ctx(), db, userID)
				if err != nil {
					return ctx.Err(err, common.ApplicationError)
				}

				switch subcommand {
				case "clear":
					if err := db.SetUserTheme(ctx.Ctx(), userID, nil); err != nil {
						return ctx.Err(err, common.ApplicationError)
					}
					return ctx.Reply().Format("command_theme_current_fmt", themeListString(ctx, available, "")).Send()

				case "customize":
					theme, ok := pickedTheme(ctx, available)
					if !ok {
						return ctx.Reply().IsError(common.UserError).Send("command_theme_not_found")
					}
					if ok, err := requireTheme(ctx, theme); !ok {
						return err
					}
					return customizeTheme(ctx, theme)

				case "select":
					theme, ok := pickedTheme(ctx, available)
					if !ok {
						return ctx.Reply().IsError(common.UserError).Send("command_theme_not_found")
					}
					if ok, err := requireTheme(ctx, theme); !ok {
						return err
					}
					missing, err := theme.Set(ctx.Ctx(), db, userID)
					if err != nil {
						return ctx.Err(err, common.ApplicationError)
					}
					var hint string
					if missing != nil {
						hint = textMissing.key(missing.Key())
					} else if len(theme.Settings()) > 0 {
						hint = "command_theme_customize_hint"
					}
					reply := ctx.Reply().Format("command_theme_current_fmt", themeListString(ctx, available, theme.ID)).Hint(hint)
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

	commands.LoadedPublic.Add(
		builder.NewCommand("autocomplete_theme").
			ComponentType(func(s string) bool {
				return s == "autocomplete_theme_select_theme" || s == "autocomplete_theme_customize_theme"
			}).
			Handler(func(ctx common.Context) error {
				available, err := themes.Available(ctx.Ctx(), ctx.Core().Database(), ctx.User().ID)
				if err != nil {
					return ctx.Err(err, common.ApplicationError)
				}
				typed, _ := ctx.Options().Value(optionTheme).(string)
				return ctx.Reply().Choices(themeChoices(ctx, available, typed)...).Send()
			}),
	)
}

// pickedTheme accepts names as well, users can send what they typed without picking a suggestion.
func pickedTheme(ctx common.Context, available []themes.Theme) (themes.Theme, bool) {
	picked, _ := ctx.Options().Value(optionTheme).(string)
	i := slices.IndexFunc(available, func(t themes.Theme) bool {
		return t.ID == picked || strings.EqualFold(themeName(ctx, t), strings.TrimSpace(picked))
	})
	if i < 0 {
		return themes.Theme{}, false
	}
	return available[i], true
}

// requireTheme replies when the user does not own a theme.
func requireTheme(ctx common.Context, theme themes.Theme) (bool, error) {
	err := theme.CheckAccess(ctx.Ctx(), ctx.Core().Database(), ctx.User().ID)
	if err == nil {
		return true, nil
	}
	if !errors.Is(err, themes.ErrLocked) {
		return false, ctx.Err(err, common.ApplicationError)
	}
	reply := ctx.Reply().IsError(common.UserError)
	if product, ok := products.Get(theme.ProductID); ok && product.DiscordSKU != "" {
		button := common.PremiumButton{SKUID: product.DiscordSKU}
		reply = reply.Component(discordgo.ActionsRow{Components: []discordgo.MessageComponent{button}})
	}
	return false, reply.Send("command_theme_locked")
}

// themeChoices returns the themes that match what the user typed, or all of them when nothing does.
func themeChoices(ctx common.Context, available []themes.Theme, typed string) []*discordgo.ApplicationCommandOptionChoice {
	typed = strings.ToLower(strings.TrimSpace(typed))
	var all, matching []*discordgo.ApplicationCommandOptionChoice
	for _, theme := range available {
		choice := &discordgo.ApplicationCommandOptionChoice{Name: themeName(ctx, theme), Value: theme.ID}
		all = append(all, choice)
		if strings.Contains(strings.ToLower(choice.Name), typed) {
			matching = append(matching, choice)
		}
	}
	if len(matching) == 0 {
		return all
	}
	return matching
}
