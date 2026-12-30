package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const recTimer = 71
const recPauseHot = 81
const recStopHot = 82
const recMaxPixels = 4000000
const recMaxInput = 16000000

var recorderPicking bool

// A suspended screenshot stays alive until its associated recorder closes.
var recSuspendedOverlay uintptr
var rec *recUI
var recFPS = 10
var recScale = 100
var recCursor = true
var recPanelCB = syscall.NewCallback(recPanelProc)
var recBorderCB = syscall.NewCallback(recBorderProc)
var recSetText = p(u, "SetWindowTextW")
var recEnable = p(u, "EnableWindow")
var recCursorInfo = p(u, "GetCursorInfo")
var recIconInfo = p(u, "GetIconInfo")
var recDrawIcon = p(u, "DrawIconEx")
var recFPSOptions = []int{5, 10, 15, 20}
var recScaleOptions = []int{100, 75, 50, 25}

type recJob struct {
	region             Rect
	outputRoot         string
	width, height, fps int
	cursor             bool
	annotations        []Shape
	live               *recLiveStore
	selection          Rect
	paused, stop       atomic.Bool
	elapsed            atomic.Int64
	count              atomic.Int64
	result             chan recResult
	clock              recordingClock
	micRequested       atomic.Bool
	micState           atomic.Int32
	micLevel           atomic.Int32
	finalizing         atomic.Bool
	micError           atomic.Value
}
type recResult struct {
	path     string
	dir      string
	parts    []string
	frames   int
	duration time.Duration
	note     string
	err      error
}
type recUI struct {
	live                                    *recLiveUI
	h, toolbarH                             uintptr
	toolbarRegionSet, toolbarOptionsVisible bool
	region, work, panel                     Rect
	borders                                 []uintptr
	controls                                map[int]uintptr
	job                                     *recJob
	result                                  *recResult
	hidden, hot1, hot2, discard             bool
	modal                                   bool
	saved, preserve                         bool
	state                                   int
	font                                    uintptr
	bg                                      uintptr
	scale                                   int
	lastState                               int
	lastStatus                              string
	micReady                                bool
	lastMic                                 int
	lastLevel                               int32
	quick                                   bool
	toolbarY, optionsY, controlY            int
	toolbarPercent                          int
	toolbarHover                            int
	statusFont                              uintptr
	lastMicError                            string
	returnOverlay                           uintptr
	annotations                             []Shape
	selection                               Rect
}

// state: 0 ready, 1 recording, 2 paused, 3 finalizing, 4 ready to save.
const (
	recStatus = 201 + iota
	recFPSID
	recScaleID
	recCursorID
	recStartID
	recStopID
	recCancelID
	recSelectID
	recInfoID
	recMicID
	recDesktopID
	recClearID
)

func startRecorderSelection() {
	if rec != nil {
		if rec.hidden {
			return
		}
		call(setForeground, rec.h)
		return
	}
	if overlay != 0 || saving || prefH != 0 {
		return
	}
	captureStart(false)
	if overlay == 0 {
		return
	}
	recorderPicking = true
	showCapture()
}
func recSelectionProc(h, m, w, l uintptr) (uintptr, bool) {
	if !recorderPicking {
		return 0, false
	}
	x, y := clamp(lo(l), 0, sw), clamp(hi(l), 0, screenH)
	switch m {
	case WM_ERASEBKGND:
		return 1, true
	case WM_PAINT:
		var ps Paint
		dc := call(beginPaint, h, uintptr(unsafe.Pointer(&ps)))
		if frame != nil && dimmed != nil && original != nil {
			f := frame.DC
			blt(f, 0, 0, sw, screenH, dimmed.DC, 0, 0)
			r := sel
			if drag == 0 && !valid() {
				r = recAutoWindow(hoverX, hoverY)
			}
			if r.w() > 1 && r.h() > 1 {
				blt(f, int(r.L), int(r.T), r.w(), r.h(), original.DC, int(r.L), int(r.T))
				outline(f, r, cyan, 2, false)
				rr := rect(clamp(int(r.L), 0, max(0, sw-180)), clamp(int(r.T)-27, 0, max(0, screenH-24)), 180, 24)
				fill(f, rr, color(26, 32, 42))
				text(f, rr, fmt.Sprintf("录屏  %d × %d", r.w(), r.h()), white, smallFont, 1|4|32)
			}
			rr := rect(max(0, (sw-420)/2), 20, min(sw, 420), 36)
			fill(f, rr, color(26, 32, 42))
			text(f, rr, "拖动选择录屏区域 · 单击窗口 · Esc 取消", white, font, 1|4|32)
			blt(dc, int(ps.R.L), int(ps.R.T), ps.R.w(), ps.R.h(), f, int(ps.R.L), int(ps.R.T))
		}
		call(endPaint, h, uintptr(unsafe.Pointer(&ps)))
		return 0, true
	case WM_SETCURSOR:
		call(setCursor, call(loadCursor, 0, 32515))
		return 1, true
	case WM_LBUTTONDOWN:
		startX, startY = x, y
		sel = rect(x, y, 0, 0)
		drag = 1
		call(setCapture, h)
		refresh()
		return 0, true
	case WM_MOUSEMOVE:
		hoverX, hoverY = x, y
		if drag == 1 {
			sel = normalized(startX, startY, x, y)
		}
		refresh()
		return 0, true
	case WM_LBUTTONUP:
		if drag == 1 {
			sel = normalized(startX, startY, x, y)
			if sel.w() < 4 && sel.h() < 4 {
				sel = recAutoWindow(x, y)
			}
			drag = 0
			call(releaseCapture)
			if valid() {
				completeRecorderSelection()
				return 0, true
			}
			refresh()
		}
		return 0, true
	case WM_KEYDOWN:
		if w == 27 {
			endCapture()
		} else if w == 65 && call(getKeyState, 17)&0x8000 != 0 {
			sel = rect(0, 0, sw, screenH)
			completeRecorderSelection()
		} else if w == 13 && valid() {
			completeRecorderSelection()
		}
		return 0, true
	case WM_RBUTTONUP, WM_CLOSE:
		endCapture()
		return 0, true
	case 0x0215:
		if drag != 0 {
			drag = 0
			sel = Rect{}
			refresh()
		}
		return 0, true
	case WM_LBUTTONDBLCLK, WM_MOUSEWHEEL, WM_CHAR, WM_TIMER, 0x0104, 0x0208:
		return 0, true
	}
	return 0, false
}
func recAutoWindow(x, y int) Rect {
	for _, r := range windows {
		if r.has(x, y) {
			return r
		}
	}
	return Rect{}
}

