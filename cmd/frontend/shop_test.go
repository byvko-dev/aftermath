package frontend

import (
	"io/fs"
	"testing"

	"github.com/cufee/aftermath/internal/products"
	"github.com/matryer/is"
)

func TestProductsHaveAPageAndABanner(t *testing.T) {
	slugs := make(map[string]bool)
	for _, product := range products.All() {
		t.Run(product.ID, func(t *testing.T) {
			is := is.New(t)
			is.True(product.Slug != "")
			is.True(!slugs[product.Slug])
			slugs[product.Slug] = true
			_, err := fs.Stat(publicFS, "public/shop/"+product.Slug+"/hero.webp")
			is.NoErr(err)
		})
	}
}
