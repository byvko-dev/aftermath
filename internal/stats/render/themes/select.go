package themes

import (
	"context"

	"github.com/cufee/aftermath/internal/constants"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/log"
)

// Select prefers the verified owner's choice, then the original requester's.
// Only an automatic choice should show the highlighted theme hint.
func Select(ctx context.Context, db database.Client, accountID, requesterID string) (Theme, bool) {
	var ownerID string
	var linked bool
	if accountID != "" {
		connections, err := db.FindUserConnections(ctx, database.ConnectionType(models.ConnectionTypeWargaming), database.ConnectionReferenceID(accountID))
		if err != nil {
			log.Err(err).Str("account", accountID).Msg("failed to find users linked to an account")
		}
		for _, connection := range connections {
			if connection.Verified {
				ownerID = connection.UserID
			}
			if connection.UserID == requesterID {
				linked = true
			}
		}
	}

	if ownerID != "" {
		if theme, ok := selected(ctx, db, ownerID, true); ok {
			return theme, false
		}
	}
	if requesterID != "" && requesterID != ownerID {
		if theme, ok := selected(ctx, db, requesterID, linked); ok {
			return theme, false
		}
	}
	// A promotion can feature a paid theme for everyone.
	if theme, ok := Get(constants.HighlightedTheme); ok && theme.personal == nil {
		return theme, true
	}
	return Default, false
}

func selected(ctx context.Context, db database.Client, userID string, linked bool) (Theme, bool) {
	preference, err := db.GetUserContentByType(ctx, userID, models.UserContentTypeThemePreference)
	if err != nil {
		if !database.IsNotFound(err) {
			log.Err(err).Str("user", userID).Msg("failed to get a theme preference")
		}
		return Theme{}, false
	}
	theme, ok := Get(string(preference.Value))
	if !ok || (!linked && (theme.personal != nil || theme.ProductID != "")) {
		return Theme{}, false
	}
	if err := theme.checkAccess(ctx, db, userID); err != nil {
		if err != ErrLocked {
			log.Err(err).Str("user", userID).Str("theme", theme.ID).Msg("failed to check access to a theme")
		}
		return Theme{}, false
	}
	if theme.personal == nil {
		return theme, true
	}
	loaded, err := theme.personal(ctx, db, userID)
	if err != nil && !database.IsNotFound(err) {
		log.Err(err).Str("user", userID).Str("theme", theme.ID).Msg("failed to load a theme")
	}
	return loaded, err == nil
}
