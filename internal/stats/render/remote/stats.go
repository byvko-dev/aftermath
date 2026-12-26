package remote

import (
	"slices"
	"time"

	"golang.org/x/text/language"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/aftermath/internal/stats/frame"
	"github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	"github.com/cufee/aftermath/internal/stats/prepare/period/v1"
	"github.com/cufee/aftermath/internal/stats/render"
	renderv1 "github.com/cufee/aftermath/proto/aftermath/render/v1"
	statsv1 "github.com/cufee/aftermath/proto/aftermath/stats/v1"
)

var highlightKinds = map[common.Tag]renderv1.HighlightKind{
	common.TagBattles:        renderv1.HighlightKind_HIGHLIGHT_KIND_MOST_BATTLES,
	common.TagWN8:            renderv1.HighlightKind_HIGHLIGHT_KIND_HIGHEST_WN8,
	common.TagAvgDamage:      renderv1.HighlightKind_HIGHLIGHT_KIND_HIGHEST_DAMAGE,
	common.TagLastBattleTime: renderv1.HighlightKind_HIGHLIGHT_KIND_LATEST_BATTLE,
}

func sessionRequest(data render.Session) (*renderv1.SessionRequest, error) {
	tier, err := averageTier(data.Stats, data.Glossary)
	if err != nil {
		return nil, err
	}

	played := make([]frame.VehicleStatsFrame, 0, len(data.Stats.RegularBattles.Vehicles))
	for _, vehicle := range data.Stats.RegularBattles.Vehicles {
		if vehicle.Battles > 0 {
			played = append(played, vehicle)
		}
	}
	slices.SortFunc(played, func(a, b frame.VehicleStatsFrame) int {
		return b.LastBattleTime.Compare(a.LastBattleTime)
	})
	vehicles := make([]*statsv1.Vehicle, 0, len(played))
	for _, vehicle := range played {
		vehicles = append(vehicles, encodeVehicle(vehicle, data.Glossary, data.Options.Locale))
	}

	return &renderv1.SessionRequest{Session: &statsv1.Session{
		Player:      encodePlayer(data.Stats.Account),
		Period:      encodePeriod(data.Stats.PeriodStart, data.Stats.PeriodEnd),
		Regular:     encodeStats(&data.Stats.RegularBattles.StatsFrame),
		Rating:      encodeRating(&data.Stats.RatingBattles.StatsFrame),
		AverageTier: tier,
		Vehicles:    vehicles,
		Career:      encodeStats(&data.Career.RegularBattles.StatsFrame),
	}}, nil
}

func careerRequest(data render.Period) (*renderv1.CareerRequest, error) {
	tier, err := averageTier(data.Stats, data.Glossary)
	if err != nil {
		return nil, err
	}
	highlighted, err := period.Highlights(data.Stats)
	if err != nil {
		return nil, err
	}

	career := &statsv1.Career{
		Player:      encodePlayer(data.Stats.Account),
		Period:      encodePeriod(data.Stats.PeriodStart, data.Stats.PeriodEnd),
		Regular:     encodeStats(&data.Stats.RegularBattles.StatsFrame),
		AverageTier: tier,
	}
	// rating stats always cover the whole account
	if data.Options.VehicleIDs == nil {
		career.Rating = encodeRating(&data.Stats.RatingBattles.StatsFrame)
	}

	highlights := make([]*renderv1.Highlight, 0, len(highlighted))
	for _, h := range highlighted {
		highlights = append(highlights, &renderv1.Highlight{
			Kind:    highlightKinds[h.Highlight.CompareWith],
			Vehicle: encodeVehicle(h.Vehicle, data.Glossary, data.Options.Locale),
		})
	}
	return &renderv1.CareerRequest{Career: career, Highlights: highlights}, nil
}

func encodePlayer(account models.Account) *statsv1.Player {
	return &statsv1.Player{Nickname: account.Nickname, ClanTag: account.ClanTag}
}

func encodePeriod(start, end time.Time) *statsv1.Period {
	p := &statsv1.Period{End: timestamppb.New(end)}
	if !start.IsZero() {
		p.Start = timestamppb.New(start)
	}
	return p
}

func encodeStats(stats *frame.StatsFrame) *statsv1.Stats {
	encoded := &statsv1.Stats{
		Battles:        uint32(max(0, stats.Battles)),
		Wins:           uint32(max(0, stats.BattlesWon)),
		Survived:       uint32(max(0, stats.BattlesSurvived)),
		Frags:          uint32(max(0, stats.Frags)),
		DamageDealt:    uint64(max(0, stats.DamageDealt)),
		DamageReceived: uint64(max(0, stats.DamageReceived)),
		ShotsFired:     uint32(max(0, stats.ShotsFired)),
		ShotsHit:       uint32(max(0, stats.ShotsHit)),
	}
	if wn8 := stats.WN8(); !frame.InvalidValue.Equals(wn8) {
		encoded.Wn8 = new(uint32(wn8.Float()))
	}
	return encoded
}

func encodeRating(stats *frame.StatsFrame) *statsv1.RatingStats {
	encoded := &statsv1.RatingStats{Stats: encodeStats(stats)}
	if points := stats.Rating(); !frame.InvalidValue.Equals(points) {
		encoded.Points = new(uint32(points.Float()))
	}
	return encoded
}

func encodeVehicle(stats frame.VehicleStatsFrame, glossary map[string]models.Vehicle, locale language.Tag) *statsv1.Vehicle {
	vehicle := glossary[stats.VehicleID]
	vehicle.ID = stats.VehicleID
	return &statsv1.Vehicle{
		Name:  vehicle.Name(locale),
		Tier:  uint32(vehicle.Tier),
		Stats: encodeStats(stats.StatsFrame),
	}
}

func averageTier(stats fetch.AccountStatsOverPeriod, glossary map[string]models.Vehicle) (*float64, error) {
	tier, err := common.PresetValue(common.TagAvgTier, frame.StatsFrame{}, stats.RegularBattles.Vehicles, glossary)
	if err != nil || frame.InvalidValue.Equals(tier) {
		return nil, err
	}
	return new(float64(tier.Float())), nil
}
