package frontend

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/cufee/aftermath/cmd/frontend/handler"
	"github.com/matryer/is"
)

func TestMissingAssetsAreNotCached(t *testing.T) {
	is := is.New(t)
	assets := handler.Chain(nil, NewAssetsHandler(fstest.MapFS{"shop/hero.webp": {Data: []byte("image")}}))
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		assets(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w
	}

	found := get("/assets/shop/hero.webp")
	is.Equal(found.Code, http.StatusOK)
	is.True(found.Header().Get("ETag") != "")

	missing := get("/assets/shop/new.webp")
	is.Equal(missing.Code, http.StatusNotFound)
	is.Equal(missing.Header().Get("Cache-Control"), "no-store")
}
