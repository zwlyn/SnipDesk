package main

import (
	"runtime"
	"testing"
)

func TestNativePickerSample(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	b := newBitmap(3, 3)
	if b == nil {
		t.Fatal("bitmap")
	}
	defer b.free()
	fill(b.DC, rect(1, 1, 1, 1), color(10, 80, 240))
	c, ok := bitmapSample(b, 1, 1)
	if !ok || c != (pickedColor{10, 80, 240}) {
		t.Fatal(c, ok)
	}
}
func TestNativePickerSwatch(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	b, d := newBitmap(3, 3), newBitmap(pickerWidth, pickerHeight)
	if b == nil || d == nil {
		t.Fatal("bitmap")
	}
	defer b.free()
	defer d.free()
	fill(b.DC, rect(0, 0, 3, 3), color(255, 128, 3))
	paintPicker(d.DC, rect(0, 0, pickerWidth, pickerHeight), b, 0, 0, false)
	c, ok := bitmapSample(d, 15, 125)
	if !ok || c != (pickedColor{255, 128, 3}) {
		t.Fatal(c, ok)
	}
}
