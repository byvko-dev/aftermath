package database

import (
	"context"
	"fmt"
	"time"

	t "github.com/cufee/aftermath/internal/database/gen/public/table"
	"github.com/cufee/aftermath/internal/database/models"
)

func (c *client) DeleteExpiredTasks(ctx context.Context, expiration time.Time) error {
	_, err := c.exec(ctx, t.CronTask.DELETE().WHERE(t.CronTask.CreatedAt.LT(timeToField(expiration))))
	if err != nil {
		return err
	}
	_, err = c.db.ExecContext(ctx, `DELETE FROM scheduled_job_run WHERE fire_at < $1`, expiration)
	return err
}

func (c *client) DeleteExpiredInteractions(ctx context.Context, expiration time.Time) error {
	_, err := c.exec(ctx, t.DiscordInteraction.DELETE().WHERE(t.DiscordInteraction.CreatedAt.LT(timeToField(expiration))))
	return err
}

// Each newly expired snapshot becomes a session baseline. Only older rows of its series can go.
func (c *client) DeleteExpiredSnapshots(ctx context.Context, from, expiration time.Time) (int, error) {
	// A UTC second prefix sorts before both fractional timestamps and the trailing Z.
	const boundary = "2006-01-02T15:04:05"
	const batchSize = 5000
	var total int
	for _, snapshot := range []struct{ table, vehicle string }{
		{t.AccountSnapshot.TableName(), ""},
		{t.AccountAchievementsSnapshot.TableName(), ""},
		{t.VehicleSnapshot.TableName(), "AND old.vehicle_id = b.vehicle_id"},
		{t.VehicleAchievementsSnapshot.TableName(), "AND old.vehicle_id = b.vehicle_id"},
	} {
		// Probe the series index for each baseline instead of scanning the entire history.
		query := fmt.Sprintf(`
WITH expired AS MATERIALIZED (
    SELECT older.id, b.created_at FROM %[1]s b
    CROSS JOIN LATERAL (
        SELECT old.id FROM %[1]s old
        WHERE old.type = b.type AND old.account_id = b.account_id
          AND old.reference_id = b.reference_id %[2]s
          AND old.created_at < b.created_at
        LIMIT $5 FOR UPDATE SKIP LOCKED
    ) older
    WHERE b.created_at >= $1 AND b.created_at < $2 AND b.type IN ($3, $4)
    ORDER BY b.created_at
    LIMIT $5
), deleted AS (
    DELETE FROM %[1]s USING expired WHERE %[1]s.id = expired.id RETURNING expired.created_at
)
SELECT count(*), coalesce(max(created_at), '') FROM deleted`, snapshot.table, snapshot.vehicle)
		// Revisit the last timestamp: a batch can end partway through a series or a tie.
		start := from.UTC().Format(boundary)
		for {
			var count int
			err := c.db.QueryRowContext(ctx, query, start, expiration.UTC().Format(boundary),
				models.SnapshotTypeDaily, models.SnapshotTypeWidget, batchSize).Scan(&count, &start)
			if err != nil {
				return total, err
			}
			total += count
			// Several baselines may match the same row, so a short delete need not be the last.
			if count == 0 {
				break
			}
		}
	}
	return total, nil
}
