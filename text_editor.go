package main

import (
	"math"
	"strings"
	"syscall"
	"unicode"
	"unicode/utf16"
	"unsafe"
)

const textPad = 3

var caretVisible = true
var textSelecting bool
var selectionAnchor int
var editorLayout struct {
	hwnd                uintptr
	value               string
	width, height, font int
	bold                bool
}

func textOverflow(s Shape) bool {
	return len(s.TextLines)*max(1, s.TextLineHeight) > max(0, s.TextHeight-2*textPad)
}
func fitActiveText() {
	if !editing || active == nil || !textOverflow(*active) {
		return
	}
	old := textEditorDamage(*active)
	r := textBox(*active)
	left, top, h := fitTextHeight(int(r.L), int(r.T), r.w(), r.h(), len(active.TextLines)*max(1, active.TextLineHeight)+2*textPad, active.TextAngle, int(sel.L), int(sel.T), int(sel.R), int(sel.B))
	active.Pts = []Point{{int32(left), int32(top)}}
	active.TextHeight = h
	resizeEditor()
	call(setFocus, editH)
	updateIMEPosition()
	damage(old)
	damage(textEditorDamage(*active))
	damage(optionsRect())
}

func textBox(s Shape) Rect {
	if len(s.Pts) == 0 {
		return Rect{}
	}
	return rect(int(s.Pts[0].X), int(s.Pts[0].Y), max(1, s.TextWidth), max(1, s.TextHeight))
}
func drawTextBorder(dc uintptr, r Rect) {
	if r.w() < 1 || r.h() < 1 {
		return
	}
	pn := call(pen, 2, 1, cyan) // PS_DOT, no fill
	op := call(selectObj, dc, pn)
	ob := call(selectObj, dc, call(stock, 5))
	call(setBkMode, dc, 1)
	call(rectangle, dc, i(int(r.L)), i(int(r.T)), i(int(r.R)), i(int(r.B)))
	call(selectObj, dc, ob)
	call(selectObj, dc, op)
	call(deleteObj, pn)
}

// The hidden EDIT is the authoritative input, caret and line-wrap engine.
// Guard synchronous EN_CHANGE/WM_SIZE notifications during auto reflow.
type autoLayoutKey struct {
	value       string
	font        int
	bold, valid bool
}

var autoLayout autoLayoutKey
var layoutBusy bool

