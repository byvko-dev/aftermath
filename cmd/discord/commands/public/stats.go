package public

import (
	"errors"
	"fmt"
	"slices"

	"github.com/cufee/aftermath/cmd/discord/commands"
	"github.com/cufee/aftermath/cmd/discord/commands/builder"
	"github.com/cufee/aftermath/cmd/discord/common"
	"github.com/cufee/aftermath/cmd/discord/middleware"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/log"
	"github.com/cufee/aftermath/internal/permissions"
	stats "github.com/cufee/aftermath/internal/stats/client/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/aftermath/internal/stats/render"
)

func init() {
	access := middleware.RequirePermissions(permissions.UseTextCommands, permissions.UseImageCommands)
	commands.LoadedPublic.Add(builder.NewCommand("stats").
		Middleware(access).
		Options(commands.CareerStatsOptions...).
		Params(builder.SetDescKey("command_career_description")).
		Handler(statsCommand))
	commands.LoadedPublic.Add(builder.NewCommand("career").
		Middleware(access).
		Options(commands.CareerStatsOptions...).
		Params(builder.SetNameKey("command_career_name"), builder.SetDescKey("command_career_description")).
		Handler(statsCommand))
	commands.LoadedPublic.Add(builder.NewCommand("session").
		Middleware(access).
		Options(commands.SessionStatsOptions...).
		Handler(statsCommand))
}

func statsCommand(ctx common.Context) error {
	opts := statsOptions{StatsOptions: commands.GetDefaultStatsOptions(ctx.Options()), RequesterID: ctx.User().ID}
	hint, valid := opts.Validate(ctx)
	if !valid {
		return ctx.Reply().IsError(common.UserError).Send(hint)
	}

	switch {
	case opts.UserID != "":
		user, err := ctx.Core().Database().GetUserByID(ctx.Ctx(), opts.UserID, database.WithConnections())
		if err != nil && !database.IsNotFound(err) {
			return ctx.Err(err, common.ApplicationError)
		}
		account, ok := user.Connection(models.ConnectionTypeWargaming, nil, new(true))
		if !ok {
			return ctx.Reply().IsError(common.UserError).Send("stats_error_connection_not_found_vague")
		}
		opts.AccountID = account.ReferenceID

	case opts.AccountID != "":
		// The account was selected from autocomplete.

	case opts.NicknameSearch != "":
		accounts, err := accountsFromBadInput(ctx.Ctx(), ctx.Core().Fetch(), opts.NicknameSearch)
		if err != nil && !errors.Is(err, fetch.ErrAccountNotFound) {
			return ctx.Err(err, common.ApplicationError)
		}
		if len(accounts) == 0 {
			return ctx.Reply().IsError(common.UserError).Send("stats_account_not_found")
		}
		if slices.ContainsFunc(accounts, func(a fetch.AccountWithRealm) bool { return a.Realm != accounts[0].Realm }) {
			reply, err := realmSelectButtons(ctx, ctx.ID(), opts, accounts)
			if err != nil {
				return ctx.Err(err, common.ApplicationError)
			}
			return reply.Send()
		}
		hint = "stats_bad_nickname_input_hint"
		opts.AccountID = fmt.Sprint(accounts[0].ID)

	default:
		account, ok := ctx.User().Connection(models.ConnectionTypeWargaming, nil, new(true))
		if !ok {
			if ctx.ID() == "session" {
				return ctx.Reply().Send("command_session_help_message")
			}
			return ctx.Reply().Send("command_career_help_message")
		}
		opts.AccountID = account.ReferenceID
	}
	return opts.sendImage(ctx, ctx.ID(), hint)
}

func (o statsOptions) sendImage(ctx common.Context, command, hint string) error {
	client := ctx.Core().Stats(ctx.Locale())
	opts := o.requestOptions(ctx)
	var image render.Image
	var meta stats.Metadata
	var err error
	switch command {
	case "career", "stats":
		image, meta, err = client.PeriodImage(ctx.Ctx(), o.AccountID, o.PeriodStart, opts...)
	case "session":
		image, meta, err = client.SessionImage(ctx.Ctx(), o.AccountID, o.PeriodStart, opts...)
		if errors.Is(err, stats.ErrAccountNotTracked) || (errors.Is(err, fetch.ErrSessionNotFound) && o.Days < 1) {
			return ctx.Reply().IsError(common.UserError).Send("session_error_account_was_not_tracked")
		}
		if errors.Is(err, fetch.ErrSessionNotFound) {
			return ctx.Reply().IsError(common.UserError).Send("session_error_no_session_for_period")
		}
	default:
		log.Error().Str("command", command).Msg("unexpected stats command")
		return ctx.Reply().IsError(common.UserError).Send("stats_refresh_interaction_error_expired")
	}
	if err != nil {
		return ctx.Err(err, common.ApplicationError)
	}
	if meta.HighlightedTheme && hint == "" {
		hint = "theme_highlighted_hint"
	}
	buttons, err := o.actionRow(ctx, command)
	if err != nil {
		log.Err(err).Str("interactionId", ctx.InteractionID()).Str("command", command).Msg("failed to save stats buttons")
	}
	reply := ctx.Reply().WithAds().Hint(hint).File(image.Data, command+"_command_by_aftermath."+image.Ext).Component(buttons)
	if ctx.User().HasPermission(permissions.UseDebugFeatures) {
		reply = reply.Text("```")
		for name, duration := range meta.Timings {
			reply = reply.Text(fmt.Sprintf("%s: %v", name, duration.Milliseconds()))
		}
		reply = reply.Text("```")
	}
	return reply.Send()
}
