package main

import (
	"fmt"
	"unsafe"
)

var pickerRGB, capturePickerAlt bool
var pinLens, pinLensOwner uintptr
var pinLensX, pinLensY int
var pinLensArmed, pinLensCopied bool
var pinLensBuffer *Bitmap
var capturePickerApplied bool

const pinLensTimer = 74

func keyHeld(v uintptr) bool  { return call(getKeyState, v)&0x8000 != 0 }
func freshKey(l uintptr) bool { return l&(1<<30) == 0 }
func cursorCapturePoint() (int, int, bool) {
	var q Point
	if call(getCursorPos, uintptr(unsafe.Pointer(&q))) == 0 {
		return 0, 0, false
	}
	x, y := int(q.X)-screenX, int(q.Y)-screenY
	return x, y, original != nil && x >= 0 && y >= 0 && x < sw && y < screenH
}
func bitmapSample(b *Bitmap, x, y int) (pickedColor, bool) {
	if b == nil {
		return pickedColor{}, false
	}
	call(gdiFlush)
	return sampleBGRA(b.Data, b.W, b.H, x, y)
}
func captureLensVisible() bool {
	if inlineLong() != nil && !capturePickerAlt {
		return false
	}
	if wmH != 0 {
		return false
	}
	if editingPin != 0 {
		return false
	} // pin editor is clipped to image and toolbar; ordinary pin Alt picker remains available
	if editing || mode == "ocr" || (drag != 0 && drag != 1 && drag < 16) {
		return false
	}
	blocked := valid() && drag == 0 && (toolbar().has(hoverX, hoverY) || optionsRect().has(hoverX, hoverY))
	if blocked {
		return false
	}
	return capturePickerAlt || pickerIdleVisible(settings.Loupe, valid(), sel.has(hoverX, hoverY), mode == "move", selectedObject >= 0, drag)
}
func paintPicker(dc uintptr, r Rect, b *Bitmap, x, y int, copied bool) {
	c, ok := bitmapSample(b, x, y)
	if !ok {
		return
	}
	px, py := int(r.L), int(r.T)
	fill(dc, r, color(29, 39, 52))
	gx, gy := px+(pickerWidth-pickerCells*pickerCell)/2, py+6
	fill(dc, rect(gx, gy, pickerCells*pickerCell, pickerCells*pickerCell), color(78, 82, 88))
	sx, nx, dx := pickerAxis(x, b.W)
	sy, ny, dy := pickerAxis(y, b.H)
	call(setStretchMode, dc, 3)
	if nx > 0 && ny > 0 {
		call(stretchBlt, dc, i(gx+dx*pickerCell), i(gy+dy*pickerCell), i(nx*pickerCell), i(ny*pickerCell), b.DC, i(sx), i(sy), i(nx), i(ny), SRCCOPY)
	}
	cx, cy := gx+pickerCells/2*pickerCell, gy+pickerCells/2*pickerCell
	// Thin, contrasting crosshair guides stop before the central sample.
	for _, q := range []Rect{rect(gx, cy+pickerCell/2, cx-gx, 1), rect(cx+pickerCell, cy+pickerCell/2, gx+pickerCells*pickerCell-cx-pickerCell, 1), rect(cx+pickerCell/2, gy, 1, cy-gy), rect(cx+pickerCell/2, cy+pickerCell, 1, gy+pickerCells*pickerCell-cy-pickerCell)} {
		fill(dc, q, color(90, 170, 255))
	}
	outline(dc, rect(cx-1, cy-1, pickerCell+2, pickerCell+2), 0, 1, false)
	outline(dc, rect(cx, cy, pickerCell, pickerCell), white, 1, false)
	// Place the swatch next to the value, not over the magnified pixels.
	prefRound(dc, rect(px+8, py+117, 20, 20), color(c.R, c.G, c.B), white, 4)
	text(dc, rect(px+33, py+116, pickerWidth-39, 22), c.value(pickerRGB), white, smallFont, 4|32)
	sx0, sy0 := x, y
	if b == original {
		sx0 += screenX
		sy0 += screenY
	}
	text(dc, rect(px+3, py+138, pickerWidth-6, 15), fmt.Sprintf("(%d, %d)", sx0, sy0), color(186, 195, 207), smallFont, 1|4|32)
	hint := "C 复制 · Shift 切换"
	if b == original && valid() && pickerBrushMode(mode) {
		hint = "Alt+C 应用到画笔"
	}
	if copied {
		hint = "已复制颜色"
	}
	if b == original && capturePickerApplied {
		hint = "已应用到画笔"
	}
	if settings.PickerHints || copied || (b == original && capturePickerApplied) {
		text(dc, rect(px+2, py+153, pickerWidth-4, 18), hint, color(205, 213, 223), smallFont, 1|4|32)
	}
	outline(dc, r, color(82, 96, 114), 1, false)
}
func captureColor(apply bool) {
	x, y, ok := cursorCapturePoint()
	if !ok {
		return
	}
	c, ok := bitmapSample(original, x, y)
	if !ok {
		return
	}
	if apply {
		old := loupeBounds(hoverX, hoverY)
		hoverX, hoverY = x, y
		damage(old)
		customColor = color(c.R, c.G, c.B)
		strokeColor = customColor
		capturePickerApplied = true
		damage(optionsRect())
		damage(loupeBounds(hoverX, hoverY))
		return
	}
	if copyText(c.value(pickerRGB)) {
		endCapture()
	} else {
		alert("剪贴板正忙，未复制颜色，请重试。")
	}
}
func movePickerCursor(w uintptr, left, top, right, bottom int) {
	var q Point
	if call(getCursorPos, uintptr(unsafe.Pointer(&q))) == 0 {
		return
	}
	x, y := int(q.X), int(q.Y)
	switch w {
	case 87:
		y--
	case 65:
		x--
	case 83:
		y++
	case 68:
		x++
	}
	call(p(u, "SetCursorPos"), i(clamp(x, left, right-1)), i(clamp(y, top, bottom-1)))
}
func pinLensVisible(h uintptr) bool {
	return h == pinLensOwner && pinLens != 0 && call(isVisible, pinLens) != 0
}
func pinPoint(h uintptr, pin *Pin) (Point, int, int, bool) {
	var q Point
	if pin == nil || pin.B == nil || call(getCursorPos, uintptr(unsafe.Pointer(&q))) == 0 {
		return q, 0, 0, false
	}
	local := q
	if call(screenToClient, h, uintptr(unsafe.Pointer(&local))) == 0 {
		return q, 0, 0, false
	}
	x, y, ok := pinPickPoint(int(local.X), int(local.Y), pin.W, pin.H, pin.B.W, pin.B.H)
	return q, x, y, ok
}
func pinMonitor(q Point) Rect {
	packed := uintptr(uint64(uint32(q.X)) | uint64(uint32(q.Y))<<32)
	h := call(p(u, "MonitorFromPoint"), packed, 2)
	info := struct {
		Size    uint32
		M, Work Rect
		Flags   uint32
	}{Size: 40}
	if h != 0 && call(p(u, "GetMonitorInfoW"), h, uintptr(unsafe.Pointer(&info))) != 0 {
		return info.M
	}
	return rect(int(int32(call(getMetric, 76))), int(int32(call(getMetric, 77))), int(call(getMetric, 78)), int(call(getMetric, 79)))
}
func hidePinLens() {
	if pinLensOwner != 0 {
		call(killTimer, pinLensOwner, pinLensTimer)
	}
	pinLensOwner = 0
	pinLensArmed = false
	pinLensCopied = false
	if pinLens != 0 {
		call(showWindow, pinLens, 0)
	}
}
func updatePinLens(h uintptr, pin *Pin, arm bool) {
	if pin == nil || pin.Dragging || pin.Hidden || pin.Through || overlay != 0 || call(isVisible, h) == 0 {
		if pinLensOwner == h {
			hidePinLens()
		}
		return
	}
	if pinLensOwner != 0 && pinLensOwner != h {
		hidePinLens()
	}
	if arm {
		pinLensArmed = true
	}
	if !pinLensArmed && call(p(u, "GetAsyncKeyState"), 18)&0x8000 == 0 {
		if pinLensOwner == h {
			hidePinLens()
		}
		return
	}
	if pinLensOwner == 0 {
		pinLensOwner = h
		call(setTimer, h, pinLensTimer, 40, 0)
	}
	q, x, y, ok := pinPoint(h, pin)
	if !ok {
		if pinLens != 0 {
			call(showWindow, pinLens, 0)
		}
		return
	}
	if pinLens == 0 {
		pinLens = call(createWindow, WS_EX_TOPMOST|WS_EX_TOOLWINDOW|0x08000000|0x20, str("SnipDeskColorLens"), str(""), WS_POPUP, 0, 0, pickerWidth, pickerHeight, 0, 0, inst, 0)
	}
	if pinLens == 0 {
		hidePinLens()
		return
	}
	m := pinMonitor(q)
	px, py := pickerPosition(int(q.X), int(q.Y), int(m.L), int(m.T), int(m.R), int(m.B))
	changed := x != pinLensX || y != pinLensY
	if changed {
		pinLensCopied = false
	}
	pinLensX, pinLensY = x, y
	var old Rect
	call(getWindowRect, pinLens, uintptr(unsafe.Pointer(&old)))
	visible := call(isVisible, pinLens) != 0
	if !visible || int(old.L) != px || int(old.T) != py {
		call(setWindowPos, pinLens, i(-1), i(px), i(py), pickerWidth, pickerHeight, 0x10|0x40)
	}
	if changed || !visible || arm {
		call(invalidate, pinLens, 0, 0)
	}
}
func pinLensProc(h, m, w, l uintptr) uintptr {
	switch m {
	case WM_ERASEBKGND:
		return 1
	case 0x84:
		return i(-1) // HTTRANSPARENT
	case 0x21:
		return 3 // MA_NOACTIVATE
	case WM_PAINT:
		var ps Paint
		dc := call(beginPaint, h, uintptr(unsafe.Pointer(&ps)))
		if pin := pins[pinLensOwner]; pin != nil {
			// Small offscreen bitmap avoids flashing when the popup follows the mouse.
			if pinLensBuffer == nil {
				pinLensBuffer = newBitmap(pickerWidth, pickerHeight)
			}
			b := pinLensBuffer
			if b != nil {
				paintPicker(b.DC, rect(0, 0, b.W, b.H), pin.B, pinLensX, pinLensY, pinLensCopied)
				blt(dc, 0, 0, b.W, b.H, b.DC, 0, 0)
			} else {
				paintPicker(dc, rect(0, 0, pickerWidth, pickerHeight), pin.B, pinLensX, pinLensY, pinLensCopied)
			}
		}
		call(endPaint, h, uintptr(unsafe.Pointer(&ps)))
		return 0
	}
	return call(defWindow, h, m, w, l)
}
func copyPinColor(h uintptr, pin *Pin) {
	_, x, y, ok := pinPoint(h, pin)
	if !ok || !pinLensVisible(h) {
		return
	}
	c, ok := bitmapSample(pin.B, x, y)
	if !ok {
		return
	}
	if !copyText(c.value(pickerRGB)) {
		alert("剪贴板正忙，未复制颜色，请重试。")
		return
	}
	if pinLensOwner == h {
		pinLensCopied = true
		if pinLens != 0 {
			call(invalidate, pinLens, 0, 0)
		}
	}
}
