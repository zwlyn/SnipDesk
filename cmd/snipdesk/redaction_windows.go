package main

import (
	"fmt"
	"image"
	"unsafe"
)

var redactBlur, redactOval bool
var blurStrength = 8

func configureRedaction(s *Shape) {
	s.MosaicBlock = mosaicBlock
	if redactBlur {
		s.Kind = "blur"
		s.MosaicBlock = blurStrength
	}
	s.RedactEllipse = redactOval && !mosaicBrushMode
	if mosaicBrushMode {
		s.Kind += "_brush"
		s.Width = mosaicDiameter
		s.Pts = s.Pts[:1]
	}
}
func drawRedaction(dc uintptr, s Shape, ox, oy int, boundsSel Rect) {
	if len(s.Pts) == 0 {
		return
	}
	if !s.RedactEllipse && (s.Kind == "mosaic" || s.Kind == "mosaic_brush") {
		drawMosaic(dc, s, ox, oy, boundsSel)
		return
	}
	selection := image.Rect(int(boundsSel.L)-ox, int(boundsSel.T)-oy, int(boundsSel.R)-ox, int(boundsSel.B)-oy)
	pts := make([]image.Point, len(s.Pts))
	for j, q := range s.Pts {
		pts[j] = image.Pt(int(q.X)-ox, int(q.Y)-oy)
	}
	a, b := pts[0], pts[len(pts)-1]
	bounds := image.Rect(min(a.X, b.X), min(a.Y, b.Y), max(a.X, b.X), max(a.Y, b.Y))
	if isRedactBrush(s.Kind) {
		bounds = image.Rect(a.X, a.Y, a.X+1, a.Y+1)
		for _, q := range pts {
			bounds = bounds.Union(image.Rect(q.X, q.Y, q.X+1, q.Y+1))
		}
		bounds = bounds.Inset(-max(1, s.Width/2+1))
	}
	bounds = bounds.Intersect(selection)
	if bounds.Empty() {
		return
	}
	if !isRedactBrush(s.Kind) && !s.RedactEllipse && s.Kind == "blur" {
		r := s.MosaicBlock
		if r == 0 {
			r = max(4, s.Width*3)
		}
		blurRegion(dc, rect(bounds.Min.X, bounds.Min.Y, bounds.Dx(), bounds.Dy()), r)
		return
	}
	var clip Rect
	if call(getClipBox, dc, uintptr(unsafe.Pointer(&clip))) <= 1 || bounds.Intersect(image.Rect(int(clip.L), int(clip.T), int(clip.R), int(clip.B))).Empty() {
		return
	}
	buf := newBitmap(bounds.Dx(), bounds.Dy())
	if buf == nil {
		return
	}
	defer buf.free()
	if call(bitBlt, buf.DC, 0, 0, i(buf.W), i(buf.H), dc, i(bounds.Min.X), i(bounds.Min.Y), SRCCOPY) == 0 {
		return
	}
	call(gdiFlush)
	filtered := append([]byte(nil), buf.Data...)
	if s.Kind == "blur" || s.Kind == "blur_brush" {
		gaussianApprox(filtered, buf.W, buf.H, clamp(s.MosaicBlock, 2, 80))
	} else {
		pixelateArea(filtered, buf.W, buf.H, clamp(s.MosaicBlock, 4, 120))
	}
	mask := redactMask(bounds, pts, s.Width, s.RedactEllipse, isRedactBrush(s.Kind))
	applyRedactMask(buf.Data, filtered, mask)
	blt(dc, bounds.Min.X, bounds.Min.Y, buf.W, buf.H, buf.DC, 0, 0)
}

var numberStart = 1
var numberDiameter = 28

func nextAnnotationNumber(ss []Shape, start int) int {
	var nums []int
	for _, s := range ss {
		if s.Kind == "number" && s.NumberGroup == numberGroup {
			nums = append(nums, s.Number)
		}
	}
	return annotationNumber(nums, start)
}
func drawNumber(dc uintptr, s Shape, ox, oy int) {
	d := max(8, s.Width)
	x, y := int(s.Pts[0].X)-ox, int(s.Pts[0].Y)-oy
	r := rect(x-d/2, y-d/2, d, d)
	sh := Shape{Kind: "ellipse", Pts: []Point{{r.L, r.T}, {r.R, r.B}}, C: s.C, Width: 1, Filled: true}
	if !drawSmoothShape(dc, sh, 0, 0) {
		filledShape(dc, r, s.C, true)
	}
	label := fmt.Sprint(s.Number)
	fs := max(8, d*55/100)
	if len(label) > 2 {
		fs = max(8, d*85/(len(label)*50))
	}
	ink := white
	if (int(s.C&255)*299+int(s.C>>8&255)*587+int(s.C>>16&255)*114)/1000 > 165 {
		ink = 0
	}
	text(dc, r, label, ink, shapeFont(Shape{FontSize: fs, Bold: true}), 1|4|32)
}
func numberOptions(dc uintptr, o Rect) {
	optButton(dc, o, 174, 26, "−", false)
	optButton(dc, o, 203, 67, fmt.Sprintf("%d px", numberDiameter), false)
	optButton(dc, o, 273, 26, "+", false)
	optButton(dc, o, 306, 135, fmt.Sprintf("下一个 %d ▾", nextAnnotationNumber(shapes, numberStart)), false)
}
func numberOptionClick(off int) {
	switch {
	case off >= 174 && off < 200:
		numberDiameter = clamp(numberDiameter-2, 16, 96)
	case off >= 273 && off < 299:
		numberDiameter = clamp(numberDiameter+2, 16, 96)
	case off >= 306 && off < 441:
		// Set a new sequence starting point without altering previously placed labels.
		vals := []int{1, 10, 20, 50, 100}
		items := make([]string, len(vals))
		for j, v := range vals {
			items[j] = fmt.Sprintf("从 %d 开始（新组）", v)
		}
		n := popup(overlay, items, 1900) - 1900
		if n >= 0 && n < len(vals) {
			numberStart = vals[n]
			numberGroup++
		}
	}
}

var numberGroup int
