package main

import (
	"runtime"
	"testing"
)

func TestWindowsSmoothStrokeEdgesAndOffsets(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer closeSmoothGraphics()
	for _, kind := range []string{"line", "arrow", "ellipse", "rect", "free", "polyline", "marker"} {
		t.Run(kind, func(t *testing.T) {
			a, b := newBitmap(120, 100), newBitmap(160, 140)
			if a == nil || b == nil {
				a.free()
				b.free()
				t.Fatal("DIB allocation")
			}
			defer a.free()
			defer b.free()
			fill(a.DC, rect(0, 0, a.W, a.H), white)
			fill(b.DC, rect(0, 0, b.W, b.H), white)
			s := Shape{Kind: kind, Pts: []Point{{20, 25}, {90, 66}}, Width: 3, C: color(255, 0, 0)}
			if kind == "free" || kind == "polyline" || kind == "marker" {
				s.Pts = []Point{{20, 25}, {37, 52}, {90, 66}}
			}
			if !drawSmoothShape(a.DC, s, 0, 0) {
				t.Fatal("GDI+ renderer failed")
			}
			for j := range s.Pts {
				s.Pts[j].X += 10
				s.Pts[j].Y += 12
			}
			if !drawSmoothShape(b.DC, s, 0, 0) {
				t.Fatal("GDI+ shifted render failed")
			}
			call(gdiFlush)
			mixed, changed := 0, 0
			for y := 0; y < a.H; y++ {
				for x := 0; x < a.W; x++ {
					j, k := (y*a.W+x)*4, ((y+12)*b.W+x+10)*4
					v := a.Data[j+1]
					if v < 255 {
						changed++
					}
					if v > 0 && v < 255 {
						mixed++
					}
					// Ignore reserved alpha; screenshot output is opaque.
					for c := 0; c < 3; c++ {
						if a.Data[j+c] != b.Data[k+c] {
							t.Fatalf("shifted rendering differs at %d,%d", x, y)
						}
					}
				}
			}
			if changed == 0 || (kind != "rect" && mixed == 0) {
				t.Fatalf("no changed or blended pixels: %d %d", changed, mixed)
			}
		})
	}
}
func TestWindowsSmoothStrokeClipping(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer closeSmoothGraphics()
	b := newBitmap(80, 60)
	if b == nil {
		t.Fatal("DIB allocation")
	}
	defer b.free()
	fill(b.DC, rect(0, 0, b.W, b.H), white)
	call(saveDC, b.DC)
	defer call(restoreDC, b.DC, i(-1))
	call(clipRect, b.DC, 20, 10, 50, 50)
	s := Shape{Kind: "line", Pts: []Point{{1, 21}, {78, 34}}, Width: 5, C: color(255, 0, 0)}
	if !drawSmoothShape(b.DC, s, 0, 0) {
		t.Fatal("GDI+ renderer failed")
	}
	call(gdiFlush)
	changed := 0
	for y := 0; y < b.H; y++ {
		for x := 0; x < b.W; x++ {
			j := (y*b.W + x) * 4
			if b.Data[j+1] != 255 {
				if x < 20 || x >= 50 || y < 10 || y >= 50 {
					t.Fatalf("outside clip at %d,%d", x, y)
				}
				changed++
			}
		}
	}
	if changed == 0 {
		t.Fatal("no clipped stroke")
	}
}
