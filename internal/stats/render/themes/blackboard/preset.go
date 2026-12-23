package blackboard

import (
	"image/color"
	"time"
	_ "time/tzdata"

	"github.com/cufee/am-wg-proxy-next/v2/types"
)

type timePreset string

const (
	presetMorning    timePreset = "morning"
	presetGoldenHour timePreset = "golden_hour"
	presetNight      timePreset = "night"
)

type presetSpec struct {
	key     timePreset
	handCol color.NRGBA
}

var presetSpecs = map[timePreset]presetSpec{
	presetMorning: {
		key:     presetMorning,
		handCol: color.NRGBA{26, 32, 48, 242},
	},
	presetGoldenHour: {
		key:     presetGoldenHour,
		handCol: color.NRGBA{22, 19, 42, 242},
	},
	presetNight: {
		key:     presetNight,
		handCol: color.NRGBA{14, 18, 36, 242},
	},
}

// Geometry constants matching our straight-on 1444x926 backers and 119x121 blank-face clocks.
const (
	backerWidth  = 1444
	backerHeight = 926
	slateLeft    = 102
	slateTop     = 152
	slateWidth   = 1320
	slateHeight  = 616
	careerCropX  = 740
	clockCenterX = 648
	clockTopY    = 12
	clockDialCX  = 58.95
	clockDialCY  = 60.22
	clockDialRX  = 49.42
	clockDialRY  = 50.48
)

var (
	locNA = mustLoadLocation("America/Chicago")
	locEU = mustLoadLocation("Europe/Berlin")
	locAS = mustLoadLocation("Asia/Singapore")
	locRU = mustLoadLocation("Europe/Moscow")
	locCN = mustLoadLocation("Asia/Shanghai")
)

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC
	}
	return loc
}

// realmLocation maps a WoT Blitz realm to its population-center server timezone.
func realmLocation(realm types.Realm) *time.Location {
	switch realm {
	case types.RealmNorthAmerica:
		return locNA
	case types.RealmEurope:
		return locEU
	case types.RealmAsia:
		return locAS
	case types.RealmRussia:
		return locRU
	case types.RealmChina:
		return locCN
	default:
		return time.UTC
	}
}

// selectPreset converts refTime into the realm's server timezone and chooses one of 3 time-of-day presets:
//   - 06:00 - 15:59 -> Morning / Day
//   - 16:00 - 20:29 -> Golden Hour
//   - 20:30 - 05:59 -> Full Moon Night
func selectPreset(realm types.Realm, refTime time.Time) (presetSpec, time.Time) {
	if refTime.IsZero() {
		refTime = time.Now().UTC()
	}
	local := refTime.In(realmLocation(realm))
	mins := local.Hour()*60 + local.Minute()
	switch {
	case mins >= 6*60 && mins < 16*60:
		return presetSpecs[presetMorning], local
	case mins >= 16*60 && mins < 20*60+30:
		return presetSpecs[presetGoldenHour], local
	default:
		return presetSpecs[presetNight], local
	}
}
