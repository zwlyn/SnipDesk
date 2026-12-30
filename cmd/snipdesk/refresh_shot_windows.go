package main

import "unsafe"

const refreshShotTimer = 77

var refreshShotPending bool

func refreshScreenshot() {
	if refreshShotPending || overlay == 0 || editingPin != 0 || captureBase != nil || !valid() {
		return
	}
	commitText()
	finishPolyline()
	if drag != 0 {
		return
	}
	stopOCR()
	if mode == "ocr" {
		mode = "move"
	}
	refreshShotPending = true
	call(showWindow, overlay, 0)
	if call(setTimer, overlay, refreshShotTimer, 100, 0) == 0 {
		refreshShotPending = false
		showCapture()
	}
}
func completeScreenshotRefresh() {
	if !refreshShotPending || overlay == 0 {
		return
	}
	call(killTimer, overlay, refreshShotTimer)
	refreshShotPending = false
	if int(int32(call(getMetric, 76))) != screenX || int(int32(call(getMetric, 77))) != screenY || int(call(getMetric, 78)) != sw || int(call(getMetric, 79)) != screenH {
		showCapture()
		alert("显示器布局已改变，请重新截图。")
		return
	}
	// Only replace the original after a successful fresh capture; annotations and history remain.
	b := newBitmap(sw, screenH)
	if b == nil {
		showCapture()
		return
	}
	dc := call(getDC, 0)
	ok := call(bitBlt, b.DC, 0, 0, i(sw), i(screenH), dc, i(screenX), i(screenY), SRCCOPY|CAPTUREBLT)
	call(releaseDC, 0, dc)
	if ok == 0 {
		b.free()
		showCapture()
		return
	}
	call(gdiFlush)
	original.free()
	original = b
	blt(dimmed.DC, 0, 0, sw, screenH, b.DC, 0, 0)
	call(gdiFlush)
	for j := 0; j < len(dimmed.Data); j += 4 {
		for c := 0; c < 3; c++ {
			dimmed.Data[j+c] = byte(uint16(dimmed.Data[j+c]) * uint16(100-settings.MaskOpacity) / 100)
		}
	}
	revision++
	collectWindows()
	var q Point
	call(getCursorPos, uintptr(unsafe.Pointer(&q)))
	hoverX = int(q.X) - screenX
	hoverY = int(q.Y) - screenY
	showCapture()
	refresh()
}
