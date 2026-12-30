package main

import (
	"runtime"
	"testing"
	"time"
	"unsafe"
)

func TestWindowsGDIAndCaptureLatency(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dpi := p(u, "SetThreadDpiAwarenessContext")
	if dpi.Find() == nil {
		old := call(dpi, i(-4))
		if old != 0 {
			defer call(dpi, old)
		}
	}
	w, h := int(call(getMetric, 78)), int(call(getMetric, 79))
	if w < 1 || h < 1 {
		t.Skip("No interactive desktop")
	}
	x, y := int(int32(call(getMetric, 76))), int(int32(call(getMetric, 77)))
	dc := call(getDC, 0)
	if dc == 0 {
		t.Skip("Desktop DC unavailable")
	}
	defer call(releaseDC, 0, dc)
	start := time.Now()
	b := newBitmap(w, h)
	if b == nil {
		t.Fatal("DIB allocation failed")
	}
	defer b.free()
	if call(bitBlt, b.DC, 0, 0, i(w), i(h), dc, i(x), i(y), SRCCOPY|CAPTUREBLT) == 0 {
		t.Fatal("Desktop BitBlt failed")
	}
	call(gdiFlush)
	t.Logf("desktop=%dx%d origin=(%d,%d) capture+allocation=%v", w, h, x, y, time.Since(start))
	// GDI drawing and crop output: use a known solid color, never save desktop pixels.
	c := newBitmap(64, 64)
	if c == nil {
		t.Fatal("test bitmap allocation failed")
	}
	defer c.free()
	fill(c.DC, rect(0, 0, 64, 64), color(10, 20, 30))
	call(gdiFlush)
	if c.Data[0] != 30 || c.Data[1] != 20 || c.Data[2] != 10 {
		t.Fatal("unexpected pixel layout")
	}
	var pt Point
	if call(getCursorPos, uintptr(unsafe.Pointer(&pt))) == 0 {
		t.Fatal("cursor position unavailable")
	}
	t.Logf("cursor=(%d,%d)", pt.X, pt.Y)
}

func TestWindowsRotatedTextCoordinate(t *testing.T) {
	s := Shape{Kind: "text", Pts: []Point{{100, 100}}, TextWidth: 200, TextHeight: 80, TextAngle: 90}
	x, y := unrotateText(s, 220, 110)
	if x != 170 || y != 120 {
		t.Fatalf("inverse coordinates: %d,%d", x, y)
	}
	// The middle of the rotated text stays inside the box.
	if textHit(s, 200, 140) != 1 {
		t.Fatal("rotated body hit failed")
	}
}

// Exercise the real EDIT child and the application's text state on Windows.
// The parent is hidden: no desktop pixels or user files are needed.
func TestWindowsClickTextAutoGrowAndReedit(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	inst = call(getModule, 0)
	overlay = call(createWindow, 0, str("STATIC"), str("SnipDesk test"), 0x80000000, 0, 0, 800, 600, 0, 0, inst, 0)
	if overlay == 0 {
		t.Fatal("test parent creation failed")
	}
	defer func() {
		closeEdit()
		call(destroyWindow, overlay)
		overlay = 0
		active = nil
		editing = false
		shapes = nil
		clearHistory()
	}()
	sw, screenH = 800, 600
	sel = rect(0, 0, 800, 600)
	mode = "text"
	textSize = 24
	startTextAt(40, 40)
	if !editing || active == nil || editH == 0 {
		t.Fatal("click did not create editor")
	}
	w, h := active.TextWidth, active.TextHeight
	call(sendMessage, editH, 0x000c, 0, str("A wider text box 中文文字"))
	readEditor()
	if active.TextWidth <= w {
		t.Fatalf("did not grow: %d <= %d", active.TextWidth, w)
	}
	call(sendMessage, editH, 0x000c, 0, str("A wider text box 中文文字\r\nsecond line\r\nthird line"))
	readEditor()
	if active.TextHeight <= h || len(active.TextLines) < 3 {
		t.Fatalf("multiline: height=%d lines=%d", active.TextHeight, len(active.TextLines))
	}
	commitText()
	if len(shapes) != 1 || editing {
		t.Fatal("focus commit did not retain annotation")
	}
	startTextBox(textBox(shapes[0]), 0)
	if !editing || active == nil {
		t.Fatal("reopen failed")
	}
	n := len(undoHistory)
	commitText()
	if len(shapes) != 1 || len(undoHistory) != n {
		t.Fatal("reopen without changes altered undo state")
	}
	startTextBox(textBox(shapes[0]), 0)
	call(sendMessage, editH, 0x000c, 0, str("edited"))
	readEditor()
	commitText()
	if len(shapes) != 1 || shapes[0].Text != "edited" {
		t.Fatal("reedit created duplicate or lost text")
	}
	startTextAt(200, 200)
	commitText()
	if len(shapes) != 1 {
		t.Fatal("empty text persisted")
	}
}

