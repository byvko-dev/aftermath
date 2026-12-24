package private

import (
	"fmt"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/cufee/aftermath/cmd/discord/commands"
	"github.com/cufee/aftermath/cmd/discord/commands/builder"
	"github.com/cufee/aftermath/cmd/discord/common"
	"github.com/cufee/aftermath/cmd/discord/middleware"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/permissions"
	"github.com/cufee/aftermath/internal/products"
)

func init() {
	var choices []builder.OptionChoice
	for _, product := range products.All() {
		choices = append(choices, builder.NewChoice(product.ID, product.ID))
	}
	productOption := builder.NewOption("product", discordgo.ApplicationCommandOptionString).Choices(choices...).Required()
	userOption := builder.NewOption("user_id", discordgo.ApplicationCommandOptionString).Required()

	commands.LoadedInternal.Add(
		builder.NewCommand("entitlements").
			Middleware(middleware.RequirePermissions(permissions.ViewUserSubscriptions)).
			Ephemeral().
			Options(
				builder.NewOption("view", discordgo.ApplicationCommandOptionSubCommand).
					Options(userOption),
				builder.NewOption("grant", discordgo.ApplicationCommandOptionSubCommand).
					Options(userOption, productOption, builder.NewOption("days", discordgo.ApplicationCommandOptionInteger).Min(1)),
				builder.NewOption("revoke", discordgo.ApplicationCommandOptionSubCommand).
					Options(userOption, productOption),
			).
			Handler(func(ctx common.Context) error {
				subcommand, subOptions, _ := ctx.Options().Subcommand()
				userID, _ := subOptions.Value("user_id").(string)
				productID, _ := subOptions.Value("product").(string)

				user, err := ctx.Core().Database().GetUserByID(ctx.Ctx(), userID)
				if err != nil {
					return ctx.Reply().IsError(common.UserError).Send("user not found: " + err.Error())
				}

				switch subcommand {
				default:
					return ctx.Error("invalid subcommand: "+subcommand, common.ApplicationError)

				case "view":
					// handled below

				case "grant":
					if !ctx.User().HasPermission(permissions.CreateUserSubscription, permissions.ExtendUserSubscription) {
						return ctx.Reply().IsError(common.UserError).Send("missing permission to grant entitlements")
					}
					if _, ok := products.Get(productID); !ok {
						return ctx.Reply().IsError(common.UserError).Send("unknown product")
					}
					grant := models.NewGrant(user.ID, productID)
					grant.Meta = map[string]any{"granted_by": ctx.User().ID}
					if days, ok := subOptions.Value("days").(float64); ok {
						grant.ExpiresAt = new(time.Now().AddDate(0, 0, int(days)))
					}
					if _, err := ctx.Core().Database().UpsertUserEntitlement(ctx.Ctx(), grant); err != nil {
						return ctx.Error("failed to grant an entitlement: "+err.Error(), common.ApplicationError)
					}

				case "revoke":
					// purchases are refunded through the payment provider
					if !ctx.User().HasPermission(permissions.TerminateUserSubscription) {
						return ctx.Reply().IsError(common.UserError).Send("missing permission to revoke entitlements")
					}
					entitlements, err := ctx.Core().Database().GetUserEntitlements(ctx.Ctx(), user.ID)
					if err != nil {
						return ctx.Error("failed to get entitlements: "+err.Error(), common.ApplicationError)
					}
					var found bool
					for _, e := range entitlements {
						if e.ProductID != productID || e.Source != models.EntitlementSourceGrant || !e.Active() {
							continue
						}
						found = true
						e.RevokedAt = new(time.Now())
						e.Meta["revoked_by"] = ctx.User().ID
						if _, err := ctx.Core().Database().UpsertUserEntitlement(ctx.Ctx(), e); err != nil {
							return ctx.Error("failed to revoke an entitlement: "+err.Error(), common.ApplicationError)
						}
					}
					if !found {
						return ctx.Reply().IsError(common.UserError).Send("user has no active grant for " + productID)
					}
				}

				entitlements, err := ctx.Core().Database().GetUserEntitlements(ctx.Ctx(), user.ID)
				if err != nil {
					return ctx.Error("failed to get entitlements: "+err.Error(), common.ApplicationError)
				}
				if len(entitlements) == 0 {
					return ctx.Reply().Send("user has no entitlements")
				}
				return ctx.Reply().Text(entitlementsString(entitlements)).Send()
			}),
	)
}

func entitlementsString(entitlements models.UserEntitlements) string {
	var lines []string
	for _, e := range entitlements {
		status := "active"
		switch {
		case e.RevokedAt != nil:
			status = fmt.Sprintf("revoked <t:%d:d>", e.RevokedAt.Unix())
		case !e.Active():
			status = fmt.Sprintf("expired <t:%d:d>", e.ExpiresAt.Unix())
		case e.ExpiresAt != nil:
			status = fmt.Sprintf("active until <t:%d:d>", e.ExpiresAt.Unix())
		}
		lines = append(lines, fmt.Sprintf("`%s` from %s: %s", e.ProductID, e.Source, status))
	}
	return strings.Join(lines, "\n")
}
