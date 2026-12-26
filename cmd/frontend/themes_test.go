package frontend

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"io/fs"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/cufee/aftermath/cmd/core"
	"github.com/cufee/aftermath/cmd/discord/rest"
	"github.com/cufee/aftermath/cmd/frontend/logic/auth"
	"github.com/cufee/aftermath/internal/constants"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/localization"
	"github.com/cufee/aftermath/internal/permissions"
	"github.com/cufee/aftermath/internal/products"
	"github.com/cufee/aftermath/internal/stats/render"
	"github.com/cufee/aftermath/internal/stats/render/themes"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/language"
)

var loadTexts = sync.OnceValue(func() error {
	return localization.LoadAssets(os.DirFS("../../static/localization"), ".")
})

type themesCore struct {
	core.Client
	db *themesDB
}

func (c themesCore) Database() database.Client { return c.db }

// themesDB has a user for every session id.
type themesDB struct {
	database.Client
	users    map[string]permissions.Permissions
	owned    map[string]string
	content  map[string]map[models.UserContentType]models.UserContent
	requests map[string][]models.ModerationRequest

	connections []models.UserConnection
	widgets     []models.WidgetOptions
}

func (db *themesDB) GetUserWidgetSettings(context.Context, string, []string) ([]models.WidgetOptions, error) {
	return db.widgets, nil
}

func (db *themesDB) GetAccounts(_ context.Context, ids []string) ([]models.Account, error) {
	var accounts []models.Account
	for _, id := range ids {
		accounts = append(accounts, models.Account{ID: id, Nickname: "account-" + id})
	}
	return accounts, nil
}

func (db *themesDB) UpdateUserConnection(_ context.Context, id string, connection models.UserConnection) (models.UserConnection, error) {
	for i := range db.connections {
		if db.connections[i].ID == id {
			db.connections[i] = connection
		}
	}
	return connection, nil
}

func (db *themesDB) DeleteUserConnection(_ context.Context, _, id string) error {
	db.connections = slices.DeleteFunc(slices.Clone(db.connections), func(c models.UserConnection) bool { return c.ID == id })
	return nil
}

func (db *themesDB) FindSession(_ context.Context, id string) (models.Session, error) {
	return models.Session{ID: id, UserID: id, ExpiresAt: time.Now().Add(100 * time.Hour)}, nil
}

func (db *themesDB) GetUserByID(_ context.Context, id string, _ ...database.UserQueryOption) (models.User, error) {
	return models.User{ID: id, Permissions: db.users[id], Connections: slices.Clone(db.connections)}, nil
}

func (db *themesDB) GetUserEntitlements(_ context.Context, id string) (models.UserEntitlements, error) {
	return models.UserEntitlements{models.NewGrant(id, db.owned[id])}, nil
}

func (db *themesDB) GetUserContentByType(_ context.Context, id string, kind models.UserContentType) (models.UserContent, error) {
	content, ok := db.content[id][kind]
	if !ok {
		return models.UserContent{}, database.ErrNotFound
	}
	return content, nil
}

func (db *themesDB) HasUserContent(_ context.Context, id string, kind models.UserContentType) (bool, error) {
	_, ok := db.content[id][kind]
	return ok, nil
}

func (db *themesDB) GetUserContent(_ context.Context, id string) (models.UserContent, error) {
	for _, all := range db.content {
		for _, content := range all {
			if content.ID == id {
				return content, nil
			}
		}
	}
	return models.UserContent{}, database.ErrNotFound
}

func (db *themesDB) ReplaceUserContent(_ context.Context, content models.UserContent) (models.UserContent, error) {
	content.ID = content.UserID + "-" + string(content.Type)
	if db.content[content.UserID] == nil {
		db.content[content.UserID] = make(map[models.UserContentType]models.UserContent)
	}
	db.content[content.UserID][content.Type] = content
	return content, nil
}

func (db *themesDB) DeleteUserContent(_ context.Context, id string, kind models.UserContentType) (bool, error) {
	delete(db.content[id], kind)
	return true, nil
}

func (db *themesDB) SetUserTheme(ctx context.Context, id string, theme *string) error {
	_, err := db.ReplaceUserContent(ctx, models.UserContent{UserID: id, Type: models.UserContentTypeThemePreference, Value: []byte(*theme)})
	return err
}

