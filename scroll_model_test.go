package main

import (
	"bytes"
	"image/png"
	"math/rand"
	"os"
	"testing"
)

func scrollFixture(w, h int) scrollFrame {
	r := rand.New(rand.NewSource(123))
	p := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			v := byte(r.Intn(240))
			if x%9 == 0 {
				v = byte(y % 233)
			}
			p[i], p[i+1], p[i+2], p[i+3] = v, v, v, 255
		}
	}
	return scrollFrame{w, h, p}
}
func scrollViewport(f scrollFrame, start, h int) scrollFrame {
	return scrollFrame{f.w, h, append([]byte(nil), f.pix[start*f.w*4:(start+h)*f.w*4]...)}
}
func TestScrollExactStitch(t *testing.T) {
	f := scrollFixture(240, 900)
	d := newScrollDocument(scrollViewport(f, 0, 240))
	for _, start := range []int{73, 188, 300, 444, 570, 660} {
		ok, e := d.add(scrollViewport(f, start, 240))
		if !ok || e != nil {
			t.Fatalf("start %d: %v %v", start, ok, e)
		}
	}
	if d.h != 900 || !bytes.Equal(d.pix, f.pix) {
		t.Fatal("stitched pixels differ")
	}
}
func TestScrollFixedBands(t *testing.T) {
	f := scrollFixture(240, 800)
	w := f.w
	stride := w * 4
	top, bottom, h := 19, 13, 250
	body := h - top - bottom
	header := f.pix[:top*stride]
	footer := f.pix[(f.h-bottom)*stride:]
	vp := func(start int) scrollFrame {
		p := append([]byte(nil), header...)
		p = append(p, f.pix[(top+start)*stride:(top+start+body)*stride]...)
		p = append(p, footer...)
		return scrollFrame{w, h, p}
	}
	d := newScrollDocument(vp(0))
	for _, n := range []int{87, 179, 280} {
		ok, e := d.add(vp(n))
		if !ok || e != nil {
			t.Fatalf("fixed bands %d: %v %v", n, ok, e)
		}
	}
	expected := append([]byte(nil), header...)
	expected = append(expected, f.pix[top*stride:(top+280+body)*stride]...)
	expected = append(expected, footer...)
	if d.h != h+280 || !bytes.Equal(d.pix, expected) {
		t.Fatal("duplicate header/footer or missing pixels")
	}
}
func TestScrollRejectGapEitherDirection(t *testing.T) {
	f := scrollFixture(180, 1400)
	d := newScrollDocument(scrollViewport(f, 500, 230))
	for _, n := range []int{20, 1000} {
		ok, e := d.add(scrollViewport(f, n, 230))
		if ok || e == nil || d.h != 230 || d.pos != 0 {
			t.Fatalf("accepted gap %d: %v %v", n, ok, e)
		}
	}
}
func TestScrollBidirectional(t *testing.T) {
	f := scrollFixture(240, 1000)
	d := newScrollDocument(scrollViewport(f, 400, 240))
	lo, hi := 400, 640
	for _, n := range []int{320, 180, 40, 0, 120, 300, 480, 650, 760, 600, 440, 280, 120, 0} {
		wantChange := n < lo || n+240 > hi
		ok, e := d.add(scrollViewport(f, n, 240))
		lo = min(lo, n)
		hi = max(hi, n+240)
		if ok != wantChange || e != nil || d.pos != n-lo || d.origin != 400-lo || d.h != hi-lo || !bytes.Equal(d.pix, f.pix[lo*f.w*4:hi*f.w*4]) {
			t.Fatalf("n=%d got %v %v pos=%d origin=%d height=%d want %d %d %d", n, ok, e, d.pos, d.origin, d.h, n-lo, 400-lo, hi-lo)
		}
	}
}
func TestScrollBidirectionalFixedBands(t *testing.T) {
	f := scrollFixture(200, 1100)
	w, h, top, bot := 200, 400, 150, 25
	vp := func(start int) scrollFrame {
		p := append([]byte(nil), f.pix[:top*w*4]...)
		p = append(p, f.pix[(top+start)*w*4:(start+h-bot)*w*4]...)
		p = append(p, f.pix[(f.h-bot)*w*4:]...)
		return scrollFrame{w, h, p}
	}
	d := newScrollDocument(vp(300))
	lo, hi := 300, 300+h-top-bot
	for _, n := range []int{190, 20, 0, 120, 280, 460, 620, 680, 500, 330, 180, 0} {
		wantChange := n < lo || n+h-top-bot > hi
		ok, e := d.add(vp(n))
		lo = min(lo, n)
		hi = max(hi, n+h-top-bot)
		want := append([]byte(nil), f.pix[:top*w*4]...)
		want = append(want, f.pix[(top+lo)*w*4:(top+hi)*w*4]...)
		want = append(want, f.pix[(f.h-bot)*w*4:]...)
		if ok != wantChange || e != nil || d.pos != n-lo || !bytes.Equal(d.pix, want) {
			t.Fatalf("fixed n=%d ok=%v err=%v pos=%d", n, ok, e, d.pos)
		}
	}
}
func TestScrollNoChange(t *testing.T) {
	f := scrollFixture(120, 240)
	d := newScrollDocument(f)
	ok, e := d.add(f)
	if ok || e != nil || d.count != 1 {
		t.Fatal(ok, e)
	}
}
func TestScrollAmbiguousRepeating(t *testing.T) {
	tile := scrollFixture(120, 32)
	p := make([]byte, 0)
	for i := 0; i < 18; i++ {
		p = append(p, tile.pix...)
	}
	f := scrollFrame{120, 576, p}
	d := newScrollDocument(scrollViewport(f, 0, 256))
	ok, e := d.add(scrollViewport(f, 45, 256))
	if ok || e == nil {
		t.Fatal("repeating pattern accepted", ok, e)
	}
}
func TestScrollIgnoreScrollbar(t *testing.T) {
	f := scrollFixture(240, 600)
	a := scrollViewport(f, 0, 240)
	b := scrollViewport(f, 73, 240)
	for y := 0; y < b.h; y++ {
		for x := b.w - 10; x < b.w; x++ {
			b.pix[(y*b.w+x)*4] = byte(y)
		}
	}
	m, e := scrollMatchFrames(a, b)
	if e != nil || m.shift != 73 {
		t.Fatal(m, e)
	}
}
func BenchmarkScrollMatch1080(b *testing.B) {
	f := scrollFixture(1920, 1700)
	a, c := scrollViewport(f, 0, 1080), scrollViewport(f, 260, 1080)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if m, e := scrollMatchFrames(a, c); e != nil || m.shift != 260 {
			b.Fatal(m, e)
		}
	}
}

