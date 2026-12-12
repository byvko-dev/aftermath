package database

import (
	"testing"

	"github.com/matryer/is"
)

func TestGatewayTakeover(t *testing.T) {
	c := MustTestClient(t)
	ctx, bot := t.Context(), t.Name()
	defer c.db.Exec(`DELETE FROM gateway_lease WHERE bot = $1`, bot)
	is := is.New(t)
	hold := func(owner string, want bool) {
		ok, err := c.HoldGateway(ctx, bot, owner)
		is.NoErr(err)
		is.Equal(ok, want)
	}
	hold("a", true)
	hold("a", true)
	hold("b", false)
	_, err := c.db.Exec(`UPDATE gateway_lease SET expires_at = now() WHERE bot = $1`, bot)
	is.NoErr(err)
	hold("b", true)
	is.NoErr(c.ReleaseGateway(ctx, bot, "a"))
	hold("a", false)
	is.NoErr(c.ReleaseGateway(ctx, bot, "b"))
	hold("a", true)
}
