package themes

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/logic"
	"github.com/cufee/aftermath/internal/products"
	"github.com/cufee/aftermath/internal/stats/render"
	renderv1 "github.com/cufee/aftermath/proto/aftermath/render/v1"
	"github.com/cufee/aftermath/proto/aftermath/render/v1/renderv1connect"
	winterv1 "github.com/cufee/aftermath/proto/aftermath/render/winter/v1"
	"github.com/cufee/aftermath/proto/aftermath/render/winter/v1/winterv1connect"
)

type contentDB struct {
	database.Client
	content map[string]map[models.UserContentType][]byte
}

func (db contentDB) FindUserConnections(context.Context, ...database.ConnectionQueryOption) ([]models.UserConnection, error) {
	return []models.UserConnection{{UserID: "owner", Verified: true}}, nil
}

func (db contentDB) GetUserEntitlements(_ context.Context, userID string) (models.UserEntitlements, error) {
	return models.UserEntitlements{models.NewGrant(userID, products.WinterTheme)}, nil
}

func (db contentDB) GetUserContentByType(_ context.Context, userID string, kind models.UserContentType) (models.UserContent, error) {
	value, ok := db.content[userID][kind]
	if !ok {
		return models.UserContent{}, database.ErrNotFound
	}
	return models.UserContent{Value: value}, nil
}

func (db contentDB) ReplaceUserContent(_ context.Context, content models.UserContent) (models.UserContent, error) {
	db.content[content.UserID][content.Type] = content.Value
	return content, nil
}

type fakeRenderer struct{ options *renderv1.Options }

func (r *fakeRenderer) Session(_ context.Context, request *renderv1.SessionRequest) (*renderv1.SessionResponse, error) {
	r.options = request.GetOptions()
	return &renderv1.SessionResponse{Image: &renderv1.Image{MediaType: "image/png", Data: []byte("png")}}, nil
}

func (r *fakeRenderer) Career(context.Context, *renderv1.CareerRequest) (*renderv1.CareerResponse, error) {
	return &renderv1.CareerResponse{}, nil
}

func (r *fakeRenderer) ListTanks(context.Context, *winterv1.ListTanksRequest) (*winterv1.ListTanksResponse, error) {
	return &winterv1.ListTanksResponse{Tanks: []*winterv1.Tank{{Id: "tiger", Name: "Tiger I", Tier: 7}, {Id: "is7", Name: "IS-7", Tier: 10}}}, nil
}

func newFakeRenderer(t *testing.T) (string, *fakeRenderer) {
	service := &fakeRenderer{}
	mux := http.NewServeMux()
	mux.Handle(renderv1connect.NewRenderServiceHandler(service))
	mux.Handle(winterv1connect.NewWinterServiceHandler(service))
	server := httptest.NewUnstartedServer(mux)
	server.Config.Protocols = new(http.Protocols)
	server.Config.Protocols.SetUnencryptedHTTP2(true)
	server.Start()
	t.Cleanup(server.Close)
	return server.URL, service
}

func TestWinterSettings(t *testing.T) {
	url, service := newFakeRenderer(t)
	all := All
	t.Cleanup(func() { All = all })
	winter := Winter(url)
	All = []Theme{Default, winter}

	owner := map[models.UserContentType][]byte{models.UserContentTypeThemePreference: []byte(winter.ID)}
	db := contentDB{content: map[string]map[models.UserContentType][]byte{"owner": owner}}
	draw := func() *winterv1.Theme {
		t.Helper()
		theme, _ := Select(t.Context(), db, "account", "viewer")
		require.Equal(t, winter.ID, theme.ID)
		_, err := theme.Session(t.Context(), render.Session{})
		require.NoError(t, err)
		return service.options.GetWinter()
	}

	drawn := draw()
	require.Nil(t, drawn.TankId)
	require.Nil(t, drawn.CamoImage)

	require.NoError(t, SaveValue(t.Context(), db, "owner", winterTank{}, []byte("is7")))
	require.Equal(t, "is7", draw().GetTankId())

	// the preview has the saved tank and the new camo, but does not save it
	_, err := winter.Preview(t.Context(), db, "owner", Values{winterCamo{}.Key(): []byte("new")}, render.Session{})
	require.NoError(t, err)
	require.Equal(t, "is7", service.options.GetWinter().GetTankId())
	require.Equal(t, []byte("new"), service.options.GetWinter().GetCamoImage())
	require.Nil(t, draw().CamoImage)

	require.NoError(t, SaveValue(t.Context(), db, "owner", winterCamo{}, []byte("camo")))
	require.Equal(t, []byte("camo"), draw().GetCamoImage())

	// nobody else's cards change
	_, err = winter.Session(t.Context(), render.Session{})
	require.NoError(t, err)
	require.Nil(t, service.options.GetWinter().TankId)
}

func TestWinterTanks(t *testing.T) {
	url, _ := newFakeRenderer(t)
	choices, err := Winter(url).Settings()[0].(ChoiceSetting).Choices(t.Context())
	require.NoError(t, err)
	require.Equal(t, []Choice{{Value: "tiger", Name: "VII Tiger I"}, {Value: "is7", Name: "X IS-7"}}, choices)
}

func TestPrepareImages(t *testing.T) {
	file := func(width, height int) []byte {
		var buf bytes.Buffer
		require.NoError(t, png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, width, height))))
		return buf.Bytes()
	}

	upload := file(900, 600)
	value, err := winterCamo{}.Prepare(upload)
	require.NoError(t, err)
	require.Equal(t, upload, value)
	_, err = winterCamo{}.Prepare(file(4097, 1))
	require.Error(t, err)
	_, err = winterCamo{}.Prepare(upload[:len(upload)/2])
	require.Error(t, err)

	value, err = backgroundImage{}.Prepare(upload)
	require.NoError(t, err)
	img, err := logic.UserContentToImage(models.UserContent{Value: value})
	require.NoError(t, err)
	require.Equal(t, image.Rect(0, 0, 300, 300), img.Bounds())
}

func TestFindSetting(t *testing.T) {
	theme, setting, ok := FindSetting(models.UserContentTypePersonalBackground)
	require.True(t, ok)
	require.Equal(t, Background.ID, theme.ID)
	require.Equal(t, backgroundImage{}, setting)
	_, _, ok = FindSetting("unknown")
	require.False(t, ok)
}