func (db *themesDB) FindUserModerationRequests(_ context.Context, id string, _ []string, _ []models.ModerationStatus, _ time.Time) ([]models.ModerationRequest, error) {
	return db.requests[id], nil
}

func (db *themesDB) CreateModerationRequest(_ context.Context, request models.ModerationRequest) (models.ModerationRequest, error) {
	request.CreatedAt = time.Now()
	db.requests[request.RequestorID] = append(db.requests[request.RequestorID], request)
	return request, nil
}

type fakeModerators struct{ messages int }

func (m *fakeModerators) CreateMessage(context.Context, string, discordgo.MessageSend, []rest.File) (discordgo.Message, error) {
	m.messages++
	return discordgo.Message{}, nil
}

// paintedTheme is drawn as the values of its settings.
type paintedTheme struct {
	render.Renderer
	values themes.Values
}

const (
	colorSetting   = models.UserContentTypeWinterTank
	patternSetting = models.UserContentTypeWinterCamo
)

func (p paintedTheme) theme() themes.Theme {
	return themes.Theme{ID: "painted", ProductID: products.WinterTheme, Renderer: p, Custom: p}
}

func (p paintedTheme) Settings() []themes.Setting {
	return []themes.Setting{colors{}, pattern{}}
}

func (p paintedTheme) Customize(values themes.Values) (themes.Theme, error) {
	return paintedTheme{values: values}.theme(), nil
}

func (p paintedTheme) Session(context.Context, render.Session) (render.Image, error) {
	return render.Image{Ext: "test", Data: append(p.values[colorSetting], p.values[patternSetting]...)}, nil
}

type colors struct{}

func (colors) Key() models.UserContentType { return colorSetting }
func (colors) Choices(context.Context) ([]themes.Choice, error) {
	return []themes.Choice{{Value: "red", Name: "Red"}}, nil
}

type pattern struct{}

func (pattern) Key() models.UserContentType         { return patternSetting }
func (pattern) Prepare(file []byte) ([]byte, error) { return file, nil }

type themesSite struct {
	*testing.T
	db         *themesDB
	moderators *fakeModerators
	mux        *http.ServeMux
}

func newThemesSite(t *testing.T) themesSite {
	require.NoError(t, loadTexts())
	all, skus := themes.All, constants.DiscordProductSKUs
	t.Cleanup(func() { themes.All, constants.DiscordProductSKUs = all, skus })
	themes.All = []themes.Theme{themes.Default, themes.Background, paintedTheme{}.theme()}
	constants.DiscordProductSKUs = nil // not for sale

	site := themesSite{T: t, moderators: &fakeModerators{}, mux: http.NewServeMux(), db: &themesDB{
		users:    map[string]permissions.Permissions{"owner": permissions.User, "guest": permissions.User, "banned": permissions.UseTextCommands},
		owned:    map[string]string{"owner": products.WinterTheme, "banned": products.WinterTheme},
		content:  make(map[string]map[models.UserContentType]models.UserContent),
		requests: make(map[string][]models.ModerationRequest),
	}}
	handlers, err := Handlers(themesCore{db: site.db}, site.moderators)
	require.NoError(t, err)
	for _, handler := range handlers {
		site.mux.Handle(handler.Path, handler.Func)
	}
	return site
}

func (s themesSite) do(user string, request *http.Request) *httptest.ResponseRecorder {
	request.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: user})
	response := httptest.NewRecorder()
	s.mux.ServeHTTP(response, request)
	return response
}

func (s themesSite) get(user, path string) *httptest.ResponseRecorder {
	return s.do(user, httptest.NewRequest(http.MethodGet, path, nil))
}

func (s themesSite) send(user, method, path string, form url.Values) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "/api/s/themes"+path, strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return s.do(user, request)
}

func (s themesSite) upload(user, path string, file []byte) *httptest.ResponseRecorder {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("image", "image.png")
	require.NoError(s, err)
	_, err = part.Write(file)
	require.NoError(s, err)
	require.NoError(s, form.Close())
	request := httptest.NewRequest(http.MethodPost, "/api/s/themes"+path, &body)
	request.Header.Set("Content-Type", form.FormDataContentType())
	return s.do(user, request)
}

