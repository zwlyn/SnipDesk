package main

import (
	"strconv"
	"syscall"
	"unsafe"
)

var (
	prefWhite  = color(255, 255, 255)
	prefSide   = color(246, 248, 251)
	prefInk    = color(33, 43, 57)
	prefMuted  = color(82, 96, 114)
	prefBorder = color(212, 220, 230)
	prefAccent = color(36, 112, 215)
	prefPale   = color(231, 240, 253)
)

func prefFontWeight(size, weight int) uintptr {
	return call(createFont, i(-prefPx(size)), 0, 0, 0, i(weight), 0, 0, 0, 1, 0, 0, 6, 0, str("Microsoft YaHei UI"))
}
func initPrefTheme() {
	prefFont = prefFontWeight(15, 400)
	prefTitleFont = prefFontWeight(24, 500)
	prefStrongFont = prefFontWeight(15, 500)
	prefSmallFont = prefFontWeight(13, 400)
	prefWhiteBrush = call(brush, prefWhite)
}

var prefBackgroundBuffer *Bitmap
var prefBackgroundPage = -1
var prefButtonBuffer *Bitmap

func freePrefTheme() {
	if prefBackgroundBuffer != nil {
		prefBackgroundBuffer.free()
		prefBackgroundBuffer = nil
	}
	if prefButtonBuffer != nil {
		prefButtonBuffer.free()
		prefButtonBuffer = nil
	}
	prefBackgroundPage = -1
	for _, v := range []*uintptr{&prefFont, &prefTitleFont, &prefStrongFont, &prefSmallFont, &prefWhiteBrush} {
		if *v != 0 {
			call(deleteObj, *v)
			*v = 0
		}
	}
}
func workForMonitor(m uintptr) (Rect, bool) {
	type mi struct {
		Size          uint32
		Monitor, Work Rect
		Flags         uint32
	}
	a := mi{Size: uint32(unsafe.Sizeof(mi{}))}
	if m != 0 && call(p(u, "GetMonitorInfoW"), m, uintptr(unsafe.Pointer(&a))) != 0 {
		return a.Work, true
	}
	return Rect{}, false
}
func prefWorkAreaRect(r Rect) Rect {
	m := call(p(u, "MonitorFromRect"), uintptr(unsafe.Pointer(&r)), 2)
	if a, ok := workForMonitor(m); ok {
		return a
	}
	return prefWorkArea(0)
}
func prefWorkArea(h uintptr) Rect {
	if h != 0 {
		if a, ok := workForMonitor(call(p(u, "MonitorFromWindow"), h, 2)); ok {
			return a
		}
	}
	var r Rect
	if call(p(u, "SystemParametersInfoW"), 48, 0, uintptr(unsafe.Pointer(&r)), 0) != 0 {
		return r
	}
	return rect(0, 0, int(call(getMetric, 0)), int(call(getMetric, 1)))
}
func fitPrefScale(dpi int, work Rect) int { return prefFit(dpi, work.w(), work.h()) }
func prefWindowSize() (int, int) {
	r := rect(0, 0, prefPx(prefClientW), prefPx(prefClientH))
	// Current system window frame, not UI content scale; preserve full client area.
	if f := p(u, "AdjustWindowRectExForDpi"); f.Find() == nil {
		dpi := 96
		if prefH != 0 {
			if d := p(u, "GetDpiForWindow"); d.Find() == nil {
				dpi = int(call(d, prefH))
			}
		} else if d := p(u, "GetDpiForSystem"); d.Find() == nil {
			dpi = int(call(d))
		}
		if call(f, uintptr(unsafe.Pointer(&r)), 0x02ca0000, 0, 0, i(dpi)) != 0 {
			return r.w(), r.h()
		}
	}
	call(p(u, "AdjustWindowRectEx"), uintptr(unsafe.Pointer(&r)), 0x02ca0000, 0, 0)
	return r.w(), r.h()
}
func centerPref(work Rect, w, h int) (int, int) {
	return int(work.L) + max(0, (work.w()-w)/2), int(work.T) + max(0, (work.h()-h)/2)
}
func pr(x, y, w, h int) Rect {
	return rect(prefPx(x), prefPx(y), prefPx(x+w)-prefPx(x), prefPx(y+h)-prefPx(y))
}
func paintPrefBackground(h, dc uintptr) {
	var r Rect
	call(getClientRect, h, uintptr(unsafe.Pointer(&r)))
	fill(dc, r, prefWhite)
	fill(dc, rect(0, 0, prefPx(164), r.h()), prefSide)
	fill(dc, rect(prefPx(164), 0, 1, r.h()), prefBorder)
	// Brand: native app icon plus product name. Draw directly, no asset scaling from screen captures.
	call(p(u, "DrawIconEx"), dc, i(prefPx(20)), i(prefPx(23)), iconHandle, i(prefPx(26)), i(prefPx(26)), 0, 0, 3)
	text(dc, pr(53, 20, 105, 30), "SnipDesk", prefInk, prefStrongFont, 4|32)
	text(dc, pr(20, 54, 132, 19), "首选项", prefMuted, prefSmallFont, 4|32)
	text(dc, pr(20, 560, 130, 22), "VERSION 46.0", prefMuted, prefSmallFont, 4|32)
	fill(dc, pr(196, 96, 536, 1), prefBorder)
	fill(dc, pr(164, 503, 596, 1), prefBorder)
	// Section separators are visual only; controls stay native and keyboard accessible.
	switch prefPage {
	case 0:
		fill(dc, pr(196, 284, 536, 1), prefBorder)
	case 1:
		fill(dc, pr(196, 247, 536, 1), prefBorder)
	case 2:
		fill(dc, pr(196, 207, 536, 1), prefBorder)
	case 3:
		fill(dc, pr(196, 130, 536, 1), prefBorder)
	case 4:
		fill(dc, pr(196, 239, 536, 1), prefBorder)
	case 5:
		fill(dc, pr(196, 248, 536, 1), prefBorder)
	}
}

