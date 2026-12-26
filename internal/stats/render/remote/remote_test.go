package remote

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/language"

	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/aftermath/internal/stats/frame"
	"github.com/cufee/aftermath/internal/stats/render"
	renderv1 "github.com/cufee/aftermath/proto/aftermath/render/v1"
	"github.com/cufee/aftermath/proto/aftermath/render/v1/renderv1connect"
	winterv1 "github.com/cufee/aftermath/proto/aftermath/render/winter/v1"
)

type fakeService struct {
	session *renderv1.SessionRequest
	career  *renderv1.CareerRequest
	image   *renderv1.Image
	err     error
}

func (s *fakeService) Session(_ context.Context, request *renderv1.SessionRequest) (*renderv1.SessionResponse, error) {
	s.session = request
	return &renderv1.SessionResponse{Image: s.image}, s.err
}

func (s *fakeService) Career(_ context.Context, request *renderv1.CareerRequest) (*renderv1.CareerResponse, error) {
	s.career = request
	return &renderv1.CareerResponse{Image: s.image}, s.err
}

func newTestRenderer(t *testing.T) (*Renderer, *fakeService) {
	service := &fakeService{image: &renderv1.Image{MediaType: "image/avif", Data: []byte("avif")}}
	mux := http.NewServeMux()
	mux.Handle(renderv1connect.NewRenderServiceHandler(service))
	server := httptest.NewUnstartedServer(mux)
	server.Config.Protocols = new(http.Protocols)
	server.Config.Protocols.SetUnencryptedHTTP2(true)
	server.Start()
	t.Cleanup(server.Close)

	return New(server.URL, &renderv1.Options{Theme: &renderv1.Options_Winter{Winter: &winterv1.Theme{}}}), service
}

func testStats() (fetch.AccountStatsOverPeriod, map[string]models.Vehicle) {
	now := time.Date(2026, 12, 24, 20, 0, 0, 0, time.UTC)
	vehicle := func(id string, battles, damage int, wn8 int, played time.Time) frame.VehicleStatsFrame {
		stats := frame.StatsFrame{Battles: frame.ValueInt(battles), DamageDealt: frame.ValueInt(damage)}
		stats.SetWN8(wn8)
		return frame.VehicleStatsFrame{VehicleID: id, StatsFrame: &stats, LastBattleTime: played}
	}

	stats := fetch.AccountStatsOverPeriod{
		Account:     models.Account{Nickname: "Player", ClanTag: "AMTH"},
		PeriodStart: now.Add(-time.Hour),
		PeriodEnd:   now,
	}
	stats.RegularBattles.StatsFrame = frame.StatsFrame{Battles: 60, BattlesWon: 33, ShotsFired: 10, ShotsHit: 8}
	stats.RegularBattles.SetWN8(1684)
	stats.RegularBattles.Vehicles = map[string]frame.VehicleStatsFrame{
		"1": vehicle("1", 30, 30_000, 1000, now.Add(-time.Minute)),
		"2": vehicle("2", 20, 20_000, 3000, now),
		"3": vehicle("3", 10, 40_000, 2000, now.Add(-time.Hour)),
		"4": vehicle("4", 0, 0, 0, now),
	}
	stats.RatingBattles.StatsFrame = frame.StatsFrame{Battles: 3, BattlesWon: 2}

	return stats, map[string]models.Vehicle{
		"1": {ID: "1", Tier: 8, LocalizedNames: map[language.Tag]string{language.English: "Tiger II", language.Polish: "Tygrys II"}},
		"2": {ID: "2", Tier: 8, LocalizedNames: map[language.Tag]string{language.English: "IS-3"}},
		"3": {ID: "3", Tier: 5, LocalizedNames: map[language.Tag]string{language.English: "KV-1"}},
	}
}