func (s themesSite) value(user string, kind models.UserContentType) string {
	return string(s.db.content[user][kind].Value)
}

func TestSelectTheme(t *testing.T) {
	site := newThemesSite(t)
	pick := func(user, theme string) *httptest.ResponseRecorder {
		return site.send(user, http.MethodPut, "/selected/", url.Values{"theme": {theme}})
	}
	const selected = models.UserContentTypeThemePreference

	pick("guest", "painted")
	require.Empty(t, site.value("guest", selected))
	require.NotContains(t, site.get("guest", "/app/themes/").Body.String(), "painted")
	require.Equal(t, http.StatusTemporaryRedirect, site.get("guest", "/app/themes/painted/").Code)

	require.Empty(t, pick("owner", "painted").Header().Get("Location"))
	require.Equal(t, "painted", site.value("owner", selected))
	require.Contains(t, site.get("owner", "/app/themes/").Body.String(), `value="painted" checked`)

	// there is nothing to draw without an image yet
	require.Equal(t, "/app/themes/background", pick("owner", "background").Header().Get("Location"))
	require.Equal(t, "background", site.value("owner", selected))
}

func threeAccounts() []models.UserConnection {
	var accounts []models.UserConnection
	for i, account := range []string{"first", "second", "third"} {
		accounts = append(accounts, models.UserConnection{ID: strconv.Itoa(i + 1), Type: models.ConnectionTypeWargaming, ReferenceID: account, Permissions: permissions.User, Selected: i == 0})
	}
	return accounts
}

func TestProfile(t *testing.T) {
	site := newThemesSite(t)
	site.db.connections = threeAccounts()
	site.db.widgets = []models.WidgetOptions{{ID: "widget", AccountID: "not-linked", Title: "A widget"}, {ID: "untitled", AccountID: "first"}}
	page := func(path string) string { return site.get("owner", path).Body.String() }

	accounts := page("/app/")
	require.Contains(t, accounts, "account-first")
	require.NotContains(t, accounts, "account-not-linked")
	require.Contains(t, accounts, "3 of 3 linked")
	require.NotContains(t, accounts, "Link a New Account")

	widgets := page("/app/widgets/")
	require.Contains(t, widgets, "A widget")
	require.Contains(t, widgets, "account-first")
	require.Contains(t, widgets, "2 of 3 created")
	require.Contains(t, widgets, "Create a New Widget")

	for path, section := range map[string]string{"/app/": "Accounts", "/app/themes/": "Themes", "/app/themes/painted/": "Themes", "/app/widgets/": "Widgets", "/app/widgets/new/": "Widgets"} {
		require.Regexp(t, `aria-current="page"[^>]*>`+section+`</a>`, page(path), path)
		require.Equal(t, 1, strings.Count(page(path), "aria-current"), path)
	}
}

func TestLinkedAccounts(t *testing.T) {
	site := newThemesSite(t)
	site.db.connections = threeAccounts()
	send := func(method, path string) *httptest.ResponseRecorder {
		return site.do("owner", httptest.NewRequest(method, "/api/s/connections/"+path, nil))
	}
	favorites := func() (ids []string) {
		for _, connection := range site.db.connections {
			if connection.Selected {
				ids = append(ids, connection.ID)
			}
		}
		return ids
	}

	// the whole list comes back, others can be favorites no more
	for _, id := range []string{"2", "3"} {
		list := send(http.MethodPatch, id+"/default/").Body.String()
		require.Equal(t, []string{id}, favorites())
		require.Equal(t, 2, strings.Count(list, "Favorite"))
		require.NotContains(t, list, "/"+id+"/default/")
	}
	send(http.MethodPatch, "of-someone-else/default/")
	require.Equal(t, []string{"3"}, favorites())

	list := send(http.MethodDelete, "1/").Body.String()
	require.NotContains(t, list, "account-first")
	require.Contains(t, list, "2 of 3 linked")
	require.Contains(t, list, "Link a New Account")
}