// DRAWITEMSTRUCT; Go alignment matches Windows x64.
type prefDrawItem struct {
	CtlType, CtlID, ItemID, Action, State uint32
	H, DC                                 uintptr
	R                                     Rect
	Data                                  uintptr
}

func prefRound(dc uintptr, r Rect, bg, edge uintptr, radius int) {
	if r.w() < 2 || r.h() < 2 {
		return
	}
	if smoothUIRound(dc, r, bg, edge, radius) {
		return
	}
	pn := call(pen, 0, 1, edge)
	b := call(brush, bg)
	op := call(selectObj, dc, pn)
	ob := call(selectObj, dc, b)
	call(p(g, "RoundRect"), dc, i(int(r.L)), i(int(r.T)), i(int(r.R)), i(int(r.B)), i(radius), i(radius))
	call(selectObj, dc, ob)
	call(selectObj, dc, op)
	call(deleteObj, b)
	call(deleteObj, pn)
}
func prefButtonText(h uintptr) string {
	n := min(300, int(call(getTextLength, h)))
	if n < 0 {
		return ""
	}
	b := make([]uint16, n+1)
	call(getText, h, uintptr(unsafe.Pointer(&b[0])), i(n+1))
	return syscall.UTF16ToString(b)
}
func drawPrefButton(d *prefDrawItem) bool {
	if d.CtlType != 4 {
		return false
	}
	w, h := d.R.w(), d.R.h()
	if w <= 0 || h <= 0 {
		return true
	}
	if prefButtonBuffer == nil || prefButtonBuffer.W < w || prefButtonBuffer.H < h {
		bw, bh := w, h
		if prefButtonBuffer != nil {
			bw = max(bw, prefButtonBuffer.W)
			bh = max(bh, prefButtonBuffer.H)
			prefButtonBuffer.free()
		}
		prefButtonBuffer = newBitmap(bw, bh)
	}
	if prefButtonBuffer == nil {
		return drawPrefButtonInner(d)
	}
	local := *d
	local.DC = prefButtonBuffer.DC
	local.R = rect(0, 0, w, h)
	ok := drawPrefButtonInner(&local)
	if ok {
		blt(d.DC, int(d.R.L), int(d.R.T), w, h, local.DC, 0, 0)
	}
	return ok
}
func drawPrefButtonInner(d *prefDrawItem) bool {
	id := int(d.CtlID)
	nav := id >= prefTab && id < prefTab+len(prefTabs)
	record := id >= prefRecord && id < prefRecord+hotCount
	clear := id >= prefClear && id < prefClear+hotCount
	bg, edge, ink := prefWhite, prefBorder, prefInk
	base := prefWhite
	hover := d.H == prefHover
	pressed := d.State&1 != 0
	disabled := d.State&4 != 0
	focused := d.State&0x10 != 0
	font := prefFont
	if nav {
		base = prefSide
		bg = prefSide
		edge = prefSide
		if id-prefTab == prefPage {
			bg = prefPale
			edge = prefPale
			ink = prefAccent
			font = prefStrongFont
		} else if hover {
			bg = color(234, 238, 244)
			edge = bg
		}
	}
	if !nav && hover {
		bg = color(247, 250, 255)
		edge = color(172, 194, 225)
	}
	if id == prefOK {
		bg = prefAccent
		edge = bg
		ink = prefWhite
		font = prefStrongFont
		if hover {
			bg = color(29, 98, 196)
			edge = bg
		}
	}
	if id == prefApply && !disabled {
		ink = prefAccent
		edge = color(163, 193, 235)
	}
	if clear || id == prefReset {
		ink = prefMuted
	}
	if record {
		if prefDraft.keys()[id-prefRecord].Key == 0 {
			ink = prefMuted
		}
		if hotConflict(id - prefRecord) {
			ink = color(173, 85, 16)
			edge = color(219, 167, 95)
		}
		if recording == id-prefRecord {
			bg = prefPale
			edge = prefAccent
			ink = prefAccent
		}
	}
	if pressed && !disabled {
		if id == prefOK {
			bg = color(23, 83, 168)
		} else {
			bg = color(218, 233, 252)
		}
		edge = bg
	}
	if disabled {
		bg = color(248, 249, 251)
		edge = color(230, 234, 240)
		ink = color(158, 168, 182)
	}
	if focused && !disabled && !nav && id != prefOK {
		edge = prefAccent
	}
	fill(d.DC, d.R, base)
	r := expanded(d.R, -1)
	prefRound(d.DC, r, bg, edge, max(4, prefPx(8)))
	t := prefButtonText(d.H)
	if nav {
		// One consistent navigation glyph family: thin outlines, equal visual bounds.
		navGlyph(d.DC, id-prefTab, int(r.L)+prefPx(12), int(r.T)+(r.h()-prefPx(18))/2, ink)
		if id-prefTab == prefPage {
			fill(d.DC, rect(int(r.L)+prefPx(3), int(r.T)+prefPx(9), max(2, prefPx(3)), r.h()-prefPx(18)), prefAccent)
		}
		rr := r
		rr.L += int32(prefPx(39))
		text(d.DC, rr, t, ink, font, 4|32|0x8000)
	} else {
		text(d.DC, r, t, ink, font, 1|4|32|0x8000)
	}
	if focused && !disabled {
		q := expanded(r, -max(3, prefPx(3)))
		call(p(u, "DrawFocusRect"), d.DC, uintptr(unsafe.Pointer(&q)))
	}
	return true
}
func navGlyph(dc uintptr, n, x, y int, c uintptr) {
	if drawUIVector(dc, "nav"+strconv.Itoa(n), x, y, prefPx(18), c) {
		return
	}
	// Draw on the logical 18px canvas using one consistent pen.
	// GDI shape rendering is deliberately small; no font-dependent icon characters.
	s := max(1, prefPx(1))
	pn := call(pen, 0, i(s), c)
	op := call(selectObj, dc, pn)
	ob := call(selectObj, dc, call(stock, 5))
	defer func() { call(selectObj, dc, ob); call(selectObj, dc, op); call(deleteObj, pn) }()
	seg := func(a, b, e, f int) { line(dc, x+prefPx(a), y+prefPx(b), x+prefPx(e), y+prefPx(f)) }
	box := func(a, b, e, f int) {
		call(rectangle, dc, i(x+prefPx(a)), i(y+prefPx(b)), i(x+prefPx(e)), i(y+prefPx(f)))
	}
	circ := func(a, b, e, f int) {
		call(ellipse, dc, i(x+prefPx(a)), i(y+prefPx(b)), i(x+prefPx(e)), i(y+prefPx(f)))
	}
	switch n {
	case 0:
		for _, v := range []int{4, 9, 14} {
			seg(2, v, 16, v)
		}
		circ(5, 2, 9, 6)
		circ(10, 7, 14, 11)
		circ(5, 12, 9, 16)
	case 1:
		seg(2, 6, 2, 2)
		seg(2, 2, 6, 2)
		seg(12, 2, 16, 2)
		seg(16, 2, 16, 6)
		seg(2, 12, 2, 16)
		seg(2, 16, 6, 16)
		seg(12, 16, 16, 16)
		seg(16, 16, 16, 12)
		seg(9, 6, 9, 12)
		seg(6, 9, 12, 9)
	case 2:
		box(3, 2, 16, 12)
		seg(7, 12, 7, 16)
		seg(5, 16, 11, 16)
		seg(5, 6, 14, 6)
	case 3:
		box(1, 4, 17, 14)
		for _, v := range []int{4, 7, 10, 13} {
			seg(v, 7, v+1, 7)
			seg(v, 10, v+1, 10)
		}
		seg(6, 12, 12, 12)
	case 4:
		box(3, 2, 15, 16)
		seg(6, 2, 6, 7)
		seg(6, 7, 12, 7)
		seg(12, 7, 12, 2)
		seg(6, 11, 12, 11)
		seg(6, 14, 12, 14)
	case 5:
		circ(1, 1, 17, 17)
		seg(9, 7, 9, 13)
		seg(9, 4, 9, 5)
	}
}

// Cache the static page background. Windows clips the final blit to the paint region.
func paintPrefBuffered(h, dc uintptr) {
	var r Rect
	call(getClientRect, h, uintptr(unsafe.Pointer(&r)))
	if r.w() <= 0 || r.h() <= 0 {
		return
	}
	if prefBackgroundBuffer == nil || prefBackgroundBuffer.W != r.w() || prefBackgroundBuffer.H != r.h() {
		if prefBackgroundBuffer != nil {
			prefBackgroundBuffer.free()
		}
		prefBackgroundBuffer = newBitmap(r.w(), r.h())
		prefBackgroundPage = -1
	}
	if prefBackgroundBuffer == nil {
		paintPrefBackground(h, dc)
		return
	}
	if prefBackgroundPage != prefPage {
		paintPrefBackground(h, prefBackgroundBuffer.DC)
		prefBackgroundPage = prefPage
	}
	blt(dc, 0, 0, r.w(), r.h(), prefBackgroundBuffer.DC, 0, 0)
}
