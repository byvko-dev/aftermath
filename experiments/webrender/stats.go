package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/cufee/aftermath/internal/localization"
	common "github.com/cufee/aftermath/internal/stats/client/common"
	client "github.com/cufee/aftermath/internal/stats/client/v2"
	"github.com/cufee/aftermath/internal/stats/frame"
	"github.com/cufee/aftermath/internal/stats/prepare/session/v1"
	"github.com/cufee/aftermath/tests"
	"golang.org/x/text/language"
)

// payload is everything a page needs to draw one card: the same prepared
// session.Cards the Go renderer receives, plus the account header.
type payload struct {
	View     string  `json:"view"` // "session" or "career"
	Nickname string  `json:"nickname"`
	ClanTag  string  `json:"clanTag"`
	Realm    string  `json:"realm"`
	Cards    any     `json:"cards"`
	Frame    float64 `json:"frame"`           // animation time in ms to freeze at; 0 = the design's hero frame
	Width    float64 `json:"width,omitempty"` // CSS layout width for fluid designs; 0 = the design's default

	// Stats the prepared cards don't carry, for layouts with room for more
	// columns: per tank by card title, and "" for the whole account.
	Date  string           `json:"date"`
	Tanks int              `json:"tanks"` // tanks played in the period, so a card can say "+N more"
	Extra map[string]extra `json:"extra"`
}

// extra holds a period value and the value it compares against: career in a
// session, the player's overall average in a career view.
type extra struct {
	Survival, Ratio, Accuracy, Spotted [2]*float32
}

func frameExtra(s, ref *frame.StatsFrame) extra {
	v := func(f func(*frame.StatsFrame) frame.Value, st *frame.StatsFrame) *float32 {
		if st == nil || st.Battles == 0 {
			return nil
		}
		x := f(st)
		if frame.InvalidValue.Equals(x) {
			return nil
		}
		r := x.Float()
		return &r
	}
	spot := func(st *frame.StatsFrame) frame.Value {
		return frame.ValueFloatDecimal(st.EnemiesSpotted.Float() / st.Battles.Float())
	}
	pair := func(f func(*frame.StatsFrame) frame.Value) [2]*float32 { return [2]*float32{v(f, s), v(f, ref)} }
	return extra{
		Survival: pair(func(f *frame.StatsFrame) frame.Value { return f.Survival() }),
		Ratio:    pair(func(f *frame.StatsFrame) frame.Value { return f.DamageRatio() }),
		Accuracy: pair(func(f *frame.StatsFrame) frame.Value { return f.Accuracy() }),
		Spotted:  pair(spot),
	}
}

// payloadNames lists the variants: s/c for session/career, then the tank count.
var payloadNames = []string{"s10", "s5", "s3", "s1", "c10", "c3", "c1"}

// sessionPayloads builds payloads from the repo's mock fetch client and database.
func sessionPayloads(root string) (map[string]payload, error) {
	if err := localization.LoadAssets(os.DirFS(root), "static/localization"); err != nil {
		return nil, err
	}
	ctx := context.Background()
	fetch, db := tests.StaticTestingFetch(), tests.StaticTestingDatabase()
	stats := client.NewClient(fetch, db, nil, language.English)
	printer, err := localization.NewPrinterWithFallback("stats", language.English, language.English)
	if err != nil {
		return nil, err
	}

	// The mock account has 10 tanks; a filter picks how many show up. A filter
	// of exactly one ID makes the builder drop the tank list (the overview is
	// that tank), so one tank is requested as ["1", "1"].
	filters := map[int][]string{10: nil, 5: {"0", "1", "2", "3", "4"}, 3: {"1", "2", "3"}, 1: {"1", "1"}}

	out := map[string]payload{}
	for _, name := range payloadNames {
		var n int
		fmt.Sscan(name[1:], &n)
		id := tests.DefaultAccountNA
		if n == 3 {
			id = tests.DefaultAccountNAShort // also covers a short nickname
		}
		opts := []common.RequestOption{common.WithWN8()}
		if filters[n] != nil {
			opts = append(opts, common.WithVehicleIDs(filters[n]...))
		}
		account, err := fetch.Account(ctx, id)
		if err != nil {
			return nil, err
		}
		p := payload{View: "session", Nickname: account.Nickname, ClanTag: account.ClanTag, Realm: account.Realm.String(), Date: time.Now().Format("Jan 2")}

		o := common.RequestOptions(opts).Options()
		sess, career, ferr := fetch.SessionStats(ctx, id, time.Now(), o.FetchOpts()...)
		if ferr != nil {
			return nil, ferr
		}
		var ids []string
		for vid := range career.RegularBattles.Vehicles {
			ids = append(ids, vid)
		}
		glossary, gerr := db.GetVehicles(ctx, ids)
		if gerr != nil {
			return nil, gerr
		}
		// Extras for the tanks the filter selects (the session's tanks, or the
		// whole career), keyed by the title the card builder gives each tank.
		period := sess
		if name[0] == 'c' {
			period = career
		}
		p.Extra = map[string]extra{}
		accountRef := &career.RegularBattles.StatsFrame
		if name[0] == 'c' {
			accountRef = nil
		}
		p.Extra[""] = frameExtra(&period.RegularBattles.StatsFrame, accountRef)
		for vid, v := range period.RegularBattles.Vehicles {
			if filters[n] != nil && !slices.Contains(filters[n], vid) || v.Battles == 0 {
				continue
			}
			p.Tanks++
			ref := &career.RegularBattles.StatsFrame // career view: the player's overall average
			if name[0] == 's' {
				ref = career.RegularBattles.Vehicles[vid].StatsFrame
			}
			p.Extra[glossary[vid].Name(language.English)] = frameExtra(v.StatsFrame, ref)
		}

		if name[0] == 's' {
			p.Cards, _, err = stats.SessionCards(ctx, id, time.Now(), opts...)
		} else {
			// Career view: the session card builder run on career stats alone, so
			// designs get one data shape; every "session" value is the career value.
			p.View = "career"
			p.Date = "All time"
			p.Cards, err = session.NewCards(career, career, glossary, o.PrepareOpts(printer, language.English)...)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		out[name] = p
	}
	return out, nil
}

func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}
