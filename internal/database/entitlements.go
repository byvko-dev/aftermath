package database

import (
	"context"
	"time"

	m "github.com/cufee/aftermath/internal/database/gen/public/model"
	t "github.com/cufee/aftermath/internal/database/gen/public/table"
	"github.com/cufee/aftermath/internal/database/models"
	s "github.com/go-jet/jet/v2/postgres"
)

// GetUserEntitlements returns all user entitlements, including expired and revoked ones
func (c *client) GetUserEntitlements(ctx context.Context, userID string) (models.UserEntitlements, error) {
	stmt := t.UserEntitlement.
		SELECT(t.UserEntitlement.AllColumns).
		WHERE(t.UserEntitlement.UserID.EQ(s.String(userID))).
		ORDER_BY(t.UserEntitlement.CreatedAt.ASC())

	var records []m.UserEntitlement
	err := c.query(ctx, stmt, &records)
	if err != nil {
		return nil, err
	}

	var entitlements models.UserEntitlements
	for _, r := range records {
		entitlements = append(entitlements, models.ToUserEntitlement(&r))
	}
	return entitlements, nil
}

// UpsertUserEntitlement creates an entitlement or updates the existing one with the same source and external id
func (c *client) UpsertUserEntitlement(ctx context.Context, entitlement models.UserEntitlement) (models.UserEntitlement, error) {
	model := entitlement.Model()
	stmt := t.UserEntitlement.
		INSERT(t.UserEntitlement.AllColumns).
		MODEL(model).
		ON_CONFLICT(t.UserEntitlement.Source, t.UserEntitlement.ExternalID).
		DO_UPDATE(s.SET(
			t.UserEntitlement.UpdatedAt.SET(t.UserEntitlement.EXCLUDED.UpdatedAt),
			t.UserEntitlement.ProductID.SET(t.UserEntitlement.EXCLUDED.ProductID),
			t.UserEntitlement.ExpiresAt.SET(t.UserEntitlement.EXCLUDED.ExpiresAt),
			t.UserEntitlement.RevokedAt.SET(t.UserEntitlement.EXCLUDED.RevokedAt),
			t.UserEntitlement.Metadata.SET(t.UserEntitlement.EXCLUDED.Metadata),
		)).
		RETURNING(t.UserEntitlement.AllColumns)

	var record m.UserEntitlement
	err := c.query(ctx, stmt, &record)
	if err != nil {
		return models.UserEntitlement{}, err
	}
	return models.ToUserEntitlement(&record), nil
}

// SyncUserEntitlements saves entitlements from a payment provider and creates missing users
//   - revoked entitlements stay revoked, an older response cannot restore them
func (c *client) SyncUserEntitlements(ctx context.Context, entitlements []models.UserEntitlement) error {
	users := make(map[string]struct{})
	for _, e := range entitlements {
		if _, ok := users[e.UserID]; ok {
			continue
		}
		if _, err := c.GetOrCreateUserByID(ctx, e.UserID); err != nil {
			return err
		}
		users[e.UserID] = struct{}{}
	}

	for _, e := range entitlements {
		stmt := t.UserEntitlement.
			INSERT(t.UserEntitlement.AllColumns).
			MODEL(e.Model()).
			ON_CONFLICT(t.UserEntitlement.Source, t.UserEntitlement.ExternalID).
			DO_UPDATE(s.SET(
				t.UserEntitlement.UpdatedAt.SET(t.UserEntitlement.EXCLUDED.UpdatedAt),
				t.UserEntitlement.ProductID.SET(t.UserEntitlement.EXCLUDED.ProductID),
				t.UserEntitlement.ExpiresAt.SET(t.UserEntitlement.EXCLUDED.ExpiresAt),
				t.UserEntitlement.RevokedAt.SET(s.TimestampzExp(s.COALESCE(t.UserEntitlement.RevokedAt, t.UserEntitlement.EXCLUDED.RevokedAt))),
			))
		if _, err := c.exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

// RevokeUserEntitlement revokes an existing entitlement, an unknown external id is ignored
func (c *client) RevokeUserEntitlement(ctx context.Context, source models.EntitlementSource, externalID string) error {
	now := s.TimestampzT(time.Now())
	stmt := t.UserEntitlement.
		UPDATE(t.UserEntitlement.UpdatedAt, t.UserEntitlement.RevokedAt).
		SET(now, now).
		WHERE(s.AND(
			t.UserEntitlement.Source.EQ(s.String(string(source))),
			t.UserEntitlement.ExternalID.EQ(s.String(externalID)),
			t.UserEntitlement.RevokedAt.IS_NULL(),
		))
	_, err := c.exec(ctx, stmt)
	return err
}
