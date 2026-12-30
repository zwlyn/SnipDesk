package main

import (
	"fmt"
	"unsafe"
)

func recLiveToolbarRect(a *recUI) Rect {
	p := a.toolbarPercent
	return rect(0, a.toolbarY, scaledUI(len(captureToolbarIDs)*bw+8, p), scaledUI(bh, p))
}
func recLiveOptionsRect(a *recUI) Rect {
	return rect(0, a.optionsY, scaledUI(450, a.toolbarPercent), scaledUI(32, a.toolbarPercent))
}
func recLiveToolAt(a *recUI, x, y int) int {
	if !recLiveToolbarRect(a).has(x, y) {
		return -1
	}
	j := toolbarIndex(x, a.toolbarPercent, len(recorderToolbarIDs), bw)
	if j < 0 || !rect(scaledUI(4+j*bw, a.toolbarPercent), int(recLiveToolbarRect(a).T)+scaledUI(2, a.toolbarPercent), scaledUI(4+(j+1)*bw, a.toolbarPercent)-scaledUI(4+j*bw, a.toolbarPercent), scaledUI(bh-4, a.toolbarPercent)).has(x, y) {
		return -1
	}
	return recorderToolbarIDs[j]
}
func recLiveInvalidate(a *recUI) {
	if a != nil && a.toolbarH != 0 {
		recLiveWindowRegion(a)
		t := recLiveToolbarRect(a)
		o := recLiveOptionsRect(a)
		call(invalidate, a.toolbarH, uintptr(unsafe.Pointer(&t)), 0)
		call(invalidate, a.toolbarH, uintptr(unsafe.Pointer(&o)), 0)
	}
}
func recLiveSelected(l *recLiveUI) bool {
	return l.selected >= 0 && l.selected < len(l.shapes) && editableStroke(l.shapes[l.selected].Kind)
}
func recLiveNextNumber(l *recLiveUI) int {
	var ns []int
	for _, s := range l.shapes {
		if s.Kind == "number" && s.NumberGroup == l.numberGroup {
			ns = append(ns, s.Number)
		}
	}
	return annotationNumber(ns, l.numberBase)
}
func recLiveHasOptions(l *recLiveUI) bool {
	return l != nil && (recLiveSelected(l) || l.mode != "desktop" && l.mode != "erase" && l.mode != "select")
}

