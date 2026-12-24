package common

import (
	"encoding/json"
	"testing"

	"github.com/matryer/is"
)

func TestPremiumButtonJSON(t *testing.T) {
	is := is.New(t)
	data, err := json.Marshal(PremiumButton{SKUID: "1"})
	is.NoErr(err)
	is.Equal(string(data), `{"sku_id":"1","style":6,"type":2}`)
}
