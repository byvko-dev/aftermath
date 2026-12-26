package public

import (
	"github.com/bwmarrin/discordgo"
	"github.com/cufee/aftermath/cmd/discord/common"
	"github.com/cufee/aftermath/internal/constants"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/stats/render/themes"
)

// settingText is one of the texts every image setting has.
type settingText string

const (
	textMissing  settingText = "missing"
	textApproved settingText = "approved"
	textDeclined settingText = "declined"
)

var imageSettingTexts = []settingText{textMissing, textApproved, textDeclined}

func (t settingText) key(setting models.UserContentType) string {
	return "theme_setting_" + string(setting) + "_" + string(t)
}

// themesButton opens the list of themes on the website.
func themesButton(ctx common.Context) discordgo.ActionsRow {
	return websiteButton(ctx, "/app/themes")
}

// customizeButton opens the settings of a theme on the website.
func customizeButton(ctx common.Context, theme themes.Theme) discordgo.ActionsRow {
	return websiteButton(ctx, "/app/themes/"+theme.ID)
}

func websiteButton(ctx common.Context, path string) discordgo.ActionsRow {
	return discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.Button{
		Style: discordgo.LinkButton,
		Label: ctx.Localize("buttons_customize"),
		URL:   constants.FrontendURL + path,
	}}}
}