// Reuse the exact capture option renderer with a synchronous, read-only view
// of recording preferences. Never dispatch messages or open menus in this scope.
func recLiveDrawOptions(a *recUI, dc uintptr, o Rect) {
	l := a.live
	om, os, oi, oc, ow, of := mode, shapes, selectedObject, strokeColor, strokeWidth, fillShapes
	ot, ob, oe, oa := textSize, textBold, editing, active
	orb, oro, omb, omd, ombl, obs := redactBlur, redactOval, mosaicBrushMode, mosaicDiameter, mosaicBlock, blurStrength
	ond, ons, ong := numberDiameter, numberStart, numberGroup
	ox, oy := hoverX, hoverY
	defer func() {
		mode, shapes, selectedObject, strokeColor, strokeWidth, fillShapes = om, os, oi, oc, ow, of
		textSize, textBold, editing, active = ot, ob, oe, oa
		redactBlur, redactOval, mosaicBrushMode, mosaicDiameter, mosaicBlock, blurStrength = orb, oro, omb, omd, ombl, obs
		numberDiameter, numberStart, numberGroup = ond, ons, ong
		hoverX, hoverY = ox, oy
	}()
	mode, shapes, selectedObject, strokeColor, strokeWidth, fillShapes = l.mode, l.shapes, l.selected, l.color, l.width, l.fill
	textSize, textBold, editing, active = l.fontSize, l.bold, l.textDraft != nil, l.textDraft
	redactBlur, redactOval, mosaicBrushMode, mosaicDiameter, mosaicBlock, blurStrength = l.blur, l.oval, l.brush, l.diameter, l.block, l.strength
	numberDiameter, numberStart, numberGroup = l.numberSize, l.numberBase, l.numberGroup
	hoverX, hoverY = -1, -1
	fill(dc, o, prefWhite)
	outline(dc, o, prefBorder, 1, false)
	if mode != "mosaic" {
		for j, c := range colors {
			r := uiRect(int(o.L), int(o.T), 5+j*20, 7, 16, 16)
			prefRound(dc, r, c, color(160, 170, 184), max(3, ui(4)))
			if c == currentStrokeColor() {
				outline(dc, expanded(r, max(1, ui(2))), prefAccent, max(1, ui(2)), false)
			}
		}
	}
	drawOptions(dc, o)
}
func drawRecLiveToolbar(a *recUI, dc uintptr) {
	l := a.live
	if l == nil {
		return
	}
	old := uiPercentOverride
	uiPercentOverride = a.toolbarPercent
	defer func() { uiPercentOverride = old }()
	t := recLiveToolbarRect(a)
	fill(dc, t, prefWhite)
	outline(dc, t, prefBorder, 1, false)
	enabled := a.state == 1 || a.state == 2
	for slot, j := range recorderToolbarIDs {
		r := uiRect(int(t.L), int(t.T), 4+slot*bw, 2, bw, bh-4)
		ink, bg := color(38, 49, 64), prefWhite
		on := j == recorderDesktopTool && l.mode == "desktop" || j == watermarkTool && hasWatermark(l.shapes) || j < len(toolModes) && (l.mode == toolModes[j] || j == 2 && l.mode == "polyline")
		if on {
			bg = prefPale
			ink = prefAccent
		} else if j == a.toolbarHover {
			bg = color(237, 242, 249)
		}
		if !enabled || !recorderCaptureToolEnabled(j) || j == undoTool && len(l.undo) == 0 || j == redoTool && len(l.redo) == 0 {
			ink = color(145, 155, 169)
			bg = prefWhite
		}
		if bg != prefWhite {
			prefRound(dc, expanded(r, -1), bg, bg, max(4, ui(8)))
		}
		if j == recorderDesktopTool {
			recGlyph(dc, "pointer", int(r.L)+ui(7), int(r.T)+ui(7), ui, ink)
		} else if j == recorderClearTool {
			recGlyph(dc, "trash", int(r.L)+ui(7), int(r.T)+ui(7), ui, ink)
		} else {
			toolIcon(dc, j, int(r.L)+r.w()/2, int(r.T)+r.h()/2, ink, bg)
		}
		if j == watermarkTool || j == scrollTool {
			fill(dc, rect(int(r.R)-1, int(r.T)+6, 1, max(1, r.h()-12)), prefBorder)
		}
	}
	o := recLiveOptionsRect(a)
	if enabled && recLiveHasOptions(l) {
		recLiveDrawOptions(a, dc, o)
	}

}
func recLiveSetWidth(l *recLiveUI, w int) {
	w = boundedStrokeWidth(w)
	if recLiveSelected(l) && l.shapes[l.selected].Width != w {
		l.checkpoint()
		l.shapes[l.selected].Width = w
	}
	l.width = w
	if l.draft != nil && editableStroke(l.draft.Kind) {
		l.draft.Width = w
	}
}
func recLiveSetColor(l *recLiveUI, c uintptr) {
	if recLiveSelected(l) && l.shapes[l.selected].C != c {
		l.checkpoint()
		l.shapes[l.selected].C = c
	}
	l.color = c
	if l.textDraft != nil {
		l.textDraft.C = c
	}
	if l.draft != nil {
		l.draft.C = c
	}
}
func recLiveOptionsUpdated(a *recUI) {
	l := a.live
	if l.textDraft != nil {
		l.textDraft.FontSize = l.fontSize
		l.textDraft.Bold = l.bold
		call(sendMessage, l.edit, 0x30, shapeFont(*l.textDraft), 0)
		recLiveReadText(a)
		call(setFocus, l.edit)
	}
	l.snapshot()
	recLiveRender(a, true)
	recLiveInvalidate(a)
	if l.textDraft == nil && l.mode != "desktop" && l.h != 0 {
		call(setForeground, l.h)
		call(setFocus, l.h)
	}
}
func recLiveAdjust(a *recUI, n int) {
	l := a.live
	switch l.mode {
	case "text":
		l.fontSize = clamp(l.fontSize+n*2, 8, 96)
	case "number":
		l.numberSize = clamp(l.numberSize+n*2, 16, 96)
	case "mosaic":
		if l.brush {
			l.diameter = clamp(l.diameter+n*4, 8, 120)
		} else if l.blur {
			l.strength = clamp(l.strength+n*2, 2, 40)
		} else {
			l.block = clamp(l.block+n*2, 4, 40)
		}
	default:
		recLiveSetWidth(l, l.width+n)
	}
	recLiveOptionsUpdated(a)
}
func recLiveOptionClick(a *recUI, off int) {
	l := a.live
	if !recLiveHasOptions(l) || !recLiveEnsure(a) {
		return
	}
	// Native popups use the same list and values as capture. Guard reentrant
	// recorder state changes while the menu or color dialog is open.
	menu := func(items []string, base int) int {
		a.modal = true
		n := popup(a.h, items, base) - base
		a.modal = false
		if rec != a || a.state >= 3 {
			return -1
		}
		return n
	}
	vals := func(values []int, current, base int, suffix string) int {
		items := make([]string, len(values))
		for j, v := range values {
			items[j] = checked(v == current, fmt.Sprintf("%d%s", v, suffix))
		}
		n := menu(items, base)
		if n >= 0 && n < len(values) {
			return values[n]
		}
		return current
	}
	if l.mode == "mosaic" {
		switch {
		case off >= 5 && off < 97:
			n := menu([]string{checked(!l.blur, "马赛克"), checked(l.blur, "高斯模糊")}, 1700)
			if n >= 0 && n <= 1 {
				l.blur = n == 1
			}
		case off >= 101 && off < 176:
			n := menu([]string{checked(l.brush, "画笔涂抹"), checked(!l.brush && !l.oval, "矩形框选"), checked(!l.brush && l.oval, "椭圆框选")}, 1710)
			if n >= 0 && n <= 2 {
				l.brush = n == 0
				l.oval = n == 2
			}
		case off >= 180 && off < 203 && l.brush:
			l.diameter = clamp(l.diameter-4, 8, 120)
		case off >= 206 && off < 274 && l.brush:
			l.diameter = vals([]int{8, 12, 16, 24, 32, 48, 64, 96, 120}, l.diameter, 1720, " px")
		case off >= 277 && off < 300 && l.brush:
			l.diameter = clamp(l.diameter+4, 8, 120)
		case off >= 305 && off < 328:
			if l.blur {
				l.strength = clamp(l.strength-2, 2, 40)
			} else {
				l.block = clamp(l.block-2, 4, 40)
			}
		case off >= 331 && off < 410:
			if l.blur {
				l.strength = vals([]int{2, 4, 8, 12, 20, 30, 40}, l.strength, 1750, "")
			} else {
				l.block = vals([]int{4, 6, 10, 16, 24, 32, 40}, l.block, 1750, "")
			}
		case off >= 413 && off < 436:
			if l.blur {
				l.strength = clamp(l.strength+2, 2, 40)
			} else {
				l.block = clamp(l.block+2, 4, 40)
			}
		}
	} else if off >= 5 && off < 145 {
		recLiveSetColor(l, colors[(off-5)/20])
	} else if off >= 145 && off < 166 {
		c := chooseColorData{Owner: a.h, RGB: uint32(l.color), Custom: uintptr(unsafe.Pointer(&customColors[0])), Flags: 3}
		c.Size = uint32(unsafe.Sizeof(c))
		a.modal = true
		ok := call(p(cd, "ChooseColorW"), uintptr(unsafe.Pointer(&c)))
		a.modal = false
		if ok != 0 && rec == a && a.state < 3 {
			customColor = uintptr(c.RGB)
			recLiveSetColor(l, customColor)
		}
	} else if l.mode == "number" {
		switch {
		case off >= 174 && off < 200:
			l.numberSize = clamp(l.numberSize-2, 16, 96)
		case off >= 273 && off < 299:
			l.numberSize = clamp(l.numberSize+2, 16, 96)
		case off >= 306 && off < 441:
			n := menu([]string{"从 1 开始（新组）", "从 10 开始（新组）", "从 20 开始（新组）", "从 50 开始（新组）", "从 100 开始（新组）"}, 1900)
			if n >= 0 && n < 5 {
				l.numberBase = []int{1, 10, 20, 50, 100}[n]
				l.numberGroup++
			}
		}
	} else if l.mode == "text" {
		switch {
		case off >= 173 && off < 201:
			l.fontSize = clamp(l.fontSize-2, 8, 96)
		case off >= 204 && off < 270:
			l.fontSize = vals([]int{8, 10, 12, 14, 16, 18, 20, 24, 28, 32, 36, 40, 48, 56, 64, 72, 80, 96}, l.fontSize, 1500, " px")
		case off >= 273 && off < 301:
			l.fontSize = clamp(l.fontSize+2, 8, 96)
		case off >= 306 && off < 342:
			l.bold = !l.bold
		case off >= 348 && off < 442:
			if l.textDraft != nil {
				recLiveReadText(a)
			}
		}
	} else {
		switch {
		case off >= 173 && off < 293:
			recLiveSetWidth(l, []int{1, 2, 3, 5, 9}[(off-173)/24])
		case off >= 296 && off < 342:
			values := make([]int, 30)
			for j := range values {
				values[j] = j + 1
			}
			recLiveSetWidth(l, vals(values, l.width, 1550, " px"))
		case off >= 348 && off < 436:
			if recLiveSelected(l) {
				s := &l.shapes[l.selected]
				if s.Kind == "rect" || s.Kind == "ellipse" {
					l.checkpoint()
					s.Filled = !s.Filled
				}
			} else if l.mode == "rect" || l.mode == "ellipse" {
				l.fill = !l.fill
			} else if l.mode == "line" || l.mode == "polyline" {
				recLiveFinishPolyline(a)
				if l.mode == "line" {
					l.mode = "polyline"
				} else {
					l.mode = "line"
				}
			}
		}
	}
	if rec == a && a.state < 3 {
		recLiveOptionsUpdated(a)
	}
}

