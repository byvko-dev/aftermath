package blackboard

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
	"time"

	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/render/assets"
	"github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	"github.com/cufee/aftermath/internal/stats/frame"
	prepare "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	periodprep "github.com/cufee/aftermath/internal/stats/prepare/period/v1"
	sessionprep "github.com/cufee/aftermath/internal/stats/prepare/session/v1"
	"github.com/cufee/facepaint/style"
)

const chalkGrainStrength = 0.56

type unifiedBlock struct {
	label     string
	val       string
	floatVal  float32
	isWN8     bool
	isRating  bool
	isBattles bool
	delta     int
}

type highlightItem struct {
	meta   string
	title  string
	blocks []unifiedBlock
}

type overviewCol struct {
	isHero bool
	blocks []unifiedBlock
}

type vehicleRow struct {
	name   string
	btl    string
	wr     string
	dmg    string
	wn8    string
	wn8Val float32
	wrDir  int
	dmgDir int
	wn8Dir int
}

type boardInput struct {
	nickname      string
	clanTag       string
	headerRight   string
	regularTitle  string
	ratingTitle   string
	vehiclesTitle string
	colHeaders    [4]string // Btl, Winrate, Damage, WN8
	regular       []overviewCol
	rating        []overviewCol
	highlights    []highlightItem
	vehicles      []vehicleRow
	cropped       bool
	localTime     time.Time
	realmCode     string
}

// Theme returns the Japanese school blackboard theme with automatic server-time lighting and live clock hands.
func Theme() common.Theme {
	noBlur := 0.0
	base := common.DefaultTheme()
	base.Background = backerImages[presetGoldenHour]
	base.BackgroundBlur = &noBlur
	base.TextPrimary = func() style.StyleOptions {
		return style.NewStyle(func(s *style.Style) { s.Color = chalkWhite })
	}
	base.TextSecondary = func() style.StyleOptions {
		return style.NewStyle(func(s *style.Style) { s.Color = chalkSoft })
	}
	base.TextAlt = func() style.StyleOptions {
		return style.NewStyle(func(s *style.Style) { s.Color = chalkMuted })
	}
	base.CustomRenderer = customRenderer{}
	return base
}

type customRenderer struct{}

func (customRenderer) RenderSession(sessionData, careerData fetch.AccountStatsOverPeriod, cards sessionprep.Cards, subs []models.UserSubscription, opts common.Options) (image.Image, error) {
	return renderSession(sessionData, careerData, cards, subs, opts)
}

func (customRenderer) RenderPeriod(stats fetch.AccountStatsOverPeriod, cards periodprep.Cards, subs []models.UserSubscription, opts common.Options) (image.Image, error) {
	return renderPeriod(stats, cards, subs, opts)
}

func renderSession(sessionData, careerData fetch.AccountStatsOverPeriod, cards sessionprep.Cards, _ []models.UserSubscription, _ common.Options) (image.Image, error) {
	shouldUnrated := sessionData.RegularBattles.Battles > 0 || sessionData.RatingBattles.Battles < 1
	shouldRating := sessionData.RatingBattles.Battles > 0
	shouldHighlights := sessionData.RegularBattles.Battles > 0 && len(cards.Unrated.Vehicles) > len(cards.Unrated.Highlights)

	var regCols, ratCols []overviewCol
	if shouldUnrated {
		regCols = fromSessionOverview(cards.Unrated.Overview.Blocks)
	}
	if shouldRating {
		ratCols = fromSessionOverview(cards.Rating.Overview.Blocks)
	}
	var hls []highlightItem
	if shouldHighlights {
		hls = fromSessionHighlights(cards.Unrated.Highlights)
	}
	vehs, colHdrs := fromSessionVehicles(cards.Unrated.Vehicles)

	refTime := sessionData.LastBattleTime
	if refTime.IsZero() {
		refTime = careerData.LastBattleTime
	}
	if refTime.IsZero() {
		refTime = sessionData.PeriodEnd
	}
	realm := careerData.Realm
	if realm == "" {
		realm = sessionData.Realm
	}
	spec, localTime := selectPreset(realm, refTime)

	regTitle := cards.Unrated.Overview.Title
	if regTitle == "" {
		regTitle = "Regular Battles"
	}
	ratTitle := cards.Rating.Overview.Title
	if ratTitle == "" {
		ratTitle = "Rating Battles"
	}

	in := boardInput{
		nickname:      careerData.Account.Nickname,
		clanTag:       careerData.Account.ClanTag,
		headerRight:   "Session Stats",
		regularTitle:  regTitle,
		ratingTitle:   ratTitle,
		vehiclesTitle: "Session Vehicles",
		colHeaders:    colHdrs,
		regular:       regCols,
		rating:        ratCols,
		highlights:    hls,
		vehicles:      vehs,
		cropped:       len(vehs) == 0,
		localTime:     localTime,
		realmCode:     realmShortCode(realm.String()),
	}
	return composeBlackboard(spec, in), nil
}

