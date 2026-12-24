package routes

import (
	"context"
	"strings"
	"testing"

	"github.com/matryer/is"
)

func TestShopOwnedState(t *testing.T) {
	is := is.New(t)
	render := func(props shopProps) string {
		var b strings.Builder
		is.NoErr(shop("message", props).Render(context.Background(), &b))
		return b.String()
	}

	product := shopProduct{name: "Winter", url: "https://discord.com/store"}
	guest := render(shopProps{products: []shopProduct{product}})
	is.True(strings.Contains(guest, product.url))
	is.True(strings.Contains(guest, "Log in"))
	is.True(!strings.Contains(guest, "Owned"))

	product.owned = true
	owner := render(shopProps{products: []shopProduct{product}, authenticated: true})
	is.True(!strings.Contains(owner, product.url)) // cannot buy it again
	is.True(strings.Contains(owner, "Owned"))
	is.True(!strings.Contains(owner, "Verify a Blitz account"))
	is.True(!strings.Contains(owner, "Log in"))
}
