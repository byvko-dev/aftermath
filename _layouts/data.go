package main

import (
	"cmp"
	"context"
	"fmt"
	"image/color"
	"slices"
	"strconv"
	"time"

	"github.com/cufee/aftermath/internal/localization"
	"github.com/cufee/aftermath/internal/logic"
	render "github.com/cufee/aftermath/internal/render/common"
	fetch "github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/aftermath/internal/stats/frame"
	c "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	p "github.com/cufee/aftermath/internal/stats/prepare/period/v1"
	s "github.com/cufee/aftermath/internal/stats/prepare/session/v1"
	"github.com/cufee/aftermath/tests"
	"golang.org/x/text/language"
)

type line struct {
	name, award, band string
	vehicleTier       string
	values            map[c.Tag]string
	mark              color.Color
	delta             map[c.Tag]int
}
type report struct {
	accountID           string
	accountBattles      uint64
	player, view, date  string
	modes, rows, awards []line
	omitted             int
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func difference(v, baseline frame.Value) int {
	if frame.InvalidValue.Equals(v) || frame.InvalidValue.Equals(baseline) {
		return 0
	}
	return cmp.Compare(v.Float(), baseline.Float())
}

func read[D any](name, award string, blocks []c.StatsBlock[D, string], compare bool) line {
	l := line{name: name, award: award, values: map[c.Tag]string{}, delta: map[c.Tag]int{}}
	for _, b := range blocks {
		v := b.Value()
		if b.Tag == c.TagWN8 {
			l.band = render.GetWN8TierName(v.Float())
			l.mark = render.GetWN8Colors(v.Float()).Background
		}
		if b.Tag == c.TagRankedRating {
			l.band = render.GetRatingTierName(v.Float())
		}
		if d, ok := any(b.Data).(s.BlockData); ok && compare && b.Tag != c.TagBattles && b.Tag != c.TagRankedRating && !(b.Tag == c.TagWN8 && name == "Regular") {
			l.delta[b.Tag] = difference(v, d.Career())
		}
		l.values[b.Tag] = v.String()
	}
	return l
}

func careerVehicle(name, award string, blocks []c.StatsBlock[p.BlockData, string], account frame.StatsFrame) line {
	l := read(name, award, blocks, false)
	for _, block := range blocks {
		if block.Tag == games {
			continue
		}
		baseline, err := c.PresetValue(block.Tag, account)
		check(err)
		l.delta[block.Tag] = difference(block.Value(), baseline)
	}
	return l
}

// Rebuild the aggregate after selecting played vehicles. The static session
// subtracts the old frame once in total but once per tank in the rows.
func total(a *fetch.AccountStatsOverPeriod) {
	r := &a.RegularBattles
	r.StatsFrame = fetch.VehiclesToFrame(r.Vehicles)
	var weighted, count int
	for _, v := range r.Vehicles {
		if !frame.InvalidValue.Equals(v.WN8()) {
			weighted += int(v.WN8().Float()) * int(v.Battles)
			count += int(v.Battles)
		}
	}
	if count > 0 {
		r.SetWN8(weighted / count)
	}
}

func examples(n int, variant string) (report, report) {
	return accountExamples(tests.DefaultAccountNA, n, variant)
}

func accountExamples(accountID string, n int, variant string) (report, report) {
	ctx := context.Background()
	end := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	session, career, err := tests.StaticTestingFetch().SessionStats(ctx, accountID, end.AddDate(0, 0, -2))
	check(err)
	// Capture the account count before filtering vehicles or hiding modes.
	battles := uint64(career.RegularBattles.Battles + career.RatingBattles.Battles)
	if variant == "fleet" {
		// Replay the randomized WN8 samples from the marked ten-vehicle maps.
		for i, pair := range [][2]int{
			{1321, 3378}, {2570, 3890}, {629, 380}, {2318, 1454}, {857, 1515},
			{1103, 3559}, {2222, 720}, {2798, 1943}, {3115, 3690}, {289, 3228},
		} {
			id := strconv.Itoa(i)
			session.RegularBattles.Vehicles[id].StatsFrame.SetWN8(pair[0])
			career.RegularBattles.Vehicles[id].StatsFrame.SetWN8(pair[1])
		}
	}
	names := []string{"Progetto CC55 mod. 54", "Lorraine Бесстрашный", "FV4201 Chieftain Proto", "巴顿 M48", "B-C 25 t", "ИС-7", "E 100", "Rhm.-B. WT", "Leopard 1", "T-62A", "B1", "T29"}
	tiers := []int{8, 8, 9, 10, 10, 10, 10, 8, 10, 10, 4, 7}
	var ids []string
	for i := 0; i < max(10, n); i++ {
		id := strconv.Itoa(i)
		for _, a := range []*fetch.AccountStatsOverPeriod{&session, &career} {
			if i >= n {
				delete(a.RegularBattles.Vehicles, id)
				continue
			}
			v := a.RegularBattles.Vehicles[strconv.Itoa(min(i, 9))]
			v.VehicleID = id
			v.LastBattleTime = end.Add(time.Duration(i-n) * time.Minute)
			if variant == "reordered" {
				// Exercise award routes that run north instead of south.
				v.LastBattleTime = end.Add(-[]time.Duration{4, 1, 3, 5, 2}[i] * time.Minute)
			}
			a.RegularBattles.Vehicles[id] = v
		}
		if i < n {
			ids = append(ids, id)
		}
	}
	glossary, err := tests.StaticTestingDatabase().GetVehicles(ctx, ids)
	check(err)
	tierByTitle := make(map[string]string, len(ids))
	for i, id := range ids {
		v := glossary[id]
		v.LocalizedNames[language.English] = names[i]
		v.Tier = tiers[i]
		glossary[id] = v
		tierByTitle[logic.IntToRoman(v.Tier)+" "+v.Name(language.English)] = strconv.Itoa(v.Tier)
	}
	player := "[" + career.Account.ClanTag + "]  " + career.Account.Nickname
	switch n {
	case 1:
		player = "[AMTH]  Игрок_战车_戦車_한글"
	case 8:
		player = "[__C__]  WWWWWWWWWWWWWWWWWWWWWWWW"
	case 10:
		player = "[AMTH]  Севе́р_戰車_لاعب42"
	}
	career.PeriodStart = end.AddDate(-4, 0, 0)
	career.PeriodEnd = end
	total(&session)
	total(&career)
	if variant == "regular" || variant == "selected" || variant == "empty" {
		session.RatingBattles = fetch.StatsWithVehicles{}
		career.RatingBattles = fetch.StatsWithVehicles{}
	}
	printer, err := localization.NewPrinterWithFallback("stats", language.English, language.English)
	check(err)
	opts := []c.Option{c.WithPrinter(printer, language.English)}
	a := report{accountID: session.Account.ID, accountBattles: battles, player: player, view: "Session", date: "Dec 13–15, 2026"}
	b := report{accountID: career.Account.ID, accountBattles: battles, player: player, view: "Career", date: "Dec 15, 2022 – Dec 15, 2026"}
	if variant == "selected" {
		opts = append(opts, c.WithVehicleIDs(ids...))
		vehicle := fmt.Sprintf(" · %d %s", tiers[0], names[0])
		a.view += vehicle
		b.view += vehicle
	}
	sc, err := s.NewCards(session, career, glossary, opts...)
	check(err)
	pc, err := p.NewCards(career, glossary, opts...)
	check(err)
	for i, name := range []string{"Regular", "Rating"} {
		if i == 0 && n == 0 && session.RatingBattles.Battles > 0 || i == 1 && session.RatingBattles.Battles == 0 {
			continue
		}
		var sb []c.StatsBlock[s.BlockData, string]
		var pb []c.StatsBlock[p.BlockData, string]
		for _, col := range [][]s.OverviewColumn{sc.Unrated.Overview.Blocks, sc.Rating.Overview.Blocks}[i] {
			sb = append(sb, col.Blocks...)
		}
		for _, col := range [][]p.OverviewColumn{pc.Overview.Blocks, pc.Rating.Blocks}[i] {
			pb = append(pb, col.Blocks...)
		}
		a.modes = append(a.modes, read(name, "", sb, true))
		if i == 0 || pc.Rating.Meta {
			b.modes = append(b.modes, read(name, "", pb, false))
		}
	}
	for _, v := range sc.Unrated.Vehicles {
		a.rows = append(a.rows, read(v.Meta+" "+v.Title, "", v.Blocks, true))
	}
	if variant != "selected" {
		a.omitted = n - len(a.rows)
	}
	if len(a.rows) > len(sc.Unrated.Highlights) {
		for _, h := range sc.Unrated.Highlights {
			found := false
			for i, r := range a.rows {
				if r.name == h.Title {
					a.rows[i].award = h.Meta
					found = true
					break
				}
			}
			if !found {
				a.awards = append(a.awards, read(h.Title, h.Meta, h.Blocks, false))
			}
		}
	}
	if variant != "selected" {
		for _, h := range pc.Highlights {
			b.awards = append(b.awards, careerVehicle(h.Title, h.Meta, h.Blocks, career.RegularBattles.StatsFrame))
			if variant != "fleet" && career.RatingBattles.Battles > 0 && pc.Rating.Meta {
				break
			}
		}
	}
	if variant == "fleet" {
		vehicles := career.RegularBattles.Vehicles
		slices.SortStableFunc(ids, func(a, b string) int {
			return int(vehicles[b].Battles) - int(vehicles[a].Battles)
		})
		for _, id := range ids {
			v := glossary[id]
			name := logic.IntToRoman(v.Tier) + " " + v.Name(language.English)
			var blocks []c.StatsBlock[p.BlockData, string]
			for _, k := range tankKeys {
				block := c.NewBlock[p.BlockData, string](k, p.BlockData{})
				check(block.FillValue(*vehicles[id].StatsFrame))
				blocks = append(blocks, block)
			}
			var award string
			for _, h := range b.awards {
				if h.name == name {
					award = h.award
				}
			}
			b.rows = append(b.rows, careerVehicle(name, award, blocks, career.RegularBattles.StatsFrame))
		}
	}
	if variant != "selected" && len(a.rows) != min(10, n) {
		panic("missing vehicle")
	}
	if a.omitted > 0 {
		a.view += fmt.Sprintf(" · %d of %d", len(a.rows), n)
	}
	for _, rows := range [][]line{a.rows, a.awards, b.rows, b.awards} {
		for i := range rows {
			rows[i].vehicleTier = tierByTitle[rows[i].name]
		}
	}
	return a, b
}
