package animated

import (
	"bytes"
	"compress/lzw"
	"image"
	"sort"
)

// gifPalette is a 256 color palette with a 15-bit lookup table, built once per
// request from the settled card so every frame shares one global color table.
type gifPalette struct {
	colors [256][3]uint8
	lut    [1 << 15]uint8
}

// buildGIFPalette runs median cut on a 15-bit histogram of img.
func buildGIFPalette(img *image.RGBA) *gifPalette {
	var hist [1 << 15]uint32
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		row := img.Pix[img.PixOffset(b.Min.X, y):]
		for x := 0; x < b.Dx(); x += 2 {
			p := row[x*4:]
			hist[int(p[0]>>3)<<10|int(p[1]>>3)<<5|int(p[2]>>3)]++
		}
	}
	type entry struct {
		c [3]uint8
		n uint32
	}
	var all []entry
	for k, n := range hist {
		if n > 0 {
			all = append(all, entry{[3]uint8{uint8(k >> 10), uint8(k >> 5 & 31), uint8(k & 31)}, n})
		}
	}
	boxes := [][]entry{all}
	for len(boxes) < 256 {
		// split the box with the widest channel range weighted by population
		best, bestScore, bestCh := -1, 0.0, 0
		for i, box := range boxes {
			if len(box) < 2 {
				continue
			}
			var lo, hi [3]uint8 = [3]uint8{255, 255, 255}, [3]uint8{}
			var pop uint32
			for _, e := range box {
				pop += e.n
				for c := 0; c < 3; c++ {
					lo[c] = min(lo[c], e.c[c])
					hi[c] = max(hi[c], e.c[c])
				}
			}
			for c := 0; c < 3; c++ {
				score := float64(hi[c]-lo[c]) * float64(pop)
				if score > bestScore {
					best, bestScore, bestCh = i, score, c
				}
			}
		}
		if best < 0 {
			break
		}
		box := boxes[best]
		sort.Slice(box, func(i, j int) bool { return box[i].c[bestCh] < box[j].c[bestCh] })
		var total, acc uint32
		for _, e := range box {
			total += e.n
		}
		cut := 1
		for i, e := range box {
			acc += e.n
			if acc >= total/2 {
				cut = max(1, min(i+1, len(box)-1))
				break
			}
		}
		boxes[best] = box[:cut]
		boxes = append(boxes, box[cut:])
	}
	p := &gifPalette{}
	for i, box := range boxes {
		var r, g, bl, n float64
		for _, e := range box {
			w := float64(e.n)
			r += float64(e.c[0]) * w
			g += float64(e.c[1]) * w
			bl += float64(e.c[2]) * w
			n += w
		}
		p.colors[i] = [3]uint8{uint8(r / n * 255 / 31), uint8(g / n * 255 / 31), uint8(bl / n * 255 / 31)}
	}
	for k := range p.lut {
		r, g, bl := int(k>>10)*255/31, int(k>>5&31)*255/31, int(k&31)*255/31
		bestD, bestI := 1<<30, 0
		for i := range len(boxes) {
			c := p.colors[i]
			dr, dg, db := r-int(c[0]), g-int(c[1]), bl-int(c[2])
			if d := dr*dr*3 + dg*dg*4 + db*db*2; d < bestD {
				bestD, bestI = d, i
			}
		}
		p.lut[k] = uint8(bestI)
	}
	return p
}

var bayer4 = [16]int{0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5}

// encodeGIFRect maps r to the palette with a 4x4 ordered dither and returns
// the image descriptor plus LZW data for one frame.
func encodeGIFRect(img *image.RGBA, r image.Rectangle, p *gifPalette, delayCS int) []byte {
	idx := make([]byte, 0, r.Dx()*r.Dy())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		row := img.Pix[img.PixOffset(r.Min.X, y):]
		for x := 0; x < r.Dx(); x++ {
			px := row[x*4:]
			d := bayer4[(y&3)<<2|((r.Min.X+x)&3)] - 8 // -8..7, a little under one 5-bit step
			cr := clamp8(int(px[0]) + d)
			cg := clamp8(int(px[1]) + d)
			cb := clamp8(int(px[2]) + d)
			idx = append(idx, p.lut[int(cr>>3)<<10|int(cg>>3)<<5|int(cb>>3)])
		}
	}
	var buf bytes.Buffer
	// graphic control extension: no disposal, delay
	buf.Write([]byte{0x21, 0xF9, 4, 0x04, byte(delayCS), byte(delayCS >> 8), 0, 0})
	buf.Write([]byte{0x2C,
		byte(r.Min.X), byte(r.Min.X >> 8), byte(r.Min.Y), byte(r.Min.Y >> 8),
		byte(r.Dx()), byte(r.Dx() >> 8), byte(r.Dy()), byte(r.Dy() >> 8), 0, 8})
	var data bytes.Buffer
	lw := lzw.NewWriter(&data, lzw.LSB, 8)
	lw.Write(idx)
	lw.Close()
	d := data.Bytes()
	for len(d) > 0 {
		n := min(255, len(d))
		buf.WriteByte(byte(n))
		buf.Write(d[:n])
		d = d[n:]
	}
	buf.WriteByte(0)
	return buf.Bytes()
}

func muxGIF(w, h, loops int, p *gifPalette, frames [][]byte) []byte {
	var buf bytes.Buffer
	buf.WriteString("GIF89a")
	buf.Write([]byte{byte(w), byte(w >> 8), byte(h), byte(h >> 8), 0xF7, 0, 0})
	for _, c := range p.colors {
		buf.Write(c[:])
	}
	if loops != 1 { // no NETSCAPE2.0 extension means play once
		buf.Write([]byte{0x21, 0xFF, 11})
		buf.WriteString("NETSCAPE2.0")
		buf.Write([]byte{3, 1, byte(loops), byte(loops >> 8), 0})
	}
	for _, f := range frames {
		buf.Write(f)
	}
	buf.WriteByte(0x3B)
	return buf.Bytes()
}

func clamp8(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
