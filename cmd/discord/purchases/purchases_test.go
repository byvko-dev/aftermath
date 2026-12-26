package purchases

import (
	"context"
	"database/sql"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"testing"

	"github.com/bwmarrin/discordgo"
	"github.com/cufee/aftermath/cmd/discord/rest"
	"github.com/cufee/aftermath/internal/constants"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/permissions"
	"github.com/cufee/aftermath/internal/products"
	"github.com/matryer/is"
)

// testClient returns pages of 2 in a fixed order
type testClient struct {
	entitlements []discordgo.Entitlement // oldest first
	newestFirst  bool
}

func (c testClient) GetEntitlements(_ context.Context, query rest.EntitlementsQuery) ([]discordgo.Entitlement, error) {
	entitlements := slices.Clone(c.entitlements)
	if c.newestFirst {
		slices.Reverse(entitlements)
	}
	page := []discordgo.Entitlement{}
	for _, e := range entitlements {
		id, _ := strconv.Atoi(e.ID)
		before, _ := strconv.Atoi(query.BeforeID)
		after, _ := strconv.Atoi(query.AfterID)
		if (before == 0 || id < before) && id > after && len(page) < 2 {
			page = append(page, e)
		}
	}
	return page, nil
}

type testDatabase struct {
	database.Client
	saved   map[string]models.UserEntitlement
	revoked map[string]bool
	users   map[string]permissions.Permissions
}

func (db testDatabase) GetUserByID(_ context.Context, id string, _ ...database.UserQueryOption) (models.User, error) {
	p, ok := db.users[id]
	if !ok {
		return models.User{}, sql.ErrNoRows
	}
	return models.User{ID: id, Permissions: p}, nil
}

func (db testDatabase) RevokeUserEntitlement(_ context.Context, _ models.EntitlementSource, externalID string) error {
	db.revoked[externalID] = true
	return nil
}

func (db testDatabase) SyncUserEntitlements(_ context.Context, entitlements []models.UserEntitlement) error {
	for _, e := range entitlements {
		db.saved[e.ExternalID] = e
	}
	return nil
}

func TestSyncAll(t *testing.T) {
	skus := constants.DiscordProductSKUs
	defer func() { constants.DiscordProductSKUs = skus }()
	constants.DiscordProductSKUs = map[string][]string{products.WinterTheme: {"sku-1", "sku-replaced"}}

	entitlements := []discordgo.Entitlement{
		{ID: "8", SKUID: "sku-1", UserID: "user-1"},
		{ID: "9", SKUID: "sku-1", UserID: "user-2", Deleted: true},
		{ID: "10", SKUID: "sku-old", UserID: "user-3", Deleted: true},
		{ID: "11", SKUID: "sku-old", UserID: "user-4"},
		{ID: "12", SKUID: "sku-1", UserID: "user-5", GuildID: "guild-1"},
		{ID: "13", SKUID: "sku-1", UserID: "user-6"},
		{ID: "14", SKUID: "sku-replaced", UserID: "user-7"},
	}

	for _, newestFirst := range []bool{false, true} {
		t.Run(fmt.Sprintf("newest first: %v", newestFirst), func(t *testing.T) {
			is := is.New(t)
			db := testDatabase{saved: make(map[string]models.UserEntitlement), revoked: make(map[string]bool)}

			is.NoErr(SyncAll(context.Background(), db, testClient{entitlements, newestFirst}))
			is.Equal(slices.Sorted(maps.Keys(db.saved)), []string{"13", "14", "8", "9"})
			is.Equal(db.saved["8"].ProductID, products.WinterTheme)
			is.Equal(db.saved["14"].ProductID, products.WinterTheme)
			is.Equal(db.saved["8"].Source, models.EntitlementSourceDiscord)
			is.True(db.saved["8"].Active())
			is.True(!db.saved["9"].Active())
			is.Equal(db.revoked, map[string]bool{"10": true}) // refund for a replaced SKU
		})
	}
}

func TestTestModePurchases(t *testing.T) {
	skus := constants.DiscordProductSKUs
	defer func() { constants.DiscordProductSKUs = skus }()
	constants.DiscordProductSKUs = map[string][]string{products.WinterTheme: {"sku-1"}}

	is := is.New(t)
	db := testDatabase{saved: make(map[string]models.UserEntitlement), revoked: make(map[string]bool), users: map[string]permissions.Permissions{
		"admin": permissions.GlobalAdmin,
		"user":  permissions.User,
	}}
	test := func(id, userID string, deleted bool) discordgo.Entitlement {
		return discordgo.Entitlement{ID: id, SKUID: "sku-1", UserID: userID, Type: discordgo.EntitlementTypeTestModePurchase, Deleted: deleted}
	}
	is.NoErr(SyncAll(context.Background(), db, testClient{entitlements: []discordgo.Entitlement{
		test("1", "admin", false),
		test("2", "user", false),
		test("3", "never-used-the-bot", false),
		test("4", "user", true),
		{ID: "5", SKUID: "sku-1", UserID: "user", Type: discordgo.EntitlementTypePurchase},
	}}))
	is.Equal(slices.Sorted(maps.Keys(db.saved)), []string{"1", "5"})
	is.True(db.saved["1"].Active())
	is.Equal(db.revoked, map[string]bool{"4": true}) // could have been saved while the user had the permission
}

func TestHandleEvent(t *testing.T) {
	skus, url := constants.DiscordProductSKUs, constants.RemoteRenderURL
	defer func() { constants.DiscordProductSKUs, constants.RemoteRenderURL = skus, url }()
	constants.RemoteRenderURL = ""
	constants.DiscordProductSKUs = map[string][]string{products.WinterTheme: {"sku-1"}}

	is := is.New(t)
	db := testDatabase{saved: make(map[string]models.UserEntitlement), revoked: make(map[string]bool)}
	purchase := discordgo.Entitlement{ID: "1", SKUID: "sku-1", UserID: "user-1"}

	// Discord does not return this purchase yet
	HandleEvent(db, testClient{}, purchase)
	is.True(db.saved["1"].Active())

	purchase.Deleted = true
	HandleEvent(db, testClient{}, purchase)
	is.True(!db.saved["1"].Active())

	HandleEvent(db, testClient{}, discordgo.Entitlement{ID: "2", SKUID: "sku-removed", Deleted: true})
	is.True(db.revoked["2"])
}
