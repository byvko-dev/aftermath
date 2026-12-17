package metro

import (
	"bytes"
	"compress/gzip"
	"embed"
	"image"
	"image/draw"
	"io"
	"math"
	"strings"
	"sync"
	"unicode"

	"github.com/go-text/typesetting/di"
	"github.com/go-text/typesetting/font"
	ot "github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

//go:embed fonts/*.ttf fonts/*.gz fonts/*.txt
var fonts embed.FS

// Only immutable parsed fonts are shared. Load the large fallback fonts only
// when a name needs them. Faces, shaping buffers and outlines are per render.
func loadFont(name string) func() *font.Font {
	return sync.OnceValue(func() *font.Font {
		data, err := fonts.ReadFile("fonts/" + name)
		if err != nil {
			panic(err)
		}
		if strings.HasSuffix(name, ".gz") {
			r, err := gzip.NewReader(bytes.NewReader(data))
			if err != nil {
				panic(err)
			}
			defer r.Close()
			data, err = io.ReadAll(r)
			if err != nil {
				panic(err)
			}
		}
		face, err := font.ParseTTF(bytes.NewReader(data))
		if err != nil {
			panic(err)
		}
		return face.Font
	})
}

var (
	roboto = [...]func() *font.Font{caption: loadFont("caption.ttf"), bold: loadFont("bold.ttf"), heavy: loadFont("heavy.ttf")}
	han    = loadFont("sc-static.ttf.gz")
	hangul = loadFont("kr-static.ttf.gz")
	arabic = loadFont("arabic-static.ttf.gz")
)

type style int

const (
	caption style = iota
	bold
	heavy
	left   = 0.
	middle = .5
	right  = 1.
)

type typecase struct {
	faces                     [3]*font.Face
	primary, cjk, korean, rtl *font.Face
	segmenter                 shaping.Segmenter
	shaper                    shaping.HarfbuzzShaper
	raster                    vector.Rasterizer
}

func (t *typecase) ResolveFace(r rune) *font.Face {
	if _, ok := t.primary.NominalGlyph(r); ok {
		return t.primary
	}
	switch {
	case unicode.Is(unicode.Arabic, r):
		if t.rtl == nil {
			t.rtl = font.NewFace(arabic())
		}
		return t.rtl
	case unicode.Is(unicode.Hangul, r):
		if t.korean == nil {
			t.korean = font.NewFace(hangul())
		}
		return t.korean
	// Kana includes shared marks such as the long vowel sign (U+30FC),
	// which Unicode classifies as Common rather than Katakana.
	case unicode.Is(unicode.Han, r) || r >= 0x3000 && r <= 0x30ff || r >= 0xff01 && r <= 0xffef:
		if t.cjk == nil {
			t.cjk = font.NewFace(han())
		}
		return t.cjk
	}
	return t.primary
}

type lettering struct {
	runs   []shaping.Output
	bounds fixed.Rectangle26_6
}

func (t *typecase) shape(s style, size int, text string) lettering {
	if text == "" {
		return lettering{}
	}
	if t.faces[s] == nil {
		t.faces[s] = font.NewFace(roboto[s]())
	}
	t.primary = t.faces[s]
	// Bound work even for malformed upstream names. Normal names are fitted
	// from the shaped ink bounds, never from their byte or character count.
	var runes []rune
	for _, r := range text {
		if len(runes) == 80 {
			runes[79] = '…'
			break
		}
		runes = append(runes, r)
	}
	in := shaping.Input{Text: runes, RunEnd: len(runes), Direction: di.DirectionLTR, Size: fixed.I(size)}
	var l lettering
	var pen fixed.Int26_6
	for _, segment := range t.segmenter.Split(in, t) {
		run := t.shaper.Shape(segment)
		if s == heavy {
			run.AddLetterSpacing(in.Size/30, true, true)
		}
		l.runs = append(l.runs, run)
		for _, g := range run.Glyphs {
			x, y := pen+g.XOffset+g.XBearing, -g.YOffset-g.YBearing
			l.bounds = l.bounds.Union(fixed.Rectangle26_6{Min: fixed.Point26_6{X: x, Y: y}, Max: fixed.Point26_6{X: x + g.Width, Y: y - g.Height}})
			pen += g.Advance
		}
	}
	return l
}

func (l lettering) width() float64 { return float64(l.bounds.Max.X-l.bounds.Min.X) / 64 }

// Rasterize once at the final size. The same outline drives fitting and
// painting, including accents, joined Arabic glyphs and the tier alignment.
func (m *network) text(s style, size int, ink uint32, x, y, anchor, width float64, text string) {
	if text == "" {
		return
	}
	l := m.shape(s, size, text)
	if l.bounds.Empty() {
		return
	}
	fit := min(1, width/l.width(), float64(size*64)/float64(l.bounds.Max.Y-l.bounds.Min.Y))
	w, h := int(math.Ceil(l.width()*fit)), int(math.Ceil(float64(l.bounds.Max.Y-l.bounds.Min.Y)*fit/64))
	r := &m.raster
	r.Reset(w, h)
	pen := -l.bounds.Min.X
	for _, run := range l.runs {
		unit := float32(fit) * float32(run.Size) / (64 * float32(run.Face.Upem()))
		for _, g := range run.Glyphs {
			ox, oy := float32(pen+g.XOffset)*float32(fit)/64, float32(-l.bounds.Min.Y-g.YOffset)*float32(fit)/64
			outline, _ := run.Face.GlyphDataOutline(g.GlyphID)
			for _, seg := range outline.Segments {
				a, b, c := seg.Args[0], seg.Args[1], seg.Args[2]
				switch seg.Op {
				case ot.SegmentOpMoveTo:
					r.MoveTo(ox+a.X*unit, oy-a.Y*unit)
				case ot.SegmentOpLineTo:
					r.LineTo(ox+a.X*unit, oy-a.Y*unit)
				case ot.SegmentOpQuadTo:
					r.QuadTo(ox+a.X*unit, oy-a.Y*unit, ox+b.X*unit, oy-b.Y*unit)
				case ot.SegmentOpCubeTo:
					r.CubeTo(ox+a.X*unit, oy-a.Y*unit, ox+b.X*unit, oy-b.Y*unit, ox+c.X*unit, oy-c.Y*unit)
				}
			}
			pen += g.Advance
		}
	}
	at := image.Pt(int(math.Round(x-anchor*float64(w))), int(math.Round(y-float64(h)/2)))
	r.DrawOp = draw.Over
	r.Draw(m.dst, image.Rect(0, 0, w, h).Add(at), image.NewUniform(rgb(ink)), image.Point{})
}
