package main

import (
	"bytes"
	"fmt"
	"time"
	"unsafe"
)

const scrollTimer = 81

type scrollUI struct {
	h, owner       uintptr
	region, work   Rect
	borders        []uintptr
	panelW, panelH int
	doc            *scrollDocument
	sample         scrollFrame
	result, thumb  *Bitmap
	busy, finished bool
	finishPending  bool
	finishDeadline time.Time
	target         uintptr
	unmatchedSince time.Time
	captureBitmap  *Bitmap
	status         string
	viewX, viewY   int
	editPin        uintptr
	editX, editY   int
	failedSample   scrollFrame
	zoom           bool
	lastChange     time.Time
	percent        int
}

var longShot *scrollUI
var scrollOpeningEdit bool

func scrollRead(a *scrollUI) (scrollFrame, bool) {
	r := a.region
	if a.captureBitmap == nil {
		a.captureBitmap = newBitmap(r.w(), r.h())
	}
	b := a.captureBitmap
	if b == nil {
		return scrollFrame{}, false
	}
	dc := call(getDC, 0)
	if dc == 0 {
		return scrollFrame{}, false
	}
	ok := call(bitBlt, b.DC, 0, 0, i(b.W), i(b.H), dc, i(int(r.L)), i(int(r.T)), SRCCOPY|CAPTUREBLT)
	call(releaseDC, 0, dc)
	call(gdiFlush)
	if ok == 0 {
		return scrollFrame{}, false
	}
	if a.sample.valid() && bytes.Equal(a.sample.pix, b.Data) {
		return a.sample, true
	}
	return scrollFrame{b.W, b.H, append([]byte(nil), b.Data...)}, true
}
func scrollRoot(h uintptr) uintptr {
	if h == 0 {
		return 0
	}
	return call(p(u, "GetAncestor"), h, 2)
}
func scrollWindowAt(x, y int) uintptr {
	return scrollRoot(call(p(u, "WindowFromPoint"), uintptr(uint64(uint32(x))|uint64(uint32(y))<<32)))
}
func startScrollCapture() {
	if !valid() || editingPin != 0 || rec != nil || longShot != nil || drag != 0 || wmH != 0 || saving || refreshShotPending || captureBase != nil {
		return
	}
	if sel.w() < 80 || sel.h() < 100 || int64(sel.w())*int64(sel.h()) > 8_000_000 {
		alert("长截图选区至少 80×100，且不超过 800 万像素。请选择实际滚动内容。 ")
		return
	}
	commitText()
	finishPolyline()

	r := rect(int(sel.L)+screenX, int(sel.T)+screenY, sel.w(), sel.h())
	work := prefWorkAreaRect(r)
	var pos Rect
	ok := false
	percent := max(100, dpiForMonitorHandle(call(p(u, "MonitorFromRect"), uintptr(unsafe.Pointer(&r)), 2))*100/96)
	panelPercent := percent
	for _, sz := range [][2]int{{338, 158}, {338, 96}, {300, 96}, {300, 72}} {
		if pos, ok = scrollControlPlace(r, work, scaledUI(sz[0], percent), scaledUI(sz[1], percent)); ok {
			break
		}
	}
	if !ok {
		panelPercent = 100
		for _, m := range monitors {
			q := rect(int(m.L)+screenX, int(m.T)+screenY, m.w(), m.h())
			if pos, ok = recPlace(r, q, 338, 158); ok {
				break
			}
			if !rectOverlap(r, q) && q.w() >= 338 && q.h() >= 158 {
				pos = rect(int(q.L)+8, int(q.T)+8, 338, 158)
				ok = true
				break
			}
		}
	}
	if !ok {
		alert("选区周围没有控制条空间。请缩小选区，留出约 80 像素高度，或使用另一显示器。 ")
		return
	}
	// Preserve the selected first viewport before hiding the screenshot window. This
	// avoids dropping the top of the page if the user immediately scrolls.
	call(gdiFlush)
	first := scrollFrame{sel.w(), sel.h(), make([]byte, sel.w()*sel.h()*4)}
	for y := 0; y < first.h; y++ {
		off := ((int(sel.T)+y)*original.W + int(sel.L)) * 4
		copy(first.pix[y*first.w*4:(y+1)*first.w*4], original.Data[off:off+first.w*4])
	}
	a := &scrollUI{owner: overlay, region: r, work: work, panelW: pos.w(), panelH: pos.h(), doc: newScrollDocument(first), percent: panelPercent, lastChange: time.Now(), status: "首帧已采集 · 可向上或向下滚动"}
	stopOCR()
	if mode == "ocr" {
		mode = "move"
	}
	recSuspendedOverlay = overlay
	call(killTimer, overlay, 1)
	tipVisible = false
	call(releaseCapture)
	call(showWindow, overlay, 0)
	a.target = scrollWindowAt(int(r.L)+r.w()/2, int(r.T)+r.h()/2)
	// Create a separate topmost panel, outside every sampled pixel.
	a.h = call(createWindow, WS_EX_TOPMOST|WS_EX_TOOLWINDOW, str("SnipDeskScroll"), str("长截图"), WS_POPUP, i(int(pos.L)), i(int(pos.T)), i(pos.w()), i(pos.h()), 0, 0, inst, 0)
	if a.h == 0 {
		restoreRecordingCapture(a.owner)
		alert("无法创建长截图控制条。")
		return
	}
	longShot = a
	scrollThumb(a)
	for _, q := range []Rect{rect(int(r.L)-2, int(r.T)-2, r.w()+4, 2), rect(int(r.L)-2, int(r.B), r.w()+4, 2), rect(int(r.L)-2, int(r.T), 2, r.h()), rect(int(r.R), int(r.T), 2, r.h())} {
		h := call(createWindow, WS_EX_TOPMOST|WS_EX_TOOLWINDOW|0x08000000|0x20, str("SnipDeskRecBorder"), str(""), WS_POPUP, i(int(q.L)), i(int(q.T)), i(q.w()), i(q.h()), 0, 0, inst, 0)
		if h != 0 {
			a.borders = append(a.borders, h)
			call(showWindow, h, 4)
		}
	}
	call(showWindow, a.h, 4)
	call(updateWindow, a.h)
	if call(setTimer, a.h, scrollTimer, 50, 0) == 0 {
		closeScroll(true)
		alert("无法启动长截图采集定时器。")
		return
	}
}
func scrollRepaint(a *scrollUI) {
	if a != nil && a.h != 0 {
		call(invalidate, a.h, 0, 0)
	}
}
func scrollThumb(a *scrollUI) {
	a.thumb.free()
	a.thumb = nil
	if a.doc == nil || a.panelH < scaledUI(140, max(100, a.percent)) {
		return
	}
	d := a.doc
	tw, th := min(scaledUI(100, max(100, a.percent)), a.panelW/3), max(20, a.panelH-scaledUI(103, max(100, a.percent)))
	// fit entire document, keep the latest image available through result scrolling.
	if int64(d.w)*int64(th) > int64(d.h)*int64(tw) {
		th = max(1, tw*d.h/d.w)
	} else {
		tw = max(1, th*d.w/d.h)
	}
	b := newBitmap(tw, th)
	if b == nil {
		return
	}
	for y := 0; y < th; y++ {
		for x := 0; x < tw; x++ {
			j := (y*d.h/th*d.w + x*d.w/tw) * 4
			copy(b.Data[(y*tw+x)*4:], d.pix[j:j+4])
		}
	}
	a.thumb = b
}

