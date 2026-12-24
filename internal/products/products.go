// Package products lists everything a user can own.
package products

import "slices"

type Product struct {
	ID string // saved on entitlements, do not change
}

const Supporter = "supporter"

var catalog = []Product{
	{ID: Supporter},
}

func All() []Product {
	return slices.Clone(catalog)
}

func Get(id string) (Product, bool) {
	i := slices.IndexFunc(catalog, func(p Product) bool { return p.ID == id })
	if i < 0 {
		return Product{}, false
	}
	return catalog[i], true
}
