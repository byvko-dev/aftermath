package main

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"

	"github.com/cufee/aftermath/internal/localization"
	"github.com/cufee/aftermath/tests"
	"golang.org/x/image/draw"
)

func main() {
	check(localization.LoadAssets(os.DirFS("."), "static/localization"))
	check(os.MkdirAll(".amp/in/artifacts", 0755))
	if len(os.Args) > 1 && os.Args[1] == "atlas" {
		atlas(os.Args[2:])
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "services" {
		for _, id := range []string{tests.DefaultAccountNA, tests.DefaultAccountEU, tests.DefaultAccountAS} {
			s, c := accountExamples(id, 5, "fleet")
			p := palettes["junction"]
			lines, _ := p.services(s.accountID)
			fmt.Println(id, "red", lines[p.red], "green", lines[p.green], "overview", lines[p.overview])
			save(id+"-session", transit(s, "junction"))
			save(id+"-numbers", transit(s, "numbers"))
			c.awards = nil
			save(id+"-career", transit(c, "junction"))
			if id == tests.DefaultAccountNA {
				for _, design := range []string{"plum", "island", "plain", "signs", "original", "london", "new-york", "hong-kong"} {
					save(design, transit(s, design))
				}
				// Isolate the seed change by holding the printed values fixed.
				s.accountBattles++
				save("next-ticket", transit(s, "junction"))
			}
		}
		save("station-colors", paletteKey())
		return
	}
	type scenario struct {
		n    int
		mode string
	}
	tests := []scenario{{12, "regular"}, {1, "selected"}, {0, "rating"}, {0, "empty"}}
	maps := len(os.Args) > 1 && os.Args[1] == "metro"
	if maps {
		tests = append(tests, scenario{5, "reordered"})
	}
	for n := 1; n <= 10; n++ {
		tests = append(tests, scenario{n, "both"})
	}
	for _, test := range tests {
		if maps && test.mode == "both" {
			session, career := examples(test.n, "fleet")
			for _, mode := range []string{"both", "regular"} {
				if mode == "regular" {
					session.modes = session.modes[:1]
					career.modes = career.modes[:1]
				}
				suffix := fmt.Sprintf("-%d%s", test.n, mode)
				mapsFor("session"+suffix, session)
				fleet, compact := career, career
				fleet.awards, compact.rows = nil, nil
				if len(compact.modes) > 1 && len(compact.awards) > 1 {
					compact.awards = compact.awards[:1]
				}
				mapsFor("career"+suffix, fleet)
				mapsFor("compact"+suffix, compact)
			}
			continue
		}
		session, career := examples(test.n, test.mode)
		for i, r := range []report{session, career} {
			name := fmt.Sprintf("%s-%d%s", []string{"session", "career"}[i], test.n, test.mode)
			if maps {
				mapsFor(name, r)
				continue
			}
			save("apex-"+name, apex(r))
			save("eclipse-"+name, eclipse(r))
		}
	}
}

func mapsFor(name string, r report) {
	save("junction-"+name, transit(r, "junction"))
	if r.view == "Session" && len(r.rows) >= 4 && len(r.awards) == 0 {
		save("crossrail-"+name, transit(r, "crossrail"))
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
		draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
		f, err := os.Create(".amp/in/artifacts/" + name + "-" + d.name + ".jpg")
		check(err)
		check(jpeg.Encode(f, dst, &jpeg.Options{Quality: 94}))
		check(f.Close())
		fmt.Printf(" %dx%d", x, y)
	}
	fmt.Println()
}
