package animated

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strings"

	rc "github.com/cufee/aftermath/internal/render/common"
	pc "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
)

// buildStory tells the session in beats, like Spotify Wrapped: a summary
// poster, then battles, favorite tank and biggest impact, then the poster
// again. Beats are pre-drawn once; frames only push one beat over the next
// and count up each beat's big number, and the long holds cost nothing.
func buildStory(b *builder, v view) {
	// a poster: other widths scale the whole design
	const W = 800.0
	b.scene.s = b.o.Scale * math.Max(400, b.o.width(W)) / W
	wn8, _ := find(v.Overview, pc.TagWN8)
	accent := wn8Color(wn8.N.Value)
	ink := rgb{12, 12, 14}
	paper := rgb{244, 242, 236}

	tanks := slices.Clone(v.Tanks[:min(10, len(v.Tanks))])
	slices.SortStableFunc(tanks, func(a, c tank) int {
		return int(c.get(pc.TagWN8).N.Value - a.get(pc.TagWN8).N.Value)
	})
	// poster height follows the number of tanks, from 16:10 up to 4:5
	listY := 520.0
	height := math.Max(500, listY+float64(len(tanks))*44+50)
	if len(tanks) == 0 {
		height = 500
	}
	b.scene.w, b.scene.h = b.px(W), b.px(height)
	b.finish() // no glass chrome; the beats are opaque

	newLayer := func(bg rgb) *image.RGBA {
		l := image.NewRGBA(image.Rect(0, 0, b.scene.w, b.scene.h))
		px := [4]uint8{uint8(bg.r), uint8(bg.g), uint8(bg.b), 255}
		for i := 0; i < len(l.Pix); i += 4 {
			copy(l.Pix[i:i+4], px[:])
		}
		return l
	}
	text := func(l *image.RGBA, s string, x, y, size float64, al align, c rgb) {
		drawText(l, l.Rect, b.w.face(size*b.s), s, b.px(x), b.px(y), al, c.nrgba(1))
	}
	upper := strings.ToUpper(v.title())

	// poster: everything at once, so a paused image still tells the story
	poster := newLayer(ink)
	band := b.rect(0, 0, W, 12)
	fillRounded(poster, band, band, 0, accent, accent, 1, 1)
	text(poster, upper+" WRAPPED", 48, 76, 24, alignLeft, accent)
	text(poster, v.Nickname, 48, 136, 48, alignLeft, paper)
	text(poster, wn8.N.Final, 44, 300, 150, alignLeft, accent)
	text(poster, "WN8 · "+rc.GetWN8TierName(float32(wn8.N.Value)), 52, 344, 28, alignLeft, paper)
	ov := without(v.Overview, pc.TagWN8, pc.TagAvgTier)
	for i, st := range ov[:min(3, len(ov))] {
		x := 48 + float64(i)*240
		text(poster, st.N.Final, x, 430, 48, alignLeft, paper)
		text(poster, strings.ToLower(st.Label), x, 466, 22, alignLeft, muted)
	}
	if len(tanks) > 0 {
		text(poster, "TOP TANKS", 48, listY, 20, alignLeft, accent)
		for i, t := range tanks {
			y := listY + 44 + float64(i)*44
			tw := t.get(pc.TagWN8)
			text(poster, fmt.Sprint(i+1), 48, y, 30, alignLeft, accent)
			text(poster, t.Name, 100, y, 30, alignLeft, paper)
			text(poster, tw.N.Final, W-48, y, 30, alignRight, wn8Color(tw.N.Value))
		}
	}

	type beat struct {
		layer *image.RGBA
		big   *bigNumber
	}
	beats := []beat{{layer: poster}}
	cy := height / 2

	// battles on the accent color
	if bt, ok := find(v.Overview, pc.TagBattles); ok && bt.N.Value > 0 {
		l := newLayer(accent)
		text(l, "THIS "+upper, 48, cy-150, 30, alignLeft, ink)
		text(l, "battles", 52, cy+70, 44, alignLeft, ink)
		if wr, ok := find(v.Overview, pc.TagWinrate); ok {
			text(l, wr.N.Final+" won", 52, cy+150, 64, alignLeft, ink)
		}
		beats = append(beats, beat{l, &bigNumber{n: bt.N, x: b.px(40), y: b.px(cy + 20), size: 180 * b.s, color: ink}})
	}
	// favorite and biggest impact from the highlights
	for _, h := range v.Highlights {
		bg, fg, label := paper, ink, h.Label
		if len(beats) == 3 {
			bg, fg = ink, paper
		}
		hw := h.get(pc.TagWN8)
		l := newLayer(bg)
		text(l, strings.ToUpper(label), 48, cy-170, 30, alignLeft, accent)
		text(l, h.Name, 48, cy-90, 64, alignLeft, fg)
		text(l, "WN8", 52, cy+130, 36, alignLeft, fg)
		bt := h.get(pc.TagBattles)
		text(l, bt.N.Final+" battles", W-48, cy+130, 36, alignRight, fg)
		beats = append(beats, beat{l, &bigNumber{n: hw.N, x: b.px(40), y: b.px(cy + 80), size: 160 * b.s, color: wn8Color(hw.N.Value)}})
		if len(beats) == 4 {
			break
		}
	}

	st := &story{rate: b.o.stepRate(), push: 0.4, hold: 1.3}
	if b.o.Mode == ModeLoop {
		st.posterHold = 0.8 // the intro already opens on the poster
	}
	for _, bt := range beats {
		st.layers = append(st.layers, bt.layer)
		st.bigs = append(st.bigs, bt.big)
		if bt.big != nil {
			bt.big.box = measureBig(b, bt.big)
		}
	}
	b.elems = append(b.elems, st)
	if b.o.Mode == ModeLoop {
		st.loop = true
	}
}

