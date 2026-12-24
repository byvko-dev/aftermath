// Package products lists everything a user can own.
package products

import (
	"slices"
)

type Product struct {
	ID         string // saved on entitlements, do not change
	DiscordSKU string // empty when the product is off sale
}

const WinterTheme = "theme-winter"

func All() []Product {
	return []Product{{ID: WinterTheme}}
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