func TestSession(t *testing.T) {
	renderer, service := newTestRenderer(t)
	stats, glossary := testStats()
	var career fetch.AccountStatsOverPeriod
	career.RegularBattles.Battles = 1000

	image, err := renderer.Session(t.Context(), render.Session{
		Stats: stats, Career: career, Glossary: glossary, Options: common.Options{Locale: language.Polish},
	})
	require.NoError(t, err)
	require.Equal(t, render.Image{Data: []byte("avif"), Ext: "avif"}, image)

	require.Equal(t, "pl", service.session.GetOptions().GetLocale())
	require.NotNil(t, service.session.GetOptions().GetWinter())

	session := service.session.GetSession()
	require.Equal(t, "Player", session.GetPlayer().GetNickname())
	require.Equal(t, "AMTH", session.GetPlayer().GetClanTag())
	require.Equal(t, stats.PeriodEnd, session.GetPeriod().GetEnd().AsTime())
	require.EqualValues(t, 33, session.GetRegular().GetWins())
	require.EqualValues(t, 1684, session.GetRegular().GetWn8())
	require.EqualValues(t, 1000, session.GetCareer().GetBattles())
	require.EqualValues(t, 7.5, session.GetAverageTier())
	require.EqualValues(t, 3, session.GetRating().GetStats().GetBattles())
	require.Nil(t, session.GetRating().Points)

	var names []string
	for _, vehicle := range session.GetVehicles() {
		names = append(names, vehicle.GetName())
	}
	require.Equal(t, []string{"IS-3", "Tygrys II", "KV-1"}, names)
	require.EqualValues(t, 5, session.GetVehicles()[2].GetTier())
	require.EqualValues(t, 40_000, session.GetVehicles()[2].GetStats().GetDamageDealt())
}

func TestPeriod(t *testing.T) {
	renderer, service := newTestRenderer(t)
	stats, glossary := testStats()

	_, err := renderer.Period(t.Context(), render.Period{Stats: stats, Glossary: glossary})
	require.NoError(t, err)
	require.EqualValues(t, 3, service.career.GetCareer().GetRating().GetStats().GetBattles())

	highlights := make(map[renderv1.HighlightKind]string)
	for _, highlight := range service.career.GetHighlights() {
		highlights[highlight.GetKind()] = highlight.GetVehicle().GetName()
	}
	require.Equal(t, map[renderv1.HighlightKind]string{
		renderv1.HighlightKind_HIGHLIGHT_KIND_MOST_BATTLES:   "Tiger II",
		renderv1.HighlightKind_HIGHLIGHT_KIND_HIGHEST_WN8:    "IS-3",
		renderv1.HighlightKind_HIGHLIGHT_KIND_HIGHEST_DAMAGE: "KV-1",
	}, highlights)

	_, err = renderer.Period(t.Context(), render.Period{Stats: stats, Options: common.Options{VehicleIDs: []string{"1"}}})
	require.NoError(t, err)
	require.Nil(t, service.career.GetCareer().GetRating())
}

func TestFailedRender(t *testing.T) {
	renderer, service := newTestRenderer(t)

	for _, image := range []*renderv1.Image{
		nil,
		{MediaType: "image/avif"},
		{MediaType: "text/html", Data: []byte("<html>")},
		{MediaType: "image/avif", Data: make([]byte, maxImageBytes+1)},
	} {
		service.image = image
		_, err := renderer.Session(t.Context(), render.Session{})
		require.Error(t, err)
	}

	service.err = connect.NewError(connect.CodeUnavailable, errors.New("busy"))
	_, err := renderer.Session(t.Context(), render.Session{})
	require.Equal(t, connect.CodeUnavailable, connect.CodeOf(err))
}

func TestFallbackReserve(t *testing.T) {
	renderer, _ := newTestRenderer(t)
	ctx, cancel := context.WithTimeout(t.Context(), fallbackReserve)
	defer cancel()

	_, err := renderer.Session(ctx, render.Session{})
	require.Equal(t, connect.CodeDeadlineExceeded, connect.CodeOf(err))
	require.NoError(t, ctx.Err())
}
