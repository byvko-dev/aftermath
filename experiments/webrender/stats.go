package main

import (
	"context"
	"encoding/json"
	"os"
	"time"

	"github.com/cufee/aftermath/internal/localization"
	common "github.com/cufee/aftermath/internal/stats/client/common"
	client "github.com/cufee/aftermath/internal/stats/client/v2"
	"github.com/cufee/aftermath/tests"
	"golang.org/x/text/language"
)

// payload is everything a page needs to draw one session card. It is the same
// prepared session.Cards the Go renderer receives, plus the account header.
type payload struct {
	Nickname string `json:"nickname"`
	ClanTag  string `json:"clanTag"`
	Realm    string `json:"realm"`
	Cards    any    `json:"cards"`
	Frame    float64 `json:"frame"` // animation time in ms to freeze at
}

// sessionPayloads builds payloads from the repo's mock fetch client and database.
func sessionPayloads(root string) (map[string]payload, error) {
	if err := localization.LoadAssets(os.DirFS(root), "static/localization"); err != nil {
		return nil, err
	}
	fetch := tests.StaticTestingFetch()
	stats := client.NewClient(fetch, tests.StaticTestingDatabase(), nil, language.English)

	out := map[string]payload{}
	for name, req := range map[string]struct {
		id   string
		opts []common.RequestOption
	}{
		"full":   {tests.DefaultAccountNA, []common.RequestOption{common.WithWN8()}},
		"short":  {tests.DefaultAccountNAShort, []common.RequestOption{common.WithWN8(), common.WithVehicleIDs("1", "2", "3")}},
		"single": {tests.DefaultAccountNA, []common.RequestOption{common.WithWN8(), common.WithVehicleIDs("1")}},
	} {
		cards, _, err := stats.SessionCards(context.Background(), req.id, time.Now(), req.opts...)
		if err != nil {
			return nil, err
		}
		account, err := fetch.Account(context.Background(), req.id)
		if err != nil {
			return nil, err
		}
		out[name] = payload{Nickname: account.Nickname, ClanTag: account.ClanTag, Realm: account.Realm.String(), Cards: cards}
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
