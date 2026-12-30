package main

import (
	"bytes"
	"image"
	"image/draw"
	"image/gif"
	"testing"
	"time"
)

func TestRecordingGIFRoundTrip(t *testing.T) {
	var b bytes.Buffer
	g, e := newGIFStream(&b, 8, 6)
	if e != nil {
		t.Fatal(e)
	}
	raw := make([]byte, 8*6*4)
	for k := 0; k < len(raw); k += 4 {
		raw[k] = 255
		raw[k+3] = 255
	}
	full := image.Rect(0, 0, 8, 6)
	if e = g.frame(quantizeRecording(raw, 8, full), 12); e != nil {
		t.Fatal(e)
	}
	prev := append([]byte(nil), raw...)
	for y := 2; y < 4; y++ {
		for x := 3; x < 5; x++ {
			k := (y*8 + x) * 4
			raw[k] = 0
			raw[k+2] = 255
		}
	}
	r := recordingDiff(prev, raw, 8, 6)
	if r != image.Rect(3, 2, 5, 4) {
		t.Fatal(r)
	}
	if e = g.frame(quantizeRecording(raw, 8, r), 34); e != nil {
		t.Fatal(e)
	}
	if e = g.close(); e != nil {
		t.Fatal(e)
	}
	got, e := gif.DecodeAll(bytes.NewReader(b.Bytes()))
	if e != nil {
		t.Fatal(e)
	}
	if len(got.Image) != 2 || got.LoopCount != 0 || got.Delay[0] != 12 || got.Delay[1] != 34 || got.Config.Width != 8 || got.Config.Height != 6 || got.Image[1].Rect != r {
		t.Fatalf("wrong GIF metadata: %+v", got)
	}
	canvas := image.NewRGBA(full)
	for _, im := range got.Image {
		draw.Draw(canvas, im.Rect, im, im.Rect.Min, draw.Src)
	}
	rr, gg, bb, _ := canvas.At(3, 2).RGBA()
	if rr != 65535 || gg != 0 || bb != 0 {
		t.Fatal("red delta incorrect")
	}
	rr, gg, bb, _ = canvas.At(0, 0).RGBA()
	if rr != 0 || gg != 0 || bb != 65535 {
		t.Fatal("unchanged blue incorrect")
	}
}
func TestRecordingDiffIgnoresAlpha(t *testing.T) {
	a := make([]byte, 24)
	b := append([]byte(nil), a...)
	b[3] = 255
	if !recordingDiff(a, b, 3, 2).Empty() {
		t.Fatal("alpha-only changed")
	}
	b[20] = 23
	if recordingDiff(a, b, 3, 2) != image.Rect(2, 1, 3, 2) {
		t.Fatal("pixel not found")
	}
}
func TestRecordingTimingAndSize(t *testing.T) {
	if recordingDelay(100*time.Millisecond) != 10 || recordingDelay(66*time.Millisecond) != 7 || recordingDelay(0) != 1 {
		t.Fatal("delay")
	}
	w, h := recordingOutputSize(1920, 1080, 75)
	if w != 1440 || h != 810 {
		t.Fatal(w, h)
	}
}
func TestRecordingPaletteLimit(t *testing.T) {
	raw := make([]byte, 128*128*4)
	for n := 0; n < 128*128; n++ {
		raw[4*n] = byte(n * 13)
		raw[4*n+1] = byte(n / 4)
		raw[4*n+2] = byte(n / 128 * 2)
	}
	p := quantizeRecording(raw, 128, image.Rect(0, 0, 128, 128))
	if len(p.Palette) > 256 || len(p.Palette) < 2 {
		t.Fatal(len(p.Palette))
	}
	for _, v := range p.Pix {
		if int(v) >= len(p.Palette) {
			t.Fatal("out of palette")
		}
	}
}
func TestRecordingLongDelay(t *testing.T) {
	var b bytes.Buffer
	g, e := newGIFStream(&b, 1, 1)
	if e != nil {
		t.Fatal(e)
	}
	p := quantizeRecording([]byte{10, 20, 30, 255}, 1, image.Rect(0, 0, 1, 1))
	if e = g.frame(p, 70000); e != nil {
		t.Fatal(e)
	}
	if e = g.close(); e != nil {
		t.Fatal(e)
	}
	a, e := gif.DecodeAll(&b)
	if e != nil || len(a.Image) != 2 || a.Delay[0]+a.Delay[1] != 70000 {
		t.Fatal(a, e)
	}
}

func TestRecordingTimelineNoCumulativeDrift(t *testing.T) {
	for _, fps := range []int{5, 10, 15, 20} {
		total := 0
		for n := 0; n < fps*180; n++ {
			a := time.Duration(n) * time.Second / time.Duration(fps)
			b := time.Duration(n+1) * time.Second / time.Duration(fps)
			total += recordingTimelineDelay(a, b)
		}
		if total != 18000 {
			t.Fatalf("%d fps: %d centiseconds", fps, total)
		}
	}
}
