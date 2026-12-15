package animated

/*
#cgo pkg-config: libwebp
#include <stdlib.h>
#include <webp/encode.h>

// encodeRGBX lossy-encodes an opaque RGBA rectangle and returns a complete
// still WebP file. Alpha is ignored, so the result is a plain "VP8 " chunk.
static int encodeRGBX(const uint8_t* rgba, int w, int h, int stride, float q, int method,
                      uint8_t** out, size_t* outSize) {
	WebPConfig cfg;
	if (!WebPConfigPreset(&cfg, WEBP_PRESET_DEFAULT, q)) return 0;
	cfg.method = method;
	WebPPicture pic;
	if (!WebPPictureInit(&pic)) return 0;
	pic.width = w;
	pic.height = h;
	WebPMemoryWriter wr;
	WebPMemoryWriterInit(&wr);
	pic.writer = WebPMemoryWrite;
	pic.custom_ptr = &wr;
	if (!WebPPictureImportRGBX(&pic, rgba, stride)) { WebPPictureFree(&pic); return 0; }
	int ok = WebPEncode(&cfg, &pic);
	WebPPictureFree(&pic);
	if (!ok) { WebPMemoryWriterClear(&wr); return 0; }
	*out = wr.mem;
	*outSize = wr.size;
	return 1;
}
*/
import "C"

import (
	"encoding/binary"
	"errors"
	"image"
	"unsafe"
)

// encodeWebPRect encodes the r sub-rectangle of img as a lossy VP8 bitstream
// and returns only its "VP8 " chunk, ready to be wrapped in an ANMF frame.
func encodeWebPRect(img *image.RGBA, r image.Rectangle, quality float32, method int) ([]byte, error) {
	off := img.PixOffset(r.Min.X, r.Min.Y)
	var out *C.uint8_t
	var size C.size_t
	ok := C.encodeRGBX((*C.uint8_t)(unsafe.Pointer(&img.Pix[off])), C.int(r.Dx()), C.int(r.Dy()), C.int(img.Stride),
		C.float(quality), C.int(method), &out, &size)
	if ok == 0 {
		return nil, errors.New("WebPEncode failed")
	}
	defer C.WebPFree(unsafe.Pointer(out))
	file := C.GoBytes(unsafe.Pointer(out), C.int(size))
	// RIFF....WEBP then the single "VP8 " chunk
	if len(file) < 20 || string(file[12:16]) != "VP8 " {
		return nil, errors.New("unexpected still WebP layout")
	}
	return file[12:], nil
}

type webpFrame struct {
	rect     image.Rectangle // even-aligned position on the canvas
	duration int             // milliseconds
	chunk    []byte          // "VP8 " chunk with header
}

func put24(b []byte, v int) { b[0], b[1], b[2] = byte(v), byte(v>>8), byte(v>>16) }

// muxAnimatedWebP assembles independently encoded frames into an animated
// WebP. Every frame replaces its rectangle (no blending, no disposal), so
// frames can be encoded in parallel.
func muxAnimatedWebP(w, h, loops int, frames []webpFrame) []byte {
	size := 4 + 8 + 10 + 8 + 6
	for _, f := range frames {
		size += 8 + 16 + len(f.chunk)
	}
	out := make([]byte, 0, size+8)
	out = append(out, "RIFF\x00\x00\x00\x00WEBP"...)

	vp8x := make([]byte, 18)
	copy(vp8x, "VP8X")
	binary.LittleEndian.PutUint32(vp8x[4:], 10)
	vp8x[8] = 0x02 // animation
	put24(vp8x[12:], w-1)
	put24(vp8x[15:], h-1)
	out = append(out, vp8x...)

	anim := make([]byte, 14)
	copy(anim, "ANIM")
	binary.LittleEndian.PutUint32(anim[4:], 6)
	anim[8], anim[9], anim[10], anim[11] = 0, 0, 0, 255
	binary.LittleEndian.PutUint16(anim[12:], uint16(loops))
	out = append(out, anim...)

	for _, f := range frames {
		hdr := make([]byte, 24)
		copy(hdr, "ANMF")
		binary.LittleEndian.PutUint32(hdr[4:], uint32(16+len(f.chunk)))
		put24(hdr[8:], f.rect.Min.X/2)
		put24(hdr[11:], f.rect.Min.Y/2)
		put24(hdr[14:], f.rect.Dx()-1)
		put24(hdr[17:], f.rect.Dy()-1)
		put24(hdr[20:], f.duration)
		hdr[23] = 0x02 // do not blend, do not dispose
		out = append(out, hdr...)
		out = append(out, f.chunk...) // chunk lengths from libwebp are already padded
	}
	binary.LittleEndian.PutUint32(out[4:], uint32(len(out)-8))
	return out
}
