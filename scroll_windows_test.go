package main

import (
	"runtime"
	"testing"
)

func TestWindowsScrollWriteBack(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	d := newBitmap(40, 250)
	s := newBitmap(20, 30)
	if d == nil || s == nil {
		d.free()
		s.free()
		t.Fatal("allocation")
	}
	defer d.free()
	defer s.free()
	fill(d.DC, rect(0, 0, d.W, d.H), color(20, 30, 40))
	fill(s.DC, rect(0, 0, s.W, s.H), color(120, 150, 180))
	call(gdiFlush)
	if !scrollWriteBack(d, s, 8, 150) {
		t.Fatal("writeback")
	}
	for y := 0; y < d.H; y++ {
		for x := 0; x < d.W; x++ {
			j := (y*d.W + x) * 4
			want := []byte{40, 30, 20}
			if x >= 8 && x < 28 && y >= 150 && y < 180 {
				want = []byte{180, 150, 120}
			}
			for k, v := range want {
				if d.Data[j+k] != v {
					t.Fatalf("outside region changed or patch wrong at %d %d", x, y)
				}
			}
		}
	}
	if scrollWriteBack(d, s, 30, 240) {
		t.Fatal("out-of-bounds accepted")
	}
}
func TestWindowsScrollPreviewNativeSize(t *testing.T) {
	a := &scrollUI{result: &Bitmap{W: 1740, H: 20000}, panelW: 900, panelH: 800}
	w, h, v := scrollViewSize(a)
	if w != 872 || h != 20000*872/1740 || v != 708 {
		t.Fatal(w, h, v)
	}
	a.zoom = true
	w, h, v = scrollViewSize(a)
	if w != 1740 || h != 20000 || v != 708 {
		t.Fatal(w, h, v)
	}
}

// Native regression: same viewport, document-coordinate annotation and undo
// snapshots move together, and exports retain the full original pixel extent.
func TestWindowsInlineLongDocumentCoordinates(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	oldOriginal, oldSel, oldShapes, oldUndo, oldRedo, oldOverlay, oldLong := original, sel, shapes, undoHistory, redoHistory, overlay, longShot
	defer func() {
		original, sel, shapes, undoHistory, redoHistory, overlay, longShot = oldOriginal, oldSel, oldShapes, oldUndo, oldRedo, oldOverlay, oldLong
		resetObject()
	}()
	original = newBitmap(100, 100)
	b := newBitmap(40, 250)
	if original == nil || b == nil {
		original.free()
		b.free()
		t.Fatal("allocation")
	}
	defer original.free()
	defer b.free()
	fill(b.DC, rect(0, 0, 40, 250), color(30, 60, 90))
	call(gdiFlush)
	sel = rect(10, 10, 40, 60)
	overlay = 123
	a := &scrollUI{owner: overlay, result: b, finished: true}
	longShot = a
	shapes = []Shape{{Kind: "rect", Pts: []Point{{20, 20}, {35, 35}}, Width: 2, C: color(220, 0, 0)}}
	undoHistory = [][]Shape{cloneShapes(shapes)}
	redoHistory = [][]Shape{cloneShapes(shapes)}
	if !inlineLongLoad(a, 120) {
		t.Fatal("viewport load")
	}
	if shapes[0].Pts[0].Y != -100 || undoHistory[0][0].Pts[0].Y != -100 || redoHistory[0][0].Pts[0].Y != -100 {
		t.Fatal("coordinate drift")
	}
	out := inlineLongBitmap(a)
	if out == nil {
		t.Fatal("export")
	}
	defer out.free()
	if out.W != 40 || out.H != 250 {
		t.Fatal("cropped export")
	}
	if !inlineLongLoad(a, 0) || shapes[0].Pts[0].Y != 20 || undoHistory[0][0].Pts[0].Y != 20 {
		t.Fatal("roundtrip")
	}
}

func TestWindowsScrollManualControls(t *testing.T) {
	a := &scrollUI{panelW: 300, panelH: 96}
	rs := scrollButtons(a)
	if len(rs) != 2 || rs[0].R >= rs[1].L {
		t.Fatal(rs)
	}
	// In manual mode intermediate changed frames are processed without a stable pair.
	f := scrollFixture(180, 640)
	a.doc = newScrollDocument(scrollViewport(f, 0, 200))
	for _, n := range []int{100, 270, 440} {
		scrollAcceptSample(a, scrollViewport(f, n, 200))
	}
	if a.doc.h != 640 || a.doc.count != 4 {
		t.Fatal(a.doc.h, a.doc.count, a.status)
	}
}

func TestWindowsScrollBidirectionalUI(t *testing.T) {
	f := scrollFixture(180, 720)
	a := &scrollUI{panelW: 300, panelH: 96, doc: newScrollDocument(scrollViewport(f, 260, 200))}
	for _, n := range []int{100, 0, 160, 320, 480, 520, 370} {
		scrollAcceptSample(a, scrollViewport(f, n, 200))
	}
	if a.doc.h != 720 || a.doc.origin != 260 || a.doc.pos != 370 || !a.unmatchedSince.IsZero() || a.failedSample.valid() {
		t.Fatal(a.doc.h, a.doc.origin, a.doc.pos, a.status)
	}
}
