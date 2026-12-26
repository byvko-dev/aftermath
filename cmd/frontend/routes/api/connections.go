package api

import (
	"net/http"
	"slices"

	"github.com/a-h/templ"
	"github.com/cufee/aftermath/cmd/frontend/components/connections"
	"github.com/cufee/aftermath/cmd/frontend/handler"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
)

var RemoveConnection handler.Partial = func(ctx *handler.Context) (templ.Component, error) {
	user, err := ctx.SessionUser(database.WithConnections())
	if err != nil {
		return nil, ctx.Redirect("/login", http.StatusTemporaryRedirect)
	}

	connID := ctx.Path("connectionId")
	if connID == "" {
		return nil, ctx.Error("connection id path parameter is empty")
	}

	err = ctx.Database().DeleteUserConnection(ctx.Context, user.ID, connID)
	if err != nil {
		return nil, ctx.Err(err, "failed to delete a connection")
	}

	return linkedAccounts(ctx, slices.DeleteFunc(user.Connections, func(c models.UserConnection) bool { return c.ID == connID }))
}

var SetDefaultConnection handler.Partial = func(ctx *handler.Context) (templ.Component, error) {
	user, err := ctx.SessionUser(database.WithConnections())
	if err != nil {
		return nil, ctx.Redirect("/login", http.StatusTemporaryRedirect)
	}

	connID := ctx.Path("connectionId")
	if !slices.ContainsFunc(user.Connections, func(c models.UserConnection) bool { return c.ID == connID }) {
		ctx.SetStatus(http.StatusNotFound)
		return nil, ctx.Error("connection not found")
	}

	for i, conn := range user.Connections {
		conn.Selected = conn.ID == connID
		user.Connections[i], err = ctx.Database().UpdateUserConnection(ctx.Context, conn.ID, conn)
		if err != nil {
			return nil, ctx.Err(err, "failed to update a connection")
		}
	}
	return linkedAccounts(ctx, user.Connections)
}

func linkedAccounts(ctx *handler.Context, all []models.UserConnection) (templ.Component, error) {
	linked, err := connections.Linked(ctx.Context, ctx.Database(), all)
	if err != nil {
		return nil, ctx.Err(err, "failed to find connected accounts")
	}
	return connections.Accounts(linked), nil
}
