package rest

import (
	"context"
	"errors"
	"net/url"

	"github.com/bwmarrin/discordgo"
)

// EntitlementsQuery selects one page of entitlements. All fields are optional.
type EntitlementsQuery struct {
	UserID   string
	BeforeID string
	AfterID  string
}

// GetEntitlements returns a page of entitlements, including the ended and deleted ones
func (c *Client) GetEntitlements(ctx context.Context, options EntitlementsQuery) ([]discordgo.Entitlement, error) {
	query := url.Values{"exclude_deleted": {"false"}}
	for key, value := range map[string]string{"user_id": options.UserID, "before": options.BeforeID, "after": options.AfterID} {
		if value != "" {
			query.Set(key, value)
		}
	}

	req, err := c.request("GET", discordgo.EndpointEntitlements(c.applicationID)+"?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}

	var data []discordgo.Entitlement
	err = c.do(ctx, "get_entitlements", req, &data)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, errors.New("discord api returned no entitlements data")
	}
	return data, nil
}
