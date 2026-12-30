package main

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

func hasWatermark(ss []Shape) bool {
	for _, s := range ss {
		if s.Kind == "watermark" && strings.TrimSpace(s.Text) != "" {
			return true
		}
	}
	return false
}
func watermarkFrom(ss []Shape) (Shape, bool) {
	for _, s := range ss {
		if s.Kind == "watermark" {
			return s, true
		}
	}
	return Shape{}, false
}
func replaceWatermark(ss []Shape, s Shape) []Shape {
	out := make([]Shape, 0, len(ss)+1)
	for _, a := range ss {
		if a.Kind != "watermark" {
			out = append(out, a)
		}
	}
	if strings.TrimSpace(s.Text) != "" {
		out = append(out, s)
	}
	return out
}
func watermarkEqual(a, b []Shape) bool {
	x, ok := watermarkFrom(a)
	y, ok2 := watermarkFrom(b)
	return ok == ok2 && (!ok || x.Text == y.Text && x.Watermark == y.Watermark)
}

func watermarkInk(dc uintptr, r Rect, spec WatermarkSpec) uintptr {
	switch spec.Color {
	case 6:
		return uintptr(spec.CustomRGB & 0xffffff)
	case 1:
		return color(20, 20, 20)
	case 2:
		return white
	case 3:
		return color(115, 115, 115)
	case 4:
		return color(36, 112, 215)
	case 5:
		return color(220, 55, 55)
	}
	sum, n := 0, 0
	for y := 1; y <= 3; y++ {
		for x := 1; x <= 3; x++ {
			v := call(p(g, "GetPixel"), dc, i(int(r.L)+r.w()*x/4), i(int(r.T)+r.h()*y/4))
			if uint32(v) == 0xffffffff {
				continue
			}
			sum += int(v&255)*299 + int(v>>8&255)*587 + int(v>>16&255)*114
			n++
		}
	}
	if n > 0 && sum/n < 140000 {
		return white
	}
	return color(20, 20, 20)
}
func watermarkMeasure(dc uintptr, value string, size int) (int, int, uintptr) {
	// Grayscale antialiasing, not ClearType: mask coverage must be independent of RGB subpixels.
	face, _ := syscall.UTF16PtrFromString("Microsoft YaHei UI")
	f := call(createFont, i(-size), 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 4, 0, uintptr(unsafe.Pointer(face)))
	runtime.KeepAlive(face)
	if f == 0 {
		return 0, 0, 0
	}
	old := call(selectObj, dc, f)
	var q Point
	v, err := syscall.UTF16PtrFromString(value)
	if err != nil {
		call(selectObj, dc, old)
		call(deleteObj, f)
		return 0, 0, 0
	}
	ok := call(p(g, "GetTextExtentPoint32W"), dc, uintptr(unsafe.Pointer(v)), i(len(utf16.Encode([]rune(value)))), uintptr(unsafe.Pointer(&q)))
	runtime.KeepAlive(v)
	call(selectObj, dc, old)
	if ok == 0 {
		call(deleteObj, f)
		return 0, 0, 0
	}
	return max(1, int(q.X)+6), max(1, int(q.Y)+6), f
}

