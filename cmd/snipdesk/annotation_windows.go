package main

import (
	"fmt"
	"math"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

var detectElements = true
var textSize = 24
var textBold, fillShapes bool
var editingIndex, movingIndex = -1, -1
var movingOrigin Shape
var lastRegion Rect
var textFontsMu sync.Mutex
var textFonts = map[[2]int]uintptr{}
var customColor = color(150, 80, 230)
var customColors [16]uint32

func shapeFont(s Shape) uintptr {
	textFontsMu.Lock()
	defer textFontsMu.Unlock()
	n := clamp(s.FontSize, 1, 512)
	if s.FontSize == 0 {
		n = 24
	}
	weight := 400
	if s.Bold {
		weight = 700
	}
	key := [2]int{n, weight}
	if f := textFonts[key]; f != 0 {
		return f
	}
	face, _ := syscall.UTF16PtrFromString("Microsoft YaHei UI")
	f := call(createFont, i(-n), 0, 0, 0, i(weight), 0, 0, 0, 1, 0, 0, 4, 0, uintptr(unsafe.Pointer(face)))
	runtime.KeepAlive(face)
	if f == 0 {
		return annotFont
	}
	textFonts[key] = f
	return f
}
func changeTextSize(delta int) {
	n := clamp(textSize+delta, 8, 96)
	if n != textSize {
		textSize = n
		syncEditor()
	}
}
func syncEditor() {
	if editing && active != nil {
		old := textEditorDamage(*active)
		active.FontSize = textSize
		active.Bold = textBold
		active.C = strokeColor
		if editH != 0 {
			call(sendMessage, editH, 0x30, shapeFont(*active), 0) // WM_SETFONT, do not redraw native EDIT
			resizeEditor()
			damage(old)
			damage(textEditorDamage(*active))
			call(setFocus, editH)
			updateIMEPosition()
		}
	}
}
func positionEditor() {
	if editH == 0 || active == nil {
		return
	}
	r := textBox(*active)
	// SWP_NOZORDER | SWP_NOACTIVATE | SWP_NOREDRAW | SWP_DEFERERASE.
	call(setWindowPos, editH, 0, i(int(r.L)), i(int(r.T)), i(r.w()), i(r.h()), 0x201c)
}
func configureEditor() {
	if editH == 0 || active == nil {
		return
	}
	r := textBox(*active)
	positionEditor()
	inner := rect(textPad, textPad, max(1, r.w()-2*textPad), max(1, r.h()-2*textPad))
	call(sendMessage, editH, 0xb4, 0, uintptr(unsafe.Pointer(&inner)))
	editorLayout.hwnd = 0
}
func resizeEditor() {
	if layoutBusy || editH == 0 || active == nil {
		return
	}
	layoutBusy = true
	configureEditor()
	layoutBusy = false
	readEditor()
}
func startTextAt(x, y int) {
	l, t, w, h := autoTextRect(x, y, autoTextWidth(0, textSize, sel.w()), autoTextHeight(1, textSize+6, sel.h()), int(sel.L), int(sel.T), int(sel.R), int(sel.B))
	startTextBox(rect(l, t, w, h), -1)
}
func reopenTextAt(j, x, y int) {
	startTextBox(textBox(shapes[j]), j)
	if editing && editH != 0 && active != nil {
		beginTextSelection(x, y)
	}
}
func startTextBox(r Rect, j int) {
	if j >= 0 {
		s := cloneShapes(shapes[j : j+1])[0]
		active = &s
		textSize = clamp(s.FontSize, 8, 96)
		if s.FontSize == 0 {
			textSize = 24
		}
		textBold = s.Bold
		strokeColor = s.C
		r = textBox(s)
	} else {
		if r.w() < 1 || r.h() < 1 {
			return
		}
		active = &Shape{Kind: "text", Pts: []Point{{r.L, r.T}}, C: strokeColor, Width: strokeWidth, FontSize: textSize, TextWidth: r.w(), TextHeight: r.h(), Bold: textBold}
	}
	editorLayout.hwnd = 0
	autoLayout = autoLayoutKey{}
	if j >= 0 {
		autoLayout = autoLayoutKey{active.Text, active.FontSize, active.Bold, true}
	}
	editingIndex = j
	editing = true
	revision++
	editH = call(createWindow, 0, str("EDIT"), str(active.Text), 0x40000000|0x0004|0x0040|0x1000, i(int(r.L)), i(int(r.T)), i(r.w()), i(r.h()), overlay, 0, inst, 0)
	if editH == 0 {
		cancelText()
		return
	}
	oldEditProc = call(setWndLong, editH, i(-4), editCallback)
	if oldEditProc == 0 {
		cancelText()
		return
	}
	region := call(p(g, "CreateRectRgn"), 0, 0, 0, 0)
	if region == 0 || call(p(u, "SetWindowRgn"), editH, region, 0) == 0 {
		if region != 0 {
			call(deleteObj, region)
		}
		cancelText()
		alert("无法初始化透明文字输入框。")
		return
	}
	call(sendMessage, editH, 0x30, shapeFont(*active), 0)
	call(sendMessage, editH, 0xc5, 2000, 0)
	resizeEditor()
	// Only enable visibility for keyboard focus after the empty window region
	// and no-paint subclass have both been installed. Do not activate/paint.
	call(setWindowPos, editH, 0, 0, 0, 0, 0, 0x205f) // SHOWWINDOW | NOMOVE | NOSIZE | NOZORDER | NOACTIVATE | NOREDRAW | DEFERERASE
	call(setFocus, editH)
	call(sendMessage, editH, 0xb1, i(-1), i(-1))
	readEditor()
	caretVisible = true
	selectionAnchor = int(call(getTextLength, editH))
	wheelRemainder = 0
	updateIMEPosition()
	call(setTimer, overlay, 2, 530, 0)
	refresh()
}

var wheelRemainder int

func wheelSteps(delta int) int {
	n, r := accumulateWheel(wheelRemainder, delta)
	wheelRemainder = r
	return n
}
func optButton(dc uintptr, o Rect, x, w int, label string, selected bool) {
	r := uiRect(int(o.L), int(o.T), x, 3, w, 26)
	bg, edge, ink := prefWhite, prefBorder, prefInk
	if selected {
		bg, edge, ink = prefPale, color(177, 204, 239), prefAccent
	} else if r.has(hoverX, hoverY) {
		bg = color(246, 249, 253)
	}
	prefRound(dc, r, bg, edge, max(4, ui(7)))
	text(dc, r, label, ink, uiFont(), 1|4|32)
}
func drawOptions(dc uintptr, o Rect) {
	if mode == "mosaic" {
		mosaicOptions(dc, o)
		return
	}
	r := uiRect(int(o.L), int(o.T), 146, 7, 16, 16)
	prefRound(dc, r, customColor, color(160, 170, 184), max(3, ui(4)))
	if currentStrokeColor() == customColor {
		outline(dc, expanded(r, max(1, ui(2))), prefAccent, max(1, ui(2)), false)
	}
	if mode == "number" {
		numberOptions(dc, o)
		return
	}
	if mode == "text" {
		optButton(dc, o, 173, 28, "−", false)
		optButton(dc, o, 204, 66, fmt.Sprintf("%d px ▾", textSize), false)
		optButton(dc, o, 273, 28, "+", false)
		optButton(dc, o, 306, 36, "B", textBold)
		if editing && active != nil && textOverflow(*active) {
			optButton(dc, o, 348, 94, "适应高度", true)
		}
		return
	}
	for j, v := range []int{1, 2, 3, 5, 9} {
		x := 173 + j*24
		r := uiRect(int(o.L), int(o.T), x, 2, 22, 28)
		if currentStrokeWidth() == v {
			prefRound(dc, r, prefPale, prefPale, max(4, ui(7)))
		}
		fill(dc, uiRect(int(o.L), int(o.T), x+4, 16-v/2, 14, v), color(55, 55, 55))
	}
	optButton(dc, o, 296, 46, fmt.Sprintf("%d px", currentStrokeWidth()), false)
	if currentStrokeKind() == "rect" || currentStrokeKind() == "ellipse" {
		optButton(dc, o, 348, 88, "填充", currentStrokeFill())
	} else if !selectedStroke() && (mode == "line" || mode == "polyline") {
		optButton(dc, o, 348, 88, "折线", mode == "polyline")
	}
}

type chooseColorData struct {
	Size                 uint32
	Owner, Instance      uintptr
	RGB                  uint32
	Custom               uintptr
	Flags                uint32
	Data, Hook, Template uintptr
}

func selectCustomColor() {
	c := chooseColorData{Owner: overlay, RGB: uint32(currentStrokeColor()), Custom: uintptr(unsafe.Pointer(&customColors[0])), Flags: 3}
	c.Size = uint32(unsafe.Sizeof(c))
	if call(p(cd, "ChooseColorW"), uintptr(unsafe.Pointer(&c))) != 0 {
		customColor = uintptr(c.RGB)
		changeStrokeColor(customColor)
	}
	syncEditor()
}
func optionClick(x, y int) {
	off := uiLogical(x - int(optionsRect().L))
	if mode == "mosaic" {
		mosaicOptionClick(off)
		return
	}
	if off >= 5 && off < 145 {
		changeStrokeColor(colors[(off-5)/20])
		syncEditor()
		return
	}
	if off >= 145 && off < 166 {
		selectCustomColor()
		return
	}
	if mode == "number" {
		numberOptionClick(off)
		return
	}
	if mode == "text" {
		switch {
		case off >= 173 && off < 201:
			changeTextSize(-2)
		case off >= 204 && off < 270:
			sizes := []int{8, 10, 12, 14, 16, 18, 20, 24, 28, 32, 36, 40, 48, 56, 64, 72, 80, 96}
			items := make([]string, len(sizes))
			for j, v := range sizes {
				items[j] = checked(v == textSize, fmt.Sprintf("%d px", v))
			}
			n := popup(overlay, items, 1500) - 1500
			if n >= 0 && n < len(sizes) {
				textSize = sizes[n]
				syncEditor()
			}
		case off >= 273 && off < 301:
			changeTextSize(2)
		case off >= 306 && off < 342:
			textBold = !textBold
			syncEditor()
		case off >= 348 && off < 442:
			fitActiveText()
		}
		if editing && editH != 0 {
			call(setFocus, editH)
		}
		return
	}
	if off >= 173 && off < 293 {
		changeStrokeWidth([]int{1, 2, 3, 5, 9}[(off-173)/24])
	}
	if off >= 296 && off < 342 {
		items := make([]string, 30)
		for i := range items {
			items[i] = checked(i+1 == currentStrokeWidth(), fmt.Sprintf("%d px", i+1))
		}
		n := popup(overlay, items, 1550) - 1550
		if n >= 0 && n < len(items) {
			changeStrokeWidth(n + 1)
		}
	}
	if off >= 348 && off < 436 {
		if selectedStroke() {
			if currentStrokeKind() == "rect" || currentStrokeKind() == "ellipse" {
				recordChange()
				shapes[selectedObject].Filled = !shapes[selectedObject].Filled
			}
			return
		}
		if mode == "rect" || mode == "ellipse" {
			fillShapes = !fillShapes
		}
		if mode == "line" || mode == "polyline" {
			finishPolyline()
			if mode == "line" {
				mode = "polyline"
			} else {
				mode = "line"
			}
		}
	}
}
func filledShape(dc uintptr, r Rect, c uintptr, oval bool) {
	b := call(brush, c)
	ob := call(selectObj, dc, b)
	op := call(selectObj, dc, call(stock, 8))
	fn := rectangle
	if oval {
		fn = ellipse
	}
	call(fn, dc, i(int(r.L)), i(int(r.T)), i(int(r.R)), i(int(r.B)))
	call(selectObj, dc, op)
	call(selectObj, dc, ob)
	call(deleteObj, b)
}
func textBounds(s Shape) Rect              { return textBox(s) }
func hitShape(x, y int, textOnly bool) int { return hitShapeIn(shapes, x, y, textOnly) }
func hitShapeIn(shapes []Shape, x, y int, textOnly bool) int {
	for j := len(shapes) - 1; j >= 0; j-- {
		s := shapes[j]
		if len(s.Pts) == 0 {
			continue
		}
		if s.Kind == "text" {
			xx, yy := unrotateText(s, x, y)
			if textBox(s).has(xx, yy) {
				return j
			}
			continue
		}
		if textOnly {
			continue
		}
		a, b := s.Pts[0], s.Pts[len(s.Pts)-1]
		tol := float64(max(7, s.Width+4))
		switch s.Kind {
		case "number":
			if distanceSegment(float64(x), float64(y), float64(a.X), float64(a.Y), float64(a.X), float64(a.Y)) <= float64(s.Width)/2+3 {
				return j
			}
		case "mosaic_brush", "blur_brush":
			tol = float64(s.Width)/2 + float64(max(4, s.MosaicBlock)) + 3
			if len(s.Pts) == 1 && distanceSegment(float64(x), float64(y), float64(a.X), float64(a.Y), float64(a.X), float64(a.Y)) <= tol {
				return j
			}
			for k := 1; k < len(s.Pts); k++ {
				a, b := s.Pts[k-1], s.Pts[k]
				if distanceSegment(float64(x), float64(y), float64(a.X), float64(a.Y), float64(b.X), float64(b.Y)) <= tol {
					return j
				}
			}
		case "rect", "ellipse":
			r := normalized(int(a.X), int(a.Y), int(b.X), int(b.Y))
			if outlineShapeHit(s.Kind, s.Filled, float64(r.L), float64(r.T), float64(r.R), float64(r.B), float64(x), float64(y), tol) {
				return j
			}
		case "mosaic", "blur":
			r := normalized(int(a.X), int(a.Y), int(b.X), int(b.Y))
			if expanded(r, int(tol)).has(x, y) {
				return j
			}
		default:
			for k := 1; k < len(s.Pts); k++ {
				a, b = s.Pts[k-1], s.Pts[k]
				if distanceSegment(float64(x), float64(y), float64(a.X), float64(a.Y), float64(b.X), float64(b.Y)) <= tol {
					return j
				}
			}
		}
	}
	return -1
}
func addPolylinePoint(x, y int) {
	q := Point{int32(x), int32(y)}
	if active == nil {
		active = &Shape{Kind: "polyline", Pts: []Point{q}, C: strokeColor, Width: strokeWidth}
	} else if active.Pts[len(active.Pts)-1] != q {
		active.Pts = append(active.Pts, q)
	}
}
func finishPolyline() {
	if active == nil || active.Kind != "polyline" {
		return
	}
	if len(active.Pts) > 1 {
		recordChange()
		shapes = append(shapes, *active)
		selectedObject = len(shapes) - 1
	}
	active = nil
}
func pixelRGB(b *Bitmap, x, y int) string {
	if b == nil {
		return ""
	}
	x = clamp(x, 0, b.W-1)
	y = clamp(y, 0, b.H-1)
	call(gdiFlush)
	j := (y*b.W + x) * 4
	return fmt.Sprintf("RGB(%d, %d, %d)", b.Data[j+2], b.Data[j+1], b.Data[j])
}

// Allow exact axis/diagonal lines and squares/circles while Shift is held.
func constrainPoint(x, y, xx, yy int, kind string) (int, int) {
	dx, dy := xx-x, yy-y
	if kind == "rect" || kind == "ellipse" {
		n := min(abs(dx), abs(dy))
		if dx < 0 {
			n = -n
		}
		dx = n
		dy = int(math.Copysign(float64(abs(n)), float64(dy)))
		return x + dx, y + dy
	}
	if kind == "line" || kind == "arrow" {
		a := math.Round(math.Atan2(float64(dy), float64(dx))/(math.Pi/4)) * (math.Pi / 4)
		d := math.Hypot(float64(dx), float64(dy))
		return x + int(math.Round(d*math.Cos(a))), y + int(math.Round(d*math.Sin(a)))
	}
	return xx, yy
}
