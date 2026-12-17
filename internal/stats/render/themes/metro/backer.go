package metro

// These are schematic excerpts. Keep the connections fixed and move the
// whole sheet, so a different crop never invents a new transfer.
func (m *network) backer() {
	// Keep the five-unit backer strokes just below the foreground gauge,
	// independent of how far a long name stretches the page.
	zoom := (gauge - 2.8 + m.rnd(1.4)) / 5
	m.Push()
	jade, ash, sand, rose, link := uint32(0xe7ede3), uint32(0xe9ece8), uint32(0xf3ebe0), uint32(0xf3eae3), uint32(0xe3e7e1)
	if !m.hasRegular && len(m.rating.values) == 0 {
		// Show the connected network rather than enlarging an empty stop.
		// Pan around the hubs so every crop contains a recognizable junction.
		zoom = 1.1 + m.rnd(.4)
		jade, ash, sand, rose, link = 0xc1dcd1, 0xd4dfe3, 0xecd8b9, 0xe7c8bf, 0xc4cbce
		m.Translate(m.w*.62, m.header+147)
		m.Scale(zoom, zoom)
		hubY := map[service]float64{tram: 465, ferry: 436, express: 369}[m.mode]
		m.Translate(-450+m.rnd(190)-95, -hubY+m.rnd(160)-80)
	} else {
		m.Translate(m.w/2, m.header+324)
		m.Scale(zoom, zoom)
		m.Translate(-450+m.rnd(160)-80, -330+m.rnd(120)-60)
	}
	line := func(ink uint32, xy ...float64) {
		m.routePath(xy...)
		m.SetColor(rgb(ink))
		m.SetLineWidth(5 * zoom)
		m.Stroke()
	}
	stops := func(ink uint32, xy ...float64) {
		for i := 0; i < len(xy); i += 2 {
			m.dot(xy[i], xy[i+1], 6, ink)
			m.dot(xy[i], xy[i+1], 3, stock)
		}
	}
	hub := func(x, y, span float64) {
		m.box(x-10, y-10, 20+span, 20, 10, link)
		m.box(x-6, y-6, 12+span, 12, 6, stock)
	}
	switch m.mode {
	case tram:
		// Croydon loop, then Sandilands and the fork at Arena.
		line(ash, -120, -120, 40, 40, 40, 355, 150, 465, 150, 990)
		line(sand, 20, -180, 345, 145, 345, 202)
		line(ash, 480, -160, 480, 90, 550, 160, 550, 560, 770, 780, 770, 980)
		line(jade, -160, 465, 145, 465, 240, 370, 240, 202, 455, 202, 455, 392, 528, 465, 677, 465, 873, 661, 1080, 661)
		line(jade, 240, 350, 240, 465, 528, 465)
		line(jade, 677, 465, 677, 224, 827, 74, 1060, 74)
		line(jade, 775, 126, 885, 236)
		stops(jade, 14, 465, 65, 465, 115, 465, 187, 423, 240, 320, 240, 251, 292, 202, 455, 297, 332, 465, 415, 465, 610, 465, 677, 401, 677, 347, 677, 287, 719, 182, 871, 74, 928, 74, 995, 74, 732, 520, 782, 570, 836, 624, 926, 661)
		stops(ash, 40, 141, 40, 256, 150, 570, 150, 671, 150, 772, 480, 35, 550, 246, 550, 356, 617, 627, 708, 718)
		hub(345, 202, 0)
		hub(550, 465, 0)
		hub(677, 465, 0)
		hub(775, 126, 0)
		hub(885, 236, 0)
	case ferry:
		// Circular Quay fans out to Manly, Taronga, Mosman, Neutral Bay,
		// Watsons Bay and Double Bay. The western routes share Barangaroo.
		line(jade, 486, 503, 486, 78, 603, 78, 603, 202, 486, 202)
		line(ash, 486, 503, 486, 350, 663, 173, 663, 56, 758, -39)
		line(jade, 486, 503, 486, 378, 544, 320, 708, 320, 844, 184)
		line(ash, 486, 503, 486, 407, 549, 344, 779, 344, 953, 170, 953, -100)
		line(jade, 486, 503, 486, 436, 554, 368, 883, 368, 1080, 171)
		line(ash, 486, 503, 486, 465, 559, 392, 755, 392)
		line(jade, 486, 503, 337, 354, 337, 284, 117, 284, 5, 172, -150, 172)
		line(ash, 486, 503, 313, 330, 184, 330, 103, 411, -60, 411)
		line(jade, 486, 503, 366, 383, 182, 383, 182, 559, 321, 559, 321, 745, 168, 898)
		line(ash, 321, 559, 321, 612, 24, 612)
		stops(jade, 486, 254, 486, 123, 555, 78, 603, 146, 189, 284, 264, 284, 69, 236, 244, 383, 182, 474, 321, 676, 939, 312)
		stops(ash, 663, 99, 616, 220, 565, 271, 655, 392, 246, 330, 56, 411, 167, 612)
		hub(486, 503, 0)
		hub(321, 559, 0)
		hub(755, 392, 0)
		hub(844, 184, 0)
		hub(24, 612, 0)
	case express:
		// Airport Express and Tung Chung share a corridor to Hong Kong.
		// The Island line connects Central and Admiralty below Kowloon.
		line(jade, -125, 433, 126, 182, 226, 182, 226, 528, 309, 611, 438, 611)
		line(sand, -125, 452, 132, 195, 213, 195, 213, 534, 303, 624, 438, 624)
		line(rose, -126, 128, 492, 128, 492, 556, 559, 623, 559, 636, 438, 636)
		line(jade, 985, 503, 869, 387, 869, 130, 505, 130, 505, 369, 792, 369)
		line(ash, 640, -156, 640, 476, 559, 557, 559, 648)
		line(ash, -150, 648, 970, 648, 1110, 788)
		line(sand, 559, 648, 559, 755, 444, 870, 94, 870)
		stops(ash, 640, 38, 640, 273, 640, 436, 44, 648, 155, 648, 265, 648, 353, 648, 659, 648, 742, 648, 827, 648, 927, 648)
		stops(rose, 28, 128, 108, 128, 191, 128, 272, 128, 353, 128, 434, 128, 492, 439, 492, 520)
		stops(sand, 213, 348, 559, 731, 334, 870)
		stops(jade, 576, 130, 715, 130, 786, 130, 869, 200, 869, 275, 869, 345, 723, 369, 792, 369)
		hub(213, 471, 13)
		hub(492, 222, 13)
		hub(492, 282, 13)
		hub(492, 343, 13)
		hub(640, 130, 0)
		hub(559, 648, 0)
		line(link, 438, 611, 438, 648)
		hub(438, 617, 0)
		hub(438, 648, 0)
	}
	m.Pop()
}