func renderPeriod(stats fetch.AccountStatsOverPeriod, cards periodprep.Cards, _ []models.UserSubscription, opts common.Options) (image.Image, error) {
	if len(cards.Overview.Blocks) == 0 && len(cards.Highlights) == 0 && len(cards.Rating.Blocks) == 0 {
		return nil, errors.New("blackboard: no cards to render")
	}

	shouldUnrated := stats.RegularBattles.Battles > 0 || stats.RatingBattles.Battles < 1
	shouldRating := cards.Rating.Meta && stats.RatingBattles.Battles > 0 && opts.VehicleIDs == nil
	singleVehicle := len(opts.VehicleIDs) == 1

	var regCols, ratCols []overviewCol
	if shouldUnrated {
		regCols = fromPeriodOverview(cards.Overview.Blocks)
	}
	if shouldRating {
		ratCols = fromPeriodOverview(cards.Rating.Blocks)
	}

	var hls []highlightItem
	if !singleVehicle {
		hls = fromPeriodHighlights(cards.Highlights)
		if len(hls) > 2 {
			hls = hls[:2]
		}
	}

	refTime := stats.LastBattleTime
	if refTime.IsZero() {
		refTime = stats.PeriodEnd
	}
	spec, localTime := selectPreset(stats.Realm, refTime)

	headerRight := periodHeaderLabel(stats.PeriodStart, stats.PeriodEnd, singleVehicle)
	regTitle := cards.Overview.Title
	if regTitle == "" {
		regTitle = "Regular Battles"
	}
	ratTitle := cards.Rating.Title
	if ratTitle == "" {
		ratTitle = "Rating Battles"
	}

	in := boardInput{
		nickname:     stats.Account.Nickname,
		clanTag:      stats.Account.ClanTag,
		headerRight:  headerRight,
		regularTitle: regTitle,
		ratingTitle:  ratTitle,
		regular:      regCols,
		rating:       ratCols,
		highlights:   hls,
		cropped:      true,
		localTime:    localTime,
		realmCode:    realmShortCode(stats.Realm.String()),
	}
	return composeBlackboard(spec, in), nil
}

func periodHeaderLabel(start, end time.Time, singleVehicle bool) string {
	if singleVehicle {
		return "Vehicle Stats"
	}
	if !start.IsZero() && !end.IsZero() {
		days := int(math.Round(end.Sub(start).Hours() / 24.0))
		if days >= 1 && days <= 365 {
			return fmt.Sprintf("%dd Period", days)
		}
	}
	return "Career Stats"
}

func realmShortCode(realm string) string {
	switch strings.ToUpper(realm) {
	case "NA", "NORTH AMERICA", "COM":
		return "NA"
	case "EU", "EUROPE":
		return "EU"
	case "ASIA", "AS":
		return "AS"
	case "RU", "RUSSIA":
		return "RU"
	case "CN", "CHINA":
		return "CN"
	default:
		if len(realm) > 2 {
			return strings.ToUpper(realm[:2])
		}
		return strings.ToUpper(realm)
	}
}

