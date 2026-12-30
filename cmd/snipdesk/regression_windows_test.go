package main

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestWindowsBitmapReleaseIdempotent(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	b := newBitmap(12, 13)
	if b == nil {
		t.Fatal("bitmap")
	}
	b.free()
	b.free()
	if b.DC != 0 || b.Bmp != 0 || b.Old != 0 || b.Data != nil || b.clone() != nil {
		t.Fatal("freed bitmap not cleared")
	}
}
func TestWindowsImageOutputRoundTrip(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	b := newBitmap(31, 23)
	if b == nil {
		t.Fatal("bitmap")
	}
	defer b.free()
	fill(b.DC, rect(0, 0, b.W, b.H), color(40, 80, 120))
	call(gdiFlush)
	for _, ext := range []string{".png", ".jpg", ".bmp"} {
		t.Run(ext, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "测试"+ext)
			if e := writeBitmapFile(p, b, ext); e != nil {
				t.Fatal(e)
			}
			c := readImage(p)
			if c == nil {
				t.Fatal("read")
			}
			defer c.free()
			if c.W != b.W || c.H != b.H {
				t.Fatal("dimensions")
			}
			for j, v := range []int{120, 80, 40} {
				got := int(c.Data[j])
				if got < v-4 || got > v+4 {
					t.Fatal("color", j, got)
				}
			}
		})
	}
}
