package public

import (
	"strings"

	"github.com/bwmarrin/discordgo"
	"github.com/cufee/aftermath/cmd/discord/commands"
	"github.com/cufee/aftermath/cmd/discord/commands/builder"
	"github.com/cufee/aftermath/cmd/discord/common"
	"github.com/cufee/aftermath/cmd/discord/middleware"
	"github.com/cufee/aftermath/cmd/discord/purchases"
	"github.com/cufee/aftermath/internal/log"
	"github.com/cufee/aftermath/internal/permissions"
	"github.com/cufee/aftermath/internal/products"
)

const maxRowButtons = 5

func init() {
	available := products.ForSale()
	if len(available) == 0 {
		return
	}

	commands.LoadedPublic.Add(
		builder.NewCommand("shop").
			Middleware(middleware.RequirePermissions(permissions.UseTextCommands)).
			Ephemeral().
			Handler(func(ctx common.Context) error {
				// a purchase event could be late or missed
				err := purchases.SyncUser(ctx.Ctx(), ctx.Core().Database(), ctx.Rest(), ctx.User().ID)
				if err != nil {
					log.Err(err).Str("user", ctx.User().ID).Msg("failed to sync discord purchases")
				}

				entitlements, err := ctx.Core().Database().GetUserEntitlements(ctx.Ctx(), ctx.User().ID)
				if err != nil {
					return ctx.Err(err, common.ApplicationError)
				}

				lines := []string{ctx.Localize("command_shop_message")}
				var buttons []discordgo.MessageComponent
				for _, product := range available {
					line := "⬡ "
					if entitlements.Owns(product.ID) {
						line = "⬢ "
					} else {
						buttons = append(buttons, common.PremiumButton{SKUID: product.DiscordSKU})
					}
					lines = append(lines, line+"**"+ctx.Localize("product_"+product.ID+"_name")+"** - "+ctx.Localize("product_"+product.ID+"_description"))
				}

				reply := ctx.Reply().Text(strings.Join(lines, "\n"))
				for len(buttons) > 0 {
					n := min(len(buttons), maxRowButtons)
					reply = reply.Component(discordgo.ActionsRow{Components: buttons[:n]})
					buttons = buttons[n:]
				}
				return reply.Send()
			}),
	)
}
