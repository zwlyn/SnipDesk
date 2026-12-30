package main

import (
	"syscall"
	"unsafe"
)

var monitorDPI = map[Rect]int{}
var shcore = syscall.NewLazyDLL("shcore.dll")
var monitorDPIProc = p(shcore, "GetDpiForMonitor")
var uiFonts = map[int]uintptr{}

func dpiForMonitorHandle(h uintptr) int {
	var x, y uint32
	if monitorDPIProc.Find() == nil && call(monitorDPIProc, h, 0, uintptr(unsafe.Pointer(&x)), uintptr(unsafe.Pointer(&y))) == 0 && x >= 96 && x <= 768 {
		return int(x)
	}
	return 96
}

var uiPercentOverride int

func uiPercent() int {
	if uiPercentOverride > 0 {
		return uiPercentOverride
	}
	m := monitorAt(int(sel.R)-1, int(sel.B)-1)
	d := monitorDPI[m]
	if d == 0 {
		d = 96
	}
	return min(toolbarPercent(d, settings.ToolbarScale, m.w()), max(1, m.w()*100/(toolbarCount()*bw+8)))
}
func ui(n int) int        { return scaledUI(n, uiPercent()) }
func uiLogical(n int) int { return logicalUI(n, uiPercent()) }
func uiRect(x, y, l, t, w, h int) Rect {
	return rect(x+ui(l), y+ui(t), max(1, ui(l+w)-ui(l)), max(1, ui(t+h)-ui(t)))
}
func uiFont() uintptr {
	return uiFontPixels(max(8, ui(14)))
}
func uiFontPixels(n int) uintptr {
	n = max(8, n)
	if f := uiFonts[n]; f != 0 {
		return f
	}
	f := makeFont(n)
	uiFonts[n] = f
	return f
}

func resizeCursor(base int, angle float64) uintptr {
	return [...]uintptr{32644, 32642, 32645, 32643}[rotatedResizeDirection(base, angle)]
}