func measuredEditorText(value string) (int, int) {
	dc := call(getDC, editH)
	if dc == 0 {
		return 0, max(1, active.FontSize+4)
	}
	defer call(releaseDC, editH, dc)
	old := call(selectObj, dc, shapeFont(*active))
	defer call(selectObj, dc, old)
	var q Point
	call(p(g, "GetTextExtentPoint32W"), dc, str("Mg"), 2, uintptr(unsafe.Pointer(&q)))
	height := int(q.Y)
	if height <= 0 {
		height = max(1, active.FontSize+4)
	}
	width := 0
	value = strings.ReplaceAll(strings.ReplaceAll(value, "\r\n", "\n"), "\r", "\n")
	for _, ln := range strings.Split(value, "\n") {
		if ln == "" {
			continue
		}
		var r Rect
		// DT_CALCRECT | DT_SINGLELINE | DT_EXPANDTABS | DT_NOPREFIX.
		call(drawText, dc, str(ln), i(-1), uintptr(unsafe.Pointer(&r)), 0x400|0x20|0x40|0x800)
		width = max(width, r.w())
	}
	return width, height
}
func fitAutoBox(w, h int) {
	r := textBox(*active)
	if active.TextAngle == 0 {
		l, t, nw, nh := autoTextRect(int(r.L), int(r.T), w, h, int(sel.L), int(sel.T), int(sel.R), int(sel.B))
		active.Pts = []Point{{int32(l), int32(t)}}
		active.TextWidth, active.TextHeight = nw, nh
		return
	}
	// Keep the rotated top-left anchored, then translate inward if possible.
	w, h = max(1, min(w, sel.w())), max(1, min(h, sel.h()))
	cx, cy := float64(r.L+r.R)/2, float64(r.T+r.B)/2
	ax, ay := rotateXY(float64(r.L), float64(r.T), cx, cy, active.TextAngle)
	dx, dy := rotateXY(float64(w)/2, float64(h)/2, 0, 0, active.TextAngle)
	cx, cy = ax+dx, ay+dy
	sn, cs := math.Sincos(active.TextAngle * math.Pi / 180)
	rx, ry := (math.Abs(cs)*float64(w)+math.Abs(sn)*float64(h))/2, (math.Abs(sn)*float64(w)+math.Abs(cs)*float64(h))/2
	if rx*2 <= float64(sel.w()) {
		cx = math.Max(float64(sel.L)+rx, math.Min(float64(sel.R)-rx, cx))
	}
	if ry*2 <= float64(sel.h()) {
		cy = math.Max(float64(sel.T)+ry, math.Min(float64(sel.B)-ry, cy))
	}
	active.Pts = []Point{{int32(math.Round(cx - float64(w)/2)), int32(math.Round(cy - float64(h)/2))}}
	active.TextWidth, active.TextHeight = w, h
}
func readEditor() {
	if layoutBusy || !editing || editH == 0 || active == nil {
		return
	}
	layoutBusy = true
	defer func() { layoutBusy = false }()
	n := min(2000, int(call(getTextLength, editH)))
	buf := make([]uint16, n+1)
	n = int(call(getText, editH, uintptr(unsafe.Pointer(&buf[0])), i(len(buf))))
	buf = buf[:n]
	value := syscall.UTF16ToString(buf)
	if editorLayout.hwnd == editH && editorLayout.value == value && editorLayout.width == active.TextWidth && editorLayout.height == active.TextHeight && editorLayout.font == active.FontSize && editorLayout.bold == active.Bold {
		return
	}
	old := textEditorDamage(*active)
	key := autoLayoutKey{value, active.FontSize, active.Bold, true}
	auto := autoLayout != key && textTransform == 0
	autoLayout = key
	active.Text = value
	width, height := measuredEditorText(value)
	active.TextLineHeight = height
	if auto {
		w := autoTextWidth(width, active.FontSize, sel.w())
		if w != active.TextWidth {
			fitAutoBox(w, active.TextHeight)
			configureEditor()
		}
	}
	count := max(1, min(n+1, int(call(sendMessage, editH, 0xba, 0, 0))))
	if auto {
		h := autoTextHeight(count, height, sel.h())
		if h != active.TextHeight {
			fitAutoBox(active.TextWidth, h)
			configureEditor()
		}
	}
	lines := make([]string, 0, count)
	count = max(1, min(n+1, int(call(sendMessage, editH, 0xba, 0, 0))))
	for j := 0; j < count; j++ {
		start := int(int32(call(sendMessage, editH, 0xbb, i(j), 0)))
		if start < 0 || start > n {
			break
		}
		length := int(int32(call(sendMessage, editH, 0xc1, i(start), 0)))
		end := clamp(start+max(0, length), start, n)
		lines = append(lines, strings.TrimRight(syscall.UTF16ToString(buf[start:end]), "\r\n"))
	}
	active.TextLines = lines
	editorLayout.hwnd, editorLayout.value, editorLayout.width, editorLayout.height, editorLayout.font, editorLayout.bold = editH, value, active.TextWidth, active.TextHeight, active.FontSize, active.Bold
	call(sendMessage, editH, 0xb7, 0, 0) // keep caret in view after resizing
	damage(old)
	damage(textEditorDamage(*active))
	damage(optionsRect())
}
func drawBoxText(dc uintptr, s Shape, ox, oy, first int) {
	r := textBox(s)
	r.L -= int32(ox)
	r.R -= int32(ox)
	r.T -= int32(oy)
	r.B -= int32(oy)
	inner := rect(int(r.L)+textPad, int(r.T)+textPad, max(1, r.w()-2*textPad), max(1, r.h()-2*textPad))
	state := call(saveDC, dc)
	if state == 0 {
		return
	}
	defer call(restoreDC, dc, i(-1))
	call(clipRect, dc, i(int(inner.L)), i(int(inner.T)), i(int(inner.R)), i(int(inner.B)))
	h := max(1, s.TextLineHeight)
	for j := max(0, first); j < len(s.TextLines); j++ {
		y := int(inner.T) + (j-first)*h
		if y >= int(inner.B) {
			break
		}
		text(dc, rect(int(inner.L), y, inner.w(), h), s.TextLines[j], s.C, shapeFont(s), 0x20|0x40)
	}
}
func drawTextEditor(dc uintptr) {
	if active == nil {
		return
	}
	r := textBox(*active)
	state := beginTextRotation(dc, *active, 0, 0)
	if state == 0 {
		return
	}
	defer call(restoreDC, dc, i(-1))
	first := int(call(sendMessage, editH, 0xce, 0, 0)) // EM_GETFIRSTVISIBLELINE
	drawBoxText(dc, *active, 0, 0, first)

	if editH == 0 || call(p(u, "GetFocus")) != editH {
		return
	}
	// Highlight the native selection on the screenshot, without changing the export.
	var a, b uint32
	call(sendMessage, editH, 0xb0, uintptr(unsafe.Pointer(&a)), uintptr(unsafe.Pointer(&b)))
	if a != b {
		drawEditorSelection(dc, r, int(a), int(b), first)
	} else if caretVisible {
		var q Point
		if call(p(u, "GetCaretPos"), uintptr(unsafe.Pointer(&q))) != 0 {
			x, y := int(r.L+q.X), int(r.T+q.Y)
			if r.has(x, y) {
				fill(dc, rect(x, y, 1, min(max(1, active.TextLineHeight), int(r.B)-y)), active.C)
			}
		}
	}
}
func drawTextHandles(dc uintptr) {
	if active == nil {
		return
	}
	r := textBox(*active)
	state := beginTextRotation(dc, *active, 0, 0)
	if state == 0 {
		return
	}
	defer call(restoreDC, dc, i(-1))
	drawTextBorder(dc, r)
	for j := 3; j <= 6; j++ {
		handle := textHandle(r, j)
		fill(dc, handle, white)
		outline(dc, handle, cyan, 1, false)
	}
	knob := textHandle(r, 11)
	line(dc, int((r.L+r.R)/2), int(r.T), int((r.L+r.R)/2), int(knob.B))
	fill(dc, knob, white)
	outline(dc, knob, cyan, 1, true)
}
func drawEditorSelection(dc uintptr, r Rect, a, b, first int) {
	if a > b {
		a, b = b, a
	}
	count := len(active.TextLines)
	h := max(1, active.TextLineHeight)
	for j := first; j < count; j++ {
		y := int(r.T) + textPad + (j-first)*h
		if y >= int(r.B)-textPad {
			break
		}
		start := int(int32(call(sendMessage, editH, 0xbb, i(j), 0)))
		if start < 0 {
			break
		}
		length := int(call(sendMessage, editH, 0xc1, i(start), 0))
		left, right := max(a, start), min(b, start+length)
		if left >= right {
			continue
		}
		// EM_POSFROMCHAR returns native client positions. For the line end
		// measure the final segment, since the next character may wrap.
		x1 := editorCharX(left, start, active.TextLines[j])
		x2 := editorCharX(right, start, active.TextLines[j])
		x1 = clamp(x1, textPad, max(textPad, r.w()-textPad))
		x2 = clamp(x2, x1, max(x1, r.w()-textPad))
		if x2 > x1 {
			rr := rect(int(r.L)+x1, y, x2-x1, min(h, int(r.B)-textPad-y))
			// Inversion preserves glyph visibility while marking selected characters.
			call(p(u, "InvertRect"), dc, uintptr(unsafe.Pointer(&rr)))
		}
	}
}
func editorCharX(index, start int, line string) int {
	chars, _ := syscall.UTF16FromString(line)
	// Use native character geometry for tabs and proportional fonts.
	// At a visual line boundary the native position may belong to the next line.
	if index-start < len(chars)-1 {
		pos := call(sendMessage, editH, 0xd6, i(index), 0)
		if uint32(pos) != 0xffffffff {
			return lo(pos)
		}
	}
	n := min(max(0, index-start), len(chars)-1)
	if n <= 0 {
		return textPad
	}
	dc := call(getDC, editH)
	if dc == 0 {
		return textPad
	}
	old := call(selectObj, dc, shapeFont(*active))
	var q Point
	call(p(g, "GetTextExtentPoint32W"), dc, uintptr(unsafe.Pointer(&chars[0])), i(n), uintptr(unsafe.Pointer(&q)))
	call(selectObj, dc, old)
	call(releaseDC, editH, dc)
	return textPad + int(q.X)
}
func editorCharAt(x, y int) int {
	r := textBox(*active)
	x, y = unrotateText(*active, x, y)
	x = clamp(x-int(r.L), 0, max(0, r.w()-1))
	y = clamp(y-int(r.T), 0, max(0, r.h()-1))
	n := int(uint16(call(sendMessage, editH, 0xd7, 0, uintptr(uint16(x))|uintptr(uint16(y))<<16)))
	// Native EDIT returns the character nearest the point; choose its insertion side.
	total := int(call(getTextLength, editH))
	n = clamp(n, 0, total)
	lineIndex := int(int32(call(sendMessage, editH, 0xc9, i(n), 0)))
	if lineIndex >= 0 && lineIndex < len(active.TextLines) {
		start := int(int32(call(sendMessage, editH, 0xbb, i(lineIndex), 0)))
		length := int(int32(call(sendMessage, editH, 0xc1, i(start), 0)))
		if start >= 0 && length >= 0 && n < start+length {
			a, b := editorCharX(n, start, active.TextLines[lineIndex]), editorCharX(n+1, start, active.TextLines[lineIndex])
			if b > a && x >= (a+b)/2 {
				n++
			}
		}
	}
	return safeUTF16Boundary(utf16.Encode([]rune(active.Text)), clamp(n, 0, total), false)
}
func beginTextSelection(x, y int) {
	if editH == 0 {
		return
	}
	call(setFocus, editH)
	n := editorCharAt(x, y)
	if call(getKeyState, 16)&0x8000 == 0 {
		selectionAnchor = n
	} else {
		var a, b uint32
		call(sendMessage, editH, 0xb0, uintptr(unsafe.Pointer(&a)), uintptr(unsafe.Pointer(&b)))
		if selectionAnchor != int(a) && selectionAnchor != int(b) {
			selectionAnchor = int(a)
		}
	}
	call(sendMessage, editH, 0xb1, i(selectionAnchor), i(n))
	textSelecting = true
	caretVisible = true
	call(setCapture, overlay)
	damage(textEditorDamage(*active))
}
func updateTextSelection(x, y int) {
	if !editing || active == nil || editH == 0 {
		return
	}
	n := editorCharAt(x, y)
	call(sendMessage, editH, 0xb1, i(selectionAnchor), i(n))
	call(sendMessage, editH, 0xb7, 0, 0) // EM_SCROLLCARET
	caretVisible = true
	damage(textEditorDamage(*active))
}

