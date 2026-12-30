package main

import (
	"bytes"
	"runtime"
	"testing"
)

func TestWindowsPinFramePixels(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	src := newBitmap(4, 3)
	dst := newBitmap(8, 7)
	if src == nil || dst == nil {
		src.free()
		dst.free()
		t.Fatal("DIB allocation")
	}
	defer src.free()
	defer dst.free()
	fill(src.DC, rect(0, 0, 4, 3), color(180, 55, 90))
	call(gdiFlush)
	original := append([]byte(nil), src.Data...)
	pin := &Pin{B: src, W: 4, H: 3, Focused: true}
	paintPin(dst.DC, pin)
	call(gdiFlush)
	for y := 0; y < 7; y++ {
		for x := 0; x < 8; x++ {
			at := (y*8 + x) * 4
			want := []byte{90, 55, 180}
			if x == 0 || x == 7 || y == 0 || y == 6 {
				want = []byte{210, 109, 25}
			} else if x == 1 || x == 6 || y == 1 || y == 5 {
				want = []byte{255, 176, 106}
			}
			if !bytes.Equal(dst.Data[at:at+3], want) {
				t.Fatalf("pixel %d,%d got %v want %v", x, y, dst.Data[at:at+3], want)
			}
		}
	}
	pin.Focused = false
	paintPin(dst.DC, pin)
	call(gdiFlush)
	if !bytes.Equal(dst.Data[:3], []byte{130, 117, 106}) {
		t.Fatal("inactive frame not painted")
	}
	pin.Through = true
	paintPin(dst.DC, pin)
	call(gdiFlush)
	if !bytes.Equal(dst.Data[:3], []byte{46, 119, 166}) {
		t.Fatal("through frame not painted")
	}
	if !bytes.Equal(src.Data, original) {
		t.Fatal("source was modified")
	}
}
