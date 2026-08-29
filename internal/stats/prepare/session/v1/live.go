package session

import (
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	common "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
)

var liveVehicleTags = []common.Tag{common.TagAvgDamage, common.TagFrags, common.TagSpotted, common.TagDamageRatio, common.TagWN8}

// BattleResult is the outcome of a single battle in a live session update.
type BattleResult int

const (
	BattleResultUnknown BattleResult = iota
	BattleResultVictory
	BattleResultDefeat
)

// Label returns the localization key for this result, empty when unknown.
func (r BattleResult) Label() string {
	switch r {
	case BattleResultVictory:
		return "label_victory"
	case BattleResultDefeat:
		return "label_defeat"
	default:
		return ""
	}
}

// LiveCard is a single-battle card against the running session.
// Input slices are ordered newest battle first to match chat flow.
type LiveCard struct {
	VehicleCard
	Result BattleResult
}

// NewLiveCards prepares a single-battle update against the running session.
// Live cards use only values that remain meaningful for both periods.
func NewLiveCards(update, runningSession fetch.AccountStatsOverPeriod, glossary map[string]models.Vehicle, opts ...common.Option) (Cards, error) {
	opts = append(opts, common.WithVehicleTags(liveVehicleTags...))
	return NewCards(update, runningSession, glossary, opts...)
}