func deltaDir(d sessionprep.BlockData) int {
	if d.S == nil || d.C == nil {
		return 0
	}
	sf, cf := d.S.Float(), d.C.Float()
	if sf == frame.InvalidValue.Float() || cf == frame.InvalidValue.Float() {
		return 0
	}
	if sf > cf {
		return 1
	}
	if sf < cf {
		return -1
	}
	return 0
}

func fromPeriodOverview(cols []periodprep.OverviewColumn) []overviewCol {
	out := make([]overviewCol, 0, len(cols))
	for _, c := range cols {
		isHero := len(c.Blocks) == 1 && (c.Blocks[0].Tag == prepare.TagWN8 || c.Blocks[0].Tag == prepare.TagRankedRating)
		oc := overviewCol{isHero: isHero}
		for _, b := range c.Blocks {
			oc.blocks = append(oc.blocks, unifiedBlock{
				label: b.Label, val: b.V.String(), floatVal: b.Value().Float(),
				isWN8: b.Tag == prepare.TagWN8, isRating: b.Tag == prepare.TagRankedRating, isBattles: b.Tag == prepare.TagBattles,
			})
		}
		out = append(out, oc)
	}
	return out
}

func fromSessionOverview(cols []sessionprep.OverviewColumn) []overviewCol {
	out := make([]overviewCol, 0, len(cols))
	for _, c := range cols {
		oc := overviewCol{isHero: c.Flavor == sessionprep.BlockFlavorWN8 || c.Flavor == sessionprep.BlockFlavorRating}
		for _, b := range c.Blocks {
			oc.blocks = append(oc.blocks, unifiedBlock{
				label: b.Label, val: b.V.String(), floatVal: b.Value().Float(),
				isWN8: b.Tag == prepare.TagWN8, isRating: b.Tag == prepare.TagRankedRating, isBattles: b.Tag == prepare.TagBattles,
				delta: deltaDir(b.Data),
			})
		}
		out = append(out, oc)
	}
	return out
}

func fromSessionHighlights(hl []sessionprep.VehicleCard) []highlightItem {
	out := make([]highlightItem, 0, len(hl))
	for _, h := range hl {
		hi := highlightItem{meta: h.Meta, title: h.Title}
		for _, b := range h.Blocks {
			hi.blocks = append(hi.blocks, unifiedBlock{label: b.Label, val: b.V.String(), floatVal: b.Value().Float(), isWN8: b.Tag == prepare.TagWN8})
		}
		out = append(out, hi)
	}
	return out
}

func fromPeriodHighlights(hl []periodprep.VehicleCard) []highlightItem {
	out := make([]highlightItem, 0, len(hl))
	for _, h := range hl {
		hi := highlightItem{meta: h.Meta, title: h.Title}
		for _, b := range h.Blocks {
			hi.blocks = append(hi.blocks, unifiedBlock{label: b.Label, val: b.V.String(), floatVal: b.Value().Float(), isWN8: b.Tag == prepare.TagWN8})
		}
		out = append(out, hi)
	}
	return out
}

func fromSessionVehicles(vs []sessionprep.VehicleCard) ([]vehicleRow, [4]string) {
	headers := [4]string{"Btl", "Winrate", "Damage", "WN8"}
	out := make([]vehicleRow, 0, len(vs))
	for _, v := range vs {
		row := vehicleRow{name: strings.TrimSpace(v.Meta + " " + v.Title)}
		for _, b := range v.Blocks {
			switch b.Tag {
			case prepare.TagBattles:
				row.btl = b.V.String()
			case prepare.TagWinrate:
				row.wr = b.V.String()
				row.wrDir = deltaDir(b.Data)
				if b.Label != "" {
					headers[1] = b.Label
				}
			case prepare.TagAvgDamage:
				row.dmg = b.V.String()
				row.dmgDir = deltaDir(b.Data)
				if b.Label != "" {
					headers[2] = b.Label
				}
			case prepare.TagWN8:
				row.wn8 = b.V.String()
				row.wn8Val = b.Value().Float()
				row.wn8Dir = deltaDir(b.Data)
				if b.Label != "" {
					headers[3] = b.Label
				}
			}
		}
		out = append(out, row)
	}
	return out, headers
}

