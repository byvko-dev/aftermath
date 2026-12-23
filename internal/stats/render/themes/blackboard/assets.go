package blackboard

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

//go:embed assets/backer_morning.jpg assets/backer_golden_hour.jpg assets/backer_night.jpg
//go:embed assets/clock_morning.png assets/clock_golden_hour.png assets/clock_night.png
//go:embed assets/nichoku.png
//go:embed assets/fonts/CaveatBrush-Regular.ttf assets/fonts/PatrickHand-Regular.ttf
var assetsFS embed.FS

var (
	backerImages = map[timePreset]image.Image{}
	clockImages  = map[timePreset]image.Image{}
	nichokuImg   image.Image

	displayFont *opentype.Font
	bodyFont    *opentype.Font
)

func init() {
	for _, p := range []timePreset{presetMorning, presetGoldenHour, presetNight} {
		backerImages[p] = mustDecodeImage(fmt.Sprintf("assets/backer_%s.jpg", p))
		clockImages[p] = mustDecodeImage(fmt.Sprintf("assets/clock_%s.png", p))
	}
	nichokuImg = mustDecodeImage("assets/nichoku.png")
	displayFont = mustParseFont("assets/fonts/CaveatBrush-Regular.ttf")
	bodyFont = mustParseFont("assets/fonts/PatrickHand-Regular.ttf")
}

func mustDecodeImage(path string) image.Image {
	raw, err := assetsFS.ReadFile(path)
	if err != nil {
		panic("blackboard: failed to read " + path + ": " + err.Error())
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		panic("blackboard: failed to decode " + path + ": " + err.Error())
	}
	return img
}

func mustParseFont(path string) *opentype.Font {
	raw, err := assetsFS.ReadFile(path)
	if err != nil {
		panic("blackboard: failed to read font " + path + ": " + err.Error())
	}
	f, err := opentype.Parse(raw)
	if err != nil {
		panic("blackboard: failed to parse font " + path + ": " + err.Error())
	}
	return f
}

// fontSet caches opentype.Face instances for a single render call.
// opentype.Face is not safe for concurrent use across goroutines, so each render creates its own fontSet.
type fontSet struct {
	faces map[string]font.Face
}

func newFontSet() *fontSet {
	return &fontSet{faces: make(map[string]font.Face, 16)}
}

func (fs *fontSet) face(kind string, size float64) font.Face {
	key := fmt.Sprintf("%s:%.1f", kind, size)
	if f, ok := fs.faces[key]; ok {
		return f
	}
	src := bodyFont
	if kind == "display" {
		src = displayFont
	}
	f, err := opentype.NewFace(src, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		panic("blackboard: failed to create font face: " + err.Error())
	}
	fs.faces[key] = f
	return f
}

func (fs *fontSet) Display(size float64) font.Face { return fs.face("display", size) }
func (fs *fontSet) Body(size float64) font.Face    { return fs.face("body", size) }
