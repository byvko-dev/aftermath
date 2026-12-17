package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/cufee/aftermath/cmd/core"
	"github.com/cufee/aftermath/cmd/frontend/handler"
	api "github.com/cufee/aftermath/cmd/frontend/routes/api/widget"
	"github.com/cufee/aftermath/cmd/frontend/routes/widget"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/external/wargaming"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/aftermath/tests"
	"github.com/cufee/am-wg-proxy-next/v2/types"
	"github.com/stretchr/testify/require"
)

type widgetWG struct{ wargaming.Client }

func (widgetWG) RealmFromID(id string) (types.Realm, bool) {
	return types.RealmNorthAmerica, id == tests.DefaultAccountNA
}

type widgetDB struct{ database.Client }

func (widgetDB) GetWidgetSettings(context.Context, string) (models.WidgetOptions, error) {
	return models.WidgetOptions{ID: "stream", AccountID: tests.DefaultAccountNA, Style: models.DefaultWidgetStyle}, nil
}

type widgetFetch struct {
	fetch.Client
	requests []fetch.StatsOption
	calls    int
}

func (f *widgetFetch) SessionStats(ctx context.Context, id string, from time.Time, opts ...fetch.StatsOption) (fetch.AccountStatsOverPeriod, fetch.AccountStatsOverPeriod, error) {
	f.calls++
	f.requests = opts
	session, career, err := tests.StaticTestingFetch().SessionStats(ctx, id, from, opts...)
	session.Account.Nickname = "FreshName"
	return session, career, err
}

func TestWidgetUsesSessionAccount(t *testing.T) {
	for _, tc := range []struct {
		name         string
		route        handler.Servable
		json, custom bool
	}{
		{"account", widget.LiveWidget, false, false},
		{"custom", widget.CustomLiveWidget, false, true},
		{"preview", api.AccountWidget, false, false},
		{"account JSON", widget.LiveWidgetJSON, true, false},
		{"custom JSON", widget.CustomLiveWidgetJSON, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &widgetFetch{}
			c := core.NewClient(f, widgetWG{}, widgetDB{tests.StaticTestingDatabase()}, nil)
			req := httptest.NewRequest("GET", "/?vl=1&or=0", nil)
			req.SetPathValue("accountId", tests.DefaultAccountNA)
			req.SetPathValue("widgetId", "stream")
			rec := httptest.NewRecorder()
			handler.Chain(c, tc.route)(rec, req)
			require.Equal(t, 200, rec.Code)
			require.Contains(t, rec.Body.String(), "FreshName")
			require.Equal(t, 1, f.calls)
			opts := fetch.ParseOptions(f.requests)
			require.True(t, opts.WithWN8)
			require.Equal(t, !tc.json, opts.WithoutClan)
			if tc.json {
				var data struct {
					Account models.Account
					Options models.WidgetStyling
				}
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &data))
				require.Equal(t, "AMTH", data.Account.ClanTag)
				require.Equal(t, tc.custom, data.Options.RatingOverview.Visible)
			} else {
				require.NotContains(t, rec.Body.String(), "tailwind.js")
			}
			if tc.custom {
				require.Equal(t, "stream", opts.ReferenceID)
				require.Equal(t, models.SnapshotTypeWidget, opts.SnapshotType)
			}
		})
	}
}

type privateWidgetDB struct{ widgetDB }

func (privateWidgetDB) GetAccountByID(context.Context, string) (models.Account, error) {
	return models.Account{ID: tests.DefaultAccountNA, Private: true}, nil
}

func TestPrivateWidgetSkipsLiveStats(t *testing.T) {
	f := &widgetFetch{}
	c := core.NewClient(f, widgetWG{}, privateWidgetDB{}, nil)
	req := httptest.NewRequest("GET", "/", nil)
	req.SetPathValue("widgetId", "stream")
	rec := httptest.NewRecorder()
	handler.Chain(c, widget.CustomLiveWidgetJSON)(rec, req)
	require.JSONEq(t, `{"error":"private accounts cannot be tracked"}`, rec.Body.String())
	require.Zero(t, f.calls)
}
