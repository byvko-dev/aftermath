package main

import (
	"image"
	"math/rand/v2"
	"strconv"
)

type routePalette struct{ red, green, overview uint32 }

var palettes = map[string]routePalette{
	"original":  {redLine, greenLine, blueLine},
	"london":    {0xdc241f, 0x007d32, 0x039be5},
	"new-york":  {0xd82233, 0x009952, 0x0062cf},
	"hong-kong": {0xe60012, 0x00a040, 0x0075c2},
	"island":    {0xd82233, 0x00833c, 0x0075c2},
	"plum":      {0xd82233, 0x00833c, 0x743c84},
	"junction":  {0xd82233, 0x00833c, 0x506375},
}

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

func paletteKey() image.Image {
	var m network
	m.start(930, 314, stock)
	for i, band := range []string{"Very Bad", "Bad", "Below Average", "Average", "Above Average", "Good", "Very Good", "Great", "Unicum", "Super Unicum"} {
		x, y := 93.+186*float64(i%5), 33.+103*float64(i/5)
		if i%5 == 0 {
			m.rail(palettes["junction"].overview, 0, y, 930, y)
		}
		m.stop(x, y, stationInks[band])
		m.txt(bold, 20, navy, x, y+39, middle, band)
	}
	m.rule(rgb(navy), 0, 212, 930, 102)
	for i, band := range []string{"Bronze", "Silver", "Gold", "Platinum", "Diamond"} {
		x := 93 + 186*float64(i)
		m.Push()
		m.Translate(x, 246)
		m.Scale(.56, .56)
		m.emblem(ferry, stationInks[band])
		m.Pop()
		m.txt(bold, 20, stock, x, 290, middle, band)
	}
	return m.dst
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
func (p routePalette) services(accountID string) (map[uint32]service, *rand.Rand) {
	id, err := strconv.ParseUint(accountID, 10, 64)
	check(err)
	rng := rand.New(rand.NewPCG(id, id))
	tracks := []uint32{p.red, p.green}
	side := rng.IntN(2)
	overview := []service{tram, express}[rng.IntN(2)]
	mode := []service{ferry, tram, express}[rng.IntN(3)]
	if overview == mode {
		overview = underground
	}
	return map[uint32]service{tracks[side]: mode, tracks[1-side]: underground, p.overview: overview}, rng
}

func (m *network) strokeRoute(ink uint32) {
	m.Push()
	m.SetLineCapButt()
	m.SetLineWidth(gauge * scale)
	m.SetColor(rgb(ink))
	switch m.routes[ink] {
	case tram, express:
		m.StrokePreserve()
		m.SetLineWidth(5 * scale)
		m.SetColor(rgb(stock))
		if m.routes[ink] == express {
			m.SetDash(19*scale, 12*scale)
		}
	case ferry:
		m.SetDash(21*scale, 11*scale)
	}
	m.Stroke()
	m.Pop()
}