func TestScrollRealScreenshot(t *testing.T) {
	path := os.Getenv("SNIPDESK_OCR_SAMPLE")
	if path == "" {
		t.Skip("optional real screenshot fixture")
	}
	file, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer file.Close()
	im, e := png.Decode(file)
	if e != nil {
		t.Fatal(e)
	}
	r := im.Bounds()
	f := scrollFrame{r.Dx(), r.Dy(), make([]byte, r.Dx()*r.Dy()*4)}
	for y := 0; y < f.h; y++ {
		for x := 0; x < f.w; x++ {
			rr, g, b, _ := im.At(x+r.Min.X, y+r.Min.Y).RGBA()
			j := (y*f.w + x) * 4
			f.pix[j], f.pix[j+1], f.pix[j+2], f.pix[j+3] = byte(b>>8), byte(g>>8), byte(rr>>8), 255
		}
	}
	h := min(610, f.h/2)
	if h < 100 {
		t.Skip("fixture too short")
	}
	d := newScrollDocument(scrollViewport(f, 0, h))
	for start := 145; start+h <= f.h; start += 145 {
		if ok, e := d.add(scrollViewport(f, start, h)); !ok || e != nil {
			t.Fatalf("start %d: %v %v", start, ok, e)
		}
	}
	if !bytes.Equal(d.pix, f.pix[:d.h*f.w*4]) {
		t.Fatal("real screenshot splice differs")
	}
	// Larger steps on the actual table, with under 20% overlap.
	if f.h >= 2*h-85 {
		rapid := newScrollDocument(scrollViewport(f, 0, h))
		start := h - 85
		if ok, e := rapid.add(scrollViewport(f, start, h)); !ok || e != nil {
			t.Fatalf("real short overlap: %v %v", ok, e)
		}
		if !bytes.Equal(rapid.pix, f.pix[:rapid.h*f.w*4]) {
			t.Fatal("real short overlap differs")
		}
	}

	// Start in the middle, prepend, traverse existing content, then append.
	both := newScrollDocument(scrollViewport(f, 300, h))
	for _, start := range []int{150, 0, 145, 290, 435, 580, f.h - h} {
		if _, e := both.add(scrollViewport(f, start, h)); e != nil {
			t.Fatalf("real bidirectional %d: %v", start, e)
		}
	}
	if both.h != f.h || both.origin != 300 || !bytes.Equal(both.pix, f.pix) {
		t.Fatal("real bidirectional pixels differ")
	}

}

