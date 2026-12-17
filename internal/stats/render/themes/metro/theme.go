// Package metro renders session and career cards as transit diagrams.
package metro

import (
	"cmp"
	"fmt"
	"hash/fnv"
	"image"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/aftermath/internal/stats/frame"
	c "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	"github.com/cufee/aftermath/internal/stats/prepare/period/v1"
	"github.com/cufee/aftermath/internal/stats/prepare/session/v1"
)

const (
	ID    = "metro"
	games = c.TagBattles
	wr    = c.TagWinrate
	dmg   = c.TagAvgDamage
	wn    = c.TagWN8
	tier  = c.TagAvgTier
	rank  = c.TagRankedRating
)

func Theme() common.Theme {
	t := common.DefaultTheme()
	t.Layout = ID
	return t
}

type line struct {
	name, vehicleTier, award, band string
	values                         map[c.Tag]string
	delta                          map[c.Tag]int
}

func newLine() line {
	return line{values: make(map[c.Tag]string), delta: make(map[c.Tag]int)}
}

func (l *line) add(k c.Tag, v, baseline frame.Value) {
	l.values[k] = v.String()
	switch k {
	case wn:
		l.band = common.GetWN8TierName(v.Float())
	case rank:
		l.band = common.GetRatingTierName(v.Float())
	}
	if baseline != nil && !frame.InvalidValue.Equals(v) && !frame.InvalidValue.Equals(baseline) {
		l.delta[k] = cmp.Compare(v.Float(), baseline.Float())
	}
}

func (l line) ratingMetrics() []c.Tag {
	keys := []c.Tag{games, wr, dmg}
	if ratio := l.values[c.TagDamageRatio]; ratio != "" && ratio != frame.InvalidValue.String() {
		keys = append(keys, c.TagDamageRatio)
	}
	return keys
}

func Session(stats, previous fetch.AccountStatsOverPeriod, cards session.Cards, o common.Options) (image.Image, error) {
	m := newNetwork(stats, cards.Fleet, o, "session")
	// The session fetch returns a pre-session snapshot, not current career totals.
	m.accountBattles += uint64(previous.RegularBattles.Battles + previous.RatingBattles.Battles)
	for _, col := range cards.Unrated.Overview.Blocks {
		for _, b := range col.Blocks {
			m.regular.add(b.Tag, b.Value(), b.Data.Career())
		}
	}
	if stats.RatingBattles.Battles > 0 && len(o.VehicleIDs) == 0 {
		for _, col := range cards.Rating.Overview.Blocks {
			for _, b := range col.Blocks {
				m.rating.add(b.Tag, b.Value(), b.Data.Career())
			}
		}
	}
	if m.hasRegular && len(o.VehicleIDs) != 1 {
		m.stations(stats.RegularBattles, cards.Fleet, &previous.RegularBattles)
	}
	return m.render()
}

func Career(stats fetch.AccountStatsOverPeriod, cards period.Cards, o common.Options) (image.Image, error) {
	m := newNetwork(stats, cards.Fleet, o, "career")
	for _, col := range cards.Overview.Blocks {
		for _, b := range col.Blocks {
			m.regular.add(b.Tag, b.Value(), nil)
		}
	}
	if (cards.Rating.Meta || !m.hasRegular) && stats.RatingBattles.Battles > 0 && len(o.VehicleIDs) == 0 {
		for _, col := range cards.Rating.Blocks {
			for _, b := range col.Blocks {
				m.rating.add(b.Tag, b.Value(), nil)
			}
		}
	}
	if m.hasRegular && len(o.VehicleIDs) != 1 {
		m.stations(stats.RegularBattles, cards.Fleet, nil)
	}
	return m.render()
}

