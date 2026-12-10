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

	ctx := context.Background()
	now := time.Now().UTC() // production writes UTC, where text order and time order differ within a second
	daysAgo := func(days int) time.Time { return now.Add(time.Hour * -24 * time.Duration(days)) }
	vehicle := func(id string, kind models.SnapshotType, referenceID string, days int) *models.VehicleSnapshot {
		return &models.VehicleSnapshot{ID: id, VehicleID: "v1", AccountID: accountID, ReferenceID: referenceID, Type: kind, CreatedAt: daysAgo(days), LastBattleTime: daysAgo(days)}
	}
	account := func(id string, days int) *models.AccountSnapshot {
		return &models.AccountSnapshot{ID: id, AccountID: accountID, ReferenceID: accountID, Type: models.SnapshotTypeDaily, CreatedAt: daysAgo(days), LastBattleTime: daysAgo(days)}
	}
	is.NoErr(client.CreateVehicleSnapshots(ctx,
		vehicle("s-400", models.SnapshotTypeDaily, accountID, 400),
		vehicle("s-390", models.SnapshotTypeDaily, accountID, 390),
		vehicle("s-380", models.SnapshotTypeDaily, accountID, 380),
		vehicle("s-10", models.SnapshotTypeDaily, accountID, 10),
		// the only snapshot of its widget series, so it stays even though newer daily snapshots exist
		vehicle("w-390", models.SnapshotTypeWidget, "w1", 390),
	))
	// created_at text puts ".15Z" before ".1Z", so sessions read x-10 as the newest, and the cleanup must keep the same row
	second := daysAgo(400).Truncate(time.Second)
	is.NoErr(client.CreateVehicleSnapshots(ctx,
		&models.VehicleSnapshot{ID: "x-10", VehicleID: "v2", AccountID: accountID, ReferenceID: accountID, Type: models.SnapshotTypeDaily, CreatedAt: second.Add(time.Millisecond * 100), LastBattleTime: second},
		&models.VehicleSnapshot{ID: "x-15", VehicleID: "v2", AccountID: accountID, ReferenceID: accountID, Type: models.SnapshotTypeDaily, CreatedAt: second.Add(time.Millisecond * 150), LastBattleTime: second},
	))
	is.NoErr(client.CreateAccountSnapshots(ctx, account("a-400", 400), account("a-380", 380)))

	// one snapshot per batch, so every batch boundary is exercised
	cleanup := func(dryRun bool, from time.Time) (total int64) {
		for _, table := range SnapshotTables {
			for cursor, done := "", false; !done; {
				var affected int64
				var err error
				affected, cursor, done, err = client.CleanupSnapshotBatch(ctx, SnapshotCleanup{Table: table, From: from, Cursor: cursor, Cutoff: daysAgo(365), Limit: 1, DryRun: dryRun})
				is.NoErr(err)
				total += affected
			}
		}
		return total
	}
	remaining := func(table string) (ids []string) {
		rows, err := client.db.QueryContext(ctx, fmt.Sprintf("SELECT id FROM %s WHERE account_id = $1 ORDER BY id", table), accountID)
		is.NoErr(err)
		defer rows.Close()
		for rows.Next() {
			var id string
			is.NoErr(rows.Scan(&id))
			ids = append(ids, id)
		}
		return ids
	}

	// s-400 is older than both s-390 and s-380, and is counted once
	is.Equal(cleanup(true, time.Time{}), int64(4))
	// a daily run starting after s-390 still finds s-400 and s-390 behind s-380, and a-400 behind a-380
	is.Equal(cleanup(true, daysAgo(385)), int64(3))
	is.Equal(len(remaining(table.VehicleSnapshot.TableName())), 7)
	is.Equal(len(remaining(table.AccountSnapshot.TableName())), 2)

	is.Equal(cleanup(false, time.Time{}), int64(4))
	is.Equal(cleanup(false, time.Time{}), int64(0))
	is.Equal(remaining(table.VehicleSnapshot.TableName()), []string{"s-10", "s-380", "w-390", "x-10"})
	is.Equal(remaining(table.AccountSnapshot.TableName()), []string{"a-380"})

	// a session starting 89 days back still finds its baseline
	vehicles, err := client.GetVehicleSnapshots(ctx, accountID, nil, models.SnapshotTypeDaily, WithReferenceIDIn(accountID), WithCreatedBefore(daysAgo(89)))
	is.NoErr(err)
	is.Equal(len(vehicles), 2)
	is.Equal(vehicles[0].ID, "s-380")
	is.Equal(vehicles[1].ID, "x-10")
	accounts, err := client.GetAccountSnapshots(ctx, []string{accountID}, models.SnapshotTypeDaily, WithReferenceIDIn(accountID), WithCreatedBefore(daysAgo(89)))
	is.NoErr(err)
	is.Equal(len(accounts), 1)
	is.Equal(accounts[0].ID, "a-380")
}