// The old 160ms timer required two consecutive identical viewports before
// matching. That discarded every intermediate frame during smooth scrolling.
// Try every changed viewport instead; only the verified match advances the
// document. Unmatched images are never used as a new stitching anchor.
func scrollTick(a *scrollUI) {
	if a.busy || a.finished {
		return
	}
	a.busy = true
	oldStatus := a.status
	oldCount := 0
	if a.doc != nil {
		oldCount = a.doc.count
	}
	defer func() {
		a.busy = false
		if oldStatus != a.status || a.doc != nil && oldCount != a.doc.count {
			scrollRepaint(a)
		}
		if a.finishPending && longShot == a && (a.doc != nil && scrollSame(a.doc.last, a.sample) && time.Since(a.lastChange) >= 180*time.Millisecond || time.Now().After(a.finishDeadline)) {
			a.finishPending = false
			scrollFinish(a)
		}
	}()
	x, y := int(a.region.L)+a.region.w()/2, int(a.region.T)+a.region.h()/2
	if a.target != 0 && scrollWindowAt(x, y) != a.target {
		a.status = "目标页面被遮挡，请恢复后继续"
		a.sample = scrollFrame{}
		return
	}
	f, ok := scrollRead(a)
	if !ok {
		a.status = "读取屏幕失败，可继续重试"
		a.sample = scrollFrame{}
		return
	}
	scrollAcceptSample(a, f)
}
func scrollProgress(a *scrollUI) string {
	return fmt.Sprintf("已拼接 %d 段 · %d × %d", a.doc.count, a.doc.w, a.doc.h)
}
func scrollAcceptSample(a *scrollUI, f scrollFrame) {
	if !a.sample.valid() || !bytes.Equal(a.sample.pix, f.pix) {
		a.lastChange = time.Now()
	}
	a.sample = f
	if a.doc == nil {
		a.doc = newScrollDocument(f)
		scrollThumb(a)
		a.status = scrollProgress(a)
		return
	}
	if scrollSame(a.doc.last, f) {
		a.failedSample = scrollFrame{}
		a.unmatchedSince = time.Time{}
		a.status = scrollProgress(a)
		return
	}
	if a.failedSample.valid() && scrollSame(a.failedSample, f) {
		if a.status != "已达到长图尺寸上限，请完成并保存" && !a.unmatchedSince.IsZero() && time.Since(a.unmatchedSince) > 450*time.Millisecond {
			a.status = "暂未接上 · 请反向滚回一点"
		}
		return
	}
	changed, e := a.doc.add(f)
	if e != nil {
		a.failedSample = f
		if a.unmatchedSince.IsZero() {
			a.unmatchedSince = time.Now()
		}
		if e.Error() == "已达到长图尺寸上限，请完成并保存" {
			a.status = e.Error()
			return
		}
		if time.Since(a.unmatchedSince) > 450*time.Millisecond {
			a.status = "暂未接上 · 请反向滚回一点"
		}
		return
	}
	a.failedSample = scrollFrame{}
	a.unmatchedSince = time.Time{}
	if changed {
		scrollThumb(a)
	}
	a.status = scrollProgress(a)
}
func scrollRemoveBorders(a *scrollUI) {
	for _, h := range a.borders {
		call(destroyWindow, h)
	}
	a.borders = nil
}
func closeScroll(restore bool) {
	a := longShot
	if a == nil {
		return
	}
	longShot = nil
	if a.h != 0 {
		call(killTimer, a.h, scrollTimer)
	}
	scrollRemoveBorders(a)
	a.thumb.free()
	a.result.free()
	a.captureBitmap.free()
	a.captureBitmap = nil
	a.doc = nil
	a.sample = scrollFrame{}
	if a.editPin != 0 {
		call(destroyWindow, a.editPin)
		a.editPin = 0
	}
	if a.h != 0 {
		call(destroyWindow, a.h)
	}
	if restore {
		restoreRecordingCapture(a.owner)
	} else if recSuspendedOverlay == a.owner {
		recSuspendedOverlay = 0
	}
}
func scrollRequestFinish(a *scrollUI) {
	if a.busy || a.finishPending {
		return
	}
	a.finishPending = true
	a.finishDeadline = time.Now().Add(1100 * time.Millisecond)
	a.status = "正在确认最后一屏…"
	scrollRepaint(a)
}
func scrollFinish(a *scrollUI) {
	if a.doc == nil || a.busy {
		return
	}
	a.busy = true
	defer func() { a.busy = false }()
	// Last opportunity to match a changed viewport before finishing.
	if a.target == 0 || scrollWindowAt(int(a.region.L)+a.region.w()/2, int(a.region.T)+a.region.h()/2) == a.target {
		if f, ok := scrollRead(a); ok {
			scrollAcceptSample(a, f)
		} else {
			a.sample = scrollFrame{}
		}
	} else {
		a.sample = scrollFrame{}
	}
	// Do not silently accept a potentially skipped or unstable final frame.
	if !a.sample.valid() || !scrollSame(a.doc.last, a.sample) {
		if call(messageBox, a.h, str("当前画面尚未可靠拼接。是否只保留已成功采集的部分？"), str("长截图"), 0x24) != 6 {
			return
		}
	}
	d := a.doc
	b := newBitmap(d.w, d.h)
	if b == nil {
		a.status = "长图缓冲区不足，请关闭其他程序后重试"
		scrollRepaint(a)
		return
	}
	copy(b.Data, d.pix)
	if overlay != a.owner || original == nil || sel.w() != b.W || sel.h() > b.H {
		b.free()
		a.status = "原截图会话已失效"
		scrollRepaint(a)
		return
	}
	a.result = b
	a.finished = true
	// Existing annotations belong to the original viewport, now at origin.
	// Show the last verified viewport and translate the annotation history once.
	a.viewY = d.origin
	if !inlineLongLoad(a, d.pos) {
		a.viewY = 0
		a.finished = false
		a.result = nil
		b.free()
		a.status = "无法加载长图，请重试"
		scrollRepaint(a)
		return
	}
	call(killTimer, a.h, scrollTimer)
	scrollRemoveBorders(a)
	a.doc = nil
	a.captureBitmap.free()
	a.captureBitmap = nil
	a.sample = scrollFrame{}
	a.failedSample = scrollFrame{}
	a.thumb.free()
	a.thumb = nil
	old := a.h
	a.h = 0
	call(destroyWindow, old)
	// Keep the original selection, toolbar, annotation history, and HWND.
	mode = "move"
	restoreRecordingCapture(a.owner)
	refresh()

}
func scrollButton(dc uintptr, r Rect, label string, primary bool, percent int) {
	bg, ink := color(244, 246, 249), prefInk
	if primary {
		bg, ink = prefAccent, white
	}
	prefRound(dc, r, bg, bg, scaledUI(8, percent))
	text(dc, r, label, ink, uiFontPixels(scaledUI(14, percent)), 1|4|32)
}
func scrollButtons(a *scrollUI) []Rect {
	n := 2
	if a.finished {
		n = 6
	}
	sc := func(n int) int { return scaledUI(n, max(100, a.percent)) }
	w := (a.panelW - sc(16) - (n-1)*sc(6)) / n
	y := a.panelH - sc(36)
	rs := make([]Rect, n)
	for j := range rs {
		rs[j] = rect(sc(8)+j*(w+sc(6)), y, w, sc(28))
	}
	return rs
}
func scrollViewSize(a *scrollUI) (w, h, viewH int) {
	if a.result == nil {
		return
	}
	viewH = max(1, a.panelH-92)
	w = min(a.result.W, a.panelW-28)
	if a.zoom {
		w = a.result.W
	}
	h = max(1, a.result.H*w/a.result.W)
	return
}
func scrollPaint(a *scrollUI, dc uintptr) {
	percent := max(100, a.percent)
	sc := func(n int) int { return scaledUI(n, percent) }
	fill(dc, rect(0, 0, a.panelW, a.panelH), prefWhite)
	outline(dc, rect(0, 0, a.panelW, a.panelH), prefBorder, 1, false)
	title := "滚动长截图"
	if a.finished {
		title = fmt.Sprintf("长图预览   %d × %d", a.result.W, a.result.H)
	} else if a.doc != nil {
		title = fmt.Sprintf("长截图   %d × %d · %d 段", a.doc.w, a.doc.h, a.doc.count)
	}
	if a.panelH >= sc(90) {
		text(dc, rect(sc(10), sc(3), a.panelW-sc(20), sc(25)), title, prefInk, uiFontPixels(sc(15)), 4|32)
	}
	if a.finished && a.result != nil {
		w, h, vh := scrollViewSize(a)
		a.viewY = clamp(a.viewY, 0, max(0, h-vh))
		a.viewX = clamp(a.viewX, 0, max(0, w-(a.panelW-20)))
		x := max(8, (a.panelW-w)/2)
		fill(dc, rect(8, 30, a.panelW-16, vh), color(235, 239, 245))
		sd := call(saveDC, dc)
		call(clipRect, dc, 8, 30, i(a.panelW-12), i(30+vh))
		call(setStretchMode, dc, 4)
		// Render only the visible source band; do not stretch a 60,000px image on each scroll.
		sy := a.viewY * a.result.H / h
		ey := min(a.result.H, (a.viewY+vh)*a.result.H/h+2)
		sx := a.viewX * a.result.W / w
		ex := min(a.result.W, (a.viewX+a.panelW-20)*a.result.W/w+2)
		dy := 30 + sy*h/a.result.H - a.viewY
		dx := x + sx*w/a.result.W - a.viewX
		dw := max(1, ex*w/a.result.W-sx*w/a.result.W)
		dh := max(1, ey*h/a.result.H-sy*h/a.result.H)
		call(stretchBlt, dc, i(dx), i(dy), i(dw), i(dh), a.result.DC, i(sx), i(sy), i(ex-sx), i(ey-sy), SRCCOPY)
		call(restoreDC, dc, sd)
		if h > vh {
			bar := max(16, vh*vh/h)
			y := 30 + (vh-bar)*a.viewY/max(1, h-vh)
			fill(dc, rect(a.panelW-8, y, 4, bar), prefAccent)
		}
	} else if a.thumb != nil {
		b := a.thumb
		x := (a.panelW - b.W) / 2
		blt(dc, x, sc(30), b.W, b.H, b.DC, 0, 0)
		outline(dc, rect(x, sc(30), b.W, b.H), prefBorder, 1, false)
	}
	text(dc, rect(sc(9), max(sc(4), a.panelH-sc(64)), a.panelW-sc(18), sc(24)), a.status, prefMuted, uiFontPixels(sc(13)), 4|32|0x8000)
	labels := []string{"完成", "取消"}
	if a.finishPending {
		labels[0] = "确认中"
	}
	if a.finished {
		labels = []string{"保存", "复制", "编辑", "贴图", "100%", "关闭"}
		if a.zoom {
			labels[4] = "适合宽度"
		}
	}
	for j, r := range scrollButtons(a) {
		scrollButton(dc, r, labels[j], j == 0, percent)
	}
}
func scrollExport(a *scrollUI, action int) {
	if a.result == nil || a.busy || a.editPin != 0 {
		return
	}
	a.busy = true
	defer func() { a.busy = false }()
	switch action {
	case 0:
		call(showWindow, a.h, 0)
		ok := savePNG(a.result)
		call(showWindow, a.h, 5)
		if ok {
			a.status = "已保存原始尺寸长图"
		}
	case 1:
		if clipboard(a.result) {
			a.status = "已复制原始尺寸长图"
		} else {
			a.status = "复制失败，请重试"
		}
	case 2:
		scrollStartEdit(a)
	case 3:
		b := a.result.clone()
		if b == nil {
			a.status = "内存不足，无法创建贴图"
			break
		}
		h := newPin(b, int(a.work.L)+30, int(a.work.T)+30)
		if h != 0 {
			closeScroll(false)
			call(setForeground, h)
			return
		}
	case 4:
		oldW, _, _ := scrollViewSize(a)
		a.zoom = !a.zoom
		newW, _, _ := scrollViewSize(a)
		a.viewY = a.viewY * newW / max(1, oldW)
		a.viewX = 0
		if a.zoom {
			a.status = "原始像素 · Shift+滚轮横向浏览"
		} else {
			a.status = "滚轮浏览 · 点击编辑可对当前区域标注"
		}
	case 5:
		closeScroll(false)
		return
	}
	scrollRepaint(a)
}
func scrollProc(h, m, w, l uintptr) uintptr {
	a := longShot
	if a == nil || a.h != h {
		return call(defWindow, h, m, w, l)
	}
	switch m {
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		var ps Paint
		dc := call(beginPaint, h, uintptr(unsafe.Pointer(&ps)))
		buf := newBitmap(a.panelW, a.panelH)
		if buf != nil {
			scrollPaint(a, buf.DC)
			blt(dc, 0, 0, buf.W, buf.H, buf.DC, 0, 0)
			buf.free()
		} else {
			scrollPaint(a, dc)
		}
		call(endPaint, h, uintptr(unsafe.Pointer(&ps)))
		return 0
	case WM_TIMER:
		if w == scrollTimer {
			scrollTick(a)
			return 0
		}
	case WM_LBUTTONUP:
		if a.busy || a.editPin != 0 {
			return 0
		}
		for j, r := range scrollButtons(a) {
			if !r.has(lo(l), hi(l)) {
				continue
			}
			if a.finished {
				scrollExport(a, j)
			} else {
				switch j {
				case 0:
					scrollRequestFinish(a)
				case 1:
					a.finishPending = false
					closeScroll(true)
				}
			}
			return 0
		}
		if a.finished && lo(l) >= a.panelW-12 {
			_, hh, vh := scrollViewSize(a)
			a.viewY = clamp((hi(l)-30)*max(0, hh-vh)/max(1, vh), 0, max(0, hh-vh))
			scrollRepaint(a)
		}
		return 0
	case WM_MOUSEWHEEL:
		if a.finished {
			ww, hh, vh := scrollViewSize(a)
			if w&4 != 0 {
				a.viewX = clamp(a.viewX-hi(w)/120*100, 0, max(0, ww-a.panelW+20))
			} else {
				a.viewY = clamp(a.viewY-hi(w)/120*max(60, vh/3), 0, max(0, hh-vh))
			}
			scrollRepaint(a)
			return 0
		}
	case WM_KEYDOWN:
		if a.busy || a.editPin != 0 {
			return 0
		}
		if w == 27 {
			closeScroll(!a.finished)
			return 0
		}
		if w == 13 && !a.finished {
			scrollRequestFinish(a)
			return 0
		}
		if a.finished {
			_, hh, vh := scrollViewSize(a)
			if w == 33 || w == 34 || w == 38 || w == 40 {
				delta := max(30, vh/5)
				if w == 33 || w == 34 {
					delta = vh
				}
				if w == 33 || w == 38 {
					delta = -delta
				}
				a.viewY = clamp(a.viewY+delta, 0, max(0, hh-vh))
				scrollRepaint(a)
				return 0
			}
		}
	case WM_CLOSE:
		if !a.busy {
			closeScroll(!a.finished)
		}
		return 0
	}
	return call(defWindow, h, m, w, l)
}

