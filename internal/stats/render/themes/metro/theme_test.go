package metro

import (
	"bytes"
	"image"
	"image/png"
	"io"
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/aftermath/internal/stats/frame"
	c "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	"github.com/cufee/aftermath/internal/stats/prepare/session/v1"
	"github.com/cufee/aftermath/tests"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/language"
)

func TestBackerAtlas(t *testing.T) {
	for i, sheet := range atlas {
		atOrigin := 0
		for _, r := range sheet {
			require.GreaterOrEqual(t, len(r.xy), 4, "sheet %d", i)
			require.Zero(t, len(r.xy)%2, "incomplete station on sheet %d", i)
			for j := 0; j < len(r.xy); j += 2 {
				x, y := r.xy[j], r.xy[j+1]
				if x == 0 && y == 0 {
					atOrigin++
				}
				if j > 0 {
					dx, dy := math.Abs(x-r.xy[j-2]), math.Abs(y-r.xy[j-1])
					require.Positive(t, dx+dy, "duplicate station on sheet %d", i)
					require.True(t, dx == 0 || dy == 0 || dx == dy, "off-grid bend on sheet %d", i)
				}
			}
		}
		require.GreaterOrEqual(t, atOrigin, 2, "the crop needs an interchange on sheet %d", i)
	}
}

func TestStationComparison(t *testing.T) {
	var stats, previous fetch.StatsWithVehicles
	stats.Vehicles = make(map[string]frame.VehicleStatsFrame)
	previous.Vehicles = make(map[string]frame.VehicleStatsFrame)
	for i := range 12 {
		id := strconv.Itoa(i)
		v := frame.VehicleStatsFrame{VehicleID: id, LastBattleTime: time.Unix(int64(i), 0), StatsFrame: &frame.StatsFrame{Battles: 10, DamageDealt: 10000, BattlesWon: 6}}
		stats.Vehicles[id] = v
		if i != 8 {
			previous.Vehicles[id] = frame.VehicleStatsFrame{VehicleID: id, StatsFrame: &frame.StatsFrame{Battles: 20, DamageDealt: 20000, BattlesWon: 8}}
		}
	}
	stats.Vehicles["11"].SetWN8(1000)
	previous.Vehicles["11"].SetWN8(2000)
	previous.Vehicles["10"].DamageDealt = 30000
	fleet := c.Fleet{Awards: map[string]string{"0": "Favorite"}, Locale: language.English}
	var m network
	m.stations(stats, fleet, &previous)
	require.Len(t, m.vehicles, 10)
	require.Equal(t, "Secret Tank 11", m.vehicles[0].name)
	require.Equal(t, -1, m.vehicles[0].direction(), "WN8 overrides improved win rate")
	require.Equal(t, -1, m.vehicles[1].direction(), "compare per-battle damage without WN8")
	require.Equal(t, 1, m.vehicles[2].direction(), "equal average damage falls through to win rate")
	require.Zero(t, m.vehicles[3].direction(), "new tank has no comparison")
	require.Equal(t, "Favorite", m.vehicles[9].award)
	require.Contains(t, m.view, "10/12")
}

func TestNameCoverage(t *testing.T) {
	var fonts typecase
	for _, name := range []string{"Игрок_战车_戦車_한글", "Севе́р_戰車_لاعب42", "Łódź", "巴顿 M48", "ティーガー"} {
		l := fonts.shape(bold, nameSize, name)
		require.Positive(t, l.width())
		for _, r := range l.runs {
			for _, g := range r.Glyphs {
				require.NotZero(t, g.GlyphID, name)
			}
		}
	}
}

