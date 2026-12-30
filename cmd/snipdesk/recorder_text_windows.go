package main

import (
	"strings"
	"syscall"
	"unsafe"
)

var recTextEditCB = syscall.NewCallback(recTextEditProc)

func recLiveStartText(a *recUI, q Point, j int) {
	l := a.live
	recLiveFinishText(a, true)
	s := Shape{Kind: "text", Pts: []Point{q}, C: l.color, FontSize: l.fontSize, Bold: l.bold, TextWidth: autoTextWidth(0, l.fontSize, a.selection.w()), TextHeight: autoTextHeight(1, l.fontSize+6, a.selection.h())}
	if j >= 0 && j < len(l.shapes) {
		s = cloneShapes(l.shapes[j : j+1])[0]
		l.fontSize = clamp(s.FontSize, 8, 96)
		l.bold = s.Bold
		l.color = s.C
	} else {
		x, y, w, h := autoTextRect(int(q.X), int(q.Y), s.TextWidth, s.TextHeight, int(a.selection.L), int(a.selection.T), int(a.selection.R), int(a.selection.B))
		s.Pts = []Point{{int32(x), int32(y)}}
		s.TextWidth = w
		s.TextHeight = h
	}
	l.textDraft = &s
	l.editIndex = j
	l.selected = -1
	r := textBox(s)
	h := call(createWindow, 0, str("EDIT"), str(s.Text), 0x40000000|0x0004|0x0040|0x1000, i(int(r.L-a.selection.L)), i(int(r.T-a.selection.T)), i(r.w()), i(r.h()), l.h, 0, inst, 0)
	if h == 0 {
		l.textDraft = nil
		l.editIndex = -1
		l.snapshot()
		return
	}
	l.edit = h
	l.editProc = call(setWndLong, h, i(-4), recTextEditCB)
	region := call(p(g, "CreateRectRgn"), 0, 0, 0, 0)
	if l.editProc == 0 || region == 0 || call(p(u, "SetWindowRgn"), h, region, 0) == 0 {
		if region != 0 {
			call(deleteObj, region)
		}
		recLiveFinishText(a, false)
		alert("无法创建透明文字输入框。")
		return
	}
	call(sendMessage, h, 0x30, shapeFont(s), 0)
	call(sendMessage, h, 0xc5, 2000, 0)
	call(setWindowPos, h, 0, 0, 0, 0, 0, 0x205f)
	call(setForeground, l.h)
	call(setFocus, h)
	call(sendMessage, h, 0xb1, i(-1), i(-1))
	recLiveReadText(a)
}
func recTextEditProc(h, m, w, v uintptr) uintptr {
	a := rec
	if a == nil || a.live == nil || a.live.edit != h {
		return call(defWindow, h, m, w, v)
	}
	l := a.live
	switch m {
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		var ps Paint
		call(beginPaint, h, uintptr(unsafe.Pointer(&ps)))
		call(endPaint, h, uintptr(unsafe.Pointer(&ps)))
		return 0
	case 0x85, 0x317, 0x318:
		return 0
	case WM_KEYDOWN:
		if (w == 27 || w == 13 && call(getKeyState, 17)&0x8000 != 0) && !imeComposing(h) {
			call(postMessage, l.h, wmFinishText, h, 0)
			return 0
		}
	case WM_CHAR:
		if (w == 27 || (w == 13 || w == 10) && call(getKeyState, 17)&0x8000 != 0) && !imeComposing(h) {
			return 0
		}
	case WM_MOUSEWHEEL:
		n, r := accumulateWheel(l.wheel, hi(w))
		l.wheel = r
		if n != 0 {
			recLiveAdjust(a, n)
		}
		return 0
	}
	result := call(callWndProc, l.editProc, h, m, w, v)
	if l.edit == h {
		switch m {
		case WM_KEYDOWN, WM_CHAR, 0xc, 0x10d, 0x10e, 0x10f, 0x300, 0x302, 0x303, 0x304, 7, 8, 0xb1:
			recLiveReadText(a)
		}
	}
	return result
}
func recLiveReadText(a *recUI) {
	l := a.live
	if l == nil || l.edit == 0 || l.textDraft == nil || l.textBusy {
		return
	}
	l.textBusy = true
	defer func() { l.textBusy = false }()
	h, s := l.edit, l.textDraft
	n := clamp(int(call(getTextLength, h)), 0, 2000)
	buf := make([]uint16, n+1)
	n = clamp(int(call(getText, h, uintptr(unsafe.Pointer(&buf[0])), i(len(buf)))), 0, n)
	buf = buf[:n]
	s.Text = syscall.UTF16ToString(buf)
	dc := call(getDC, h)
	if dc == 0 {
		return
	}
	old := call(selectObj, dc, shapeFont(*s))
	var q Point
	call(p(g, "GetTextExtentPoint32W"), dc, str("Mg"), 2, uintptr(unsafe.Pointer(&q)))
	lh := max(1, int(q.Y))
	if q.Y <= 0 {
		lh = s.FontSize + 4
	}
	width := 0
	for _, ln := range strings.Split(strings.ReplaceAll(s.Text, "\r\n", "\n"), "\n") {
		var r Rect
		call(drawText, dc, str(ln), i(-1), uintptr(unsafe.Pointer(&r)), 0x400|0x20|0x40|0x800)
		width = max(width, r.w())
	}
	call(selectObj, dc, old)
	call(releaseDC, h, dc)
	w := autoTextWidth(width, s.FontSize, a.selection.w())
	r := textBox(*s)
	x, y, w, ht := autoTextRect(int(r.L), int(r.T), w, s.TextHeight, int(a.selection.L), int(a.selection.T), int(a.selection.R), int(a.selection.B))
	layout := func() {
		s.Pts = []Point{{int32(x), int32(y)}}
		s.TextWidth = w
		s.TextHeight = ht
		call(setWindowPos, h, 0, i(x-int(a.selection.L)), i(y-int(a.selection.T)), i(w), i(ht), 0x201c)
		inner := rect(textPad, textPad, max(1, w-2*textPad), max(1, ht-2*textPad))
		call(sendMessage, h, 0xb4, 0, uintptr(unsafe.Pointer(&inner)))
	}
	layout()
	count := clamp(int(call(sendMessage, h, 0xba, 0, 0)), 1, n+1)
	x, y, w, ht = autoTextRect(x, y, w, autoTextHeight(count, lh, a.selection.h()), int(a.selection.L), int(a.selection.T), int(a.selection.R), int(a.selection.B))
	layout()
	count = clamp(int(call(sendMessage, h, 0xba, 0, 0)), 1, n+1)
	s.TextLines = nil
	s.TextLineHeight = lh
	for j := 0; j < count; j++ {
		start := int(int32(call(sendMessage, h, 0xbb, i(j), 0)))
		if start < 0 || start > n {
			break
		}
		length := max(0, int(int32(call(sendMessage, h, 0xc1, i(start), 0))))
		s.TextLines = append(s.TextLines, strings.TrimRight(syscall.UTF16ToString(buf[start:clamp(start+length, start, n)]), "\r\n"))
	}
	// Candidate window follows the input box instead of the toolbar.
	xy := call(sendMessage, h, 0xd6, uintptr(n), 0)
	if int32(xy) != -1 {
		im := call(p(syscall.NewLazyDLL("imm32.dll"), "ImmGetContext"), h)
		if im != 0 {
			cf := struct {
				Style uint32
				Pt    Point
				Area  Rect
			}{2, Point{int32(lo(xy)), int32(hi(xy) + lh)}, Rect{}}
			call(p(syscall.NewLazyDLL("imm32.dll"), "ImmSetCompositionWindow"), im, uintptr(unsafe.Pointer(&cf)))
			call(p(syscall.NewLazyDLL("imm32.dll"), "ImmReleaseContext"), h, im)
		}
	}
	l.snapshot()
	recLiveRender(a, false)
	recLiveInvalidate(a)
}
func recLiveFinishText(a *recUI, apply bool) {
	l := a.live
	if l == nil || l.textDraft == nil {
		return
	}
	if apply && l.edit != 0 {
		if imeComposing(l.edit) {
			im := call(p(syscall.NewLazyDLL("imm32.dll"), "ImmGetContext"), l.edit)
			if im != 0 {
				call(p(syscall.NewLazyDLL("imm32.dll"), "ImmNotifyIME"), im, 0x15, 1, 0)
				call(p(syscall.NewLazyDLL("imm32.dll"), "ImmReleaseContext"), l.edit, im)
			}
		}
		recLiveReadText(a)
	}
	s, j := *l.textDraft, l.editIndex
	h := l.edit
	l.edit = 0
	l.editIndex = -1
	l.textDraft = nil
	if h != 0 {
		call(destroyWindow, h)
	}
	if apply {
		if j >= 0 && j < len(l.shapes) {
			if !sameTextAnnotation(l.shapes[j], s) {
				l.checkpoint()
				if s.Text == "" {
					l.shapes = append(l.shapes[:j], l.shapes[j+1:]...)
				} else {
					l.shapes[j] = s
				}
			}
		} else if s.Text != "" {
			l.checkpoint()
			l.shapes = append(l.shapes, s)
		}
	}
	l.snapshot()
	recLiveInvalidate(a)
}
