package main

import (
	"image"
	"math/rand/v2"
	"strconv"
)

type routePalette struct{ red, green, blue uint32 }

var palettes = map[string]routePalette{
	"original":  {redLine, greenLine, blueLine},
	"london":    {0xdc241f, 0x007d32, 0x039be5},
	"new-york":  {0xd82233, 0x009952, 0x0062cf},
	"hong-kong": {0xe60012, 0x00a040, 0x0075c2},
	"junction":  {0xd82233, 0x00833c, 0x0075c2},
}

// Use the tier names from the prepared cards so the map never has to
// decide which side of a WN8 or ranked boundary the player is on.
var stationInks = map[string]uint32{
	"Very Bad": 0xb43453, "Bad": 0xf4664b,
	"Below Average": 0xe48a2a, "Average": 0xf4c64a,
	"Above Average": 0x99bc50, "Good": 0x33965b,
	"Very Good": 0x40bdb8, "Great": 0x3987c8,
	"Unicum": 0xa18bea, "Super Unicum": 0xa5479b,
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
			m.rail(palettes["junction"].blue, 0, y, 930, y)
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
	blue := []service{tram, express}[rng.IntN(2)]
	mode := []service{ferry, tram, express}[rng.IntN(3)]
	if blue == mode {
		blue = underground
	}
	return map[uint32]service{tracks[side]: mode, tracks[1-side]: underground, p.blue: blue}, rng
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

// Draw a larger network cropped to the card. The coordinates are relative
// to the top corners so adding vehicles just reveals more of the same map.
func (m *network) districts(footer float64) {
	m.Push()
	m.Translate(0, m.header)
	m.DrawRectangle(0, 0, m.w, footer-m.header)
	m.Clip()
	if m.random.IntN(2) == 1 {
		m.Translate(m.w, 0)
		m.Scale(-1, 1)
	}
	branch := func(ink uint32, path ...float64) {
		m.routePath(path...)
		m.SetColor(rgb(ink))
		m.SetLineWidth(6 * scale)
		m.Stroke()
	}
	local := func(x, y float64, ink uint32) {
		m.dot(x, y, 9, ink)
		m.dot(x, y, 5, stock)
	}
	a, b, c := mix(stock, 0x276a9b, .075), mix(stock, 0x85758c, .10), mix(stock, 0xab7946, .10)
	x, y := 46+m.rnd(88), 315+m.rnd(72)
	branch(a, x+146, -10, x+146, 38, x, 184, x, y+119, x+103, y+222, x+103, y+364, x-150, y+617)
	branch(b, -10, y, x+95, y, x+223, y-128, x+223, -10)
	branch(c, -10, y+287, x+103, y+287, x+383, y+567, x+383, 1200)
	local(x, y, a)
	local(x+223, 125, b)
	local(x+103, y+287, c)
	x, y = m.w-44-m.rnd(110), 61+m.rnd(90)
	branch(c, x-154, -10, x-154, y, x, y+154, x, y+532, x-173, y+705, x-173, 1200)
	branch(a, m.w+10, y+53, x+30, y+53, x-112, y+195, x-112, y+395, x+24, y+531, m.w+10, y+531)
	branch(b, m.w+10, y+316, x-112, y+316, x-258, y+462, x-258, 1200)
	local(x-83, y+71, c)
	local(x, y+316, c)
	local(x-112, y+316, a)
	local(x-258, y+600, b)
	m.ResetClip()
	m.Pop()
}
