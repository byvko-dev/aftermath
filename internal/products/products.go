// Package products lists everything a user can own.
package products

import (
	"slices"

	"github.com/cufee/aftermath/internal/constants"
)

type Product struct {
	ID         string // saved on entitlements, do not change
	Slug       string // in the address of its page on the website
	DiscordSKU string // empty when the product is off sale
}

const WinterTheme = "theme-winter"

func All() []Product {
	winter := Product{ID: WinterTheme, Slug: "operation-snowstorm"}
	skus := constants.DiscordProductSKUs[WinterTheme]
	if constants.RemoteRenderURL != "" && len(skus) > 0 {
		winter.DiscordSKU = skus[0]
	}
	return []Product{winter}
}

func ForSale() []Product {
	return slices.DeleteFunc(All(), func(p Product) bool { return p.DiscordSKU == "" })
}

func Get(id string) (Product, bool) {
	for _, product := range All() {
		if product.ID == id {
			return product, true
		}
	}
	return Product{}, false
}
