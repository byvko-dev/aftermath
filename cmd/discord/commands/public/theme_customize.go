package public

import (
	"slices"

	"github.com/bwmarrin/discordgo"
	"github.com/cufee/aftermath/cmd/discord/commands"
	"github.com/cufee/aftermath/cmd/discord/commands/builder"
	"github.com/cufee/aftermath/cmd/discord/common"
	"github.com/cufee/aftermath/cmd/discord/middleware"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/permissions"
	"github.com/cufee/aftermath/internal/stats/render/themes"
)

// The first argument is the key of a setting.
const (
	chooseSettingID common.ComponentID = "theme_setting_choose"
	removeSettingID common.ComponentID = "theme_setting_remove"
	submitSettingID common.ComponentID = "theme_setting_submit" // the second one is the uploaded content
)

// settingText is one of the texts every setting of a kind has.
type settingText string

const (
	textPlaceholder settingText = "placeholder"
	textSavedFormat settingText = "saved_fmt"

	textMissing       settingText = "missing"
	textCurrent       settingText = "current"
	textPreview       settingText = "preview"
	textPreviewHint   settingText = "preview_hint"
	textTimeoutFormat settingText = "timeout_fmt"
	textApproved      settingText = "approved"
	textDeclined      settingText = "declined"
	textRemove        settingText = "remove"
	textRemoved       settingText = "removed"
)

var (
	choiceSettingTexts = []settingText{textPlaceholder, textSavedFormat}
	imageSettingTexts  = []settingText{textMissing, textCurrent, textPreview, textPreviewHint, textTimeoutFormat, textApproved, textDeclined, textRemove, textRemoved}
)

func (t settingText) key(setting models.UserContentType) string {
	return "theme_setting_" + string(setting) + "_" + string(t)
}

func customizeTheme(ctx common.Context, theme themes.Theme) error {
	settings := theme.Settings()
	if len(settings) == 0 {
		return ctx.Reply().Format("command_theme_customize_nothing_fmt", themeName(ctx, theme)).Send()
	}
	if url := uploadedImageURL(ctx); url != "" {
		for _, setting := range settings {
			if setting, ok := setting.(themes.ImageSetting); ok {
				return uploadSetting(ctx, theme, setting, url)
			}
		}
	}

	reply := ctx.Reply().Format("command_theme_customize_title_fmt", themeName(ctx, theme))
	for _, setting := range settings {
		var err error
		switch setting := setting.(type) {
		case themes.ChoiceSetting:
			reply, err = addChoice(ctx, reply, setting)
		case themes.ImageSetting:
			reply, err = addImage(ctx, reply, setting)
		}
		if err != nil {
			return ctx.Err(err, common.ApplicationError)
		}
	}

	selected, err := ctx.Core().Database().GetUserContentByType(ctx.Ctx(), ctx.User().ID, models.UserContentTypeThemePreference)
	if err != nil && !database.IsNotFound(err) {
		return ctx.Err(err, common.ApplicationError)
	}
	if string(selected.Value) != theme.ID {
		reply = reply.Hint("command_theme_customize_not_selected")
	}
	return reply.Send()
}

func addChoice(ctx common.Context, reply common.Reply, setting themes.ChoiceSetting) (common.Reply, error) {
	current, err := ctx.Core().Database().GetUserContentByType(ctx.Ctx(), ctx.User().ID, setting.Key())
	if err != nil && !database.IsNotFound(err) {
		return reply, err
	}
	choices, err := setting.Choices(ctx.Ctx())
	if err != nil {
		return reply, err
	}
	return reply.Component(discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.SelectMenu{
		MenuType:    discordgo.StringSelectMenu,
		CustomID:    chooseSettingID.With(string(setting.Key())),
		Placeholder: ctx.Localize(textPlaceholder.key(setting.Key())),
		Options:     menuOptions(choices, string(current.Value)),
	}}}), nil
}

func menuOptions(choices []themes.Choice, current string) []discordgo.SelectMenuOption {
	const limit = 25 // of a Discord menu
	var options []discordgo.SelectMenuOption
	for _, choice := range choices[:min(len(choices), limit)] {
		options = append(options, discordgo.SelectMenuOption{Label: choice.Name, Value: choice.Value, Default: choice.Value == current})
	}
	return options
}

func addImage(ctx common.Context, reply common.Reply, setting themes.ImageSetting) (common.Reply, error) {
	exists, err := ctx.Core().Database().HasUserContent(ctx.Ctx(), ctx.User().ID, setting.Key())
	if err != nil {
		return reply, err
	}
	if !exists {
		return reply.Text(textMissing.key(setting.Key())), nil
	}
	return reply.Text(textCurrent.key(setting.Key())).Component(discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.Button{
		Style:    discordgo.SecondaryButton,
		Label:    ctx.Localize(textRemove.key(setting.Key())),
		CustomID: removeSettingID.With(string(setting.Key())),
	}}}), nil
}

// pressedSetting returns the setting a button or a menu is about.
func pressedSetting(ctx common.Context) (themes.Theme, themes.Setting, bool) {
	data, _ := ctx.ComponentData()
	return themes.FindSetting(models.UserContentType(common.ComponentArg(data.CustomID, 0)))
}

func init() {
	commands.LoadedPublic.Add(
		builder.NewCommand("theme_setting_choose_menu").
			Middleware(middleware.RequirePermissions(permissions.UseTextCommands)).
			Ephemeral().
			ComponentType(chooseSettingID.Matches).
			Handler(func(ctx common.Context) error {
				theme, setting, _ := pressedSetting(ctx)
				choiceSetting, ok := setting.(themes.ChoiceSetting)
				data, _ := ctx.ComponentData()
				if !ok || len(data.Values) != 1 {
					return ctx.Error("menu does not belong to a theme setting", common.ApplicationError)
				}
				if ok, err := requireTheme(ctx, theme); !ok {
					return err
				}

				choices, err := choiceSetting.Choices(ctx.Ctx())
				if err != nil {
					return ctx.Err(err, common.ApplicationError)
				}
				i := slices.IndexFunc(choices, func(c themes.Choice) bool { return c.Value == data.Values[0] })
				if i < 0 {
					return ctx.Error("choice does not exist", common.ApplicationError)
				}
				if err := themes.SaveValue(ctx.Ctx(), ctx.Core().Database(), ctx.User().ID, setting, []byte(choices[i].Value)); err != nil {
					return ctx.Err(err, common.ApplicationError)
				}
				return ctx.Reply().Format(textSavedFormat.key(setting.Key()), choices[i].Name).Send()
			}),
	)

	commands.LoadedPublic.Add(
		builder.NewCommand("theme_setting_remove_button").
			Middleware(middleware.RequirePermissions(permissions.UseTextCommands, permissions.RemovePersonalContent)).
			Ephemeral().
			ComponentType(removeSettingID.Matches).
			Handler(func(ctx common.Context) error {
				_, setting, ok := pressedSetting(ctx)
				if !ok {
					return ctx.Error("button does not belong to a theme setting", common.ApplicationError)
				}
				if _, err := ctx.Core().Database().DeleteUserContent(ctx.Ctx(), ctx.User().ID, setting.Key()); err != nil {
					return ctx.Err(err, common.ApplicationError)
				}
				return ctx.Reply().Send(textRemoved.key(setting.Key()))
			}),
	)
}