func chalkWN8Icon(val float32, size int, tiny bool, seed uint64) *image.NRGBA {
	cols := common.GetWN8Colors(val)
	if val <= 0 {
		cols.Background = common.TextAlt
	}
	tint := pastelChalkTint(cols.Background)
	var raw image.Image
	if tiny {
		raw = common.AftermathLogo(color.White, common.TinyLogoOptions())
	} else {
		raw = common.AftermathLogo(color.White, common.DefaultLogoOptions())
	}
	return renderSolidChalkIcon(raw, tint, size, tiny, seed)
}

func chalkRatingIcon(val float32, size int, seed uint64) *image.NRGBA {
	name := "rating-" + common.GetRatingIconName(val)
	raw, ok := assets.GetLoadedImage(name)
	if !ok || raw == nil {
		return nil
	}
	cols := common.GetRatingColors(val)
	if val <= 0 {
		cols.Background = common.TextAlt
	}
	return renderSolidChalkIcon(raw, pastelChalkTint(cols.Background), size, false, seed)
}

func drawChalkHighlightBox(dst *image.NRGBA, fs *fontSet, x, y, w, h float64, hItem highlightItem, accent color.NRGBA, seed uint64) {
	drawChalkRect(dst, x, y, w, h, color.NRGBA{accent.R, accent.G, accent.B, 155}, 1.9, seed)
	drawChalkStar(dst, x+17, y+19, 6.0, accent, seed+1)
	drawChalkText(dst, fs.Body(15), 15, hItem.meta, x+29, y+24, accent, alignLeft, 0, seed+2)

	maxTitleW := w - 24
	titleSz := 21.0
	for _, sz := range []float64{21.0, 19.5, 18.0, 16.5, 15.0} {
		tw, _, _ := measureText(fs.Body(sz), hItem.title)
		titleSz = sz
		if tw <= maxTitleW {
			break
		}
	}
	title := hItem.title
	tf := fs.Body(titleSz)
	for len(title) > 8 {
		tw, _, _ := measureText(tf, title)
		if tw <= maxTitleW {
			break
		}
		title = title[:len(title)-2] + "…"
	}
	drawChalkText(dst, tf, titleSz, title, x+12, y+49, chalkWhite, alignLeft, 0, seed+3)
	drawChalkDashedLine(dst, x+10, y+57, x+w-10, color.NRGBA{accent.R, accent.G, accent.B, 92}, 5, 4, 1.0, seed+4)

	n := len(hItem.blocks)
	if n == 0 {
		return
	}
	if n > 3 {
		n = 3
	}
	colW := (w - 16) / float64(n)
	for j := 0; j < n; j++ {
		b := hItem.blocks[j]
		cx := x + 8 + colW*(float64(j)+0.5)
		vc := chalkWhite
		if b.isWN8 {
			vc = pastelChalkTint(common.GetWN8Colors(b.floatVal).Background)
		}
		drawChalkText(dst, fs.Display(22), 22, b.val, cx, y+83, vc, alignCenter, chalkGrainStrength*0.55, seed+uint64(10+j))
		drawChalkText(dst, fs.Body(13), 13, b.label, cx, y+98, chalkMuted, alignCenter, 0, seed+uint64(20+j))
	}
}

