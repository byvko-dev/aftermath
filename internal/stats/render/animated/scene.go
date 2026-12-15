package animated

import (
	"strconv"
	"strings"

	rc "github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/frame"
	pc "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	"github.com/cufee/aftermath/internal/stats/prepare/session/v1"
)

// Input is everything the animated card shows. It comes straight from the
// prepared session cards, the same data the still renderer uses.
type Input struct {
	Nickname string
	ClanTag  string
	Realm    string
	Cards    session.Cards
}

// number is a stat value that can count up: Final is the text the still card
// shows, and Value/Decimals/Suffix let frames format intermediate values.
type number struct {
	Final    string
	Value    float64
	Decimals int
	Suffix   string
	Numeric  bool
}

func parseNumber(v frame.Value) number {
	s := "-"
	if v != nil {
		s = v.String()
	}
	n := number{Final: s}
	body := s
	if strings.HasSuffix(body, "%") {
		n.Suffix = "%"
		body = strings.TrimSuffix(body, "%")
	}
	f, err := strconv.ParseFloat(body, 64)
	if err != nil || f < 0 {
		return n
	}
	if i := strings.IndexByte(body, '.'); i >= 0 {
		n.Decimals = len(body) - i - 1
	}
	n.Value, n.Numeric = f, true
	return n
}

// at formats the value after easing progress p in 0..1.
func (n number) at(p float64) string {
	if !n.Numeric || p >= 1 {
		return n.Final
	}
	return strconv.FormatFloat(n.Value*p, 'f', n.Decimals, 64) + n.Suffix
}

type stat struct {
	Tag   pc.Tag
	Label string
	N     number
}

func overviewStats(card session.OverviewCard) []stat {
	var out []stat
	for _, col := range card.Blocks {
		for _, b := range col.Blocks {
			out = append(out, stat{b.Tag, b.Label, parseNumber(b.Value())})
		}
	}
	return out
}

func blockStats(blocks []pc.StatsBlock[session.BlockData, string]) []stat {
	var out []stat
	for _, b := range blocks {
		out = append(out, stat{b.Tag, b.Label, parseNumber(b.Value())})
	}
	return out
}

func find(stats []stat, tag pc.Tag) (stat, bool) {
	for _, s := range stats {
		if s.Tag == tag {
			return s, true
		}
	}
	return stat{}, false
}

func without(stats []stat, tags ...pc.Tag) []stat {
	var out []stat
outer:
	for _, s := range stats {
		for _, t := range tags {
			if s.Tag == t {
				continue outer
			}
		}
		out = append(out, s)
	}
	return out
}

func wn8Color(v float64) rgb {
	c := rc.GetWN8Colors(float32(v)).Background
	if _, _, _, a := c.RGBA(); a == 0 {
		return rgb{120, 130, 150}
	}
	return fromColor(c)
}

func ratingColor(v float64) rgb {
	c := rc.GetRatingColors(float32(v)).Background
	if _, _, _, a := c.RGBA(); a == 0 {
		return rgb{120, 130, 150}
	}
	return fromColor(c)
}