func TestScrollControlRightAligned(t *testing.T) {
	x, y, ok := scrollControlPosition(100, 100, 900, 500, 0, 0, 1920, 1080, 338, 158, 6)
	if !ok || x != 562 || y != 506 {
		t.Fatal(x, y, ok)
	}
	x, y, ok = scrollControlPosition(-1800, 200, -1000, 950, -1920, 0, 0, 1080, 300, 72, 6)
	if !ok || x != -1300 || y != 956 {
		t.Fatal(x, y, ok)
	}
	_, _, ok = scrollControlPosition(0, 0, 1920, 1080, 0, 0, 1920, 1080, 300, 72, 6)
	if ok {
		t.Fatal("overlapping control accepted")
	}
}

// The previous 20% minimum overlap rejects this legitimate 93% move.
func TestScrollShortUniqueOverlap(t *testing.T) {
	f := scrollFixture(420, 1200)
	d := newScrollDocument(scrollViewport(f, 0, 400))
	for _, n := range []int{370, 740, 800} {
		if ok, e := d.add(scrollViewport(f, n, 400)); !ok || e != nil {
			t.Fatalf("shift to %d: %v %v", n, ok, e)
		}
	}
	if !bytes.Equal(d.pix, f.pix) {
		t.Fatal("short overlap damaged pixels")
	}
}
func TestScrollLocalizedChangingPixels(t *testing.T) {
	f := scrollFixture(420, 800)
	a, b := scrollViewport(f, 0, 400), scrollViewport(f, 220, 400)
	// A changing cell/caret over a small portion of otherwise matching content.
	for y := 35; y < 55; y++ {
		for x := 80; x < 115; x++ {
			j := (y*b.w + x) * 4
			b.pix[j] = 255
			b.pix[j+1] = 255
			b.pix[j+2] = 255
		}
	}
	m, e := scrollMatchFrames(a, b)
	if e != nil || m.shift != 220 {
		t.Fatal(m, e)
	}
}
func TestScrollRapidFrames(t *testing.T) {
	f := scrollFixture(240, 1400)
	d := newScrollDocument(scrollViewport(f, 0, 300))
	// No pair of consecutive stable viewports; every intermediate frame matters.
	for _, n := range []int{80, 190, 320, 520, 795, 900, 1100} {
		if ok, e := d.add(scrollViewport(f, n, 300)); !ok || e != nil {
			t.Fatalf("%d %v %v", n, ok, e)
		}
	}
	if !bytes.Equal(d.pix, f.pix) {
		t.Fatal("missing intermediate pixels")
	}
}
func TestScrollFailedFrameDoesNotAdvanceAnchor(t *testing.T) {
	f := scrollFixture(240, 1200)
	d := newScrollDocument(scrollViewport(f, 0, 300))
	if ok, e := d.add(scrollViewport(f, 500, 300)); ok || e == nil {
		t.Fatal("gap accepted")
	}
	if ok, e := d.add(scrollViewport(f, 260, 300)); !ok || e != nil {
		t.Fatal("failed to recover", e)
	}
	if !bytes.Equal(d.pix, f.pix[:560*240*4]) {
		t.Fatal("recovery pixels differ")
	}
}
func TestScrollLargeFixedHeader(t *testing.T) {
	f := scrollFixture(200, 1100)
	w, h, top, bot := 200, 400, 150, 25
	vp := func(start int) scrollFrame {
		p := append([]byte(nil), f.pix[:top*w*4]...)
		p = append(p, f.pix[(top+start)*w*4:(start+h-bot)*w*4]...)
		p = append(p, f.pix[(f.h-bot)*w*4:]...)
		return scrollFrame{w, h, p}
	}
	d := newScrollDocument(vp(0))
	if ok, e := d.add(vp(195)); !ok || e != nil {
		t.Fatal(e)
	}
	want := append([]byte(nil), f.pix[:(h-bot+195)*w*4]...)
	want = append(want, f.pix[(f.h-bot)*w*4:]...)
	if !bytes.Equal(d.pix, want) {
		t.Fatal("fixed header/footer repeated")
	}
}

func TestScrollSparseUnrelatedTable(t *testing.T) {
	// Identical blank areas / grid lines must not supply enough evidence for a false join.
	r := rand.New(rand.NewSource(1337))
	w, h := 560, 320
	frame := func() scrollFrame {
		p := bytes.Repeat([]byte{255, 255, 255, 255}, w*h)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if y%32 == 0 || x%140 == 0 || (y%32 >= 12 && y%32 <= 19 && x%140 >= 15 && x%140 < 85 && r.Intn(4) == 0) {
					j := (y*w + x) * 4
					p[j] = 45
					p[j+1] = 45
					p[j+2] = 45
				}
			}
		}
		return scrollFrame{w, h, p}
	}
	a, b := frame(), frame()
	d := newScrollDocument(a)
	if ok, e := d.add(b); ok || e == nil {
		t.Fatalf("unrelated table accepted: %v %v", ok, e)
	}
}

