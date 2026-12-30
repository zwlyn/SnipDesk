// SnipDesk: native Win32 screenshot utility. No external dependencies.
package main

import (
	"bytes"
	"fmt"
	"image/png"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	u   = syscall.NewLazyDLL("user32.dll")
	g   = syscall.NewLazyDLL("gdi32.dll")
	k   = syscall.NewLazyDLL("kernel32.dll")
	sh  = syscall.NewLazyDLL("shell32.dll")
	cd  = syscall.NewLazyDLL("comdlg32.dll")
	ms  = syscall.NewLazyDLL("msimg32.dll")
	dwm = syscall.NewLazyDLL("dwmapi.dll")
)

func p(d *syscall.LazyDLL, n string) *syscall.LazyProc { return d.NewProc(n) }

var (
	regClass       = p(u, "RegisterClassExW")
	createWindow   = p(u, "CreateWindowExW")
	defWindow      = p(u, "DefWindowProcW")
	destroyWindow  = p(u, "DestroyWindow")
	showWindow     = p(u, "ShowWindow")
	updateWindow   = p(u, "UpdateWindow")
	invalidate     = p(u, "InvalidateRect")
	beginPaint     = p(u, "BeginPaint")
	endPaint       = p(u, "EndPaint")
	getMessage     = p(u, "GetMessageW")
	translate      = p(u, "TranslateMessage")
	dispatch       = p(u, "DispatchMessageW")
	postQuit       = p(u, "PostQuitMessage")
	postMessage    = p(u, "PostMessageW")
	getDC          = p(u, "GetDC")
	releaseDC      = p(u, "ReleaseDC")
	getMetric      = p(u, "GetSystemMetrics")
	setCapture     = p(u, "SetCapture")
	releaseCapture = p(u, "ReleaseCapture")
	setForeground  = p(u, "SetForegroundWindow")
	setFocus       = p(u, "SetFocus")
	loadCursor     = p(u, "LoadCursorW")
	setCursor      = p(u, "SetCursor")
	loadIcon       = p(u, "LoadIconW")
	setWindowPos   = p(u, "SetWindowPos")
	getWindowRect  = p(u, "GetWindowRect")
	getClientRect  = p(u, "GetClientRect")
	getCursorPos   = p(u, "GetCursorPos")
	clientToScreen = p(u, "ClientToScreen")
	screenToClient = p(u, "ScreenToClient")
	registerHot    = p(u, "RegisterHotKey")
	unregisterHot  = p(u, "UnregisterHotKey")
	messageBox     = p(u, "MessageBoxW")
	fillRect       = p(u, "FillRect")
	drawText       = p(u, "DrawTextW")
	createMenu     = p(u, "CreatePopupMenu")
	appendMenu     = p(u, "AppendMenuW")
	trackMenu      = p(u, "TrackPopupMenu")
	destroyMenu    = p(u, "DestroyMenu")
	openClipboard  = p(u, "OpenClipboard")
	closeClipboard = p(u, "CloseClipboard")
	emptyClipboard = p(u, "EmptyClipboard")
	setClipboard   = p(u, "SetClipboardData")
	getClipboard   = p(u, "GetClipboardData")
	setLayered     = p(u, "SetLayeredWindowAttributes")
	setTimer       = p(u, "SetTimer")
	killTimer      = p(u, "KillTimer")
	getKeyState    = p(u, "GetKeyState")
	createDC       = p(g, "CreateCompatibleDC")
	deleteDC       = p(g, "DeleteDC")
	createDIB      = p(g, "CreateDIBSection")
	selectObj      = p(g, "SelectObject")
	deleteObj      = p(g, "DeleteObject")
	bitBlt         = p(g, "BitBlt")
	stretchBlt     = p(g, "StretchBlt")
	setStretchMode = p(g, "SetStretchBltMode")
	brush          = p(g, "CreateSolidBrush")
	pen            = p(g, "CreatePen")
	stock          = p(g, "GetStockObject")
	rectangle      = p(g, "Rectangle")
	ellipse        = p(g, "Ellipse")
	moveTo         = p(g, "MoveToEx")
	lineTo         = p(g, "LineTo")
	setTextColor   = p(g, "SetTextColor")
	setBkMode      = p(g, "SetBkMode")
	createFont     = p(g, "CreateFontW")
	gdiFlush       = p(g, "GdiFlush")
	getObject      = p(g, "GetObjectW")
	getModule      = p(k, "GetModuleHandleW")
	globalAlloc    = p(k, "GlobalAlloc")
	globalLock     = p(k, "GlobalLock")
	globalUnlock   = p(k, "GlobalUnlock")
	globalFree     = p(k, "GlobalFree")
	globalSize     = p(k, "GlobalSize")
	createMutex    = p(k, "CreateMutexW")
	shellNotify    = p(sh, "Shell_NotifyIconW")
	saveDialog     = p(cd, "GetSaveFileNameW")
	dialogError    = p(cd, "CommDlgExtendedError")
)

//go:uintptrescapes
func call(f *syscall.LazyProc, a ...uintptr) uintptr { r, _, _ := f.Call(a...); return r }

var stringRing [256]*uint16
var ringIndex int

func str(s string) uintptr {
	v, _ := syscall.UTF16PtrFromString(s)
	ringIndex = (ringIndex + 1) % len(stringRing)
	stringRing[ringIndex] = v
	return uintptr(unsafe.Pointer(v))
}
func i(v int) uintptr            { return uintptr(int64(v)) }
func lo(v uintptr) int           { return int(int16(v & 0xffff)) }
func hi(v uintptr) int           { return int(int16((v >> 16) & 0xffff)) }
func color(r, g, b byte) uintptr { return uintptr(r) | uintptr(g)<<8 | uintptr(b)<<16 }

var white = color(255, 255, 255)
var cyan = color(35, 135, 235)
var red = color(255, 65, 70)

const (
	WM_DESTROY       = 2
	WM_PAINT         = 15
	WM_CLOSE         = 16
	WM_ERASEBKGND    = 20
	WM_SETCURSOR     = 32
	WM_KEYDOWN       = 256
	WM_CHAR          = 258
	WM_COMMAND       = 273
	WM_TIMER         = 275
	WM_MOUSEMOVE     = 512
	WM_LBUTTONDOWN   = 513
	WM_LBUTTONUP     = 514
	WM_LBUTTONDBLCLK = 515
	WM_RBUTTONUP     = 517
	WM_MOUSEWHEEL    = 522
	WM_HOTKEY        = 786
	WM_TRAY          = 0x8001
	WS_POPUP         = 0x80000000
	WS_EX_TOPMOST    = 8
	WS_EX_TOOLWINDOW = 0x80
	WS_EX_LAYERED    = 0x80000
	SRCCOPY          = 0x00cc0020
	CAPTUREBLT       = 0x40000000
)

type Point struct{ X, Y int32 }
type Rect struct{ L, T, R, B int32 }

func rect(x, y, w, h int) Rect { return Rect{int32(x), int32(y), int32(x + w), int32(y + h)} }
func (r Rect) w() int          { return int(r.R - r.L) }
func (r Rect) h() int          { return int(r.B - r.T) }
func (r Rect) has(x, y int) bool {
	return x >= int(r.L) && x < int(r.R) && y >= int(r.T) && y < int(r.B)
}
func normalized(x, y, xx, yy int) Rect {
	if x > xx {
		x, xx = xx, x
	}
	if y > yy {
		y, yy = yy, y
	}
	return rect(x, y, xx-x, yy-y)
}
func clamp(v, a, b int) int {
	if v < a {
		return a
	}
	if v > b {
		return b
	}
	return v
}

type WndClass struct {
	Size, Style                                             uint32
	Proc                                                    uintptr
	ClsExtra, WndExtra                                      int32
	Instance, Icon, Cursor, Background, Menu, Class, IconSm uintptr
}
type MSG struct {
	H       uintptr
	Message uint32
	W, L    uintptr
	Time    uint32
	Pt      Point
	Private uint32
}
type Paint struct {
	DC                 uintptr
	Erase              int32
	R                  Rect
	Restore, IncUpdate int32
	Reserved           [32]byte
}
type BI struct {
	Size                   uint32
	W, H                   int32
	Planes, Bits           uint16
	Compression, SizeImage uint32
	XP, YP                 int32
	Used, Important        uint32
}
type Bitmap struct {
	DC, Bmp, Old uintptr
	W, H         int
	Data         []byte
}

