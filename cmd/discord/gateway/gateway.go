package gateway

import (
	"context"
	"errors"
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
)

// A replica answers a shard's events only while it holds the shard's lease in the database.
// It renews every leaseRenew and stops answering leaseFence after the start of its last
// successful renewal, well before the lease (leaseTTL) can pass to another replica.
const (
	leaseRenew = time.Second * 2
	leaseTTL   = time.Second * 15
	leaseFence = time.Second * 10
	// The fence assumes the database clock never steps forward more than leaseTTL - leaseFence.
	// Discord allows one identify per 5 seconds per max_concurrency bucket.
	identifySpacing = time.Second * 5
	// Refuse fresh identifies when the daily budget runs this low; running out resets the token.
	minIdentifiesLeft = 100
	// Give a shard up when it cannot connect for this long, so its lease expires and any replica retries.
	connectTimeout = time.Second * 30
)

var _ Client = &gatewayClient{}

type Client interface {
	discord.Commander

	Connect() error
	Disconnect() error
	Handler(fn any)
	SetStatus(status status, text string, emoji *discordgo.Emoji) error
}

type shard struct {
	id        int
	epoch     int64
	session   *discordgo.Session
	ready     bool // the session reached READY, so opening it again resumes instead of identifying
	opening   bool
	connected bool
	drops     int       // disconnects seen, so one that lands while Open runs is not missed
	downSince time.Time // when the shard was claimed or last lost its connection
	renewedAt time.Time // start of the last successful claim or renewal
}

// fenced reports whether this replica must stop answering the shard. It checks both the
// monotonic and the wall clock, so a replica that was frozen or suspended fences on waking.
func (sh *shard) fenced() bool {
	return time.Since(sh.renewedAt) >= leaseFence || time.Now().Round(0).Sub(sh.renewedAt.Round(0)) >= leaseFence
}

type gatewayClient struct {
	core       core.Client
	owner      string // this replica's name on the leases it holds
	token      string
	intent     discordgo.Intent
	shardCount int
	api        *discordgo.Session // REST only, for /gateway/bot

	rest       *rest.Client
	commands   []builder.Command
	middleware []middleware.MiddlewareFunc
	handlers   []any

	mx      sync.Mutex
	shards  map[int]*shard
	status  *discordgo.UpdateStatusData
	stopped bool
	stop    chan struct{}
	loops   sync.WaitGroup
}

func NewClient(core core.Client, token string, intent discordgo.Intent, restOpts ...rest.ClientOption) (*gatewayClient, error) {
	api, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, err
	}
	info, err := api.GatewayBot()
	if err != nil {
		return nil, errors.Join(errors.New("failed to fetch the recommended shard count"), err)
	}
	// Every replica must use the same count: pin DISCORD_SHARD_COUNT before running two replicas.
	shardCount := info.Shards
	if constants.DiscordShardCount > 0 {
		shardCount = constants.DiscordShardCount
	}
	logger := log.Info()
	if info.Shards > shardCount {
		logger = log.Error()
	}
	logger.Int("recommended", info.Shards).Int("shards", shardCount).Int("identifiesLeft", info.SessionStartLimit.Remaining).Int("identifiesTotal", info.SessionStartLimit.Total).Int("maxConcurrency", info.SessionStartLimit.MaxConcurrency).Msg("discord gateway shard count")

	rest, err := rest.NewClient(token, restOpts...)
	if err != nil {
		return nil, errors.Join(errors.New("failed to create a new rest client"), err)
	}

	return &gatewayClient{
		core:       core,
		owner:      constants.InstanceID,
		token:      token,
		intent:     intent,
		shardCount: shardCount,
		api:        api,
		rest:       rest,
		shards:     make(map[int]*shard),
		stop:       make(chan struct{}),
	}, nil
}

// Connect starts claiming shard leases and connecting the shards this replica wins. It returns at once.
func (c *gatewayClient) Connect() error {
	c.loops.Add(2)
	go c.every(leaseRenew, c.renewLeases)
	go c.every(leaseRenew, c.claimAndConnect)
	return nil
}

// Disconnect releases this replica's shard leases so another replica takes them at once, then closes the shards.
func (c *gatewayClient) Disconnect() error {
	c.mx.Lock()
	c.stopped = true
	shards := c.shards
	c.shards = make(map[int]*shard) // from here on, events on these shards are ignored
	c.mx.Unlock()
	close(c.stop)
	waitFor(&c.loops, time.Second*5) // a claim in flight must land before the release

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	err := c.core.Database().ReleaseShardLeases(ctx, c.owner)

	// Close can block behind a stuck handshake inside discordgo, so do not wait on it for long.
	var closing sync.WaitGroup
	for _, sh := range shards {
		closing.Add(1)
		go func() { defer closing.Done(); c.closeSession(sh) }()
	}
	waitFor(&closing, time.Second*3)
	return err
}

