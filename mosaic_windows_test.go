package main

import (
	"bytes"
	"runtime"
	"testing"
)

func TestWindowsMosaicRender(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	old := sel
	defer func() { sel = old }()
	sel = rect(50, 40, 80, 60)
	a := newBitmap(160, 140)
	b := newBitmap(80, 60)
	if a == nil || b == nil {
		t.Fatal("DIB allocation")
	}
	defer a.free()
	defer b.free()
	for y := 0; y < 60; y++ {
		for x := 0; x < 80; x++ {
			i := (y*80 + x) * 4
			j := ((y+40)*160 + x + 50) * 4
			v := []byte{byte(x * 3), byte(y * 4), byte(x + y), 255}
			copy(a.Data[j:j+4], v)
			copy(b.Data[i:i+4], v)
		}
	}
	orig := append([]byte(nil), b.Data...)
	s := Shape{Kind: "mosaic_brush", Pts: []Point{{65, 55}, {110, 85}}, Width: 24, MosaicBlock: 10}
	drawShape(a.DC, s, 0, 0)
	drawShape(b.DC, s, 50, 40)
	call(gdiFlush)
	if bytes.Equal(orig, b.Data) {
		t.Fatal("no pixels modified")
	}
	for y := 0; y < 60; y++ {
		for x := 0; x < 80; x++ {
			i := (y*80 + x) * 4
			j := ((y+40)*160 + x + 50) * 4
			if !bytes.Equal(a.Data[j:j+3], b.Data[i:i+3]) {
				t.Fatalf("preview differs at %d,%d", x, y)
			}
		}
	}
	if !bytes.Equal(orig[:3], b.Data[:3]) {
		t.Fatal("untouched pixel changed")
	}
}
