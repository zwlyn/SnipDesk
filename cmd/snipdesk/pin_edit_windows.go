package main

import (
	"math"
	"unsafe"
)

var pinRegionImage, pinRegionBar, pinRegionOptions Rect

func resetPinEditorRegion() {
	pinRegionImage = Rect{}
	pinRegionBar = Rect{}
	pinRegionOptions = Rect{}
}
func updatePinEditorRegion() bool {
	if editingPin == 0 || overlay == 0 {
		return true
	}
	a, b, c := expanded(sel, max(12, ui(12))), expanded(toolbar(), 2), expanded(optionsRect(), 2)
	if optionHeight() == 0 {
		c = Rect{}
	}
	if a == pinRegionImage && b == pinRegionBar && c == pinRegionOptions {
		return true
	}
	r := call(p(g, "CreateRectRgn"), i(int(a.L)), i(int(a.T)), i(int(a.R)), i(int(a.B)))
	if r == 0 {
		return false
	}
	for _, q := range []Rect{b, c} {
		if q.w() < 1 || q.h() < 1 {
			continue
		}
		part := call(p(g, "CreateRectRgn"), i(int(q.L)), i(int(q.T)), i(int(q.R)), i(int(q.B)))
		if part == 0 {
			call(deleteObj, r)
			return false
		}
		ok := call(p(g, "CombineRgn"), r, r, part, 2)
		call(deleteObj, part)
		if ok == 0 {
			call(deleteObj, r)
			return false
		}
	}
	// SetWindowRgn owns r on success; do not delete it thereafter.
	if call(p(u, "SetWindowRgn"), overlay, r, 1) == 0 {
		call(deleteObj, r)
		return false
	}
	pinRegionImage, pinRegionBar, pinRegionOptions = a, b, c
	return true
}
func startPinEdit(h uintptr, pin *Pin) {
	if overlay != 0 || saving || prefH != 0 || pin == nil || pin.B == nil {
		return
	}
	var r Rect
	if call(getWindowRect, h, uintptr(unsafe.Pointer(&r))) == 0 {
		return
	}
	captureStart(false)
	if overlay == 0 {
		return
	}
	// Use the visible pin dimensions, not an unscaled copy of the source.
	w, hg := pin.W, pin.H
	if w > sw || hg > screenH {
		scale := math.Min(float64(sw)/float64(w), float64(screenH)/float64(hg))
		w = max(1, int(float64(w)*scale))
		hg = max(1, int(float64(hg)*scale))
	}
	x, y := pinInner(int(r.L), int(r.T))
	x = clamp(x-screenX, 0, sw-w)
	y = clamp(y-screenY, 0, screenH-hg)
	captureBase = original.clone()
	if captureBase == nil {
		endCapture()
		alert("无法分配贴图编辑缓冲区。")
		return
	}
	call(setStretchMode, original.DC, 4)
	if call(stretchBlt, original.DC, i(x), i(y), i(w), i(hg), pin.B.DC, 0, 0, i(pin.B.W), i(pin.B.H), SRCCOPY) == 0 {
		endCapture()
		return
	}
	sel = rect(x, y, w, hg)
	editingPin = h
	mode = "move"
	resetPinEditorRegion()
	if !updatePinEditorRegion() {
		endCapture()
		alert("无法显示贴图工具条。")
		return
	}
	showCapture()
	call(showWindow, h, 0) // temporarily hide the original HWND behind the editor, never create a second pin
	refresh()
}

// Map display-space edits back to the source image. The original image is not
// downsampled merely because the user has zoomed out on the desktop.
func nativePinShape(s Shape, display Rect, w, h int) Shape {
	s = cloneShapes([]Shape{s})[0]
	sx, sy := float64(w)/float64(display.w()), float64(h)/float64(display.h())
	scale := math.Sqrt(sx * sy)
	scaleInt := func(v int, f float64) int {
		if v == 0 {
			return 0
		}
		return max(1, int(math.Round(float64(v)*f)))
	}
	for j, q := range s.Pts {
		s.Pts[j] = Point{int32(math.Round(float64(q.X-display.L) * sx)), int32(math.Round(float64(q.Y-display.T) * sy))}
	}
	s.Width = scaleInt(s.Width, scale)
	if s.Kind == "watermark" {
		s.Watermark.Size = scaleInt(s.Watermark.Size, scale)
	}
	s.MosaicBlock = scaleInt(s.MosaicBlock, scale)
	s.FontSize = scaleInt(s.FontSize, scale)
	s.TextWidth = scaleInt(s.TextWidth, sx)
	s.TextHeight = scaleInt(s.TextHeight, sy)
	s.TextLineHeight = scaleInt(s.TextLineHeight, sy)
	return s
}
func pinEditedBitmap(pin *Pin) *Bitmap {
	if pin == nil || pin.B == nil {
		return nil
	}
	b := pin.B.clone()
	if b == nil {
		return nil
	}
	old := sel
	sel = rect(0, 0, b.W, b.H)
	defer func() { sel = old }()
	native := make([]Shape, 0, len(shapes))
	for _, s := range shapes {
		n := nativePinShape(s, old, b.W, b.H)
		if n.Kind != "watermark" {
			drawShape(b.DC, n, 0, 0)
		}
		native = append(native, n)
	}
	drawWatermarkLayer(b.DC, native, sel)
	call(gdiFlush)
	return b
}
func finishPinEdit(action string) {
	h := editingPin
	pin := pins[h]
	if pin == nil {
		endCapture()
		return
	}
	b := pinEditedBitmap(pin)
	if b == nil {
		return
	}
	if scrollCommitEdit(h, b, action) {
		return
	}
	// All paths update the existing HWND. No call to newPin or remember here.
	ok := true
	switch action {
	case "copy":
		ok = clipboard(b)
	case "save":
		call(showWindow, overlay, 0)
		ok = savePNG(b)
	case "quick":
		ok = quickSave(b)
	}
	if !ok {
		b.free()
		if action == "save" && overlay != 0 {
			showCapture()
		}
		if action == "copy" {
			alert("剪贴板正忙，标注已保留。")
			call(setForeground, overlay)
		}
		return
	}
	if len(shapes) > 0 {
		pin.GrayOriginal.free()
		pin.GrayOriginal = nil
		pin.B.free()
		pin.B = b
	} else {
		b.free()
	}
	endCapture()
}
