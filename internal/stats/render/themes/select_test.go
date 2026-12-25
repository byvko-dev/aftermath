package themes

import (
	"context"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/cufee/aftermath/internal/constants"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/logic"
	"github.com/cufee/aftermath/internal/products"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/aftermath/internal/stats/render"
	"github.com/stretchr/testify/require"
)

type selectDB struct {
	database.Client
	connections []models.UserConnection
	selected    map[string]string
	uploads     map[string][]byte
	uploadReads map[string]int
	entitled    map[string]models.UserEntitlements
}

func (db selectDB) GetUserEntitlements(_ context.Context, userID string) (models.UserEntitlements, error) {
	return db.entitled[userID], nil
}

func (db selectDB) FindUserConnections(context.Context, ...database.ConnectionQueryOption) ([]models.UserConnection, error) {
	return db.connections, nil
}

func (db selectDB) GetUserContentByType(_ context.Context, userID string, kind models.UserContentType) (models.UserContent, error) {
	if id := db.selected[userID]; id != "" && kind == models.UserContentTypeThemePreference {
		return models.UserContent{Value: []byte(id)}, nil
	}
	if kind == models.UserContentTypePersonalBackground {
		if db.uploadReads != nil {
			db.uploadReads[userID]++
		}
		if img, ok := db.uploads[userID]; ok {
			return models.UserContent{Value: img}, nil
		}
	}
	return models.UserContent{}, database.ErrNotFound
}

func (db selectDB) HasUserContent(_ context.Context, userID string, kind models.UserContentType) (bool, error) {
	_, ok := db.uploads[userID]
	return kind == models.UserContentTypePersonalBackground && ok, nil
}

func (db selectDB) SetUserTheme(_ context.Context, userID string, id *string) error {
	db.selected[userID] = *id
	return nil
}

func TestSetTheme(t *testing.T) {
	db := selectDB{selected: map[string]string{}, uploadReads: map[string]int{}}
	hint, err := background.Set(t.Context(), db, "owner")
	require.NoError(t, err)
	require.Equal(t, "command_theme_background_missing", hint)
	require.Equal(t, background.ID, db.selected["owner"])

	db.uploads = map[string][]byte{"owner": []byte("decoded only when rendering")}
	for _, theme := range []Theme{Default, Spring, background} {
		hint, err = theme.Set(t.Context(), db, "owner")
		require.NoError(t, err)
		require.Empty(t, hint)
		require.Equal(t, theme.ID, db.selected["owner"])
	}
	require.Empty(t, db.uploadReads)
}

func TestSelect(t *testing.T) {
	highlighted := constants.HighlightedTheme
	t.Cleanup(func() { constants.HighlightedTheme = highlighted })

	img, err := logic.ImageToUserContentValue(image.NewNRGBA(image.Rect(0, 0, 2, 2)))
	require.NoError(t, err)
	for name, tc := range map[string]struct {
		owner, viewer string
		linked        bool
		uploads       map[string][]byte
		highlight     string
		want          string
		automatic     bool
		uploadRead    string
	}{
		"owner before viewer":                    {owner: Spring.ID, viewer: Default.ID, linked: true, want: Spring.ID},
		"owner background for everyone":          {owner: background.ID, uploads: map[string][]byte{"owner": img}, uploadRead: "owner", want: background.ID},
		"saved upload does not override default": {owner: Default.ID, viewer: Spring.ID, uploads: map[string][]byte{"owner": img}, highlight: Spring.ID, want: Default.ID},
		"owner without an image":                 {owner: background.ID, viewer: Spring.ID, uploads: map[string][]byte{"viewer": img}, uploadRead: "owner", want: Spring.ID},
		"owner with corrupt image":               {owner: background.ID, viewer: Spring.ID, uploads: map[string][]byte{"owner": []byte("invalid")}, uploadRead: "owner", want: Spring.ID},
		"removed theme":                          {owner: "removed", viewer: Spring.ID, want: Spring.ID},
		"viewer theme on any account":            {viewer: Spring.ID, highlight: Spring.ID, want: Spring.ID},
		"viewer background when linked":          {viewer: background.ID, linked: true, uploads: map[string][]byte{"viewer": img}, uploadRead: "viewer", want: background.ID},
		"viewer background when not linked":      {viewer: background.ID, uploads: map[string][]byte{"viewer": img}, highlight: Spring.ID, want: Spring.ID, automatic: true},
		"explicit default":                       {viewer: Default.ID, highlight: Spring.ID, want: Default.ID},
		"no selection":                           {highlight: Spring.ID, want: Spring.ID, automatic: true},
		"no selection or highlight":              {want: Default.ID},
		"unknown highlight":                      {highlight: "removed", want: Default.ID},
		"personal theme cannot be highlighted":   {highlight: background.ID, want: Default.ID},
	} {
		t.Run(name, func(t *testing.T) {
			constants.HighlightedTheme = tc.highlight
			db := selectDB{selected: map[string]string{"owner": tc.owner, "viewer": tc.viewer}, uploads: tc.uploads, uploadReads: map[string]int{}}
			if tc.linked {
				db.connections = append(db.connections, models.UserConnection{UserID: "viewer"})
			}
			if tc.owner != "" {
				db.connections = append(db.connections, models.UserConnection{UserID: "owner", Verified: true})
			}
			theme, automatic := Select(t.Context(), db, "account", "viewer")
			require.Equal(t, tc.want, theme.ID)
			require.NotNil(t, theme.Renderer)
			require.Equal(t, tc.automatic, automatic)
			if tc.uploadRead == "" {
				require.Empty(t, db.uploadReads)
			} else {
				require.Equal(t, map[string]int{tc.uploadRead: 1}, db.uploadReads)
			}
		})
	}
}

