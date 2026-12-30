package main

import (
	"runtime"
	"testing"
)

func TestWindowsWatermarkAlphaAndStyles(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	b := newBitmap(600, 360)
	if b == nil {
		t.Fatal("bitmap")
	}
	defer b.free()
	s := defaultWatermark()
	s.Color = 1
	s.Opacity = 30
	s.Size = 28
	for style := 0; style < 3; style++ {
		s.Style = style
		fill(b.DC, rect(0, 0, b.W, b.H), white)
		drawWatermarkLayer(b.DC, []Shape{{Kind: "watermark", Text: "内部资料 / TEST", Watermark: s}}, rect(0, 0, b.W, b.H))
		call(gdiFlush)
		n := 0
		for j := 0; j < len(b.Data); j += 4 {
			if b.Data[j] < 255 {
				n++
				if b.Data[j] < 170 {
					t.Fatalf("unexpected opaque pixel %d", b.Data[j])
				}
			}
		}
		if n < 50 {
			t.Fatalf("style %d blank", style)
		}
	}
}
func TestWindowsWatermarkCropAndUndo(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	oldOriginal, oldSel, oldShapes, oldUndo, oldRedo := original, sel, shapes, undoHistory, redoHistory
	original = newBitmap(500, 300)
	if original == nil {
		t.Fatal("bitmap")
	}
	defer func() {
		original.free()
		original, sel, shapes, undoHistory, redoHistory = oldOriginal, oldSel, oldShapes, oldUndo, oldRedo
	}()
	sel = rect(50, 50, 400, 200)
	fill(original.DC, rect(0, 0, 500, 300), white)
	shapes = nil
	undoHistory = nil
	redoHistory = nil
	s := defaultWatermark()
	s.Style = 0
	s.Color = 1
	mark := Shape{Kind: "watermark", Text: "test", Watermark: s}
	recordChange()
	shapes = replaceWatermark(shapes, mark)
	if len(shapes) != 1 || !hasWatermark(shapes) || len(undoHistory) != 1 || hasWatermark(undoHistory[0]) {
		t.Fatal("transaction")
	}
	b, c := crop(), cropWithWatermark(false)
	if b == nil || c == nil {
		t.Fatal("crop")
	}
	defer b.free()
	defer c.free()
	different := 0
	for j := 0; j < len(b.Data); j += 4 {
		if b.Data[j] != c.Data[j] {
			different++
		}
	}
	if different == 0 {
		t.Fatal("no watermark on crop")
	}
	for j := 0; j < len(c.Data); j += 4 {
		if c.Data[j] != 255 {
			t.Fatal("OCR includes watermark")
		}
	}
	if hitShape(390, 240, false) != -1 {
		t.Fatal("watermark should not capture object hits")
	}
	if hasWatermark(replaceWatermark(shapes, Shape{})) {
		t.Fatal("remove")
	}
}
