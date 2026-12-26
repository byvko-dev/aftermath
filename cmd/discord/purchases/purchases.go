// Package purchases keeps user entitlements up to date with Discord.
package purchases

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/cufee/aftermath/cmd/discord/rest"
	"github.com/cufee/aftermath/internal/constants"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/log"
	"github.com/cufee/aftermath/internal/permissions"
	"github.com/cufee/aftermath/internal/products"
)

type entitlementsClient interface {
	GetEntitlements(ctx context.Context, query rest.EntitlementsQuery) ([]discordgo.Entitlement, error)
}

// SyncUser saves the current state of all Discord purchases made by a user
func SyncUser(ctx context.Context, db database.Client, client entitlementsClient, userID string) error {
	if userID == "" {
		return nil // server purchases are not supported
	}
	return sync(ctx, db, client, userID)
}

// SyncAll saves the current state of all Discord purchases, in case an event was missed
func SyncAll(ctx context.Context, db database.Client, client entitlementsClient) error {
	return sync(ctx, db, client, "")
}

func sync(ctx context.Context, db database.Client, client entitlementsClient, userID string) error {
	page, err := client.GetEntitlements(ctx, rest.EntitlementsQuery{UserID: userID})
	if err != nil {
		return err
	}
	oldest, newest, err := savePage(ctx, db, page)
	if err != nil || len(page) == 0 {
		return err
	}

	// Discord does not document the order, so the first page can be at either end
	for {
		page, err := client.GetEntitlements(ctx, rest.EntitlementsQuery{UserID: userID, AfterID: formatID(newest)})
		if err != nil {
			return err
		}
		_, last, err := savePage(ctx, db, page)
		if err != nil {
			return err
		}
		if last <= newest {
			break
		}
		newest = last
	}
	for {
		page, err := client.GetEntitlements(ctx, rest.EntitlementsQuery{UserID: userID, BeforeID: formatID(oldest)})
		if err != nil {
			return err
		}
		first, _, err := savePage(ctx, db, page)
		if err != nil {
			return err
		}
		if len(page) == 0 || first >= oldest {
			return nil
		}
		oldest = first
	}
}

// savePage saves entitlements and returns the lowest and highest id
func savePage(ctx context.Context, db database.Client, page []discordgo.Entitlement) (uint64, uint64, error) {
	productIDs := make(map[string]string)
	for _, product := range products.All() {
		for _, sku := range constants.DiscordProductSKUs[product.ID] {
			productIDs[sku] = product.ID
		}
	}

	var first, last uint64
	var entitlements []models.UserEntitlement
	for _, e := range page {
		id, err := strconv.ParseUint(e.ID, 10, 64)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid entitlement id %q: %w", e.ID, err)
		}
		if first == 0 || id < first {
			first = id
		}
		last = max(last, id)

		productID, ok := productIDs[e.SKUID]
		if ok && e.Type == discordgo.EntitlementTypeTestModePurchase {
			ok, err = canTestPurchases(ctx, db, e.UserID)
			if err != nil {
				return 0, 0, err
			}
		}
		if !ok && e.Deleted {
			// the SKU or the permission to test could have been removed after this purchase
			if err := db.RevokeUserEntitlement(ctx, models.EntitlementSourceDiscord, e.ID); err != nil {
				return 0, 0, err
			}
		}
		if !ok || e.UserID == "" || e.GuildID != "" {
			if !e.Deleted {
				log.Error().Str("entitlement", e.ID).Str("sku", e.SKUID).Str("user", e.UserID).Str("guild", e.GuildID).Int("purchase_type", int(e.Type)).Msg("discord purchase was skipped, it has an unknown SKU, belongs to a server, or is a test by someone who cannot grant products")
			}
			continue
		}

		entitlement := models.UserEntitlement{
			UserID:     e.UserID,
			ProductID:  productID,
			Source:     models.EntitlementSourceDiscord,
			ExternalID: e.ID,
			ExpiresAt:  e.EndsAt,
			Meta:       map[string]any{"type": e.Type, "sku": e.SKUID},
		}
		if e.Deleted {
			entitlement.RevokedAt = new(time.Now()) // refunded or charged back
		}
		entitlements = append(entitlements, entitlement)
	}
	return first, last, db.SyncUserEntitlements(ctx, entitlements)
}

// canTestPurchases returns true for users who can grant products for free anyway, test purchases are not charged.
//   - Discord documents them as made by developers of the app, but does not say that it refuses everyone else
func canTestPurchases(ctx context.Context, db database.Client, userID string) (bool, error) {
	user, err := db.GetUserByID(ctx, userID)
	if database.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return user.HasPermission(permissions.CreateUserSubscription, permissions.ExtendUserSubscription), nil
}

func formatID(id uint64) string {
	return strconv.FormatUint(id, 10)
}

// HandleEvent saves the purchase from an entitlement event, then loads all purchases of the user from Discord.
//   - Discord can still return the previous state right after an event
func HandleEvent(db database.Client, client entitlementsClient, e discordgo.Entitlement) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*30)
	defer cancel()
	if _, _, err := savePage(ctx, db, []discordgo.Entitlement{e}); err != nil {
		log.Err(err).Str("entitlement", e.ID).Msg("failed to save a discord purchase")
	}
	if err := SyncUser(ctx, db, client, e.UserID); err != nil {
		log.Err(err).Str("user", e.UserID).Msg("failed to sync discord purchases")
	}
}
