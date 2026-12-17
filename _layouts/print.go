package main

/*
#cgo pkg-config: pangocairo
#include <pango/pangocairo.h>
#include <stdlib.h>

static cairo_surface_t *letters(char *face, double size, double slant, char *text) {
 PangoContext *context = pango_font_map_create_context(pango_cairo_font_map_get_default());
 PangoLayout *layout = pango_layout_new(context);
 PangoFontDescription *font = pango_font_description_from_string(face);
 pango_font_description_set_absolute_size(font,size*PANGO_SCALE);
 pango_layout_set_font_description(layout,font);
 pango_layout_set_text(layout,text,-1);
 PangoRectangle ink;
 pango_layout_get_pixel_extents(layout,&ink,NULL);
 cairo_surface_t *surface = NULL;
 if (!pango_layout_get_unknown_glyphs_count(layout)) {
  surface = cairo_image_surface_create(CAIRO_FORMAT_A8,ink.width+ink.height*slant+4,ink.height+4);
  cairo_t *cr = cairo_create(surface);
  cairo_matrix_t matrix = {1,0,-slant,1,2-ink.x+slant*(ink.height+ink.y),2-ink.y};
  cairo_set_matrix(cr,&matrix);
  pango_cairo_show_layout(cr,layout);
  cairo_destroy(cr);
  cairo_surface_flush(surface);
 }
 pango_font_description_free(font);
 g_object_unref(layout);
 g_object_unref(context);
 return surface;
}
*/
import "C"
import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
	"unsafe"

	c "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	"github.com/fogleman/gg"
)

const scale = 3

type font struct {
	face        string
	size, slant float64
}
type run struct {
	font
	text string
}

var masks = map[run]*image.Alpha{}

func (f font) mask(text string) *image.Alpha {
	key := run{f, text}
	if m := masks[key]; m != nil {
		return m
	}
	// Quote the full family: Condensed is also a Pango stretch keyword.
	s, face := C.CString(text), C.CString(strings.Replace(f.face, "Condensed ", "Condensed, ", 1))
	defer C.free(unsafe.Pointer(s))
	defer C.free(unsafe.Pointer(face))
	surface := C.letters(face, C.double(f.size*scale), C.double(f.slant), s)
	if surface == nil {
		panic("missing glyph: " + text)
	}
	defer C.cairo_surface_destroy(surface)
	w, h, stride := C.cairo_image_surface_get_width(surface), C.cairo_image_surface_get_height(surface), C.cairo_image_surface_get_stride(surface)
	m := &image.Alpha{Pix: C.GoBytes(unsafe.Pointer(C.cairo_image_surface_get_data(surface)), stride*h), Stride: int(stride), Rect: image.Rect(0, 0, int(w), int(h))}
	masks[key] = m
	return m
}
func (f font) width(s string) float64 { return float64(f.mask(s).Rect.Dx()) / scale }
func (f font) fit(s string, w float64) font {
	for f.width(s) > w && f.size > 10 {
		f.size--
	}
	return f
}

type page struct {
	*gg.Context
	dst  *image.RGBA
	halo color.Color
}

func newPage(w, h float64) page {
	dst := image.NewRGBA(image.Rect(0, 0, int(math.Ceil(w*scale)), int(math.Ceil(h*scale))))
	ctx := gg.NewContextForRGBA(dst)
	ctx.Scale(scale, scale)
	return page{Context: ctx, dst: dst}
}
func rgb(n uint32) color.Color { return color.RGBA{uint8(n >> 16), uint8(n >> 8), uint8(n), 255} }

const (
	left   = 0.
	middle = .5
	right  = 1.
)

func (p page) text(f font, col color.Color, x, y, anchor float64, s string) {
	if s == "" {
		return
	}
	m := f.mask(s)
	at := image.Pt(int(math.Round(x*scale-float64(m.Rect.Dx())*anchor)), int(y*scale)-m.Rect.Dy()/2)
	r := m.Rect.Add(at)
	if !r.In(p.dst.Rect) {
		panic(fmt.Sprintf("%q outside page: %v / %v", s, r, p.dst.Rect))
	}
	if p.halo != nil && col != p.halo {
		paper := image.NewUniform(p.halo)
		for _, offset := range []image.Point{{-6, 0}, {6, 0}, {0, -6}, {0, 6}, {-4, -4}, {-4, 4}, {4, -4}, {4, 4}} {
			draw.DrawMask(p.dst, r.Add(offset), paper, image.Point{}, m, image.Point{}, draw.Over)
		}
	}
	draw.DrawMask(p.dst, r, image.NewUniform(col), image.Point{}, m, image.Point{}, draw.Over)
}
func (p page) poly(col color.Color, xy ...float64) {
	p.SetColor(col)
	p.MoveTo(xy[0], xy[1])
	for i := 2; i < len(xy); i += 2 {
		p.LineTo(xy[i], xy[i+1])
	}
	p.ClosePath()
	p.Fill()
}
func (p page) rule(col color.Color, x, y, w, t float64) {
	p.SetColor(col)
	p.DrawRectangle(x, y, w, t)
	p.Fill()
}
func (p page) stat(f font, col color.Color, x, y, anchor float64, l line, k c.Tag, dark bool) {
	v := l.values[k]
	p.text(f, col, x, y, anchor, v)
	if d := float64(l.delta[k]); d != 0 {
		up, down := rgb(0x008270), rgb(0xcb3827)
		if dark {
			up, down = rgb(0x79e7c6), rgb(0xff917f)
		}
		if d < 0 {
			up = down
		}
		x += f.width(v)*(1-anchor) + 5
		p.poly(up, x-3, y+2*d, x+3, y+2*d, x, y-3*d)
	}
}

var overview = []c.Tag{c.TagBattles, c.TagWinrate, c.TagAvgDamage, c.TagDamageRatio}

func (l line) lead() (string, string, c.Tag) {
	if l.name == "Rating" {
		return l.values[c.TagRankedRating], "Rating", c.TagDamageRatio
	}
	return l.values[c.TagWN8], "WN8", c.TagAvgTier
}

var labels = map[c.Tag]string{c.TagBattles: "Battles", c.TagWinrate: "Win rate", c.TagAvgDamage: "Damage", c.TagDamageRatio: "Dmg ratio", c.TagAvgTier: "Tier", c.TagAccuracy: "Accuracy", c.TagWN8: "WN8"}
