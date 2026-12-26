package render

import (
	"time"

	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/localization"
	"github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/aftermath/internal/stats/frame"
	prepare "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	"github.com/cufee/aftermath/internal/stats/prepare/session/v1"
	"golang.org/x/text/language"
)

// ExampleSession is what a theme can be shown with before there are any stats to draw.
func ExampleSession(name string, locale language.Tag) (Session, error) {
	printer, err := localization.NewPrinterWithFallback("stats", locale, language.English)
	if err != nil {
		return Session{}, err
	}

	now := time.Now()
	vehicle := func(id string, last time.Time, battles, won, damage, wn8 int) frame.VehicleStatsFrame {
		stats := frame.StatsFrame{Battles: frame.ValueInt(battles), BattlesWon: frame.ValueInt(won), DamageDealt: frame.ValueInt(damage)}
		stats.SetWN8(wn8)
		return frame.VehicleStatsFrame{VehicleID: id, StatsFrame: &stats, LastBattleTime: last}
	}
	glossary := make(map[string]models.Vehicle)
	for id, tank := range map[string]struct {
		name string
		tier int
	}{"tiger": {"Tiger I", 7}, "is3": {"IS-3", 8}, "t3485": {"T-34-85", 6}} {
		glossary[id] = models.Vehicle{ID: id, Tier: tank.tier, LocalizedNames: map[language.Tag]string{language.English: tank.name}}
	}

	var stats, career fetch.AccountStatsOverPeriod
	stats.Account.Nickname, career.Account.Nickname = name, name
	stats.PeriodStart, stats.PeriodEnd = now, now
	stats.RegularBattles.Vehicles = map[string]frame.VehicleStatsFrame{
		"tiger": vehicle("tiger", now, 5, 3, 8_500, 1920),
		"is3":   vehicle("is3", now.Add(-time.Hour), 4, 2, 8_000, 1540),
		"t3485": vehicle("t3485", now.Add(-2*time.Hour), 3, 2, 3_900, 1380),
	}
	for _, vehicle := range stats.RegularBattles.Vehicles {
		stats.RegularBattles.Add(*vehicle.StatsFrame)
	}
	stats.RegularBattles.SetWN8(1650)

	cards, err := session.NewCards(stats, career, glossary, prepare.WithPrinter(printer, locale))
	return Session{Stats: stats, Career: career, Cards: cards, Glossary: glossary, Options: common.Options{Locale: locale}}, err
}