// Use a world transform for both export and the live editor. The logical
// box remains axis-aligned so native input line wrapping stays consistent.
type textXform struct{ M11, M12, M21, M22, Dx, Dy float32 }

func beginTextRotation(dc uintptr, s Shape, ox, oy int) uintptr {
	state := call(saveDC, dc)
	if state == 0 {
		return 0
	}
	if s.TextAngle == 0 {
		return state
	}
	r := textBox(s)
	cx := float64(r.L+r.R)/2 - float64(ox)
	cy := float64(r.T+r.B)/2 - float64(oy)
	sn, cs := math.Sincos(s.TextAngle * math.Pi / 180)
	f := textXform{float32(cs), float32(sn), float32(-sn), float32(cs), float32(cx - cs*cx + sn*cy), float32(cy - sn*cx - cs*cy)}
	if call(p(g, "SetGraphicsMode"), dc, 2) == 0 || call(p(g, "SetWorldTransform"), dc, uintptr(unsafe.Pointer(&f))) == 0 {
		call(restoreDC, dc, i(-1))
		return 0
	}
	return state
}
func drawRotatedText(dc uintptr, s Shape, ox, oy int) {
	state := beginTextRotation(dc, s, ox, oy)
	if state == 0 {
		return
	}
	defer call(restoreDC, dc, i(-1))
	drawBoxText(dc, s, ox, oy, 0)
}
func unrotateText(s Shape, x, y int) (int, int) {
	r := textBox(s)
	a, b := rotateXY(float64(x), float64(y), float64(r.L+r.R)/2, float64(r.T+r.B)/2, -s.TextAngle)
	return int(math.Round(a)), int(math.Round(b))
}
func textEditorDamage(s Shape) Rect {
	r := textBox(s)
	if s.TextAngle == 0 {
		return expanded(r, max(32, ui(30)))
	}
	cx, cy := float64(r.L+r.R)/2, float64(r.T+r.B)/2
	sn, cs := math.Sincos(s.TextAngle * math.Pi / 180)
	rx := int(math.Ceil(math.Abs(cs)*float64(r.w())/2+math.Abs(sn)*float64(r.h())/2)) + max(40, ui(30))
	ry := int(math.Ceil(math.Abs(sn)*float64(r.w())/2+math.Abs(cs)*float64(r.h())/2)) + max(40, ui(30))
	return rect(int(cx)-rx, int(cy)-ry, 2*rx+1, 2*ry+1)
}
func textHandle(r Rect, j int) Rect {
	x, y := int((r.L+r.R)/2), int((r.T+r.B)/2)
	switch j {
	case 3:
		x, y = int(r.L), int(r.T)
	case 4:
		x, y = int(r.R), int(r.T)
	case 5:
		x, y = int(r.R), int(r.B)
	case 6:
		x, y = int(r.L), int(r.B)
	case 7:
		x = int(r.L)
	case 8:
		x = int(r.R)
	case 9:
		y = int(r.T)
	case 10:
		y = int(r.B)
	case 11:
		y = int(r.T) - ui(18)
	}
	k := max(3, ui(4))
	return rect(x-k, y-k, 2*k+1, 2*k+1)
}

