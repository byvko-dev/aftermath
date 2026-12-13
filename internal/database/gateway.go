package database

import "context"

func (c *client) HoldGateway(ctx context.Context, bot, owner string) (bool, error) {
	result, err := c.db.ExecContext(ctx, `
INSERT INTO gateway_lease (bot, owner, expires_at) VALUES ($1, $2, now() + interval '15 seconds')
ON CONFLICT (bot) DO UPDATE SET owner = excluded.owner, expires_at = excluded.expires_at
WHERE gateway_lease.owner = excluded.owner OR gateway_lease.expires_at <= now()`, bot, owner)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

func (c *client) ReleaseGateway(ctx context.Context, bot, owner string) error {
	_, err := c.db.ExecContext(ctx, `DELETE FROM gateway_lease WHERE bot = $1 AND owner = $2`, bot, owner)
	return err
}
