package main

import "testing"

// Native DIB verification; these tests must run on Windows, not just compile.
func TestWindowsVectorUIRendering(t *testing.T) {
	b := newBitmap(96, 96)
	if b == nil {
		t.Fatal("DIB allocation")
	}
	defer b.free()
	fill(b.DC, rect(0, 0, 96, 96), white)
	if !drawUIVector(b.DC, "mic", 8, 8, 36, color(30, 80, 170)) {
		t.Fatal("AlphaBlend")
	}
	call(gdiFlush)
	changed, soft := 0, 0
	for y := 8; y < 44; y++ {
		for x := 8; x < 44; x++ {
			i := (y*b.W + x) * 4
			v := b.Data[i+2]
			if v < 255 {
				changed++
			}
			if v > 30 && v < 255 {
				soft++
			}
		}
	}
	if changed < 20 || soft < 10 {
		t.Fatal(changed, soft)
	}
	if b.Data[0] != 255 || b.Data[1] != 255 || b.Data[2] != 255 {
		t.Fatal("background changed")
	}
}
func TestWindowsSmoothUIRoundedCorners(t *testing.T) {
	b := newBitmap(96, 96)
	if b == nil {
		t.Fatal("DIB allocation")
	}
	defer b.free()
	fill(b.DC, rect(0, 0, 96, 96), white)
	if !smoothUIRound(b.DC, rect(10, 10, 76, 50), color(30, 80, 170), color(30, 80, 170), 18) {
		t.Fatal("GDI+ UI path")
	}
	call(gdiFlush)
	i := (35*b.W + 48) * 4
	if b.Data[i+2] > 40 {
		t.Fatal("center not filled")
	}
	i = (10*b.W + 10) * 4
	if b.Data[i+2] < 220 {
		t.Fatal("corner not rounded")
	}
}
func TestWindowsScrollTwoControlsAtDPI(t *testing.T) {
	for _, percent := range []int{100, 125, 150, 175, 200, 250} {
		for _, h := range []int{72, 96, 158} {
			a := &scrollUI{panelW: scaledUI(338, percent), panelH: scaledUI(h, percent), percent: percent}
			r := scrollButtons(a)
			if len(r) != 2 || r[0].R >= r[1].L || r[0].T < 0 || int(r[1].R) > a.panelW || int(r[1].B) > a.panelH {
				t.Fatal(percent, h, r)
			}
		}
	}
}