// 1 = body, 2 = border move, 3-6 = scale, 7-10 = reflow, 11 = rotate.
func textHit(s Shape, x, y int) int {
	x, y = unrotateText(s, x, y)
	r := textBox(s)
	for _, j := range []int{3, 4, 5, 6, 11} {
		if expanded(textHandle(r, j), max(2, ui(2))).has(x, y) {
			return j
		}
	}
	if expanded(r, 3).has(x, y) {
		if !r.has(x, y) || abs(x-int(r.L)) <= 1 || abs(x-int(r.R)) <= 1 || abs(y-int(r.T)) <= 1 || abs(y-int(r.B)) <= 1 {
			return 2
		}
		return 1
	}
	return 0
}

var textTransform int
var textOrigin Shape
var transformStart Point

func beginTextTransform(hit, x, y int) {
	textTransform = hit
	textOrigin = *active
	transformStart = Point{int32(x), int32(y)}
	call(setCapture, overlay)
}
func updateTextTransform(x, y int) {
	if active == nil || textTransform == 0 {
		return
	}
	old := textEditorDamage(*active)
	o := textOrigin
	r := textBox(o)
	cx, cy := float64(r.L+r.R)/2, float64(r.T+r.B)/2
	switch textTransform {
	case 2:
		dx, dy := x-int(transformStart.X), y-int(transformStart.Y)
		active.Pts = []Point{{int32(clamp(int(r.L)+dx, int(sel.L), max(int(sel.L), int(sel.R)-r.w()))), int32(clamp(int(r.T)+dy, int(sel.T), max(int(sel.T), int(sel.B)-r.h())))}}
	case 11:
		start := math.Atan2(float64(transformStart.Y)-cy, float64(transformStart.X)-cx)
		now := math.Atan2(float64(y)-cy, float64(x)-cx)
		angle := normalizeAngle(o.TextAngle + (now-start)*180/math.Pi)
		if call(getKeyState, 16)&0x8000 != 0 {
			angle = math.Round(angle/15) * 15
		}
		active.TextAngle = angle
	case 3, 4, 5, 6:
		// Keep the opposite corner anchored, even when the box is rotated.
		left, top, w, h, n := anchoredTextScale(int(r.L), int(r.T), r.w(), r.h(), o.FontSize, textTransform, o.TextAngle, float64(x-int(transformStart.X)), float64(y-int(transformStart.Y)))
		active.TextWidth, active.TextHeight, active.FontSize = w, h, n
		textSize = n
		active.Pts = []Point{{int32(left), int32(top)}}
		if call(getKeyState, 16)&0x8000 != 0 {
			active.TextAngle = 0
		}
		call(sendMessage, editH, 0x30, shapeFont(*active), 0)
	default:
		// Adjust a side without scaling glyphs. Work in unrotated coordinates.
		xx, yy := unrotateText(o, x, y)
		sx, sy := unrotateText(o, int(transformStart.X), int(transformStart.Y))
		dx, dy := xx-sx, yy-sy
		left, top, right, bottom := int(r.L), int(r.T), int(r.R), int(r.B)
		switch textTransform {
		case 7:
			left = min(right-12, left+dx)
		case 8:
			right = max(left+12, right+dx)
		case 9:
			top = min(bottom-12, top+dy)
		case 10:
			bottom = max(top+12, bottom+dy)
		}
		// Preserve the opposite edge in world space as the center changes.
		ncx, ncy := float64(left+right)/2, float64(top+bottom)/2
		wcx, wcy := rotateXY(ncx, ncy, cx, cy, o.TextAngle)
		active.TextWidth, active.TextHeight = min(sw, right-left), min(screenH, bottom-top)
		active.Pts = []Point{{int32(math.Round(wcx - float64(active.TextWidth)/2)), int32(math.Round(wcy - float64(active.TextHeight)/2))}}
	}
	// Moving/rotating does not change the native text layout.
	if textTransform == 2 {
		positionEditor()
	} else if textTransform != 11 {
		resizeEditor()
	}
	updateIMEPosition()
	damage(old)
	damage(textEditorDamage(*active))
	damage(optionsRect())
}