func TestBackgroundTheme(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	img.SetNRGBA(2, 5, color.NRGBA{10, 20, 30, 255})
	data, err := logic.ImageToUserContentValue(img)
	require.NoError(t, err)
	db := selectDB{
		connections: []models.UserConnection{{UserID: "owner", Verified: true}},
		selected:    map[string]string{"owner": background.ID},
		uploads:     map[string][]byte{"owner": data},
	}
	theme, _ := Select(t.Context(), db, "account", "")
	require.Equal(t, background.ID, theme.ID)
	require.Equal(t, img, theme.replay(img.Bounds(), fetch.Replay{}))
	layers := theme.Renderer.(render.Cards).Background(img.Bounds().Size(), fetch.AccountStatsOverPeriod{})
	require.Equal(t, []image.Image{img}, layers)
}

func TestPaidThemes(t *testing.T) {
	paid := Theme{ID: "paid", ProductID: "product", Renderer: Spring.Renderer}
	all, highlighted := All, constants.HighlightedTheme
	t.Cleanup(func() { All, constants.HighlightedTheme = all, highlighted })
	All = append(All, paid)
	constants.HighlightedTheme = ""

	owner := models.UserConnection{UserID: "owner", Verified: true}
	linked := models.UserConnection{UserID: "viewer"}
	db := selectDB{
		connections: []models.UserConnection{owner, linked},
		selected:    map[string]string{"owner": paid.ID, "viewer": Spring.ID},
		entitled:    map[string]models.UserEntitlements{"owner": {models.NewGrant("owner", paid.ProductID)}},
	}

	check := func(want string) {
		t.Helper()
		theme, _ := Select(t.Context(), db, "account", "viewer")
		require.Equal(t, want, theme.ID)
	}
	check(paid.ID)
	db.entitled["owner"][0].RevokedAt = new(time.Now())
	check(Spring.ID)

	_, err := paid.Set(t.Context(), db, "viewer")
	require.ErrorIs(t, err, ErrLocked)
	require.Equal(t, Spring.ID, db.selected["viewer"])
	db.entitled["viewer"] = models.UserEntitlements{models.NewGrant("viewer", paid.ProductID)}
	_, err = paid.Set(t.Context(), db, "viewer")
	require.NoError(t, err)
	check(paid.ID)
	db.connections = nil
	check(Default.ID)

	constants.HighlightedTheme = paid.ID
	theme, automatic := Select(t.Context(), db, "account", "")
	require.Equal(t, paid.ID, theme.ID)
	require.True(t, automatic)
}

func TestAvailable(t *testing.T) {
	paid := Theme{ID: "paid", ProductID: products.WinterTheme}
	all, skus, url := All, constants.DiscordProductSKUs, constants.RemoteRenderURL
	t.Cleanup(func() { All, constants.DiscordProductSKUs, constants.RemoteRenderURL = all, skus, url })
	constants.DiscordProductSKUs, constants.RemoteRenderURL = nil, "http://render"
	All = []Theme{Default, paid, Spring}

	available := func(userID string) []string {
		t.Helper()
		db := selectDB{entitled: map[string]models.UserEntitlements{"owner": {models.NewGrant("owner", paid.ProductID)}}}
		themes, err := Available(t.Context(), db, userID)
		require.NoError(t, err)
		var ids []string
		for _, theme := range themes {
			ids = append(ids, theme.ID)
		}
		return ids
	}
	require.Equal(t, []string{Default.ID, Spring.ID}, available("viewer"))
	require.Equal(t, []string{Default.ID, paid.ID, Spring.ID}, available("owner"))

	constants.DiscordProductSKUs = map[string][]string{paid.ProductID: {"sku"}}
	require.Equal(t, []string{Default.ID, paid.ID, Spring.ID}, available("viewer"))
}

func TestPaidThemesHaveProducts(t *testing.T) {
	for _, theme := range All {
		if theme.ProductID != "" {
			_, ok := products.Get(theme.ProductID)
			require.True(t, ok, theme.ID)
		}
	}
}
