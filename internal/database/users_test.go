package database

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/cufee/aftermath/internal/database/gen/public/table"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/permissions"
	"github.com/matryer/is"
)

func TestUsers(t *testing.T) {
	is := is.New(t)

	client := MustTestClient(t)

	user, err := client.GetOrCreateUserByID(context.Background(), "user-TestUsers")
	is.NoErr(err)
	defer client.db.Exec(fmt.Sprintf("DELETE FROM %s WHERE id = '%s';", table.User.TableName(), user.ID))

	client.db.Exec(fmt.Sprintf("DELETE FROM %s WHERE user_id = '%s';", table.UserContent.TableName(), user.ID))
	defer client.db.Exec(fmt.Sprintf("DELETE FROM %s WHERE user_id = '%s';", table.UserContent.TableName(), user.ID))
	client.db.Exec(fmt.Sprintf("DELETE FROM %sWHERE user_id = '%s';", table.UserConnection.TableName(), user.ID))
	defer client.db.Exec(fmt.Sprintf("DELETE FROM %s WHERE user_id = '%s';", table.UserConnection.TableName(), user.ID))
	client.db.Exec(fmt.Sprintf("DELETE FROM %s WHERE user_id = '%s';", table.UserSubscription.TableName(), user.ID))
	defer client.db.Exec(fmt.Sprintf("DELETE FROM %s WHERE user_id = '%s';", table.UserSubscription.TableName(), user.ID))

	t.Run("create and get user connections", func(t *testing.T) {
		is := is.New(t)

		verified := models.UserConnection{
			ID:          "id-1",
			Type:        models.ConnectionTypeWargaming,
			Verified:    true,
			Selected:    false,
			UserID:      user.ID,
			ReferenceID: "r-1",
		}
		verifiedInserted, err := client.CreateUserConnection(context.Background(), verified)
		is.NoErr(err)
		is.True(verifiedInserted.Verified)
		is.True(!verifiedInserted.Selected)
		is.True(verified.UserID == user.ID)

		selected := models.UserConnection{
			ID:          "id-2",
			Type:        models.ConnectionTypeWargaming,
			Verified:    false,
			Selected:    true,
			UserID:      user.ID,
			ReferenceID: "r-2",
		}
		selectedInserted, err := client.CreateUserConnection(context.Background(), selected)
		is.NoErr(err)
		is.True(selectedInserted.Selected)
		is.True(!selectedInserted.Verified)
		is.True(selectedInserted.UserID == user.ID)

		regular := models.UserConnection{
			ID:          "id-3",
			Type:        models.ConnectionTypeWargaming,
			Verified:    false,
			Selected:    false,
			UserID:      user.ID,
			ReferenceID: "r-3",
		}
		regularInserted, err := client.CreateUserConnection(context.Background(), regular)
		is.NoErr(err)
		is.True(!regularInserted.Verified)
		is.True(!regularInserted.Selected)
		is.True(regularInserted.UserID == user.ID)

		localUser, err := client.GetOrCreateUserByID(context.Background(), user.ID, WithConnections())
		is.NoErr(err)
		{
			found, ok := localUser.Connection(models.ConnectionTypeWargaming, new(true), nil)
			is.True(ok)
			is.True(found.Verified)
			is.True(found.ID == verified.ID)
		}
		{
			found, ok := localUser.Connection(models.ConnectionTypeWargaming, nil, new(true))
			is.True(ok)
			is.True(found.Selected)
			is.True(found.ID == selected.ID)
		}
		{
			found, ok := localUser.Connection(models.ConnectionTypeWargaming, new(false), new(false))
			is.True(ok)
			is.True(found.ID == regular.ID)
			is.True(!found.Selected && !found.Verified)
		}
		{
			other, err := client.GetOrCreateUserByID(context.Background(), "user-TestUsers-other")
			is.NoErr(err)
			client.db.Exec(fmt.Sprintf("DELETE FROM %s WHERE user_id = '%s';", table.UserConnection.TableName(), other.ID))
			defer client.db.Exec(fmt.Sprintf("DELETE FROM %s WHERE user_id = '%s';", table.UserConnection.TableName(), other.ID))
			claimed, err := client.CreateUserConnection(context.Background(), models.UserConnection{Type: models.ConnectionTypeWargaming, UserID: other.ID, ReferenceID: verified.ReferenceID})
			is.NoErr(err)

			err = client.SetReferenceConnectionVerified(context.Background(), models.ConnectionTypeWargaming, verified.ReferenceID, other.ID)
			is.NoErr(err)
			claimed, err = client.GetUserConnection(context.Background(), claimed.ID)
			is.NoErr(err)
			is.True(claimed.Verified)

			// an update based on an old read does not restore the verification
			updated, err := client.UpdateUserConnection(context.Background(), verified.ID, verifiedInserted)
			is.NoErr(err)
			is.True(!updated.Verified)
		}
		{
			// the last owner stays verified when a user who is not linked tries to claim the account
			err := client.SetReferenceConnectionVerified(context.Background(), models.ConnectionTypeWargaming, selected.ReferenceID, user.ID)
			is.NoErr(err)
			err = client.SetReferenceConnectionVerified(context.Background(), models.ConnectionTypeWargaming, selected.ReferenceID, "not-linked")
			is.True(IsNotFound(err))
			owner, err := client.GetUserConnection(context.Background(), selected.ID)
			is.NoErr(err)
			is.True(owner.Verified)
		}
	})

	t.Run("create and get user subscription", func(t *testing.T) {
		is := is.New(t)

		data := models.UserSubscription{
			ID:          "id-1",
			Type:        models.SubscriptionTypePlus,
			UserID:      user.ID,
			ExpiresAt:   time.Now().Add(time.Hour),
			ReferenceID: "r-1",
			Permissions: permissions.SubscriptionAftermathPlus,
		}
		inserted, err := client.CreateUserSubscription(context.Background(), data)
		is.NoErr(err)
		is.True(inserted.ID == data.ID)
		is.True(inserted.Permissions.Has(data.Permissions))

		data.ExpiresAt = time.Now().Add(time.Hour * -1)
		updated, err := client.UpdateUserSubscription(context.Background(), data.ID, data)
		is.NoErr(err)
		is.True(updated.ExpiresAt.Before(time.Now()))

		localUser, err := client.GetOrCreateUserByID(context.Background(), user.ID, WithSubscriptions())
		is.NoErr(err)

		_, ok := localUser.Subscription(models.SubscriptionTypePlus)
		is.True(!ok)
	})

	t.Run("create and get user content", func(t *testing.T) {
		is := is.New(t)

		data := models.UserContent{
			ID:          "id-1",
			Type:        models.UserContentTypePersonalBackground,
			UserID:      user.ID,
			ReferenceID: "ref-1",
			Value:       []byte("value-1"),
		}
		inserted, err := client.CreateUserContent(context.Background(), data)
		is.NoErr(err)
		is.True(string(inserted.Value) == string(data.Value))
		is.True(inserted.ReferenceID == data.ReferenceID)

		data.Meta = map[string]any{"test": "test"}
		updated, err := client.UpdateUserContent(context.Background(), data)
		is.NoErr(err)
		is.True(updated.Meta["test"] == "test")

		data.Value = []byte("value-2")
		data.Meta = map[string]any{"test": "upsert"}
		upserted, err := client.UpsertUserContent(context.Background(), data)
		is.NoErr(err)
		is.True(string(upserted.Value) == "value-2")
		is.True(upserted.Meta["test"] == "upsert")

		data.Type = models.UserContentTypeInModeration
		data.Value = []byte("upload-1")
		first, err := client.ReplaceUserContent(context.Background(), data)
		is.NoErr(err)
		data.Value = []byte("upload-2")
		second, err := client.ReplaceUserContent(context.Background(), data)
		is.NoErr(err)
		is.True(first.ID != second.ID)
		is.True(string(second.Value) == "upload-2")

		_, err = client.GetUserContent(context.Background(), first.ID)
		is.True(IsNotFound(err))
		_, err = client.GetUserContent(context.Background(), "id-1") // other content types are not affected
		is.NoErr(err)
	})

	t.Run("update automod_verified", func(t *testing.T) {
		is := is.New(t)

		err := client.UpdateUserAutomodVerified(context.Background(), user.ID, false)
		is.NoErr(err)

		user, err := client.GetUserByID(t.Context(), user.ID)
		is.NoErr(err)
		is.True(!user.AutomodVerified)

		err = client.UpdateUserAutomodVerified(context.Background(), user.ID, true)
		is.NoErr(err)

		user, err = client.GetUserByID(t.Context(), user.ID)
		is.NoErr(err)
		is.True(user.AutomodVerified)
	})
}