var im = syscall.NewLazyDLL("imm32.dll")

func imeComposing(h uintptr) bool {
	ctx := call(p(im, "ImmGetContext"), h)
	if ctx == 0 {
		return false
	}
	defer call(p(im, "ImmReleaseContext"), h, ctx)
	return int32(call(p(im, "ImmGetCompositionStringW"), ctx, 8, 0, 0)) > 0
}
func selectEditorWord(x, y int) {
	if active == nil || editH == 0 {
		return
	}
	textSelecting = false
	call(releaseCapture)
	call(setFocus, editH)
	runes := []rune(active.Text)
	n := editorCharAt(x, y)
	pos := 0
	j := 0
	for j < len(runes) && pos+len(utf16.Encode(runes[j:j+1])) <= n {
		pos += len(utf16.Encode(runes[j : j+1]))
		j++
	}
	if j == len(runes) {
		return
	}
	a, b := j, j+1
	word := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_' }
	if word(runes[j]) && !unicode.Is(unicode.Han, runes[j]) {
		for a > 0 && word(runes[a-1]) && !unicode.Is(unicode.Han, runes[a-1]) {
			a--
		}
		for b < len(runes) && word(runes[b]) && !unicode.Is(unicode.Han, runes[b]) {
			b++
		}
	}
	call(sendMessage, editH, 0xb1, i(len(utf16.Encode(runes[:a]))), i(len(utf16.Encode(runes[:b]))))
	damage(textEditorDamage(*active))
}

