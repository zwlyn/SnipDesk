package main

import "unsafe"

// Unified compact controls with native keyboard/focus behavior. The microphone
// meter shows processed voice level; no input is opened just to display it.
func drawRecorderButton(a *recUI, id int, d *prefDrawItem) {
	if d.R.w() < 2 || d.R.h() < 2 {
		return
	}
	sc := func(n int) int { return max(1, n*a.scale/96) }
	bg, edge, ink := color(247, 249, 252), color(222, 227, 234), color(49, 62, 79)
	label, glyph := "", ""
	switch id {
	case recMicID:
		label, glyph = "静音", "mic-off"
		switch a.lastMic {
		case 1:
			label, glyph = "待录", "mic"
			bg, edge, ink = color(234, 242, 255), color(194, 215, 247), color(36, 100, 190)
		case 2:
			label, glyph = "录音", "mic"
			bg, edge, ink = color(231, 246, 238), color(187, 225, 203), color(22, 115, 66)
		case 3:
			label = "失败"
			bg, edge, ink = color(255, 241, 228), color(242, 206, 170), color(162, 81, 18)
		}
	case recStartID:
		switch a.state {
		case 0:
			label, glyph = "开始", "play"
		case 1:
			label, glyph = "暂停", "pause"
		case 2:
			label, glyph = "继续", "play"
		case 3:
			label = "处理中"
		case 4:
			label, glyph = "保存", "check"
		}
		if a.state == 0 || a.state == 4 {
			bg, edge, ink = color(35, 113, 222), color(35, 113, 222), white
		}
	case recStopID:
		label, glyph = "完成", "stop"
		bg, edge, ink = color(35, 113, 222), color(35, 113, 222), white
	case recCancelID:
		label, glyph = "丢弃", "x"
		if a.state == 0 {
			label = "取消"
		}
		bg, edge, ink = white, color(230, 233, 238), color(101, 112, 128)
	case recSelectID:
		label, glyph = "重选", "select"
	case recDesktopID:
		label, glyph = "鼠标", "pointer"
	case recClearID:
		label, glyph = "清空", "trash"
	}
	if d.State&4 != 0 {
		bg, edge, ink = color(245, 246, 248), color(235, 237, 240), color(169, 176, 187)
	}
	if d.State&1 != 0 && d.State&4 == 0 {
		if ink == white {
			bg, edge = color(24, 89, 184), color(24, 89, 184)
		} else {
			bg = color(222, 231, 242)
		}
	}
	fill(d.DC, d.R, white)
	prefRound(d.DC, d.R, bg, edge, sc(8))
	// Two-character labels plus icon. Center the group except for the meter.
	tw := sc(14) * len([]rune(label))
	iw := 0
	if glyph != "" {
		iw = sc(22)
	}
	meter := id == recMicID && d.R.w() >= sc(82)
	group := tw + iw
	if meter {
		group += sc(22)
	}
	x := int(d.R.L) + max(sc(4), (d.R.w()-group)/2)
	y := int(d.R.T) + (d.R.h()-sc(16))/2
	if glyph != "" {
		recGlyph(d.DC, glyph, x, y, sc, ink)
	}
	tr := rect(x+iw, int(d.R.T), min(tw+sc(3), max(1, int(d.R.R)-x-iw)), d.R.h())
	text(d.DC, tr, label, ink, a.font, 4|32)
	if meter {
		mx := x + iw + tw + sc(2)
		base := int(d.R.T) + (d.R.h()+sc(12))/2
		for k := 0; k < 5; k++ {
			ht := sc(4 + k*2)
			c := color(216, 224, 231)
			if a.lastMic == 2 && a.lastLevel > int32(k*20) && d.State&4 == 0 {
				c = color(35, 157, 86)
				if k == 4 {
					c = color(215, 151, 35)
				}
			}
			fill(d.DC, rect(mx+k*sc(4), base-ht, sc(3), ht), c)
		}
	}
	if d.State&16 != 0 {
		r := rect(int(d.R.L)+sc(3), int(d.R.T)+sc(3), d.R.w()-sc(6), d.R.h()-sc(6))
		call(p(u, "DrawFocusRect"), d.DC, uintptr(unsafe.Pointer(&r)))
	}
}
func recGlyph(dc uintptr, glyph string, x, y int, sc func(int) int, ink uintptr) {
	if drawUIVector(dc, glyph, x, y, sc(16), ink) {
		return
	}
	pn := call(pen, 0, i(sc(1)), ink)
	op := call(selectObj, dc, pn)
	ob := call(selectObj, dc, call(stock, 5))
	defer func() { call(selectObj, dc, ob); call(selectObj, dc, op); call(deleteObj, pn) }()
	ln := func(a, b, c, d int) { line(dc, x+sc(a), y+sc(b), x+sc(c), y+sc(d)) }
	switch glyph {
	case "mic", "mic-off":
		call(p(g, "RoundRect"), dc, i(x+sc(5)), i(y), i(x+sc(12)), i(y+sc(10)), i(sc(7)), i(sc(7)))
		// U-shaped holder with straight sides and lower arc.
		ln(2, 7, 2, 10)
		ln(2, 10, 4, 13)
		ln(4, 13, 12, 13)
		ln(12, 13, 15, 10)
		ln(15, 10, 15, 7)
		ln(8, 13, 8, 16)
		ln(4, 16, 12, 16)
		if glyph == "mic-off" {
			ln(0, 1, 16, 16)
		}
	case "pause":
		fill(dc, rect(x+sc(4), y+sc(2), sc(3), sc(12)), ink)
		fill(dc, rect(x+sc(10), y+sc(2), sc(3), sc(12)), ink)
	case "stop":
		fill(dc, rect(x+sc(3), y+sc(3), sc(11), sc(11)), ink)
	case "play":
		ln(5, 2, 5, 14)
		ln(5, 14, 14, 8)
		ln(14, 8, 5, 2)
	case "x":
		ln(4, 4, 13, 13)
		ln(13, 4, 4, 13)
	case "check":
		ln(2, 8, 6, 12)
		ln(6, 12, 15, 3)
	case "pointer":
		ln(3, 1, 3, 14)
		ln(3, 14, 7, 10)
		ln(7, 10, 10, 16)
		ln(10, 16, 13, 14)
		ln(13, 14, 10, 8)
		ln(10, 8, 16, 8)
		ln(16, 8, 3, 1)
	case "trash":
		ln(2, 4, 15, 4)
		ln(6, 2, 11, 2)
		ln(4, 6, 5, 15)
		ln(5, 15, 12, 15)
		ln(12, 15, 13, 6)
		ln(7, 7, 7, 12)
		ln(10, 7, 10, 12)
	case "select":
		ln(3, 7, 3, 3)
		ln(3, 3, 7, 3)
		ln(10, 3, 14, 3)
		ln(14, 3, 14, 7)
		ln(14, 10, 14, 14)
		ln(14, 14, 10, 14)
		ln(7, 14, 3, 14)
		ln(3, 14, 3, 10)
	}
}
