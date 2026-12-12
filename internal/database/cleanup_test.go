package database

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/cufee/aftermath/internal/database/gen/public/table"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/matryer/is"
	"github.com/stretchr/testify/assert"
)

func TestSnapshotCleanup(t *testing.T) {
	is := is.New(t)

	client := MustTestClient(t)

	client.db.Exec(fmt.Sprintf("DELETE FROM %s;", table.VehicleSnapshot.TableName()))
	defer client.db.Exec(fmt.Sprintf("DELETE FROM %s;", table.VehicleSnapshot.TableName()))

	client.db.Exec(fmt.Sprintf("DELETE FROM %s;", table.AccountSnapshot.TableName()))
	defer client.db.Exec(fmt.Sprintf("DELETE FROM %s;", table.AccountSnapshot.TableName()))

	accountID := "a-TestSnapshotCleanup"
	err := client.UpsertAccounts(context.Background(), &models.Account{ID: accountID, Realm: "test", Nickname: "test_account"})
	assert.NoError(t, err, "failed to upsert an account")

	defer client.db.Exec(fmt.Sprintf("DELETE FROM %s WHERE id = '%s';", table.Account.TableName(), accountID))

	t.Run("keep the session baseline when a newer snapshot is present", func(t *testing.T) {
		is := is.New(t)

		id1, id2 := "s-1", "s-2"
		defer client.db.Exec(`DELETE FROM vehicle_snapshot WHERE account_id = $1`, accountID)

		ctx := context.Background()
		cutoff := time.Now().UTC().AddDate(-1, 0, 0).Truncate(time.Second)
		expiredTime := cutoff.AddDate(0, 0, -10)
		expired := models.VehicleSnapshot{
			ID:          id1,
			VehicleID:   "v1",
			AccountID:   accountID,
			ReferenceID: "r1",

			Type:           models.SnapshotTypeDaily,
			CreatedAt:      expiredTime,
			LastBattleTime: expiredTime,
		}

		baseline := expired
		baseline.ID = "baseline"
		baseline.CreatedAt = cutoff.AddDate(0, 0, -1)
		notExpiredTime := cutoff.Add(100 * time.Millisecond)
		notExpired := models.VehicleSnapshot{
			ID:          id2,
			VehicleID:   "v1",
			AccountID:   accountID,
			ReferenceID: "r1",

			Type:           models.SnapshotTypeDaily,
			CreatedAt:      notExpiredTime,
			LastBattleTime: notExpiredTime,
		}

		err := client.CreateVehicleSnapshots(ctx, &expired, &baseline, &notExpired)
		is.NoErr(err)
		from := cutoff.AddDate(0, 0, -3)
		ids, err := client.GetSnapshotCleanupAccountIDs(ctx, from, cutoff)
		is.NoErr(err)
		is.Equal(ids, []string{accountID})
		for _, step := range []struct {
			deleteExpired bool
			count         int64
		}{{false, 1}, {true, 1}, {true, 0}} {
			count, err := client.CleanupSnapshots(ctx, ids, from, cutoff, step.deleteExpired)
			is.NoErr(err)
			is.Equal(count, step.count)
		}
		session, err := client.GetVehicleSnapshots(ctx, accountID, nil, models.SnapshotTypeDaily, WithCreatedBefore(cutoff.Add(-time.Second)))
		is.NoErr(err)
		is.Equal(len(session), 1)
		is.Equal(session[0].ID, baseline.ID)
		{
			survived, err := client.GetVehicleSnapshots(context.Background(), accountID, nil, models.SnapshotTypeDaily)
			is.NoErr(err)
			is.True(len(survived) == 1)
			is.True(survived[0].ID == notExpired.ID)
		}
		{
			deleted, err := client.GetVehicleSnapshots(context.Background(), accountID, nil, models.SnapshotTypeDaily, WithCreatedBefore(expiredTime.Add(time.Minute)))
			is.NoErr(err)
			is.True(len(deleted) == 0)
		}
	})

	t.Run("do not delete expired snapshot when a new one is not present", func(t *testing.T) {
		is := is.New(t)

		id1, id2 := "s-3", "s-4"
		defer client.db.Exec(fmt.Sprintf("DELETE FROM %s WHERE id IN ('%s', '%s');", table.VehicleSnapshot.TableName(), id1, id2))

		expiredTime := time.Now().Add(time.Hour * -1)
		expired := models.VehicleSnapshot{
			ID:          id1,
			VehicleID:   "v2",
			AccountID:   accountID,
			ReferenceID: "r2",

			Type:           models.SnapshotTypeDaily,
			CreatedAt:      expiredTime,
			LastBattleTime: expiredTime,
		}

		err := client.CreateVehicleSnapshots(context.Background(), &expired)
		is.NoErr(err)
		_, err = client.CleanupSnapshots(context.Background(), []string{accountID}, time.Time{}, expiredTime.Add(time.Hour), true)
		is.NoErr(err)

		survived, err := client.GetVehicleSnapshots(context.Background(), accountID, nil, models.SnapshotTypeDaily)
		is.NoErr(err)
		is.True(len(survived) == 1)
		is.True(survived[0].ID == expired.ID)
	})
}