// Only a single small premultiplied tile is allocated and reused for all marks.
func makeWatermarkTile(dc uintptr, r Rect, s Shape, ink uintptr) *Bitmap {
	spec := normalizedWatermark(s.Watermark)
	value := s.Text
	angle := 0.0
	if spec.Style != 0 {
		angle = -30
	}
	size := spec.Size
	var tw, th, rw, rh int
	var f uintptr
	maxW, maxH := max(1, r.w()-4), max(1, r.h()-4)
	for {
		tw, th, f = watermarkMeasure(dc, value, size)
		if f == 0 {
			return nil
		}
		rw, rh = watermarkRotatedSize(tw, th, angle)
		rw += 2
		rh += 2
		if (rw <= maxW && rh <= maxH) || size <= 6 {
			break
		}
		call(deleteObj, f)
		factor := math.Min(float64(maxW)/float64(rw), float64(maxH)/float64(rh))
		size = max(6, min(size-1, int(float64(size)*factor)))
	}
	defer call(deleteObj, f)
	if rw > maxW || rh > maxH {
		return nil
	} // no readable fit in an extremely tiny selection
	b := newBitmap(rw, rh)
	if b == nil {
		return nil
	}
	fill(b.DC, rect(0, 0, rw, rh), 0)
	state := call(saveDC, b.DC)
	if state == 0 {
		b.free()
		return nil
	}
	if angle != 0 {
		sn, cs := math.Sincos(angle * math.Pi / 180)
		x, y := float64(rw)/2, float64(rh)/2
		u, v := float64(tw)/2, float64(th)/2
		xf := textXform{float32(cs), float32(sn), float32(-sn), float32(cs), float32(x - cs*u + sn*v), float32(y - sn*u - cs*v)}
		if call(p(g, "SetGraphicsMode"), b.DC, 2) == 0 || call(p(g, "SetWorldTransform"), b.DC, uintptr(unsafe.Pointer(&xf))) == 0 {
			call(restoreDC, b.DC, i(-1))
			b.free()
			return nil
		}
		text(b.DC, rect(3, 3, tw-6, th-6), value, white, f, 0x20|4|0x800|0x100)
	} else {
		text(b.DC, rect(4, 4, tw-6, th-6), value, white, f, 0x20|4|0x800|0x100)
	}
	call(restoreDC, b.DC, i(-1))
	call(gdiFlush)
	for j := 0; j < len(b.Data); j += 4 {
		coverage := (int(b.Data[j]) + int(b.Data[j+1]) + int(b.Data[j+2]) + 1) / 3
		a := (coverage*spec.Opacity + 50) / 100
		b.Data[j] = byte((int(ink>>16&255)*a + 127) / 255)
		b.Data[j+1] = byte((int(ink>>8&255)*a + 127) / 255)
		b.Data[j+2] = byte((int(ink&255)*a + 127) / 255)
		b.Data[j+3] = byte(a)
	}
	return b
}
func drawWatermarkLayer(dc uintptr, ss []Shape, r Rect) {
	s, ok := watermarkFrom(ss)
	if !ok || strings.TrimSpace(s.Text) == "" || r.w() < 1 || r.h() < 1 {
		return
	}
	call(gdiFlush)
	b := makeWatermarkTile(dc, r, s, watermarkInk(dc, r, s.Watermark))
	if b == nil {
		return
	}
	defer b.free()
	st := call(saveDC, dc)
	if st == 0 {
		return
	}
	defer call(restoreDC, dc, i(-1))
	call(clipRect, dc, i(int(r.L)), i(int(r.T)), i(int(r.R)), i(int(r.B)))
	for _, pt := range watermarkPositions(r.w(), r.h(), b.W, b.H, normalizedWatermark(s.Watermark)) {
		call(alphaBlend, dc, i(int(r.L)+pt.X), i(int(r.T)+pt.Y), i(b.W), i(b.H), b.DC, 0, 0, i(b.W), i(b.H), 0x01ff0000)
	}
	call(gdiFlush)
}

// Compact native owned panel. No other screenshot actions can change the
// transaction while it is open. Preview updates never pollute undo history.
var wmH, wmFont uintptr
var wmRecorder *recUI
var wmCustom uint32
var wmColorHistory [16]uint32
var wmCanApply bool
var wmBefore []Shape
var wmControls map[int]uintptr
var wmBuilding bool
var wmScale int
var wmAt time.Time
var wmPreset = []string{"自定义内容", "仅内部使用", "测试环境", "机密 · 请勿外传", "{user} · {datetime}", "仅内部使用 · {datetime}"}

const (
	wmText        = 301
	wmTemplate    = 302
	wmStyle       = 303
	wmPos         = 304
	wmColor       = 305
	wmSize        = 306
	wmAlpha       = 307
	wmSizeLabel   = 308
	wmAlphaLabel  = 309
	wmApply       = 310
	wmCancel      = 311
	wmDefault     = 312
	wmRemove      = 313
	wmCustomColor = 314
	wmStatus      = 315
)

var watermarkCB = syscall.NewCallback(watermarkProc)