func drawOverviewSection(dst *image.NRGBA, fs *fontSet, title string, titleCol color.NRGBA, cols []overviewCol, x0, x1, y0, y1 float64, seed uint64) {
	if len(cols) == 0 {
		return
	}
	drawChalkText(dst, fs.Body(21), 21, title, x0+2, y0+21, titleCol, alignLeft, 0, seed)
	bTop := y0 + 28
	bH := y1 - bTop
	layoutH := math.Min(bH, 230.0)
	bandTop := bTop + (bH-layoutH)*0.42
	colW := (x1 - x0) / float64(len(cols))

	for i, col := range cols {
		cx := x0 + colW*(float64(i)+0.5)
		if col.isHero && len(col.blocks) > 0 {
			b := col.blocks[0]
			var iconImg *image.NRGBA
			var tierName string
			var tierCol color.NRGBA
			if b.isWN8 {
				iconImg = chalkWN8Icon(b.floatVal, 62, false, seed+uint64(i*10))
				tierName = common.GetWN8TierName(b.floatVal)
				tierCol = pastelChalkTint(common.GetWN8Colors(b.floatVal).Background)
			} else if b.isRating {
				iconImg = chalkRatingIcon(b.floatVal, 58, seed+uint64(i*10))
				tierName = common.GetRatingTierName(b.floatVal)
				tierCol = color.NRGBA{224, 180, 246, 255}
			}
			iconY := bandTop + layoutH*0.24
			if iconImg != nil {
				drawCenteredImg(dst, iconImg, cx, iconY)
			}
			valY := iconY + math.Min(layoutH*0.44, 78.0)
			drawChalkText(dst, fs.Display(42), 42, b.val, cx, valY, chalkWhite, alignCenter, chalkGrainStrength, seed+uint64(i*10+1))
			if tierName != "" {
				lblY := valY + 23
				drawChalkText(dst, fs.Body(18), 18, tierName, cx, lblY, tierCol, alignCenter, 0, seed+uint64(i*10+2))
				drawChalkLine(dst, cx-40, lblY+5, cx+40, lblY+5, color.NRGBA{tierCol.R, tierCol.G, tierCol.B, 155}, 1.5, seed+99)
			}
		} else {
			n := len(col.blocks)
			for j, b := range col.blocks {
				frac := (float64(j) + 0.5) / float64(n)
				cy := bandTop + layoutH*frac
				vb := drawChalkText(dst, fs.Display(30), 30, b.val, cx, cy-2, chalkWhite, alignCenter, chalkGrainStrength*0.65, seed+uint64(i*10+j))
				if !b.isBattles && b.delta != 0 {
					drawChalkChevron(dst, float64(vb.X+vb.W)+11, cy-11, b.delta)
				}
				drawChalkText(dst, fs.Body(16), 16, b.label, cx, cy+20, chalkMuted, alignCenter, 0, seed+uint64(i*10+j+50))
			}
		}
	}
}

