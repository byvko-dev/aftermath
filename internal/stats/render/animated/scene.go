package animated

import (
	"slices"
	"strconv"
	"strings"

	rc "github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/frame"
	pc "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	"github.com/cufee/aftermath/internal/stats/prepare/session/v1"
)

type ViewKind string

const (
	ViewSession ViewKind = "session"
	ViewCareer  ViewKind = "career"
)

// Input is everything a card shows. It comes straight from the prepared
// session cards, the same data the still renderer uses. For the career view,
// pass cards prepared from career stats on both sides.
type Input struct {
	Kind     ViewKind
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

// stat is one value with the reference it is judged against: the career
// value in the session view, or the player's overall value in the career view.
type stat struct {
	Tag   pc.Tag
	Label string
	N     number
	Ref   number
}

// trend is +1 when the value beats its reference, -1 when it is worse, 0 when
// there is nothing to compare.
func (s stat) trend() int {
	if s.Tag == pc.TagBattles { // more battles is neither better nor worse
		return 0
	}
	if !s.N.Numeric || !s.Ref.Numeric || s.Ref.Value == 0 || s.N.Value == s.Ref.Value {
		return 0
	}
	if s.N.Value > s.Ref.Value {
		return 1
	}
	return -1
}

type tank struct {
	Name  string
	Tier  string
	Label string // highlight label
	Stats []stat
}

func (t tank) get(tag pc.Tag) stat {
	s, _ := find(t.Stats, tag)
	return s
}

// view is the card's content, independent of any design.
type view struct {
	Kind       ViewKind
	Nickname   string
	ClanTag    string
	Realm      string
	Overview   []stat
	RatingName string
	Rating     []stat
	Highlights []tank
	Tanks      []tank
}

func (v view) title() string {
	if v.Kind == ViewCareer {
		return "Career"
	}
	return "Session"
}

func (v view) hasRating() bool {
	b, ok := find(v.Rating, pc.TagBattles)
	return ok && b.N.Value > 0
}

func newView(in Input) view {
	v := view{Kind: in.Kind, Nickname: in.Nickname, ClanTag: in.ClanTag, Realm: in.Realm}
	if v.Kind == "" {
		v.Kind = ViewSession
	}
	session := v.Kind == ViewSession
	v.Overview = overviewStats(in.Cards.Unrated.Overview, session)
	v.RatingName = in.Cards.Rating.Overview.Title
	v.Rating = overviewStats(in.Cards.Rating.Overview, session)
	for _, c := range in.Cards.Unrated.Highlights {
		v.Highlights = append(v.Highlights, tank{Name: c.Title, Label: c.Meta, Stats: blockStats(c.Blocks, false)})
	}
	for _, c := range in.Cards.Unrated.Vehicles {
		v.Tanks = append(v.Tanks, tank{Name: c.Title, Tier: c.Meta, Stats: blockStats(c.Blocks, session)})
	}
	if !session {
		// most played first, each tank judged against the player's overall numbers
		slices.SortStableFunc(v.Tanks, func(a, b tank) int {
			return int(b.get(pc.TagBattles).N.Value - a.get(pc.TagBattles).N.Value)
		})
		for i := range v.Tanks {
			for k := range v.Tanks[i].Stats {
				if o, ok := find(v.Overview, v.Tanks[i].Stats[k].Tag); ok && o.Tag != pc.TagBattles {
					v.Tanks[i].Stats[k].Ref = o.N
				}
			}
		}
	}
	return v
}

func overviewStats(card session.OverviewCard, withRef bool) []stat {
	var out []stat
	for _, col := range card.Blocks {
		out = append(out, blockStats(col.Blocks, withRef)...)
	}
	return out
}

func blockStats(blocks []pc.StatsBlock[session.BlockData, string], withRef bool) []stat {
	var out []stat
	for _, b := range blocks {
		s := stat{Tag: b.Tag, Label: b.Label, N: parseNumber(b.Value())}
		if withRef {
			s.Ref = parseNumber(b.Data.Career())
		}
		out = append(out, s)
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

var (
	better = rgb{70, 220, 120}
	worse  = rgb{255, 90, 90}
)
