package rest

import (
	"context"
	"net/http"

	"github.com/bwmarrin/discordgo"
	"github.com/cufee/aftermath/internal/discord"
)

func (c *Client) ApplicationID() string {
	return c.applicationID
}

// do rebuilds the request after rate limiting. Check the lock on every attempt.
func guarded(check func() error, req func() (*http.Request, error)) func() (*http.Request, error) {
	return func() (*http.Request, error) {
		if err := check(); err != nil {
			return nil, err
		}
		return req()
	}
}

func (c *Client) CreateGlobalApplicationCommand(ctx context.Context, data discord.ApplicationCommand, check func() error) (discord.ApplicationCommand, error) {
	req, err := c.request("POST", discordgo.EndpointApplicationGlobalCommands(c.applicationID), data)
	if err != nil {
		return discord.ApplicationCommand{}, err
	}
	var command discord.ApplicationCommand
	return command, c.do(ctx, "create_global_application_command", guarded(check, req), &command)
}

func (c *Client) GetGlobalApplicationCommands(ctx context.Context) ([]discord.ApplicationCommand, error) {
	req, err := c.request("GET", discordgo.EndpointApplicationGlobalCommands(c.applicationID), nil)
	if err != nil {
		return nil, err
	}

	var data []discord.ApplicationCommand
	return data, c.do(ctx, "get_global_application_commands", req, &data)
}

func (c *Client) UpdateGlobalApplicationCommand(ctx context.Context, id string, data discord.ApplicationCommand, check func() error) (discord.ApplicationCommand, error) {
	req, err := c.request("PATCH", discordgo.EndpointApplicationGlobalCommand(c.applicationID, id), data)
	if err != nil {
		return discord.ApplicationCommand{}, err
	}
	var command discord.ApplicationCommand
	return command, c.do(ctx, "update_global_application_command", guarded(check, req), &command)
}

func (c *Client) DeleteGlobalApplicationCommand(ctx context.Context, id string, check func() error) error {
	req, err := c.request("DELETE", discordgo.EndpointApplicationGlobalCommand(c.applicationID, id), nil)
	if err != nil {
		return err
	}
	return c.do(ctx, "delete_global_application_command", guarded(check, req), nil)
}
