package main

import "unsafe"

// Smooth rounded controls at native device resolution. Use the same GDI+
// backend as annotation strokes; retain GDI fallback on initialization failure.
func smoothUIRound(dc uintptr, r Rect, bg, edge uintptr, diameter int) bool {
	d := min(diameter, min(r.w()-1, r.h()-1))
	if d < 3 || !initSmoothGraphics() {
		return false
	}
	var gr, path, br, pn uintptr
	var clip Rect
	clipKind := call(getClipBox, dc, uintptr(unsafe.Pointer(&clip)))
	if clipKind == 1 {
		return true
	}
	call(gdiFlush)
	if call(gpGraphics, dc, uintptr(unsafe.Pointer(&gr))) != 0 || gr == 0 {
		return false
	}
	defer call(gpDeleteGraphics, gr)
	defer call(gpFlush, gr, 1)
	if clipKind > 1 {
		if call(gpClip, gr, i(int(clip.L)), i(int(clip.T)), i(clip.w()), i(clip.h()), 0) != 0 {
			return false
		}
	}
	if call(gpSmooth, gr, 4) != 0 {
		return false
	}
	if call(p(gp, "GdipCreatePath"), 0, uintptr(unsafe.Pointer(&path))) != 0 {
		return false
	}
	defer call(p(gp, "GdipDeletePath"), path)
	x, y, xx, yy := int(r.L), int(r.T), int(r.R)-1, int(r.B)-1
	for _, a := range [][3]int{{x, y, 180}, {xx - d, y, 270}, {xx - d, yy - d, 0}, {x, yy - d, 90}} {
		if call(p(gp, "GdipAddPathArcI"), path, i(a[0]), i(a[1]), i(d), i(d), floatArg(float32(a[2])), floatArg(90)) != 0 {
			return false
		}
	}
	if call(p(gp, "GdipClosePathFigure"), path) != 0 {
		return false
	}
	if call(gpBrush, gpARGB(bg, 255), uintptr(unsafe.Pointer(&br))) != 0 {
		return false
	}
	defer call(gpDeleteBrush, br)
	if call(p(gp, "GdipFillPath"), gr, br, path) != 0 {
		return false
	}
	if bg != edge {
		if call(gpPen, gpARGB(edge, 255), floatArg(1), 2, uintptr(unsafe.Pointer(&pn))) != 0 {
			return false
		}
		defer call(gpDeletePen, pn)
		if call(p(gp, "GdipDrawPath"), gr, pn, path) != 0 {
			return false
		}
	}
	return true
}
