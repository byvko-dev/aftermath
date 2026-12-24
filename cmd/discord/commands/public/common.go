package public

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bwmarrin/discordgo"
	"github.com/cufee/aftermath/cmd/discord/commands"
	"github.com/cufee/aftermath/cmd/discord/common"
	"github.com/cufee/aftermath/cmd/discord/emoji"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/external/wargaming"
	"github.com/cufee/aftermath/internal/glossary"
	"github.com/cufee/aftermath/internal/json"
	stats "github.com/cufee/aftermath/internal/stats/client/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/am-wg-proxy-next/v2/types"
)

type statsOptions struct {
	commands.StatsOptions
	// Keep the original requester when another user clicks a stats button.
	RequesterID string
}

func (o statsOptions) requestOptions(ctx common.Context) []stats.RequestOption {
	opts := []stats.RequestOption{stats.WithWN8(), stats.WithRequester(o.RequesterID)}
	if o.TankID != "" {
		opts = append(opts, stats.WithVehicleIDs(o.TankID))
	}
	if o.TankTier > 0 && o.TankTier <= 10 {
		if ids, ok := glossary.TierVehicleIDs(o.TankTier); ok {
			opts = append(opts, stats.WithVehicleIDs(ids...), stats.WithFooterText(ctx.Localize(fmt.Sprintf("common_label_tier_%d", o.TankTier))))
		}
	}
	return opts
}

func statsOptionsFromInteraction(data models.DiscordInteraction) (statsOptions, error) {
	if data.Type != models.InteractionTypeComponent || data.Meta == nil || data.Meta["stats_options"] == nil {
		return statsOptions{}, errors.New("interaction contains no stats options")
	}

	raw, ok := data.Meta["stats_options"].(string)
	if !ok {
		return statsOptions{}, errors.New("invalid stats options data type")
	}

	var o statsOptions
	if err := json.Unmarshal([]byte(raw), &o); err != nil {
		return statsOptions{}, err
	}
	if o.RequesterID == "" {
		o.RequesterID = data.UserID // buttons saved before RequesterID was added
	}
	return o, nil
}

func (o statsOptions) interactionButton(ctx common.Context, eventID string, result string) (models.DiscordInteraction, error) {
	encoded, err := json.Marshal(o)
	if err != nil {
		return models.DiscordInteraction{}, err
	}

	interaction := models.DiscordInteraction{
		Result:    result,
		EventID:   eventID,
		Locale:    ctx.Locale(),
		UserID:    ctx.User().ID,
		GuildID:   ctx.RawInteraction().GuildID,
		ChannelID: ctx.RawInteraction().ChannelID,
		MessageID: "not-available",
		Type:      models.InteractionTypeComponent,
		Meta:      map[string]any{"stats_options": string(encoded)},
	}
	if ctx.RawInteraction().Message != nil {
		interaction.MessageID = ctx.RawInteraction().Message.ID
	}

	return ctx.Core().Database().CreateDiscordInteraction(ctx.Ctx(), interaction)
}

func (o statsOptions) actionRow(ctx common.Context, command string) (discordgo.MessageComponent, error) {
	refresh, err := o.interactionButton(ctx, command, "generated-refresh-button")
	if err != nil {
		return nil, err
	}
	row := discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		discordgo.Button{Style: discordgo.SecondaryButton, Emoji: emoji.Refresh(), CustomID: "refresh_stats_from_button#" + refresh.ID},
	}}

	other := "session"
	if command == "session" {
		other = "career"
	}
	button, err := o.interactionButton(ctx, other, "generated-"+other+"-button")
	if err != nil {
		return row, err
	}
	label := ctx.Localize("command_" + other + "_name")
	r, size := utf8.DecodeRuneInString(label)
	row.Components = append(row.Components, discordgo.Button{
		Style:    discordgo.SecondaryButton,
		Label:    string(unicode.ToUpper(r)) + label[size:],
		CustomID: "refresh_stats_from_button#" + button.ID,
	})
	return row, nil
}

var validNicknameSeparatorChars = []string{"!", "@", "#", "$", "%", "^", "&", "*", "-", "=", "+"}
var validFuzzyServers = map[string]types.Realm{
	"na":            types.RealmNorthAmerica,
	"north america": types.RealmNorthAmerica,
	"north-america": types.RealmNorthAmerica,
	"northamerica":  types.RealmNorthAmerica,
	"america":       types.RealmNorthAmerica,
	"com":           types.RealmNorthAmerica,
	"eu":            types.RealmEurope,
	"europe":        types.RealmEurope,
	"as":            types.RealmAsia,
	"asia":          types.RealmAsia,
}

func accountsFromBadInput(ctx context.Context, client fetch.Client, input string) ([]fetch.AccountWithRealm, error) {
	// input is most likely a valid account nickname
	if wargaming.ValidatePlayerNickname(input) {
		return client.BroadSearch(ctx, input, 2)
	}

	// input contained some extra characters that cannot possibly be in a player name
	for _, sep := range validNicknameSeparatorChars {
		split := strings.Split(input, sep)
		if len(split) != 2 {
			continue
		}

		for value, realm := range validFuzzyServers {
			var search string
			if strings.ToLower(split[0]) == value {
				search = split[1]
			}
			if strings.ToLower(split[1]) == value {
				search = split[0]
			}

			if search == "" {
				continue
			}
			if !wargaming.ValidatePlayerNickname(search) {
				return nil, nil // nothing found
			}

			account, err := client.Search(ctx, search, realm, 3)
			if err != nil && errors.Is(err, fetch.ErrAccountNotFound) {
				return nil, err
			}
			if account.ID == 0 {
				return nil, nil // nothing found
			}
			return []fetch.AccountWithRealm{{Account: account, Realm: realm}}, nil
		}
	}

	return nil, nil
}

func realmSelectButtons(ctx common.Context, id string, options statsOptions, accounts []fetch.AccountWithRealm) (common.Reply, error) {
	realmAccounts := make(map[string]fetch.AccountWithRealm)
	for _, a := range accounts {
		if _, ok := realmAccounts[a.Realm.String()]; !ok {
			realmAccounts[a.Realm.String()] = a
		}
	}

	var message = []string{ctx.Localize("stats_multiple_accounts_found")}
	row := discordgo.ActionsRow{}
	for _, a := range realmAccounts {
		message = append(message, fmt.Sprintf("**[%s]** %s", a.Realm, a.Nickname))

		options.AccountID, options.Realm = fmt.Sprint(a.ID), a.Realm
		interaction, err := options.interactionButton(ctx, id, "generated-realm-select-button")
		if err != nil {
			return ctx.Reply(), err
		}

		row.Components = append(row.Components, discordgo.Button{
			Label:    a.Realm.String(),
			Style:    discordgo.SecondaryButton,
			CustomID: "refresh_stats_from_button#" + interaction.ID,
		})
	}
	return ctx.Reply().Hint("stats_bad_nickname_input_hint").Component(row).Text(strings.Join(message, "\n")), nil
}
