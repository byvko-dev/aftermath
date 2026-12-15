package main

import (
	"fmt"
	"github.com/cufee/aftermath/internal/localization"
	"golang.org/x/image/draw"
	"image"
	"image/jpeg"
	"image/png"
	"os"
)

func main() {
	check(localization.LoadAssets(os.DirFS("."), "static/localization"))
	for _, test := range []struct {
		n       int
		variant string
	}{{1, "both"}, {5, "both"}, {10, "both"}, {12, "regular"}, {0, "rating"}, {0, "empty"}, {1, "selected"}} {
		a, b := examples(test.n, test.variant)
		for _, style := range []string{"Cards", "Ridge", "Light"} {
			key := fmt.Sprintf("%s%d%s", style, test.n, test.variant)
			for i, r := range []report{a, b} {
				var src image.Image
				if style == "Cards" {
					src = cards(r)
				} else {
					src = drawReport(r, style)
				}
				f, err := os.Create(fmt.Sprintf(".amp/in/%s-%d.png", key, i))
				check(err)
				check(png.Encode(f, src))
				check(f.Close())
				for _, device := range []struct {
					name string
					w, h int
				}{{"phone", 320, 350}, {"desktop", 600, 350}, {"tablet", 480, 350}} {
					w, h := device.w, device.h
					if w*src.Bounds().Dy() > h*src.Bounds().Dx() {
						w = h * src.Bounds().Dx() / src.Bounds().Dy()
					} else {
						h = w * src.Bounds().Dy() / src.Bounds().Dx()
					}
					preview := image.NewRGBA(image.Rect(0, 0, w*2, h*2))
					draw.CatmullRom.Scale(preview, preview.Bounds(), src, src.Bounds(), draw.Src, nil)
					path := fmt.Sprintf(".amp/in/artifacts/%s-%d-%s.jpg", key, i, device.name)
					f, err := os.Create(path)
					check(err)
					check(jpeg.Encode(f, preview, &jpeg.Options{Quality: 94}))
					check(f.Close())
					fmt.Println(path, w, h)
				}
			}
		}
	}
}