func sample(t testing.TB) (fetch.AccountStatsOverPeriod, fetch.AccountStatsOverPeriod, session.Cards) {
	t.Helper()
	a, b, err := tests.StaticTestingFetch().SessionStats(t.Context(), tests.DefaultAccountNA, time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	ids := []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9"}
	vehicles, err := tests.StaticTestingDatabase().GetVehicles(t.Context(), ids)
	require.NoError(t, err)
	for i, name := range []string{"Progetto CC55 mod. 54", "Lorraine Бесстрашный", "FV4201 Chieftain Proto", "巴顿 M48", "B-C 25 t", "ИС-7", "E 100", "Rhm.-B. WT", "Leopard 1", "T-62A"} {
		vehicles[ids[i]].LocalizedNames[language.English] = name
	}
	a.Account.Nickname = "Севе́р_戰車_لاعب42"
	cards, err := session.NewCards(a, b, vehicles)
	require.NoError(t, err)
	return a, b, cards
}

func TestRefresh(t *testing.T) {
	a, b, cards := sample(t)
	render := func(t *testing.T, stats fetch.AccountStatsOverPeriod) *image.RGBA {
		img, err := Session(stats, b, cards, common.DefaultOptions())
		require.NoError(t, err)
		return img.(*image.RGBA)
	}
	first := render(t, a)
	next := a
	next.RegularBattles.Battles++ // keep the prepared values fixed to isolate the seed
	second := render(t, next)
	cut := first.PixOffset(0, first.Rect.Dy()-int(ticketHeight+2*ticketMargin))
	require.True(t, bytes.Equal(first.Pix[:cut], second.Pix[:cut]))
	require.False(t, bytes.Equal(first.Pix[cut:], second.Pix[cut:]))
	for i := range 4 {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()
			require.True(t, bytes.Equal(first.Pix, render(t, a).Pix))
		})
	}
}

func TestLongNames(t *testing.T) {
	a, b, cards := sample(t)
	a.Account.Nickname = strings.Repeat("戦", 1000)
	cards.Fleet.Glossary["0"] = models.Vehicle{LocalizedNames: map[language.Tag]string{language.English: strings.Repeat("W", 1000)}}
	full, err := Session(a, b, cards, common.DefaultOptions())
	require.NoError(t, err)
	require.LessOrEqual(t, full.Bounds().Dx(), 1024)
}

func TestNoRegularBattles(t *testing.T) {
	a, b, _ := sample(t)
	a.RegularBattles = fetch.StatsWithVehicles{}
	// Changing only a translation reveals whether that field actually appears
	// in the final image without pinning font metrics or pixel coordinates.
	render := func(relabel string) []byte {
		o := common.DefaultOptions()
		o.Printer = func(key string) string {
			if key == relabel {
				return "Changed"
			}
			return key
		}
		cards, err := session.NewCards(a, b, nil)
		require.NoError(t, err)
		img, err := Session(a, b, cards, o)
		require.NoError(t, err)
		return img.(*image.RGBA).Pix
	}
	rated := render("")
	require.False(t, bytes.Equal(rated, render("label_ranked_rating")))
	require.False(t, bytes.Equal(rated, render("label_winrate")))
	require.True(t, bytes.Equal(rated, render("label_wn8")))
	a.RatingBattles.RawRating = 0
	a.RatingBattles.DamageReceived = 0
	provisional := render("")
	require.False(t, bytes.Equal(provisional, render("label_overview_rating")))
	require.True(t, bytes.Equal(provisional, render("label_damage_ratio")))
	a.RatingBattles = fetch.StatsWithVehicles{}
	empty := render("")
	require.False(t, bytes.Equal(empty, render("label_no_battles")))
	require.True(t, bytes.Equal(empty, render("label_battles")))
	require.True(t, bytes.Equal(empty, render("label_wn8")))
	b.RegularBattles.Battles++
	require.True(t, bytes.Equal(empty, render("")), "the map belongs to the account, not the battle count")
	a.Account.ID = tests.DefaultAccountEU
	require.False(t, bytes.Equal(empty, render("")), "the account ID alone changes the map")
}

func BenchmarkSession10(b *testing.B) {
	a, previous, cards := sample(b)
	o := common.DefaultOptions()
	_, err := Session(a, previous, cards, o)
	require.NoError(b, err)
	b.ReportAllocs()
	for b.Loop() {
		img, err := Session(a, previous, cards, o)
		if err != nil {
			b.Fatal(err)
		}
		if err := png.Encode(io.Discard, img); err != nil {
			b.Fatal(err)
		}
	}
}