type bigNumber struct {
	n     number
	x, y  int
	size  float64
	color rgb
	box   image.Rectangle
}

func measureBig(b *builder, n *bigNumber) image.Rectangle {
	w := textWidth(b.w.face(n.size), n.n.Final)
	return image.Rect(n.x-4, n.y-int(n.size*0.85), n.x+w+8, n.y+int(n.size*0.25))
}

// story plays beat 0 (the poster), pushes each beat in from the right and
// holds it while its big number counts up, then pushes the poster back in.
type story struct {
	layers     []*image.RGBA
	bigs       []*bigNumber
	rate       float64
	push, hold float64
	posterHold float64
	loop       bool
}

// at returns which beat shows at t, the next beat, and push progress (0
// while holding). seg is the time since the beat started holding.
func (s *story) at(t float64) (cur, next int, push, seg float64) {
	n := len(s.layers)
	if n < 2 {
		return 0, 0, 0, t
	}
	if t >= 1e8 { // settled
		return 0, 0, 0, 1e9
	}
	t -= s.posterHold
	if t < 0 {
		return 0, 0, 0, 1e9
	}
	for i := 1; i <= n; i++ {
		target := i % n
		if t < s.push {
			return i - 1, target, easeInOut(t / s.push), 0
		}
		t -= s.push
		if target == 0 {
			return 0, 0, 0, 1e9
		}
		if t < s.hold {
			return target, target, 0, t
		}
		t -= s.hold
	}
	return 0, 0, 0, 1e9
}

func easeInOut(x float64) float64 { return 0.5 - 0.5*math.Cos(math.Pi*x) }

func (s *story) frame(t float64) (cur, next int, push float64, p float64) {
	cur, next, push, seg := s.at(quant(t, s.rate))
	p = 1.0
	if b := s.bigs[cur]; b != nil && cur == next && cur != 0 {
		p = easeOutExpo(progress(seg, 0.05, 0.9))
	}
	return cur, next, push, p
}

func (s *story) damage(t0, t1 float64) image.Rectangle {
	c0, n0, u0, p0 := s.frame(t0)
	c1, n1, u1, p1 := s.frame(t1)
	if c0 == c1 && n0 == n1 && u0 == u1 {
		if p0 != p1 {
			return s.bigs[c1].box
		}
		return image.Rectangle{}
	}
	return s.layers[0].Rect
}

func (s *story) draw(w *worker, dst *image.RGBA, clip image.Rectangle, t float64) {
	cur, next, push, p := s.frame(t)
	full := s.layers[0].Rect
	shift := int(math.Round(push * float64(full.Dx())))
	for y := clip.Min.Y; y < clip.Max.Y; y++ {
		d := dst.Pix[dst.PixOffset(clip.Min.X, y):dst.PixOffset(clip.Max.X, y)]
		// the current beat slides left, the next one follows it in
		split := full.Dx() - shift
		for x := clip.Min.X; x < clip.Max.X; {
			src, sx := s.layers[cur], x+shift
			end := min(clip.Max.X, split)
			if x >= split {
				src, sx, end = s.layers[next], x-split, clip.Max.X
			}
			n := end - x
			copy(d[(x-clip.Min.X)*4:(x-clip.Min.X+n)*4], src.Pix[src.PixOffset(sx, y):src.PixOffset(sx+n, y)])
			x = end
		}
	}
	if b := s.bigs[cur]; b != nil && shift == 0 {
		drawText(dst, clip, w.face(b.size), b.n.at(p), b.x, b.y, alignLeft, b.color.nrgba(1))
	}
	if b := s.bigs[cur]; b != nil && shift > 0 {
		drawText(dst, clip, w.face(b.size), b.n.Final, b.x-shift, b.y, alignLeft, b.color.nrgba(1))
	}
	if b := s.bigs[next]; b != nil && shift > 0 && next != cur {
		drawText(dst, clip, w.face(b.size), b.n.at(0), b.x+full.Dx()-shift, b.y, alignLeft, b.color.nrgba(1))
	}
}
