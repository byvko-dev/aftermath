package main

import (
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/cufee/aftermath/internal/localization"
	"github.com/cufee/aftermath/internal/render/assets"
	"github.com/cufee/aftermath/internal/render/common"
	fetch "github.com/cufee/aftermath/internal/stats/fetch/v1"
	prepare "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	p "github.com/cufee/aftermath/internal/stats/prepare/period/v1"
	s "github.com/cufee/aftermath/internal/stats/prepare/session/v1"
	period "github.com/cufee/aftermath/internal/stats/render/period/v2"
	session "github.com/cufee/aftermath/internal/stats/render/session/v2"
	"github.com/cufee/aftermath/tests"
	"golang.org/x/image/draw"
	"golang.org/x/text/language"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	fs := os.DirFS(".")
	check(assets.LoadAssets(fs, "static"))
	if _, ok := assets.GetLoadedImage("rating-diamond"); !ok {
		panic("generate rating icons with go generate ./internal/assets first")
	}
	check(common.InitLoadedAssets())
	check(localization.LoadAssets(fs, "static/localization"))
	check(os.MkdirAll(".amp/in/artifacts", 0755))
	for _, n := range []int{5, 10, 1, 8, 0} {
		example(n)
	}
}

// The fixture subtracts a snapshot once per vehicle but only once overall.
// Sum just the played vehicles so the sample counts agree across both columns.
func total(r *fetch.StatsWithVehicles) {
	r.StatsFrame = fetch.VehiclesToFrame(r.Vehicles)
	var weighted, count int
	for _, v := range r.Vehicles {
		if score := v.WN8().Float(); score > 0 {
			weighted += int(score) * int(v.Battles)
			count += int(v.Battles)
		}
	}
	if count > 0 {
		r.SetWN8(weighted / count)
	}
}

func example(n int) {
	ctx := context.Background()
	end := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	a, b, err := tests.StaticTestingFetch().SessionStats(ctx, tests.DefaultAccountNA, end.AddDate(0, 0, -2))
	check(err)
	a.PeriodEnd = end
	b.PeriodStart = end.AddDate(-4, 0, 0)
	b.PeriodEnd = end
	runs := make(nameRuns)
	switch n {
	case 1:
		b.Account.Nickname = runs.add("Игрок_战车_戦車_한글")
	case 8:
		b.Account.ClanTag = "__C__"
		b.Account.Nickname = strings.Repeat("W", 24)
	case 10:
		b.Account.Nickname = runs.add("Севе́р_戰車_لاعب42")
	}
	a.Account = b.Account
	vehicles := []struct {
		name string
		tier int
	}{
		{"Progetto CC55 mod. 54", 8}, {"Lorraine Бесстрашный", 8},
		{"FV4201 Chieftain Proto", 9}, {"B-C 25 t", 10}, {"ИС-7", 10},
		{"E 100", 10}, {"Rhm.-B. WT", 8}, {"Leopard 1", 10},
		{"T-62A", 10}, {"巴顿 M48", 10},
	}
	var ids []string
	for i := range vehicles {
		id := strconv.Itoa(i)
		for _, r := range []*fetch.StatsWithVehicles{&a.RegularBattles, &b.RegularBattles} {
			if i >= n {
				delete(r.Vehicles, id)
				continue
			}
			v := r.Vehicles[id]
			v.LastBattleTime = end.Add(time.Duration(i-n) * time.Minute)
			r.Vehicles[id] = v
		}
		if i < n {
			ids = append(ids, id)
		}
	}
	total(&a.RegularBattles)
	total(&b.RegularBattles)
	glossary, err := tests.StaticTestingDatabase().GetVehicles(ctx, ids)
	check(err)
	for i, id := range ids {
		v := glossary[id]
		name := vehicles[i].name
		if strings.IndexFunc(name, func(r rune) bool { return r >= 0x4e00 }) >= 0 {
			name = runs.add(name)
		}
		v.LocalizedNames[language.English] = name
		v.Tier = vehicles[i].tier
		glossary[id] = v
	}
	printer, err := localization.NewPrinterWithFallback("stats", language.English, language.English)
	check(err)
	opts := prepare.WithPrinter(printer, language.English)
	sc, err := s.NewCards(a, b, glossary, opts)
	check(err)
	pc, err := p.NewCards(b, glossary, opts)
	check(err)
	if len(sc.Unrated.Vehicles) != n {
		panic("unexpected prepared count")
	}
	for _, view := range []string{"session", "career"} {
		var original image.Rectangle
		for _, name := range []string{"original", "dusk"} {
			theme := common.DefaultTheme()
			if name == "dusk" {
				theme = dusk(view == "session" && n > 0 && n <= 5)
			}
			if len(runs) > 0 {
				runs.apply(&theme)
			}
			renderOpts := []common.Option{common.WithPrinter(printer), common.WithBackgroundURL("static://bg-default", false), common.WithTheme(theme)}
			var img image.Image
			if view == "session" {
				if name == "dusk" && n > 8 {
					renderOpts = append(renderOpts, common.WithFooterText(fmt.Sprintf("8 of %d", n)))
				}
				img, err = session.CardsToImage(a, b, sc, nil, renderOpts...)
			} else {
				img, err = period.CardsToImage(b, pc, nil, renderOpts...)
			}
			check(err)
			if name == "original" {
				original = img.Bounds()
			} else if original != img.Bounds() {
				panic("theme changed dimensions")
			}
			save(fmt.Sprintf("%s-%s-%d", name, view, n), img)
		}
	}
}

func save(name string, src image.Image) {
	f, err := os.Create(".amp/in/" + name + ".png")
	check(err)
	check(png.Encode(f, src))
	check(f.Close())
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	fmt.Printf("%s %dx%d", name, w, h)
	for _, d := range []struct {
		name  string
		limit int
	}{{"phone", 320}, {"tablet", 480}, {"desktop", 600}} {
		ratio := min(float64(d.limit)/float64(w), 350./float64(h))
		x, y := int(float64(w)*ratio+.5), int(float64(h)*ratio+.5)
		dst := image.NewRGBA(image.Rect(0, 0, x*2, y*2))
		draw.Draw(dst, dst.Bounds(), image.NewUniform(common.DiscordBackgroundColor), image.Point{}, draw.Src)
		draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
		f, err := os.Create(".amp/in/artifacts/" + name + "-" + d.name + ".jpg")
		check(err)
		check(jpeg.Encode(f, dst, &jpeg.Options{Quality: 94}))
		check(f.Close())
		fmt.Printf(" %dx%d", x, y)
	}
	fmt.Println()
}