func wmPx(n int) int { return max(1, scaledUI(n, wmScale)) }
func wmCtl(cls, title string, style, ex uintptr, id, x, y, w, h int) uintptr {
	c := call(createWindow, ex, str(cls), str(title), 0x50000000|style, i(wmPx(x)), i(wmPx(y)), i(wmPx(w)), i(wmPx(h)), wmH, i(id), inst, 0)
	if id != 0 {
		wmControls[id] = c
	}
	if c != 0 {
		call(sendMessage, c, 0x30, wmFont, 0)
	}
	return c
}
func wmLabel(title string, x, y, w, h int) { wmCtl("STATIC", title, 0, 0, 0, x, y, w, h) }
func wmCombo(id, x, y, w int, options []string, selected int) {
	c := wmCtl("COMBOBOX", "", 0x00210003, 0, id, x, y, w, 170)
	for _, s := range options {
		call(sendMessage, c, 0x143, 0, str(s))
	}
	call(sendMessage, c, 0x14e, i(selected), 0)
}
func wmSetText(h uintptr, s string) { call(p(u, "SetWindowTextW"), h, str(s)) }
func wmGetText(h uintptr) string {
	n := int(call(getTextLength, h))
	if n < 1 {
		return ""
	}
	buf := make([]uint16, n+1)
	call(getText, h, uintptr(unsafe.Pointer(&buf[0])), i(len(buf)))
	return syscall.UTF16ToString(buf)
}
func wmSelect(id int) int { return max(0, int(int32(call(sendMessage, wmControls[id], 0x147, 0, 0)))) }
func wmSlider(id, x, y, w, minVal, maxVal, value int) {
	c := wmCtl("msctls_trackbar32", "", 0x00010010, 0, id, x, y, w, 28)
	call(sendMessage, c, 0x407, 0, i(minVal))
	call(sendMessage, c, 0x408, 0, i(maxVal))
	call(sendMessage, c, 0x405, 1, i(value))
}
func wmRead() WatermarkSpec {
	return normalizedWatermark(WatermarkSpec{wmGetText(wmControls[wmText]), wmSelect(wmStyle), wmSelect(wmPos), int(call(sendMessage, wmControls[wmSize], 0x400, 0, 0)), int(call(sendMessage, wmControls[wmAlpha], 0x400, 0, 0)), wmSelect(wmColor), wmCustom})
}
func wmPreview() {
	if wmBuilding || wmH == 0 {
		return
	}
	s := wmRead()
	value := resolveWatermark(s.Template, wmAt, os.Getenv("USERNAME"), os.Getenv("COMPUTERNAME"))
	if old, ok := watermarkFrom(wmBefore); ok && old.Watermark.Template == s.Template {
		value = old.Text
	}
	next := replaceWatermark(wmBefore, Shape{Kind: "watermark", Text: value, Watermark: s})
	target, bounds, bmp := shapes, sel, original
	if wmRecorder != nil {
		target = wmRecorder.live.shapes
		bounds = wmRecorder.selection
		bmp = wmRecorder.live.raw
	}
	if !watermarkEqual(target, next) {
		if wmRecorder != nil {
			wmRecorder.live.shapes = next
			wmRecorder.live.snapshot()
			recLiveRender(wmRecorder, true)
			recLiveInvalidate(wmRecorder)
		} else {
			shapes = next
			revision++
		}
	}
	wmCanApply = true
	status := "实时预览 · {date} 日期 / {time} 时间 / {user} 用户"
	if strings.TrimSpace(value) != "" && bmp != nil {
		tw, th, f := watermarkMeasure(bmp.DC, value, 6)
		if f != 0 {
			call(deleteObj, f)
		}
		a := 0.0
		if s.Style != 0 {
			a = -30
		}
		tw, th = watermarkRotatedSize(tw, th, a)
		wmCanApply = f != 0 && tw+6 <= bounds.w() && th+6 <= bounds.h()
		if !wmCanApply {
			status = "选区过小，请缩短水印内容或扩大截图区域。"
		}
	}
	wmSetText(wmControls[wmStatus], status)
	call(p(u, "EnableWindow"), wmControls[wmApply], i(boolInt(wmCanApply)))
	if s == settings.Watermark {
		wmSetText(wmControls[wmDefault], "已设为默认")
	} else {
		wmSetText(wmControls[wmDefault], "设为默认")
	}
	wmSetText(wmControls[wmSizeLabel], fmt.Sprintf("%d px", s.Size))
	wmSetText(wmControls[wmAlphaLabel], fmt.Sprintf("%d%%", s.Opacity))
	call(p(u, "EnableWindow"), wmControls[wmPos], i(boolInt(s.Style == 0)))
	if wmRecorder == nil {
		damage(sel)
		damage(toolbar())
	}
}
func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
func openWatermark() {
	if wmH != 0 {
		return
	}
	target, owner := shapes, overlay
	area := rect(int(sel.L)+screenX, int(sel.T)+screenY, sel.w(), sel.h())
	percent := uiPercent()
	var work Rect
	if rec != nil && rec.live != nil && rec.live.h != 0 && (rec.state == 1 || rec.state == 2) {
		wmRecorder = rec
		target = rec.live.shapes
		owner = rec.h
		area = rec.region
		work = prefWorkAreaRect(rec.work)
		percent = rec.toolbarPercent
	} else {
		if !valid() || overlay == 0 {
			return
		}
		t := toolbar()
		m := monitorAt(int(t.L), int(t.T))
		work = prefWorkAreaRect(rect(int(m.L)+screenX, int(m.T)+screenY, m.w(), m.h()))
	}
	spec := settings.Watermark
	if old, ok := watermarkFrom(target); ok {
		spec = old.Watermark
	}
	spec = normalizedWatermark(spec)
	wmCustom = spec.CustomRGB
	wmBefore = cloneShapes(target)
	wmAt = time.Now()
	wmBuilding = true
	wmControls = map[int]uintptr{}
	// Fit on the target monitor, prefer outside the selection; window can be dragged by its title bar.
	wmScale = max(50, min(percent, min(work.w()*100/390, work.h()*100/380)))
	w, h := wmPx(366), wmPx(310)
	r := rect(0, 0, w, h)
	call(p(u, "AdjustWindowRectEx"), uintptr(unsafe.Pointer(&r)), 0x80c80000, 0, WS_EX_TOOLWINDOW|WS_EX_TOPMOST)
	w, h = r.w(), r.h()
	left, right := int(area.L), int(area.R)
	top, bottom := int(area.T), int(area.B)
	x, y := right+8, top
	if x+w > int(work.R) {
		x = left - w - 8
	}
	if x < int(work.L) {
		x = right - w
		y = bottom + wmPx(42)
		if y+h > int(work.B) {
			y = top - h - wmPx(42)
		}
	}
	x = clamp(x, int(work.L), max(int(work.L), int(work.R)-w))
	y = clamp(y, int(work.T), max(int(work.T), int(work.B)-h))
	// Trackbars are standard Windows controls, loaded from the system DLL.
	cc := struct{ Size, ICC uint32 }{8, 4}
	call(p(syscall.NewLazyDLL("comctl32.dll"), "InitCommonControlsEx"), uintptr(unsafe.Pointer(&cc)))
	wmFont = makeFont(wmPx(15))
	wmH = call(createWindow, WS_EX_TOOLWINDOW|WS_EX_TOPMOST, str("SnipDeskWatermark"), str("添加水印"), 0x80c80000, i(x), i(y), i(w), i(h), owner, 0, inst, 0)
	if wmH == 0 {
		call(deleteObj, wmFont)
		wmFont = 0
		wmBefore = nil
		wmRecorder = nil
		wmBuilding = false
		alert("无法打开水印面板。")
		return
	}
	wmLabel("水印内容", 12, 10, 84, 20)
	wmCombo(wmTemplate, 104, 8, 250, wmPreset, 0)
	edit := wmCtl("EDIT", spec.Template, 0x10080, 0x200, wmText, 12, 36, 342, 29)
	call(sendMessage, edit, 0xc5, 120, 0)
	wmLabel("样式", 12, 80, 52, 20)
	wmCombo(wmStyle, 65, 76, 136, []string{"角落水印", "居中斜向", "平铺水印"}, spec.Style)
	wmCombo(wmPos, 212, 76, 142, []string{"左上", "上中", "右上", "左中", "居中", "右中", "左下", "下中", "右下"}, spec.Position)
	wmLabel("颜色", 12, 115, 52, 20)
	wmCombo(wmColor, 65, 111, 136, []string{"自动对比", "黑色", "白色", "灰色", "蓝色", "红色", "自定义"}, spec.Color)
	wmCtl("BUTTON", "自定义颜色…", 0x1000b, 0, wmCustomColor, 212, 111, 142, 26)
	wmLabel("字号", 12, 151, 52, 22)
	wmSlider(wmSize, 75, 145, 214, 8, 128, spec.Size)
	wmCtl("STATIC", "", 0, 0, wmSizeLabel, 293, 151, 61, 20)
	wmLabel("不透明度", 12, 185, 62, 22)
	wmSlider(wmAlpha, 75, 179, 214, 5, 100, spec.Opacity)
	wmCtl("STATIC", "", 0, 0, wmAlphaLabel, 293, 185, 61, 20)
	wmCtl("STATIC", "", 0, 0, wmStatus, 12, 218, 342, 22)
	wmCtl("BUTTON", "设为默认", 0x1000b, 0, wmDefault, 12, 250, 94, 31)
	wmCtl("BUTTON", "移除", 0x1000b, 0, wmRemove, 112, 250, 61, 31)
	wmCtl("BUTTON", "取消", 0x1000b, 0, wmCancel, 200, 250, 70, 31)
	wmCtl("BUTTON", "应用", 0x1000b, 0, wmApply, 278, 250, 76, 31)
	for _, id := range []int{wmText, wmTemplate, wmStyle, wmPos, wmColor, wmSize, wmAlpha, wmApply, wmCancel, wmDefault, wmRemove} {
		if wmControls[id] == 0 {
			wmBuilding = false
			closeWatermark(false, false)
			alert("无法创建水印控件。")
			return
		}
	}
	wmBuilding = false
	call(p(u, "EnableWindow"), owner, 0)
	wmPreview()
	if wmRecorder == nil {
		refresh()
	}
	call(showWindow, wmH, 5)
	call(setForeground, wmH)
	call(setFocus, edit)
	call(sendMessage, edit, 0xb1, 0, i(-1))
}
func closeWatermark(apply, remove bool) {
	if wmH == 0 {
		return
	}
	h := wmH
	wmH = 0
	r := wmRecorder
	target := shapes
	if r != nil {
		target = r.live.shapes
	}
	after := cloneShapes(target)
	if remove {
		after = replaceWatermark(wmBefore, Shape{})
	}
	if r != nil {
		r.live.shapes = wmBefore
		if apply && !watermarkEqual(wmBefore, after) {
			r.live.checkpoint()
			r.live.shapes = after
		}
		r.live.snapshot()
	} else {
		shapes = wmBefore
		if apply && !watermarkEqual(shapes, after) {
			recordChange()
			shapes = after
		} else {
			revision++
		}
	}
	wmRecorder = nil
	wmBefore = nil
	wmBuilding = false
	wmControls = nil
	call(destroyWindow, h)
	if wmFont != 0 {
		call(deleteObj, wmFont)
		wmFont = 0
	}

	if r != nil {
		if r.h != 0 {
			call(p(u, "EnableWindow"), r.h, 1)
			call(setForeground, r.h)
			recLiveInvalidate(r)
			recLiveRender(r, true)
		}
		return
	}
	if overlay != 0 {
		call(p(u, "EnableWindow"), overlay, 1)
		call(setForeground, overlay)
		call(setFocus, overlay)
		refresh()
	}
}
func watermarkProc(h, m, w, l uintptr) uintptr {
	switch m {
	case 0x2b: // WM_DRAWITEM
		if l != 0 {
			d := (*prefDrawItem)(unsafe.Pointer(l))
			id := int(d.CtlID)
			if d.CtlType == 4 && (id == wmApply || id == wmCancel || id == wmRemove || id == wmDefault || id == wmCustomColor) {
				bg, edge, ink := prefWhite, prefBorder, prefInk
				if id == wmApply {
					bg, edge, ink = prefAccent, prefAccent, white
				}
				if id == wmRemove {
					ink = color(173, 61, 57)
				}
				if d.State&1 != 0 {
					if id == wmApply {
						bg, edge = color(28, 86, 174), color(28, 86, 174)
					} else {
						bg = prefPale
					}
				}
				if d.State&4 != 0 {
					bg, edge, ink = color(246, 248, 250), prefBorder, color(145, 155, 169)
				}
				fill(d.DC, d.R, prefWhite)
				prefRound(d.DC, expanded(d.R, -1), bg, edge, wmPx(8))
				text(d.DC, d.R, prefButtonText(d.H), ink, wmFont, 1|4|32)
				if d.State&16 != 0 {
					q := expanded(d.R, -wmPx(3))
					call(p(u, "DrawFocusRect"), d.DC, uintptr(unsafe.Pointer(&q)))
				}
				return 1
			}
		}

	case WM_ERASEBKGND:
		var r Rect
		call(getClientRect, h, uintptr(unsafe.Pointer(&r)))
		fill(w, r, prefWhite)
		return 1
	case 0x0138:
		call(setBkMode, w, 1)
		call(setTextColor, w, prefInk)
		return call(stock, 0)
	case WM_CLOSE:
		closeWatermark(false, false)
		return 0
	case 0x114:
		wmPreview()
		return 0 // WM_HSCROLL
	case WM_COMMAND:
		if wmBuilding {
			return 0
		}
		switch lo(w) {
		case wmTemplate:
			if hi(w) == 1 {
				j := wmSelect(wmTemplate)
				if j > 0 && j < len(wmPreset) {
					wmSetText(wmControls[wmText], wmPreset[j])
					wmPreview()
				}
			}
		case wmStyle:
			if hi(w) == 1 {
				a := []int{75, 18, 15}[wmSelect(wmStyle)]
				call(sendMessage, wmControls[wmAlpha], 0x405, 1, i(a))
				wmPreview()
			}
		case wmPos, wmColor:
			if hi(w) == 1 {
				wmPreview()
			}
		case wmCustomColor:
			if hi(w) == 0 {
				c := chooseColorData{Owner: wmH, RGB: wmCustom, Custom: uintptr(unsafe.Pointer(&wmColorHistory[0])), Flags: 3}
				c.Size = uint32(unsafe.Sizeof(c))
				if call(p(cd, "ChooseColorW"), uintptr(unsafe.Pointer(&c))) != 0 {
					wmCustom = c.RGB
					call(sendMessage, wmControls[wmColor], 0x14e, 6, 0)
					wmPreview()
				}
			}
		case wmText:
			if hi(w) == 0x300 {
				wmPreview()
			}
		case wmApply:
			if hi(w) == 0 {
				wmPreview()
				if wmCanApply {
					closeWatermark(true, false)
				}
			}
		case wmCancel:
			if hi(w) == 0 {
				closeWatermark(false, false)
			}
		case wmRemove:
			if hi(w) == 0 {
				closeWatermark(true, true)
			}
		case wmDefault:
			if hi(w) == 0 {
				spec := wmRead()
				if strings.TrimSpace(spec.Template) == "" {
					call(messageBox, h, str("请输入水印内容。"), str("水印"), 0x40)
					return 0
				}
				s := settings
				s.Watermark = spec
				if err := persistSettings(s); err != nil {
					call(messageBox, h, str("保存默认水印失败："+err.Error()), str("水印"), 0x30)
				} else {
					settings = s
					wmSetText(wmControls[wmDefault], "已设为默认")
				}
			}
		}
		return 0
	}
	return call(defWindow, h, m, w, l)
}
func watermarkMessage(msg MSG) bool {
	if wmH == 0 || msg.H != wmH && call(p(u, "IsChild"), wmH, msg.H) == 0 {
		return false
	}
	if msg.Message == WM_KEYDOWN {
		if msg.W == 27 || msg.W == 13 {
			if msg.H == wmControls[wmText] && imeComposing(msg.H) {
				return false
			}
			for _, id := range []int{wmTemplate, wmStyle, wmPos, wmColor} {
				if call(sendMessage, wmControls[id], 0x157, 0, 0) != 0 {
					return false
				}
			}
			if msg.W == 27 {
				closeWatermark(false, false)
				return true
			}
			if msg.H == wmControls[wmText] || keyHeld(17) {
				wmPreview()
				if wmCanApply {
					closeWatermark(true, false)
				}
				return true
			}
		}
		if msg.W == 9 && call(p(u, "IsDialogMessageW"), wmH, uintptr(unsafe.Pointer(&msg))) != 0 {
			return true
		}
	}
	return false
}