func renderChalkOverlay(in boardInput) *image.NRGBA {
	fs := newFontSet()
	dst := image.NewNRGBA(image.Rect(0, 0, slateWidth, slateHeight))
	padX, padY := 24.0, 14.0
	stripW := 52.0
	workRight := float64(slateWidth) - stripW - 14.0
	leftEnd := padX + 558.0

	headerRight := workRight
	if in.cropped {
		headerRight = leftEnd - 4
	}

	// 1. Header: optional Clan Tag + Player Name + Subtitle + double chalk underline
	hdrBaseY := padY + 38.0
	nameX := padX + 2
	if in.clanTag != "" {
		tagW, _, _ := measureText(fs.Body(22), in.clanTag)
		boxW := math.Max(54.0, tagW+18.0)
		drawChalkRect(dst, padX+2, padY+10, boxW, 34, chalkYellow, 2.0, 11)
		drawChalkText(dst, fs.Body(22), 22, in.clanTag, padX+2+boxW/2, hdrBaseY-3, chalkYellow, alignCenter, 0, 12)
		for dy := -5; dy <= 5; dy++ {
			for dx := -5; dx <= 5; dx++ {
				if dx*dx+dy*dy <= 22 {
					blendPixelOver(dst, int(padX+4)+dx, int(padY+10)+dy, color.NRGBA{235, 92, 82, 235}, 0.92)
				}
			}
		}
		nameX = padX + 2 + boxW + 14
	}

	subW, _, _ := measureText(fs.Body(21), in.headerRight)
	maxNameW := (headerRight - subW - 16) - nameX
	nameSz := 40.0
	for _, sz := range []float64{40.0, 36.0, 32.0, 28.0, 24.0} {
		tw, _, _ := measureText(fs.Display(sz), in.nickname)
		nameSz = sz
		if tw <= maxNameW {
			break
		}
	}
	nick := in.nickname
	nf := fs.Display(nameSz)
	for len(nick) > 6 {
		tw, _, _ := measureText(nf, nick)
		if tw <= maxNameW {
			break
		}
		nick = nick[:len(nick)-2] + "…"
	}
	drawChalkText(dst, nf, nameSz, nick, nameX, hdrBaseY, chalkWhite, alignLeft, chalkGrainStrength, 13)
	drawChalkText(dst, fs.Body(21), 21, in.headerRight, headerRight-2, hdrBaseY-2, chalkSoft, alignRight, 0, 14)
	drawChalkDoubleLine(dst, padX, padY+52, headerRight, chalkRule, 15)

	// 2. Right Japanese Date / 日直 Strip (full board only)
	if !in.cropped {
		stripX := float64(slateWidth) - stripW - 6
		cx := stripX + stripW/2.0
		drawChalkLine(dst, stripX, padY+6, stripX, float64(slateHeight)-padY-6, chalkRule, 1.8, 701)
		topY := padY + 34
		drawChalkText(dst, fs.Body(18), 18, fmt.Sprintf("%02d", int(in.localTime.Month())), cx, topY, chalkSoft, alignCenter, 0, 710)
		drawChalkLine(dst, cx-12, topY+8, cx+12, topY+8, chalkRuleSoft, 1.2, 711)
		drawChalkText(dst, fs.Body(18), 18, fmt.Sprintf("%02d", in.localTime.Day()), cx, topY+30, chalkSoft, alignCenter, 0, 712)
		midY := topY + 46
		drawChalkLine(dst, stripX+8, midY, float64(slateWidth)-10, midY, chalkRuleSoft, 1.2, 713)
		drawTintedChalkMask(dst, nichokuImg, cx, midY+38, chalkYellow, 58, 714)
		if in.realmCode != "" {
			ry := midY + 94
			drawChalkOval(dst, cx, ry-6, 17, 15, chalkRuleSoft, 1.3, 716)
			drawChalkText(dst, fs.Body(15), 15, in.realmCode, cx, ry, chalkSoft, alignCenter, 0, 717)
		}
		drawChalkText(dst, fs.Body(12), 12, "AMTH", cx, float64(slateHeight)-padY-6, chalkMuted, alignCenter, 0, 718)
	}

	// 3. Left Half: Unified Overview + H2 Chalk Trophy Boxes (identical between Session & Career!)
	contentTop := padY + 62.0
	contentBot := float64(slateHeight) - padY - 4.0
	leftX0, leftX1 := padX+2, leftEnd-8

	hasReg := len(in.regular) > 0
	hasRat := len(in.rating) > 0
	hasHL := len(in.highlights) > 0

	hlH := 0.0
	if hasHL {
		hlH = 110.0
	}
	ovBot := contentBot
	if hasHL {
		ovBot = contentBot - hlH - 12.0
	}
	ovH := ovBot - contentTop

	switch {
	case hasReg && hasRat:
		splitY := contentTop + ovH*0.515
		drawOverviewSection(dst, fs, in.regularTitle, chalkYellow, in.regular, leftX0, leftX1, contentTop, splitY-6, 100)
		drawChalkDashedLine(dst, leftX0+4, splitY, leftX1-4, chalkRuleSoft, 8, 6, 1.4, 150)
		drawOverviewSection(dst, fs, in.ratingTitle, chalkBlue, in.rating, leftX0, leftX1, splitY+6, ovBot, 200)
	case hasReg:
		drawOverviewSection(dst, fs, in.regularTitle, chalkYellow, in.regular, leftX0, leftX1, contentTop+10, ovBot-10, 100)
	case hasRat:
		drawOverviewSection(dst, fs, in.ratingTitle, chalkBlue, in.rating, leftX0, leftX1, contentTop+10, ovBot-10, 200)
	}

	if hasHL {
		hlTop := ovBot + 10.0
		drawChalkDashedLine(dst, leftX0+4, hlTop-6, leftX1-4, chalkRuleSoft, 6, 5, 1.2, 260)
		boxCount := len(in.highlights)
		if boxCount > 2 {
			boxCount = 2
		}
		gap := 14.0
		boxW := (leftX1 - leftX0 - gap*float64(boxCount-1)) / float64(boxCount)
		accents := []color.NRGBA{chalkYellow, chalkBlue}
		for i := 0; i < boxCount; i++ {
			bx := leftX0 + float64(i)*(boxW+gap)
			drawChalkHighlightBox(dst, fs, bx, hlTop, boxW, hlH, in.highlights[i], accents[i%2], 270+uint64(i*20))
		}
	}

	// 4. Right Half: Session Vehicles Table (full board only)
	if !in.cropped && len(in.vehicles) > 0 {
		divX := leftEnd + 8
		drawChalkLine(dst, divX, contentTop+2, divX, contentBot-4, chalkRule, 1.9, 300)

		rightX0 := divX + 18
		rightX1 := workRight - 2
		drawChalkText(dst, fs.Body(21), 21, in.vehiclesTitle, rightX0+2, contentTop+21, chalkYellow, alignLeft, 0, 340)
		vehs := in.vehicles
		if len(vehs) > 8 {
			vehs = vehs[:8]
		}
		drawChalkText(dst, fs.Body(18), 18, fmt.Sprintf("%d tanks", len(vehs)), rightX1-4, contentTop+21, chalkMuted, alignRight, 0, 341)

		colWN8X := rightX1 - 18
		colDmgX := colWN8X - 100
		colWRX := colDmgX - 102
		colBtlX := colWRX - 88
		colNameX := rightX0 + 30
		maxVehNameW := (colBtlX - 46) - colNameX

		thY := contentTop + 50
		for k, hc := range []struct {
			t string
			x float64
			a textAlign
		}{
			{"Vehicle", colNameX, alignLeft},
			{in.colHeaders[0], colBtlX, alignRight},
			{in.colHeaders[1], colWRX, alignRight},
			{in.colHeaders[2], colDmgX, alignRight},
			{in.colHeaders[3], colWN8X, alignRight},
		} {
			drawChalkText(dst, fs.Body(17), 17, hc.t, hc.x, thY, chalkMuted, hc.a, 0, 350+uint64(k))
		}
		drawChalkLine(dst, rightX0, thY+10, rightX1, thY+10, chalkRule, 1.8, 359)

		availH := contentBot - (thY + 14)
		rowH := math.Min(56.0, (availH-8)/float64(len(vehs)))
		ry := thY + 14
		for i, v := range vehs {
			by := ry + rowH*0.68
			drawCenteredImg(dst, chalkWN8Icon(v.wn8Val, 22, true, uint64(400+i)), rightX0+13, by-8)

			nameSz := 25.0
			for _, sz := range []float64{25.0, 23.0, 21.5, 20.0, 18.5} {
				tw, _, _ := measureText(fs.Body(sz), v.name)
				nameSz = sz
				if tw <= maxVehNameW {
					break
				}
			}
			vName := v.name
			nf := fs.Body(nameSz)
			for len(vName) > 8 {
				tw, _, _ := measureText(nf, vName)
				if tw <= maxVehNameW {
					break
				}
				vName = vName[:len(vName)-2] + "…"
			}
			drawChalkText(dst, nf, nameSz, vName, colNameX, by, chalkWhite, alignLeft, 0, 400+uint64(i*10))

			vf := fs.Body(25)
			drawChalkText(dst, vf, 25, v.btl, colBtlX, by, chalkSoft, alignRight, 0, 401+uint64(i*10))
			drawChalkText(dst, vf, 25, v.wr, colWRX, by, chalkWhite, alignRight, 0, 402+uint64(i*10))
			drawChalkText(dst, vf, 25, v.dmg, colDmgX, by, chalkWhite, alignRight, 0, 403+uint64(i*10))
			drawChalkText(dst, fs.Body(26), 26, v.wn8, colWN8X, by, pastelChalkTint(common.GetWN8Colors(v.wn8Val).Background), alignRight, 0, 404+uint64(i*10))

			if v.wrDir != 0 {
				drawChalkChevron(dst, colWRX+11, by-8, v.wrDir)
			}
			if v.dmgDir != 0 {
				drawChalkChevron(dst, colDmgX+11, by-8, v.dmgDir)
			}
			if v.wn8Dir != 0 {
				drawChalkChevron(dst, colWN8X+11, by-8, v.wn8Dir)
			}

			ry += rowH
			if i < len(vehs)-1 {
				drawChalkLine(dst, rightX0+4, ry, rightX1-4, ry, color.NRGBA{205, 220, 212, 54}, 1.0, 450+uint64(i))
			}
		}
	}

	return dst
}

