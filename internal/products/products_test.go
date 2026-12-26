package products

import (
	"testing"

	"github.com/cufee/aftermath/internal/constants"
	"github.com/stretchr/testify/require"
)

func TestForSale(t *testing.T) {
	skus, url := constants.DiscordProductSKUs, constants.RemoteRenderURL
	t.Cleanup(func() { constants.DiscordProductSKUs, constants.RemoteRenderURL = skus, url })

	constants.RemoteRenderURL = "http://render"
	constants.DiscordProductSKUs = map[string][]string{"removed": {"sku"}}
	require.Empty(t, ForSale())
	_, ok := Get("removed")
	require.False(t, ok)

	constants.DiscordProductSKUs[WinterTheme] = []string{"current", "previous"}
	require.Equal(t, []Product{{ID: WinterTheme, Slug: "operation-snowstorm", DiscordSKU: "current"}}, ForSale())

	constants.RemoteRenderURL = ""
	require.Empty(t, ForSale())
	product, ok := Get(WinterTheme)
	require.True(t, ok)
	require.Empty(t, product.DiscordSKU)
}
