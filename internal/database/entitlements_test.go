package database

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/cufee/aftermath/internal/database/gen/public/table"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/matryer/is"
)

func TestUserEntitlements(t *testing.T) {
	is := is.New(t)
	ctx := context.Background()

	client := MustTestClient(t)

	user, err := client.GetOrCreateUserByID(ctx, "user-TestUserEntitlements")
	is.NoErr(err)
	defer client.db.Exec(fmt.Sprintf("DELETE FROM public.%s WHERE id = '%s';", `"user"`, user.ID))
	client.db.Exec(fmt.Sprintf("DELETE FROM %s WHERE user_id = '%s';", table.UserEntitlement.TableName(), user.ID))
	defer client.db.Exec(fmt.Sprintf("DELETE FROM %s WHERE user_id = '%s';", table.UserEntitlement.TableName(), user.ID))

	none, err := client.GetUserEntitlements(ctx, user.ID)
	is.NoErr(err)
	is.Equal(len(none), 0)

	grant := models.NewGrant(user.ID, "product-1")
	created, err := client.UpsertUserEntitlement(ctx, grant)
	is.NoErr(err)
	is.True(created.Active())
	is.True(created.ExpiresAt == nil)

	owned, err := client.GetUserEntitlements(ctx, user.ID)
	is.NoErr(err)
	is.True(owned.Owns("product-1"))
	is.True(!owned.Owns("product-2"))

	// revoking updates the same row
	grant.RevokedAt = new(time.Now())
	revoked, err := client.UpsertUserEntitlement(ctx, grant)
	is.NoErr(err)
	is.Equal(revoked.ID, created.ID)
	is.True(!revoked.Active())

	// a new grant restores access until it expires
	grant.RevokedAt = nil
	grant.ExpiresAt = new(time.Now().Add(time.Hour))
	restored, err := client.UpsertUserEntitlement(ctx, grant)
	is.NoErr(err)
	is.Equal(restored.ID, created.ID)
	is.True(restored.Active())

	grant.ExpiresAt = new(time.Now().Add(-time.Hour))
	expired, err := client.UpsertUserEntitlement(ctx, grant)
	is.NoErr(err)
	is.True(!expired.Active())

	// purchases are saved for new users and stay revoked after a refund
	buyerID := "buyer-TestUserEntitlements"
	defer client.db.Exec(fmt.Sprintf("DELETE FROM public.%s WHERE id = '%s';", `"user"`, buyerID))
	defer client.db.Exec(fmt.Sprintf("DELETE FROM %s WHERE user_id = '%s';", table.UserEntitlement.TableName(), buyerID))

	// concurrent syncs can both create the user
	errs := make(chan error, 8)
	for range cap(errs) {
		go func() {
			_, err := client.GetOrCreateUserByID(ctx, buyerID)
			errs <- err
		}()
	}
	for range cap(errs) {
		is.NoErr(<-errs)
	}

	purchase := models.UserEntitlement{UserID: buyerID, ProductID: "product-1", Source: models.EntitlementSourceDiscord, ExternalID: "TestUserEntitlements"}
	refund := purchase
	refund.RevokedAt = new(time.Now())
	for _, step := range []struct {
		entitlement models.UserEntitlement
		owns        bool
	}{{purchase, true}, {purchase, true}, {refund, false}, {purchase, false}} {
		is.NoErr(client.SyncUserEntitlements(ctx, []models.UserEntitlement{step.entitlement}))
		owned, err := client.GetUserEntitlements(ctx, buyerID)
		is.NoErr(err)
		is.Equal(len(owned), 1)
		is.Equal(owned.Owns("product-1"), step.owns)
	}

	// a corrected SKU mapping also corrects saved purchases
	corrected := purchase
	corrected.ProductID = "product-2"
	is.NoErr(client.SyncUserEntitlements(ctx, []models.UserEntitlement{corrected}))
	owned, err = client.GetUserEntitlements(ctx, buyerID)
	is.NoErr(err)
	is.Equal(owned[0].ProductID, "product-2")

	second := purchase
	second.ExternalID += "-2"
	is.NoErr(client.SyncUserEntitlements(ctx, []models.UserEntitlement{second}))
	is.NoErr(client.RevokeUserEntitlement(ctx, second.Source, "unknown"))
	owned, err = client.GetUserEntitlements(ctx, buyerID)
	is.NoErr(err)
	is.True(owned.Owns("product-1"))
	is.NoErr(client.RevokeUserEntitlement(ctx, second.Source, second.ExternalID))
	owned, err = client.GetUserEntitlements(ctx, buyerID)
	is.NoErr(err)
	is.True(!owned.Owns("product-1"))
}