// composeBlackboard blends the 1320x616 chalk layer pixel-accurately onto the straight-on backer,
// overlays the live server-synced Seiko wall clock at its fixed X coordinate, and right-crops when needed.
func composeBlackboard(spec presetSpec, in boardInput) *image.NRGBA {
	bg := backerImages[spec.key]
	clk := clockImages[spec.key]
	overlay := renderChalkOverlay(in)

	outW := backerWidth
	if in.cropped {
		outW = careerCropX
	}
	out := image.NewNRGBA(image.Rect(0, 0, outW, backerHeight))
	draw.Draw(out, out.Bounds(), bg, bg.Bounds().Min, draw.Src)

	// Blend chalk layer 1:1 pixel-for-pixel onto the straight-on slate (zero resampling blur!)
	for y := 0; y < slateHeight; y++ {
		ty := slateTop + y
		if ty < 0 || ty >= backerHeight {
			continue
		}
		for x := 0; x < slateWidth; x++ {
			tx := slateLeft + x
			if tx < 0 || tx >= outW {
				continue
			}
			sc := overlay.NRGBAAt(x, y)
			if sc.A == 0 {
				continue
			}
			bgc := out.NRGBAAt(tx, ty)
			lum := (float64(bgc.R)*0.299 + float64(bgc.G)*0.587 + float64(bgc.B)*0.114) / 255.0
			a := (float64(sc.A) / 255.0) * 0.94
			r := float64(sc.R)
			g := float64(sc.G)
			b := float64(sc.B)
			if lum > 0.17 {
				sunT := clamp01((lum - 0.17) / 0.25)
				r = math.Min(255, r+10*sunT)
				g = math.Min(255, g+6*sunT)
				b = math.Max(0, b-4*sunT)
			}
			out.SetNRGBA(tx, ty, color.NRGBA{
				clampU8(float64(bgc.R)*(1-a) + r*a),
				clampU8(float64(bgc.G)*(1-a) + g*a),
				clampU8(float64(bgc.B)*(1-a) + b*a),
				255,
			})
		}
	}

	// Fixed-position live Seiko wall clock (exact same X on both Full Session & Right-Cropped Career!)
	clkX := clockCenterX - clk.Bounds().Dx()/2
	placeLiveClock(out, clk, clkX, clockTopY, in.localTime.Hour(), in.localTime.Minute(), spec.handCol)

	// Subtle soft right-edge vignette on right-cropped Career cards
	if in.cropped {
		for x := outW - 20; x < outW; x++ {
			if x < 0 {
				continue
			}
			t := float64(x-(outW-20)) / 20.0
			fade := 1.0 - 0.22*t*t
			for y := 0; y < backerHeight; y++ {
				c := out.NRGBAAt(x, y)
				out.SetNRGBA(x, y, color.NRGBA{
					clampU8(float64(c.R) * fade),
					clampU8(float64(c.G) * fade),
					clampU8(float64(c.B) * fade),
					255,
				})
			}
		}
	}

	return out
}