func waitFor(wg *sync.WaitGroup, timeout time.Duration) {
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(timeout):
	}
}

func (c *gatewayClient) every(interval time.Duration, fn func()) {
	defer c.loops.Done()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		fn()
		select {
		case <-c.stop:
			return
		case <-ticker.C:
		}
	}
}

// Admit and track the handler under the same lock Disconnect takes to stop admission.
func (c *gatewayClient) beginEvent(s *discordgo.Session) bool {
	c.mx.Lock()
	defer c.mx.Unlock()
	sh := c.shards[s.ShardID]
	if sh == nil || sh.session != s || sh.fenced() {
		return false
	}
	c.core.Background().Add(1)
	return true
}

// drop forgets a shard, so its events are ignored at once, and closes its session.
func (c *gatewayClient) drop(sh *shard, reason string) {
	c.mx.Lock()
	if c.shards[sh.id] == sh {
		delete(c.shards, sh.id)
	}
	c.mx.Unlock()
	log.Warn().Int("shard", sh.id).Int64("epoch", sh.epoch).Str("reason", reason).Msg("dropped a discord gateway shard")
	go c.closeSession(sh)
}

func (c *gatewayClient) closeSession(sh *shard) {
	c.mx.Lock()
	session := sh.session
	c.mx.Unlock()
	if session != nil {
		_ = session.Close()
	}
}

func (c *gatewayClient) renewLeases() {
	c.mx.Lock()
	var owned []*shard
	for _, sh := range c.shards {
		owned = append(owned, sh)
	}
	c.mx.Unlock()

	for _, sh := range owned {
		c.mx.Lock()
		stuck := !sh.connected && time.Since(sh.downSince) > connectTimeout
		c.mx.Unlock()
		if stuck {
			c.drop(sh, "could not connect for 30 s")
			continue
		}

		start := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), leaseRenew)
		renewed, err := c.core.Database().RenewShardLease(ctx, sh.id, c.shardCount, c.owner, sh.epoch, leaseTTL)
		cancel()
		switch {
		case err != nil:
			// Keep the socket and stay fenced: the next renewal resumes answering without a new identify.
			log.Err(err).Int("shard", sh.id).Msg("failed to renew a discord gateway shard lease")
		case !renewed:
			c.drop(sh, "another replica took the lease")
		default:
			c.mx.Lock()
			sh.renewedAt = start
			c.mx.Unlock()
		}
	}
}

func (c *gatewayClient) claimAndConnect() {
	for id := range c.shardCount {
		c.mx.Lock()
		sh, stopped := c.shards[id], c.stopped
		c.mx.Unlock()
		if stopped {
			return
		}

		if sh == nil {
			claimedAt := time.Now()
			ctx, cancel := context.WithTimeout(context.Background(), leaseRenew)
			epoch, claimed, err := c.core.Database().ClaimShardLease(ctx, id, c.shardCount, c.owner, leaseTTL)
			cancel()
			if err != nil {
				log.Err(err).Int("shard", id).Msg("failed to claim a discord gateway shard lease")
			}
			if !claimed {
				continue
			}
			sh = &shard{id: id, epoch: epoch, renewedAt: claimedAt, downSince: claimedAt}
			c.mx.Lock()
			if !c.stopped {
				c.shards[id] = sh
			}
			c.mx.Unlock()
			log.Info().Int("shard", id).Int64("epoch", epoch).Msg("claimed a discord gateway shard")
		}

		// Connect in the background: a stuck handshake must not hold up claims of other shards.
		c.mx.Lock()
		start := c.shards[id] == sh && !sh.connected && !sh.opening
		sh.opening = sh.opening || start
		c.mx.Unlock()
		if start {
			go c.open(sh)
		}
	}
}

// open connects a shard. A session that reached READY before resumes, and Discord replays what it
// missed. Otherwise open identifies a new session, which replays nothing and spends identify budget.
func (c *gatewayClient) open(sh *shard) {
	defer func() {
		c.mx.Lock()
		sh.opening = false
		c.mx.Unlock()
	}()

	c.mx.Lock()
	session := sh.session
	if !sh.ready {
		session = nil
	}
	c.mx.Unlock()
	if session == nil {
		var err error
		session, err = c.newSession(sh)
		if err != nil {
			log.Err(err).Int("shard", sh.id).Msg("failed to start a discord gateway session")
		}
		if session == nil {
			return
		}
	}

	c.mx.Lock()
	drops := sh.drops
	c.mx.Unlock()
	err := session.Open()
	if err != nil && !errors.Is(err, discordgo.ErrWSAlreadyOpen) {
		log.Err(err).Int("shard", sh.id).Msg("failed to connect a discord gateway shard")
		c.mx.Lock()
		sh.ready = false // identify afresh next time instead of retrying a session Discord may have ended
		c.mx.Unlock()
		return
	}

	c.mx.Lock()
	current := c.shards[sh.id] == sh && sh.session == session
	if current {
		sh.ready = true
		sh.connected = sh.drops == drops // a disconnect during Open means the next poll tries again
	}
	status := c.status
	c.mx.Unlock()
	if !current {
		go session.Close() // dropped or stopped while connecting
		return
	}
	log.Info().Int("shard", sh.id).Int64("epoch", sh.epoch).Msg("connected a discord gateway shard")
	if status != nil {
		if err := session.UpdateStatusComplex(*status); err != nil {
			log.Err(err).Int("shard", sh.id).Msg("failed to update gateway status")
		}
	}
}

