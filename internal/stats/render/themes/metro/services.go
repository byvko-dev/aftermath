package metro

const (
	red   = 0xd82233
	green = 0x00833c
	slate = 0x506375
)

// Use the tier names from the prepared cards so the map never has to
// decide which side of a WN8 or ranked boundary the player is on.
var stationInks = map[string]uint32{
	"Very Bad": 0x982343, "Bad": 0xe53e32,
	"Below Average": 0xce6315, "Average": 0xba8600,
	"Above Average": 0x789222, "Good": 0x16854c,
	"Very Good": 0x008d96, "Great": 0x2265b4,
	"Unicum": 0x8246c4, "Super Unicum": 0x9d217b,
	"Bronze": 0xf2aa78, "Silver": 0xc6d4dd, "Gold": 0xffcf56,
	"Platinum": 0x78e2cf, "Diamond": 0xc6adff,
}

func (l line) bandColor() uint32 {
	if ink, ok := stationInks[l.band]; ok {
		return ink
	}
	return stock
}

type service string

const (
	underground service = "metro"
	tram        service = "tram"
	ferry       service = "ferry"
	express     service = "express"
)

// One of the two comparison tracks stays solid so a dense fleet never
// sits between two competing patterns. Color and position stay fixed.
func (m *network) services() {
	rng := m.random
	tracks := []uint32{red, green}
	side := rng.IntN(2)
	overview := []service{tram, express}[rng.IntN(2)]
	mode := []service{ferry, tram, express}[rng.IntN(3)]
	if overview == mode {
		overview = underground
	}
	m.routes = map[uint32]service{tracks[side]: mode, tracks[1-side]: underground, slate: overview}
	m.mode = mode
}

func (m *network) strokeRoute(ink uint32) {
	m.Push()
	m.SetLineCapButt()
	m.SetLineWidth(gauge)
	m.SetColor(rgb(ink))
	switch m.routes[ink] {
	case tram, express:
		m.StrokePreserve()
		m.SetLineWidth(5)
		m.SetColor(rgb(stock))
		if m.routes[ink] == express {
			m.SetDash(19, 12)
		}
	case ferry:
		m.SetDash(21, 11)
	}
	m.Stroke()
	m.Pop()
}
