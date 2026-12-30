package main

import (
	"context"
	"image"
	"image/draw"
	"image/png"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Opt in on a Windows 10/11 machine with the English OCR language pack installed.
func TestWindowsOCRSmoke(t *testing.T) {
	if os.Getenv("SNIPDESK_TEST_OCR") != "1" {
		t.Skip("requires Windows OCR and opt-in")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	b := newBitmap(640, 120)
	if b == nil {
		t.Fatal("bitmap")
	}
	defer b.free()
	fill(b.DC, rect(0, 0, 640, 120), white)
	ft := makeFont(52)
	defer call(deleteObj, ft)
	text(b.DC, rect(15, 10, 610, 100), "Hello World 123", 0, ft, 4|32)
	im := bitmapImage(b)
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	r := runOCR(ctx, im, "en")
	if r.err != nil {
		t.Fatal(r.err)
	}
	selected := make([]bool, len(r.words))
	for j := range selected {
		selected[j] = true
	}
	s := strings.ToLower(ocrSelectedText(r.words, selected))
	if !strings.Contains(s, "hello") || !strings.Contains(s, "world") {
		t.Fatal(s)
	}
}

// Real Windows engine acceptance test; the 11px text should be recovered by
// enhancement, not by merely drawing larger selection rectangles.
func TestWindowsOCRSmallText(t *testing.T) {
	if os.Getenv("SNIPDESK_TEST_OCR") != "1" {
		t.Skip("requires Windows OCR and opt-in")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	b := newBitmap(900, 200)
	if b == nil {
		t.Fatal("bitmap")
	}
	defer b.free()
	fill(b.DC, rect(0, 0, 900, 200), white)
	for _, v := range []struct {
		y, size int
		value   string
	}{{8, 26, "Header Example"}, {55, 11, "Small text 12345"}, {95, 13, "Another line 67890"}} {
		ft := makeFont(v.size)
		text(b.DC, rect(12, v.y, 860, 40), v.value, 0, ft, 4|32)
		call(deleteObj, ft)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	r := runOCR(ctx, bitmapImage(b), "en")
	if r.err != nil {
		t.Fatal(r.err)
	}
	var found bool
	for _, w := range r.words {
		if strings.Contains(strings.ToLower(w.Text), "small") && w.Y >= 50 && w.Y < 95 {
			found = true
		}
	}
	if !found {
		t.Fatalf("small text missing or incorrect coordinates: %+v", r.words)
	}
}

// Reuse the exact user screenshot on Windows to check actual OCR, not just layout.
func TestWindowsOCRUserSample(t *testing.T) {
	path := os.Getenv("SNIPDESK_OCR_SAMPLE")
	if os.Getenv("SNIPDESK_TEST_OCR") != "1" || path == "" {
		t.Skip("requires Windows OCR and exact sample screenshot")
	}
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	src, e := png.Decode(f)
	if e != nil {
		t.Fatal(e)
	}
	im := image.NewNRGBA(src.Bounds())
	draw.Draw(im, im.Bounds(), src, src.Bounds().Min, draw.Src)
	if im.Bounds().Dx() != 1740 || im.Bounds().Dy() != 1349 {
		t.Fatal("unexpected sample dimensions")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	start := time.Now()
	r := runOCR(ctx, im, "zh")
	if r.err != nil {
		t.Fatal(r.err)
	}
	cells := []struct {
		box  image.Rectangle
		want string
	}{
		{image.Rect(1190, 397, 1248, 427), "较差"}, {image.Rect(761, 454, 819, 484), "一般"}, {image.Rect(1190, 512, 1270, 542), "更适合"}, {image.Rect(1190, 627, 1248, 657), "支持"}, {image.Rect(1190, 685, 1248, 715), "较高"},
	}
	correct := 0
	for _, c := range cells {
		var got strings.Builder
		for _, w := range r.words {
			if image.Pt(int(w.X+w.W/2), int(w.Y+w.H/2)).In(c.box) {
				got.WriteString(w.Text)
			}
		}
		if ocrCompact(got.String()) == ocrCompact(c.want) {
			correct++
		} else {
			t.Errorf("cell %v: expected %q, got %q", c.box, c.want, got.String())
		}
	}
	t.Logf("correct previously omitted cells: %d/5, elapsed %v, partial=%v, suspected gaps=%d", correct, time.Since(start), r.partial, r.uncovered)
}