func newNetwork(stats fetch.AccountStatsOverPeriod, fleet c.Fleet, o common.Options, view c.Tag) *network {
	a := stats.Account
	id, err := strconv.ParseUint(a.ID, 10, 64)
	if err != nil {
		h := fnv.New64a()
		h.Write([]byte(a.ID))
		id = h.Sum64()
	}
	m := &network{
		accountID:      id,
		accountBattles: uint64(stats.RegularBattles.Battles + stats.RatingBattles.Battles),
		hasRegular:     stats.RegularBattles.Battles > 0,
		random:         rand.New(rand.NewPCG(id, id)),
		player:         a.Nickname,
		regular:        newLine(),
		rating:         newLine(),
		labels:         make(map[c.Tag]string),
		date:           dates(stats.PeriodStart, stats.PeriodEnd),
	}
	if a.ClanTag != "" {
		m.player = "[" + a.ClanTag + "]  " + m.player
	}
	for k, fallback := range map[c.Tag]string{
		games: "Battles", wr: "Winrate", dmg: "Damage", wn: "WN8", rank: "Rating",
		tier: "Tier", c.TagAccuracy: "Accuracy", c.TagDamageRatio: "Dmg. Ratio",
		"career": "Career", "session": "Session",
		"no_battles": "No battles recorded", "overview_rating": "Rating Battles",
	} {
		key := "label_" + string(k)
		label := o.Printer(key)
		if label == "" || label == key {
			label = fallback
		}
		m.labels[k] = label
	}
	// In a filtered view the overview replaces the vehicle row. Keep its
	// numeric tier after the localized name, even with a cold glossary cache.
	if len(o.VehicleIDs) == 1 {
		if vehicle, ok := fleet.Glossary[o.VehicleIDs[0]]; ok && vehicle.Tier > 0 {
			vehicle.ID = o.VehicleIDs[0]
			o.FooterText = []string{vehicle.Name(fleet.Locale), strconv.Itoa(vehicle.Tier)}
		}
	}
	m.view = strings.Join(append([]string{m.labels[view]}, o.FooterText...), " · ")
	m.services()
	return m
}

func dates(start, end time.Time) string {
	// The API reports Unix zero when the player has never played.
	if end.Unix() <= 0 {
		return ""
	}
	if start.Unix() <= 0 || start.Format(time.DateOnly) == end.Format(time.DateOnly) {
		return end.Format("Jan 2, 2006")
	}
	if start.Year() != end.Year() {
		return start.Format("Jan 2, 2006") + " – " + end.Format("Jan 2, 2006")
	}
	if start.Month() == end.Month() {
		return start.Format("Jan 2") + "–" + end.Format("2, 2006")
	}
	return start.Format("Jan 2") + " – " + end.Format("Jan 2, 2006")
}

func (m *network) stations(stats fetch.StatsWithVehicles, fleet c.Fleet, previous *fetch.StatsWithVehicles) {
	ids := make([]string, 0, len(stats.Vehicles))
	for id, v := range stats.Vehicles {
		if v.StatsFrame != nil && v.Battles > 0 {
			ids = append(ids, id)
		}
	}
	slices.SortFunc(ids, func(a, b string) int {
		x, y := stats.Vehicles[a], stats.Vehicles[b]
		if previous != nil {
			return cmp.Or(y.LastBattleTime.Compare(x.LastBattleTime), strings.Compare(a, b))
		}
		return cmp.Or(cmp.Compare(y.Battles, x.Battles), strings.Compare(a, b))
	})
	// Reserve places for highlighted vehicles outside the first ten without
	// duplicating any train stop or changing the order of the displayed rows.
	ordinary := 10 - len(fleet.Awards)
	for _, id := range ids {
		award := fleet.Awards[id]
		if award == "" {
			if ordinary <= 0 {
				continue
			}
			ordinary--
		}
		vehicle := fleet.Glossary[id]
		vehicle.ID = id
		row := newLine()
		row.name = vehicle.Name(fleet.Locale)
		if vehicle.Tier > 0 {
			row.vehicleTier = strconv.Itoa(vehicle.Tier)
		}
		if previous == nil || len(ids) > len(fleet.Awards) {
			row.award = award
		}
		// Frame accessors memoize derived values. Work on copies so concurrent
		// renders of one snapshot never write through the vehicle pointers.
		v := *stats.Vehicles[id].StatsFrame
		baseline := stats.StatsFrame
		if previous != nil {
			baseline = frame.StatsFrame{}
			if old := previous.Vehicles[id].StatsFrame; old != nil {
				baseline = *old
			}
		}
		row.add(wn, v.WN8(), baseline.WN8())
		row.add(dmg, v.AvgDamage(), baseline.AvgDamage())
		row.add(wr, v.WinRate(), baseline.WinRate())
		row.add(games, v.Battles, nil)
		m.vehicles = append(m.vehicles, row)
	}
	if len(ids) > len(m.vehicles) {
		m.view += fmt.Sprintf(" · %d/%d", len(m.vehicles), len(ids))
	}
}
