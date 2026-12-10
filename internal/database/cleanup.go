package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	t "github.com/cufee/aftermath/internal/database/gen/public/table"
)

func (c *client) DeleteExpiredTasks(ctx context.Context, expiration time.Time) error {
	_, err := c.exec(ctx, t.CronTask.DELETE().WHERE(t.CronTask.CreatedAt.LT(timeToField(expiration))))
	return err
}

func (c *client) DeleteExpiredInteractions(ctx context.Context, expiration time.Time) error {
	_, err := c.exec(ctx, t.DiscordInteraction.DELETE().WHERE(t.DiscordInteraction.CreatedAt.LT(timeToField(expiration))))
	return err
}

// SnapshotTables lists the tables CleanupSnapshotBatch works on, in the order the cleanup task visits them.
var SnapshotTables = []string{
	t.AccountSnapshot.TableName(),
	t.AccountAchievementsSnapshot.TableName(),
	t.VehicleSnapshot.TableName(),
	t.VehicleAchievementsSnapshot.TableName(),
}

// snapshotSeries holds the columns that identify one series of snapshots in each table.
// Sessions read the newest snapshot of a series created before the session start.
var snapshotSeries = map[string][]string{
	t.AccountSnapshot.TableName():             {"type", "account_id", "reference_id"},
	t.AccountAchievementsSnapshot.TableName(): {"type", "account_id", "reference_id"},
	t.VehicleSnapshot.TableName():             {"type", "account_id", "vehicle_id", "reference_id"},
	t.VehicleAchievementsSnapshot.TableName(): {"type", "account_id", "vehicle_id", "reference_id"},
}

type SnapshotCleanup struct {
	Table  string
	From   time.Time // where this cleanup starts walking, zero for the oldest snapshot
	Cursor string    // created_at the previous batch ended at, "" before the first batch
	Cutoff time.Time // snapshots created before this expire
	Limit  int       // snapshots each batch walks, rounded up to a whole created_at group
	DryRun bool      // count what the batch would delete instead of deleting it
}

/*
CleanupSnapshotBatch walks the next Limit expired snapshots after Cursor and deletes every older snapshot of the same series.
  - a snapshot is deleted only when a newer snapshot of its series also expired, so every snapshot newer than Cutoff stays, and so does the newest expired one
  - returns the rows deleted (or counted on a dry run), the cursor for the next batch, and whether the walk reached Cutoff
  - each batch is one transaction, so a failed batch changes nothing, and repeating any batch deletes nothing more
  - created_at is compared as text, like the session reads in snapshots_options.go do, so the snapshot kept is the one sessions read
*/
func (c *client) CleanupSnapshotBatch(ctx context.Context, b SnapshotCleanup) (affected int64, next string, done bool, err error) {
	series, ok := snapshotSeries[b.Table]
	if !ok {
		return 0, "", false, fmt.Errorf("%s is not a snapshot table", b.Table)
	}

	// text puts "05:00:00.5Z" before "05:00:00Z", so the walk ends a second early to keep every anchor before Cutoff
	cutoff := b.Cutoff.UTC().Truncate(time.Second).Add(-time.Second).Format(time.RFC3339)
	var first string
	if !b.From.IsZero() {
		// a minute early, so this walk overlaps the previous run's and no snapshot falls between them
		first = b.From.UTC().Add(-time.Minute).Format(time.RFC3339)
	}
	cursor := b.Cursor
	if cursor == "" {
		cursor = first
	}

	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, "", false, err
	}
	defer tx.Rollback()
	// stops the statement even when this process dies and nothing cancels it
	if _, err = tx.ExecContext(ctx, "SET LOCAL statement_timeout = '30s'"); err != nil {
		return 0, "", false, err
	}

	// the bound is read first so the batch statement gets a literal created_at range and stays on indexes
	err = tx.QueryRowContext(ctx, fmt.Sprintf(`SELECT created_at FROM %s WHERE created_at > $1 AND created_at < $2 ORDER BY created_at OFFSET $3 LIMIT 1`, b.Table), cursor, cutoff, b.Limit-1).Scan(&next)
	if errors.Is(err, sql.ErrNoRows) {
		next, done, err = cutoff, true, nil
	}
	if err != nil {
		return 0, "", false, err
	}

	var newer, older []string
	for _, column := range series {
		newer = append(newer, fmt.Sprintf("v.%[1]s = a.%[1]s", column))
		older = append(older, fmt.Sprintf("w.%[1]s = v.%[1]s", column))
	}
	anchors := fmt.Sprintf(`WITH a AS MATERIALIZED (SELECT %s, created_at FROM %s WHERE created_at > $1 AND created_at <= $2 AND created_at < $3)`, strings.Join(series, ", "), b.Table)
	join := strings.Join(newer, " AND ") + " AND v.created_at < a.created_at"

	if b.DryRun {
		// a row counts in the first batch that would delete it, so batch counts add up to what deleting would remove
		err = tx.QueryRowContext(ctx, fmt.Sprintf(`%s SELECT count(DISTINCT v.id) FROM a JOIN %s v ON %s
WHERE NOT EXISTS (SELECT 1 FROM %[2]s w WHERE %[4]s AND w.created_at > v.created_at AND w.created_at > $4 AND w.created_at <= $1)`,
			anchors, b.Table, join, strings.Join(older, " AND ")), cursor, next, cutoff, first).Scan(&affected)
	} else {
		var result sql.Result
		result, err = tx.ExecContext(ctx, fmt.Sprintf(`%s DELETE FROM %s v USING a WHERE %s`, anchors, b.Table, join), cursor, next, cutoff)
		if err == nil {
			affected, err = result.RowsAffected()
		}
	}
	if err != nil {
		return 0, "", false, err
	}
	return affected, next, done, tx.Commit()
}