func recLiveWindowRegion(a *recUI) {
	if a.toolbarH == 0 {
		return
	}
	show := a.state >= 1 && a.state <= 2 && recLiveHasOptions(a.live)
	if a.toolbarRegionSet && a.toolbarOptionsVisible == show {
		return
	}
	t := recLiveToolbarRect(a)
	o := recLiveOptionsRect(a)
	r := call(p(g, "CreateRectRgn"), i(int(t.L)), i(int(t.T)), i(int(t.R)), i(int(t.B)))
	if r == 0 {
		return
	}
	if show {
		part := call(p(g, "CreateRectRgn"), i(int(o.L)), i(int(o.T)), i(int(o.R)), i(int(o.B)))
		if part == 0 {
			call(deleteObj, r)
			return
		}
		ok := call(p(g, "CombineRgn"), r, r, part, 2)
		call(deleteObj, part)
		if ok == 0 {
			call(deleteObj, r)
			return
		}
	}
	if call(p(u, "SetWindowRgn"), a.toolbarH, r, 1) == 0 {
		call(deleteObj, r)
		return
	}
	a.toolbarRegionSet = true
	a.toolbarOptionsVisible = show
}
func recLiveRaiseBars(a *recUI) {
	if a.toolbarH != 0 {
		call(setWindowPos, a.toolbarH, i(-1), 0, 0, 0, 0, 0x13)
	}
	if a.h != 0 {
		call(setWindowPos, a.h, i(-1), 0, 0, 0, 0, 0x13)
	}
}
func recToolbarProc(a *recUI, h, m, w, l uintptr) uintptr {
	switch m {
	case WM_ERASEBKGND:
		return 1
	case WM_SETCURSOR:
		call(setCursor, call(loadCursor, 0, 32512))
		return 1
	case WM_PAINT:
		var ps Paint
		dc := call(beginPaint, h, uintptr(unsafe.Pointer(&ps)))
		drawRecLiveToolbar(a, dc)
		call(endPaint, h, uintptr(unsafe.Pointer(&ps)))
		return 0
	case WM_MOUSEMOVE:
		j := recLiveToolAt(a, lo(l), hi(l))
		if j != a.toolbarHover {
			a.toolbarHover = j
			recLiveInvalidate(a)
		}
		tr := struct {
			Size, Flags uint32
			H           uintptr
			Hover       uint32
		}{0, 2, h, 0}
		tr.Size = uint32(unsafe.Sizeof(tr))
		call(p(u, "TrackMouseEvent"), uintptr(unsafe.Pointer(&tr)))
		return 0
	case 0x02a3:
		a.toolbarHover = -1
		recLiveInvalidate(a)
		return 0
	case WM_LBUTTONDOWN:
		if !a.modal && !saving && (a.state == 1 || a.state == 2) {
			if j := recLiveToolAt(a, lo(l), hi(l)); j >= 0 {
				if recorderCaptureToolEnabled(j) {
					recLiveCommand(a, j)
				}
				return 0
			}
			if a.toolbarOptionsVisible && recLiveOptionsRect(a).has(lo(l), hi(l)) {
				recLiveOptionClick(a, logicalUI(lo(l), a.toolbarPercent))
				return 0
			}
		}
		return 0
	case WM_KEYDOWN:
		if w == 27 {
			recLiveMode(a, "desktop")
			return 0
		}
	case WM_CLOSE:
		return 0
	}
	return call(defWindow, h, m, w, l)
}
