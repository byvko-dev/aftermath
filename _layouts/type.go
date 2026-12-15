package main

/*
#cgo pkg-config: pangocairo
#include <pango/pangocairo.h>
#include <stdlib.h>
static int label(unsigned char *dst,int x,int y,int w,int h,int size,int bold,int shade,int align,char* text){
 cairo_surface_t *surface=cairo_image_surface_create_for_data(dst,CAIRO_FORMAT_A8,w,h,w);
 cairo_t *cr=cairo_create(surface);
 PangoLayout *layout=pango_cairo_create_layout(cr);
 PangoFontDescription *font=pango_font_description_from_string(bold ? "Arial Bold":"Arial");
 pango_font_description_set_absolute_size(font,size*PANGO_SCALE);
 pango_layout_set_font_description(layout,font);
 pango_layout_set_text(layout,text,-1);
 int width,height;
 pango_layout_get_pixel_size(layout,&width,&height);
 int missing=pango_layout_get_unknown_glyphs_count(layout);
 if(y>=0){
 cairo_set_operator(cr,CAIRO_OPERATOR_SOURCE);
 cairo_set_source_rgba(cr,0,0,0,shade/255.0);
 cairo_move_to(cr,x-align*width/2.,y-height/2.);
 pango_cairo_show_layout(cr,layout);
 }
 pango_font_description_free(font);
 g_object_unref(layout);
 cairo_destroy(cr);
 cairo_surface_destroy(surface);
 return missing?-1:width;
}
*/
import "C"
import (
	"image"
	"image/color"
	"image/draw"
	"unsafe"
)

const scale = 4

type canvas struct{ *image.Gray }

func sheet(w, h int) canvas {
	m := canvas{image.NewGray(image.Rect(0, 0, w*scale, h*scale))}
	m.box(0, 0, w, h, 255)
	return m
}
func (m canvas) box(x, y, w, h int, shade uint8) {
	draw.Draw(m, image.Rect(x*scale, y*scale, (x+w)*scale, (y+h)*scale), image.NewUniform(color.Gray{shade}), image.Point{}, draw.Src)
}

const (
	left   = 0
	center = 1
	right  = 2
)

// Negative sizes denote bold. All positions use the vertical center of the line.
func (m canvas) text(x, y, size, align int, s string) int {
	bold, shade := 0, 38
	if size < 0 {
		bold = 1
		size = -size
		shade = 17
	} else if size <= 12 {
		shade = 78
	}
	str := C.CString(s)
	defer C.free(unsafe.Pointer(str))
	pixels := int(C.label((*C.uchar)(&m.Pix[0]), C.int(x*scale), C.int(y*scale), C.int(m.Stride), C.int(m.Rect.Dy()), C.int(size*scale), C.int(bold), C.int(shade), C.int(align), str))
	if pixels < 0 {
		panic("missing glyph: " + s)
	}
	return (pixels + scale - 1) / scale
}
func (m canvas) width(size int, s string) int { return m.text(0, -1, size, left, s) }
