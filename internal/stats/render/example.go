package render

import (
	"time"

	"github.com/cufee/aftermath/internal/localization"
	"github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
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

	var stats, career fetch.AccountStatsOverPeriod
	stats.Account.Nickname, career.Account.Nickname = name, name
	stats.PeriodStart, stats.PeriodEnd = time.Now(), time.Now()
	stats.RegularBattles.Battles = 12
	stats.RegularBattles.BattlesWon = 7
	stats.RegularBattles.DamageDealt = 21_600
	stats.RegularBattles.SetWN8(1650)

	cards, err := session.NewCards(stats, career, nil, prepare.WithPrinter(printer, locale))
	return Session{Stats: stats, Career: career, Cards: cards, Options: common.Options{Locale: locale}}, err
}