// Edit one native-resolution viewport with the original screenshot tools. The temporary
// pin is only an adapter to the existing editor; committed pixels go back to the long image.
func scrollStartEdit(a *scrollUI) {
	w, _, vh := scrollViewSize(a)
	if w <= 0 {
		return
	}
	x := a.viewX * a.result.W / w
	y := a.viewY * a.result.W / w
	ew := min(a.result.W-x, a.work.w()-70)
	eh := min(a.result.H-y, min(a.work.h()-130, max(100, vh*a.result.W/w)))
	if ew < 1 || eh < 1 {
		return
	}
	b := newBitmap(ew, eh)
	if b == nil {
		a.status = "编辑缓冲区不足"
		return
	}
	blt(b.DC, 0, 0, ew, eh, a.result.DC, x, y)
	call(gdiFlush)
	call(showWindow, a.h, 0)
	h := newPin(b, int(a.work.L)+(a.work.w()-ew)/2, int(a.work.T)+20)
	if h == 0 {
		call(showWindow, a.h, 5)
		return
	}
	a.editPin = h
	a.editX = x
	a.editY = y
	scrollOpeningEdit = true
	startPinEdit(h, pins[h])
	scrollOpeningEdit = false
	if overlay == 0 && a.editPin != 0 {
		call(destroyWindow, h)
		a.editPin = 0
		call(showWindow, a.h, 5)
		a.status = "无法进入长图编辑"
		scrollRepaint(a)
	}
}
func scrollEndEdit(h uintptr) bool {
	a := longShot
	if a == nil || h == 0 || h != a.editPin {
		return false
	}
	a.editPin = 0
	call(destroyWindow, h)
	call(showWindow, a.h, 5)
	call(setForeground, a.h)
	scrollRepaint(a)
	return true
}
func scrollCommitEdit(h uintptr, b *Bitmap, action string) bool {
	a := longShot
	if a == nil || h == 0 || h != a.editPin {
		return false
	}
	if b != nil {
		if !scrollWriteBack(a.result, b, a.editX, a.editY) {
			b.free()
			alert("无法写回长图，当前标注已保留，请重试。")
			return true
		}
		b.free()
		a.status = "已应用标注 · 可继续浏览和编辑其他区域"
	}
	endCapture()
	switch action {
	case "save":
		scrollExport(a, 0)
	case "copy":
		scrollExport(a, 1)
	case "pin":
		scrollExport(a, 3)
	case "quick":
		if quickSave(a.result) {
			a.status = "已快速保存完整长图"
			scrollRepaint(a)
		}
	}
	return true
}

func scrollWriteBack(dst, src *Bitmap, x, y int) bool {
	if dst == nil || src == nil || dst.DC == 0 || src.DC == 0 || x < 0 || y < 0 || x+src.W > dst.W || y+src.H > dst.H {
		return false
	}
	ok := call(bitBlt, dst.DC, i(x), i(y), i(src.W), i(src.H), src.DC, 0, 0, SRCCOPY)
	call(gdiFlush)
	return ok != 0
}

func scrollControlPlace(r, work Rect, w, h int) (Rect, bool) {
	x, y, ok := scrollControlPosition(int(r.L), int(r.T), int(r.R), int(r.B), int(work.L), int(work.T), int(work.R), int(work.B), w, h, 6)
	return rect(x, y, w, h), ok
}
