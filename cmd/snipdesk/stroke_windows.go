package main

import (
	"math"
	"sync"
	"syscall"
	"unsafe"
)

var gp = syscall.NewLazyDLL("gdiplus.dll")
var (
	gpStartup        = p(gp, "GdiplusStartup")
	gpShutdown       = p(gp, "GdiplusShutdown")
	gpGraphics       = p(gp, "GdipCreateFromHDC")
	gpDeleteGraphics = p(gp, "GdipDeleteGraphics")
	gpFlush          = p(gp, "GdipFlush")
	gpSmooth         = p(gp, "GdipSetSmoothingMode")
	gpPixel          = p(gp, "GdipSetPixelOffsetMode")
	gpClip           = p(gp, "GdipSetClipRectI")
	gpPen            = p(gp, "GdipCreatePen1")
	gpDeletePen      = p(gp, "GdipDeletePen")
	gpCaps           = p(gp, "GdipSetPenLineCap197819")
	gpJoin           = p(gp, "GdipSetPenLineJoin")
	gpBrush          = p(gp, "GdipCreateSolidFill")
	gpDeleteBrush    = p(gp, "GdipDeleteBrush")
	gpRect           = p(gp, "GdipDrawRectangleI")
	gpEllipse        = p(gp, "GdipDrawEllipseI")
	gpFillRect       = p(gp, "GdipFillRectangleI")
	gpFillEllipse    = p(gp, "GdipFillEllipseI")
	gpLines          = p(gp, "GdipDrawLinesI")
	gpPolygon        = p(gp, "GdipFillPolygon")
)
var gpMu sync.Mutex
var gpToken uintptr
var gpTried bool

type gpStartupInput struct {
	Version                  uint32
	DebugCallback            uintptr
	SuppressBackgroundThread int32
	SuppressExternalCodecs   int32
}

func initSmoothGraphics() bool {
	gpMu.Lock()
	defer gpMu.Unlock()
	if gpTried {
		return gpToken != 0
	}
	gpTried = true
	if gpStartup.Find() != nil {
		return false
	}
	input := gpStartupInput{Version: 1, SuppressExternalCodecs: 1}
	if call(gpStartup, uintptr(unsafe.Pointer(&gpToken)), uintptr(unsafe.Pointer(&input)), 0) != 0 {
		gpToken = 0
	}
	return gpToken != 0
}
func closeSmoothGraphics() {
	gpMu.Lock()
	defer gpMu.Unlock()
	if gpToken != 0 {
		call(gpShutdown, gpToken)
		gpToken = 0
	}
	gpTried = false
}
func gpARGB(c uintptr, alpha uint32) uintptr {
	return uintptr(alpha<<24) | ((c & 255) << 16) | (c & 0xff00) | ((c >> 16) & 255)
}
func floatArg(v float32) uintptr { return uintptr(math.Float32bits(v)) }

// All annotation paths (live preview, committed cache, crop/clipboard/save/pin)
// call this same renderer. GDI+ uses the existing 32-bit DIB HDC, so no
// full-screen supersampling buffer or additional dependency is needed.
func drawSmoothShape(dc uintptr, s Shape, ox, oy int) bool {
	switch s.Kind {
	case "rect", "ellipse", "line", "arrow", "free", "polyline", "marker":
	default:
		return false
	}
	if len(s.Pts) == 0 {
		return true
	}
	if !initSmoothGraphics() {
		return false
	}
	var clip Rect
	if call(getClipBox, dc, uintptr(unsafe.Pointer(&clip))) <= 1 {
		return true
	}
	// Complete pending GDI writes before GDI+ blends into the same surface.
	call(gdiFlush)
	var gr uintptr
	if call(gpGraphics, dc, uintptr(unsafe.Pointer(&gr))) != 0 || gr == 0 {
		return false
	}
	defer call(gpDeleteGraphics, gr)
	defer call(gpFlush, gr, 1) // FlushIntentionSync before handing the HDC back to GDI
	if call(gpSmooth, gr, 4) != 0 || call(gpPixel, gr, 4) != 0 || call(gpClip, gr, i(int(clip.L)), i(int(clip.T)), i(clip.w()), i(clip.h()), 0) != 0 {
		return false
	}
	width := max(1, s.Width)
	alpha := uint32(255)
	if s.Kind == "marker" {
		width = max(9, width*4)
		alpha = 102
	}
	argb := gpARGB(s.C, alpha)
	x, y := int(s.Pts[0].X)-ox, int(s.Pts[0].Y)-oy
	end := s.Pts[len(s.Pts)-1]
	ex, ey := int(end.X)-ox, int(end.Y)-oy
	if s.Kind == "arrow" {
		pts := arrowOutline(float64(x), float64(y), float64(ex), float64(ey), float64(width))
		if len(pts) == 0 {
			return true
		}
		var b uintptr
		if call(gpBrush, argb, uintptr(unsafe.Pointer(&b))) != 0 {
			return false
		}
		defer call(gpDeleteBrush, b)
		return call(gpPolygon, gr, b, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)), 0) == 0
	}
	if s.Kind == "rect" || s.Kind == "ellipse" {
		r := normalized(x, y, ex, ey)
		if r.w() < 1 || r.h() < 1 {
			return true
		}
		if s.Filled {
			var b uintptr
			if call(gpBrush, argb, uintptr(unsafe.Pointer(&b))) != 0 {
				return false
			}
			defer call(gpDeleteBrush, b)
			fn := gpFillRect
			if s.Kind == "ellipse" {
				fn = gpFillEllipse
			}
			return call(fn, gr, b, i(int(r.L)), i(int(r.T)), i(r.w()), i(r.h())) == 0
		}
	}
	var pn uintptr
	// Windows x64 syscall ABI mirrors these float bits into the XMM argument register.
	if call(gpPen, argb, floatArg(float32(width)), 2, uintptr(unsafe.Pointer(&pn))) != 0 {
		return false
	}
	defer call(gpDeletePen, pn)
	// Round caps and joins prevent square/jagged ends and spiky freehand corners.
	if call(gpCaps, pn, 2, 2, 0) != 0 || call(gpJoin, pn, 2) != 0 {
		return false
	}
	if s.Kind == "rect" || s.Kind == "ellipse" {
		r := normalized(x, y, ex, ey)
		fn := gpRect
		if s.Kind == "ellipse" {
			fn = gpEllipse
		}
		return call(fn, gr, pn, i(int(r.L)), i(int(r.T)), i(r.w()), i(r.h())) == 0
	}
	pts := make([]Point, 0, len(s.Pts))
	for _, q := range s.Pts {
		v := Point{q.X - int32(ox), q.Y - int32(oy)}
		if len(pts) == 0 || pts[len(pts)-1] != v {
			pts = append(pts, v)
		}
	}
	if len(pts) < 2 {
		// A freehand click is a round dot; a not-yet-dragged line has no preview.
		if s.Kind != "free" && s.Kind != "marker" {
			return true
		}
		var b uintptr
		if call(gpBrush, argb, uintptr(unsafe.Pointer(&b))) != 0 {
			return false
		}
		defer call(gpDeleteBrush, b)
		return call(gpFillEllipse, gr, b, i(x-width/2), i(y-width/2), i(width), i(width)) == 0
	}
	return call(gpLines, gr, pn, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts))) == 0
}