func TestScrollShortReverseOverlap(t *testing.T) {
	f := scrollFixture(420, 1200)
	d := newScrollDocument(scrollViewport(f, 800, 400))
	for _, n := range []int{430, 60, 0} {
		if ok, e := d.add(scrollViewport(f, n, 400)); !ok || e != nil {
			t.Fatal(n, ok, e)
		}
	}
	if d.origin != 800 || d.pos != 0 || !bytes.Equal(d.pix, f.pix) {
		t.Fatal("reverse short overlap damaged pixels")
	}
}

func TestScrollReanchorCapturedJump(t *testing.T) {
	f := scrollFixture(240, 1400)
	d := newScrollDocument(scrollViewport(f, 0, 240))
	for _, n := range []int{170, 340, 510, 680, 850, 1020, 1160} {
		if ok, e := d.add(scrollViewport(f, n, 240)); !ok || e != nil {
			t.Fatal(n, ok, e)
		}
	}
	for _, n := range []int{200, 900, 0, 1160, 450, 220} {
		if ok, e := d.add(scrollViewport(f, n, 240)); ok || e != nil || d.pos != n || !bytes.Equal(d.pix, f.pix) {
			t.Fatal(n, ok, e, d.pos)
		}
	}
}
func TestScrollReanchorFixedBands(t *testing.T) {
	f := scrollFixture(220, 1400)
	const top, bot, h = 32, 24, 240
	stride := f.w * 4
	vp := func(n int) scrollFrame {
		b := append([]byte(nil), f.pix[:top*stride]...)
		b = append(b, f.pix[(n+top)*stride:(n+h-bot)*stride]...)
		b = append(b, f.pix[(f.h-bot)*stride:]...)
		return scrollFrame{f.w, h, b}
	}
	d := newScrollDocument(vp(0))
	for _, n := range []int{140, 280, 420, 560, 700, 840, 980} {
		if ok, e := d.add(vp(n)); !ok || e != nil {
			t.Fatal(n, ok, e)
		}
	}
	before := append([]byte(nil), d.pix...)
	for _, n := range []int{140, 700, 0, 980} {
		if ok, e := d.add(vp(n)); ok || e != nil || d.pos != n || !bytes.Equal(d.pix, before) {
			t.Fatal(n, ok, e, d.pos)
		}
	}
}
func TestScrollReanchorCannotInventGap(t *testing.T) {
	f := scrollFixture(180, 1800)
	d := newScrollDocument(scrollViewport(f, 0, 240))
	for _, n := range []int{160, 320, 480} {
		if _, e := d.add(scrollViewport(f, n, 240)); e != nil {
			t.Fatal(e)
		}
	}
	before := append([]byte(nil), d.pix...)
	if ok, e := d.add(scrollViewport(f, 1100, 240)); ok || e == nil || d.pos != 480 || !bytes.Equal(d.pix, before) {
		t.Fatal(ok, e, d.pos)
	}
}
func TestScrollRandomBidirectionalCoverage(t *testing.T) {
	f := scrollFixture(160, 2100)
	d := newScrollDocument(scrollViewport(f, 900, 250))
	lo, hi, pos := 900, 1150, 900
	rng := rand.New(rand.NewSource(45))
	for k := 0; k < 100; k++ {
		n := max(0, min(f.h-250, pos+rng.Intn(401)-200))
		if _, e := d.add(scrollViewport(f, n, 250)); e != nil {
			t.Fatal(k, n, e)
		}
		lo = min(lo, n)
		hi = max(hi, n+250)
		pos = n
		if d.pos != pos-lo || d.origin != 900-lo || d.h != hi-lo || !bytes.Equal(d.pix, f.pix[lo*f.w*4:hi*f.w*4]) {
			t.Fatal(k, n, d.pos, d.h)
		}
	}
}

func TestScrollCapturedAmbiguousAnchor(t *testing.T) {
	tile := scrollFixture(150, 100)
	f := scrollFrame{150, 900, nil}
	for j := 0; j < 9; j++ {
		f.pix = append(f.pix, tile.pix...)
	}
	d := newScrollDocument(scrollViewport(f, 0, 200))
	d.pix = f.pix
	d.h = f.h
	if pos, ok := d.findCaptured(scrollViewport(f, 340, 200)); ok {
		t.Fatal("ambiguous captured anchor", pos)
	}
}
