package main

import (
	"runtime"
	"testing"
)

func TestWindowsPinNativeCoordinates(t *testing.T) {
	s := Shape{Kind: "rect", Pts: []Point{{150, 120}, {250, 170}}, Width: 2}
	out := nativePinShape(s, rect(100, 100, 200, 100), 400, 200)
	if out.Pts[0] != (Point{100, 40}) || out.Pts[1] != (Point{300, 140}) || out.Width != 4 {
		t.Fatal(out)
	}
	if s.Pts[0] != (Point{150, 120}) {
		t.Fatal("source mutated")
	}
}
func TestWindowsPinEditOriginalResolution(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	b := newBitmap(120, 80)
	if b == nil {
		t.Fatal("bitmap")
	}
	defer b.free()
	fill(b.DC, rect(0, 0, 120, 80), white)
	oldSel, oldShapes := sel, shapes
	defer func() { sel = oldSel; shapes = oldShapes }()
	sel = rect(10, 10, 60, 40)
	shapes = []Shape{{Kind: "rect", Pts: []Point{{20, 20}, {40, 35}}, C: red, Filled: true, Width: 2}}
	p := &Pin{B: b, W: 60, H: 40}
	out := pinEditedBitmap(p)
	if out == nil {
		t.Fatal("render")
	}
	defer out.free()
	if out.W != 120 || out.H != 80 || p.B != b || sel != rect(10, 10, 60, 40) {
		t.Fatal("original changed")
	}
	idx := (30*120 + 30) * 4
	if out.Data[idx+2] < 200 || out.Data[idx+1] > 20 {
		t.Fatal("scaled edit not rendered")
	}
}
func TestWindowsRedactionModeSelection(t *testing.T) {
	oldBlur, oldOval, oldBrush := redactBlur, redactOval, mosaicBrushMode
	defer func() { redactBlur, redactOval, mosaicBrushMode = oldBlur, oldOval, oldBrush }()
	for _, q := range []struct {
		blur, brush, oval bool
		kind              string
	}{{false, true, false, "mosaic_brush"}, {true, true, false, "blur_brush"}, {true, false, true, "blur"}, {false, false, true, "mosaic"}} {
		redactBlur, mosaicBrushMode, redactOval = q.blur, q.brush, q.oval
		s := Shape{Kind: "mosaic", Pts: []Point{{0, 0}, {20, 20}}}
		configureRedaction(&s)
		if s.Kind != q.kind || s.RedactEllipse != (q.oval && !q.brush) {
			t.Fatal(s)
		}
	}
}