// The screenshot button and shortcut both enter the same quick recording path.
func startSelectedRecording() {
	if !valid() || inlineLong() != nil || editingPin != 0 || rec != nil || drag != 0 || wmH != 0 || refreshShotPending || saving {
		return
	}
	if sel.w() < 8 || sel.h() < 8 || int64(sel.w())*int64(sel.h()) > recMaxInput {
		alert("录屏区域过小或超过 1600 万像素，请调整选区。")
		return
	}
	commitText()
	finishPolyline()
	completeRecorderSelection()
}
func completeRecorderSelection() {
	quick := !recorderPicking
	r := rect(int(sel.L)+screenX, int(sel.T)+screenY, sel.w(), sel.h())
	if r.w() < 8 || r.h() < 8 || int64(r.w())*int64(r.h()) > recMaxInput {
		alert("录屏区域过小或超过 1600 万像素，请重新选择。")
		refresh()
		return
	}
	m := monitorAt(int(sel.R)-1, int(sel.B)-1)
	work := rect(int(m.L)+screenX, int(m.T)+screenY, m.w(), m.h())
	scale := max(96, monitorDPI[m])
	var returnOverlay uintptr
	var annotations []Shape
	var selection Rect
	if quick {
		returnOverlay = overlay
		selection = sel
		annotations = cloneShapes(shapes)
		// Keep the original bitmap, selection, history, selected object and tools.
		// Only hide the overlay, so desktop pixels remain live during recording.
		recSuspendedOverlay = overlay
		call(killTimer, overlay, 1)
		tipVisible = false
		capturePickerAlt = false
		capturePickerApplied = false
		call(releaseCapture)
		call(showWindow, overlay, 0)
	} else {
		endCapture()
	}
	openRecorder(r, work, scale, quick, returnOverlay, selection, annotations)
}

func restoreRecordingCapture(h uintptr) {
	if h == 0 || h != recSuspendedOverlay {
		return
	}
	recSuspendedOverlay = 0
	if overlay != h || original == nil {
		return
	}
	var q Point
	call(getCursorPos, uintptr(unsafe.Pointer(&q)))
	hoverX, hoverY = int(q.X)-screenX, int(q.Y)-screenY
	hoverTool = -1
	refresh()
	showCapture()
}

