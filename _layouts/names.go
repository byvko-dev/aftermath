package main

/*
#cgo pkg-config: pangocairo
#include <pango/pangocairo.h>
#include <stdlib.h>
static cairo_surface_t *shape(char *text, int *baseline) {
 PangoContext *context = pango_font_map_create_context(pango_cairo_font_map_get_default());
 PangoLayout *layout = pango_layout_new(context);
 PangoFontDescription *font = pango_font_description_from_string("Arial 18px");
 pango_layout_set_font_description(layout,font);
 pango_layout_set_text(layout,text,-1);
 int w,h;
 pango_layout_get_pixel_size(layout,&w,&h);
 *baseline = PANGO_PIXELS(pango_layout_get_baseline(layout));
 cairo_surface_t *surface = NULL;
 if (!pango_layout_get_unknown_glyphs_count(layout)) {
   surface = cairo_image_surface_create(CAIRO_FORMAT_A8,w,h);
   cairo_t *cr = cairo_create(surface);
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
	"image"
	"unsafe"

	"github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/facepaint/style"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// Facepaint draws one rune at a time. Give it each mixed-script test name
// as a single shaped glyph, preserving the renderer's normal line metrics.
type nameRuns map[rune]*image.Alpha

func (runs nameRuns) add(s string) string {
	text := C.CString(s)
	defer C.free(unsafe.Pointer(text))
	var baseline C.int
	surface := C.shape(text, &baseline)
	if surface == nil {
		panic("missing glyph: " + s)
	}
	defer C.cairo_surface_destroy(surface)
	w, h, stride := C.cairo_image_surface_get_width(surface), C.cairo_image_surface_get_height(surface), C.cairo_image_surface_get_stride(surface)
	mask := &image.Alpha{Pix: C.GoBytes(unsafe.Pointer(C.cairo_image_surface_get_data(surface)), stride*h), Stride: int(stride), Rect: image.Rect(0, 0, int(w), int(h))}
	mask.Rect = mask.Rect.Sub(image.Pt(0, int(baseline)))
	key := 0xe000 + rune(len(runs))
	runs[key] = mask
	return string(key)
}

type nameFont struct {
	style.Font
	nameRuns
}
type nameFace struct {
	font.Face
	nameRuns
}

func (f nameFont) Face() (font.Face, func() error) {
	face, release := f.Font.Face()
	return nameFace{face, f.nameRuns}, release
}
func (f nameFace) GlyphAdvance(r rune) (fixed.Int26_6, bool) {
	if m := f.nameRuns[r]; m != nil {
		return fixed.I(m.Rect.Dx()), true
	}
	return f.Face.GlyphAdvance(r)
}
func (f nameFace) Glyph(dot fixed.Point26_6, r rune) (image.Rectangle, image.Image, image.Point, fixed.Int26_6, bool) {
	if m := f.nameRuns[r]; m != nil {
		return m.Rect.Add(image.Pt(dot.X.Round(), dot.Y.Round())), m, m.Rect.Min, fixed.I(m.Rect.Dx()), true
	}
	return f.Face.Glyph(dot, r)
}
func (runs nameRuns) apply(t *common.Theme) {
	wrap := func(base func() style.StyleOptions) func() style.StyleOptions {
		return func() style.StyleOptions {
			return base().Chain(func(s *style.Style) {
				if s.Font == common.FontMedium() {
					s.Font = nameFont{s.Font, runs}
				}
			})
		}
	}
	t.TextPrimary = wrap(t.TextPrimary)
	t.TextSecondary = wrap(t.TextSecondary)
}