func TestChooseSetting(t *testing.T) {
	site := newThemesSite(t)
	choose := func(user, color string) {
		site.send(user, http.MethodPut, "/painted/settings/"+string(colorSetting)+"/", url.Values{"value": {color}})
	}
	choose("owner", "no such color")
	require.Empty(t, site.value("owner", colorSetting))
	choose("guest", "red")
	require.Empty(t, site.value("guest", colorSetting))
	choose("owner", "red")
	require.Equal(t, "red", site.value("owner", colorSetting))
	require.Contains(t, site.get("owner", "/app/themes/painted/").Body.String(), `value="red" checked`)
	require.Equal(t, "red", site.get("owner", "/api/s/themes/painted/card/").Body.String())
}

func TestUploadSetting(t *testing.T) {
	site := newThemesSite(t)
	var file bytes.Buffer
	require.NoError(t, png.Encode(&file, image.NewNRGBA(image.Rect(0, 0, 8, 8))))
	path := "/painted/settings/" + string(patternSetting)
	const inReview = models.UserContentTypeInModeration

	require.Contains(t, site.upload("owner", path+"/upload/", []byte("text")).Body.String(), "not a JPEG or PNG")
	require.Contains(t, site.upload("owner", path+"/upload/", make([]byte, constants.ImageUploadMaxSize+1)).Body.String(), "larger than")
	site.upload("guest", path+"/upload/", file.Bytes())
	site.upload("banned", path+"/upload/", file.Bytes())
	require.Empty(t, site.db.content)

	require.Contains(t, site.upload("owner", path+"/upload/", file.Bytes()).Body.String(), "Submit for review")
	require.Equal(t, file.String(), site.value("owner", inReview))
	require.Empty(t, site.value("owner", patternSetting))

	// only the user can see it before it is approved
	id := site.db.content["owner"][inReview].ID
	card := "/api/s/themes/painted/card/?" + url.Values{"setting": {string(patternSetting)}, "upload": {id}}.Encode()
	require.Equal(t, file.String(), site.get("owner", card).Body.String())
	site.db.owned["guest"] = products.WinterTheme
	require.Equal(t, http.StatusNotFound, site.get("guest", card).Code)
	require.Empty(t, site.get("owner", "/api/s/themes/painted/card/").Body.String())

	require.Contains(t, site.send("guest", http.MethodPost, path+"/submit/", url.Values{"upload": {id}}).Body.String(), "expired")
	require.Zero(t, site.moderators.messages)
	require.Contains(t, site.send("owner", http.MethodPost, path+"/submit/", url.Values{"upload": {id}}).Body.String(), "waiting for review")
	require.Equal(t, 1, site.moderators.messages)

	// it cannot be exchanged while moderators look at it
	other := append(file.Bytes(), "other"...)
	require.Contains(t, site.upload("owner", path+"/upload/", other).Body.String(), "waiting for review")
	require.Equal(t, file.String(), site.value("owner", inReview))

	site.db.content["owner"][patternSetting] = models.UserContent{Value: file.Bytes()}
	require.Contains(t, site.get("owner", "/app/themes/painted/").Body.String(), "Remove")
	site.send("banned", http.MethodDelete, path+"/", nil)
	site.send("owner", http.MethodDelete, path+"/", nil)
	require.Empty(t, site.value("owner", patternSetting))
}

// A new theme needs a picture, and its settings need texts.
func TestThemesHavePicturesAndTexts(t *testing.T) {
	require.NoError(t, loadTexts())
	localize, err := localization.NewPrinter("website", language.English)
	require.NoError(t, err)
	for _, theme := range append([]themes.Theme{themes.Winter("http://render")}, themes.All...) {
		_, err := fs.Stat(publicFS, "public/themes/"+theme.ID+".webp")
		require.NoError(t, err)
		for _, setting := range theme.Settings() {
			texts := []string{"title"}
			if _, ok := setting.(themes.ImageSetting); ok {
				texts = append(texts, "hint")
			} else {
				pictures, err := fs.ReadDir(publicFS, "public/themes/"+string(setting.Key()))
				require.NoError(t, err)
				require.NotEmpty(t, pictures)
			}
			for _, text := range texts {
				key := "theme_setting_" + string(setting.Key()) + "_" + text
				require.NotEmpty(t, localize(key))
				require.NotEqual(t, key, localize(key))
			}
		}
	}
}
