package models

import (
	"time"

	"github.com/cufee/aftermath/internal/database/gen/public/model"
	"github.com/cufee/aftermath/internal/json"
	"github.com/cufee/aftermath/internal/utils"
	"github.com/lucsky/cuid"
)

type EntitlementSource string

const (
	EntitlementSourceGrant   = EntitlementSource("grant")   // given by a moderator
	EntitlementSourceDiscord = EntitlementSource("discord") // bought on Discord
)

// UserEntitlement records that a user owns a product.
type UserEntitlement struct {
	ID        string
	CreatedAt time.Time
	UpdatedAt time.Time

	UserID    string
	ProductID string

	// Source and ExternalID are unique together
	Source     EntitlementSource
	ExternalID string

	ExpiresAt *time.Time // nil when permanent
	RevokedAt *time.Time

	Meta map[string]any
}

func (e UserEntitlement) Active() bool {
	return e.RevokedAt == nil && (e.ExpiresAt == nil || e.ExpiresAt.After(time.Now()))
}

// NewGrant returns a permanent entitlement given by a moderator. A user has at most one grant per product.
func NewGrant(userID, productID string) UserEntitlement {
	return UserEntitlement{
		UserID:     userID,
		ProductID:  productID,
		Source:     EntitlementSourceGrant,
		ExternalID: userID + ":" + productID,
	}
}

type UserEntitlements []UserEntitlement

// Owns returns true if any active entitlement is for this product
func (e UserEntitlements) Owns(productID string) bool {
	for _, entitlement := range e {
		if entitlement.ProductID == productID && entitlement.Active() {
			return true
		}
	}
	return false
}

func ToUserEntitlement(record *model.UserEntitlement) UserEntitlement {
	e := UserEntitlement{
		ID:         record.ID,
		CreatedAt:  record.CreatedAt,
		UpdatedAt:  record.UpdatedAt,
		UserID:     record.UserID,
		ProductID:  record.ProductID,
		Source:     EntitlementSource(record.Source),
		ExternalID: record.ExternalID,
		ExpiresAt:  record.ExpiresAt,
		RevokedAt:  record.RevokedAt,
	}
	json.Unmarshal(record.Metadata, &e.Meta)
	if e.Meta == nil {
		e.Meta = make(map[string]any)
	}
	return e
}

func (record *UserEntitlement) Model() model.UserEntitlement {
	now := time.Now()
	e := model.UserEntitlement{
		ID:         utils.StringOr(record.ID, cuid.New()),
		CreatedAt:  now,
		UpdatedAt:  now,
		UserID:     record.UserID,
		ProductID:  record.ProductID,
		Source:     string(record.Source),
		ExternalID: record.ExternalID,
		ExpiresAt:  record.ExpiresAt,
		RevokedAt:  record.RevokedAt,
	}
	e.Metadata, _ = json.Marshal(record.Meta)
	return e
}
