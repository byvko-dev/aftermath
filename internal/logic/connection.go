package logic

import (
	"context"
	"errors"

	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
)

var ErrConnectionNotFound = errors.New("connection not found")

// Updates all user connections, marking them as not default unless the reference id matches the provided reference id
func UpdateDefaultUserConnection(ctx context.Context, db database.Client, userID string, referenceID string) (models.UserConnection, error) {
	if referenceID == "" {
		return models.UserConnection{}, errors.New("invalid reference id")
	}
	if userID == "" {
		return models.UserConnection{}, errors.New("invalid user id")
	}

	user, err := db.GetUserByID(ctx, userID, database.WithConnections())
	if err != nil {
		return models.UserConnection{}, err
	}

	var connection models.UserConnection
	for _, conn := range user.Connections {
		if conn.Type != models.ConnectionTypeWargaming {
			continue
		}
		if conn.ReferenceID == referenceID {
			connection = conn
		}

		conn.Selected = conn.ReferenceID == referenceID
		_, err := db.UpdateUserConnection(ctx, conn.ID, conn)
		if err != nil {
			if database.IsNotFound(err) {
				return models.UserConnection{}, ErrConnectionNotFound
			}
			return models.UserConnection{}, err
		}
	}

	if connection.ID == "" {
		return models.UserConnection{}, ErrConnectionNotFound
	}

	return connection, nil
}
