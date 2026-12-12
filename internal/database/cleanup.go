package database

import (
	"context"
	"fmt"
	"time"

	t "github.com/cufee/aftermath/internal/database/gen/public/table"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/lib/pq"
)

func (c *client) DeleteExpiredTasks(ctx context.Context, expiration time.Time) error {
	_, err := c.exec(ctx, t.CronTask.DELETE().WHERE(t.CronTask.CreatedAt.LT(timeToField(expiration))))
	return err
}

func (c *client) DeleteExpiredInteractions(ctx context.Context, expiration time.Time) error {
	_, err := c.exec(ctx, t.DiscordInteraction.DELETE().WHERE(t.DiscordInteraction.CreatedAt.LT(timeToField(expiration))))
	return err
}

// Use the UTC second prefix: both fractional timestamps and the trailing Z sort after it.
const snapshotBoundary = "2006-01-02T15:04:05"

func (c *client) GetSnapshotCleanupAccountIDs(ctx context.Context, from, expiration time.Time) ([]string, error) {
	var ids []string
	if from.IsZero() {
		err := c.db.QueryRowContext(ctx, `SELECT ARRAY(SELECT id FROM account)`).Scan(pq.Array(&ids))
		return ids, err
	}
	err := c.db.QueryRowContext(ctx, `SELECT ARRAY(
    SELECT account_id FROM account_snapshot WHERE created_at >= $1 AND created_at < $2
    UNION SELECT account_id FROM account_achievements_snapshot WHERE created_at >= $1 AND created_at < $2
    UNION SELECT account_id FROM vehicle_snapshot WHERE created_at >= $1 AND created_at < $2
    UNION SELECT account_id FROM vehicle_achievements_snapshot WHERE created_at >= $1 AND created_at < $2
)`, from.UTC().Format(snapshotBoundary), expiration.UTC().Format(snapshotBoundary)).Scan(pq.Array(&ids))
	return ids, err
}

func (c *client) CleanupSnapshots(ctx context.Context, accountIDs []string, from, expiration time.Time, deleteExpired bool) (int64, error) {
	var total int64
	err := c.withTx(ctx, func(tx *transaction) error {
		for _, snapshot := range []struct{ table, series string }{
			{t.AccountSnapshot.TableName(), "type, account_id, reference_id"},
			{t.AccountAchievementsSnapshot.TableName(), "type, account_id, reference_id"},
			{t.VehicleSnapshot.TableName(), "type, account_id, vehicle_id, reference_id"},
			{t.VehicleAchievementsSnapshot.TableName(), "type, account_id, vehicle_id, reference_id"},
		} {
			// Sessions need the last snapshot before the cutoff, even for inactive vehicles.
			query := fmt.Sprintf(`
SELECT id FROM (
    SELECT id, created_at, max(created_at) OVER (PARTITION BY %s) AS baseline
    FROM %s WHERE type IN ($1, $2) AND account_id = ANY($3) AND created_at < $4
) expired WHERE baseline >= $5 AND created_at < baseline`, snapshot.series, snapshot.table)
			if deleteExpired {
				query = fmt.Sprintf(`DELETE FROM %s WHERE id IN (%s) RETURNING 1`, snapshot.table, query)
			}
			query = fmt.Sprintf(`WITH expired AS (%s) SELECT count(*) FROM expired`, query)
			var count int64
			row := tx.tx.QueryRowContext(ctx, query, models.SnapshotTypeDaily, models.SnapshotTypeWidget,
				pq.Array(accountIDs), expiration.UTC().Format(snapshotBoundary), from.UTC().Format(snapshotBoundary))
			if err := row.Scan(&count); err != nil {
				return err
			}
			total += count
		}
		return nil
	})
	return total, err
}
