package database

import (
	"context"
	"time"

	m "github.com/cufee/aftermath/internal/database/gen/public/model"
	t "github.com/cufee/aftermath/internal/database/gen/public/table"
	"github.com/cufee/aftermath/internal/database/models"
	s "github.com/go-jet/jet/v2/postgres"
)

// SyncCommands records the highest schema version before the first external write.
// A crash partway through must not let an older pod undo those writes. Lock and
// recheck the row for the duration of sync; the same version can repair a partial run.
func (c *client) SyncCommands(ctx context.Context, appID string, version int, sync func(check func() error) error) error {
	key := "discord_commands:" + appID
	_, err := c.db.ExecContext(ctx, `
INSERT INTO app_configuration AS cfg (id, key, created_at, updated_at, value)
VALUES ($1, $1, $2, $2, convert_to($3::int::text, 'UTF8'))
ON CONFLICT (key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at
WHERE convert_from(cfg.value, 'UTF8')::int < $3`, key, models.TimeToString(time.Now()), version)
	if err != nil {
		return err
	}
	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Command sync has a 30s deadline. Release the lock even on a lost node.
	if _, err := tx.ExecContext(ctx, `SET LOCAL idle_in_transaction_session_timeout = '35s'`); err != nil {
		return err
	}
	var current int
	err = tx.QueryRowContext(ctx, `SELECT convert_from(value, 'UTF8')::int FROM app_configuration WHERE key = $1 FOR UPDATE`, key).Scan(&current)
	if err != nil || current != version {
		return err
	}
	return sync(func() error {
		// Only the original connection can confirm it still holds the row lock.
		_, err := tx.ExecContext(ctx, `SELECT 1`)
		return err
	})
}

func (c *client) GetCommandsByID(ctx context.Context, commandIDs ...string) ([]models.ApplicationCommand, error) {
	if len(commandIDs) < 1 {
		return nil, nil
	}

	stmt := t.ApplicationCommand.
		SELECT(t.ApplicationCommand.AllColumns).
		WHERE(t.ApplicationCommand.ID.IN(stringsToExp(commandIDs)...))

	var result []m.ApplicationCommand
	err := c.query(ctx, stmt, &result)
	if err != nil {
		return nil, err
	}

	var commands []models.ApplicationCommand
	for _, r := range result {
		commands = append(commands, models.ToApplicationCommand(&r))
	}
	return commands, nil
}

func (c *client) GetCommandsByHash(ctx context.Context, commandHashes ...string) ([]models.ApplicationCommand, error) {
	if len(commandHashes) < 1 {
		return nil, nil
	}

	stmt := t.ApplicationCommand.
		SELECT(t.ApplicationCommand.AllColumns).
		WHERE(t.ApplicationCommand.OptionsHash.IN(stringsToExp(commandHashes)...))

	var result []m.ApplicationCommand
	err := c.query(ctx, stmt, &result)
	if err != nil {
		return nil, err
	}

	var commands []models.ApplicationCommand
	for _, r := range result {
		commands = append(commands, models.ToApplicationCommand(&r))
	}
	return commands, nil
}

func (c *client) UpsertCommands(ctx context.Context, commands ...models.ApplicationCommand) error {
	if len(commands) < 1 {
		return nil
	}

	return c.withTx(ctx, func(tx *transaction) error {
		for _, command := range commands {
			stmt := t.ApplicationCommand.
				INSERT(t.ApplicationCommand.AllColumns).
				MODEL(command.Model()).
				ON_CONFLICT(t.ApplicationCommand.ID).
				DO_UPDATE(
					s.SET(
						t.ApplicationCommand.OptionsHash.SET(t.ApplicationCommand.EXCLUDED.OptionsHash),
						t.ApplicationCommand.UpdatedAt.SET(t.ApplicationCommand.EXCLUDED.UpdatedAt),
						t.ApplicationCommand.Version.SET(t.ApplicationCommand.EXCLUDED.Version),
						t.ApplicationCommand.Name.SET(t.ApplicationCommand.EXCLUDED.Name),
					),
				)
			_, err := tx.exec(ctx, stmt)
			if err != nil {
				return err
			}
		}
		return nil
	})
}