// Render committed annotations at their original screenshot-relative coordinates
// onto the current live frame. Redaction samples the live pixels, not a stale crop.
func recDrawAnnotations(b *Bitmap, ss []Shape, selection Rect) {
	if len(ss) == 0 {
		return
	}
	for _, s := range ss {
		if s.Kind != "watermark" {
			drawShapeInSelection(b.DC, s, int(selection.L), int(selection.T), selection)
		}
	}
	drawWatermarkLayer(b.DC, ss, rect(0, 0, b.W, b.H))
}
func rectOverlap(a, b Rect) bool { return a.L < b.R && a.R > b.L && a.T < b.B && a.B > b.T }
func recPlace(r, work Rect, w, h int) (Rect, bool) {
	gap := 14
	x := clamp(int(r.L), int(work.L), max(int(work.L), int(work.R)-w))
	y := clamp(int(r.T), int(work.T), max(int(work.T), int(work.B)-h))
	for _, p := range []Rect{rect(x, int(r.B)+gap, w, h), rect(x, int(r.T)-h-gap, w, h), rect(int(r.R)+gap, y, w, h), rect(int(r.L)-w-gap, y, w, h)} {
		if p.L >= work.L && p.T >= work.T && p.R <= work.R && p.B <= work.B && !rectOverlap(r, p) {
			return p, true
		}
	}
	return rect(x, y, w, h), false
}
func recBorderProc(h, m, w, l uintptr) uintptr {
	switch m {
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		var ps Paint
		dc := call(beginPaint, h, uintptr(unsafe.Pointer(&ps)))
		c := cyan
		if rec != nil {
			if rec.state == 1 {
				c = color(232, 60, 60)
			} else if rec.state == 2 {
				c = color(231, 154, 35)
			}
		}
		fill(dc, ps.R, c)
		call(endPaint, h, uintptr(unsafe.Pointer(&ps)))
		return 0
	case 0x84:
		return i(-1)
	case 0x21:
		return 3
	}
	return call(defWindow, h, m, w, l)
}
func recBorders(a *recUI) {
	r := a.region
	n := max(2, a.scale*2/96)
	for _, q := range []Rect{rect(int(r.L)-n, int(r.T)-n, r.w()+2*n, n), rect(int(r.L)-n, int(r.B), r.w()+2*n, n), rect(int(r.L)-n, int(r.T), n, r.h()), rect(int(r.R), int(r.T), n, r.h())} {
		h := call(createWindow, WS_EX_TOPMOST|WS_EX_TOOLWINDOW|0x08000000|0x20, str("SnipDeskRecBorder"), str(""), WS_POPUP, i(int(q.L)), i(int(q.T)), i(q.w()), i(q.h()), 0, 0, inst, 0)
		if h != 0 {
			a.borders = append(a.borders, h)
			call(showWindow, h, 4)
		}
	}
}
func recText(a *recUI, id int, s string) { call(recSetText, a.controls[id], str(s)) }
func recCtl(a *recUI, id int, cls, s string, style uintptr, x, y, w, h int) uintptr {
	sc := func(n int) int { return scaledUI(n, a.toolbarPercent) }
	y += a.controlY
	hw := call(createWindow, 0, str(cls), str(s), 0x40000000|0x10000000|style, i(sc(x)), i(sc(y)), i(sc(w)), i(sc(h)), a.h, i(id), inst, 0)
	if hw != 0 {
		call(sendMessage, hw, 0x30, a.font, 1)
		a.controls[id] = hw
	}
	return hw
}
func recCombo(a *recUI, id, x, y, w int, opts []int, suffix string, v int) {
	h := recCtl(a, id, "COMBOBOX", "", 3|0x10000|0x200000, x, y, w, 140)
	j := 0
	for k, n := range opts {
		call(sendMessage, h, 0x143, 0, str(fmt.Sprintf("%d%s", n, suffix)))
		if n == v {
			j = k
		}
	}
	call(sendMessage, h, 0x14e, i(j), 0)
}
func openRecorder(region, work Rect, dpi int, quick bool, returnOverlay uintptr, selection Rect, annotations []Shape) {
	a := &recUI{region: region, work: work, scale: clamp(dpi, 96, 192), controls: map[int]uintptr{}, lastState: -1, lastMic: -1, quick: quick, returnOverlay: returnOverlay, selection: selection, annotations: annotations}
	rec = a
	a.toolbarPercent = min(toolbarPercent(dpi, settings.ToolbarScale, work.w()), max(1, work.w()*100/(len(captureToolbarIDs)*bw+8)))
	if returnOverlay != 0 {
		a.toolbarPercent = uiPercent()
	}
	a.scale = max(1, a.toolbarPercent*96/100)
	sc := func(n int) int { return scaledUI(n, a.toolbarPercent) }
	a.toolbarHover = -1
	style := uintptr(WS_POPUP | 0x02000000)
	base := 148
	if quick {
		base = 94
	}
	// Use the same lower-right geometry as a still capture. Preserve the
	// exact original toolbar and reserved options footprint in quick mode.
	var bar, options Rect
	if returnOverlay != 0 {
		t, o := captureToolbarLayout()
		bar = rect(int(t.L)+screenX, int(t.T)+screenY, t.w(), t.h())
		options = rect(int(o.L)+screenX, int(o.T)+screenY, o.w(), o.h())
	} else {
		w := sc(len(captureToolbarIDs)*bw + 8)
		x, y, oy := bottomRightToolbarLayout(int(region.R), int(region.B), int(work.L), int(work.T), int(work.R), int(work.B), w, sc(bh), sc(32), sc(5), max(1, sc(2)))
		bar = rect(x, y, w, sc(bh))
		options = rect(x, oy, min(w, sc(450)), sc(32))
	}
	ax, ay := int(bar.L), min(int(bar.T), int(options.T))
	aw, ah := bar.w(), max(int(bar.B), int(options.B))-ay
	// Store pixel offsets; avoid double rounding at fractional DPI scales.
	a.toolbarY = int(bar.T) - ay
	a.optionsY = int(options.T) - ay
	a.toolbarH = call(createWindow, WS_EX_TOPMOST|WS_EX_TOOLWINDOW, str("SnipDeskRecorder"), str("截图标注工具栏"), style, i(ax), i(ay), i(aw), i(ah), 0, 0, inst, 0)
	cw, ch := sc(608), sc(base)
	x, y := recorderControlPosition(int(region.L), int(region.T), int(region.R), int(region.B), ax, ay, ax+aw, ay+ah, int(work.L), int(work.T), int(work.R), int(work.B), cw, ch, sc(6))
	a.panel = rect(x, y, cw, ch)
	a.h = call(createWindow, WS_EX_TOPMOST|WS_EX_TOOLWINDOW, str("SnipDeskRecorder"), str("SnipDesk · 屏幕录制"), style, i(x), i(y), i(cw), i(ch), 0, 0, inst, 0)
	if a.h == 0 || a.toolbarH == 0 {
		if a.h != 0 {
			call(destroyWindow, a.h)
		}
		if a.toolbarH != 0 {
			call(destroyWindow, a.toolbarH)
		}
		rec = nil
		alert("无法创建录屏工具栏。")
		restoreRecordingCapture(returnOverlay)
		return
	}
	a.font = makeFont(sc(15))
	a.bg = call(brush, color(255, 255, 255))
	a.statusFont = call(createFont, i(-sc(18)), 0, 0, 0, 500, 0, 0, 0, 1, 0, 0, 6, 0, str("Microsoft YaHei UI"))
	// Quick mode keeps the same defaults/validation, but hides the setup controls.
	initialScale := recScale
	for _, v := range recScaleOptions {
		if v <= recScale {
			ww, hh := recordingOutputSize(region.w(), region.h(), v)
			if int64(ww)*int64(hh) <= recMaxPixels {
				initialScale = v
				break
			}
		}
	}
	if quick {
		recCtl(a, recStatus, "STATIC", "准备录制", 0, 12, 5, 290, 23)
		recCombo(a, recFPSID, 0, 0, 78, recFPSOptions, " fps", recFPS)
		recCombo(a, recScaleID, 0, 0, 74, recScaleOptions, "%", initialScale)
		recCtl(a, recCursorID, "BUTTON", "录制鼠标", 0x10000|3, 0, 0, 100, 24)
		for _, id := range []int{recFPSID, recScaleID, recCursorID} {
			call(showWindow, a.controls[id], 0)
		}
		recCtl(a, recMicID, "BUTTON", "麦克风", 0x10000|0x0b, 8, 31, 108, 34)
		recCtl(a, recStartID, "BUTTON", "开始录制", 0x10000|0x0b, 122, 31, 90, 34)
		recCtl(a, recStopID, "BUTTON", "完成并保存", 0x10000|0x0b, 218, 31, 102, 34)
		recCtl(a, recCancelID, "BUTTON", "取消", 0x10000|0x0b, 326, 31, 84, 34)
		recCtl(a, recDesktopID, "BUTTON", "鼠标", 0x10000|0x0b, 416, 31, 88, 34)
		recCtl(a, recClearID, "BUTTON", "清空", 0x10000|0x0b, 510, 31, 90, 34)
		recCtl(a, recInfoID, "STATIC", "MP4 · 点击麦克风录音", 0x4000, 12, 72, 550, 19)
	} else {
		recCtl(a, recStatus, "STATIC", "准备录制", 0, 12, 8, 370, 22)
		recCtl(a, 0, "STATIC", "帧率", 0, 12, 39, 35, 22)
		recCombo(a, recFPSID, 50, 35, 78, recFPSOptions, " fps", recFPS)
		recCtl(a, 0, "STATIC", "尺寸", 0, 140, 39, 35, 22)
		recCombo(a, recScaleID, 178, 35, 74, recScaleOptions, "%", initialScale)
		recCtl(a, recCursorID, "BUTTON", "录制鼠标", 0x10000|3, 269, 35, 135, 24)
		recCtl(a, recStartID, "BUTTON", "开始录制", 0x10000|0x0b, 12, 69, 102, 30)
		recCtl(a, recStopID, "BUTTON", "完成并保存", 0x10000|0x0b, 122, 69, 102, 30)
		recCtl(a, recSelectID, "BUTTON", "重选区域", 0x10000|0x0b, 232, 69, 88, 30)
		recCtl(a, recCancelID, "BUTTON", "取消", 0x10000|0x0b, 328, 69, 70, 30)
		recCtl(a, recMicID, "BUTTON", "麦克风", 0x10000|0x0b, 405, 69, 83, 30)
		recCtl(a, recInfoID, "STATIC", "MP4 · 麦克风默认关闭", 0, 12, 111, 476, 28)
		recCtl(a, recDesktopID, "BUTTON", "鼠标", 0x10000|0x0b, 496, 8, 104, 26)
		recCtl(a, recClearID, "BUTTON", "清空", 0x10000|0x0b, 496, 39, 104, 26)
	}
	recLiveInit(a)
	if a.statusFont != 0 {
		call(sendMessage, a.controls[recStatus], 0x30, a.statusFont, 1)
	}
	if recCursor {
		call(sendMessage, a.controls[recCursorID], 0xf1, 1, 0)
	}
	recBorders(a)
	recLiveWindowRegion(a)
	call(showWindow, a.toolbarH, 4)
	call(showWindow, a.h, 5)
	call(setForeground, a.h)
	recUpdate(a)
	if call(setTimer, a.h, recTimer, 150, 0) == 0 {
		alert("无法启动录屏状态定时器。")
		recClose(a)
		return
	}
	if quick {
		recBegin(a)
	}
}
func recUpdate(a *recUI) {
	if a == nil || a.h == 0 {
		return
	}
	mic := 0
	if a.state == 0 && a.micReady {
		mic = 1
	}
	if a.job != nil && (a.state == 1 || a.state == 2) {
		mic = int(a.job.micState.Load())
		if a.job.micRequested.Load() && (mic == 0 || a.state == 2) {
			mic = 1
		}
		if !a.job.micRequested.Load() && mic != 3 {
			mic = 0
		}
		if v := a.job.micError.Load(); v != nil && v.(string) != a.lastMicError {
			a.lastMicError = v.(string)
			if a.lastMicError != "" {
				recText(a, recInfoID, a.lastMicError)
			}
		}
	}
	level := int32(0)
	if mic == 2 && a.job != nil && a.state == 1 {
		level = a.job.micLevel.Load()
	}
	if a.lastMic != mic {
		recText(a, recMicID, []string{"开启麦克风", "麦克风等待录音", "关闭麦克风", "重试麦克风"}[mic])
	}
	if a.lastMic != mic || a.lastLevel != level {
		a.lastMic = mic
		a.lastLevel = level
		call(invalidate, a.controls[recMicID], 0, 0)
	}
	s := ""
	switch a.state {
	case 0:
		s = fmt.Sprintf("准备录制 · %d × %d px", a.region.w(), a.region.h())
	case 1, 2, 3:
		dur := time.Duration(a.job.elapsed.Load())
		prefix := []string{"", "● 录制中", "Ⅱ 已暂停", "正在保存"}[a.state]
		s = fmt.Sprintf("%s      %02d:%02d:%02d", prefix, int(dur.Seconds())/3600, int(dur.Seconds())/60%60, int(dur.Seconds())%60)
	case 4:
		s = fmt.Sprintf("录制完成 · %d 个 MP4 片段 · %s", len(a.result.parts), a.result.duration.Round(time.Second))
	}
	if s != a.lastStatus {
		recText(a, recStatus, s)
		a.lastStatus = s
	}
	if a.state == a.lastState {
		return
	}
	a.lastState = a.state
	if a.state >= 3 {
		call(showWindow, a.toolbarH, 0)
		if wmRecorder == a {
			closeWatermark(false, false)
		}
		recLiveDestroy(a)
	}
	recLiveInvalidate(a)
	recTrayState(a.state)
	start := []string{"开始录制", "暂停", "继续", "处理中…", "保存"}[a.state]
	recText(a, recStartID, start)
	recText(a, recCancelID, map[bool]string{true: "丢弃", false: "取消"}[a.state != 0])
	for _, id := range []int{recFPSID, recScaleID, recCursorID, recSelectID} {
		call(recEnable, a.controls[id], map[bool]uintptr{true: 1, false: 0}[a.state == 0])
	}
	call(recEnable, a.controls[recMicID], map[bool]uintptr{true: 1, false: 0}[a.state < 3])
	call(recEnable, a.controls[recStartID], map[bool]uintptr{true: 1, false: 0}[a.state != 3])
	call(recEnable, a.controls[recStopID], map[bool]uintptr{true: 1, false: 0}[a.state == 1 || a.state == 2])
	call(recEnable, a.controls[recCancelID], map[bool]uintptr{true: 1, false: 0}[a.state != 3])
	for _, id := range []int{recDesktopID, recClearID} {
		call(recEnable, a.controls[id], map[bool]uintptr{true: 1, false: 0}[a.state == 1 || a.state == 2])
	}
	for _, id := range []int{recStartID, recStopID, recCancelID, recSelectID, recMicID, recDesktopID, recClearID} {
		if h := a.controls[id]; h != 0 {
			call(invalidate, h, 0, 0)
		}
	}
	for _, h := range a.borders {
		call(invalidate, h, 0, 0)
	}
}
func recTrayState(state int) {
	if mainH == 0 {
		return
	}
	label := trayHotTip()
	if state == 1 {
		label = "SnipDesk · 正在录制屏幕"
	} else if state == 2 {
		label = "SnipDesk · 屏幕录制已暂停"
	} else if state == 3 {
		label = "SnipDesk · 正在生成录屏文件"
	}
	ni.Tip = [128]uint16{}
	copy(ni.Tip[:], syscall.StringToUTF16(label))
	call(shellNotify, 1, uintptr(unsafe.Pointer(&ni)))
}
func recUnhot(a *recUI) {
	if a.hot1 {
		call(unregisterHot, a.h, recPauseHot)
		a.hot1 = false
	}
	if a.hot2 {
		call(unregisterHot, a.h, recStopHot)
		a.hot2 = false
	}
}
func recBegin(a *recUI) {
	if a.state != 0 {
		return
	}
	idx := func(id, n int) int { return clamp(int(int32(call(sendMessage, a.controls[id], 0x147, 0, 0))), 0, n-1) }
	fps := recFPSOptions[idx(recFPSID, len(recFPSOptions))]
	scale := recScaleOptions[idx(recScaleID, len(recScaleOptions))]
	w, h := recordingOutputSize(a.region.w(), a.region.h(), scale)
	if int64(w)*int64(h) > recMaxPixels {
		alert("录屏输出超过 400 万像素，请选择较小的输出比例。")
		return
	}
	w, h = mp4Size(w, h)
	cursor := call(sendMessage, a.controls[recCursorID], 0xf0, 0, 0) == 1
	a.hot1 = call(registerHot, a.h, recPauseHot, 3|0x4000, 120) != 0
	a.hot2 = call(registerHot, a.h, recStopHot, 3|0x4000, 121) != 0
	// The control strip stays visible even for full-screen recording. This
	// allows direct microphone and pause clicks without requiring hotkeys.
	if !a.hot1 || !a.hot2 {
		recText(a, recInfoID, "部分快捷键被占用，请使用控制条按钮。")
	}
	recLiveInit(a)
	recFPS, recScale, recCursor = fps, scale, cursor
	a.job = &recJob{outputRoot: outputDir(), region: a.region, width: w, height: h, fps: fps, cursor: cursor, annotations: a.annotations, live: a.live.store, selection: a.selection, result: make(chan recResult, 1)}
	a.job.micRequested.Store(a.micReady)
	a.state = 1
	recText(a, recInfoID, fmt.Sprintf("MP4 · %d×%d · %d FPS · 24h", w, h, fps))
	recUpdate(a)
	go runRecJob(a.job)
	if len(a.live.shapes) > 0 && recLiveEnsure(a) {
		recLiveRender(a, true)
	}
}
func recToggle(a *recUI) {
	if a.state == 1 {
		a.job.paused.Store(true)
		a.job.clock.tick(true)
		a.state = 2
	} else if a.state == 2 {
		a.job.paused.Store(false)
		a.job.clock.tick(false)
		a.state = 1
	}
	recUpdate(a)
}
func recStop(a *recUI) {
	if a.state == 1 || a.state == 2 {
		if wmRecorder == a {
			closeWatermark(true, false)
		}
		recLiveFinishText(a, true)
		recLiveFinishPolyline(a)
		recLiveCancelDraft(a)
		a.job.stop.Store(true)
		a.job.clock.finish()
		a.state = 3
		recUpdate(a)
	}
}
func recClose(a *recUI) {
	if a == nil {
		return
	}
	if wmRecorder == a {
		closeWatermark(false, false)
	}
	recLiveDestroy(a)
	recUnhot(a)
	call(killTimer, a.h, recTimer)
	for _, h := range a.borders {
		call(destroyWindow, h)
	}
	a.borders = nil
	if a.result != nil && !a.preserve && a.result.dir != "" {
		_ = os.RemoveAll(a.result.dir)
	}
	if a.toolbarH != 0 {
		call(destroyWindow, a.toolbarH)
		a.toolbarH = 0
	}
	rec = nil
	recTrayState(0)
	call(destroyWindow, a.h)
	if a.font != 0 {
		call(deleteObj, a.font)
	}
	if a.bg != 0 {
		call(deleteObj, a.bg)
	}
	if a.statusFont != 0 {
		call(deleteObj, a.statusFont)
	}
	if closeCaptureAfterRecording(a.saved, a.returnOverlay, recSuspendedOverlay, overlay) {
		recSuspendedOverlay = 0
		endCapture()
	} else {
		restoreRecordingCapture(a.returnOverlay)
	}
}
func recCancel(a *recUI) {
	if a.state == 1 || a.state == 2 || a.state == 4 {
		wasRecording := a.state == 1
		if wasRecording {
			recToggle(a)
		}
		recLiveMode(a, "desktop")
		a.modal = true
		confirm := call(messageBox, a.h, str("丢弃本次录制？"), str("屏幕录制"), 0x24)
		a.modal = false
		if confirm != 6 {
			if wasRecording && rec == a && a.state == 2 {
				recToggle(a)
			}
			return
		}
		if rec != a {
			return
		}
	}
	if a.state == 1 || a.state == 2 {
		a.discard = true
		recStop(a)
		return
	}
	if a.state == 3 {
		return
	}
	recClose(a)
}
func recPanelProc(h, m, w, l uintptr) uintptr {
	a := rec
	if a != nil && h == a.toolbarH {
		return recToolbarProc(a, h, m, w, l)
	}
	if a == nil || a.h != h {
		return call(defWindow, h, m, w, l)
	}
	switch m {
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		var ps Paint
		dc := call(beginPaint, h, uintptr(unsafe.Pointer(&ps)))
		fill(dc, ps.R, color(255, 255, 255))
		call(endPaint, h, uintptr(unsafe.Pointer(&ps)))
		return 0
	case 0x0138:
		call(setBkMode, w, 1)
		c := color(48, 59, 75)
		if l == a.controls[recInfoID] {
			c = color(107, 119, 136)
		}
		if l == a.controls[recStatus] {
			if a.state == 1 {
				c = color(196, 40, 45)
			} else if a.state == 2 {
				c = color(156, 93, 15)
			}
		}
		call(setTextColor, w, c)
		return a.bg
	case 0x84: // WM_NCHITTEST: drag the compact panel by its top strip
		if a.quick {
			var pt Point
			pt.X, pt.Y = int32(lo(l)), int32(hi(l))
			call(p(u, "ScreenToClient"), h, uintptr(unsafe.Pointer(&pt)))
			if pt.Y >= int32(scaledUI(a.controlY, a.toolbarPercent)) && pt.Y < int32(scaledUI(a.controlY+29, a.toolbarPercent)) {
				return 2
			}
		}
	case 0x2b: // WM_DRAWITEM: unified native recorder buttons
		if l != 0 {
			switch int(w) {
			case recMicID, recStartID, recStopID, recCancelID, recSelectID, recDesktopID, recClearID:
				drawRecorderButton(a, int(w), (*prefDrawItem)(unsafe.Pointer(l)))
				return 1
			}
		}
	case WM_COMMAND:
		if a.modal || saving {
			return 0
		}
		id := int(w & 0xffff)
		switch id {
		case recDesktopID:
			recLiveCommand(a, recorderDesktopTool)
		case recClearID:
			recLiveCommand(a, recorderClearTool)
		case recMicID:
			if a.state == 0 {
				a.micReady = !a.micReady
			} else if a.state == 1 || a.state == 2 {
				on := !a.job.micRequested.Load()
				a.job.micRequested.Store(on)
				a.job.micLevel.Store(0)
				a.job.micState.Store(0)
				if on {
					a.job.micError.Store("")
					recText(a, recInfoID, "MP4 · 麦克风自动增益")
				} else {
					recText(a, recInfoID, "麦克风已关闭 · 后续静音")
				}
			}
			recUpdate(a)

		case recStartID:
			switch a.state {
			case 0:
				recBegin(a)
			case 1, 2:
				recToggle(a)
			case 4:
				recSave(a)
			}
		case recStopID:
			recStop(a)
		case recCancelID:
			recCancel(a)
		case recSelectID:
			if a.state == 0 {
				recClose(a)
				startRecorderSelection()
			}
		}
		return 0
	case WM_KEYDOWN:
		if w == 27 && a.live != nil && a.live.h != 0 && a.state < 3 {
			recLiveMode(a, "desktop")
			return 0
		}
	case WM_HOTKEY:
		if a.modal {
			return 0
		}
		if w == recPauseHot && (a.state == 1 || a.state == 2) {
			recToggle(a)
		} else if w == recStopHot {
			recStop(a)
		}
		return 0
	case WM_TIMER:
		if w == recTimer {
			if a.modal || saving {
				return 0
			}
			if a.job != nil && a.state >= 1 && a.state <= 3 {
				select {
				case result := <-a.job.result:
					a.result = &result
					recUnhot(a)
					for _, hw := range a.borders {
						call(destroyWindow, hw)
					}
					a.borders = nil
					if a.discard {
						recClose(a)
						return 0
					}
					if a.hidden {
						a.hidden = false
						call(showWindow, a.h, 5)
						call(setForeground, a.h)
					}
					if result.err != nil {
						alert("录屏失败：" + result.err.Error())
						recClose(a)
						return 0
					}
					a.state = 4
					recUpdate(a)
					if result.note != "" {
						recText(a, recInfoID, result.note)
						if strings.TrimSpace(result.note) != "" {
							alert(result.note)
						}
					}
					recSave(a)
					return 0
				default:
				}
			}
			if a.job != nil && a.job.finalizing.Load() && (a.state == 1 || a.state == 2) {
				a.state = 3
			}
			if a.state == 1 || a.state == 2 || a.state == 3 {
				recUpdate(a)
				recLiveRender(a, false)
			}
			return 0
		}
	case WM_CLOSE:
		if a.modal || saving {
			return 0
		}
		recCancel(a)
		return 0
	}
	return call(defWindow, h, m, w, l)
}
func recSave(a *recUI) {
	if a.state != 4 || a.result == nil || saving {
		return
	}
	saving = true
	defer func() { saving = false }()
	ext := "mp4"
	kind := "MP4 视频 (*.mp4)|*.mp4|"
	a.modal = true
	defer func() { a.modal = false }()
	name := make([]uint16, 32768)
	copy(name, syscall.StringToUTF16("SnipDesk_"+time.Now().Format("20060102_150405")+"."+ext))
	filter := syscall.StringToUTF16(kind)
	for j, v := range filter {
		if v == '|' {
			filter[j] = 0
		}
	}
	var pins runtime.Pinner
	pins.Pin(&name[0])
	pins.Pin(&filter[0])
	defer pins.Unpin()
	of := OFN{Size: uint32(unsafe.Sizeof(OFN{})), Owner: a.h, Filter: uintptr(unsafe.Pointer(&filter[0])), FilterIndex: 1, File: uintptr(unsafe.Pointer(&name[0])), MaxFile: uint32(len(name)), InitialDir: str(outputDir()), Title: str("保存录屏（长录制自动保存为分段文件夹）"), Flags: 0x800 | 0x2 | 0x4 | 0x8 | 0x80000, DefExt: str(ext)}
	if call(saveDialog, uintptr(unsafe.Pointer(&of))) == 0 {
		if call(dialogError) != 0 {
			alert("无法打开保存对话框，录制已保留。")
		} else {
			recText(a, recInfoID, "录制已保留，点击保存重试。")
		}
		return
	}
	path := syscall.UTF16ToString(name)
	if filepath.Ext(path) == "" {
		path += "." + ext
	}
	if !strings.EqualFold(filepath.Ext(path), "."+ext) {
		alert("请选择 ." + ext + " 文件名，录制已保留。")
		return
	}
	actual, e := saveMP4Parts(a.result.parts, a.result.dir, path)
	if e != nil {
		alert("保存失败，录制已保留：" + e.Error() + "\n临时目录：" + a.result.dir)
		return
	}
	if len(a.result.parts) > 1 {
		alert("录制已保存到文件夹：\n" + actual)
	}
	a.saved = true
	recClose(a)
}

type recCursorState struct {
	Size, Flags uint32
	Cursor      uintptr
	Pos         Point
}
type recIconState struct {
	Icon        int32
	X, Y        uint32
	Mask, Color uintptr
}

func recDrawMouse(b *Bitmap, r Rect) {
	var c recCursorState
	c.Size = uint32(unsafe.Sizeof(c))
	if call(recCursorInfo, uintptr(unsafe.Pointer(&c))) == 0 || c.Flags&1 == 0 || c.Cursor == 0 {
		return
	}
	var ic recIconState
	if call(recIconInfo, c.Cursor, uintptr(unsafe.Pointer(&ic))) == 0 {
		return
	}
	if ic.Mask != 0 {
		defer call(deleteObj, ic.Mask)
	}
	if ic.Color != 0 {
		defer call(deleteObj, ic.Color)
	}
	x, y := int(c.Pos.X)-int(r.L)-int(ic.X), int(c.Pos.Y)-int(r.T)-int(ic.Y)
	call(recDrawIcon, b.DC, i(x), i(y), c.Cursor, 0, 0, 0, 0, 3)
}
