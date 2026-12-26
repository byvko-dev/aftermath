package shop

import (
	"context"
	"strings"
	"testing"

	"github.com/matryer/is"
)

func TestShopOffersOnlyWhatIsNotOwned(t *testing.T) {
	is := is.New(t)
	render := func(props productProps) string {
		var b strings.Builder
		is.NoErr(snowstorm(props).Render(context.Background(), &b))
		return b.String()
	}

	const url = "https://discord.com/application-directory/1/store/2"
	guest := render(productProps{storeURL: url})
	is.True(strings.Contains(guest, url))
	is.True(!strings.Contains(guest, "You own this theme"))

	owner := render(productProps{storeURL: url, owned: true})
	is.True(!strings.Contains(owner, url)) // cannot buy it again
	is.True(strings.Contains(owner, "You own this theme"))
}

func TestIndexLinksToProducts(t *testing.T) {
	is := is.New(t)
	render := func(items ...listing) string {
		var b strings.Builder
		is.NoErr(index("message", items).Render(context.Background(), &b))
		return b.String()
	}

	page := render(listing{name: "One", path: "/shop/one"}, listing{name: "Two", path: "/shop/two", owned: true})
	is.True(strings.Contains(page, `href="/shop/one"`))
	is.True(strings.Contains(page, `href="/shop/two"`)) // owned products keep their page
	is.Equal(strings.Count(page, "Owned"), 1)
}
