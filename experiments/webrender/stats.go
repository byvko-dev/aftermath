package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/cufee/aftermath/internal/localization"
	common "github.com/cufee/aftermath/internal/stats/client/common"
	client "github.com/cufee/aftermath/internal/stats/client/v2"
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
	Frame    float64 `json:"frame"` // animation time in ms to freeze at; 0 = the design's hero frame
	Width    float64 `json:"width,omitempty"` // CSS layout width for fluid designs; 0 = the design's default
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
		p := payload{View: "session", Nickname: account.Nickname, ClanTag: account.ClanTag, Realm: account.Realm.String()}

		if name[0] == 's' {
			p.Cards, _, err = stats.SessionCards(ctx, id, time.Now(), opts...)
		} else {
			// Career view: the session card builder run on career stats alone, so
			// designs get one data shape; every "session" value is the career value.
			p.View = "career"
			o := common.RequestOptions(opts).Options()
			_, career, ferr := fetch.SessionStats(ctx, id, time.Now(), o.FetchOpts()...)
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