// IMM32 composition/candidate placement uses client coordinates. Convert the
// logical caret through the same rotation used by the drawing code.
type imeCandidate struct {
	Index, Style uint32
	Pos          Point
	Area         Rect
}
type imeComposition struct {
	Style uint32
	Pos   Point
	Area  Rect
}

func updateIMEPosition() {
	if !editing || editH == 0 || active == nil || call(p(u, "GetFocus")) != editH {
		return
	}
	var q Point
	if call(p(u, "GetCaretPos"), uintptr(unsafe.Pointer(&q))) == 0 {
		return
	}
	r := textBox(*active)
	x, y := rotateXY(float64(r.L+q.X), float64(r.T+q.Y), float64(r.L+r.R)/2, float64(r.T+r.B)/2, active.TextAngle)
	q = Point{int32(math.Round(x)) - r.L, int32(math.Round(y)) - r.T}
	ctx := call(p(im, "ImmGetContext"), editH)
	if ctx == 0 {
		return
	}
	defer call(p(im, "ImmReleaseContext"), editH, ctx)
	c := imeComposition{Style: 2, Pos: q}
	call(p(im, "ImmSetCompositionWindow"), ctx, uintptr(unsafe.Pointer(&c)))
	cnd := imeCandidate{Style: 0x40, Pos: Point{q.X, q.Y + int32(max(1, active.TextLineHeight))}, Area: rect(int(q.X), int(q.Y), 1, max(1, active.TextLineHeight))}
	call(p(im, "ImmSetCandidateWindow"), ctx, uintptr(unsafe.Pointer(&cnd)))
}
func completeIME() {
	if editH == 0 || !imeComposing(editH) {
		return
	}
	h := editH
	ctx := call(p(im, "ImmGetContext"), h)
	if ctx == 0 {
		return
	}
	call(p(im, "ImmNotifyIME"), ctx, 0x15, 1, 0) // NI_COMPOSITIONSTR, CPS_COMPLETE
	call(p(im, "ImmReleaseContext"), h, ctx)
}
