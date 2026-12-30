package main

import (
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var recLiveCB = syscall.NewCallback(recLiveProc)

// UI publishes deep immutable snapshots. Encoder never touches mutable editor
// arrays, and paused edits are published for the next active video frame.
type recLiveStore struct{ value atomic.Pointer[[]Shape] }

func (s *recLiveStore) publish(v []Shape) { v = cloneShapes(v); s.value.Store(&v) }
func (s *recLiveStore) load() []Shape {
	if s != nil {
		if v := s.value.Load(); v != nil {
			return *v
		}
	}
	return nil
}

type recLiveUI struct {
	store                                                                    *recLiveStore
	h                                                                        uintptr
	raw, painted                                                             *Bitmap
	failed                                                                   bool
	fill, bold, blur, oval, brush                                            bool
	fontSize, diameter, block, strength, numberSize, numberBase, numberGroup int
	edit, editProc                                                           uintptr
	editIndex                                                                int
	textDraft                                                                *Shape
	textBusy                                                                 bool
	moveHandle                                                               int
	wheel                                                                    int
	mode                                                                     string
	color                                                                    uintptr
	width                                                                    int
	shapes                                                                   []Shape
	undo, redo                                                               [][]Shape
	selected                                                                 int
	draft                                                                    *Shape
	moving                                                                   bool
	moveOrigin                                                               Shape
	moveStart                                                                Point
	before                                                                   []Shape
	lastPaint                                                                time.Time
}

func recLiveInit(a *recUI) {
	if a.live != nil {
		return
	}
	if a.selection.w() != a.region.w() || a.selection.h() != a.region.h() {
		a.selection = rect(0, 0, a.region.w(), a.region.h())
	}
	l := &recLiveUI{store: &recLiveStore{}, mode: "desktop", color: strokeColor, width: strokeWidth, fill: fillShapes, bold: textBold, fontSize: textSize, blur: redactBlur, oval: redactOval, brush: mosaicBrushMode, diameter: mosaicDiameter, block: mosaicBlock, strength: blurStrength, numberSize: numberDiameter, numberBase: numberStart, numberGroup: numberGroup, selected: -1, editIndex: -1, shapes: cloneShapes(a.annotations)}
	l.store.publish(l.shapes)
	a.live = l
}
func (l *recLiveUI) checkpoint() {
	l.undo = append(l.undo, cloneShapes(l.shapes))
	if len(l.undo) > 60 {
		l.undo = l.undo[1:]
	}
	l.redo = nil
}
func (l *recLiveUI) snapshot() {
	v := append([]Shape(nil), l.shapes...)
	if l.textDraft != nil {
		if l.editIndex >= 0 && l.editIndex < len(v) {
			v[l.editIndex] = *l.textDraft
		} else {
			v = append(v, *l.textDraft)
		}
	}
	if l.draft != nil {
		v = append(v, *l.draft)
	}
	l.store.publish(v)
}
func (l *recLiveUI) history(redo bool) {
	from, to := &l.undo, &l.redo
	if redo {
		from, to = to, from
	}
	if len(*from) == 0 {
		return
	}
	*to = append(*to, cloneShapes(l.shapes))
	l.shapes = (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	l.selected = -1
	l.snapshot()
}
func recLiveEnsure(a *recUI) bool {
	l := a.live
	if l.h != 0 {
		return true
	}
	if l.failed {
		return false
	}
	l.raw = newBitmap(a.region.w(), a.region.h())
	l.painted = newBitmap(a.region.w(), a.region.h())
	if l.raw == nil || l.painted == nil {
		recLiveDestroy(a)
		l.failed = true
		alert("实时标注缓冲区不足，录屏仍可继续。")
		return false
	}
	l.h = call(createWindow, WS_EX_TOPMOST|WS_EX_TOOLWINDOW|0x80000|0x20, str("SnipDeskRecLive"), str(""), WS_POPUP, i(int(a.region.L)), i(int(a.region.T)), i(a.region.w()), i(a.region.h()), 0, 0, inst, 0)
	affinity := p(u, "SetWindowDisplayAffinity")
	if l.h == 0 || affinity.Find() != nil || call(affinity, l.h, 0x11) == 0 {
		recLiveDestroy(a)
		l.failed = true
		alert("系统无法排除实时标注预览层，已保留普通录屏以避免重复合成。需要 Windows 10 2004 或更新版本。 ")
		return false
	}
	// Explicitly verify the requested affinity, not a legacy WDA_MONITOR fallback.
	var val uint32
	if call(p(u, "GetWindowDisplayAffinity"), l.h, uintptr(unsafe.Pointer(&val))) == 0 || val != 0x11 {
		recLiveDestroy(a)
		l.failed = true
		alert("当前系统不支持实时标注预览，录屏仍可继续。")
		return false
	}
	recLiveRaiseBars(a)
	return true
}
func recLiveDestroy(a *recUI) {
	if a.live == nil {
		return
	}
	l := a.live
	recLiveFinishText(a, false)
	if l.h != 0 {
		h := l.h
		l.h = 0
		call(destroyWindow, h)
	}
	l.raw.free()
	l.painted.free()
	l.raw = nil
	l.painted = nil
}
func recLiveMode(a *recUI, mode string) {
	l := a.live
	if l == nil || l.h == 0 {
		return
	}
	recLiveFinishText(a, true)
	recLiveFinishPolyline(a)
	recLiveCancelDraft(a)
	l.mode = mode
	if mode != "select" {
		l.selected = -1
	}
	get := p(u, "GetWindowLongPtrW")
	set := p(u, "SetWindowLongPtrW")
	style := call(get, l.h, i(-20))
	if mode == "desktop" {
		style |= 0x20
	} else {
		style &^= 0x20
	}
	call(set, l.h, i(-20), style)
	call(setWindowPos, l.h, 0, 0, 0, 0, 0, 0x37)
	recLiveRender(a, true)
	if mode != "desktop" {
		call(setForeground, l.h)
		call(setFocus, l.h)
	}
	recLiveRaiseBars(a)
	recLiveInvalidate(a)
}
func recLiveRender(a *recUI, force bool) {
	l := a.live
	if l == nil || l.h == 0 || a.state >= 3 {
		return
	}
	if !force && time.Since(l.lastPaint) < 70*time.Millisecond {
		return
	}
	l.lastPaint = time.Now()
	if len(l.store.load()) == 0 && l.mode == "desktop" {
		call(showWindow, l.h, 0)
		return
	}
	dc := call(getDC, 0)
	if dc == 0 {
		return
	}
	defer call(releaseDC, 0, dc)
	if call(bitBlt, l.raw.DC, 0, 0, i(l.raw.W), i(l.raw.H), dc, i(int(a.region.L)), i(int(a.region.T)), SRCCOPY|CAPTUREBLT) == 0 {
		return
	}
	call(gdiFlush)
	copy(l.painted.Data, l.raw.Data)
	recDrawAnnotations(l.painted, l.store.load(), a.selection)
	if l.mode != "desktop" && l.selected >= 0 && l.selected < len(l.shapes) && l.draft == nil {
		shape := l.shapes[l.selected]
		r := objectBox(shape)
		if shape.Kind == "text" {
			r = textBox(shape)
		}
		r.L -= a.selection.L
		r.R -= a.selection.L
		r.T -= a.selection.T
		r.B -= a.selection.T
		if r.w() > 0 && r.h() > 0 {
			drawTextBorder(l.painted.DC, r)
			for _, g := range objectGrips {
				gr := objectGrip(r, g)
				fill(l.painted.DC, gr, white)
				outline(l.painted.DC, gr, cyan, 1, false)
			}
		}
	}
	if l.textDraft != nil {
		r := textBox(*l.textDraft)
		r.L -= a.selection.L
		r.R -= a.selection.L
		r.T -= a.selection.T
		r.B -= a.selection.T
		drawTextBorder(l.painted.DC, r)
		if l.edit != 0 && call(p(u, "GetFocus")) == l.edit {
			var pos uint32
			call(sendMessage, l.edit, 0xb0, 0, uintptr(unsafe.Pointer(&pos)))
			xy := call(sendMessage, l.edit, 0xd6, uintptr(pos), 0)
			if xy != ^uintptr(0) && int32(xy) != -1 {
				x, y := int(r.L)+lo(xy), int(r.T)+hi(xy)
				fill(l.painted.DC, rect(x, y, 1, max(8, l.textDraft.TextLineHeight)), l.textDraft.C)
			}
		}
	}
	call(gdiFlush)
	recorderOverlayPixels(l.raw.Data, l.painted.Data, l.mode != "desktop")
	dst := Point{a.region.L, a.region.T}
	src := Point{}
	sz := Point{int32(l.raw.W), int32(l.raw.H)}
	blend := uint32(0x01ff0000)
	// AC_SRC_OVER, SourceConstantAlpha=255, AC_SRC_ALPHA.
	if call(p(u, "UpdateLayeredWindow"), l.h, dc, uintptr(unsafe.Pointer(&dst)), uintptr(unsafe.Pointer(&sz)), l.painted.DC, uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&blend)), 2) != 0 {
		if call(p(u, "IsWindowVisible"), l.h) == 0 {
			call(showWindow, l.h, 4)
			recLiveRaiseBars(a)
		}
	}
}
func recLiveCancelDraft(a *recUI) {
	l := a.live
	if l == nil {
		return
	}
	if l.moving {
		l.shapes = l.before
		l.before = nil
		l.moving = false
	}
	l.draft = nil
	l.snapshot()
	if l.h != 0 && call(p(u, "GetCapture")) == l.h {
		call(releaseCapture)
	}
}
func recLiveCommand(a *recUI, k int) {
	l := a.live
	if l == nil || a.state < 1 || a.state >= 3 || k == ocrTool || !recLiveEnsure(a) {
		return
	}
	recLiveFinishText(a, true)
	recLiveFinishPolyline(a)
	recLiveCancelDraft(a)
	switch k {
	case undoTool, redoTool:
		l.history(k == redoTool)
	case recorderClearTool:
		if len(l.shapes) > 0 {
			l.checkpoint()
			l.shapes = nil
			l.selected = -1
		}
	case watermarkTool:
		recLiveMode(a, "desktop")
		openWatermark()
		return
	case recorderDesktopTool:
		recLiveMode(a, "desktop")
		return
	default:
		if k >= 0 && k < len(toolModes) {
			m := toolModes[k]
			if l.mode == m || m == "line" && l.mode == "polyline" {
				m = "desktop"
			}
			recLiveMode(a, m)
			return
		}
	}
	l.snapshot()
	recLiveRender(a, true)
	recLiveInvalidate(a)
	if l.mode != "desktop" && l.h != 0 {
		call(setForeground, l.h)
		call(setFocus, l.h)
	}
}
func recLiveFinishPolyline(a *recUI) {
	l := a.live
	if l == nil || l.draft == nil || l.draft.Kind != "polyline" {
		return
	}
	if len(l.draft.Pts) > 1 {
		l.checkpoint()
		l.shapes = append(l.shapes, *l.draft)
		l.selected = len(l.shapes) - 1
	}
	l.draft = nil
	l.snapshot()
}
func recLivePoint(a *recUI, l uintptr) Point {
	return Point{a.selection.L + int32(clamp(lo(l), 0, a.region.w()-1)), a.selection.T + int32(clamp(hi(l), 0, a.region.h()-1))}
}
func recLiveProc(h, m, w, v uintptr) uintptr {
	a := rec
	if a == nil || a.live == nil || a.live.h != h {
		return call(defWindow, h, m, w, v)
	}
	l := a.live
	switch m {
	case WM_ERASEBKGND:
		return 1
	case WM_SETCURSOR:
		call(setCursor, call(loadCursor, 0, 32515))
		return 1
	case WM_COMMAND:
		if l.edit != 0 && v == l.edit && hi(w) == 0x300 {
			recLiveReadText(a)
			return 0
		}
	case wmFinishText:
		recLiveFinishText(a, true)
		recLiveRender(a, true)
		return 0
	case WM_KEYDOWN:
		if w == 13 && l.mode == "polyline" {
			recLiveFinishPolyline(a)
			recLiveRender(a, true)
			return 0
		}
		if w == 27 {
			recLiveMode(a, "desktop")
			return 0
		}
		if call(getKeyState, 17)&0x8000 != 0 {
			if w >= 49 && w <= 57 {
				recLiveCommand(a, int(w-49))
			} else if w == 90 {
				recLiveCommand(a, undoTool)
			} else if w == 89 {
				recLiveCommand(a, redoTool)
			}
		}
		return 0
	case WM_RBUTTONUP:
		recLiveMode(a, "desktop")
		return 0
	case WM_LBUTTONDOWN:
		if a.state >= 3 || l.mode == "desktop" {
			return 0
		}
		q := recLivePoint(a, v)
		if l.textDraft != nil && l.edit != 0 && textBox(*l.textDraft).has(int(q.X), int(q.Y)) {
			r := textBox(*l.textDraft)
			pos := call(sendMessage, l.edit, 0xd7, 0, uintptr(uint32(uint16(q.X-r.L))|uint32(uint16(q.Y-r.T))<<16))
			idx := int(pos & 0xffff)
			call(setFocus, l.edit)
			call(sendMessage, l.edit, 0xb1, i(idx), i(idx))
			recLiveRender(a, true)
			return 0
		}
		if l.mode == "polyline" && call(getKeyState, 18)&0x8000 == 0 {
			if l.draft == nil {
				l.draft = &Shape{Kind: "polyline", Pts: []Point{q}, C: l.color, Width: l.width}
			} else if l.draft.Pts[len(l.draft.Pts)-1] != q {
				l.draft.Pts = append(l.draft.Pts, q)
			}
			l.snapshot()
			recLiveRender(a, true)
			return 0
		}
		recLiveFinishText(a, true)
		hit := hitShapeIn(l.shapes, int(q.X), int(q.Y), false)
		handle := 0
		if l.selected >= 0 && l.selected < len(l.shapes) && l.shapes[l.selected].Kind != "text" && l.mode != "erase" {
			for _, g := range objectGrips {
				if expanded(objectGrip(objectBox(l.shapes[l.selected]), g), 2).has(int(q.X), int(q.Y)) {
					hit = l.selected
					handle = g
					break
				}
			}
		}
		prev := l.selected
		l.selected = -1
		m := l.mode
		if m != "erase" && m != "text" && hit >= 0 && (handle != 0 || call(getKeyState, 18)&0x8000 != 0 || editableStroke(m) && (l.shapes[hit].Kind == m || hit == prev)) {
			m = "select"
		}
		switch m {
		case "select", "erase":
			j := hit
			if j >= 0 {
				if m == "erase" {
					l.checkpoint()
					l.shapes = append(l.shapes[:j], l.shapes[j+1:]...)
				} else {
					if l.shapes[j].Kind == "text" {
						recLiveMode(a, "text")
						recLiveStartText(a, q, j)
						return 0
					}
					l.selected = j
					l.mode = "select"
					l.moveHandle = handle
					l.color = l.shapes[j].C
					if editableStroke(l.shapes[j].Kind) {
						l.width = l.shapes[j].Width
					}
					l.before = cloneShapes(l.shapes)
					l.moveOrigin = cloneShapes(l.shapes[j : j+1])[0]
					l.moveStart = q
					l.moving = true
					call(setCapture, h)
				}
			}
		case "text":
			recLiveStartText(a, q, hitShapeIn(l.shapes, int(q.X), int(q.Y), true))
		case "number":
			l.checkpoint()
			l.shapes = append(l.shapes, Shape{Kind: "number", Pts: []Point{q}, C: l.color, Width: l.numberSize, Number: recLiveNextNumber(l), NumberGroup: l.numberGroup})
			l.selected = len(l.shapes) - 1
		default:
			s := Shape{Kind: l.mode, Pts: []Point{q, q}, C: l.color, Width: l.width, Filled: l.fill}
			if l.mode == "mosaic" {
				s.MosaicBlock = l.block
				if l.blur {
					s.Kind = "blur"
					s.MosaicBlock = l.strength
				}
				s.RedactEllipse = l.oval && !l.brush
				if l.brush {
					s.Kind += "_brush"
					s.Width = l.diameter
					s.Pts = s.Pts[:1]
				}
			}
			l.draft = &s
			call(setCapture, h)
		}
		l.snapshot()
		recLiveRender(a, true)
		return 0
	case WM_MOUSEMOVE:
		if l.draft != nil && l.draft.Kind == "polyline" {
			return 0
		}
		if l.draft == nil && !l.moving {
			return 0
		}
		q := recLivePoint(a, v)
		if l.moving && l.selected >= 0 {
			s := cloneShapes([]Shape{l.moveOrigin})[0]
			dx, dy := q.X-l.moveStart.X, q.Y-l.moveStart.Y
			box := objectBox(s)
			if s.Kind == "text" {
				box = textBox(s)
			}
			if l.moveHandle == 0 {
				dx = int32(objectDelta(int(dx), int(a.selection.L-box.L), int(a.selection.R-box.R)))
				dy = int32(objectDelta(int(dy), int(a.selection.T-box.T), int(a.selection.B-box.B)))
				shiftShapes([]Shape{s}, dx, dy)
			} else {
				hh, vv := 0, 0
				g := l.moveHandle
				if g&1 != 0 {
					hh = -1
				}
				if g&2 != 0 {
					hh = 1
				}
				if g&4 != 0 {
					vv = -1
				}
				if g&8 != 0 {
					vv = 1
				}
				ll, rr := resizeAxis(int(box.L), int(box.R), int(dx), hh, int(a.selection.L), int(a.selection.R))
				tt, bb := resizeAxis(int(box.T), int(box.B), int(dy), vv, int(a.selection.T), int(a.selection.B))
				for j, q := range s.Pts {
					s.Pts[j] = Point{int32(remapAxis(int(q.X), int(box.L), int(box.R), ll, rr)), int32(remapAxis(int(q.Y), int(box.T), int(box.B), tt, bb))}
				}
			}
			l.shapes[l.selected] = s
		} else if l.draft != nil {
			p := l.draft.Pts
			if l.draft.Kind == "free" || l.draft.Kind == "marker" || isRedactBrush(l.draft.Kind) {
				if len(p) < 16000 && p[len(p)-1] != q {
					l.draft.Pts = append(p, q)
				}
			} else {
				if keyHeld(16) && editableStroke(l.draft.Kind) {
					x, y := constrainPoint(int(p[0].X), int(p[0].Y), int(q.X), int(q.Y), l.draft.Kind)
					q = Point{int32(clamp(x, int(a.selection.L), int(a.selection.R)-1)), int32(clamp(y, int(a.selection.T), int(a.selection.B)-1))}
				}
				l.draft.Pts[len(p)-1] = q
			}
		}
		l.snapshot()
		recLiveRender(a, false)
		return 0
	case WM_LBUTTONUP:
		if l.draft != nil && l.draft.Kind == "polyline" {
			return 0
		}
		if l.draft != nil {
			q := recLivePoint(a, v)
			if isRedactBrush(l.draft.Kind) || l.draft.Kind == "free" || l.draft.Kind == "marker" {
				if l.draft.Pts[len(l.draft.Pts)-1] != q {
					l.draft.Pts = append(l.draft.Pts, q)
				}
			} else {
				if keyHeld(16) && editableStroke(l.draft.Kind) {
					p := l.draft.Pts[0]
					x, y := constrainPoint(int(p.X), int(p.Y), int(q.X), int(q.Y), l.draft.Kind)
					q = Point{int32(clamp(x, int(a.selection.L), int(a.selection.R)-1)), int32(clamp(y, int(a.selection.T), int(a.selection.B)-1))}
				}
				l.draft.Pts[len(l.draft.Pts)-1] = q
			}
			l.checkpoint()
			l.shapes = append(l.shapes, *l.draft)
			l.selected = len(l.shapes) - 1
			l.draft = nil
		}
		if l.moving {
			if l.selected >= 0 && l.selected < len(l.shapes) && !sameObject(l.moveOrigin, l.shapes[l.selected]) {
				l.undo = append(l.undo, l.before)
				l.redo = nil
			}
			if len(l.undo) > 60 {
				l.undo = l.undo[1:]
			}
			l.before = nil
			l.moving = false
		}
		l.snapshot()
		call(releaseCapture)
		recLiveRender(a, true)
		recLiveInvalidate(a)
		return 0
	case WM_MOUSEWHEEL:
		n, r := accumulateWheel(l.wheel, hi(w))
		l.wheel = r
		if n != 0 {
			recLiveAdjust(a, n)
		}
		return 0
	case 0x0215:
		if l.draft != nil || l.moving {
			recLiveCancelDraft(a)
			recLiveRender(a, true)
		}
		return 0
	}
	return call(defWindow, h, m, w, v)
}
