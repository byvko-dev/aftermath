package database

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

/*
ClaimShardLease takes shard shardID for owner when nobody holds an unexpired lease on it, and returns
the new epoch. It refuses while any live lease uses a different shard count, so replicas configured
with different counts never answer the same guild. Claims are serialized so that check holds.
*/
func (c *client) ClaimShardLease(ctx context.Context, shardID, shardCount int, owner string, ttl time.Duration) (int64, bool, error) {
	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, false, err
	}
	defer tx.Rollback()
	// The timeout ends the transaction, and frees the lock, if this replica dies holding it.
	if _, err := tx.ExecContext(ctx, `SET LOCAL idle_in_transaction_session_timeout = '5s'`); err != nil {
		return 0, false, err
	}
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext('gateway_shard_lease'))`); err != nil {
		return 0, false, err
	}

	var epoch int64
	err = tx.QueryRowContext(ctx, `
INSERT INTO gateway_shard_lease AS l (shard_id, shard_count, owner, epoch, expires_at)
SELECT $1, $2, $3, 1, now() + $4 * interval '1 second'
WHERE NOT EXISTS (SELECT 1 FROM gateway_shard_lease WHERE expires_at > now() AND shard_count <> $2)
ON CONFLICT (shard_id) DO UPDATE
SET shard_count = excluded.shard_count, owner = excluded.owner, epoch = l.epoch + 1, expires_at = excluded.expires_at
WHERE l.expires_at < now()
RETURNING epoch`, shardID, shardCount, owner, ttl.Seconds()).Scan(&epoch)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return epoch, true, tx.Commit()
}

// RenewShardLease extends a live lease this owner holds at epoch. It reports false once the lease has
// expired, another replica has taken it, or a live lease uses another shard count.
func (c *client) RenewShardLease(ctx context.Context, shardID, shardCount int, owner string, epoch int64, ttl time.Duration) (bool, error) {
	result, err := c.db.ExecContext(ctx, `
UPDATE gateway_shard_lease SET expires_at = now() + $4 * interval '1 second'
WHERE shard_id = $1 AND owner = $2 AND epoch = $3 AND expires_at > now()
AND NOT EXISTS (SELECT 1 FROM gateway_shard_lease WHERE expires_at > now() AND shard_count <> $5)`, shardID, owner, epoch, ttl.Seconds(), shardCount)
	if err != nil {
		return false, err
	}
	renewed, err := result.RowsAffected()
	return renewed == 1, err
}

// ReleaseShardLeases expires every lease owner holds, so other replicas can claim them at once.
func (c *client) ReleaseShardLeases(ctx context.Context, owner string) error {
	_, err := c.db.ExecContext(ctx, `UPDATE gateway_shard_lease SET expires_at = now() WHERE owner = $1 AND expires_at > now()`, owner)
	return err
}

// ClaimIdentifySlot reports whether this replica may identify a new gateway session now. Across all
// replicas it grants one slot per spacing, the rate Discord allows per max_concurrency bucket.
func (c *client) ClaimIdentifySlot(ctx context.Context, spacing time.Duration) (bool, error) {
	result, err := c.db.ExecContext(ctx, `
INSERT INTO gateway_identify (bucket, last_at) VALUES (0, now())
ON CONFLICT (bucket) DO UPDATE SET last_at = now()
WHERE gateway_identify.last_at < now() - $1 * interval '1 second'`, spacing.Seconds())
	if err != nil {
		return false, err
	}
	claimed, err := result.RowsAffected()
	return claimed == 1, err
}