// newSession checks the daily identify budget, waits for the identify slot every replica shares,
// and creates a session for sh. It returns nil when sh stops being this replica's first.
func (c *gatewayClient) newSession(sh *shard) (*discordgo.Session, error) {
	info, err := c.api.GatewayBot()
	if err != nil {
		return nil, errors.Join(errors.New("failed to check the discord identify budget"), err)
	}
	if info.SessionStartLimit.Remaining < minIdentifiesLeft {
		log.Error().Int("shard", sh.id).Int("identifiesLeft", info.SessionStartLimit.Remaining).Msg("not identifying a discord gateway shard: identify budget too low")
		return nil, nil
	}

	for {
		c.mx.Lock()
		current := c.shards[sh.id] == sh
		c.mx.Unlock()
		if !current {
			return nil, nil
		}
		ctx, cancel := context.WithTimeout(context.Background(), leaseRenew)
		claimed, err := c.core.Database().ClaimIdentifySlot(ctx, identifySpacing)
		cancel()
		if err != nil {
			return nil, err
		}
		if claimed {
			break
		}
		select {
		case <-c.stop:
			return nil, nil
		case <-time.After(time.Second):
		}
	}

	session, err := discordgo.New("Bot " + c.token)
	if err != nil {
		return nil, err
	}
	session.ShardID = sh.id
	session.ShardCount = c.shardCount
	session.Identify.Intents = c.intent
	session.ShouldReconnectOnError = false // this client decides when to reconnect, while it holds the lease
	for _, handler := range c.handlers {
		session.AddHandler(handler)
	}
	session.AddHandler(func(s *discordgo.Session, _ *discordgo.Disconnect) {
		c.mx.Lock()
		defer c.mx.Unlock()
		if sh.session != s {
			return
		}
		if sh.connected {
			sh.downSince = time.Now()
		}
		sh.connected = false
		sh.drops++
	})
	c.mx.Lock()
	sh.session = session
	c.mx.Unlock()
	return session, nil
}

func (c *gatewayClient) Rest() *rest.Client {
	return c.rest
}

// Handler registers an event handler for every shard. Call it before Connect.
func (c *gatewayClient) Handler(fn any) {
	c.handlers = append(c.handlers, fn)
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

// SetStatus sets the presence on every shard this replica holds, and on shards it connects later.
func (c *gatewayClient) SetStatus(status status, text string, emoji *discordgo.Emoji) error {
	var data discordgo.UpdateStatusData
	switch status {
	default:
		return errors.New("invalid status provided")

	case StatusListening:
		data = discordgo.UpdateStatusData{Status: string(discordgo.StatusOnline), Activities: activity(text, emoji, discordgo.ActivityTypeListening)}
	case StatusWatching:
		data = discordgo.UpdateStatusData{Status: string(discordgo.StatusOnline), Activities: activity(text, emoji, discordgo.ActivityTypeWatching)}

	case StatusYellow:
		data = discordgo.UpdateStatusData{Status: string(discordgo.StatusIdle), Activities: activity(text, emoji, discordgo.ActivityTypeCustom)}
	case StatusGreen:
		data = discordgo.UpdateStatusData{Status: string(discordgo.StatusOnline), Activities: activity(text, emoji, discordgo.ActivityTypeCustom)}
	case StatusRed:
		data = discordgo.UpdateStatusData{Status: string(discordgo.StatusDoNotDisturb), Activities: activity(text, emoji, discordgo.ActivityTypeCustom)}

	case StatusCustom:
		data = discordgo.UpdateStatusData{Status: string(discordgo.StatusOnline), Activities: activity(text, emoji, discordgo.ActivityTypeCustom)}
	}

	c.mx.Lock()
	c.status = &data
	var sessions []*discordgo.Session
	for _, sh := range c.shards {
		if sh.connected {
			sessions = append(sessions, sh.session)
		}
	}
	c.mx.Unlock()

	var errs []error
	for _, session := range sessions {
		errs = append(errs, session.UpdateStatusComplex(data))
	}
	return errors.Join(errs...)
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
