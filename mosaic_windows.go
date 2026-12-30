package main

import (
	"fmt"
	"image"
	"unsafe"
)

var mosaicBrushMode = true
var mosaicDiameter = 24
var mosaicBlock = 10

func mosaicBrushActive() bool     { return mode == "mosaic" && mosaicBrushMode }
func mosaicBrushAdjust(delta int) { mosaicDiameter = clamp(mosaicDiameter+delta*4, 8, 120) }
func mosaicBlockAdjust(delta int) {
	if redactBlur {
		blurStrength = clamp(blurStrength+delta*2, 2, 40)
	} else {
		mosaicBlock = clamp(mosaicBlock+delta*2, 4, 40)
	}
}
func mosaicOptions(dc uintptr, o Rect) {
	optButton(dc, o, 5, 92, map[bool]string{true: "高斯模糊 ▾", false: "马赛克 ▾"}[redactBlur], true)
	shape := "矩形"
	if mosaicBrushMode {
		shape = "涂抹"
	} else if redactOval {
		shape = "椭圆"
	}
	optButton(dc, o, 101, 75, shape+" ▾", true)
	if mosaicBrushMode {
		optButton(dc, o, 180, 23, "−", false)
		optButton(dc, o, 206, 68, fmt.Sprintf("笔刷 %d", mosaicDiameter), false)
		optButton(dc, o, 277, 23, "+", false)
	}
	value, label := mosaicBlock, "像素"
	if redactBlur {
		value, label = blurStrength, "强度"
	}
	optButton(dc, o, 305, 23, "−", false)
	optButton(dc, o, 331, 79, fmt.Sprintf("%s %d", label, value), false)
	optButton(dc, o, 413, 23, "+", false)
}
func mosaicOptionClick(off int) {
	switch {
	case off >= 5 && off < 97:
		n := popup(overlay, []string{checked(!redactBlur, "马赛克"), checked(redactBlur, "高斯模糊")}, 1700) - 1700
		if n == 0 || n == 1 {
			redactBlur = n == 1
		}
	case off >= 101 && off < 176:
		n := popup(overlay, []string{checked(mosaicBrushMode, "画笔涂抹"), checked(!mosaicBrushMode && !redactOval, "矩形框选"), checked(!mosaicBrushMode && redactOval, "椭圆框选")}, 1710) - 1710
		if n >= 0 && n <= 2 {
			mosaicBrushMode = n == 0
			redactOval = n == 2
		}
	case off >= 180 && off < 203 && mosaicBrushMode:
		mosaicBrushAdjust(-1)
	case off >= 206 && off < 274 && mosaicBrushMode:
		vals := []int{8, 12, 16, 24, 32, 48, 64, 96, 120}
		items := make([]string, len(vals))
		for j, v := range vals {
			items[j] = checked(v == mosaicDiameter, fmt.Sprintf("%d px", v))
		}
		n := popup(overlay, items, 1720) - 1720
		if n >= 0 && n < len(vals) {
			mosaicDiameter = vals[n]
		}
	case off >= 277 && off < 300 && mosaicBrushMode:
		mosaicBrushAdjust(1)
	case off >= 305 && off < 328:
		mosaicBlockAdjust(-1)
	case off >= 331 && off < 410:
		vals := []int{4, 6, 10, 16, 24, 32, 40}
		v0 := mosaicBlock
		if redactBlur {
			vals = []int{2, 4, 8, 12, 20, 30, 40}
			v0 = blurStrength
		}
		items := make([]string, len(vals))
		for j, v := range vals {
			items[j] = checked(v == v0, fmt.Sprintf("%d", v))
		}
		n := popup(overlay, items, 1750) - 1750
		if n >= 0 && n < len(vals) {
			if redactBlur {
				blurStrength = vals[n]
			} else {
				mosaicBlock = vals[n]
			}
		}
	case off >= 413 && off < 436:
		mosaicBlockAdjust(1)
	}
	wheelRemainder = 0
}
func mosaicHoverRect(x, y int) Rect { d := mosaicDiameter; return rect(x-d/2-2, y-d/2-2, d+5, d+5) }
func drawMosaicHover(dc uintptr) {
	if !mosaicBrushActive() || drag != 0 || !sel.has(hoverX, hoverY) || toolbar().has(hoverX, hoverY) || optionsRect().has(hoverX, hoverY) {
		return
	}
	d := mosaicDiameter
	r := rect(hoverX-d/2, hoverY-d/2, d, d)
	call(saveDC, dc)
	defer call(restoreDC, dc, i(-1))
	call(clipRect, dc, i(int(sel.L)), i(int(sel.T)), i(int(sel.R)), i(int(sel.B)))
	outline(dc, r, color(30, 30, 30), 3, true)
	outline(dc, r, white, 1, true)
}
func drawMosaic(dc uintptr, s Shape, ox, oy int, boundsSel Rect) {
	if len(s.Pts) == 0 {
		return
	}
	selection := image.Rect(int(boundsSel.L)-ox, int(boundsSel.T)-oy, int(boundsSel.R)-ox, int(boundsSel.B)-oy)
	if selection.Empty() {
		return
	}
	block := clamp(s.MosaicBlock, 1, max(selection.Dx(), selection.Dy()))
	if s.MosaicBlock == 0 {
		block = clamp(max(5, s.Width*4), 4, 120)
	}
	var tiles []image.Rectangle
	if s.Kind == "mosaic_brush" {
		pts := make([]image.Point, len(s.Pts))
		for j, q := range s.Pts {
			pts[j] = image.Pt(int(q.X)-ox, int(q.Y)-oy)
		}
		for q := range mosaicBrushTiles(pts, selection, clamp(s.Width, 1, max(selection.Dx(), selection.Dy())*2), block) {
			tiles = append(tiles, mosaicTileRect(q, selection, block))
		}
	} else {
		a, b := s.Pts[0], s.Pts[len(s.Pts)-1]
		r := image.Rect(min(int(a.X), int(b.X))-ox, min(int(a.Y), int(b.Y))-oy, max(int(a.X), int(b.X))-ox, max(int(a.Y), int(b.Y))-oy).Intersect(selection)
		if r.Empty() {
			return
		}
		// Rectangular mode preserves the exact user-dragged boundary.
		for y := r.Min.Y; y < r.Max.Y; y += block {
			for x := r.Min.X; x < r.Max.X; x += block {
				tiles = append(tiles, image.Rect(x, y, min(x+block, r.Max.X), min(y+block, r.Max.Y)))
			}
		}
	}
	if len(tiles) == 0 {
		return
	}
	bounds := tiles[0]
	for _, r := range tiles[1:] {
		bounds = bounds.Union(r)
	}
	// Restrict the destination to the current paint region without changing the
	// sampling grid. The active stroke's whole bounds are invalidated by main.go.
	var clip Rect
	if call(getClipBox, dc, uintptr(unsafe.Pointer(&clip))) <= 1 {
		return
	}
	if bounds.Intersect(image.Rect(int(clip.L), int(clip.T), int(clip.R), int(clip.B))).Empty() {
		return
	}
	b := newBitmap(bounds.Dx(), bounds.Dy())
	if b == nil {
		return
	}
	defer b.free()
	if call(bitBlt, b.DC, 0, 0, i(b.W), i(b.H), dc, i(bounds.Min.X), i(bounds.Min.Y), SRCCOPY) == 0 {
		return
	}
	call(gdiFlush)
	for _, r := range tiles {
		mosaicAverage(b.Data, b.W*4, r.Sub(bounds.Min))
	}
	blt(dc, bounds.Min.X, bounds.Min.Y, b.W, b.H, b.DC, 0, 0)
}
