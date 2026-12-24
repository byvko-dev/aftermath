package constants

import (
	"testing"

	"github.com/matryer/is"
)

func TestParseProductSKUs(t *testing.T) {
	is := is.New(t)
	is.Equal(len(parseProductSKUs("")), 0)
	is.Equal(parseProductSKUs("theme-winter=1, theme-x=2,bad,=3,empty=,theme-winter=4"), map[string][]string{"theme-winter": {"1", "4"}, "theme-x": {"2"}})
}
