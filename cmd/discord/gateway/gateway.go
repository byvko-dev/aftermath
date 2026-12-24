package gateway

import (
	"context"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/cufee/aftermath/cmd/core"
	"github.com/cufee/aftermath/cmd/discord"
	"github.com/cufee/aftermath/cmd/discord/commands/builder"
	"github.com/cufee/aftermath/cmd/discord/logic"
	"github.com/cufee/aftermath/cmd/discord/middleware"
	"github.com/cufee/aftermath/cmd/discord/rest"
	"github.com/cufee/aftermath/internal/constants"
	"github.com/cufee/aftermath/internal/log"
	"github.com/lucsky/cuid"
	"github.com/pkg/errors"
	"github.com/servusdei2018/shards/v2"
)

var _ Client = &gatewayClient{}

type Client interface {
	discord.Commander

	Run(context.Context, context.CancelFunc)
	Handler(fn any)
	Rest() *rest.Client
	SetStatus(status status, text string, emoji *discordgo.Emoji) error
}

type gatewayClient struct {
	core core.Client

	manager *shards.Manager
	mu      sync.Mutex
	renewed time.Time

	rest       *rest.Client
	commands   []builder.Command
	middleware []middleware.MiddlewareFunc
}

func NewClient(core core.Client, token string, intent discordgo.Intent, restOpts ...rest.ClientOption) (*gatewayClient, error) {
	mgr, err := shards.New("Bot " + token)
	if err != nil {
		return nil, err
	}
	mgr.RegisterIntent(intent)

	rest, err := rest.NewClient(token, restOpts...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create a new rest client")
	}

	return &gatewayClient{
		manager: mgr,
		core:    core,
		rest:    rest,
	}, nil
}

// Fence event admission before the database's 15s lease can expire, including
// after a suspended process wakes up with a paused monotonic clock.
func fenced(renewed time.Time) bool {
	return time.Since(renewed) >= 10*time.Second || time.Now().Round(0).Sub(renewed.Round(0)) >= 10*time.Second
}

func (c *gatewayClient) beginEvent() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if fenced(c.renewed) {
		return false
	}
	c.core.Background().Add(1)
	return true
}

// Run starts the existing manager once, on the elected replica. discordgo cannot
// cancel an in-flight reconnect, so losing ownership drains and exits this process.
func (c *gatewayClient) Run(ctx context.Context, stop context.CancelFunc) {
	owner := cuid.New()
	db := c.core.Database()
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	defer func() {
		if c.renewed.IsZero() {
			return
		}
		c.mu.Lock()
		c.renewed = time.Time{}
		c.mu.Unlock()
		stop()
		release, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := db.ReleaseGateway(release, constants.DiscordBotUserID, owner); err != nil {
			log.Err(err).Msg("failed to release gateway lease")
		}
		if err := c.manager.Shutdown(); err != nil {
			log.Err(err).Msg("gateway shutdown failed")
		}
	}()
	for ctx.Err() == nil {
		now := time.Now()
		active := !c.renewed.IsZero()
		attempt, cancel := context.WithTimeout(ctx, 2*time.Second)
		held, err := db.HoldGateway(attempt, constants.DiscordBotUserID, owner)
		cancel()
		if err != nil {
			// Database outages fence events, but only confirmed ownership loss requires exit.
			log.Err(err).Msg("gateway lease unavailable")
		} else if held && !fenced(now) {
			c.mu.Lock()
			c.renewed = now
			c.mu.Unlock()
			if !active && ctx.Err() == nil {
				go c.connect(ctx, stop)
			}
		} else if !held && active {
			log.Error().Msg("lost gateway lease")
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// discordgo holds the session lock during a handshake without a deadline.
// Don't keep renewing forever if startup or a later reconnect gets stuck.
func (c *gatewayClient) connect(ctx context.Context, stop context.CancelFunc) {
	watchdog := time.AfterFunc(2*time.Minute, func() {
		log.Error().Msg("gateway stopped responding")
		stop()
	})
	defer watchdog.Stop()
	if err := c.manager.Start(); err != nil {
		log.Err(err).Msg("gateway startup failed")
		stop()
		return
	}
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			// Probe the handshake lock, not Discord availability. Normal reconnect
			// backoff leaves the lock free and should not restart the web server.
			for _, shard := range c.manager.Shards {
				shard.Session.RLock()
				shard.Session.RUnlock()
			}
			watchdog.Reset(2 * time.Minute)
		}
	}
}

func (c *gatewayClient) Rest() *rest.Client {
	return c.rest
}

func (c *gatewayClient) Handler(fn any) {
	c.manager.AddHandler(fn)
}

/*
Loads commands into the router, does not update bot commands through Discord API
*/
func (c *gatewayClient) LoadCommands(commands ...builder.Command) {
	c.commands = append(c.commands, commands...)
}

/*
Loads interactions into the router
*/
func (c *gatewayClient) LoadMiddleware(middleware ...middleware.MiddlewareFunc) {
	c.middleware = append(c.middleware, middleware...)
}

/*
Loads interactions into the router
*/
func (c *gatewayClient) UpdateLoadedCommands(ctx context.Context) error {
	return logic.UpdateCommands(ctx, c.core.Database(), c.rest, c.commands)
}

type status int

const (
	StatusListening = iota
	StatusWatching  = iota

	StatusCustom = iota
	StatusYellow = iota
	StatusGreen  = iota
	StatusRed    = iota
)

func (c *gatewayClient) SetStatus(status status, text string, emoji *discordgo.Emoji) error {
	session := c.manager.SessionForDM()
	if session == nil {
		return nil // standby
	}

	switch status {
	default:
		return errors.New("invalid status provided")

	case StatusListening:
		return session.UpdateStatusComplex(discordgo.UpdateStatusData{Status: string(discordgo.StatusOnline), Activities: activity(text, emoji, discordgo.ActivityTypeListening)})
	case StatusWatching:
		return session.UpdateStatusComplex(discordgo.UpdateStatusData{Status: string(discordgo.StatusOnline), Activities: activity(text, emoji, discordgo.ActivityTypeWatching)})

	case StatusYellow:
		return session.UpdateStatusComplex(discordgo.UpdateStatusData{Status: string(discordgo.StatusIdle), Activities: activity(text, emoji, discordgo.ActivityTypeCustom)})
	case StatusGreen:
		return session.UpdateStatusComplex(discordgo.UpdateStatusData{Status: string(discordgo.StatusOnline), Activities: activity(text, emoji, discordgo.ActivityTypeCustom)})
	case StatusRed:
		return session.UpdateStatusComplex(discordgo.UpdateStatusData{Status: string(discordgo.StatusDoNotDisturb), Activities: activity(text, emoji, discordgo.ActivityTypeCustom)})

	case StatusCustom:
		return session.UpdateStatusComplex(discordgo.UpdateStatusData{Status: string(discordgo.StatusOnline), Activities: activity(text, emoji, discordgo.ActivityTypeCustom)})
	}
}

func activity(text string, emoji *discordgo.Emoji, at discordgo.ActivityType) []*discordgo.Activity {
	a := discordgo.Activity{
		Name:  text,
		State: text,
		Type:  at,
	}
	if emoji != nil {
		a.Emoji = *emoji
	}
	return []*discordgo.Activity{&a}
}