// Exercise the actual mouse message path, not just direct editor creation.
func TestWindowsTextSingleClickSwitchAndNoNativePaint(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	inst = call(getModule, 0)
	overlay = call(createWindow, 0, str("STATIC"), str("SnipDesk click test"), WS_POPUP, 0, 0, 800, 600, 0, 0, inst, 0)
	if overlay == 0 {
		t.Fatal("test parent creation failed")
	}
	defer func() {
		closeEdit()
		call(destroyWindow, overlay)
		overlay = 0
		active = nil
		editing = false
		editingIndex = -1
		shapes = nil
		clearHistory()
	}()
	sw, screenH = 800, 600
	sel = rect(20, 20, 700, 470)
	mode = "text"
	textSize = 24
	drag = 0
	click := func(x, y int) { overlayProc(overlay, WM_LBUTTONDOWN, 0, uintptr(uint16(x))|uintptr(uint16(y))<<16) }
	click(80, 80)
	if !editing || active == nil || editH == 0 || drag != 0 {
		t.Fatal("single mouse-down did not create editor")
	}
	call(sendMessage, editH, 0x000c, 0, str("first"))
	readEditor()
	click(260, 180)
	if len(shapes) != 1 || shapes[0].Text != "first" || !editing || active == nil || active.Text != "" {
		t.Fatal("one click did not commit and open next editor")
	}
	call(sendMessage, editH, 0x000c, 0, str("second longer text"))
	readEditor()
	click(90, 90)
	if len(shapes) != 2 || !editing || active == nil || active.Text != "first" || editingIndex != 0 {
		t.Fatal("one click did not reopen existing text")
	}
	// The input HWND remains clipped to an empty region even after auto resize.
	region := call(p(g, "CreateRectRgn"), 0, 0, 1, 1)
	if region == 0 {
		t.Fatal("region allocation failed")
	}
	defer call(deleteObj, region)
	if call(p(u, "GetWindowRgn"), editH, region) != 1 {
		t.Fatal("input window region is not empty")
	}
	b := newBitmap(64, 64)
	if b == nil {
		t.Fatal("DIB allocation failed")
	}
	defer b.free()
	fill(b.DC, rect(0, 0, 64, 64), color(17, 42, 91))
	call(gdiFlush)
	call(sendMessage, editH, WM_ERASEBKGND, b.DC, 0)
	call(sendMessage, editH, 0x0318, b.DC, 4|8) // PRF_CLIENT|PRF_ERASEBKGND
	call(gdiFlush)
	for j := 0; j < len(b.Data); j += 4 {
		if b.Data[j] != 91 || b.Data[j+1] != 42 || b.Data[j+2] != 17 {
			t.Fatal("native EDIT changed visible pixels")
		}
	}
	commitText()
	if len(shapes) != 2 {
		t.Fatal("reopen duplicated annotation")
	}
	click(420, 280)
	click(540, 320)
	commitText()
	if len(shapes) != 2 {
		t.Fatal("empty click-created editors persisted")
	}
}
