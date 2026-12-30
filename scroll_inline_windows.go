package main

import (
	"fmt"
)

// The stitched image replaces the viewport of the SAME screenshot HWND. Shapes
// and their undo snapshots remain in document coordinates relative to the current
// viewport; scrolling translates every snapshot by the same amount, never bakes it.
func inlineLong() *scrollUI {
	a := longShot
	if a != nil && a.finished && a.owner != 0 && a.owner == overlay && a.result != nil {
		return a
	}
	return nil
}
func inlineLongLoad(a *scrollUI, y int) bool {
	if a == nil || a.result == nil || original == nil {
		return false
	}
	y = clamp(y, 0, max(0, a.result.H-sel.h()))
	if call(bitBlt, original.DC, i(int(sel.L)), i(int(sel.T)), i(sel.w()), i(sel.h()), a.result.DC, 0, i(y), SRCCOPY) == 0 {
		return false
	}
	call(gdiFlush)
	delta := int32(a.viewY - y)
	shiftShapes(shapes, 0, delta)
	for _, s := range undoHistory {
		shiftShapes(s, 0, delta)
	}
	for _, s := range redoHistory {
		shiftShapes(s, 0, delta)
	}
	a.viewY = y
	resetObject()
	revision++
	return true
}
func inlineLongNavigate(y int) {
	a := inlineLong()
	if a == nil || drag != 0 || wmH != 0 || saving {
		return
	}
	commitText()
	finishPolyline()
	if mode == "ocr" {
		stopOCR()
		mode = "move"
	}
	if inlineLongLoad(a, y) {
		refresh()
	}
}
func inlineLongTrack() Rect {
	if a := inlineLong(); a != nil && a.result.H > sel.h() {
		return rect(int(sel.R)-ui(7), int(sel.T)+2, ui(7), max(1, sel.h()-4))
	}
	return Rect{}
}
func inlineLongDraw(dc uintptr) {
	a := inlineLong()
	if a == nil {
		return
	}
	r := inlineLongTrack()
	if r.w() > 0 {
		fill(dc, r, color(228, 233, 240))
		h := min(r.h(), max(ui(18), r.h()*sel.h()/a.result.H))
		y := int(r.T) + (r.h()-h)*a.viewY/max(1, a.result.H-sel.h())
		fill(dc, rect(int(r.L)+1, y, max(1, r.w()-2), h), prefAccent)
	}
	// Same selection-size badge, with total dimensions and current offset.
	y := int(sel.T) - 27
	if y < 0 {
		y = int(sel.T) + 4
	}
	r = rect(clamp(int(sel.L), 0, max(0, sw-310)), y, min(310, sw), 24)
	prefRound(dc, r, prefInk, prefInk, max(4, ui(6)))
	text(dc, r, fmt.Sprintf("长图 %d × %d · %d%% · 滚轮 / Shift+滚轮", a.result.W, a.result.H, 100*a.viewY/max(1, a.result.H-sel.h())), white, smallFont, 1|4|32)
}
func inlineLongClick(x, y int) bool {
	a := inlineLong()
	if a == nil {
		return false
	}
	r := inlineLongTrack()
	if !r.has(x, y) {
		return false
	}
	inlineLongNavigate((y - int(r.T)) * max(0, a.result.H-sel.h()) / max(1, r.h()-1))
	return true
}
func inlineLongBitmap(a *scrollUI) *Bitmap {
	b := a.result.clone()
	if b == nil {
		return nil
	}
	bounds := rect(int(sel.L), int(sel.T)-a.viewY, b.W, b.H)
	for _, s := range shapes {
		if s.Kind != "watermark" {
			drawShapeInSelection(b.DC, s, int(bounds.L), int(bounds.T), bounds)
		}
	}
	drawWatermarkLayer(b.DC, shapes, rect(0, 0, b.W, b.H))
	call(gdiFlush)
	return b
}
func inlineLongWatermark(dc uintptr) {
	a := inlineLong()
	if a == nil {
		return
	}
	s, ok := watermarkFrom(shapes)
	if !ok || s.Text == "" {
		return
	}
	bounds := rect(0, 0, a.result.W, a.result.H)
	b := makeWatermarkTile(a.result.DC, bounds, s, watermarkInk(a.result.DC, bounds, s.Watermark))
	if b == nil {
		return
	}
	defer b.free()
	st := call(saveDC, dc)
	if st == 0 {
		return
	}
	defer call(restoreDC, dc, i(-1))
	call(clipRect, dc, 0, 0, i(sel.w()), i(sel.h()))
	for _, pt := range watermarkPositions(bounds.w(), bounds.h(), b.W, b.H, normalizedWatermark(s.Watermark)) {
		y := pt.Y - a.viewY
		if y+b.H <= 0 || y >= sel.h() {
			continue
		}
		call(alphaBlend, dc, i(pt.X), i(y), i(b.W), i(b.H), b.DC, 0, 0, i(b.W), i(b.H), 0x01ff0000)
	}
	call(gdiFlush)
}
