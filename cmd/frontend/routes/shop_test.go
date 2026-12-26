package routes

import (
	"context"
	"strings"
	"testing"

	"github.com/matryer/is"
)

func TestShopOffersOnlyWhatIsNotOwned(t *testing.T) {
	is := is.New(t)
	render := func(props shopProps) string {
		var b strings.Builder
		is.NoErr(shop(props).Render(context.Background(), &b))
		return b.String()
	}

	const url = "https://discord.com/application-directory/1/store/2"
	guest := render(shopProps{storeURL: url})
	is.True(strings.Contains(guest, url))
	is.True(!strings.Contains(guest, "You own this theme"))

	owner := render(shopProps{storeURL: url, owned: true})
	is.True(!strings.Contains(owner, url)) // cannot buy it again
	is.True(strings.Contains(owner, "You own this theme"))
}
