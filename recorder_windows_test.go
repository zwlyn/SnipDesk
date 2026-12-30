package main

import (
	"bytes"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestWindowsRecorderPlacement(t *testing.T) {
	work := rect(-1920, 0, 1920, 1080)
	r := rect(-1500, 120, 500, 400)
	p, ok := recPlace(r, work, 430, 180)
	if !ok || rectOverlap(r, p) || p.L < work.L || p.R > work.R || p.B > work.B {
		t.Fatal(p, ok)
	}
	_, ok = recPlace(work, work, 430, 180)
	if ok {
		t.Fatal("full screen requires hiding controls")
	}
}

// Opt-in real desktop capture; deletes the temporary MP4, does not upload it.
func TestWindowsRecorderSmoke(t *testing.T) {
	if os.Getenv("SNIPDESK_TEST_RECORDING") != "1" {
		t.Skip("opt-in interactive desktop test")
	}
	if call(getMetric, 78) < 128 || call(getMetric, 79) < 128 {
		t.Skip("no desktop")
	}
	x, y := int(int32(call(getMetric, 76))), int(int32(call(getMetric, 77)))
	j := &recJob{region: rect(x, y, 128, 128), width: 64, height: 64, fps: 10, cursor: false, result: make(chan recResult, 1)}
	go runRecJob(j)
	time.Sleep(850 * time.Millisecond)
	j.paused.Store(true)
	time.Sleep(500 * time.Millisecond)
	j.paused.Store(false)
	time.Sleep(500 * time.Millisecond)
	j.stop.Store(true)
	select {
	case r := <-j.result:
		if r.dir != "" {
			defer os.RemoveAll(r.dir)
		}
		if r.err != nil {
			t.Fatal(r.err)
		}
		data, e := os.ReadFile(r.path)
		if e != nil || len(data) < 16 || string(data[4:8]) != "ftyp" || !bytes.Contains(data, []byte("moov")) {
			t.Fatal("invalid MP4", e)
		}

		if r.duration > 1500*time.Millisecond || r.duration < 500*time.Millisecond {
			t.Fatal("pause timing", r.duration)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("recording did not stop")
	}
}

// Verify a fixed annotation snapshot overlays fresh pixels without referencing
// the current UI selection. In particular, mosaic must recompute per frame.
func TestWindowsRecorderLiveAnnotations(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	selection := rect(120, 70, 240, 160)
	oldSel := sel
	defer func() { sel = oldSel }()
	sel = Rect{} // the renderer must not use mutable UI selection
	spec := defaultWatermark()
	spec.Style, spec.Color, spec.Opacity, spec.Size, spec.Position = 0, 1, 100, 20, 8
	src := []Shape{
		{Kind: "rect", Pts: []Point{{130, 80}, {150, 100}}, C: red, Width: 2, Filled: true},
		{Kind: "mosaic", Pts: []Point{{160, 80}, {200, 120}}, Width: 2, MosaicBlock: 10},
		{Kind: "text", Pts: []Point{{130, 135}}, Text: "TEST", TextLines: []string{"TEST"}, FontSize: 18, TextWidth: 85, TextHeight: 35, TextLineHeight: 22, C: red},
		{Kind: "watermark", Text: "WM", Watermark: spec},
	}
	snapshot := cloneShapes(src)
	src[0].Pts[0].X = 999
	src[2].TextLines[0] = "CHANGED"
	if snapshot[0].Pts[0].X != 130 || snapshot[2].TextLines[0] != "TEST" {
		t.Fatal("snapshot aliases editor")
	}
	b := newBitmap(selection.w(), selection.h())
	if b == nil {
		t.Fatal("bitmap")
	}
	defer b.free()
	for _, base := range []byte{20, 140} {
		for y := 0; y < b.H; y++ {
			for x := 0; x < b.W; x++ {
				k := (y*b.W + x) * 4
				b.Data[k], b.Data[k+1], b.Data[k+2], b.Data[k+3] = base+byte(x%10)*8, base, base, 255
			}
		}
		recDrawAnnotations(b, snapshot, selection)
		call(gdiFlush)
		pix := func(x, y int) []byte { k := (y*b.W + x) * 4; return b.Data[k : k+3] }
		if p := pix(18, 18); p[2] < 200 || p[1] > 90 || p[0] > 90 {
			t.Fatal("fixed annotation missing", p)
		}
		if p := pix(0, 0); p[0] != base || p[1] != base || p[2] != base {
			t.Fatal("live background replaced", p)
		}
		if p := pix(40, 10); p[0] != base+36 {
			t.Fatal("mosaic did not use new frame", p)
		}
		if !reflect.DeepEqual(pix(40, 10), pix(49, 19)) {
			t.Fatal("mosaic block inconsistent")
		}
		textPixels, wmPixels := 0, 0
		for y := 65; y < 100; y++ {
			for x := 10; x < 95; x++ {
				p := pix(x, y)
				if p[2] > 180 && p[0] < 80 {
					textPixels++
				}
			}
		}
		for y := 115; y < 160; y++ {
			for x := 150; x < 240; x++ {
				p := pix(x, y)
				if p[0] < base && p[1] < base && p[2] < base {
					wmPixels++
				}
			}
		}
		if textPixels == 0 || wmPixels == 0 {
			t.Fatal("text or watermark missing", textPixels, wmPixels)
		}
	}
}

// Test the common completion/cancellation path without capturing the desktop.
func TestWindowsRecorderRestoresOriginalEditor(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	oldOverlay, oldSuspended, oldOriginal, oldSel, oldShapes, oldUndo, oldRedo, oldMode, oldRec, oldMain := overlay, recSuspendedOverlay, original, sel, shapes, undoHistory, redoHistory, mode, rec, mainH
	oldHoverX, oldHoverY, oldHoverTool := hoverX, hoverY, hoverTool
	defer func() {
		overlay, recSuspendedOverlay, original, sel, shapes, undoHistory, redoHistory, mode, rec, mainH = oldOverlay, oldSuspended, oldOriginal, oldSel, oldShapes, oldUndo, oldRedo, oldMode, oldRec, oldMain
		hoverX, hoverY, hoverTool = oldHoverX, oldHoverY, oldHoverTool
	}()
	module := call(getModule, 0)
	h := call(createWindow, 0, str("STATIC"), str("capture test"), WS_POPUP, 0, 0, 160, 100, 0, 0, module, 0)
	panel := call(createWindow, 0, str("STATIC"), str("record test"), WS_POPUP, 0, 0, 100, 80, 0, 0, module, 0)
	if h == 0 || panel == 0 {
		t.Fatal("test windows")
	}
	defer call(destroyWindow, h)
	defer call(destroyWindow, panel)
	b := newBitmap(160, 100)
	if b == nil {
		t.Fatal("bitmap")
	}
	defer b.free()
	overlay, recSuspendedOverlay, original = h, h, b
	mainH = 0
	sel = rect(5, 8, 100, 80)
	shapes = []Shape{{Kind: "line", Pts: []Point{{10, 20}, {50, 60}}, Width: 5}}
	undoHistory = [][]Shape{nil}
	redoHistory = [][]Shape{cloneShapes(shapes)}
	mode = "line"
	a := &recUI{h: panel, returnOverlay: h, state: 4}
	rec = a
	overlayProc(h, WM_CLOSE, 0, 0) // suspended capture must not close
	recClose(a)
	if rec != nil || recSuspendedOverlay != 0 || overlay != h || original != b || sel != rect(5, 8, 100, 80) || len(shapes) != 1 || shapes[0].Width != 5 || len(undoHistory) != 1 || len(redoHistory) != 1 || mode != "line" || call(isVisible, h) == 0 {
		t.Fatal("editor not restored intact")
	}
}