func newBitmap(w, h int) *Bitmap {
	if w < 1 || h < 1 || int64(w)*int64(h) > 100000000 {
		return nil
	}
	dc := call(createDC, 0)
	if dc == 0 {
		return nil
	}
	bi := BI{Size: 40, W: int32(w), H: -int32(h), Planes: 1, Bits: 32}
	var bits uintptr
	bmp := call(createDIB, dc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == 0 {
		call(deleteDC, dc)
		return nil
	}
	old := call(selectObj, dc, bmp)
	return &Bitmap{dc, bmp, old, w, h, unsafe.Slice((*byte)(unsafe.Pointer(bits)), w*h*4)}
}
func (b *Bitmap) free() {
	if b == nil || b.DC == 0 {
		return
	}
	call(selectObj, b.DC, b.Old)
	call(deleteObj, b.Bmp)
	call(deleteDC, b.DC)
	b.DC, b.Bmp, b.Old = 0, 0, 0
	b.Data = nil
}
func (b *Bitmap) clone() *Bitmap {
	if b == nil || b.DC == 0 {
		return nil
	}
	c := newBitmap(b.W, b.H)
	if c != nil {
		call(gdiFlush)
		copy(c.Data, b.Data)
	}
	return c
}
func blt(dst uintptr, x, y, w, h int, src uintptr, sx, sy int) {
	if w > 0 && h > 0 {
		call(bitBlt, dst, i(x), i(y), i(w), i(h), src, i(sx), i(sy), SRCCOPY)
	}
}
func fill(dc uintptr, r Rect, c uintptr) {
	b := call(brush, c)
	call(fillRect, dc, uintptr(unsafe.Pointer(&r)), b)
	call(deleteObj, b)
}

var font, smallFont, annotFont uintptr
var alphaBlend = p(ms, "AlphaBlend")
var saveDC = p(g, "SaveDC")
var restoreDC = p(g, "RestoreDC")
var clipRect = p(g, "IntersectClipRect")
var dwmAttr = p(dwm, "DwmGetWindowAttribute")
var isVisible = p(u, "IsWindowVisible")
var isIconic = p(u, "IsIconic")
var enumWindows = p(u, "EnumWindows")
var shellWindow = p(u, "GetShellWindow")
var getClipBox = p(g, "GetClipBox")
var iconCache = map[[4]uintptr]*Bitmap{}

func makeFont(height int) uintptr {
	return call(createFont, i(-height), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 6, 0, str("Microsoft YaHei UI"))
}
func text(dc uintptr, r Rect, s string, c, ft uintptr, flags uintptr) {
	old := call(selectObj, dc, ft)
	call(setBkMode, dc, 1)
	call(setTextColor, dc, c)
	v, err := syscall.UTF16PtrFromString(s)
	if err == nil {
		call(drawText, dc, uintptr(unsafe.Pointer(v)), i(-1), uintptr(unsafe.Pointer(&r)), flags|0x800)
		runtime.KeepAlive(v)
	}
	call(selectObj, dc, old)
}
func outline(dc uintptr, r Rect, c uintptr, width int, oval bool) {
	pn := call(pen, 0, i(width), c)
	op := call(selectObj, dc, pn)
	ob := call(selectObj, dc, call(stock, 5))
	f := rectangle
	if oval {
		f = ellipse
	}
	call(f, dc, i(int(r.L)), i(int(r.T)), i(int(r.R)), i(int(r.B)))
	call(selectObj, dc, ob)
	call(selectObj, dc, op)
	call(deleteObj, pn)
}
func line(dc uintptr, x, y, xx, yy int) {
	call(moveTo, dc, i(x), i(y), 0)
	call(lineTo, dc, i(xx), i(yy))
}
func alert(s string) { call(messageBox, 0, str(s), str("SnipDesk"), 0x30) }

var inst, mainH, overlay uintptr
var screenX, screenY, sw, screenH int
var original, dimmed, frame, last *Bitmap
var sel Rect
var mode string
var drag int
var startX, startY int
var before Rect
var hoverX, hoverY int
var shapes []Shape
var undoHistory, redoHistory [][]Shape
var revision uint64
var cachedRevision uint64
var cachedSelection Rect
var annotated *Bitmap
var tipVisible bool
var hoverTool = -1

func cloneShapes(src []Shape) []Shape {
	out := append([]Shape(nil), src...)
	for j := range out {
		out[j].Pts = append([]Point(nil), out[j].Pts...)
		out[j].TextLines = append([]string(nil), out[j].TextLines...)
	}
	return out
}
func recordChange() {
	undoHistory = append(undoHistory, cloneShapes(shapes))
	if len(undoHistory) > 60 {
		undoHistory = undoHistory[1:]
	}
	redoHistory = nil
	revision++
}
func clearHistory() { resetObject(); undoHistory = nil; redoHistory = nil; revision++ }
func annotationCache() *Bitmap {
	if len(shapes) == 0 {
		return nil
	}
	if annotated != nil && cachedSelection == sel && cachedRevision == revision {
		return annotated
	}
	annotated.free()
	annotated = newBitmap(sel.w(), sel.h())
	if annotated == nil {
		return nil
	}
	blt(annotated.DC, 0, 0, sel.w(), sel.h(), original.DC, int(sel.L), int(sel.T))
	for j, s := range shapes {
		if s.Kind == "watermark" || editing && j == editingIndex {
			continue
		}
		drawShape(annotated.DC, s, int(sel.L), int(sel.T))
	}
	if inlineLong() != nil {
		inlineLongWatermark(annotated.DC)
	} else {
		drawWatermarkLayer(annotated.DC, shapes, rect(0, 0, sel.w(), sel.h()))
	}
	cachedSelection = sel
	cachedRevision = revision
	return annotated
}

var windows []Rect
var monitors []Rect
var monitorCallback = syscall.NewCallback(func(h, dc, r, l uintptr) uintptr {
	if r != 0 {
		q := *(*Rect)(unsafe.Pointer(r))
		r := rect(int(q.L)-screenX, int(q.T)-screenY, q.w(), q.h())
		monitors = append(monitors, r)
		monitorDPI[r] = dpiForMonitorHandle(h)
	}
	return 1
})

func monitorAt(x, y int) Rect {
	for _, r := range monitors {
		if r.has(x, y) {
			return r
		}
	}
	return rect(0, 0, sw, screenH)
}

var autoRect Rect
var active *Shape
var strokeColor = red
var strokeWidth = 2
var pins = map[uintptr]*Pin{}

type Shape struct {
	Kind           string
	Pts            []Point
	C              uintptr
	Width          int
	MosaicBlock    int
	RedactEllipse  bool
	Number         int
	NumberGroup    int
	Text           string
	FontSize       int
	TextWidth      int
	TextHeight     int
	TextLines      []string
	TextLineHeight int
	TextAngle      float64
	Bold           bool
	Filled         bool
	Watermark      WatermarkSpec
}
type Pin struct {
	B                      *Bitmap
	GrayOriginal           *Bitmap
	W, H                   int
	Alpha                  int
	Dragging, Focused      bool
	Start                  Point
	Origin                 Rect
	Group                  int
	Hidden, Through, Thumb bool
	OldW, OldH             int
}

// Blend a stroke mask into the screenshot so underlying text stays visible.
func drawMarker(dc uintptr, s Shape, ox, oy int) {
	width := max(9, s.Width*4)
	pad := width + 2
	x, y := int(s.Pts[0].X)-ox, int(s.Pts[0].Y)-oy
	l, t, r, b := x, y, x, y
	for _, q := range s.Pts {
		xx, yy := int(q.X)-ox, int(q.Y)-oy
		l = min(l, xx)
		r = max(r, xx)
		t = min(t, yy)
		b = max(b, yy)
	}
	var clip Rect
	if call(getClipBox, dc, uintptr(unsafe.Pointer(&clip))) <= 1 {
		return
	}
	l = max(l-pad, int(clip.L))
	t = max(t-pad, int(clip.T))
	r = min(r+pad, int(clip.R))
	b = min(b+pad, int(clip.B))
	if r <= l || b <= t {
		return
	}
	dest := newBitmap(r-l, b-t)
	mask := newBitmap(r-l, b-t)
	if dest == nil || mask == nil {
		dest.free()
		mask.free()
		return
	}
	defer dest.free()
	defer mask.free()
	blt(dest.DC, 0, 0, dest.W, dest.H, dc, l, t)
	fill(mask.DC, rect(0, 0, mask.W, mask.H), 0)
	pn := call(pen, 0, i(width), white)
	op := call(selectObj, mask.DC, pn)
	for j := 1; j < len(s.Pts); j++ {
		q, v := s.Pts[j-1], s.Pts[j]
		line(mask.DC, int(q.X)-ox-l, int(q.Y)-oy-t, int(v.X)-ox-l, int(v.Y)-oy-t)
	}
	call(selectObj, mask.DC, op)
	call(deleteObj, pn)
	call(gdiFlush)
	c := s.C
	for j := 0; j < len(mask.Data); j += 4 {
		if mask.Data[j] != 0 {
			dest.Data[j] = byte((uint32(dest.Data[j])*60 + uint32(c>>16&255)*40) / 100)
			dest.Data[j+1] = byte((uint32(dest.Data[j+1])*60 + uint32(c>>8&255)*40) / 100)
			dest.Data[j+2] = byte((uint32(dest.Data[j+2])*60 + uint32(c&255)*40) / 100)
		}
	}
	blt(dc, l, t, dest.W, dest.H, dest.DC, 0, 0)
}
func drawShape(dc uintptr, s Shape, ox, oy int) {
	drawShapeInSelection(dc, s, ox, oy, sel)
}
func drawShapeInSelection(dc uintptr, s Shape, ox, oy int, selection Rect) {
	if len(s.Pts) == 0 {
		return
	}
	if drawSmoothShape(dc, s, ox, oy) {
		return
	}
	x, y := int(s.Pts[0].X)-ox, int(s.Pts[0].Y)-oy
	last := s.Pts[len(s.Pts)-1]
	xx, yy := int(last.X)-ox, int(last.Y)-oy
	switch s.Kind {
	case "marker":
		drawMarker(dc, s, ox, oy)
	case "rect", "ellipse":
		if s.Filled {
			filledShape(dc, normalized(x, y, xx, yy), s.C, s.Kind == "ellipse")
		} else {
			outline(dc, normalized(x, y, xx, yy), s.C, s.Width, s.Kind == "ellipse")
		}
	case "blur", "blur_brush", "mosaic", "mosaic_brush":
		drawRedaction(dc, s, ox, oy, selection)
	case "number":
		drawNumber(dc, s, ox, oy)
	case "text":
		drawRotatedText(dc, s, ox, oy)
	default:
		width := s.Width
		c := s.C
		if s.Kind == "marker" {
			width = max(9, width*4)
			c = color(255, 210, 60)
		}
		pn := call(pen, 0, i(width), c)
		old := call(selectObj, dc, pn)
		if s.Kind == "free" || s.Kind == "marker" || s.Kind == "polyline" {
			for j := 1; j < len(s.Pts); j++ {
				line(dc, int(s.Pts[j-1].X)-ox, int(s.Pts[j-1].Y)-oy, int(s.Pts[j].X)-ox, int(s.Pts[j].Y)-oy)
			}
		} else {
			line(dc, x, y, xx, yy)
			if s.Kind == "arrow" {
				dx, dy := float64(xx-x), float64(yy-y)
				l := sqrt(dx*dx + dy*dy)
				if l > 1 {
					a := float64(12 + s.Width*2)
					ux, uy := dx/l, dy/l
					line(dc, xx, yy, xx-int(a*ux-a*0.48*uy), yy-int(a*uy+a*0.48*ux))
					line(dc, xx, yy, xx-int(a*ux+a*0.48*uy), yy-int(a*uy-a*0.48*ux))
				}
			}
		}
		call(selectObj, dc, old)
		call(deleteObj, pn)
	}
}
func sqrt(v float64) float64 {
	if v <= 0 {
		return 0
	}
	x := v
	for j := 0; j < 32; j++ {
		x = (x + v/x) / 2
	}
	return x
}

var labels = []string{"矩形", "椭圆", "直线", "箭头", "画笔", "荧光笔", "马赛克 / 模糊", "编号标注", "文字", "橡皮擦", "识别文字 (Ctrl+O)", "水印", "撤销 (Ctrl+Z)", "重做 (Ctrl+Y)", "取消 (Esc)", "贴图 (F3)", "保存 (Ctrl+S)", "完成 (Enter)", "屏幕录制 (Ctrl+Shift+R)", "滚动长截图"}
var toolModes = []string{"rect", "ellipse", "line", "arrow", "free", "marker", "mosaic", "number", "text", "erase"}

const bw = 30
const bh = 34
const watermarkTool = 11
const undoTool = 12
const redoTool = 13
const cancelTool = 14
const pinTool = 15
const saveTool = 16
const copyTool = 17

// Both painting and hit-testing use the same physical-pixel layout.
func captureToolbarLayout() (Rect, Rect) {
	m := monitorAt(int(sel.R)-1, int(sel.B)-1)
	w := ui(toolbarCount()*bw + 8)
	x, y, oy := bottomRightToolbarLayout(int(sel.R), int(sel.B), int(m.L), int(m.T), int(m.R), int(m.B), w, ui(bh), ui(32), ui(5), max(1, ui(2)))
	return rect(x, y, w, ui(bh)), rect(x, oy, min(w, ui(450)), ui(32))
}
func toolbar() Rect {
	t, _ := captureToolbarLayout()
	return t
}
func optionHeight() int {
	if selectedStroke() || mode != "move" && mode != "erase" {
		return ui(32)
	}
	return 0
}
func optionsRect() Rect {
	_, o := captureToolbarLayout()
	o.B = o.T + int32(optionHeight())
	return o
}
func activeTool(j int) bool {
	return j == watermarkTool && hasWatermark(shapes) || j == ocrTool && mode == "ocr" || j < len(toolModes) && (mode == toolModes[j] || j == 2 && mode == "polyline")
}
func toolbarCount() int  { return len(toolbarIDs(editingPin != 0)) }
func toolSlot(j int) int { return slotForTool(j, editingPin != 0) }
func toolAt(x, y int) int {
	t := toolbar()
	if !t.has(x, y) || x < int(t.L)+ui(4) || x >= int(t.R)-ui(4) {
		return -1
	}
	slot := toolbarIndex(x-int(t.L), uiPercent(), toolbarCount(), bw)
	j := toolIDAtSlot(slot, editingPin != 0)
	if j < 0 || !uiRect(int(t.L), int(t.T), 4+slot*bw, 2, bw, bh-4).has(x, y) {
		return -1
	}
	return j
}
func toolIcon(dc uintptr, j, x, y int, c, bg uintptr) {
	if j < 0 || j >= len(iconMasks) {
		return
	}
	size := max(1, ui(24))
	key := [4]uintptr{uintptr(j), c, bg, uintptr(size)}
	b := iconCache[key]
	if b == nil {
		b = newBitmap(size, size)
		if b == nil {
			return
		}
		for yy := 0; yy < size; yy++ {
			for xx := 0; xx < size; xx++ {
				a := uint32(iconAlpha(iconMasks[j], iconMasterSize, size, xx, yy))
				n := (yy*size + xx) * 4
				for ch := 0; ch < 3; ch++ {
					shift := uint(16 - 8*ch)
					b.Data[n+ch] = byte((uint32(c>>shift&255)*a + uint32(bg>>shift&255)*(255-a) + 127) / 255)
				}
				b.Data[n+3] = 255
			}
		}
		if len(iconCache) >= 512 {
			for k, v := range iconCache {
				v.free()
				delete(iconCache, k)
			}
		}
		iconCache[key] = b
	}
	// No GDI stretch: already rasterized at the display's actual pixel size.
	blt(dc, x-size/2, y-size/2, size, size, b.DC, 0, 0)
}
func drawTools(f uintptr) {
	t := toolbar()
	fill(f, t, prefWhite)
	outline(f, t, prefBorder, 1, false)
	for _, j := range toolbarIDs(editingPin != 0) {
		r := uiRect(int(t.L), int(t.T), 4+toolSlot(j)*bw, 2, bw, bh-4)
		c, bg := color(38, 49, 64), prefWhite
		if activeTool(j) {
			bg = prefPale
			c = prefAccent
		} else if r.has(hoverX, hoverY) {
			bg = color(237, 242, 249)
		}
		if j == cancelTool {
			c = color(212, 67, 62)
		}
		if j == copyTool {
			c = color(39, 151, 88)
		}
		if j == undoTool && len(undoHistory) == 0 || j == redoTool && len(redoHistory) == 0 || inlineLong() != nil && (j == scrollTool || j == recordingTool) {
			c = color(145, 155, 169)
			bg = prefWhite
		}
		if bg != prefWhite {
			prefRound(f, expanded(r, -1), bg, bg, max(4, ui(8)))
		}
		toolIcon(f, j, int(r.L)+r.w()/2, int(r.T)+r.h()/2, c, bg)
		if j == watermarkTool || j == scrollTool {
			fill(f, rect(int(r.R)-1, int(r.T)+6, 1, r.h()-12), prefBorder)
		}
	}
	if optionHeight() > 0 {
		o := optionsRect()
		fill(f, o, prefWhite)
		outline(f, o, prefBorder, 1, false)
		if mode == "ocr" {
			drawOCROptions(f, o)
		} else {
			if mode != "mosaic" {
				for j, c := range colors {
					r := uiRect(int(o.L), int(o.T), 5+j*20, 7, 16, 16)
					prefRound(f, r, c, color(160, 170, 184), max(3, ui(4)))
					if c == currentStrokeColor() {
						outline(f, expanded(r, max(1, ui(2))), prefAccent, max(1, ui(2)), false)
					}
				}
			}
			drawOptions(f, o)
		}
	}
	if j := toolAt(hoverX, hoverY); j >= 0 && tipVisible {
		// Do not obscure an open property row with the hover tooltip.
		m := monitorAt(int(sel.R)-1, int(sel.B)-1)
		o := optionsRect()
		top, bottom := int(t.T), int(t.B)
		if o.h() > 0 {
			top, bottom = min(top, int(o.T)), max(bottom, int(o.B))
		}
		y := top - ui(27)
		if y < int(m.T) {
			y = bottom + ui(3)
		}
		r := rect(clamp(int(t.L)+ui(4+toolSlot(j)*bw+bw/2-75), 0, max(0, sw-ui(150))), clamp(y, 0, max(0, screenH-ui(24))), ui(150), ui(24))
		prefRound(f, r, prefInk, prefInk, max(4, ui(8)))
		label := labels[j]
		if editingPin != 0 && (j == pinTool || j == copyTool) {
			label = "应用到当前贴图"
		}
		text(f, r, label, white, uiFont(), 1|4|32)
	}
}
func magnifier(f uintptr) {
	if wmH != 0 {
		return
	}
	if !captureLensVisible() || original == nil {
		return
	}
	x, y := clamp(hoverX, 0, sw-1), clamp(hoverY, 0, screenH-1)
	paintPicker(f, loupeBounds(x, y), original, x, y, false)
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func valid() bool { return sel.w() > 1 && sel.h() > 1 }
func refresh() {
	if overlay != 0 {
		updatePinEditorRegion()
		call(invalidate, overlay, 0, 0)
	}
}
func damage(r Rect) {
	if overlay == 0 {
		return
	}
	r.L = int32(clamp(int(r.L), 0, sw))
	r.R = int32(clamp(int(r.R), 0, sw))
	r.T = int32(clamp(int(r.T), 0, screenH))
	r.B = int32(clamp(int(r.B), 0, screenH))
	if r.w() > 0 && r.h() > 0 {
		call(invalidate, overlay, uintptr(unsafe.Pointer(&r)), 0)
	}
}
func expanded(r Rect, n int) Rect { return rect(int(r.L)-n, int(r.T)-n, r.w()+2*n, r.h()+2*n) }
func tipDamage() {
	t := toolbar()
	damage(rect(int(t.L)-ui(80), int(t.T)-ui(68), t.w()+ui(160), t.h()+ui(136)))
}
func findAuto(x, y int) Rect {
	if !settings.AutoDetect {
		return Rect{}
	}
	for j, r := range windows {
		if r.has(x, y) {
			if detectElements && j < len(windowHandles) {
				return detectChild(windowHandles[j], r, x, y)
			}
			return r
		}
	}
	return Rect{}
}
func loupeBounds(x, y int) Rect {
	m := monitorAt(x, y)
	px, py := pickerPosition(x, y, int(m.L), int(m.T), int(m.R), int(m.B))
	return rect(px, py, pickerWidth, pickerHeight)
}
func refreshMotion(oldX, oldY int, oldSel Rect) {
	if overlay == 0 {
		return
	}
	if drag == 0 && valid() {
		if capturePickerAlt || settings.Loupe && mode == "move" {
			damage(loupeBounds(oldX, oldY))
			damage(loupeBounds(hoverX, hoverY))
		}
		if mosaicBrushActive() {
			damage(mosaicHoverRect(oldX, oldY))
			damage(mosaicHoverRect(hoverX, hoverY))
		}
		o := optionsRect()
		if o.has(oldX, oldY) || o.has(hoverX, hoverY) {
			damage(o)
		}
		j := toolAt(hoverX, hoverY)
		if j != hoverTool {
			tipVisible = false
			hoverTool = j
			call(killTimer, overlay, 1)
			if j >= 0 {
				call(setTimer, overlay, 1, 450, 0)
			}
			tipDamage()
		}
		return
	}
	if !valid() && drag == 0 {
		a := findAuto(oldX, oldY)
		b := findAuto(hoverX, hoverY)
		if a != b {
			damage(expanded(a, 3))
			damage(expanded(b, 3))
		}
		damage(loupeBounds(oldX, oldY))
		damage(loupeBounds(hoverX, hoverY))
		return
	}
	// Selection or annotation changed. Only invalidate its old/new extent, not the whole virtual desktop.
	pad := max(32, ui(30))
	damage(expanded(oldSel, pad))
	damage(expanded(sel, pad))
	if captureLensVisible() {
		if oldSel.w() < 2 || oldSel.h() < 2 {
			damage(expanded(autoRect, 3))
		}
		damage(loupeBounds(oldX, oldY))
		damage(loupeBounds(hoverX, hoverY))
	}
}
func drawOverlay(dc uintptr, damageRect Rect) {
	if original == nil || frame == nil {
		return
	}
	f := frame.DC
	// The paint DC already clips to the update region; mirror the same bounds in the back buffer.
	call(saveDC, f)
	call(clipRect, f, i(int(damageRect.L)), i(int(damageRect.T)), i(int(damageRect.R)), i(int(damageRect.B)))
	defer call(restoreDC, f, i(-1))
	bg := dimmed
	if editingPin != 0 {
		bg = original
	}
	blt(f, int(damageRect.L), int(damageRect.T), damageRect.w(), damageRect.h(), bg.DC, int(damageRect.L), int(damageRect.T))
	if valid() {
		if b := annotationCache(); b != nil {
			blt(f, int(sel.L), int(sel.T), sel.w(), sel.h(), b.DC, 0, 0)
		} else {
			blt(f, int(sel.L), int(sel.T), sel.w(), sel.h(), original.DC, int(sel.L), int(sel.T))
		}
		call(saveDC, f)
		call(clipRect, f, i(int(sel.L)), i(int(sel.T)), i(int(sel.R)), i(int(sel.B)))
		if active != nil {
			if editing {
				drawTextEditor(f)

			} else {
				drawShape(f, *active, 0, 0)
			}
		}
		call(restoreDC, f, i(-1))
		outline(f, sel, cyan, 2, false)
		if inlineLong() == nil && editingPin == 0 && drag == 0 && selectedObject < 0 && !editing {
			for _, x := range []int{int(sel.L), int((sel.L + sel.R) / 2), int(sel.R) - 1} {
				for _, y := range []int{int(sel.T), int((sel.T + sel.B) / 2), int(sel.B) - 1} {
					if x == int((sel.L+sel.R)/2) && y == int((sel.T+sel.B)/2) {
						continue
					}
					b := call(brush, cyan)
					pn := call(pen, 0, 1, white)
					ob := call(selectObj, f, b)
					op := call(selectObj, f, pn)
					call(ellipse, f, i(x-5), i(y-5), i(x+6), i(y+6))
					call(selectObj, f, ob)
					call(selectObj, f, op)
					call(deleteObj, b)
					call(deleteObj, pn)
				}
			}
		}
		s := fmt.Sprintf("%d × %d px", sel.w(), sel.h())
		y := int(sel.T) - 27
		if y < 0 {
			y = int(sel.T) + 4
		}
		x := clamp(int(sel.L), 0, max(0, sw-126))
		rr := rect(x, y, 126, 24)
		fill(f, rr, color(25, 25, 25))
		text(f, rr, s, white, uiFontPixels(max(11, ui(13))), 1|4|32)
		if editing && active != nil {
			drawTextHandles(f)
		} else {
			drawObjectHandles(f)
		}
		drawOCR(f)
		if captureLensVisible() {
			magnifier(f)
		}
		if drag == 0 {
			drawMosaicHover(f)
			inlineLongDraw(f)
			drawTools(f)
		}
	} else {
		if drag == 0 {
			autoRect = findAuto(hoverX, hoverY)
		}
		if drag == 0 && autoRect.w() > 1 && autoRect.h() > 1 {
			blt(f, int(autoRect.L), int(autoRect.T), autoRect.w(), autoRect.h(), original.DC, int(autoRect.L), int(autoRect.T))
			outline(f, autoRect, cyan, 2, false)
		}
		magnifier(f)

	}
	blt(dc, int(damageRect.L), int(damageRect.T), damageRect.w(), damageRect.h(), f, int(damageRect.L), int(damageRect.T))
}
func collectWindow(h, l uintptr) uintptr {
	if h == mainH || h == call(shellWindow) || call(isVisible, h) == 0 || call(isIconic, h) != 0 {
		return 1
	}
	var r Rect
	var cloaked uint32
	if dwmAttr.Find() == nil {
		call(dwmAttr, h, 14, uintptr(unsafe.Pointer(&cloaked)), 4)
		if cloaked != 0 {
			return 1
		}
	}
	if dwmAttr.Find() != nil || call(dwmAttr, h, 9, uintptr(unsafe.Pointer(&r)), 16) != 0 {
		if call(getWindowRect, h, uintptr(unsafe.Pointer(&r))) == 0 {
			return 1
		}
	}
	r.L = int32(clamp(int(r.L)-screenX, 0, sw))
	r.R = int32(clamp(int(r.R)-screenX, 0, sw))
	r.T = int32(clamp(int(r.T)-screenY, 0, screenH))
	r.B = int32(clamp(int(r.B)-screenY, 0, screenH))
	if r.w() > 30 && r.h() > 30 {
		windows = append(windows, r)
		windowHandles = append(windowHandles, h)
	}
	return 1
}

var enumCallback = syscall.NewCallback(collectWindow)

func collectWindows() {
	windows = nil
	windowHandles = nil
	childRects = map[uintptr][]Rect{}
	if settings.AutoDetect {
		call(enumWindows, enumCallback, 0)
	}
}
func capture() { captureStart(true) }
func captureStart(show bool) {
	if overlay != 0 || saving || prefH != 0 || rec != nil || (longShot != nil && !scrollOpeningEdit) {
		return
	}
	hidePinLens()
	capturePickerAlt = false
	capturePickerApplied = false
	screenX = int(int32(call(getMetric, 76)))
	screenY = int(int32(call(getMetric, 77)))
	sw = int(call(getMetric, 78))
	screenH = int(call(getMetric, 79))
	if sw < 1 || screenH < 1 {
		return
	}
	monitors = nil
	monitorDPI = map[Rect]int{}
	call(p(u, "EnumDisplayMonitors"), 0, 0, monitorCallback, 0)
	collectWindows()
	autoRect = Rect{}
	clearHistory()
	original = newBitmap(sw, screenH)
	if original == nil {
		alert("无法分配截图缓冲区。")
		return
	}
	dc := call(getDC, 0)
	ok := call(bitBlt, original.DC, 0, 0, i(sw), i(screenH), dc, i(screenX), i(screenY), SRCCOPY|CAPTUREBLT)
	call(releaseDC, 0, dc)
	call(gdiFlush)
	if ok == 0 {
		original.free()
		original = nil
		alert("无法读取桌面。")
		return
	}
	dimmed = newBitmap(sw, screenH)
	if dimmed != nil {
		blt(dimmed.DC, 0, 0, sw, screenH, original.DC, 0, 0)
	}
	frame = newBitmap(sw, screenH)
	if dimmed == nil || frame == nil {
		cleanup()
		alert("截图缓冲区不足。")
		return
	}
	// GDI constant-alpha blend avoids a Go loop over every screen pixel in the common path.
	black := newBitmap(1, 1)
	blended := false
	if black != nil {
		fill(black.DC, rect(0, 0, 1, 1), 0)
		blended = call(alphaBlend, dimmed.DC, 0, 0, i(sw), i(screenH), black.DC, 0, 0, 1, 1, i((settings.MaskOpacity*255+50)/100)<<16) != 0
		black.free()
	}
	if !blended {
		call(gdiFlush)
		for j := 0; j < len(dimmed.Data); j += 4 {
			dimmed.Data[j] = byte(uint16(dimmed.Data[j]) * uint16(100-settings.MaskOpacity) / 100)
			dimmed.Data[j+1] = byte(uint16(dimmed.Data[j+1]) * uint16(100-settings.MaskOpacity) / 100)
			dimmed.Data[j+2] = byte(uint16(dimmed.Data[j+2]) * uint16(100-settings.MaskOpacity) / 100)
		}
	}
	hoverTool = -1
	numberGroup = 0
	numberStart = 1
	tipVisible = false
	sel = Rect{}
	shapes = nil
	active = nil
	mode = "move"
	drag = 0
	var q Point
	call(getCursorPos, uintptr(unsafe.Pointer(&q)))
	hoverX = int(q.X) - screenX
	hoverY = int(q.Y) - screenY
	overlay = call(createWindow, WS_EX_TOPMOST|WS_EX_TOOLWINDOW, str("SnipDeskOverlay"), str("SnipDesk"), WS_POPUP|0x02000000, i(screenX), i(screenY), i(sw), i(screenH), 0, 0, inst, 0)
	if overlay == 0 {
		cleanup()
		alert("无法创建截图窗口。")
		return
	}
	if show {
		showCapture()
	}
}
func showCapture() {
	call(showWindow, overlay, 5)
	call(setForeground, overlay)
	call(setFocus, overlay)
	call(updateWindow, overlay)
}
func cleanup() {
	refreshShotPending = false
	stopOCR()
	capturePickerAlt = false
	capturePickerApplied = false
	resetObject()
	editingIndex = -1
	movingIndex = -1
	captureBase.free()
	captureBase = nil
	replayIndex = -1
	editingPin = 0
	annotated.free()
	annotated = nil
	clearHistory()
	original.free()
	dimmed.free()
	frame.free()
	original = nil
	dimmed = nil
	frame = nil
	active = nil
	editing = false
	shapes = nil
	sel = Rect{}
	drag = 0
}
func endCapture() {
	if inlineLong() != nil {
		closeScroll(false)
	}
	recorderPicking = false
	if wmH != 0 {
		closeWatermark(false, false)
	}
	hPin := editingPin
	stopOCR()
	closeEdit()
	if overlay != 0 {
		h := overlay
		overlay = 0
		call(destroyWindow, h)
	}
	cleanup()
	resetPinEditorRegion()
	if scrollEndEdit(hPin) {
		return
	}
	if hPin != 0 && pins[hPin] != nil {
		if !pins[hPin].Hidden && pins[hPin].Group == currentGroup {
			call(showWindow, hPin, 5)
		}
		call(invalidate, hPin, 0, 0)
		call(setForeground, hPin)
	}
}
func crop() *Bitmap {
	if a := inlineLong(); a != nil {
		return inlineLongBitmap(a)
	}
	return cropWithWatermark(true)
}
func cropWithWatermark(include bool) *Bitmap {
	if !valid() || original == nil {
		return nil
	}
	b := newBitmap(sel.w(), sel.h())
	if b == nil {
		return nil
	}
	blt(b.DC, 0, 0, b.W, b.H, original.DC, int(sel.L), int(sel.T))
	for _, s := range shapes {
		if s.Kind != "watermark" {
			drawShape(b.DC, s, int(sel.L), int(sel.T))
		}
	}
	if include {
		drawWatermarkLayer(b.DC, shapes, rect(0, 0, b.W, b.H))
	}
	call(gdiFlush)
	return b
}
func remember(b *Bitmap) { rememberResult(b, false) }
func rememberResult(b *Bitmap, alreadyQuickSaved bool) {
	lastRegion = rect(int(sel.L)+screenX, int(sel.T)+screenY, sel.w(), sel.h())
	last.free()
	last = b.clone()
	addShot(b)
	if settings.AutoSave && !alreadyQuickSaved {
		autoSave(b)
	}
}
func openClipboardRetry() bool {
	for n := 0; n < 5; n++ {
		if call(openClipboard, mainH) != 0 {
			return true
		}
		time.Sleep(8 * time.Millisecond)
	}
	return false
}
func clipboard(b *Bitmap) bool {
	if b == nil {
		return false
	}
	sz := 40 + len(b.Data)
	mem := call(globalAlloc, 2, i(sz))
	if mem == 0 {
		return false
	}
	addr := call(globalLock, mem)
	if addr == 0 {
		call(globalFree, mem)
		return false
	}
	bi := BI{Size: 40, W: int32(b.W), H: int32(b.H), Planes: 1, Bits: 32, SizeImage: uint32(len(b.Data))}
	*(*BI)(unsafe.Pointer(addr)) = bi
	out := unsafe.Slice((*byte)(unsafe.Pointer(addr+40)), len(b.Data))
	call(gdiFlush)
	for y := 0; y < b.H; y++ {
		copy(out[y*b.W*4:(y+1)*b.W*4], b.Data[(b.H-1-y)*b.W*4:(b.H-y)*b.W*4])
	}
	for j := 3; j < len(out); j += 4 {
		out[j] = 0
	}
	call(globalUnlock, mem)
	if !openClipboardRetry() {
		call(globalFree, mem)
		return false
	}
	defer call(closeClipboard)
	if call(emptyClipboard) == 0 {
		call(globalFree, mem)
		return false
	}
	if call(setClipboard, 8, mem) == 0 {
		call(globalFree, mem)
		return false
	}
	return true
}
func fromClipboard() *Bitmap {
	if !openClipboardRetry() {
		return nil
	}
	defer call(closeClipboard)
	if format := call(p(u, "RegisterClipboardFormatW"), str("PNG")); format != 0 {
		if h := call(getClipboard, format); h != 0 {
			size := call(globalSize, h)
			if size > 0 && size <= 64<<20 {
				if a := call(globalLock, h); a != 0 {
					raw := unsafe.Slice((*byte)(unsafe.Pointer(a)), int(size))
					cfg, e := png.DecodeConfig(bytes.NewReader(raw))
					if e == nil && cfg.Width > 0 && cfg.Height > 0 && int64(cfg.Width)*int64(cfg.Height) <= 25000000 {
						im, e := png.Decode(bytes.NewReader(raw))
						if e == nil {
							b := imageBitmap(im)
							call(globalUnlock, h)
							if b != nil {
								return b
							}
							return nil
						}
					}
					call(globalUnlock, h)
				}
			}
		}
	}
	mem := call(getClipboard, 8)
	if mem == 0 {
		mem = call(getClipboard, 17)
	}
	if mem == 0 {
		return nil
	}
	size := call(globalSize, mem)
	if size < 40 {
		return nil
	}
	a := call(globalLock, mem)
	if a == 0 {
		return nil
	}
	defer call(globalUnlock, mem)
	bi := *(*BI)(unsafe.Pointer(a))
	if bi.Size < 40 || uintptr(bi.Size) > size || bi.W < 1 || bi.H == 0 || bi.H == -2147483648 || bi.Planes != 1 || bi.Compression != 0 || (bi.Bits != 24 && bi.Bits != 32) {
		return nil
	}
	w, h := int(bi.W), int(bi.H)
	top := h < 0
	if top {
		h = -h
	}
	if int64(w)*int64(h) > 100000000 {
		return nil
	}
	stride := (w*int(bi.Bits) + 31) / 32 * 4
	off := int(bi.Size)
	if uint64(off)+uint64(stride)*uint64(h) > uint64(size) {
		return nil
	}
	b := newBitmap(w, h)
	if b == nil {
		return nil
	}
	src := unsafe.Slice((*byte)(unsafe.Pointer(a+uintptr(off))), stride*h)
	for y := 0; y < h; y++ {
		sy := h - 1 - y
		if top {
			sy = y
		}
		for x := 0; x < w; x++ {
			s := sy*stride + x*int(bi.Bits/8)
			d := (y*w + x) * 4
			copy(b.Data[d:d+3], src[s:s+3])
		}
	}
	return b
}

type OFN struct {
	Size                                         uint32
	Owner, Instance, Filter, CustomFilter        uintptr
	MaxCust, FilterIndex                         uint32
	File                                         uintptr
	MaxFile                                      uint32
	FileTitle                                    uintptr
	MaxFileTitle                                 uint32
	InitialDir, Title                            uintptr
	Flags                                        uint32
	FileOffset, FileExtension                    uint16
	DefExt, CustomData, Hook, Template, Reserved uintptr
	Reserved2, FlagsEx                           uint32
}

var saving bool

func savePNG(b *Bitmap) bool {
	if saving {
		return false
	}
	saving = true
	defer func() { saving = false }()
	name := make([]uint16, 32768)
	copy(name, syscall.StringToUTF16("SnipDesk_"+time.Now().Format("20060102_150405")))
	filter := syscall.StringToUTF16("PNG (*.png)|*.png|JPEG (*.jpg)|*.jpg;*.jpeg|BMP (*.bmp)|*.bmp|")
	for j, v := range filter {
		if v == '|' {
			filter[j] = 0
		}
	}
	var pinned runtime.Pinner
	pinned.Pin(&name[0])
	pinned.Pin(&filter[0])
	defer pinned.Unpin()
	of := OFN{Size: uint32(unsafe.Sizeof(OFN{})), Owner: mainH, Filter: uintptr(unsafe.Pointer(&filter[0])), FilterIndex: uint32(settings.SaveFormat + 1), File: uintptr(unsafe.Pointer(&name[0])), MaxFile: uint32(len(name)), Title: str("保存截图"), Flags: 0x800 | 0x2 | 0x4 | 0x8 | 0x80000, DefExt: str([]string{"png", "jpg", "bmp"}[settings.SaveFormat])}
	if call(saveDialog, uintptr(unsafe.Pointer(&of))) == 0 {
		if call(dialogError) != 0 {
			alert("无法打开保存对话框。")
		}
		return false
	}
	path := syscall.UTF16ToString(name)
	ext := strings.ToLower(filepath.Ext(path))
	if ext == "" {
		suffix := []string{".png", ".jpg", ".bmp"}[clamp(int(of.FilterIndex)-1, 0, 2)]
		path = strings.TrimSuffix(path, filepath.Ext(path)) + suffix
		ext = suffix
	}
	if ext != ".png" && ext != ".jpg" && ext != ".jpeg" && ext != ".bmp" {
		alert("请选择 PNG、JPEG 或 BMP 格式。 ")
		return false
	}
	e := writeBitmapFile(path, b, ext)
	if e != nil {
		alert("保存失败：" + e.Error())
		return false
	}
	return true
}
func finish(action string) {
	if saving || wmH != 0 {
		return
	}
	commitText()
	finishPolyline()
	if editingPin != 0 {
		finishPinEdit(action)
		return
	}
	b := crop()
	if b == nil {
		return
	}
	x, y := int(sel.L)+screenX, int(sel.T)+screenY

	switch action {
	case "quick":
		if quickSave(b) {
			rememberResult(b, true)
			endCapture()
		}
		b.free()
	case "copy":
		if !clipboard(b) {
			b.free()
			alert("剪贴板正忙，请重试。截图已保留。")
			call(setForeground, overlay)
			return
		}
		remember(b)
		endCapture()
		b.free()
	case "pin":
		// newPin takes ownership of b, even on failure. Keep the screenshot
		// alive until a real window was created successfully.
		h := newPin(b, x, y)
		if h == 0 {
			call(setForeground, overlay)
			refresh()
			return
		}
		remember(b)
		endCapture()
		call(setForeground, h)
	case "save":
		call(showWindow, overlay, 0)
		if savePNG(b) {
			remember(b)
			endCapture()
		} else if overlay != 0 {
			call(showWindow, overlay, 5)
			call(setForeground, overlay)
			call(setFocus, overlay)
			refresh()
		}
		b.free()
	}
}

var editing bool
var editH, oldEditProc uintptr

const wmFinishText = 0x8020

var editCallback = syscall.NewCallback(editProc)
var setWndLong = p(u, "SetWindowLongPtrW")
var callWndProc = p(u, "CallWindowProcW")
var getTextLength = p(u, "GetWindowTextLengthW")
var getText = p(u, "GetWindowTextW")
var sendMessage = p(u, "SendMessageW")

func editProc(h, m, w, l uintptr) uintptr {
	// EDIT is only an input/layout engine. The double-buffered overlay owns
	// all visible pixels, even during synchronous focus and resize messages.
	switch m {
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		var ps Paint
		call(beginPaint, h, uintptr(unsafe.Pointer(&ps)))
		call(endPaint, h, uintptr(unsafe.Pointer(&ps)))
		return 0
	case 0x0085, 0x0317, 0x0318: // WM_NCPAINT, WM_PRINT, WM_PRINTCLIENT
		return 0
	}
	if m == WM_MOUSEWHEEL {
		changeTextSize(wheelSteps(hi(w)) * 2)
		refresh()
		return 0
	}
	if m == WM_KEYDOWN && (w == 27 || w == 13 && call(getKeyState, 17)&0x8000 != 0) && !imeComposing(h) {
		// Finish outside the subclass callback; destroying the input HWND while
		// its message handler is still active can invalidate native state.
		call(postMessage, overlay, wmFinishText, h, 0)
		return 0
	}
	if m == WM_CHAR && (w == 27 || (w == 10 || w == 13) && call(getKeyState, 17)&0x8000 != 0) && !imeComposing(h) {
		return 0
	}
	// Enter is a normal newline; the native edit handles IME confirmation.

	result := call(callWndProc, oldEditProc, h, m, w, l)
	if editing && h == editH && active != nil {
		switch m {
		case 8: // WM_KILLFOCUS: repaint to hide the simulated caret.
			damage(textEditorDamage(*active))
		case WM_KEYDOWN, WM_CHAR, 0x000c, 0x010d, 0x010f, 0x010e, 0x0300, 0x0302, 0x0303, 0x0304, 0x00b1, 0x0115, 7:
			readEditor()
			caretVisible = true
			updateIMEPosition()
			damage(textEditorDamage(*active))
		}
	}
	return result
}
func closeEdit() {
	if overlay != 0 {
		call(killTimer, overlay, 2)
	}
	textSelecting = false
	textTransform = 0
	wheelRemainder = 0
	editorLayout.hwnd = 0
	if overlay != 0 && call(p(u, "GetCapture")) == overlay {
		call(releaseCapture)
	}
	if editH != 0 {
		h := editH
		editH = 0
		call(destroyWindow, h)
		if overlay != 0 {
			call(setFocus, overlay)
		}
	}
}
func commitText() {
	if !editing {
		return
	}
	completeIME()
	readEditor()
	closeEdit()
	changed := active != nil && (active.Text != "" || editingIndex >= 0)
	if changed && editingIndex >= 0 && editingIndex < len(shapes) && sameTextAnnotation(shapes[editingIndex], *active) {
		changed = false
	}
	if changed {
		recordChange()
		if editingIndex >= 0 && editingIndex < len(shapes) {
			if active.Text == "" {
				shapes = append(shapes[:editingIndex], shapes[editingIndex+1:]...)
			} else {
				shapes[editingIndex] = *active
			}
		} else {
			shapes = append(shapes, *active)
		}
	}
	editingIndex = -1
	active = nil
	editing = false
	revision++
}
func sameTextAnnotation(a, b Shape) bool {
	return a.Text == b.Text && a.C == b.C && a.Bold == b.Bold && a.FontSize == b.FontSize && a.TextWidth == b.TextWidth && a.TextHeight == b.TextHeight && a.TextAngle == b.TextAngle && len(a.Pts) > 0 && len(b.Pts) > 0 && a.Pts[0] == b.Pts[0]
}
func cancelText() { closeEdit(); editingIndex = -1; editing = false; active = nil; revision++ }
func edge(x, y int) int {
	if inlineLong() != nil || !valid() {
		return 0
	}
	if x < int(sel.L)-7 || x > int(sel.R)+7 || y < int(sel.T)-7 || y > int(sel.B)+7 {
		return 0
	}
	v := 0
	if abs(x-int(sel.L)) <= 7 {
		v |= 1
	}
	if abs(x-int(sel.R)) <= 7 {
		v |= 2
	}
	if abs(y-int(sel.T)) <= 7 {
		v |= 4
	}
	if abs(y-int(sel.B)) <= 7 {
		v |= 8
	}
	if v&3 == 3 {
		if abs(x-int(sel.L)) <= abs(x-int(sel.R)) {
			v &^= 2
		} else {
			v &^= 1
		}
	}
	if v&12 == 12 {
		if abs(y-int(sel.T)) <= abs(y-int(sel.B)) {
			v &^= 8
		} else {
			v &^= 4
		}
	}
	return v
}
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

var colors = []uintptr{red, color(255, 196, 45), color(45, 220, 105), cyan, color(40, 85, 255), color(20, 20, 20), white}

func toolAction(j int) {
	if j < 0 || j >= len(labels) {
		return
	}
	if inlineLong() != nil && (j == scrollTool || j == recordingTool) {
		return
	}
	if j == scrollTool {
		startScrollCapture()
		return
	}
	if j == recordingTool {
		startSelectedRecording()
		return
	}
	if drag == 4 {
		finishObjectDrag()
		drag = 0
		call(releaseCapture)
	}
	commitText()
	finishPolyline()
	resetObject()

	if mode == "ocr" {
		stopOCR()
		mode = "move"
		if j == ocrTool {
			refresh()
			return
		}
	}
	if j == watermarkTool && valid() {
		mode = "move"
		openWatermark()
		return
	}
	if j == ocrTool && valid() {
		mode = "ocr"
		startOCR()
		refresh()
		return
	}
	if j < len(toolModes) {
		wheelRemainder = 0
		if mode == toolModes[j] {
			mode = "move"
		} else {
			mode = toolModes[j]
		}
		refresh()
		return
	}
	switch j {
	case undoTool:
		if len(undoHistory) > 0 {
			redoHistory = append(redoHistory, cloneShapes(shapes))
			shapes = undoHistory[len(undoHistory)-1]
			undoHistory = undoHistory[:len(undoHistory)-1]
			revision++
		}
	case redoTool:
		if len(redoHistory) > 0 {
			undoHistory = append(undoHistory, cloneShapes(shapes))
			shapes = redoHistory[len(redoHistory)-1]
			redoHistory = redoHistory[:len(redoHistory)-1]
			revision++
		}
	case cancelTool:
		endCapture()
	case pinTool:
		finish("pin")
	case saveTool:
		if call(getKeyState, 16)&0x8000 != 0 {
			finish("quick")
		} else {
			finish("save")
		}
	case copyTool:
		if editingPin != 0 {
			finish("apply")
		} else {
			finish("copy")
		}
	}
	refresh()
}
func shiftShapes(ss []Shape, dx, dy int32) {
	for j := range ss {
		for n := range ss[j].Pts {
			ss[j].Pts[n].X += dx
			ss[j].Pts[n].Y += dy
		}
	}
}
func shapeBounds(s *Shape) Rect {
	if s == nil || len(s.Pts) == 0 {
		return Rect{}
	}
	if s.Kind == "text" {
		return textEditorDamage(*s)
	}
	x, y := int(s.Pts[0].X), int(s.Pts[0].Y)
	l, t, r, b := x, y, x, y
	for _, q := range s.Pts {
		l = min(l, int(q.X))
		t = min(t, int(q.Y))
		r = max(r, int(q.X))
		b = max(b, int(q.Y))
	}
	pad := max(24, s.Width*5)
	if isRedactBrush(s.Kind) {
		pad = s.Width/2 + max(4, s.MosaicBlock) + 4
	}
	if s.Kind == "number" {
		pad = max(12, s.Width/2+4)
	}
	return rect(l-pad, t-pad, r-l+2*pad+1, b-t+2*pad+1)
}
func applyDrag(x, y int) {
	switch {
	case drag == 1:
		sel = normalized(startX, startY, x, y)
	case drag == 2:
		dx := clamp(x-startX, -int(before.L), sw-int(before.R))
		dy := clamp(y-startY, -int(before.T), screenH-int(before.B))
		next := rect(int(before.L)+dx, int(before.T)+dy, before.w(), before.h())
		mx, my := next.L-sel.L, next.T-sel.T
		shiftShapes(shapes, mx, my)
		for _, v := range undoHistory {
			shiftShapes(v, mx, my)
		}
		for _, v := range redoHistory {
			shiftShapes(v, mx, my)
		}
		revision++
		sel = next
	case drag == 4:
		updateObjectDrag(x, y)
	case drag == 3 && active != nil:
		x = clamp(x, int(sel.L), int(sel.R)-1)
		y = clamp(y, int(sel.T), int(sel.B)-1)
		if call(getKeyState, 16)&0x8000 != 0 {
			x, y = constrainPoint(startX, startY, x, y, active.Kind)
			x = clamp(x, int(sel.L), int(sel.R)-1)
			y = clamp(y, int(sel.T), int(sel.B)-1)
		}
		q := Point{int32(x), int32(y)}
		if active.Kind == "free" || active.Kind == "marker" || isRedactBrush(active.Kind) {
			if active.Pts[len(active.Pts)-1] != q {
				active.Pts = append(active.Pts, q)
			}
		} else {
			active.Pts[len(active.Pts)-1] = q
		}
	case drag >= 16:
		e := drag - 16
		sel = before
		if e&1 != 0 {
			sel.L = int32(clamp(int(before.L)+x-startX, 0, int(before.R)-2))
		}
		if e&2 != 0 {
			sel.R = int32(clamp(int(before.R)+x-startX, int(before.L)+2, sw))
		}
		if e&4 != 0 {
			sel.T = int32(clamp(int(before.T)+y-startY, 0, int(before.B)-2))
		}
		if e&8 != 0 {
			sel.B = int32(clamp(int(before.B)+y-startY, int(before.T)+2, screenH))
		}
	}

}
func overlayProc(h, m, w, l uintptr) uintptr {
	// The hidden editor is suspended during recording. Allow only harmless
	// window messages and background OCR polling; never process queued input.
	if h == recSuspendedOverlay && h != 0 {
		if m == WM_TIMER && w == ocrTimer {
			pollOCR()
			return 0
		}
		switch m {
		case WM_CLOSE, WM_COMMAND, WM_HOTKEY, WM_TIMER, wmFinishText:
			return 0
		}
		if (m >= 0x0100 && m <= 0x0109) || (m >= 0x0200 && m <= 0x020e) {
			return 0
		}
		return call(defWindow, h, m, w, l)
	}
	if result, handled := recSelectionProc(h, m, w, l); handled {
		return result
	}
	switch m {
	case 0x0006: // WM_ACTIVATE
		if w&0xffff == 0 && capturePickerAlt {
			capturePickerAlt = false
			refresh()
		}
		return call(defWindow, h, m, w, l)
	case wmFinishText:
		if editing && editH == w {
			commitText()
			refresh()
		}
		return 0
	case 0x0133, 0x0138: // WM_CTLCOLOREDIT / WM_CTLCOLORSTATIC
		if editH != 0 && l == editH {
			call(setBkMode, w, 1) // TRANSPARENT
			return call(stock, 5) // NULL_BRUSH: no native white background
		}
	case WM_COMMAND:
		if l == editH && editH != 0 && hi(w) == 0x300 && editing {
			readEditor()
			if active != nil {
				damage(textEditorDamage(*active))
			}
			return 0
		}
	case WM_MOUSEWHEEL:
		if a := inlineLong(); a != nil && (mode == "move" && !selectedStroke() || keyHeld(16)) {
			inlineLongNavigate(a.viewY - wheelSteps(hi(w))*max(40, sel.h()/5))
			return 0
		}
		if mode == "ocr" {
			return 0
		}
		if valid() && (mode != "move" || selectedStroke()) {
			if selectedStroke() && drag == 0 && active == nil {
				changeStrokeWidth(currentStrokeWidth() + wheelSteps(hi(w)))
			} else if mode == "text" {
				changeTextSize(wheelSteps(hi(w)) * 2)
			} else if mode == "number" {
				numberDiameter = clamp(numberDiameter+wheelSteps(hi(w))*2, 16, 96)
			} else if mode == "mosaic" {
				d := wheelSteps(hi(w))
				if mosaicBrushMode && call(getKeyState, 17)&0x8000 == 0 {
					mosaicBrushAdjust(d)
				} else {
					mosaicBlockAdjust(d)
				}
			} else {
				changeStrokeWidth(strokeWidth + wheelSteps(hi(w)))
			}
			refresh()
			return 0
		}
	case 0x0208: // middle button up
		if mode == "ocr" {
			return 0
		}
		if editing && editH != 0 {
			call(sendMessage, editH, 0x0302, 0, 0)
			call(setFocus, editH)
			return 0
		}
		if valid() && sel.has(lo(l), hi(l)) && !toolbar().has(lo(l), hi(l)) && !optionsRect().has(lo(l), hi(l)) {
			finish("pin")
			return 0
		}
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		var ps Paint
		dc := call(beginPaint, h, uintptr(unsafe.Pointer(&ps)))
		drawOverlay(dc, ps.R)
		call(endPaint, h, uintptr(unsafe.Pointer(&ps)))
		return 0
	case WM_TIMER:
		if w == refreshShotTimer {
			completeScreenshotRefresh()
			return 0
		}
		if w == ocrTimer {
			pollOCR()
			return 0
		}
		if w == 2 && editing && active != nil {
			caretVisible = !caretVisible
			damage(textEditorDamage(*active))
			return 0
		}
		if w == 1 {
			call(killTimer, h, 1)
			if valid() && drag == 0 && toolAt(hoverX, hoverY) >= 0 {
				tipVisible = true
				tipDamage()
			}
			return 0
		}
	case WM_SETCURSOR:
		if uint16(l) == 1 {
			var q Point
			call(getCursorPos, uintptr(unsafe.Pointer(&q)))
			cx, cy := int(q.X)-screenX, int(q.Y)-screenY
			cur := uintptr(32515)
			if mode == "ocr" && sel.has(cx, cy) && !toolbar().has(cx, cy) && !optionsRect().has(cx, cy) {
				cur = 32513
			} else if capturePickerAlt && !editing {
				cur = 32515
			} else if valid() && drag == 0 && (toolbar().has(cx, cy) || optionsRect().has(cx, cy)) {
				cur = 32512
			} else if objectValid() && expanded(objectBox(shapes[selectedObject]), ui(8)).has(cx, cy) {
				cur = 32646
				for _, j := range objectGrips {
					if expanded(objectGrip(objectBox(shapes[selectedObject]), j), 2).has(cx, cy) {
						switch j {
						case 5, 10:
							cur = 32642
						case 6, 9:
							cur = 32643
						case 1, 2:
							cur = 32644
						case 4, 8:
							cur = 32645
						}
						break
					}
				}
			} else if mode == "text" && (sel.has(cx, cy) || (editing && active != nil && textHit(*active, cx, cy) != 0)) {
				if editing && active != nil && textHit(*active, cx, cy) != 0 {
					switch textHit(*active, cx, cy) {
					case 1:
						cur = 32513
					case 2:
						cur = 32646
					case 3, 5:
						cur = resizeCursor(1, active.TextAngle)
					case 4, 6:
						cur = resizeCursor(3, active.TextAngle)
					case 7, 8:
						cur = resizeCursor(0, active.TextAngle)
					case 9, 10:
						cur = resizeCursor(2, active.TextAngle)
					case 11:
						cur = 32515
					}
				} else {
					cur = 32513
				}
			} else if mosaicBrushActive() && sel.has(cx, cy) {
				cur = 32515
			} else if valid() {
				e := edge(cx, cy)
				if editingPin != 0 {
					e = 0
				}
				switch e {
				case 1, 2:
					cur = 32644
				case 4, 8:
					cur = 32645
				case 5, 10:
					cur = 32642
				case 6, 9:
					cur = 32643
				default:
					if mode == "move" && sel.has(cx, cy) {
						if settings.Loupe && selectedObject < 0 {
							cur = 32515
						} else {
							cur = 32646
						}
					}
				}
			}
			call(setCursor, call(loadCursor, 0, cur))
			return 1
		}
	case WM_LBUTTONDOWN:
		x, y := clamp(lo(l), 0, sw), clamp(hi(l), 0, screenH)
		hoverX, hoverY = x, y
		if valid() && drag == 0 && toolbar().has(x, y) {
			toolAction(toolAt(x, y))
			return 0
		}
		if inlineLongClick(x, y) {
			return 0
		}
		if valid() && optionsRect().has(x, y) {
			if mode == "ocr" {
				ocrOptionClick(x)
				refresh()
				return 0
			}
			optionClick(x, y)
			refresh()
			return 0
		}
		if mode == "ocr" {
			if sel.has(x, y) && ocrResults == nil && len(ocrWords) > 0 {
				ocrStartX, ocrStartY = x, y
				ocrDrag = true
				ocrSelect(x, y)
				call(setCapture, h)
				damage(sel)
				damage(optionsRect())
			}
			return 0
		}
		if editing && active != nil {
			hit := textHit(*active, x, y)
			if hit != 0 {
				if hit == 1 {
					beginTextSelection(x, y)
				} else {
					beginTextTransform(hit, x, y)
				}
				return 0
			}
		}
		// In text mode, a single mouse-down inside the selection is sufficient.
		// Commit the previous editor, then route THIS click to the next text
		// box (or create one). No second click and no mouse drag required.
		if mode == "text" && valid() && sel.has(x, y) && (editing || call(getKeyState, 18)&0x8000 == 0) {
			commitText()
			finishPolyline()
			resetObject()
			if j := hitShape(x, y, true); j >= 0 {
				reopenTextAt(j, x, y)
			} else {
				startTextAt(x, y)
			}
			refresh()
			return 0
		}
		wasEditing := editing
		commitText()
		if wasEditing {
			// A click outside the selection confirms without destroying it.
			refresh()
			return 0
		}
		if mode == "polyline" && valid() && sel.has(x, y) && edge(x, y) == 0 && call(getKeyState, 18)&0x8000 == 0 {
			addPolylinePoint(x, y)
			refresh()
			return 0
		}
		finishPolyline()
		if (editingPin != 0 || inlineLong() != nil) && !sel.has(x, y) {
			return 0
		}
		if captureBase != nil && !sel.has(x, y) && edge(x, y) == 0 {
			restoreBase()
			sel = Rect{}
			shapes = nil
			clearHistory()
		}
		startX, startY = x, y
		before = sel
		if valid() && (mode == "move" || call(getKeyState, 18)&0x8000 != 0) {
			if beginObjectAt(x, y) {
				return 0
			}
		} else if valid() && editableStroke(mode) && sel.has(x, y) {
			// Existing strokes and the visible handles remain interactive in drawing mode.
			if selectedStroke() {
				for _, grip := range objectGrips {
					if expanded(objectGrip(objectBox(shapes[selectedObject]), grip), 2).has(x, y) && beginObjectAt(x, y) {
						return 0
					}
				}
			}
			if j := hitShape(x, y, false); j >= 0 && editableStroke(shapes[j].Kind) && (shapes[j].Kind == mode || selectedStroke() && j == selectedObject) {
				if beginObjectAt(x, y) {
					return 0
				}
			}
		}
		resetObject()

		if inlineLong() == nil && valid() && captureBase == nil && edge(x, y) != 0 && !((mode == "text" || mode == "number" || mosaicBrushActive()) && sel.has(x, y)) {
			drag = 16 + edge(x, y)
		} else if valid() && sel.has(x, y) {
			if mode == "move" {
				if captureBase != nil || inlineLong() != nil {
					return 0
				}
				drag = 2
			} else if mode == "erase" {
				if j := hitShape(x, y, false); j >= 0 {
					recordChange()
					shapes = append(shapes[:j], shapes[j+1:]...)
				}
				refresh()
				return 0
			} else if mode == "text" {
				if j := hitShape(x, y, true); j >= 0 {
					reopenTextAt(j, x, y)
				} else {
					startTextAt(x, y)
				}
				return 0
			} else {
				drag = 3
				active = &Shape{Kind: mode, Pts: []Point{{int32(x), int32(y)}, {int32(x), int32(y)}}, C: strokeColor, Width: strokeWidth, Filled: fillShapes}
				if mode == "mosaic" {
					configureRedaction(active)
				} else if mode == "number" {
					active.Number = nextAnnotationNumber(shapes, numberStart)
					active.NumberGroup = numberGroup
					active.Width = numberDiameter
					active.Pts = active.Pts[:1]
					recordChange()
					shapes = append(shapes, *active)
					active = nil
					drag = 0
					refresh()
					return 0
				}
			}
		} else {
			drag = 1
			autoRect = Rect{}
			autoRect = findAuto(x, y)
			sel = rect(x, y, 0, 0)
			shapes = nil
			clearHistory()
			mode = "move"
		}
		call(setCapture, h)
		refresh()
		return 0
	case WM_MOUSEMOVE:
		x, y := clamp(lo(l), 0, sw), clamp(hi(l), 0, screenH)
		oldX, oldY, oldSel := hoverX, hoverY, sel
		hoverX, hoverY = x, y
		if oldX != x || oldY != y {
			capturePickerApplied = false
		}
		if mode == "ocr" && ocrDrag {
			ocrSelect(x, y)
			damage(optionsRect())
			return 0
		}
		if textTransform != 0 {
			updateTextTransform(x, y)
			return 0
		}
		if textSelecting {
			updateTextSelection(x, y)
			return 0
		}
		if drag == 4 {
			if objectValid() {
				old := shapeBounds(&shapes[selectedObject])
				applyDrag(x, y)
				damage(expanded(old, ui(10)))
				damage(expanded(shapeBounds(&shapes[selectedObject]), ui(10)))
			}
			return 0
		}
		if drag == 3 && active != nil {
			old := shapeBounds(active)
			applyDrag(x, y)
			damage(old)
			damage(shapeBounds(active))
			return 0
		}
		applyDrag(x, y)
		refreshMotion(oldX, oldY, oldSel)
		return 0
	case WM_LBUTTONUP:
		if mode == "ocr" && ocrDrag {
			ocrSelect(lo(l), hi(l))
			ocrDrag = false
			call(releaseCapture)
			refresh()
			return 0
		}
		if textTransform != 0 {
			updateTextTransform(lo(l), hi(l))
			textTransform = 0
			call(releaseCapture)
			call(setFocus, editH)
			refresh()
			return 0
		}
		if textSelecting {
			updateTextSelection(lo(l), hi(l))
			textSelecting = false
			call(releaseCapture)
			return 0
		}
		if drag != 0 {
			applyDrag(clamp(lo(l), 0, sw), clamp(hi(l), 0, screenH))
			if drag == 1 && abs(lo(l)-startX) <= 2 && abs(hi(l)-startY) <= 2 && autoRect.w() > 1 {
				sel = autoRect
			}
			if drag == 4 {
				finishObjectDrag()
			}
			if drag == 3 && active != nil {
				if !isRedactRect(active.Kind) || (active.Pts[0].X != active.Pts[len(active.Pts)-1].X && active.Pts[0].Y != active.Pts[len(active.Pts)-1].Y) {
					recordChange()
					shapes = append(shapes, *active)
					if editableStroke(active.Kind) {
						selectedObject = len(shapes) - 1
					}
				}
				active = nil
			}
			drag = 0
			call(releaseCapture)
			refresh()
		}
		return 0
	case WM_LBUTTONDBLCLK:
		if mode == "ocr" {
			return overlayProc(h, WM_LBUTTONDOWN, w, l)
		}
		if (mosaicBrushActive() || mode == "number") && valid() && sel.has(lo(l), hi(l)) && !toolbar().has(lo(l), hi(l)) && !optionsRect().has(lo(l), hi(l)) {
			return overlayProc(h, WM_LBUTTONDOWN, w, l)
		}
		if editing && active != nil && textHit(*active, lo(l), hi(l)) == 1 {
			selectEditorWord(lo(l), hi(l))
			return 0
		}
		if mode == "polyline" && active != nil {
			finishPolyline()
			refresh()
			return 0
		}
		if !editing && selectedObject >= 0 {
			return 0
		}
		if !editing && mode == "move" && valid() && sel.has(lo(l), hi(l)) && !toolbar().has(lo(l), hi(l)) && !optionsRect().has(lo(l), hi(l)) {
			drag = 0
			call(releaseCapture)
			finish("copy")
		}
		return 0
	case 0x0215: // WM_CAPTURECHANGED
		if ocrDrag {
			ocrDrag = false
			refresh()
		}
		if drag == 4 {
			abortObjectDrag()
		}
		textTransform = 0
		textSelecting = false
		if drag != 0 {
			drag = 0
			active = nil
			refresh()
		}
		return 0
	case WM_RBUTTONUP:
		if mode == "ocr" {
			stopOCR()
			mode = "move"
			refresh()
			return 0
		}
		if mode == "polyline" && active != nil {
			finishPolyline()
			refresh()
			return 0
		}
		if editing {
			commitText()
			refresh()
		} else if selectedObject >= 0 {
			resetObject()
			refresh()
			return 0
		} else if valid() && mode != "move" {
			mode = "move"
			refresh()
			return 0
		} else if valid() {
			if editingPin != 0 || inlineLong() != nil {
				endCapture()
				return 0
			}
			restoreBase()
			sel = Rect{}
			shapes = nil
			clearHistory()
			mode = "move"
			drag = 0
			refresh()
		} else {
			endCapture()
		}
		return 0
	case WM_CHAR:
		if editing && editH != 0 {
			// A single source of truth: route characters through native EDIT.
			call(setFocus, editH)
			call(sendMessage, editH, WM_CHAR, w, l)
			return 0
		}
	case 0x0105, 0x0101: // SYSKEYUP / KEYUP
		if w == 18 {
			old := loupeBounds(hoverX, hoverY)
			capturePickerAlt = false
			capturePickerApplied = false
			damage(old)
			return 0
		}
	case 0x0106: // SYSCHAR: do not activate a menu or beep for color shortcuts
		if !editing && captureLensVisible() && (w == 67 || w == 99 || w == 87 || w == 119 || w == 65 || w == 97 || w == 83 || w == 115 || w == 68 || w == 100) {
			return 0
		}
	case WM_KEYDOWN, 0x0104: // KEYDOWN / SYSKEYDOWN
		ctrl := keyHeld(17)
		if editing && editH != 0 {
			if m != WM_KEYDOWN {
				return call(defWindow, h, m, w, l)
			}
			if w == 27 && !imeComposing(editH) {
				commitText()
				refresh()
				return 0
			}
			call(setFocus, editH)
			call(sendMessage, editH, WM_KEYDOWN, w, l)
			return 0
		}
		if mode == "ocr" {
			switch {
			case w == 27 || ctrl && w == 79:
				stopOCR()
				mode = "move"
				refresh()
			case ctrl && w == 65:
				ocrAll()
			case ctrl && w == 67 || w == 13:
				ocrCopy()
			}
			return 0
		}
		if a := inlineLong(); a != nil {
			switch w {
			case 33:
				inlineLongNavigate(a.viewY - sel.h()*4/5)
				return 0
			case 34:
				inlineLongNavigate(a.viewY + sel.h()*4/5)
				return 0
			case 36:
				inlineLongNavigate(0)
				return 0
			case 35:
				inlineLongNavigate(a.result.H)
				return 0
			case 37, 38, 39, 40, 116, 188, 190:
				return 0
			case 82:
				if !ctrl {
					return 0
				}
			case 65:
				if ctrl {
					return 0
				}
			}
		}
		if ctrl && w == 82 && keyHeld(16) && valid() && editingPin == 0 && drag == 0 {
			startSelectedRecording()
			return 0
		}
		if ctrl && w == 79 && valid() {
			toolAction(ocrTool)
			return 0
		}
		if w == 18 {
			if !capturePickerAlt {
				capturePickerAlt = true
				if x, y, ok := cursorCapturePoint(); ok {
					hoverX, hoverY = x, y
				}
				damage(loupeBounds(hoverX, hoverY))
			}
			return 0
		}
		if w == 16 && captureLensVisible() && !ctrl && freshKey(l) {
			pickerRGB = !pickerRGB
			damage(loupeBounds(hoverX, hoverY))
			return 0
		}
		if w == 67 && freshKey(l) {
			action := pickerCommand(captureLensVisible(), ctrl, capturePickerAlt || keyHeld(18), valid() && pickerBrushMode(mode), drag != 0)
			if action != 0 {
				captureColor(action == 2)
				return 0
			}
		}
		if !ctrl && drag == 0 && (w == 87 || w == 65 || w == 83 || w == 68) {
			x, y, ok := cursorCapturePoint()
			if ok {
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
				call(p(u, "SetCursorPos"), i(screenX+clamp(x, 0, sw-1)), i(screenY+clamp(y, 0, screenH-1)))
			}
			return 0
		}
		if m != WM_KEYDOWN {
			return call(defWindow, h, m, w, l)
		}
		if objectKey(w, ctrl) {
			return 0
		}
		switch {
		case w == 13 && mode == "polyline" && active != nil:
			finishPolyline()
			refresh()
			return 0
		case w == 82 && !ctrl && editingPin == 0 && lastRegion.w() > 1:
			finishPolyline()
			restoreBase()
			sel = rect(clamp(int(lastRegion.L)-screenX, 0, sw-2), clamp(int(lastRegion.T)-screenY, 0, screenH-2), lastRegion.w(), lastRegion.h())
			sel.R = int32(min(int(sel.R), sw))
			sel.B = int32(min(int(sel.B), screenH))
			shapes = nil
			clearHistory()
			mode = "move"
			refresh()
			return 0
		case w == 188 || w == 190:
			finishPolyline()
			step := -1
			if w == 190 {
				step = 1
			}
			replay(step)
			return 0
		case ctrl && w >= 49 && w <= 57:
			toolAction(int(w) - 49)
			return 0
		case !ctrl && w >= 37 && w <= 40 && !valid():
			d := 1
			if call(getKeyState, 16)&0x8000 != 0 {
				d = 10
			}
			x, y := hoverX, hoverY
			switch w {
			case 37:
				x -= d
			case 38:
				y -= d
			case 39:
				x += d
			case 40:
				y += d
			}
			call(p(u, "SetCursorPos"), i(screenX+clamp(x, 0, sw-1)), i(screenY+clamp(y, 0, screenH-1)))
			return 0
		case w == 116 && editingPin == 0 && captureBase == nil && valid():
			refreshScreenshot()
			return 0
		case w == 32 && editingPin != 0:
			finish("apply")
			return 0
		case w == 27:
			endCapture()
			return 0
		case (w == 13 || ctrl && w == 67) && valid():
			if w == 13 && editingPin != 0 {
				finish("apply")
			} else {
				finish("copy")
			}
			return 0
		case ctrl && w == 83 && valid():
			if call(getKeyState, 16)&0x8000 != 0 {
				finish("quick")
			} else {
				finish("save")
			}
			return 0
		case (w == 114 || ctrl && (w == 80 || w == 84)) && valid():
			finish("pin")
			return 0
		case ctrl && w == 90 && call(getKeyState, 16)&0x8000 != 0:
			active = nil
			resetObject()
			if len(shapes) > 0 {
				recordChange()
				shapes = nil
			}
			refresh()
			return 0
		case ctrl && w == 90:
			toolAction(undoTool)
			return 0
		case ctrl && w == 89:
			toolAction(redoTool)
			return 0
		case ctrl && w == 65:
			if editingPin != 0 {
				return 0
			}
			restoreBase()
			sel = rect(0, 0, sw, screenH)
			shapes = nil
			clearHistory()
			refresh()
			return 0
		case w >= 37 && w <= 40 && valid():
			if captureBase != nil {
				return 0
			}
			d := 1
			if call(getKeyState, 16)&0x8000 != 0 {
				d = 10
			}
			dx, dy := 0, 0
			switch w {
			case 37:
				dx = -d
			case 38:
				dy = -d
			case 39:
				dx = d
			case 40:
				dy = d
			}
			if ctrl {
				sel.R = int32(clamp(int(sel.R)+dx, int(sel.L)+2, sw))
				sel.B = int32(clamp(int(sel.B)+dy, int(sel.T)+2, screenH))
			} else {
				dx = clamp(dx, -int(sel.L), sw-int(sel.R))
				dy = clamp(dy, -int(sel.T), screenH-int(sel.B))
				sel = rect(int(sel.L)+dx, int(sel.T)+dy, sel.w(), sel.h())
				shiftShapes(shapes, int32(dx), int32(dy))
				for _, v := range undoHistory {
					shiftShapes(v, int32(dx), int32(dy))
				}
				for _, v := range redoHistory {
					shiftShapes(v, int32(dx), int32(dy))
				}
			}
			revision++
			refresh()
			return 0
		case w == 9 && !valid():
			detectElements = !detectElements
			autoRect = findAuto(hoverX, hoverY)
			refresh()
			return 0
		case w == 9:
			resetObject()
			if mode == "rect" {
				mode = "ellipse"
			} else if mode == "ellipse" {
				mode = "rect"
			} else if mode == "arrow" {
				mode = "line"
			} else if mode == "line" {
				mode = "arrow"
			}
		case w == 219 || w == 221:
			if mode != "move" || selectedStroke() {
				d := 1
				if w == 219 {
					d = -1
				}
				if selectedStroke() {
					changeStrokeWidth(currentStrokeWidth() + d)
				} else if mode == "text" {
					changeTextSize(d * 2)
				} else if mode == "mosaic" {
					if mosaicBrushMode {
						mosaicBrushAdjust(d)
					} else {
						mosaicBlockAdjust(d)
					}
				} else {
					changeStrokeWidth(strokeWidth + d)
				}
			}
		case w == 49:
			finishPolyline()
			resetObject()
			mode = "move"
		case w == 50:
			finishPolyline()
			resetObject()
			mode = "rect"
		case w == 51:
			finishPolyline()
			resetObject()
			mode = "ellipse"
		case w == 52:
			finishPolyline()
			resetObject()
			mode = "arrow"
		case w == 53:
			finishPolyline()
			resetObject()
			mode = "free"
		case w == 54:
			finishPolyline()
			resetObject()
			mode = "text"
		}
		refresh()
		return 0
	case WM_CLOSE:
		endCapture()
		return 0
	}
	return call(defWindow, h, m, w, l)
}
func newPin(b *Bitmap, x, y int) uintptr {
	if b == nil {
		return 0
	}
	w, h := b.W, b.H
	vh := int(call(getMetric, 79))
	vw := int(call(getMetric, 78))
	if vw < 1 {
		vw = 1920
	}
	if vh < 1 {
		vh = 1080
	}
	if w > vw || h > vh {
		scale := min(vw*1000/w, vh*1000/h)
		w = max(1, w*scale/1000)
		h = max(1, h*scale/1000)
	}
	sx := int(int32(call(getMetric, 76)))
	sy := int(int32(call(getMetric, 77)))
	x = clamp(x, sx, sx+vw-min(w, 40))
	y = clamp(y, sy, sy+vh-min(h, 40))
	ox, oy, ow, oh := pinOuter(x, y, w, h)
	hw := call(createWindow, WS_EX_TOPMOST|WS_EX_TOOLWINDOW|WS_EX_LAYERED, str("SnipDeskPin"), str("SnipDesk 贴图"), WS_POPUP, i(ox), i(oy), i(ow), i(oh), 0, 0, inst, 0)
	if hw == 0 {
		b.free()
		alert("无法创建贴图窗口。")
		return 0
	}
	alpha := settings.PinOpacity * 255 / 100
	pins[hw] = &Pin{B: b, W: w, H: h, Alpha: alpha, Group: currentGroup}
	if call(setLayered, hw, 0, i(alpha), 2) == 0 {
		call(destroyWindow, hw)
		alert("无法设置贴图透明度，贴图创建失败。")
		return 0
	}
	call(showWindow, hw, 5)
	call(setForeground, hw)
	call(updateWindow, hw)
	call(p(sh, "DragAcceptFiles"), hw, 1)
	return hw
}
func pinLast() {
	if saving {
		return
	}
	if overlay != 0 {
		commitText()
		if valid() {
			finish("pin")
		}
		return
	}
	b := fromClipboard()
	if b == nil {
		var paths []string
		b, paths = otherClipboard()
		if len(paths) > 0 {
			var q Point
			call(getCursorPos, uintptr(unsafe.Pointer(&q)))
			pasteFiles(paths, int(q.X), int(q.Y))
			return
		}
	}
	if b == nil && last != nil {
		b = last.clone()
	}
	if b == nil {
		alert("剪贴板中没有支持的图片，也没有本次运行的历史截图。请先按截图快捷键。")
		return
	}
	var q Point
	call(getCursorPos, uintptr(unsafe.Pointer(&q)))
	newPin(b, int(q.X), int(q.Y))
}
func menuItem(m uintptr, id int, s string) { call(appendMenu, m, 0, i(id), str(s)) }
func popup(h uintptr, items []string, base int) int {
	m := call(createMenu)
	if m == 0 {
		return 0
	}
	defer call(destroyMenu, m)
	for j, s := range items {
		if s == "-" {
			call(appendMenu, m, 0x800, 0, 0)
		} else {
			menuItem(m, base+j, s)
		}
	}
	var q Point
	call(getCursorPos, uintptr(unsafe.Pointer(&q)))
	call(setForeground, h)
	r := call(trackMenu, m, 0x100|0x2, i(int(q.X)), i(int(q.Y)), 0, h, 0)
	call(postMessage, h, 0, 0, 0)
	return int(r)
}
func pinProc(h, m, w, l uintptr) uintptr {
	pin := pins[h]
	if pin == nil {
		return call(defWindow, h, m, w, l)
	}
	switch m {
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		var ps Paint
		dc := call(beginPaint, h, uintptr(unsafe.Pointer(&ps)))
		paintPin(dc, pin)
		call(endPaint, h, uintptr(unsafe.Pointer(&ps)))
		return 0
	case 0x0006: // WM_ACTIVATE
		focused := w&0xffff != 0
		if !focused && pinLensOwner == h {
			hidePinLens()
		}
		if pin.Focused != focused {
			pin.Focused = focused
			call(invalidate, h, 0, 0)
		}
		return call(defWindow, h, m, w, l)
	case WM_LBUTTONDOWN:
		if pinLensOwner == h {
			hidePinLens()
		}
		call(setFocus, h)
		call(setCapture, h)
		call(getCursorPos, uintptr(unsafe.Pointer(&pin.Start)))
		call(getWindowRect, h, uintptr(unsafe.Pointer(&pin.Origin)))
		pin.Dragging = true
		return 0
	case WM_MOUSEMOVE:
		if pin.Dragging {
			var q Point
			call(getCursorPos, uintptr(unsafe.Pointer(&q)))
			call(setWindowPos, h, 0, i(int(pin.Origin.L+q.X-pin.Start.X)), i(int(pin.Origin.T+q.Y-pin.Start.Y)), 0, 0, 0x15)
		} else if pin.Focused && (keyHeld(18) || pinLensOwner == h) {
			updatePinLens(h, pin, false)
		}
		return 0
	case WM_LBUTTONUP:
		if pin.Dragging {
			pin.Dragging = false
			call(releaseCapture)
		}
		return 0
	case WM_MOUSEWHEEL:
		delta := hi(w)
		if delta == 0 {
			return 0
		}
		if w&8 != 0 {
			a := pin.Alpha
			if delta > 0 {
				a += 20
			} else {
				a -= 20
			}
			pin.Alpha = clamp(a, 50, 255)
			call(setLayered, h, 0, i(pin.Alpha), 2)
			return 0
		}
		scale := 1.15
		if delta < 0 {
			scale = 1 / scale
		}
		nw, nh := max(20, int(float64(pin.W)*scale+0.5)), max(20, int(float64(pin.H)*scale+0.5))
		if nw > 16000 || nh > 16000 {
			return 0
		}
		var r Rect
		call(getWindowRect, h, uintptr(unsafe.Pointer(&r)))
		mx, my := lo(l), hi(l)
		nx := pinZoomOrigin(mx, int(r.L), pin.W, nw)
		ny := pinZoomOrigin(my, int(r.T), pin.H, nh)
		pin.W, pin.H = nw, nh
		call(setWindowPos, h, 0, i(nx), i(ny), i(nw+2*pinFrame), i(nh+2*pinFrame), 0x14)
		call(invalidate, h, 0, 0)
		return 0
	case 0x0215:
		pin.Dragging = false
		return 0
	case 0x0233:
		paths := dropPaths(w)
		call(p(sh, "DragFinish"), w)
		var q Point
		call(getCursorPos, uintptr(unsafe.Pointer(&q)))
		pasteFiles(paths, int(q.X), int(q.Y))
		return 0
	case WM_LBUTTONDBLCLK:
		if call(getKeyState, 16)&0x8000 != 0 {
			thumbPin(h, pin)
		} else {
			pin.Hidden = true
			call(showWindow, h, 0)
		}
		return 0
	case WM_RBUTTONUP:
		if pinLensOwner == h {
			hidePinLens()
		}
		switch choice := pinContextMenu(h); choice {
		case 200:
			if !clipboard(pin.B) {
				alert("剪贴板正忙，请重试。")
			}
		case 201:
			savePNG(pin.B)
		case 202:
			pin.Thumb = false
			sizePin(h, pin, pin.B.W, pin.B.H)
		case 203:
			pin.Alpha = 255
			call(setLayered, h, 0, 255, 2)
		case 204:
			editPin(h, pin)
		case 205, 206, 207, 208:
			transformPin(h, pin, choice-204)
		case 209:
			thumbPin(h, pin)
		case 210:
			clickThrough(h, pin, !pin.Through)
		case 211:
			updatePinLens(h, pin, true)
		case 212:
			n := popup(h, []string{"第 1 组", "第 2 组", "第 3 组", "第 4 组", "第 5 组"}, 820)
			if n >= 820 && n <= 824 {
				pin.Group = n - 819
				setGroup(currentGroup)
			}
		case 213:
			pin.Hidden = true
			call(showWindow, h, 0)
		case 214:
			call(destroyWindow, h)
		}
		return 0
	case WM_TIMER:
		if w == pinLensTimer {
			updatePinLens(h, pin, false)
			return 0
		}
	case 0x0101, 0x0105:
		if w == 18 {
			if pinLensOwner == h && !pinLensArmed {
				hidePinLens()
			}
			return 0
		}
	case 0x0106:
		if w == 67 || w == 99 {
			return 0
		}
	case WM_KEYDOWN, 0x0104:
		if w == 18 {
			updatePinLens(h, pin, false)
			return 0
		}
		if w == 16 && pinLensVisible(h) && !keyHeld(17) && freshKey(l) {
			pickerRGB = !pickerRGB
			if pinLens != 0 {
				call(invalidate, pinLens, 0, 0)
			}
			return 0
		}
		if w == 67 && !keyHeld(17) && freshKey(l) && pinLensVisible(h) {
			copyPinColor(h, pin)
			return 0
		}
		if pinLensVisible(h) && !keyHeld(17) && (w == 87 || w == 65 || w == 83 || w == 68) {
			var r Rect
			call(getWindowRect, h, uintptr(unsafe.Pointer(&r)))
			movePickerCursor(w, int(r.L)+pinFrame, int(r.T)+pinFrame, int(r.R)-pinFrame, int(r.B)-pinFrame)
			updatePinLens(h, pin, false)
			return 0
		}
		if w == 27 && pinLensOwner == h {
			hidePinLens()
			return 0
		}
		if m != WM_KEYDOWN {
			return call(defWindow, h, m, w, l)
		}
		if pinKey(h, pin, w) {
			if pinLensOwner == h {
				if current := pins[h]; current != nil {
					updatePinLens(h, current, false)
					if pinLensVisible(h) {
						call(invalidate, pinLens, 0, 0)
					}
				}
			}
			return 0
		}
	case WM_CLOSE:
		call(destroyWindow, h)
		return 0
	case WM_DESTROY:
		if pinLensOwner == h {
			hidePinLens()
		}
		pin.GrayOriginal.free()
		pin.B.free()
		delete(pins, h)
		return 0
	}
	return call(defWindow, h, m, w, l)
}

type Notify struct {
	Size                uint32
	H                   uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	Version             uint32
	InfoTitle           [64]uint16
	InfoFlags           uint32
	Guid                [16]byte
	BalloonIcon         uintptr
}

var ni Notify
var taskbarMessage uintptr
var iconHandle, smallIconHandle uintptr
var hotCapture, hotPin string

var trayRetryCount int

func trayAdd() {
	if call(shellNotify, 0, uintptr(unsafe.Pointer(&ni))) == 0 {
		if isStartupLaunch() && (trayRetryCount == 0 || trayRetryCount == 150) {
			startupTrace(fmt.Sprintf("托盘注册失败，重试次数 %d", trayRetryCount))
		}
		if trayRetryCount < 150 {
			call(setTimer, mainH, 12, 2000, 0)
		}
	} else {
		if isStartupLaunch() {
			startupTrace("托盘注册成功")
		}
		trayRetryCount = 0
		call(killTimer, mainH, 12)
	}
}

const snipHelp = "SnipDesk 46.0\n截图及贴图快捷键可在首选项自定义。长截图：选区工具栏点击滚动长截图，手动向上或向下滚动，完成后直接回到原截图工具栏，滚轮浏览，Shift+滚轮在标注时浏览，保存、复制或贴图完整长图。截图选区工具栏点击录屏直接录制（含标注），录屏工具栏直接使用标注工具，Esc 或右键恢复鼠标操作，麦克风默认关闭，点击控制条的麦克风按钮可录音（MP4，最长24小时，每小时分段）；保存成功关闭截图，丢弃返回截图；选中已画标注可调整线宽；托盘右键亦可录屏；Ctrl+Alt+F9 暂停/继续，Ctrl+Alt+F10 停止。截图选区内无工具时自动取色，Alt 手动唤出放大镜；Ctrl+O 识别文字，水印按钮实时预览文本水印，框选后 Ctrl+C 复制文字，Shift 切换 HEX/RGB，C 复制颜色，标注时 Alt+C 应用屏幕颜色，WASD 微调光标；逗号/句号回放历史；Ctrl+1~9 切换工具；Enter 复制，Ctrl+S 保存，Esc 退出。贴图蓝色边框表示激活，灰色表示未激活。贴图 Space 编辑，1/2 旋转，3/4 镜像，滚轮缩放，Ctrl+滚轮透明度，双击隐藏，Shift+双击缩略图。备份、恢复、解除穿透及关闭全部贴图在首选项的贴图页。"

func trayMenu() {
	if rec != nil {
		if !rec.hidden {
			call(setForeground, rec.h)
		}
		return
	}
	if saving {
		return
	}
	if prefH != 0 {
		preferences()
		return
	}
	m := call(createMenu)
	if m == 0 {
		return
	}
	defer call(destroyMenu, m)
	groups := call(createMenu)
	for _, item := range trayItems(hotCapture, hotPin, settings.DelaySeconds) {
		switch item.ID {
		case 0:
			call(appendMenu, m, 0x800, 0, 0)
		case trayGroupMenu:
			if groups != 0 {
				menuItem(groups, trayShowGroup, "显示当前组")
				menuItem(groups, trayHideGroup, "隐藏当前组")
				call(appendMenu, groups, 0x800, 0, 0)
				for n := 1; n <= 5; n++ {
					flags := uintptr(0)
					if n == currentGroup {
						flags = 8
					}
					call(appendMenu, groups, flags, i(trayGroupFirst+n-1), str(fmt.Sprintf("第 %d 组", n)))
				}
				if call(appendMenu, m, 0x10, groups, str(item.Label)) == 0 {
					call(destroyMenu, groups)
				}
			}
		default:
			menuItem(m, item.ID, item.Label)
		}
	}
	var q Point
	call(getCursorPos, uintptr(unsafe.Pointer(&q)))
	call(setForeground, mainH)
	selected := int(call(trackMenu, m, 0x102, i(int(q.X)), i(int(q.Y)), 0, mainH, 0))
	call(postMessage, mainH, 0, 0, 0)
	switch selected {
	case trayCapture:
		capture()
	case trayRecord:
		startRecorderSelection()
	case trayDelay:
		call(setTimer, mainH, 11, i(settings.DelaySeconds*1000), 0)
	case trayPin:
		pinLast()
	case trayOpen:
		openImageFile()
	case trayHistory:
		historyMenu()
	case trayShowGroup:
		showGroup()
	case trayHideGroup:
		hideGroup()
	case trayPrefs:
		preferences()
	case trayExit:
		call(destroyWindow, mainH)
	default:
		if selected >= trayGroupFirst && selected < trayGroupFirst+5 {
			setGroup(selected - trayGroupFirst + 1)
		}
	}
}
func mainProc(h, m, w, l uintptr) uintptr {
	if taskbarMessage != 0 && m == taskbarMessage {
		trayRetryCount = 0
		trayAdd()
		return 0
	}
	switch m {
	case WM_TIMER:
		if w == 12 {
			trayRetryCount++
			if trayRetryCount >= 150 {
				call(killTimer, h, 12)
			}
			trayAdd()
			return 0
		}
		if w == 11 {
			call(killTimer, h, 11)
			capture()
			return 0
		}
	case WM_HOTKEY:
		if prefH != 0 || refreshShotPending || wmH != 0 || rec != nil || (longShot != nil && inlineLong() == nil) || recorderPicking {
			return 0
		}
		switch w {
		case 1, 3:
			capture()
		case 2, 4:
			if overlay != 0 {
				if valid() && mode != "ocr" {
					finish("pin")
				}
			} else {
				pinLast()
			}
		case 5:
			if editingPin == 0 {
				togglePins()
			}
		case 6:
			if editingPin == 0 {
				toggleThrough()
			}
		case 7:
			if overlay == 0 && !saving {
				call(setTimer, mainH, 11, i(settings.DelaySeconds*1000), 0)
			}
		}
		return 0
	case WM_TRAY:
		if wmH != 0 {
			call(setForeground, wmH)
			return 0
		}
		switch l & 0xffff {
		case WM_LBUTTONUP:
			if settings.TrayClick {
				capture()
			}
		case WM_RBUTTONUP:
			trayMenu()
		}
		return 0
	case 0x11: // WM_QUERYENDSESSION
		return 1
	case 0x16: // WM_ENDSESSION
		if w != 0 && settings.Backup {
			_ = autoBackupPins()
		}
		return 0
	case WM_CLOSE:
		call(destroyWindow, h)
		return 0
	case WM_DESTROY:
		if longShot != nil {
			closeScroll(false)
		}
		if rec != nil {
			if rec.job != nil && rec.state >= 1 && rec.state <= 3 {
				rec.job.stop.Store(true)
				result := <-rec.job.result
				rec.result = &result
			}
			rec.preserve = true   // preserve completed recordings on application exit
			rec.returnOverlay = 0 // application shutdown must not resume the editor
			recSuspendedOverlay = 0
			recClose(rec)
		}
		if prefH != 0 {
			call(destroyWindow, prefH)
		}
		if settings.Backup {
			if e := autoBackupPins(); e != nil {
				alert("退出时贴图备份失败：" + e.Error())
			}
		}
		clearShots()
		endCapture()
		if pinLens != 0 {
			call(destroyWindow, pinLens)
			pinLens = 0
		}
		if pinLensBuffer != nil {
			pinLensBuffer.free()
			pinLensBuffer = nil
		}
		for hw := range pins {
			call(destroyWindow, hw)
		}
		last.free()
		for _, f := range textFonts {
			call(deleteObj, f)
		}
		for _, b := range iconCache {
			b.free()
		}
		unregisterKeys()
		call(shellNotify, 2, uintptr(unsafe.Pointer(&ni)))
		call(postQuit, 0)
		return 0
	}
	return call(defWindow, h, m, w, l)
}
func register(name string, proc uintptr, cursor int) bool {
	wc := WndClass{Size: uint32(unsafe.Sizeof(WndClass{})), Style: 8, Proc: proc, Instance: inst, Icon: iconHandle, Cursor: call(loadCursor, 0, i(cursor)), Class: str(name), IconSm: smallIconHandle}
	return call(regClass, uintptr(unsafe.Pointer(&wc))) != 0
}
func main() {
	runtime.LockOSThread()
	loadSettings()
	if isStartupLaunch() {
		startupTrace("收到 Windows 登录启动请求")
	}
	defer runtime.UnlockOSThread()
	defer closeSmoothGraphics()
	defer freeUIVectors()
	defer func() {
		for _, f := range uiFonts {
			call(deleteObj, f)
		}
	}()
	dpi := p(u, "SetProcessDpiAwarenessContext")
	if dpi.Find() != nil || call(dpi, i(-4)) == 0 {
		fallback := p(shcore, "SetProcessDpiAwareness")
		if fallback.Find() != nil || call(fallback, 2) != 0 {
			old := p(u, "SetProcessDPIAware")
			if old.Find() == nil {
				call(old)
			}
		}
	}
	_, _, e := createMutex.Call(0, 0, str("Local\\SnipDesk_SingleInstance_2026"))
	if e == syscall.Errno(183) {
		if isStartupLaunch() {
			startupTrace("已有实例运行，退出重复实例")
			return
		}
		alert("SnipDesk 已在运行，请查看右下角系统托盘。 ")
		return
	}
	migrateStartupPath()
	inst = call(getModule, 0)
	iconHandle = call(p(u, "LoadImageW"), inst, 101, 1, 0, 0, 0x40)
	if iconHandle == 0 {
		iconHandle = call(loadIcon, 0, 32512)
	}
	smallIconHandle = call(p(u, "LoadImageW"), inst, 101, 1, call(getMetric, 49), call(getMetric, 50), 0)
	if smallIconHandle == 0 {
		smallIconHandle = iconHandle
	}
	font = makeFont(15)
	smallFont = makeFont(14)
	annotFont = makeFont(24)
	defer call(deleteObj, font)
	defer call(deleteObj, smallFont)
	defer call(deleteObj, annotFont)
	if !register("SnipDeskScroll", syscall.NewCallback(scrollProc), 32512) || !register("SnipDeskRecLive", recLiveCB, 32515) || !register("SnipDeskRecorder", recPanelCB, 32512) || !register("SnipDeskRecBorder", recBorderCB, 32512) || !register("SnipDeskWatermark", watermarkCB, 32512) || !register("SnipDeskPreferences", prefProcCB, 32512) || !register("SnipDeskMain", syscall.NewCallback(mainProc), 32512) || !register("SnipDeskOverlay", syscall.NewCallback(overlayProc), 32515) || !register("SnipDeskPin", syscall.NewCallback(pinProc), 32512) || !register("SnipDeskColorLens", syscall.NewCallback(pinLensProc), 32512) {
		alert("无法初始化窗口类。")
		return
	}
	mainH = call(createWindow, WS_EX_TOOLWINDOW, str("SnipDeskMain"), str("SnipDesk"), 0, 0, 0, 0, 0, 0, 0, inst, 0)
	if mainH == 0 {
		if isStartupLaunch() {
			startupTrace("主窗口初始化失败")
		}
		alert("无法初始化应用。")
		return
	}
	if e := registerKeys(settings, false); e != nil && isStartupLaunch() {
		startupTrace("快捷键注册失败: " + e.Error())
	}
	taskbarMessage = call(p(u, "RegisterWindowMessageW"), str("TaskbarCreated"))
	ni = Notify{Size: uint32(unsafe.Sizeof(Notify{})), H: mainH, ID: 1, Flags: 1 | 2 | 4, Callback: WM_TRAY, Icon: smallIconHandle, InfoFlags: 1}
	copy(ni.Tip[:], syscall.StringToUTF16(trayHotTip()))
	copy(ni.InfoTitle[:], syscall.StringToUTF16("SnipDesk 已启动"))
	copy(ni.Info[:], syscall.StringToUTF16("截图："+hotCapture+"；贴图："+hotPin+"。右键托盘查看菜单。"))
	trayAdd()
	ni.Flags = 1 | 2 | 4
	if settings.Backup {
		autoRestorePins()
	}
	var msg MSG
	for {
		r := int32(call(getMessage, uintptr(unsafe.Pointer(&msg)), 0, 0, 0))
		if r <= 0 {
			break
		}
		if watermarkMessage(msg) {
			continue
		}
		if recordMessage(msg) {
			continue
		}
		if prefH != 0 && (msg.H == prefH || call(p(u, "IsChild"), prefH, msg.H) != 0) && msg.Message == WM_KEYDOWN && msg.W == 9 {
			if call(p(u, "IsDialogMessageW"), prefH, uintptr(unsafe.Pointer(&msg))) != 0 {
				continue
			}
		}
		call(translate, uintptr(unsafe.Pointer(&msg)))
		call(dispatch, uintptr(unsafe.Pointer(&msg)))
	}
}
